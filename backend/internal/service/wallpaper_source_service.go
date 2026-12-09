package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/molder/borealis/internal/dto"
)

const (
	bingEndpoint  = "https://www.bing.com/HPImageArchive.aspx?format=js&idx=0&n=%d&mkt=zh-CN"
	bingOrigin    = "https://www.bing.com"
	picsumEndpoint = "https://picsum.photos/v2/list?page=1&limit=%d"
	picsumImage   = "https://picsum.photos/id/%s/1920/1080"

	wallpaperCacheTTL = 6 * time.Hour
)

// WallpaperSourceService 按系统设置拉取外部图源，作为公开壁纸候选的补充。
//
// Bing 的 HPImageArchive 没有 CORS，浏览器直连会被拦，因此必须由后端代理；
// Picsum 的浏览器直连虽然可用，但同样通过后端返回候选列表，保持前端只消费
// 统一的 /api/wallpapers 一个端点。
//
// 结果在进程内缓存数小时：每日一图一天只变一次，没必要每次请求都打外网。
// 拉取失败时返回错误，由 handler 决定降级为空列表（本地壁纸仍可用）。
type WallpaperSourceService struct {
	settings *SystemSettingsService
	client   *http.Client

	mu       sync.RWMutex
	cached   []dto.WallpaperItem
	cacheKey string
	cachedAt time.Time
}

// NewWallpaperSourceService 绑定依赖；client 超时防止外网挂起拖慢请求。
func NewWallpaperSourceService(settings *SystemSettingsService) *WallpaperSourceService {
	return &WallpaperSourceService{
		settings: settings,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

// List 返回当前配置下的外部壁纸候选。
//
// 关闭、来源未知或 Count 非法时返回空列表（不是错误）——这只是"不注入外部图"
// 的正常状态。拉取/解析失败返回错误，调用方据此降级。
func (s *WallpaperSourceService) List() ([]dto.WallpaperItem, error) {
	if s.settings == nil {
		return nil, nil
	}
	cfg, err := s.settings.Get()
	if err != nil {
		return nil, err
	}
	w := cfg.Wallpaper
	if !w.Enabled || w.Source == "" || w.Source == "none" {
		return nil, nil
	}
	count := w.Count
	if count < 1 || count > 8 {
		return nil, nil
	}

	key := fmt.Sprintf("%s:%d", w.Source, count)
	s.mu.RLock()
	if s.cacheKey == key && time.Since(s.cachedAt) < wallpaperCacheTTL {
		cached := append([]dto.WallpaperItem(nil), s.cached...)
		s.mu.RUnlock()
		return cached, nil
	}
	s.mu.RUnlock()

	var items []dto.WallpaperItem
	switch w.Source {
	case "bing":
		items, err = s.fetchBing(count)
	case "picsum":
		items, err = s.fetchPicsum(count)
	default:
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.cacheKey = key
	s.cached = append([]dto.WallpaperItem(nil), items...)
	s.cachedAt = time.Now()
	s.mu.Unlock()

	return items, nil
}

// Invalidate 丢弃缓存；后台改配置后可主动调用，让新来源立即生效。
func (s *WallpaperSourceService) Invalidate() {
	s.mu.Lock()
	s.cached = nil
	s.cacheKey = ""
	s.cachedAt = time.Time{}
	s.mu.Unlock()
}

func (s *WallpaperSourceService) getJSON(target string, out any) error {
	resp, err := s.client.Get(target)
	if err != nil {
		return fmt.Errorf("fetch %s: %w", target, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch %s: status %d", target, resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read %s: %w", target, err)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode %s: %w", target, err)
	}
	return nil
}

// bingResponse 只声明用到的字段，忽略 quiz/tooltips 等无关内容。
type bingResponse struct {
	Images []struct {
		URL       string `json:"url"`
		Title     string `json:"title"`
		Copyright string `json:"copyright"`
	} `json:"images"`
}

func (s *WallpaperSourceService) fetchBing(count int) ([]dto.WallpaperItem, error) {
	var data bingResponse
	if err := s.getJSON(fmt.Sprintf(bingEndpoint, count), &data); err != nil {
		return nil, err
	}
	items := make([]dto.WallpaperItem, 0, len(data.Images))
	for i, img := range data.Images {
		if img.URL == "" {
			continue
		}
		// URL 是 /th?id=... 相对路径，拼成绝对地址供前端 <img> 使用。
		full := img.URL
		if strings.HasPrefix(full, "/") {
			full = bingOrigin + full
		}
		name := img.Title
		if name == "" {
			name = img.Copyright
		}
		if name == "" {
			name = fmt.Sprintf("Bing %d", i+1)
		}
		items = append(items, dto.WallpaperItem{
			ID:   fmt.Sprintf("bing-%d", i),
			URL:  full,
			Name: name,
		})
	}
	return items, nil
}

// picsumResponse 同样只取需要的字段。
type picsumResponse []struct {
	ID     string `json:"id"`
	Author string `json:"author"`
}

func (s *WallpaperSourceService) fetchPicsum(count int) ([]dto.WallpaperItem, error) {
	var data picsumResponse
	if err := s.getJSON(fmt.Sprintf(picsumEndpoint, count), &data); err != nil {
		return nil, err
	}
	items := make([]dto.WallpaperItem, 0, len(data))
	for _, p := range data {
		// 用图片在 Picsum 的固定 id 拼出可复现的直链，避免每次刷新都换图。
		full := fmt.Sprintf(picsumImage, url.PathEscape(p.ID))
		name := p.Author
		if name == "" {
			name = "Picsum"
		}
		items = append(items, dto.WallpaperItem{
			ID:   "picsum-" + p.ID,
			URL:  full,
			Name: name,
		})
	}
	return items, nil
}

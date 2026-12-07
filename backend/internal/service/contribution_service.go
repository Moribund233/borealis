package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/molder/borealis/internal/dto"
)

// ghCalendarResponse 是 gh-calendar 接口的原始响应结构。
//
// Contributions 按周分组：外层是周，内层是该周内的逐日数据，保留嵌套便于前端直接按
// 列渲染贡献图。
type ghCalendarResponse struct {
	Total         int               `json:"total"`
	Contributions [][]ghCalendarDay `json:"contributions"`
}

// ghCalendarDay 是贡献图里的单日数据，Intensity 为上游给出的贡献强度档位
// （取值随上游定义，本服务只做透传，不解析也不校验）。
type ghCalendarDay struct {
	Date      string `json:"date"`
	Count     int    `json:"count"`
	Intensity string `json:"intensity"`
}

// ContributionService 抓取并缓存 GitHub 贡献日历。
//
// 数据源是第三方服务 gh-calendar.rschristian.dev，按用户名取贡献图；结果在进程内
// 缓存 6 小时，过期后由下一次 Get 触发刷新。缓存是单份的，SetUsername 切换用户名
// 会立即丢弃旧缓存。
//
// 设计上刻意不把上游故障暴露给调用方：刷新失败时退回旧缓存，没有旧缓存时返回空
// 日历。代价是调用方无法区分"数据是最新的"与"数据是上次的"——需要判断新鲜度时
// 只能用 Status 里的 NextRefresh。
type ContributionService struct {
	mu       sync.RWMutex
	username string
	cached   *dto.ContributionCalendar
	expires  time.Time
	ttl      time.Duration
}

// NewContributionService 创建贡献日历服务，并绑定初始用户名。
//
// 缓存过期时间固定为 6 小时，不接受调用方配置；username 允许为空，此时首次抓取
// 会请求到空用户名的地址并失败，最终返回空日历。
func NewContributionService(username string) *ContributionService {
	return &ContributionService{
		username: username,
		ttl:      6 * time.Hour,
	}
}

// SetUsername 更新抓取的 GitHub 用户名。
//
// 用户名没有变化时什么都不做；一旦变化就清空缓存，使下一次 Get 立即重新抓取。
// 本方法不触发刷新，也不校验用户名是否存在。
func (s *ContributionService) SetUsername(username string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if username != s.username {
		s.username = username
		s.cached = nil
	}
}

// Get 返回贡献日历，缓存有效时直接命中，否则回源刷新。
//
// 成功时总返回非 nil 的日历；上游不可用时返回旧缓存或空日历，err 恒为 nil，
// 因此调用方拿到 200 不代表数据是新的。
func (s *ContributionService) Get() (*dto.ContributionCalendar, error) {
	s.mu.RLock()
	if s.cached != nil && time.Now().Before(s.expires) {
		cal := s.cached
		s.mu.RUnlock()
		return cal, nil
	}
	s.mu.RUnlock()

	return s.Refresh()
}

// Refresh 强制回源抓取贡献日历并刷新缓存。
//
// 抓取失败时不会向上抛错：有旧缓存则原样返回旧缓存（过期时间不延长，下次调用仍会
// 重试），没有旧缓存则返回一份 Total 为 0 的空日历。只有成功抓取才会更新缓存与
// 过期时间。
func (s *ContributionService) Refresh() (*dto.ContributionCalendar, error) {
	cal, err := s.fetch()
	if err != nil {
		s.mu.RLock()
		stale := s.cached
		s.mu.RUnlock()
		if stale != nil {
			return stale, nil
		}
		return &dto.ContributionCalendar{
			Total:         0,
			Contributions: [][]dto.ContributionDay{},
			UpdatedAt:     time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		}, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.cached = cal
	s.expires = time.Now().Add(s.ttl)
	return cal, nil
}

// Status 返回后台展示用的贡献日历状态快照。
//
// AutoRefresh 恒为 true，只是该能力的存在标记，不反映是否真有刷新在进行。
// 从未成功抓取过时 Total 为 0、CachedAt 与 NextRefresh 为空字符串。
func (s *ContributionService) Status() *dto.AdminContributionStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status := &dto.AdminContributionStatus{
		Username:    s.username,
		AutoRefresh: true,
	}
	if s.cached != nil {
		status.Total = s.cached.Total
		status.CachedAt = s.cached.UpdatedAt
		status.NextRefresh = s.expires.Format("2006-01-02 15:04:05")
	}
	return status
}

// fetch 调用 gh-calendar 第三方接口抓取贡献日历。
//
// 请求带 15 秒超时与自定的 User-Agent；非 200 状态码、网络错误、响应解析失败都会
// 返回 error，由 Refresh 决定是否降级。本方法不加锁，调用方需自行处理并发。
func (s *ContributionService) fetch() (*dto.ContributionCalendar, error) {
	url := fmt.Sprintf("https://gh-calendar.rschristian.dev/user/%s", s.username)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "borealis/1.0")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch calendar: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("gh-calendar API: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var raw ghCalendarResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	days := make([][]dto.ContributionDay, len(raw.Contributions))
	for i, week := range raw.Contributions {
		wdays := make([]dto.ContributionDay, len(week))
		for j, d := range week {
			wdays[j] = dto.ContributionDay{
				Date:      d.Date,
				Count:     d.Count,
				Intensity: d.Intensity,
			}
		}
		days[i] = wdays
	}

	return &dto.ContributionCalendar{
		Total:         raw.Total,
		Contributions: days,
		UpdatedAt:     time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	}, nil
}

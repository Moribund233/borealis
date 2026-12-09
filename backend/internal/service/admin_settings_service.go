package service

import (
	"encoding/json"
	"fmt"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
)

// AdminSettingsService 处理系统设置业务逻辑。
type AdminSettingsService struct {
	cfgRepo     *repository.SiteConfigRepository
	provider    *SystemSettingsService
	wallpaperSvc *WallpaperSourceService
}

// NewAdminSettingsService 绑定依赖并返回 AdminSettingsService 实例，自身不发起 IO。
//
// provider 与公开侧共用同一个 SystemSettingsService 实例：后台保存后由这里
// 让缓存失效，公开侧下一次读取即可看到新值。wallpaperSvc 同样在保存后失效，
// 让新配置的图源立即生效。两者传 nil 时本服务仍可用，方便只测后台读写。
func NewAdminSettingsService(cfgRepo *repository.SiteConfigRepository, provider *SystemSettingsService, wallpaperSvc ...*WallpaperSourceService) *AdminSettingsService {
	s := &AdminSettingsService{cfgRepo: cfgRepo, provider: provider}
	if len(wallpaperSvc) > 0 {
		s.wallpaperSvc = wallpaperSvc[0]
	}
	return s
}

// GetSettings 返回后台系统设置；system_settings 这一行为空或不存在时返回默认值。
//
// 读库失败会返回 error，但 JSON 解析失败不会——那种情况同样退回默认设置（见
// parseSystemSettings），所以后台看到的"默认值"既可能是真的没配置过，也可能是
// 配置存坏了。
func (s *AdminSettingsService) GetSettings() (*dto.AdminSystemSettings, error) {
	configs, err := s.cfgRepo.FindAll()
	if err != nil {
		return nil, err
	}

	m := make(map[string]string, len(configs))
	for _, c := range configs {
		m[c.Key] = c.Value
	}

	return parseSystemSettings(m["system_settings"]), nil
}

// UpdateSettings 覆盖保存系统设置。
//
// 整体以 JSON 文本写入 system_settings 这一行，不做字段级合并：请求里缺失的字段
// 会按零值落库，因此调用方应先 GetSettings 再修改需要变的项。
// 保存成功后会让公开侧的系统设置缓存失效，否则 RSS/评论开关会一直停在旧值。
func (s *AdminSettingsService) UpdateSettings(req dto.AdminSystemSettings) error {
	settingsJSON, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal system settings: %w", err)
	}

	if err := s.cfgRepo.BatchSave([]model.SiteConfig{
		{Key: "system_settings", Value: string(settingsJSON), Group: "system"},
	}); err != nil {
		return err
	}

	if s.provider != nil {
		s.provider.Invalidate()
	}
	if s.wallpaperSvc != nil {
		s.wallpaperSvc.Invalidate()
	}
	return nil
}

// parseSystemSettings 把存储的 JSON 文本解析成系统设置。
//
// 空串与解析失败都回落到默认设置，不返回错误——坏掉的配置在后台表现为"恢复默认"
// 而不是报错，容易被误认为保存成功。缺省的字段按零值处理，不逐字段补默认值。
func parseSystemSettings(s string) *dto.AdminSystemSettings {
	if s == "" {
		return defaultSystemSettings()
	}
	var settings dto.AdminSystemSettings
	if err := json.Unmarshal([]byte(s), &settings); err != nil {
		return defaultSystemSettings()
	}
	return &settings
}

// defaultSystemSettings 返回内置的默认系统设置。
//
// 返回全新的结构体指针，调用方可以自由修改。这里的字面量是站点首次启动时的初始
// 外观，修改它就是修改"新建站点的样子"，不要拿它当业务逻辑的兜底常量复用。
//
// SEO.Title 不要写回 "~/dev/blog" 那种终端路径样式：它会被 RSS 与页面 <title>
// 直接使用，属于对外展示的站点名。
func defaultSystemSettings() *dto.AdminSystemSettings {
	return &dto.AdminSystemSettings{
		SEO: dto.AdminSEOSettings{
			Title:       "Borealis",
			Description: "Nexus Chen 的个人博客：架构、性能，以及偶尔的诗。",
			Keywords:    "blog, engineering, full-stack",
		},
		RSS:      true,
		Comments: true,
		Backup:   false,
		Wallpaper: dto.AdminWallpaperSourceSettings{
			Enabled: false,
			Source:  "bing",
			Count:   5,
		},
	}
}

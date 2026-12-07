package service

import (
	"encoding/json"
	"errors"
	"sync"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
)

// errNilSettings 表示调用方传入了空的设置对象。
var errNilSettings = errors.New("system settings is required")

// SystemSettingsService 是 system_settings 的统一读取入口。
//
// 这些开关本来只被后台自己读写，没有任何业务代码引用，等于"保存了但不生效"。
// 公开侧的 RSS、评论、备份入口都应该通过本服务判断，而不是各自去翻 site_configs——
// 否则每加一个开关，就要在每一处调用点重复一遍解析与缓存逻辑。
//
// 读结果在进程内缓存：这两个开关几乎每个 RSS/评论请求都会问一次，而改动频率极低。
// 后台保存设置时由 UpdateSettings 主动 Invalidate，多实例部署下其他实例要等下一次
// 启动才会看到新值（与 SiteCache 的取舍一致，本站单实例运行）。
type SystemSettingsService struct {
	cfgRepo *repository.SiteConfigRepository

	mu       sync.RWMutex
	cached   *dto.AdminSystemSettings
	hasCache bool
}

// NewSystemSettingsService 绑定依赖并返回 SystemSettingsService 实例，自身不发起 IO。
func NewSystemSettingsService(cfgRepo *repository.SiteConfigRepository) *SystemSettingsService {
	return &SystemSettingsService{cfgRepo: cfgRepo}
}

// Get 返回当前的系统设置，优先用缓存。
//
// 读库失败会返回 error（而不是假装成功），调用方据此决定是放行还是拦截：
// 拿不到配置时保守起见按"默认值"处理由调用方决定，本方法不替业务做决定。
func (s *SystemSettingsService) Get() (*dto.AdminSystemSettings, error) {
	s.mu.RLock()
	if s.hasCache && s.cached != nil {
		cached := *s.cached
		s.mu.RUnlock()
		return &cached, nil
	}
	s.mu.RUnlock()

	configs, err := s.cfgRepo.FindAll()
	if err != nil {
		return nil, err
	}

	raw := ""
	for _, c := range configs {
		if c.Key == "system_settings" {
			raw = c.Value
			break
		}
	}

	settings := parseSystemSettings(raw)

	s.mu.Lock()
	s.cached = settings
	s.hasCache = true
	s.mu.Unlock()

	copied := *settings
	return &copied, nil
}

// Invalidate 丢弃缓存，下一次 Get 重新读库。后台保存设置后必须调用。
func (s *SystemSettingsService) Invalidate() {
	s.mu.Lock()
	s.cached = nil
	s.hasCache = false
	s.mu.Unlock()
}

// RSSEnabled 表示是否允许对外提供 RSS 订阅源。
//
// 读不到配置时按开启处理：RSS 是只读输出，误开着比误关着安全。
func (s *SystemSettingsService) RSSEnabled() (bool, error) {
	settings, err := s.Get()
	if err != nil {
		return true, err
	}
	return settings.RSS, nil
}

// CommentsEnabled 表示是否允许公开评论的读取与提交。
//
// 读不到配置时同样按开启处理，避免一次读库失败把全站评论功能关死。
func (s *SystemSettingsService) CommentsEnabled() (bool, error) {
	settings, err := s.Get()
	if err != nil {
		return true, err
	}
	return settings.Comments, nil
}

// BackupEnabled 表示是否允许后台执行备份。
//
// 读不到配置时按关闭处理：备份会占用磁盘与 IO，默认不放开更稳妥。
func (s *SystemSettingsService) BackupEnabled() (bool, error) {
	settings, err := s.Get()
	if err != nil {
		return false, err
	}
	return settings.Backup, nil
}

// marshalSettings 把系统设置序列化成落库文本。
func marshalSettings(settings *dto.AdminSystemSettings) (string, error) {
	if settings == nil {
		return "", errNilSettings
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

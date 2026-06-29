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
	cfgRepo *repository.SiteConfigRepository
}

// NewAdminSettingsService 创建 AdminSettingsService 实例。
func NewAdminSettingsService(cfgRepo *repository.SiteConfigRepository) *AdminSettingsService {
	return &AdminSettingsService{cfgRepo: cfgRepo}
}

// GetSettings 返回系统设置；未配置时返回默认值。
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

// UpdateSettings 更新系统设置。
func (s *AdminSettingsService) UpdateSettings(req dto.AdminSystemSettings) error {
	settingsJSON, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal system settings: %w", err)
	}

	return s.cfgRepo.BatchSave([]model.SiteConfig{
		{Key: "system_settings", Value: string(settingsJSON), Group: "system"},
	})
}

// parseSystemSettings 解析系统设置 JSON，失败时返回默认开启配置。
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

// defaultSystemSettings 返回默认系统设置。
func defaultSystemSettings() *dto.AdminSystemSettings {
	return &dto.AdminSystemSettings{
		SEO: dto.AdminSEOSettings{
			Title:       "~/dev/blog",
			Description: "Full-Stack Engineer",
			Keywords:    "blog, engineering, full-stack",
		},
		RSS:      true,
		Comments: true,
		Backup:   false,
	}
}

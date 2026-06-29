package model

// SiteConfig 站点配置模型（键值对形式）。
type SiteConfig struct {
	Base
	Key   string `gorm:"type:text;uniqueIndex:idx_site_configs_key" json:"key"`
	Value string `gorm:"type:text" json:"value"`
	Group string `gorm:"type:text;index:idx_site_configs_group" json:"group"`
}

// TableName 指定表名。
func (SiteConfig) TableName() string {
	return "site_configs"
}

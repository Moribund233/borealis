package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SiteConfigRepository 封装站点配置数据访问。
type SiteConfigRepository struct {
	db *gorm.DB
}

// NewSiteConfigRepository 创建 SiteConfigRepository 实例。
func NewSiteConfigRepository(db *gorm.DB) *SiteConfigRepository {
	return &SiteConfigRepository{db: db}
}

// FindAll 查询所有站点配置。
func (r *SiteConfigRepository) FindAll() ([]model.SiteConfig, error) {
	var configs []model.SiteConfig
	err := r.db.Find(&configs).Error
	return configs, err
}

// FindByGroup 按分组查询配置。
func (r *SiteConfigRepository) FindByGroup(group string) ([]model.SiteConfig, error) {
	var configs []model.SiteConfig
	err := r.db.Where("`group` = ?", group).Find(&configs).Error
	return configs, err
}

// FindByKey 按 key 查询单个配置。
func (r *SiteConfigRepository) FindByKey(key string) (*model.SiteConfig, error) {
	var config model.SiteConfig
	if err := r.db.Where("key = ?", key).First(&config).Error; err != nil {
		return nil, err
	}
	return &config, nil
}

// BatchSave 批量保存站点配置，key 冲突时更新 value 与 group。
func (r *SiteConfigRepository) BatchSave(configs []model.SiteConfig) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "group", "updated_at"}),
	}).Create(&configs).Error
}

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

// NewSiteConfigRepository 只保存连接，不验证表是否存在，也不发任何 SQL。
func NewSiteConfigRepository(db *gorm.DB) *SiteConfigRepository {
	return &SiteConfigRepository{db: db}
}

// FindAll 返回全部键值对配置，不排序；缺少某些 key 是正常状态，由上层补默认值。
func (r *SiteConfigRepository) FindAll() ([]model.SiteConfig, error) {
	var configs []model.SiteConfig
	err := r.db.Find(&configs).Error
	return configs, err
}

// FindByGroup 按 group 列精确筛选配置项，不排序、不分页。
//
// group 在 SQL 里是保留字，所以用反引号包起来；认 "site"、"stats" 这类约定字符串，
// 库里没有的 group 返回空切片而非错误。
func (r *SiteConfigRepository) FindByGroup(group string) ([]model.SiteConfig, error) {
	var configs []model.SiteConfig
	err := r.db.Where("`group` = ?", group).Find(&configs).Error
	return configs, err
}

// FindByKey 按主键式的 key 查单条配置；key 有唯一约束，最多命中一条。
//
// 缺少某个 key 是常态（上层补默认值），因此没查到时返回 gorm.ErrRecordNotFound
// 让调用方自己决定是回默认值还是当成配置损坏。
func (r *SiteConfigRepository) FindByKey(key string) (*model.SiteConfig, error) {
	var config model.SiteConfig
	if err := r.db.Where("key = ?", key).First(&config).Error; err != nil {
		return nil, err
	}
	return &config, nil
}

// BatchSave 批量写入站点配置，按 key 做 upsert。
//
// key 已存在时只覆盖 value、group 与 updated_at，id 与 created_at 保持原值；
// 整批在一个 INSERT 语句内完成，因此要么全部生效要么全部不生效。
// 入参为空切片时不做任何事。本方法不校验 group 的合法取值。
func (r *SiteConfigRepository) BatchSave(configs []model.SiteConfig) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "group", "updated_at"}),
	}).Create(&configs).Error
}

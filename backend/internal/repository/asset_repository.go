package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// AssetRepository 封装资源数据访问。
type AssetRepository struct {
	db *gorm.DB
}

// NewAssetRepository 创建 AssetRepository 实例。
func NewAssetRepository(db *gorm.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

// AssetAdminListQuery 封装管理员资源列表筛选参数。
type AssetAdminListQuery struct {
	Search   string
	MimeType string
	Sort     string
	Page     int
	PageSize int
}

// FindAllAdmin 查询管理员资源列表，支持搜索、MIME 类型筛选与分页。
func (r *AssetRepository) FindAllAdmin(q AssetAdminListQuery) ([]model.Asset, int64, error) {
	var assets []model.Asset
	var total int64

	query := r.db.Model(&model.Asset{})
	if q.Search != "" {
		like := "%" + q.Search + "%"
		query = query.Where("file_name LIKE ? OR file_key LIKE ?", like, like)
	}
	if q.MimeType != "" {
		query = query.Where("mime_type = ?", q.MimeType)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "created_at DESC"
	switch q.Sort {
	case "oldest":
		order = "created_at ASC"
	case "name":
		order = "file_name ASC"
	case "size":
		order = "size DESC"
	}

	offset := (q.Page - 1) * q.PageSize
	err := query.Order(order).Offset(offset).Limit(q.PageSize).Find(&assets).Error
	return assets, total, err
}

// FindByID 按 ID 查询资源。
func (r *AssetRepository) FindByID(id string) (*model.Asset, error) {
	var asset model.Asset
	if err := r.db.Where("id = ?", id).First(&asset).Error; err != nil {
		return nil, err
	}
	return &asset, nil
}

// FindByFileKey 按 file_key 查询资源。
func (r *AssetRepository) FindByFileKey(fileKey string) (*model.Asset, error) {
	var asset model.Asset
	if err := r.db.Where("file_key = ?", fileKey).First(&asset).Error; err != nil {
		return nil, err
	}
	return &asset, nil
}

// Create 创建资源记录。
func (r *AssetRepository) Create(asset *model.Asset) error {
	return r.db.Create(asset).Error
}

// Delete 删除资源记录。
func (r *AssetRepository) Delete(id string) error {
	return r.db.Delete(&model.Asset{}, "id = ?", id).Error
}

// ExistsByFileKey 检查指定 file_key 是否已存在。
func (r *AssetRepository) ExistsByFileKey(fileKey string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Asset{}).Where("file_key = ?", fileKey).Count(&count).Error
	return count > 0, err
}

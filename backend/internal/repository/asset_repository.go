package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// AssetRepository 封装资源数据访问。
type AssetRepository struct {
	db *gorm.DB
}

// NewAssetRepository 只把连接存进结构体，不建表、不校验表是否存在，也不发任何 SQL。
func NewAssetRepository(db *gorm.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

// AssetAdminListQuery 封装管理员资源列表筛选参数。
type AssetAdminListQuery struct {
	Search   string
	MimeType string
	// Kind 按用途筛选；空串表示不限。
	Kind     string
	Sort     string
	Page     int
	PageSize int
}

// FindAllAdmin 查询后台资源列表，支持搜索、MIME 类型、用途筛选与分页。
//
// 返回的 total 是筛选后、分页前的总数。Search 同时匹配原始文件名与 file_key；
// MimeType 是精确匹配而非前缀匹配，因此带参数的类型（如
// "text/markdown; charset=utf-8"）需要完整传入才能命中。
// Kind 同样是精确匹配，空串表示不限。
// sort 认 "oldest"、"name"、"size"，其余按上传时间倒序。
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
	if q.Kind != "" {
		query = query.Where("kind = ?", q.Kind)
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

// UpdateKind 修改资源的用途标记。
//
// 只改 kind 这一列，不触碰 updated_at 之外的东西（GORM 的 Update 会自动更新它）。
// id 不存在时影响 0 行、返回 nil，调用方需自行确认记录存在。
func (r *AssetRepository) UpdateKind(id string, kind model.AssetKind) error {
	return r.db.Model(&model.Asset{}).Where("id = ?", id).Update("kind", kind).Error
}

// FindByID 按主键查一条资源记录，查不到时原样返回 gorm.ErrRecordNotFound。
//
// 只查数据库，不保证磁盘上的文件还在；软删除的记录查不到。
func (r *AssetRepository) FindByID(id string) (*model.Asset, error) {
	var asset model.Asset
	if err := r.db.Where("id = ?", id).First(&asset).Error; err != nil {
		return nil, err
	}
	return &asset, nil
}

// FindByFileKey 按 file_key（UUID v7，无扩展名）查资源，用于静态文件访问时反查元数据。
//
// file_key 有唯一索引，最多命中一条；查不到时返回 gorm.ErrRecordNotFound。
func (r *AssetRepository) FindByFileKey(fileKey string) (*model.Asset, error) {
	var asset model.Asset
	if err := r.db.Where("file_key = ?", fileKey).First(&asset).Error; err != nil {
		return nil, err
	}
	return &asset, nil
}

// Create 插入一条资源记录，ID 与创建时间由模型钩子在内存中生成。
//
// file_key 唯一，重复插入返回唯一约束错误；不校验磁盘上是否真的存在对应文件。
func (r *AssetRepository) Create(asset *model.Asset) error {
	return r.db.Create(asset).Error
}

// Delete 删除资源记录。
//
// 只删数据库行，不碰磁盘上的文件：清理物理文件是 service 层的事，
// 直接调用本方法会留下无主文件。id 不存在时返回 nil。
func (r *AssetRepository) Delete(id string) error {
	return r.db.Delete(&model.Asset{}, "id = ?", id).Error
}

// ExistsByFileKey 判断 file_key 是否已被占用，上传前置校验用。
//
// 结果只在本次查询的瞬间有效，并发上传仍可能撞唯一索引；真正的兜底是插入时的
// 约束错误。查库本身出错时返回 (false, err)。
func (r *AssetRepository) ExistsByFileKey(fileKey string) (bool, error) {
	var count int64
	err := r.db.Model(&model.Asset{}).Where("file_key = ?", fileKey).Count(&count).Error
	return count > 0, err
}

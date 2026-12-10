package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// LabAppRepository 封装实验室应用数据访问。
type LabAppRepository struct {
	db *gorm.DB
}

// NewLabAppRepository 只保存连接，不建表、不校验表是否存在，也不发任何 SQL。
func NewLabAppRepository(db *gorm.DB) *LabAppRepository {
	return &LabAppRepository{db: db}
}

// LabAppListQuery 封装后台列表筛选参数。
type LabAppListQuery struct {
	// Search 同时匹配 slug 与名称。
	Search string
	// Enabled 为 nil 表示不按启用状态筛选（区分「不筛选」与「筛选未启用」）。
	Enabled *bool
	Page    int
	PageSize int
}

// FindPage 返回后台应用分页列表，按创建时间倒序。
//
// total 是筛选后、分页前的总数。Enabled 用指针是为了三态：nil 不筛选、
// true 只看已启用、false 只看未启用——用 bool 会把「不筛选」和「只看未启用」
// 混成同一个值。
func (r *LabAppRepository) FindPage(q LabAppListQuery) ([]model.LabApp, int64, error) {
	var apps []model.LabApp
	var total int64

	query := r.db.Model(&model.LabApp{})
	if q.Search != "" {
		like := "%" + q.Search + "%"
		query = query.Where("slug LIKE ? OR name LIKE ?", like, like)
	}
	if q.Enabled != nil {
		query = query.Where("enabled = ?", *q.Enabled)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (q.Page - 1) * q.PageSize
	err := query.Order("created_at DESC").Order("id").Offset(offset).Limit(q.PageSize).Find(&apps).Error
	return apps, total, err
}

// FindEnabled 返回全部已启用的应用，按创建时间倒序，供前台列表使用。
//
// 不分页：实验室的应用数量预期是个位数到几十个，前台列表还要整体渲染，
// 分页只会让前端多写一个翻页控件而不带来实际收益。
func (r *LabAppRepository) FindEnabled() ([]model.LabApp, error) {
	var apps []model.LabApp
	err := r.db.Where("enabled = ?", true).Order("created_at DESC").Find(&apps).Error
	return apps, err
}

// FindByID 按主键查一条记录，查不到时原样返回 gorm.ErrRecordNotFound。
func (r *LabAppRepository) FindByID(id string) (*model.LabApp, error) {
	var app model.LabApp
	if err := r.db.Where("id = ?", id).First(&app).Error; err != nil {
		return nil, err
	}
	return &app, nil
}

// FindBySlug 按 slug 查一条记录，供前台按路径挂载时反查。
func (r *LabAppRepository) FindBySlug(slug string) (*model.LabApp, error) {
	var app model.LabApp
	if err := r.db.Where("slug = ?", slug).First(&app).Error; err != nil {
		return nil, err
	}
	return &app, nil
}

// ExistsBySlug 判断 slug 是否已被占用，上传前置校验用。
//
// 结果只在本次查询瞬间有效，并发上传仍可能撞唯一索引；真正的兜底是插入时的
// 约束错误。
func (r *LabAppRepository) ExistsBySlug(slug string) (bool, error) {
	var count int64
	err := r.db.Model(&model.LabApp{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}

// Create 插入一条应用记录，ID 与时间由模型钩子生成。
//
// slug 有唯一约束，重复插入返回唯一约束错误。
func (r *LabAppRepository) Create(app *model.LabApp) error {
	return r.db.Create(app).Error
}

// Update 全量保存应用记录（用于改名称、描述、入口与启用状态）。
//
// 用 Save 而不是 Update：调用方传的是从库里读出的完整对象，整体覆盖语义清晰，
// 也不会因为零值字段（如 Enabled=false）被 GORM 的 Update 忽略掉。
func (r *LabAppRepository) Update(app *model.LabApp) error {
	return r.db.Save(app).Error
}

// Delete 软删除一条应用记录。
//
// 只删数据库行，不碰磁盘目录：清理产物是 service 层的事，
// 直接调用本方法会留下不再被任何记录引用的孤儿目录。
func (r *LabAppRepository) Delete(id string) error {
	return r.db.Delete(&model.LabApp{}, "id = ?", id).Error
}

// RestoreSoftDeleted 把某个 slug 上被软删除的记录恢复出来，并用 fresh 的
// 元信息覆盖它。
//
// 为什么需要这个方法：slug 上的唯一索引**不包含** deleted_at，所以一条软删除
// 的记录仍然占着那个 slug。不处理的话，删掉一个内置应用后重建同名记录会
// 一直撞唯一约束——表现是「目录里有文件、库里没有记录、日志也没有错误」。
//
// 保留原 id 与 created_at，只重置 deleted_at、name、entry_file、size 等字段：
// 恢复出来的是一条「重新登记」的记录，不应该获得全新身份（否则引用过它的
// 地方会突然指向一个不存在的 id）。
func (r *LabAppRepository) RestoreSoftDeleted(slug string, fresh *model.LabApp) error {
	var existing model.LabApp
	err := r.db.Unscoped().Where("slug = ?", slug).First(&existing).Error
	if err != nil {
		// 没有同名记录（含软删除），说明冲突来自别的地方，原样上抛。
		return err
	}
	if !existing.DeletedAt.Valid {
		// 记录是活的却没被应用层看到，属于状态异常，交给调用方报错。
		return gorm.ErrDuplicatedKey
	}

	return r.db.Unscoped().Model(&model.LabApp{}).
		Where("id = ?", existing.ID).
		Updates(map[string]any{
			"deleted_at": nil,
			"name":       fresh.Name,
			"entry_file": fresh.EntryFile,
			"size":       fresh.Size,
			"enabled":    fresh.Enabled,
		}).Error
}

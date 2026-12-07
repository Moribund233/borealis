package repository

import (
	"time"

	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// AdminRepository 封装管理员账号数据访问。
type AdminRepository struct {
	db *gorm.DB
}

// NewAdminRepository 只保存连接，不验证表是否存在，也不发任何 SQL。
func NewAdminRepository(db *gorm.DB) *AdminRepository {
	return &AdminRepository{db: db}
}

// FindByUsername 按用户名查管理员；用户名不存在时返回 gorm.ErrRecordNotFound。
//
// 调用方（登录流程）需要自己把 not found 与密码错误折叠成同一条提示，
// 否则存在与否会从错误信息里泄漏出去。
func (r *AdminRepository) FindByUsername(username string) (*model.Admin, error) {
	var admin model.Admin
	if err := r.db.Where("username = ?", username).First(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

// FindByID 按主键查管理员，返回完整实体（含 PasswordHash，调用方注意别外泄）。
//
// 查不到或已被软删除时返回 gorm.ErrRecordNotFound。刷新令牌与改密流程都依赖它
// 确认账号仍然存在。
func (r *AdminRepository) FindByID(id string) (*model.Admin, error) {
	var admin model.Admin
	if err := r.db.Where("id = ?", id).First(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

// UpdateLastLoginAt 只更新 last_login_at 一列，不碰 updated_at 等其它字段。
//
// id 不存在时 SQLite 影响 0 行但不报错，所以调用方无法据此判断账号是否还在。
func (r *AdminRepository) UpdateLastLoginAt(id string, t time.Time) error {
	return r.db.Model(&model.Admin{}).Where("id = ?", id).Update("last_login_at", t).Error
}

// UpdatePasswordHash 只替换 password_hash 一列，哈希的算法与盐由 service 层决定。
//
// 这里不校验哈希格式，也不吊销已签发的令牌——改密之后旧的访问/刷新令牌仍然有效。
func (r *AdminRepository) UpdatePasswordHash(id string, passwordHash string) error {
	return r.db.Model(&model.Admin{}).Where("id = ?", id).Update("password_hash", passwordHash).Error
}

// ExistsByUsername 查用户名是否已被占用，用户名有唯一索引所以是全表唯一判据。
//
// 软删除的账号仍算占用（唯一索引不区分 deleted_at），因此删号后同名不能再建。
// 用于前置提示，并发下仍可能被插入抢先，最终靠数据库约束。
func (r *AdminRepository) ExistsByUsername(username string) (bool, error) {
	var count int64
	if err := r.db.Model(&model.Admin{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ExistsByUsernameExceptID 与 ExistsByUsername 相同，但排除指定账号自身，供改名时使用。
func (r *AdminRepository) ExistsByUsernameExceptID(username, id string) (bool, error) {
	var count int64
	if err := r.db.Model(&model.Admin{}).
		Where("username = ? AND id <> ?", username, id).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// FindAll 返回全部未软删除的管理员，按创建时间升序排列。
//
// 管理员数量通常只有个位数，因此不分页；返回实体含 PasswordHash，调用方
// 必须经过 DTO 转换后再对外输出。
func (r *AdminRepository) FindAll() ([]model.Admin, error) {
	var admins []model.Admin
	err := r.db.Order("created_at ASC").Find(&admins).Error
	return admins, err
}

// Count 返回未软删除的管理员数量，启动时用 0 判断是否需要引导创建首个管理员。
//
// 已软删除的账号不计入，因此"删光了所有管理员"会重新触发引导流程。
func (r *AdminRepository) Count() (int64, error) {
	var count int64
	if err := r.db.Model(&model.Admin{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// Create 插入一条管理员记录。
//
// 主键与时间戳由模型钩子在内存中填好，调用返回后 admin 上已是最新值。
// 用户名重复会直接返回 SQLite 的唯一约束错误，不做预检查。
func (r *AdminRepository) Create(admin *model.Admin) error {
	return r.db.Create(admin).Error
}

// Update 用传入实体整体覆盖已有记录（Save 语义：按主键全字段更新）。
//
// 调用方必须先把完整实体读出来再改，只填少数字段会把其余列写成零值。
func (r *AdminRepository) Update(admin *model.Admin) error {
	return r.db.Save(admin).Error
}

// Delete 软删除管理员账号；id 不存在时影响 0 行且不报错。
//
// 软删除只打删除时间戳，被删账号仍占用用户名，同名账号无法再次创建。
func (r *AdminRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Admin{}).Error
}

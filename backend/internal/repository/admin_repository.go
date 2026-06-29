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

// NewAdminRepository 创建 AdminRepository 实例。
func NewAdminRepository(db *gorm.DB) *AdminRepository {
	return &AdminRepository{db: db}
}

// FindByUsername 按用户名查询管理员。
func (r *AdminRepository) FindByUsername(username string) (*model.Admin, error) {
	var admin model.Admin
	if err := r.db.Where("username = ?", username).First(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

// FindByID 按 ID 查询管理员。
func (r *AdminRepository) FindByID(id string) (*model.Admin, error) {
	var admin model.Admin
	if err := r.db.Where("id = ?", id).First(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

// UpdateLastLoginAt 更新管理员的最后登录时间。
func (r *AdminRepository) UpdateLastLoginAt(id string, t time.Time) error {
	return r.db.Model(&model.Admin{}).Where("id = ?", id).Update("last_login_at", t).Error
}

// UpdatePasswordHash 更新管理员密码哈希。
func (r *AdminRepository) UpdatePasswordHash(id string, passwordHash string) error {
	return r.db.Model(&model.Admin{}).Where("id = ?", id).Update("password_hash", passwordHash).Error
}

// ExistsByUsername 检查指定用户名是否已存在。
func (r *AdminRepository) ExistsByUsername(username string) (bool, error) {
	var count int64
	if err := r.db.Model(&model.Admin{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// Count 返回管理员账号总数。
func (r *AdminRepository) Count() (int64, error) {
	var count int64
	if err := r.db.Model(&model.Admin{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// Create 创建新管理员账号。
func (r *AdminRepository) Create(admin *model.Admin) error {
	return r.db.Create(admin).Error
}

// Update 更新管理员账号信息。
func (r *AdminRepository) Update(admin *model.Admin) error {
	return r.db.Save(admin).Error
}

// Delete 删除管理员账号。
func (r *AdminRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Admin{}).Error
}

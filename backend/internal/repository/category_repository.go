package repository

import (
	"github.com/molder/borealis/internal/model"
	"gorm.io/gorm"
)

// CategoryRepository 封装分类数据访问。
type CategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository 创建 CategoryRepository 实例。
func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// FindAll 查询所有分类。
func (r *CategoryRepository) FindAll() ([]model.Category, error) {
	var categories []model.Category
	err := r.db.Order("label ASC").Find(&categories).Error
	return categories, err
}

// FindByLabel 按名称查询分类。
func (r *CategoryRepository) FindByLabel(label string) (*model.Category, error) {
	var category model.Category
	if err := r.db.Where("label = ?", label).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

// Count 返回分类总数。
func (r *CategoryRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Category{}).Count(&count).Error
	return count, err
}

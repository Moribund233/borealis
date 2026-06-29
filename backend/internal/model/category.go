package model

// Category 分类模型，用于侧边栏分类和筛选。
type Category struct {
	Base
	Label string `gorm:"type:text;uniqueIndex:idx_categories_label" json:"label"`
	Color string `gorm:"type:text" json:"color"`
	Count int64  `json:"count"`
	IsNew bool   `json:"is_new"`
}

// TableName 指定表名。
func (Category) TableName() string {
	return "categories"
}

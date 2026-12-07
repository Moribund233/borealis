package dto

// AdminCategoryListItem 管理员分类列表项。
type AdminCategoryListItem struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Color string `json:"color"`
	Count int64  `json:"count"`
	IsNew bool   `json:"is_new"`
}

// AdminCategoryDetail 管理员分类详情，附带该分类下的文章数。
//
// Count 是分类行上冗余的展示字段（写入时固定），PostCount 才是实时统计。
// 两者分开保存，是因为前者是"侧边栏上写死的数字"，后者用于删除前的引用检查，
// 混用会让后台看到一个和实际文章数不一致的计数。
type AdminCategoryDetail struct {
	AdminCategoryListItem
	PostCount int64 `json:"post_count"`
}

// AdminCategoryListRequest 管理员分类列表查询参数。
type AdminCategoryListRequest struct {
	Search   string `form:"search"`
	Sort     string `form:"sort"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

// AdminCategoryPagination 管理员分类分页响应。
type AdminCategoryPagination struct {
	List  []AdminCategoryListItem `json:"list"`
	Total int64                   `json:"total"`
	Page  int                     `json:"page"`
	Size  int                     `json:"size"`
}

// CreateCategoryRequest 创建分类请求。
type CreateCategoryRequest struct {
	Label string `json:"label" binding:"required"`
	Color string `json:"color"`
	IsNew bool   `json:"is_new"`
}

// UpdateCategoryRequest 更新分类请求（全量覆盖）。
type UpdateCategoryRequest struct {
	Label string `json:"label" binding:"required"`
	Color string `json:"color"`
	IsNew bool   `json:"is_new"`
}

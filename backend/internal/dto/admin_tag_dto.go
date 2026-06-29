package dto

// AdminTagListItem 管理员标签列表项。
type AdminTagListItem struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	ClassName string `json:"class_name"`
	Color     string `json:"color"`
}

// AdminTagDetail 管理员标签详情。
type AdminTagDetail struct {
	AdminTagListItem
	PostCount    int64 `json:"post_count"`
	ProjectCount int64 `json:"project_count"`
}

// AdminTagListRequest 管理员标签列表查询参数。
type AdminTagListRequest struct {
	Search   string `form:"search"`
	Sort     string `form:"sort"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

// AdminTagPagination 管理员标签分页响应。
type AdminTagPagination struct {
	List  []AdminTagListItem `json:"list"`
	Total int64              `json:"total"`
	Page  int                `json:"page"`
	Size  int                `json:"size"`
}

// CreateTagRequest 创建标签请求。
type CreateTagRequest struct {
	Label     string `json:"label" binding:"required"`
	ClassName string `json:"class_name"`
	Color     string `json:"color"`
}

// UpdateTagRequest 更新标签请求。
type UpdateTagRequest struct {
	Label     string `json:"label" binding:"required"`
	ClassName string `json:"class_name"`
	Color     string `json:"color"`
}

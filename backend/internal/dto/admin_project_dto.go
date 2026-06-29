package dto

// AdminProjectTag 项目关联标签的精简信息。
type AdminProjectTag struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// AdminProjectLink 项目外部链接 DTO。
type AdminProjectLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// AdminProjectListItem 管理员项目列表项。
type AdminProjectListItem struct {
	ID           string             `json:"id"`
	Slug         string             `json:"slug"`
	Name         string             `json:"name"`
	Description  string             `json:"description"`
	Stars        int64              `json:"stars"`
	Language     string             `json:"language"`
	LangColor    string             `json:"lang_color"`
	Icon         string             `json:"icon"`
	IconGradient string             `json:"icon_gradient"`
	Featured     bool               `json:"featured"`
	UpdatedAt    string             `json:"updated_at"`
	Tags         []AdminProjectTag  `json:"tags"`
	Links        []AdminProjectLink `json:"links"`
}

// AdminProjectDetail 管理员项目详情。
type AdminProjectDetail struct {
	AdminProjectListItem
	CategoryID string `json:"category_id"`
}

// AdminProjectListRequest 管理员项目列表查询参数。
type AdminProjectListRequest struct {
	Search   string `form:"search"`
	Language string `form:"language"`
	Featured string `form:"featured"`
	Tag      string `form:"tag"`
	Sort     string `form:"sort"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

// AdminProjectPagination 管理员项目分页响应。
type AdminProjectPagination struct {
	List  []AdminProjectListItem `json:"list"`
	Total int64                  `json:"total"`
	Page  int                    `json:"page"`
	Size  int                    `json:"size"`
}

// CreateProjectRequest 创建项目请求。
type CreateProjectRequest struct {
	Name         string             `json:"name" binding:"required"`
	Slug         string             `json:"slug"`
	Description  string             `json:"description"`
	Stars        int64              `json:"stars"`
	Language     string             `json:"language"`
	LangColor    string             `json:"lang_color"`
	Icon         string             `json:"icon"`
	IconGradient string             `json:"icon_gradient"`
	Featured     bool               `json:"featured"`
	Links        []AdminProjectLink `json:"links"`
	CategoryID   string             `json:"category_id"`
	TagIDs       []string           `json:"tag_ids"`
}

// UpdateProjectRequest 更新项目请求。
type UpdateProjectRequest struct {
	Name         string             `json:"name" binding:"required"`
	Slug         string             `json:"slug"`
	Description  string             `json:"description"`
	Stars        int64              `json:"stars"`
	Language     string             `json:"language"`
	LangColor    string             `json:"lang_color"`
	Icon         string             `json:"icon"`
	IconGradient string             `json:"icon_gradient"`
	Featured     bool               `json:"featured"`
	Links        []AdminProjectLink `json:"links"`
	CategoryID   string             `json:"category_id"`
	TagIDs       []string           `json:"tag_ids"`
}

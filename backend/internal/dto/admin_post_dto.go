package dto

import "time"

// AdminPostTag 文章关联标签的精简信息。
type AdminPostTag struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// AdminPostListItem 管理员文章列表项。
type AdminPostListItem struct {
	ID        string         `json:"id"`
	Slug      string         `json:"slug"`
	Num       string         `json:"num"`
	Title     string         `json:"title"`
	Excerpt   string         `json:"excerpt"`
	Date      string         `json:"date"`
	ReadTime  string         `json:"read_time"`
	Status    string         `json:"status"`
	Featured  bool           `json:"featured"`
	Topped    bool           `json:"topped"`
	Views     int64          `json:"views"`
	CoverURL  string         `json:"cover_url"`
	Tags      []AdminPostTag `json:"tags"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
}

// AdminPostDetail 管理员文章详情。
type AdminPostDetail struct {
	AdminPostListItem
	Content    string `json:"content"`
	CategoryID string `json:"category_id"`
}

// AdminPostListRequest 管理员文章列表查询参数。
type AdminPostListRequest struct {
	Search   string `form:"search"`
	Status   string `form:"status"`
	Tag      string `form:"tag"`
	DateFrom string `form:"date_from"`
	DateTo   string `form:"date_to"`
	Sort     string `form:"sort"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

// AdminPostPagination 管理员文章分页响应。
type AdminPostPagination struct {
	List  []AdminPostListItem `json:"list"`
	Total int64               `json:"total"`
	Page  int                 `json:"page"`
	Size  int                 `json:"size"`
}

// CreatePostRequest 创建文章请求。
type CreatePostRequest struct {
	Title      string   `json:"title" binding:"required"`
	Slug       string   `json:"slug"`
	Num        string   `json:"num"`
	Excerpt    string   `json:"excerpt"`
	Content    string   `json:"content"`
	Date       string   `json:"date"`
	ReadTime   string   `json:"read_time"`
	Status     string   `json:"status"`
	Featured   bool     `json:"featured"`
	Topped     bool     `json:"topped"`
	CoverURL   string   `json:"cover_url"`
	CategoryID string   `json:"category_id"`
	TagIDs     []string `json:"tag_ids"`
}

// UpdatePostRequest 更新文章请求。
type UpdatePostRequest struct {
	Title      string   `json:"title" binding:"required"`
	Slug       string   `json:"slug"`
	Num        string   `json:"num"`
	Excerpt    string   `json:"excerpt"`
	Content    string   `json:"content"`
	Date       string   `json:"date"`
	ReadTime   string   `json:"read_time"`
	Status     string   `json:"status"`
	Featured   bool     `json:"featured"`
	Topped     bool     `json:"topped"`
	CoverURL   string   `json:"cover_url"`
	CategoryID string   `json:"category_id"`
	TagIDs     []string `json:"tag_ids"`
}

// AdminPostActionRequest 文章状态操作请求（如发布/置顶）。
type AdminPostActionRequest struct {
	// 预留字段，当前各操作通过 URL 路径区分，无需 body。
}

// ToModelDate 把 yyyy-MM-dd 字符串转成 *time.Time（UTC 零点）。
//
// 空串与格式错误都返回 nil，不返回 error——调用方无法区分"没填日期"和"填错了"，
// 两种情况下文章都会落成没有日期。解析出的时间位于 UTC，按日期展示时不要再用
// 本地时区做偏移。
func ToModelDate(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}

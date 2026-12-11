package dto

// CreateLabCommentRequest 提交一条实验室气泡评论。
//
// author 是客户端生成的匿名标识（如「游客 a3f2」），后端不校验真实性，
// 与文章匿名评论保持同样的边界；正文限制长度，避免单条请求撑大列表。
type CreateLabCommentRequest struct {
	Slug    string `json:"slug" binding:"required,max=100"`
	Author  string `json:"author" binding:"required,max=100"`
	Content string `json:"content" binding:"required,max=10000"`
}

// LabCommentItem 公开气泡评论条目。
type LabCommentItem struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Author    string `json:"author"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

// LabCommentListResult 公开气泡评论列表响应。
type LabCommentListResult struct {
	List  []LabCommentItem `json:"list"`
	Total int64            `json:"total"`
}

// AdminLabCommentItem 后台气泡评论列表项。
type AdminLabCommentItem struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Author    string `json:"author"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

// AdminLabCommentListRequest 后台气泡评论筛选参数。
type AdminLabCommentListRequest struct {
	Slug     string `form:"slug"`
	Search   string `form:"search"`
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
}

// AdminLabCommentPagination 后台气泡评论分页响应。
type AdminLabCommentPagination struct {
	List  []AdminLabCommentItem `json:"list"`
	Total int64                 `json:"total"`
	Page  int                   `json:"page"`
	Size  int                   `json:"size"`
}

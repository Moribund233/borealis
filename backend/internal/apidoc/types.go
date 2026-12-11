// Package apidoc 把后端 HTTP 契约描述成 OpenAPI 3.1 文档。
//
// 契约的唯一事实来源是 Go 类型：本包登记每条路由的请求/响应结构体，
// 由 swaggest/openapi-go 反射成 spec，再经 cmd/openapi 导出 openapi.json，
// 前端用 openapi-typescript 生成 schema.ts。因此改 DTO 就是改契约，无需维护注释。
package apidoc

import "mime/multipart"

// Envelope 是 pkg/response.Response 的泛型化版本，只用于描述响应体。
//
// 业务代码仍然返回 pkg/response.Response，两者字段名与语义必须保持一致；
// 之所以不直接反射 Response，是因为它的 Data 是 interface{}，反射出来只能是空 schema。
type Envelope[T any] struct {
	Code    int    `json:"code" description:"业务状态码，0 表示成功"`
	Message string `json:"message" description:"提示信息"`
	Data    T      `json:"data,omitempty" description:"业务数据"`
}

// Ack 描述只有 code/message、没有 data 的成功响应（如 logout、各类 action）。
type Ack struct {
	Code    int    `json:"code" description:"业务状态码，0 表示成功"`
	Message string `json:"message" description:"提示信息"`
}

// ErrorBody 描述错误响应体。pkg/response 保证错误时 data 恒为 null。
type ErrorBody struct {
	Code    int    `json:"code" description:"业务状态码，与 HTTP 状态码一致"`
	Message string `json:"message" description:"错误信息"`
	Data    any    `json:"data" description:"恒为 null"`
}

// HealthStatus 对应 handler/health.go 里组装的 gin.H。
type HealthStatus struct {
	Status   string `json:"status" description:"固定为 ok"`
	Name     string `json:"name" description:"实例名"`
	Database string `json:"database" description:"ok 或 unhealthy"`
	Error    string `json:"error,omitempty" description:"数据库不可用时的原因"`
}

// UploadRequest 对应 multipart/form-data 上传，字段名与 handler 兼容逻辑一致。
type UploadRequest struct {
	Files []*multipart.FileHeader `formData:"files" description:"待上传的文件列表"`
	File  *multipart.FileHeader   `formData:"file" description:"单个文件（与 files 二选一）"`
	Kind  string                  `formData:"kind" description:"资源用途：general（默认）或 wallpaper"`
}

// IDPath 是只带路径参数的请求，用于 GET/DELETE /:id 这类没有 body 的端点。
type IDPath struct {
	ID string `path:"id" description:"资源 ID"`
}

// LabAppUploadRequest 对应实验室应用的 zip 包上传（multipart/form-data）。
//
// slug 留空时由服务端从 name 派生；产物本身不参与契约，只有元信息会被记录。
type LabAppUploadRequest struct {
	File        *multipart.FileHeader `formData:"file" description:"应用 zip 包（入口文件通常为 index.html）"`
	Slug        string                `formData:"slug" description:"URL 段与目录名，只允许小写字母、数字与连字符；留空时由 name 派生"`
	Name        string                `formData:"name" description:"应用名称"`
	Description string                `formData:"description" description:"一句话说明，可为空"`
}

// SlugPath 是公开面按 slug 访问的路径参数。
type SlugPath struct {
	Slug string `path:"slug" description:"资源 slug"`
}

// FileNamePath 是备份文件下载/删除的路径参数。
type FileNamePath struct {
	FileName string `path:"fileName" description:"备份文件名"`
}

// PostListQuery 对应 handler/api.go 的 ListPosts 读取的 query 参数。
//
// Category 与 Tag 都按**名称**过滤（categories.label / tags.label），与前台
// 菜单卡片、筛选条上展示的文案一致，前端不需要再查一次 ID。
type PostListQuery struct {
	Category string `form:"category" description:"按分类名过滤"`
	Tag      string `form:"tag" description:"按标签过滤"`
	Sort     string `form:"sort" enum:"latest,oldest,popular,title" default:"latest" description:"排序方式，非法值按 latest 处理"`
	Page     int    `form:"page" minimum:"1" default:"1"`
	Size     int    `form:"size" maximum:"100" default:"10"`
}

// ProjectListQuery 对应 handler/api.go 的 ListProjects。
type ProjectListQuery struct {
	Language string `form:"language" description:"按语言过滤"`
	Page     int    `form:"page" minimum:"1" default:"1"`
	Size     int    `form:"size" maximum:"100" default:"10"`
}

// LabAppListQuery 对应 handler/lab_handler.go 的 ListApps。
type LabAppListQuery struct {
	Q    string `form:"q" description:"按 slug 或名称模糊搜索"`
	Slug string `form:"slug" description:"按 slug 精确匹配，供应用宿主页反查入口文件"`
	Page int    `form:"page" minimum:"1" default:"1"`
	Size int    `form:"size" minimum:"1" maximum:"100" default:"12"`
}

// LabCommentListQuery 对应 handler/lab_comment_handler.go 的 List。
type LabCommentListQuery struct {
	Slug string `form:"slug" description:"实验室应用 slug，必填" required:"true"`
}

// SearchQuery 对应 handler/search_handler.go 的 SearchPosts。
type SearchQuery struct {
	Query string `form:"q" description:"搜索关键词"`
	Page  int    `form:"page" minimum:"1" default:"1"`
	Size  int    `form:"size" minimum:"1" maximum:"100" default:"10"`
}

// RelatedQuery 同时带路径参数与 query 参数。
type RelatedQuery struct {
	Slug  string `path:"slug" description:"文章 slug"`
	Limit int    `form:"limit" minimum:"1" maximum:"20" default:"4" description:"相关文章数量"`
}

// SlugCommentQuery 是 /posts/:slug/comments 的参数（该端点只有路径参数）。
type SlugCommentQuery struct {
	Slug string `path:"slug" description:"文章 slug"`
}

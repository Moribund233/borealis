package dto

// LabAppItem 是实验室应用的公开条目。
//
// 刻意不暴露 uploaded_by、go_version、size 这些运维信息：公开侧只需要展示
// 名称、描述与挂载地址，响应面越小越好。需要看元信息的是后台，用 AdminLabAppItem。
type LabAppItem struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// EntryFile 是相对 <slug> 目录的入口页路径，前台据此拼出 iframe 的 src。
	EntryFile string `json:"entry_file"`
}

// LabAppPagination 实验室应用的公开分页列表。
//
// Total 是筛选后、分页前的总数，前端据此计算页数。
type LabAppPagination struct {
	List  []LabAppItem `json:"list"`
	Total int64        `json:"total"`
	Page  int          `json:"page"`
	Size  int          `json:"size"`
}

// AdminLabAppItem 是后台应用列表/详情项，比公开条目多出运维字段。
type AdminLabAppItem struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	EntryFile   string `json:"entry_file"`
	// GoVersion 是上传时解析出的 wasm 产物 Go 版本，用于排查版本不匹配。
	GoVersion string `json:"go_version"`
	// Size 是解压后的总字节数。
	Size      int64  `json:"size"`
	UploadedBy string `json:"uploaded_by"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// AdminLabAppPagination 后台应用分页响应。
type AdminLabAppPagination struct {
	List  []AdminLabAppItem `json:"list"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

// AdminLabAppListRequest 后台应用列表查询参数。
type AdminLabAppListRequest struct {
	Search   string `form:"search"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	// Enabled 用字符串而非 bool：需要区分「不筛选」与「筛选未启用」，
	// 空串表示不筛选，取值认 "true"/"false"。
	Enabled string `form:"enabled"`
}

// AdminLabAppUpdateRequest 修改应用元信息与启用状态。
//
// 全部字段用指针，以区分「不修改」与「改成零值」——Enabled 尤其重要：
// 用 bool 的话，「只想改名」的请求会顺带把应用停用掉。
//
// 不允许通过本接口改动 slug 与产物：slug 是目录名与 URL 段，改了会让磁盘目录
// 与记录脱节；换产物应当重新上传。
type AdminLabAppUpdateRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	EntryFile   *string `json:"entry_file"`
	Enabled     *bool   `json:"enabled"`
}

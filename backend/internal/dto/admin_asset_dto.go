package dto

// AdminAssetItem 管理员资源列表/详情项。
type AdminAssetItem struct {
	ID          string `json:"id"`
	FileName    string `json:"file_name"`
	FileKey     string `json:"file_key"`
	URL         string `json:"url"`
	MimeType    string `json:"mime_type"`
	Size        int64  `json:"size"`
	StorageType string `json:"storage_type"`
	UploadedBy  string `json:"uploaded_by"`
	CreatedAt   string `json:"created_at"`
	// Kind 是资源用途（general / wallpaper）。存量数据为 general。
	Kind string `json:"kind"`
}

// AdminAssetPagination 管理员资源分页响应。
type AdminAssetPagination struct {
	List  []AdminAssetItem `json:"list"`
	Total int64            `json:"total"`
	Page  int              `json:"page"`
	Size  int              `json:"size"`
}

// AdminAssetListRequest 管理员资源列表查询参数。
type AdminAssetListRequest struct {
	Search   string `form:"search"`
	MimeType string `form:"mime_type"`
	Sort     string `form:"sort"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	// Kind 按用途筛选（general / wallpaper）；空串表示不限。
	// 非法值不报错而是当作不限——与其它列表的筛选口径一致。
	Kind string `form:"kind"`
}

// AdminAssetUpdateRequest 修改资源元信息。
//
// 目前只支持改用途：把已上传的图片标记为壁纸（或改回通用资源），
// 不需要为了换个分类重新上传。文件名、URL 等由上传流程决定，不允许改。
type AdminAssetUpdateRequest struct {
	Kind string `json:"kind" binding:"required"`
}

// WallpaperItem 是公开壁纸列表的条目。
//
// 刻意只保留渲染必需的三个字段：公开接口不暴露 uploaded_by、file_key、
// storage_type 这些后台信息，响应面越小越好。
type WallpaperItem struct {
	ID   string `json:"id"`
	URL  string `json:"url"`
	Name string `json:"name"`
}

// AdminAssetRef 一条引用某资源的记录。
//
// Kind 是引用方的资源类型（post / project / site），ID 与 Title 供前端跳转与
// 展示；Title 取文章标题、项目名或配置键名，取不到时留空。
type AdminAssetRef struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Title string `json:"title"`
}

// AdminAssetRefs 某资源被哪些内容引用。
//
// Total 等于 len(List)，单独给出是为了让前端不必先判空再取长度。
// List 恒为非 nil 切片，无引用时是 []，前端可以直接渲染"未被引用"。
type AdminAssetRefs struct {
	AssetID string          `json:"asset_id"`
	URL     string          `json:"url"`
	Total   int             `json:"total"`
	List    []AdminAssetRef `json:"list"`
}

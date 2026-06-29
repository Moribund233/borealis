package dto

// AdminAssetItem 管理员资源列表/详情项。
type AdminAssetItem struct {
	ID         string `json:"id"`
	FileName   string `json:"file_name"`
	FileKey    string `json:"file_key"`
	URL        string `json:"url"`
	MimeType   string `json:"mime_type"`
	Size       int64  `json:"size"`
	StorageType string `json:"storage_type"`
	UploadedBy string `json:"uploaded_by"`
	CreatedAt  string `json:"created_at"`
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
}

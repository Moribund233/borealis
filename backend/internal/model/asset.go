package model

// StorageType 表示资源存储位置。
type StorageType string

const (
	StorageTypeLocal StorageType = "local"
	StorageTypeS3    StorageType = "s3"
)

// Asset 上传资源模型（图片、附件等）。
type Asset struct {
	Base
	FileName    string      `gorm:"type:text" json:"file_name"`
	FileKey     string      `gorm:"type:text;index:idx_assets_file_key" json:"file_key"`
	URL         string      `gorm:"type:text" json:"url"`
	MimeType    string      `gorm:"type:text;index:idx_assets_mime_type" json:"mime_type"`
	Size        int64       `json:"size"`
	StorageType StorageType `gorm:"type:text" json:"storage_type"`
	UploadedBy  string      `gorm:"type:text" json:"uploaded_by"`
}

// TableName 指定表名。
func (Asset) TableName() string {
	return "assets"
}

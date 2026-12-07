package model

// StorageType 表示资源存储位置。
type StorageType string

const (
	StorageTypeLocal StorageType = "local"
	StorageTypeS3    StorageType = "s3"
)

// AssetKind 表示资源用途。
//
// 区分用途是为了让壁纸能从同一个资源库里筛出来：壁纸和文章封面走同一套上传、
// 存储与引用计数，只有"它是拿来当背景的"这一点不同，没必要另开一张表。
//
// 前台选哪张壁纸、是否启用等偏好存在浏览器本地（localStorage），后端只负责
// 提供候选列表——所以这里没有"当前壁纸"这种字段，只有用途分类。
type AssetKind string

const (
	// AssetKindGeneral 是通用资源：文章封面、项目图标、附件等。
	AssetKindGeneral AssetKind = "general"
	// AssetKindWallpaper 是壁纸，供前台壁纸选择器使用。
	AssetKindWallpaper AssetKind = "wallpaper"
)

// IsValid 判断用途值是否被支持。
//
// 空值视为 general：调用方没传用途时按通用资源处理，与列默认值一致。
func (k AssetKind) IsValid() bool {
	switch k {
	case "", AssetKindGeneral, AssetKindWallpaper:
		return true
	default:
		return false
	}
}

// Normalize 把空值收敛成 general，其余原样返回。
//
// 不做合法性判断（那是 IsValid 的事）：非法值应当由调用方报错，
// 静默改成 general 会让拼错的 kind 悄悄落到错误的分类里。
func (k AssetKind) Normalize() AssetKind {
	if k == "" {
		return AssetKindGeneral
	}
	return k
}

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
	// Kind 是资源用途，见 AssetKind。列默认 'general'，存量数据无需回填。
	Kind AssetKind `gorm:"type:text;not null;default:general" json:"kind"`
}

// TableName 指定表名。
func (Asset) TableName() string {
	return "assets"
}

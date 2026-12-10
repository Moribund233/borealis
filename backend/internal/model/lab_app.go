package model

// LabApp 是实验室里挂载的一个 WebAssembly 应用。
//
// 应用由管理员以 zip 包上传，解压到 <LabAppsDir>/<Slug>/ 下，前台通过
// /lab/<Slug>/ 访问。数据库只存元信息，不存产物本身——产物是文件，
// 备份与迁移按目录处理（见 README 的 data 目录说明）。
//
// 为什么 enabled 默认 false：上传的代码会在站点域名下执行（同源 iframe），
// 而 wasm 里可以发起任意 fetch。默认不上线，让「上传」与「上线」成为两个
// 需要分别确认的动作。
type LabApp struct {
	Base
	// Slug 同时是目录名与 URL 段，只允许小写字母、数字与连字符。
	Slug string `gorm:"type:text;uniqueIndex:idx_lab_apps_slug" json:"slug"`
	Name string `gorm:"type:text;not null" json:"name"`
	// Description 是前台列表上的一句话说明，可为空。
	Description string `gorm:"type:text" json:"description"`
	// Enabled 控制前台是否展示与挂载。
	Enabled bool `gorm:"not null;default:false;index:idx_lab_apps_enabled" json:"enabled"`
	// EntryFile 是应用入口页相对路径，默认 index.html；允许指向子目录。
	EntryFile string `gorm:"type:text;not null;default:index.html" json:"entry_file"`
	// GoVersion 是上传时从 wasm 二进制里解析出的 Go 版本。
	//
	// 它唯一的作用是排查「wasm 与 wasm_exec.js 版本不匹配」——这类错误在浏览器里
	// 表现为难以定位的运行时异常，留下版本号至少能让管理员看出问题出在哪。
	GoVersion string `gorm:"type:text" json:"go_version"`
	// Size 是解压后的总字节数。
	Size int64 `gorm:"not null;default:0" json:"size"`
	// UploadedBy 是上传者的管理员 id，用于审计。
	UploadedBy string `gorm:"type:text" json:"uploaded_by"`
}

// TableName 指定表名。
func (LabApp) TableName() string {
	return "lab_apps"
}

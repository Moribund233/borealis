package dto

// BackupItem 备份列表项。
type BackupItem struct {
	FileName  string `json:"fileName"`
	FileSize  int64  `json:"fileSize"`
	CreatedAt string `json:"createdAt"`
}

// BackupRestoreResult 备份恢复的结果。
//
// SafetyBackup 是恢复前自动生成的当前库副本：恢复是整体覆盖，出错时只能靠它退回去，
// 所以必须把文件名回给操作者，而不是静默留在磁盘上。
type BackupRestoreResult struct {
	RestoredFrom   string   `json:"restoredFrom"`
	SafetyBackup   string   `json:"safetyBackup"`
	RestoredTables []string `json:"restoredTables"`
}

// ExportData 导出数据结构。
type ExportData struct {
	Posts    []PostExport    `json:"posts"`
	Projects []ProjectExport `json:"projects"`
	Tags     []TagExport     `json:"tags"`
	Comments []CommentExport `json:"comments"`
}

// PostExport 导出的文章。
type PostExport struct {
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Status   string `json:"status"`
	Featured bool   `json:"featured"`
}

// ProjectExport 导出的项目。
type ProjectExport struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Language    string `json:"language"`
	Featured    bool   `json:"featured"`
}

// TagExport 导出的标签。
type TagExport struct {
	Label     string `json:"label"`
	ClassName string `json:"className"`
}

// CommentExport 导出的评论。
type CommentExport struct {
	PostID      string `json:"postId"`
	Author      string `json:"author"`
	Content     string `json:"content"`
	IsApproved  bool   `json:"isApproved"`
	ParentID    string `json:"parentId"`
	ReplyTo     string `json:"replyTo"`
	IsWebmaster bool   `json:"isWebmaster"`
}

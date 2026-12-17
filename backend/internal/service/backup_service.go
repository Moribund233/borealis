package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// AdminBackupService 处理数据备份与导出业务逻辑。
type AdminBackupService struct {
	db          *gorm.DB
	backupDir   string
	postRepo    *repository.PostRepository
	projectRepo *repository.ProjectRepository
	tagRepo     *repository.TagRepository
	commentRepo *repository.CommentRepository
	// cache 供恢复后整体失效公开缓存；为 nil 时跳过（只影响缓存新鲜度）。
	cache *SiteCache
}

// NewAdminBackupService 绑定依赖并返回 AdminBackupService 实例，自身不发起 IO。
//
// cache 只用于恢复后的缓存失效，传 nil 时恢复仍然可用，只是公开接口可能短暂
// 读到恢复前的旧缓存（直到 TTL 过期）。
func NewAdminBackupService(
	db *gorm.DB,
	backupDir string,
	postRepo *repository.PostRepository,
	projectRepo *repository.ProjectRepository,
	tagRepo *repository.TagRepository,
	commentRepo *repository.CommentRepository,
	cache *SiteCache,
) *AdminBackupService {
	return &AdminBackupService{
		db:          db,
		backupDir:   backupDir,
		postRepo:    postRepo,
		projectRepo: projectRepo,
		tagRepo:     tagRepo,
		commentRepo: commentRepo,
		cache:       cache,
	}
}

// CreateBackup 用 SQLite 的 VACUUM INTO 生成一份一致快照，返回备份元信息。
//
// 相比直接复制数据库文件，VACUUM INTO 会在读事务里生成快照，服务运行期间有写入
// 也不会拷到半条事务；它同样适用于内存库与 WAL 模式。文件名带纳秒，连续调用不会
// 因为落在同一秒而互相覆盖。备份目录不存在时会被创建。
func (s *AdminBackupService) CreateBackup() (*dto.BackupItem, error) {
	if err := os.MkdirAll(s.backupDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create backup directory: %w", err)
	}

	now := time.Now()
	backupName := fmt.Sprintf("borealis-backup-%s.db", now.Format("2006-01-02-150405.000000000"))
	backupPath := filepath.Join(s.backupDir, backupName)

	if err := s.db.Exec("VACUUM INTO ?", backupPath).Error; err != nil {
		return nil, fmt.Errorf("failed to create backup: %w", err)
	}

	info, err := os.Stat(backupPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat backup file: %w", err)
	}

	return &dto.BackupItem{
		FileName:  backupName,
		FileSize:  info.Size(),
		CreatedAt: now.Format("2006-01-02 15:04:05"),
	}, nil
}

// ListBackups 列出备份目录下的所有普通文件，按 CreatedAt 字符串倒序。
//
// 不按扩展名或文件名过滤：备份目录里手放进去的任意文件都会被当成备份列出来，
// 因为 CreatedAt 取自文件的 mtime 而非文件名里的时间。目录不存在时会先创建，
// 因此首次调用恒为空列表而不是报错。单个文件取不到 info 时静默跳过，不影响其余
// 条目；整体读目录失败才返回 error。空目录返回 nil 切片（不是空切片）。
func (s *AdminBackupService) ListBackups() ([]dto.BackupItem, error) {
	if err := os.MkdirAll(s.backupDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create backup directory: %w", err)
	}

	entries, err := os.ReadDir(s.backupDir)
	if err != nil {
		return nil, fmt.Errorf("failed to list backups: %w", err)
	}

	var backups []dto.BackupItem
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		backups = append(backups, dto.BackupItem{
			FileName:  entry.Name(),
			FileSize:  info.Size(),
			CreatedAt: info.ModTime().Format("2006-01-02 15:04:05"),
		})
	}

	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt > backups[j].CreatedAt
	})

	return backups, nil
}

// GetBackupPath 把文件名解析成备份目录下的绝对路径，供下载使用。
//
// 做两层路径穿越防护：先拒绝含 ".." 的文件名，再用 filepath.Rel 确认解析结果
// 仍在备份目录内。**不检查文件是否真实存在**，因此本方法返回成功不代表可以
// 下载，打开文件时的错误由调用方处理。校验失败返回的错误信息可直接展示给用户。
func (s *AdminBackupService) GetBackupPath(fileName string) (string, error) {
	if fileName == "" || containsPathTraversal(fileName) {
		return "", fmt.Errorf("invalid backup file name")
	}
	backupPath := filepath.Join(s.backupDir, fileName)
	absPath, err := filepath.Abs(backupPath)
	if err != nil {
		return "", err
	}
	absDir, err := filepath.Abs(s.backupDir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absDir, absPath)
	if err != nil {
		return "", err
	}
	if rel == ".." || filepath.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid backup file name")
	}
	return absPath, nil
}

// ExportData 汇总文章、项目、标签与评论，组装成可序列化的导出结构。
//
// 只导出展示与重建内容所需的部分字段，不含 ID、时间戳、标签关联等——因此这份
// 数据是给人看的快照，不能直接回灌恢复。评论里的 PostID 是内部 UUID，脱离原库
// 没有意义。任一表查询失败即整体返回错误，不做部分导出。
func (s *AdminBackupService) ExportData() (*dto.ExportData, error) {
	export := &dto.ExportData{}

	// 导出文章
	var posts []model.Post
	if err := s.db.Find(&posts).Error; err != nil {
		return nil, fmt.Errorf("failed to export posts: %w", err)
	}
	for _, p := range posts {
		export.Posts = append(export.Posts, dto.PostExport{
			Slug:     p.Slug,
			Title:    p.Title,
			Content:  p.Content,
			Status:   string(p.Status),
			Featured: p.Featured,
		})
	}

	// 导出项目
	var projects []model.Project
	if err := s.db.Find(&projects).Error; err != nil {
		return nil, fmt.Errorf("failed to export projects: %w", err)
	}
	for _, p := range projects {
		export.Projects = append(export.Projects, dto.ProjectExport{
			Slug:        p.Slug,
			Name:        p.Name,
			Description: p.Description,
			Language:    p.Language,
			Featured:    p.Featured,
		})
	}

	// 导出标签
	var tags []model.Tag
	if err := s.db.Find(&tags).Error; err != nil {
		return nil, fmt.Errorf("failed to export tags: %w", err)
	}
	for _, t := range tags {
		export.Tags = append(export.Tags, dto.TagExport{
			Label:     t.Label,
			ClassName: t.ClassName,
		})
	}

	// 导出评论
	if s.commentRepo != nil {
		var comments []model.Comment
		if err := s.db.Find(&comments).Error; err != nil {
			return nil, fmt.Errorf("failed to export comments: %w", err)
		}
		for _, c := range comments {
			export.Comments = append(export.Comments, dto.CommentExport{
				PostID:      c.PostID,
				Author:      c.Author,
				Content:     c.Content,
				IsApproved:  c.IsApproved,
				ParentID:    c.ParentID,
				ReplyTo:     c.ReplyTo,
				IsWebmaster: c.IsWebmaster,
			})
		}
	}

	return export, nil
}

// DeleteBackup 删除指定的备份文件。
//
// 文件名同样经过 GetBackupPath 的穿越校验；文件不存在时返回 os 的原始错误，
// 不会被翻译成"已删除"，调用方需按错误判断。
func (s *AdminBackupService) DeleteBackup(fileName string) error {
	path, err := s.GetBackupPath(fileName)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// ExportJSON 把 ExportData 的结果序列化成带两空格缩进的 JSON 字节。
//
// 没有结构体体标签控制字段名的话这里就是 dto.ExportData 的默认 JSON 形态，
// 调用方不要依赖字段顺序。导出失败（任何一张表查不了）与序列化失败都返回 error。
func (s *AdminBackupService) ExportJSON() ([]byte, error) {
	data, err := s.ExportData()
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(data, "", "  ")
}

func containsPathTraversal(name string) bool {
	return name == "" || name == "." || name == ".." ||
		filepath.Base(name) != name ||
		filepath.IsAbs(name)
}

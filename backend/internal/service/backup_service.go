package service

import (
	"encoding/json"
	"fmt"
	"io"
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
	dbPath      string
	postRepo    *repository.PostRepository
	projectRepo *repository.ProjectRepository
	tagRepo     *repository.TagRepository
	commentRepo *repository.CommentRepository
}

// NewAdminBackupService 创建 AdminBackupService 实例。
func NewAdminBackupService(
	db *gorm.DB,
	backupDir, dbPath string,
	postRepo *repository.PostRepository,
	projectRepo *repository.ProjectRepository,
	tagRepo *repository.TagRepository,
	commentRepo *repository.CommentRepository,
) *AdminBackupService {
	return &AdminBackupService{
		db:          db,
		backupDir:   backupDir,
		dbPath:      dbPath,
		postRepo:    postRepo,
		projectRepo: projectRepo,
		tagRepo:     tagRepo,
		commentRepo: commentRepo,
	}
}

// CreateBackup 创建数据库文件的备份副本。
func (s *AdminBackupService) CreateBackup() (*dto.BackupItem, error) {
	if err := os.MkdirAll(s.backupDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create backup directory: %w", err)
	}

	now := time.Now()
	backupName := fmt.Sprintf("borealis-backup-%s.db", now.Format("2006-01-02-150405"))
	backupPath := filepath.Join(s.backupDir, backupName)

	src, err := os.Open(s.dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(backupPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create backup file: %w", err)
	}
	defer dst.Close()

	written, err := io.Copy(dst, src)
	if err != nil {
		return nil, fmt.Errorf("failed to copy database file: %w", err)
	}

	return &dto.BackupItem{
		FileName:  backupName,
		FileSize:  written,
		CreatedAt: now.Format("2006-01-02 15:04:05"),
	}, nil
}

// ListBackups 列出所有备份文件。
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

// GetBackupPath 返回备份文件的完整路径，供下载使用。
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

// ExportData 导出所有数据为 JSON。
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
				PostID:     c.PostID,
				Author:     c.Author,
				Content:    c.Content,
				IsApproved: c.IsApproved,
			})
		}
	}

	return export, nil
}

// DeleteBackup 删除备份文件。
func (s *AdminBackupService) DeleteBackup(fileName string) error {
	path, err := s.GetBackupPath(fileName)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// ExportJSON 导出数据为 JSON 字节。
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

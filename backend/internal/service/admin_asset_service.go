package service

import (
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
)

// AdminAssetService 处理管理员资源管理业务逻辑。
type AdminAssetService struct {
	assetRepo  *repository.AssetRepository
	uploadDir  string
	maxSize    int64
	publicPath string
}

// NewAdminAssetService 创建 AdminAssetService 实例。
//
// uploadDir  为本地文件存储根目录。
// maxSize    为单个文件最大字节数。
// publicPath 为资源对外访问路径前缀，例如 "/uploads"。
func NewAdminAssetService(assetRepo *repository.AssetRepository, uploadDir string, maxSize int64, publicPath string) *AdminAssetService {
	return &AdminAssetService{
		assetRepo:  assetRepo,
		uploadDir:  uploadDir,
		maxSize:    maxSize,
		publicPath: strings.TrimSuffix(publicPath, "/"),
	}
}

// Upload 保存上传的文件到本地磁盘并写入资源表。
//
// 参数 files 为从 multipart form 中解析出的文件头列表；adminID 为当前上传者 ID。
// 返回每个成功保存资源的 DTO 列表。若任一文件校验或保存失败，整体返回错误。
func (s *AdminAssetService) Upload(files []*multipart.FileHeader, adminID string) ([]dto.AdminAssetItem, error) {
	items := make([]dto.AdminAssetItem, 0, len(files))

	for _, fileHeader := range files {
		if fileHeader.Size > s.maxSize {
			return nil, fmt.Errorf("file %s exceeds max upload size %d bytes", fileHeader.Filename, s.maxSize)
		}

		opened, err := fileHeader.Open()
		if err != nil {
			return nil, fmt.Errorf("failed to open uploaded file %s: %w", fileHeader.Filename, err)
		}
		defer opened.Close()

		// 读取前 512 字节用于 MIME 检测
		buffer := make([]byte, 512)
		n, _ := opened.Read(buffer)
		ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
		detectedMime := mime.TypeByExtension(ext)
		if detectedMime == "" {
			switch ext {
			case ".md", ".markdown":
				detectedMime = "text/markdown; charset=utf-8"
			case ".yaml", ".yml":
				detectedMime = "application/yaml"
			case ".toml":
				detectedMime = "application/toml"
			}
		}
		if detectedMime == "" && n > 0 {
			detectedMime = detectContentType(buffer[:n])
		}

		if !s.isAllowedFile(ext, detectedMime) {
			return nil, fmt.Errorf("file type not allowed: %s (%s)", fileHeader.Filename, detectedMime)
		}

		// 生成唯一 file_key 与存储路径
		fileKey := uuid.Must(uuid.NewV7()).String()
		now := time.Now()
		relDir := path.Join(now.Format("2006"), now.Format("01"))
		fileName := fileKey
		if ext != "" {
			fileName += ext
		}
		diskDir := filepath.Join(s.uploadDir, now.Format("2006"), now.Format("01"))
		diskPath := filepath.Join(diskDir, fileName)
		relPath := path.Join(relDir, fileName)

		if err := os.MkdirAll(diskDir, 0o755); err != nil {
			return nil, fmt.Errorf("failed to create upload directory: %w", err)
		}

		// 回到文件开头并写入磁盘
		if _, err := opened.Seek(0, io.SeekStart); err != nil {
			return nil, fmt.Errorf("failed to seek uploaded file %s: %w", fileHeader.Filename, err)
		}
		out, err := os.Create(diskPath)
		if err != nil {
			return nil, fmt.Errorf("failed to create file %s: %w", diskPath, err)
		}
		defer out.Close()

		written, err := io.Copy(out, opened)
		if err != nil {
			return nil, fmt.Errorf("failed to save file %s: %w", fileHeader.Filename, err)
		}

		asset := &model.Asset{
			FileName:    fileHeader.Filename,
			FileKey:     fileKey,
			URL:         path.Join(s.publicPath, relPath),
			MimeType:    detectedMime,
			Size:        written,
			StorageType: model.StorageTypeLocal,
			UploadedBy:  adminID,
		}
		if err := s.assetRepo.Create(asset); err != nil {
			return nil, fmt.Errorf("failed to save asset record: %w", err)
		}

		items = append(items, toAdminAssetItem(asset))
	}

	return items, nil
}

// List 返回管理员资源分页列表。
func (s *AdminAssetService) List(req dto.AdminAssetListRequest) (*dto.AdminAssetPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	assets, total, err := s.assetRepo.FindAllAdmin(repository.AssetAdminListQuery{
		Search:   req.Search,
		MimeType: req.MimeType,
		Sort:     req.Sort,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminAssetItem, 0, len(assets))
	for _, a := range assets {
		items = append(items, toAdminAssetItem(&a))
	}

	return &dto.AdminAssetPagination{
		List:  items,
		Total: total,
		Page:  page,
		Size:  pageSize,
	}, nil
}

// Delete 删除资源记录并删除本地磁盘文件。
func (s *AdminAssetService) Delete(id string) error {
	asset, err := s.assetRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("asset not found: %w", err)
	}

	// 删除磁盘文件；如果文件不存在也继续清理数据库记录
	if asset.URL != "" {
		if localPath, err := s.LocalPathFromURL(asset.URL); err == nil {
			_ = os.Remove(localPath)
		}
	}

	return s.assetRepo.Delete(id)
}

// GetByFileKey 按 file_key 查询资源。
func (s *AdminAssetService) GetByFileKey(fileKey string) (*dto.AdminAssetItem, error) {
	asset, err := s.assetRepo.FindByFileKey(fileKey)
	if err != nil {
		return nil, err
	}
	item := toAdminAssetItem(asset)
	return &item, nil
}

// LocalPath 返回资源在本地磁盘上的绝对路径。
func (s *AdminAssetService) LocalPath(fileKey string) (string, error) {
	asset, err := s.assetRepo.FindByFileKey(fileKey)
	if err != nil {
		return "", err
	}
	return s.LocalPathFromURL(asset.URL)
}

// LocalPathFromURL 根据公开 URL 反推本地绝对路径。
// 若 URL 非法或解析后的路径越出 uploadDir，则返回错误。
func (s *AdminAssetService) LocalPathFromURL(url string) (string, error) {
	trimmed := strings.TrimPrefix(url, s.publicPath)
	trimmed = strings.TrimPrefix(trimmed, "/")
	if trimmed == "" || strings.Contains(trimmed, "..") {
		return "", fmt.Errorf("invalid asset URL")
	}

	local := filepath.Join(s.uploadDir, filepath.FromSlash(trimmed))
	absLocal, err := filepath.Abs(local)
	if err != nil {
		return "", err
	}
	absBase, err := filepath.Abs(s.uploadDir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absBase, absLocal)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("asset path escapes upload directory")
	}
	return absLocal, nil
}

// isAllowedFile 校验文件扩展名与 MIME 类型是否在允许范围内。
func (s *AdminAssetService) isAllowedFile(ext, mimeType string) bool {
	// 图片
	imageExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
		".webp": true, ".svg": true, ".bmp": true, ".ico": true,
	}
	// Markdown / 文本 / 通用代码与配置文件
	generalExts := map[string]bool{
		".md": true, ".markdown": true, ".txt": true, ".pdf": true,
		".json": true, ".yaml": true, ".yml": true, ".toml": true,
	}

	if imageExts[ext] {
		return strings.HasPrefix(mimeType, "image/")
	}
	if generalExts[ext] {
		return strings.HasPrefix(mimeType, "text/") ||
			strings.HasPrefix(mimeType, "application/") ||
			mimeType == ""
	}

	// 兜底：明确允许安全的 MIME 大类
	if strings.HasPrefix(mimeType, "image/") ||
		strings.HasPrefix(mimeType, "text/") ||
		strings.HasPrefix(mimeType, "application/json") ||
		strings.HasPrefix(mimeType, "application/pdf") ||
		strings.HasPrefix(mimeType, "application/yaml") ||
		strings.HasPrefix(mimeType, "application/xml") {
		return true
	}

	return false
}

func toAdminAssetItem(asset *model.Asset) dto.AdminAssetItem {
	return dto.AdminAssetItem{
		ID:          asset.ID,
		FileName:    asset.FileName,
		FileKey:     asset.FileKey,
		URL:         asset.URL,
		MimeType:    asset.MimeType,
		Size:        asset.Size,
		StorageType: string(asset.StorageType),
		UploadedBy:  asset.UploadedBy,
		CreatedAt:   asset.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

// detectContentType 使用 net/http 的 DetectContentType 识别文件内容类型。
func detectContentType(data []byte) string {
	return http.DetectContentType(data)
}

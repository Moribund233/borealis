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
	"gorm.io/gorm"
)

// AdminAssetService 处理管理员资源管理业务逻辑。
type AdminAssetService struct {
	assetRepo  *repository.AssetRepository
	uploadDir  string
	maxSize    int64
	publicPath string
	// db 只在引用反查（GetRefs）里用到：要跨 posts / projects / site_configs
	// 三张表找引用方，而这三种查询没有对应的 repository 方法，也不值得为一次性
	// 的只读反查在三处各加一个方法。
	db *gorm.DB
}

// NewAdminAssetService 绑定依赖并返回 AdminAssetService 实例，自身不发起 IO。
//
// uploadDir  为本地文件存储根目录。
// maxSize    为单个文件最大字节数。
// publicPath 为资源对外访问路径前缀，例如 "/uploads"。
// db         为引用反查所需的连接，传 nil 时 GetRefs 不可用（其余方法不受影响）。
func NewAdminAssetService(assetRepo *repository.AssetRepository, db *gorm.DB, uploadDir string, maxSize int64, publicPath string) *AdminAssetService {
	return &AdminAssetService{
		assetRepo:  assetRepo,
		db:         db,
		uploadDir:  uploadDir,
		maxSize:    maxSize,
		publicPath: strings.TrimSuffix(publicPath, "/"),
	}
}

// Upload 保存上传的文件到本地磁盘并写入资源表。
//
// 参数 files 为从 multipart form 中解析出的文件头列表；adminID 为当前上传者 ID；
// kind 为资源用途（空值按 general 处理）。返回每个成功保存资源的 DTO 列表，
// 顺序与入参一致。若任一文件校验或保存失败，整体返回错误——但本操作不是原子的：
// 报错前已写入磁盘的文件与已落库的资源记录都不会回滚，失败后残留的文件需要人工清理。
func (s *AdminAssetService) Upload(files []*multipart.FileHeader, adminID string, kind model.AssetKind) ([]dto.AdminAssetItem, error) {
	items := make([]dto.AdminAssetItem, 0, len(files))

	// 用途在循环外校验一次：每个文件重复判断没有意义，而且非法值应当整批拒绝，
	// 不该出现"前两个存成壁纸、第三个报错"这种半途状态。
	if !kind.IsValid() {
		return nil, fmt.Errorf("invalid asset kind: %s", kind)
	}
	assetKind := kind.Normalize()

	for _, fileHeader := range files {
		if fileHeader.Size > s.maxSize {
			return nil, fmt.Errorf("file %s exceeds max upload size %d bytes", fileHeader.Filename, s.maxSize)
		}

		opened, err := fileHeader.Open()
		if err != nil {
			return nil, fmt.Errorf("failed to open uploaded file %s: %w", fileHeader.Filename, err)
		}
		defer opened.Close()

		// MIME 判定优先信任扩展名：mime.TypeByExtension 命中即用它，未收录的
		// 文本类扩展名再手工补齐。只有扩展名无法给出结论时才回落到内容嗅探，
		// 因此下面的 512 字节缓冲只是兜底，读到多少算多少。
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

		// SVG 虽然归在图片里，却是能执行脚本的 XML 文档，而资源接口是按
		// file_key 原样直出的。因此内容必须逐字节校验，不能只看扩展名。
		// 校验在读盘之前完成：被拒绝的文件不会留下任何残留。
		if ext == ".svg" {
			// 前面的嗅探已经读掉了开头 512 字节，校验必须从文件头开始。
			if _, err := opened.Seek(0, io.SeekStart); err != nil {
				return nil, fmt.Errorf("failed to seek uploaded file %s: %w", fileHeader.Filename, err)
			}
			content, err := io.ReadAll(opened)
			if err != nil {
				return nil, fmt.Errorf("failed to read uploaded file %s: %w", fileHeader.Filename, err)
			}
			if err := validateSVG(content); err != nil {
				return nil, fmt.Errorf("file type not allowed: %s: %w", fileHeader.Filename, err)
			}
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
			Kind:        assetKind,
		}
		if err := s.assetRepo.Create(asset); err != nil {
			return nil, fmt.Errorf("failed to save asset record: %w", err)
		}

		items = append(items, toAdminAssetItem(asset))
	}

	return items, nil
}

// List 返回管理员资源分页列表，支持关键词、MIME 类型与用途筛选。
//
// MimeType 是精确匹配，要传完整的类型串（含 `; charset=utf-8` 之类的参数），
// 传 "image" 这类前缀不会命中。Kind 同理是精确匹配，非法值按不限处理。
// 分页归一化规则与其它后台列表一致。
func (s *AdminAssetService) List(req dto.AdminAssetListRequest) (*dto.AdminAssetPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	// 非法 kind 不报错，按"不限"处理：这是筛选条件，筛错了最多返回全部，
	// 不该让整个列表 400。与 AdminPostListRequest.Status 的口径一致。
	kind := model.AssetKind(req.Kind)
	if !kind.IsValid() {
		kind = ""
	}

	assets, total, err := s.assetRepo.FindAllAdmin(repository.AssetAdminListQuery{
		Search:   req.Search,
		MimeType: req.MimeType,
		Kind:     string(kind),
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

// UpdateKind 修改资源用途（general ↔ wallpaper）。
//
// 用途是元信息，改它不碰磁盘文件，因此这个操作是廉价且可逆的——后台可以先把
// 一批图片标成壁纸，再在前台挑，不满意随时改回来。
//
// 非法 kind 返回错误（与 List 的宽松处理不同）：那是**写**操作，
// 静默写进一个拼错的值会让资源从所有筛选里消失，比报错难查得多。
func (s *AdminAssetService) UpdateKind(id string, kind model.AssetKind) (*dto.AdminAssetItem, error) {
	if !kind.IsValid() || kind == "" {
		return nil, fmt.Errorf("invalid asset kind: %s", kind)
	}

	// 先确认存在：UpdateKind 对不存在的 id 也返回 nil（影响 0 行），
	// 直接返回成功会让调用方以为改成功了。
	if _, err := s.assetRepo.FindByID(id); err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}

	if err := s.assetRepo.UpdateKind(id, kind); err != nil {
		return nil, err
	}

	updated, err := s.assetRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	item := toAdminAssetItem(updated)
	return &item, nil
}

// Delete 删除资源记录，并顺带删除磁盘上的对应文件。
//
// 顺序是先删文件再删记录：删文件失败被忽略（文件本就不存在也算正常），
// 因此最终以数据库记录消失为准。查不到记录时返回包装后的错误，
// 与 handler 的 400 对应。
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

// GetRefs 反查某个资源被哪些内容引用，供删除前确认影响范围。
//
// 引用点有三处，都是纯文本字段、没有外键：
//   - posts.cover_url：文章封面
//   - projects.icon：项目图标（可能是 URL，也可能是图标名，按值精确比对）
//   - site_configs 里 group='author' 的 author_avatar：作者头像
//
// 按 URL 字符串精确匹配而非子串模糊匹配：资源 URL 里带 UUID，不会互相包含，
// 模糊匹配反而会把 a.png 误判成被 a.png.bak 引用。因此换过域名或改过 publicPath
// 的历史数据查不到，这是已知边界——本接口回答的是"当前库里有没有字面上引用它"。
//
// 资源本身不存在时返回错误（供 handler 转 404），而不是返回空引用列表：
// "没有引用"和"没有这个资源"对调用方的含义完全不同，不能混成同一个响应。
func (s *AdminAssetService) GetRefs(id string) (*dto.AdminAssetRefs, error) {
	asset, err := s.assetRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	refs := []dto.AdminAssetRef{}

	// 文章封面
	var posts []model.Post
	if err := s.db.Where("cover_url = ?", asset.URL).Order("created_at DESC").Find(&posts).Error; err != nil {
		return nil, fmt.Errorf("failed to query post references: %w", err)
	}
	for _, p := range posts {
		refs = append(refs, dto.AdminAssetRef{Kind: "post", ID: p.ID, Title: p.Title})
	}

	// 项目图标
	var projects []model.Project
	if err := s.db.Where("icon = ?", asset.URL).Order("created_at DESC").Find(&projects).Error; err != nil {
		return nil, fmt.Errorf("failed to query project references: %w", err)
	}
	for _, p := range projects {
		refs = append(refs, dto.AdminAssetRef{Kind: "project", ID: p.ID, Title: p.Name})
	}

	// 作者头像只有一处，命中时以配置项形式返回，ID 用配置键名方便前端展示
	var avatarCount int64
	if err := s.db.Model(&model.SiteConfig{}).
		Where(`"key" = ? AND value = ?`, "author_avatar", asset.URL).
		Count(&avatarCount).Error; err != nil {
		return nil, fmt.Errorf("failed to query site config references: %w", err)
	}
	if avatarCount > 0 {
		refs = append(refs, dto.AdminAssetRef{Kind: "site", ID: "author_avatar", Title: "作者头像"})
	}

	return &dto.AdminAssetRefs{
		AssetID: asset.ID,
		URL:     asset.URL,
		Total:   len(refs),
		List:    refs,
	}, nil
}

// GetByFileKey 按 file_key 查单条资源，查不到时把仓库层的 not found 错误原样返回。
//
// 与 LocalPath 的区别：本方法只确认数据库里有这条记录，不保证磁盘上的文件还在。
// 错误不做包装，因此调用方可以用 errors.Is(err, gorm.ErrRecordNotFound) 区分
// "没有这条记录"和"查询本身失败"。
func (s *AdminAssetService) GetByFileKey(fileKey string) (*dto.AdminAssetItem, error) {
	asset, err := s.assetRepo.FindByFileKey(fileKey)
	if err != nil {
		return nil, err
	}
	item := toAdminAssetItem(asset)
	return &item, nil
}

// LocalPath 按 file_key 查到记录后返回其在本地的绝对路径。
//
// 记录存在但 URL 反推失败时返回错误，因此"有记录"不等于"能读到文件"——
// 文件可能已被手工删除，这里不检查磁盘。
func (s *AdminAssetService) LocalPath(fileKey string) (string, error) {
	asset, err := s.assetRepo.FindByFileKey(fileKey)
	if err != nil {
		return "", err
	}
	return s.LocalPathFromURL(asset.URL)
}

// LocalPathFromURL 根据公开 URL 反推本地绝对路径。
//
// 先把 publicPath 前缀与开头的斜杠剪掉，再拼到 uploadDir 下，最后用 filepath.Rel
// 复核结果确实落在 uploadDir 内。URL 为空、含 ".."、或拼出的路径越出上传目录
// 都返回错误。**不检查文件是否真实存在**，返回成功只代表路径合法。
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

// isAllowedFile 按扩展名分三档判断上传是否放行。
//
//   - 图片扩展名：要求 MIME 以 "image/" 开头。注意 .svg 也走这条，因此 SVG 里
//     内嵌的脚本不会被拦，直接当静态资源返回时有 XSS 风险。
//   - 文本/文档扩展名（.md/.txt/.pdf/.json/.yaml/.toml 等）：MIME 以 "text/" 或
//     "application/" 开头，或者干脆为空（嗅探没给出结论）。
//   - 其余扩展名走兜底：只有明确安全的 MIME 大类才放行。
//
// 判定依赖调用方传进来的 mimeType，本方法自己不读文件内容，因此传什么信什么；
// 扩展名不区分大小写的前提是调用方已经先 ToLower 过。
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
		Kind:        string(asset.Kind.Normalize()),
	}
}

// detectContentType 用 net/http 的嗅探器按文件头字节猜 MIME 类型。
//
// 只在按扩展名拿不到 MIME 时才被调用，且调用方只读了前 512 字节（嗅探器本身的
// 上限）。猜不出来的内容一律得到 "application/octet-stream"，这个值不会被
// isAllowedFile 的图片分支接受。空切片会得到 "text/plain; charset=utf-8"。
func detectContentType(data []byte) string {
	return http.DetectContentType(data)
}

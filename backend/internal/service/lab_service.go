package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"gorm.io/gorm"
)

// LabService 是实验室应用的公开侧读取入口：列表与单个应用查找。
//
// 与 AdminLabService 分开而不是复用一个结构体：公开侧的每一条路径都必须
// 自己保证「只返回已启用的应用」，把它和能改 enabled 的管理服务放在一起，
// 迟早会有人在公开路径上调用了一个没做过滤的方法。
type LabService struct {
	repo *repository.LabAppRepository
}

// NewLabService 绑定依赖并返回实例，自身不发起 IO。
func NewLabService(repo *repository.LabAppRepository) *LabService {
	return &LabService{repo: repo}
}

// ListApps 返回前台可见的一页应用。
//
// 只返回 enabled=true 的条目，未启用的连存在性都不暴露。search 模糊匹配 slug
// 与名称，slug 为精确匹配（应用宿主页用它反查入口文件），两者可同时给出。
// page/pageSize 先归一化，返回的 Page/Size 是最终生效值；Total 是筛选后、
// 分页前的总数。无数据时 List 是空切片而不是 nil。
func (s *LabService) ListApps(search, slug string, page, pageSize int) (*dto.LabAppPagination, error) {
	pq := dto.PaginationQuery{Page: page, PageSize: pageSize}
	pq.Normalize()

	enabled := true
	apps, total, err := s.repo.FindPage(repository.LabAppListQuery{
		Search:   search,
		Slug:     slug,
		Enabled:  &enabled,
		Page:     pq.Page,
		PageSize: pq.PageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.LabAppItem, 0, len(apps))
	for i := range apps {
		items = append(items, toLabAppItem(&apps[i]))
	}
	return &dto.LabAppPagination{
		List:  items,
		Total: total,
		Page:  pq.Page,
		Size:  pq.PageSize,
	}, nil
}

// GetEnabledApp 按 slug 取一个**已启用**的应用。
//
// 三种情况区分得很清楚：
//   - 应用不存在 → 返回 (nil, nil)，由 handler 转 404；
//   - 应用存在但未启用 → 同样返回 (nil, nil)，**故意不区分**，
//     否则匿名访问者可以靠状态码差异探测出「哪些应用存在但没上线」；
//   - 查询本身失败 → 返回错误。
func (s *LabService) GetEnabledApp(slug string) (*dto.LabAppItem, error) {
	if slug == "" {
		return nil, nil
	}

	app, err := s.repo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if !app.Enabled {
		return nil, nil
	}

	item := toLabAppItem(app)
	return &item, nil
}

// toLabAppItem 把模型翻译成公开 DTO，只暴露渲染必需的字段。
func toLabAppItem(app *model.LabApp) dto.LabAppItem {
	return dto.LabAppItem{
		ID:          app.ID,
		Slug:        app.Slug,
		Name:        app.Name,
		Description: app.Description,
		EntryFile:   app.EntryFile,
	}
}

// SyncAppsFromDisk 把内置应用目录（LAB_BUILTIN_APPS_DIR）里发现的每个应用
// 登记到数据库，已存在同名记录则跳过。
//
// 为什么需要这一步：内置应用是**构建产物**（由 lab-builder 容器写到共享卷），
// 它们在磁盘上有文件、却没有数据库记录。而公开与后台的每条读取路径都以
// 记录为准（启用状态存在记录里），所以不登记的话前台永远看不到它们——
// 构建出来的文件等于白做。
//
// 三条刻意的取舍：
//   - 新建的记录一律 enabled=false，与上传保持一致：构建产物上线前必须有人
//     显式启用一次，不会因为「镜像里有这个目录」就自动对外暴露；
//   - 已存在的记录完全不覆盖。管理员可能改过名称、描述或启用状态，
//     每次启动都重置会让这些修改莫名其妙地消失；
//   - 目录不存在或读失败只记日志，不阻止启动。内置应用缺失不影响站点其余部分。
//
// 返回新增的条数，便于启动日志说明发生了什么。
func SyncAppsFromDisk(repo *repository.LabAppRepository, builtinDir string) (int, error) {
	if builtinDir == "" {
		return 0, nil
	}

	entries, err := os.ReadDir(builtinDir)
	if err != nil {
		if os.IsNotExist(err) {
			// 没有内置应用是正常状态（例如本地开发不开 lab-builder）。
			return 0, nil
		}
		return 0, err
	}

	created := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()

		exists, err := repo.ExistsBySlug(slug)
		if err != nil {
			return created, err
		}
		if exists {
			continue
		}

		// 入口页：优先 index.html；没有就取目录下第一个 .html。
		appDir := filepath.Join(builtinDir, slug)
		entryFile := discoverEntryFile(appDir)

		app := &model.LabApp{
			Slug:        slug,
			Name:        slug,
			Description: "",
			// 与上传路径一致：默认不启用。
			Enabled:   false,
			EntryFile: entryFile,
			GoVersion: "",
			// 记录真实体积：上传的应用有 size，内置应用不填就是 0 KB，
			// 后台据此无法分辨「这是个空应用」还是「没统计过」。
			Size:       dirSize(appDir),
			UploadedBy: "",
		}
		if err := repo.Create(app); err != nil {
			// 这里不能静默 continue：slug 上有一条**普通**唯一索引（不含
			// deleted_at），所以一条软删除的旧记录仍然占着这个 slug，
			// Create 会撞唯一约束。吞掉错误的表现是「目录里有应用、
			// 数据库中却没有，而且日志一切正常」——正是最难排查的那种。
			//
			// 因此重新登记时先尝试把软删除的同名记录恢复出来。
			if restoreErr := repo.RestoreSoftDeleted(slug, app); restoreErr != nil {
				return created, fmt.Errorf("failed to register builtin app %q: %w", slug, restoreErr)
			}
			created++
			continue
		}
		created++
	}

	return created, nil
}

// dirSize 递归统计目录下所有普通文件的字节数。
//
// 读不到的文件直接跳过而不是报错：体积只是展示信息，
// 为了一个不可读的文件让整个应用登记失败是不划算的。
func dirSize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, statErr := d.Info(); statErr == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// discoverEntryFile 在应用目录里找入口页，找不到时回落 index.html。
//
// 回落而不是报错：让记录先建出来，管理员在后台能看到并修正入口文件，
// 比因为一个路径问题让整个应用从列表里消失要好。
func discoverEntryFile(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
		return "index.html"
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "index.html"
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(strings.ToLower(e.Name()), ".html") {
			return e.Name()
		}
	}
	return "index.html"
}

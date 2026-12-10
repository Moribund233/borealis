package service

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
)

// 上传校验的错误分类。
//
// 分成「客户端可以修正」与「服务端自身问题」两类，是为了让 handler 决定回 400
// 还是 500：zip 结构不对、wasm 不是 Go 产物是上传者的问题；解压时磁盘写失败
// 不是。用哨兵错误而不是字符串匹配，避免文案改动就让状态码漂移。
var (
	// ErrLabUploadInvalid 表示上传内容不合法，属于可以提示用户修正的错误。
	ErrLabUploadInvalid = errors.New("invalid lab app upload")
	// ErrLabSlugTaken 表示 slug 已被占用。
	ErrLabSlugTaken = errors.New("lab app slug already exists")
)

// 单个应用的解压上限。
//
// zip 的压缩比可以极高（一个几 KB 的 zip 能解出数 GB），不设上限等于给了一个
// 廉价的磁盘填满手段。50MB 对 wasm 应用是很宽松的上限（Go 的 hello world
// 约 2MB，带 WebSocket 的聊天室约 5MB）。
const (
	maxLabBundleBytes  = 50 << 20
	maxLabBundleFiles  = 256
	labSlugPattern     = `^[a-z0-9][a-z0-9-]{0,62}$`
	labDefaultEntry    = "index.html"
	labWasmMagicPrefix = "\x00asm"
)

var labSlugRegex = regexp.MustCompile(labSlugPattern)

// goVersionRegex 从 wasm 二进制里匹配 Go 版本字符串。
//
// 直接用正则扫字节而不是解析 buildinfo 的完整结构：我们只要版本号，
// 而 Go 会把 "go1.26.8" 以字面量形式留在产物里（实测确认）。
// 完整解析在 debug/buildinfo 不支持 wasm 的前提下要多写一大段解析代码，
// 对「给出可读的排查线索」这个目标没有收益。
var goVersionRegex = regexp.MustCompile(`go1\.\d+(?:\.\d+)?`)

// AdminLabService 处理实验室应用的管理侧业务逻辑：上传安装、启停、删除。
type AdminLabService struct {
	repo *repository.LabAppRepository
	// appsDir 是应用解压根目录，每个应用占一个 <slug>/ 子目录。
	appsDir string
}

// NewAdminLabService 绑定依赖并返回实例，自身不发起 IO。
func NewAdminLabService(repo *repository.LabAppRepository, appsDir string) *AdminLabService {
	return &AdminLabService{repo: repo, appsDir: appsDir}
}

// LabAppUpload 是一次上传安装的入参。
type LabAppUpload struct {
	Slug        string
	Name        string
	Description string
	// Bundle 是 zip 包内容。用字节而不是 multipart.FileHeader：
	// 校验要在落盘前完成，而校验需要能随机读取（zip 目录在文件末尾）。
	Bundle []byte
	// AdminID 记录上传者，用于审计。
	AdminID string
}

// Install 校验并安装一个应用包。
//
// 整个流程刻意分成「先全量校验，再落盘」两段：校验阶段不产生任何磁盘副作用，
// 因此任何一条校验失败都不会留下半装状态。落盘阶段先用临时目录，
// 全部写完再 rename 到最终位置——rename 在同一文件系统内是原子的，
// 这样前台不会观察到「目录存在但文件不全」的中间态。
//
// 与资源上传（AdminAssetService.Upload）的关键差异：那边失败会留下残留文件，
// 这里不会，因为安装是「一个应用一个目录」的整体操作，半装目录会让前台
// 加载到一个残缺的 app。
func (s *AdminLabService) Install(u LabAppUpload) (*dto.AdminLabAppItem, error) {
	slug := strings.TrimSpace(u.Slug)
	if !labSlugRegex.MatchString(slug) {
		return nil, fmt.Errorf("%w: slug 只允许小写字母、数字与连字符，且不超过 63 个字符", ErrLabUploadInvalid)
	}

	name := strings.TrimSpace(u.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: 名称不能为空", ErrLabUploadInvalid)
	}

	// 先查 slug 占用。这只是为了给出友好错误；真正的兜底是插入时的唯一约束，
	// 并发上传时仍可能两条都通过这里。
	taken, err := s.repo.ExistsBySlug(slug)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, fmt.Errorf("%w: %s", ErrLabSlugTaken, slug)
	}

	files, totalSize, err := s.extractAndValidate(u.Bundle)
	if err != nil {
		return nil, err
	}

	goVersion := detectGoVersion(files)
	entryFile := pickEntryFile(files)

	// 落盘：先写临时目录，再整体 rename。
	if err := os.MkdirAll(s.appsDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create lab apps dir: %w", err)
	}
	tmpDir, err := os.MkdirTemp(s.appsDir, ".install-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	// 失败路径统一清理临时目录；成功 rename 后这个 RemoveAll 是无害的空操作。
	defer func() { _ = os.RemoveAll(tmpDir) }()

	for relPath, content := range files {
		dest := filepath.Join(tmpDir, filepath.FromSlash(relPath))
		// 再次确认目标仍在临时目录内。写入前已在 extractAndValidate 校验过，
		// 这里是纵深防御：路径拼接一旦被改动，越界写入的后果是覆盖站点任意文件。
		if !withinDir(tmpDir, dest) {
			return nil, fmt.Errorf("%w: 路径越界: %s", ErrLabUploadInvalid, relPath)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, fmt.Errorf("failed to create dir for %s: %w", relPath, err)
		}
		if err := os.WriteFile(dest, content, 0o644); err != nil {
			return nil, fmt.Errorf("failed to write %s: %w", relPath, err)
		}
	}

	finalDir := filepath.Join(s.appsDir, slug)
	if err := os.Rename(tmpDir, finalDir); err != nil {
		return nil, fmt.Errorf("failed to publish lab app dir: %w", err)
	}

	app := &model.LabApp{
		Slug:        slug,
		Name:        name,
		Description: strings.TrimSpace(u.Description),
		// 默认不上线：上传的代码会在站点域名下执行，需要管理员再确认一次。
		Enabled:    false,
		EntryFile:  entryFile,
		GoVersion:  goVersion,
		Size:       totalSize,
		UploadedBy: u.AdminID,
	}
	if err := s.repo.Create(app); err != nil {
		// 记录没写成，磁盘上已经 rename 成功的目录必须清掉，否则会留下
		// 一个前台访问得到、后台却删不掉的孤儿应用。
		_ = os.RemoveAll(finalDir)
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("%w: %s", ErrLabSlugTaken, slug)
		}
		return nil, fmt.Errorf("failed to save lab app record: %w", err)
	}

	item := toAdminLabAppItem(app)
	return &item, nil
}

// extractAndValidate 解压 zip 到内存并做全部校验，返回「相对路径 → 内容」。
//
// 返回内存映射而不是直接写盘，是为了让「校验」与「落盘」彻底分离：
// 调用方拿到结果时，所有内容都已被证明可接受。应用包的上限是 50MB，
// 全部驻留内存是可以接受的代价。
func (s *AdminLabService) extractAndValidate(bundle []byte) (map[string][]byte, int64, error) {
	if len(bundle) == 0 {
		return nil, 0, fmt.Errorf("%w: 上传内容为空", ErrLabUploadInvalid)
	}
	if len(bundle) > maxLabBundleBytes {
		return nil, 0, fmt.Errorf("%w: 压缩包超过 %d 字节", ErrLabUploadInvalid, maxLabBundleBytes)
	}

	reader, err := zip.NewReader(bytes.NewReader(bundle), int64(len(bundle)))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: 不是合法的 zip 包: %v", ErrLabUploadInvalid, err)
	}
	if len(reader.File) > maxLabBundleFiles {
		return nil, 0, fmt.Errorf("%w: 文件数超过 %d", ErrLabUploadInvalid, maxLabBundleFiles)
	}

	files := make(map[string][]byte, len(reader.File))
	var total int64

	for _, f := range reader.File {
		relPath, cleanErr := cleanArchivePath(f.Name)
		if cleanErr != nil {
			return nil, 0, fmt.Errorf("%w: %v", ErrLabUploadInvalid, cleanErr)
		}
		// 目录条目不落内容，路径本身已在 cleanArchivePath 校验过。
		if f.FileInfo().IsDir() {
			continue
		}

		// 逐条累加并立刻检查上限：不能等全部读完再判断，
		// 否则 zip bomb 在「读」这一步就已经把内存吃完了。
		total += int64(f.UncompressedSize64)
		if total > maxLabBundleBytes {
			return nil, 0, fmt.Errorf("%w: 解压后超过 %d 字节", ErrLabUploadInvalid, maxLabBundleBytes)
		}

		rc, err := f.Open()
		if err != nil {
			return nil, 0, fmt.Errorf("%w: 无法读取 %s: %v", ErrLabUploadInvalid, relPath, err)
		}
		// 限制单个条目的读取量：UncompressedSize64 来自 zip 头，可被伪造，
		// 真正可信的是实际读出的字节数。
		content, err := io.ReadAll(io.LimitReader(rc, maxLabBundleBytes))
		_ = rc.Close()
		if err != nil {
			return nil, 0, fmt.Errorf("%w: 无法解压 %s: %v", ErrLabUploadInvalid, relPath, err)
		}
		if int64(len(content)) > maxLabBundleBytes-total+int64(f.UncompressedSize64) {
			return nil, 0, fmt.Errorf("%w: 解压后超过 %d 字节", ErrLabUploadInvalid, maxLabBundleBytes)
		}

		files[relPath] = content
	}

	if len(files) == 0 {
		return nil, 0, fmt.Errorf("%w: 包内没有任何文件", ErrLabUploadInvalid)
	}
	if err := validateLabWasm(files); err != nil {
		return nil, 0, err
	}

	return files, total, nil
}

// cleanArchivePath 校验并归一化 zip 内的条目路径。
//
// 三种攻击面都拒掉：绝对路径、`..` 上跳、反斜杠（Windows 上会被当分隔符，
// 在 Linux 上却是合法文件名字符，两边行为不一致容易被夹带）。
// 归一化后统一用正斜杠，与 zip 规范一致。
func cleanArchivePath(name string) (string, error) {
	if name == "" {
		return "", errors.New("空文件名")
	}
	if strings.Contains(name, `\`) {
		return "", fmt.Errorf("文件名不允许包含反斜杠: %s", name)
	}
	if path.IsAbs(name) || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("不允许绝对路径: %s", name)
	}

	cleaned := path.Clean(name)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("路径越界: %s", name)
	}
	// path.Clean 会把 "a/../../b" 收敛成 "../b"，上面已拦；这里再兜一次
	// 形如 "a/b/../../../c" 的变体。
	if strings.Contains(cleaned, "..") {
		return "", fmt.Errorf("路径包含上级引用: %s", name)
	}
	return cleaned, nil
}

// validateLabWasm 确认包里至少有一个合法的 Go wasm 产物。
//
// 两条校验各有明确目的，都不能省：
//   - 魔数 "\0asm"：拦掉「把别的东西改名成 .wasm」这类明显错误；
//   - go:buildid 自定义段：拦掉非 Go 产物。这不是安全边界（同源 iframe 里
//     wasm 本来就能做任何事），而是**可维护性**边界：没有它，一个用 C/Emscripten
//     编译的 wasm 能装进来，然后在前台以「版本不匹配」的形式炸掉，排查成本极高。
func validateLabWasm(files map[string][]byte) error {
	var wasmCount int
	for relPath, content := range files {
		if !strings.HasSuffix(strings.ToLower(relPath), ".wasm") {
			continue
		}
		wasmCount++
		if len(content) < 8 || string(content[:4]) != labWasmMagicPrefix {
			return fmt.Errorf("%w: %s 不是合法的 wasm 模块（缺少 \\0asm 魔数）", ErrLabUploadInvalid, relPath)
		}
		if !hasGoBuildID(content) {
			return fmt.Errorf("%w: %s 不是 Go 编译的 wasm 产物（缺少 go:buildid 段）", ErrLabUploadInvalid, relPath)
		}
	}
	if wasmCount == 0 {
		return fmt.Errorf("%w: 包内没有 .wasm 文件", ErrLabUploadInvalid)
	}
	return nil
}

// hasGoBuildID 扫描 wasm 的自定义段，判断其中是否有 "go:buildid"。
//
// 不解析完整段结构的理由是：Go 产物里这个段必然存在且段名是明文字面量，
// 直接字节搜索即可；而真正的段遍历要处理 LEB128 变长长度，多写几十行却
// 得不到更多保证。误报风险是「用户文件里恰好有这串字节」，对一个由管理员
// 上传、且默认不启用的功能来说可以接受。
func hasGoBuildID(content []byte) bool {
	return bytes.Contains(content, []byte("go:buildid"))
}

// detectGoVersion 从包内的 wasm 产物里取 Go 版本号。
//
// 多个 wasm 时取第一个能匹配上版本号的结果，都取不到就返回空串——
// 这个字段只是排查线索，取不到不应该让安装失败。
func detectGoVersion(files map[string][]byte) string {
	for relPath, content := range files {
		if !strings.HasSuffix(strings.ToLower(relPath), ".wasm") {
			continue
		}
		if m := goVersionRegex.Find(content); len(m) > 0 {
			return string(m)
		}
	}
	return ""
}

// pickEntryFile 决定前台挂载哪个入口页。
//
// 优先 index.html（约定优于配置）；没有 index.html 时退而求其次取根目录下
// 第一个 .html。两级都取不到就回落默认值，让前台至少能访问到目录，
// 由服务端静态处理给出 404 而不是安装期就失败——这样管理员仍能在后台看到
// 记录并删除它，比一个装不进也删不掉的包好。
func pickEntryFile(files map[string][]byte) string {
	if _, ok := files[labDefaultEntry]; ok {
		return labDefaultEntry
	}
	for relPath := range files {
		if strings.Contains(relPath, "/") {
			continue
		}
		if strings.HasSuffix(strings.ToLower(relPath), ".html") {
			return relPath
		}
	}
	return labDefaultEntry
}

// List 返回后台应用分页列表。
func (s *AdminLabService) List(req dto.AdminLabAppListRequest) (*dto.AdminLabAppPagination, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	// 空串表示不筛选；其它值按 true 处理、非法值也按不筛选处理——
	// 筛选条件传错最多返回全部，不该让整个列表 400。
	var enabled *bool
	switch strings.ToLower(strings.TrimSpace(req.Enabled)) {
	case "true":
		v := true
		enabled = &v
	case "false":
		v := false
		enabled = &v
	}

	apps, total, err := s.repo.FindPage(repository.LabAppListQuery{
		Search:   req.Search,
		Enabled:  enabled,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, err
	}

	items := make([]dto.AdminLabAppItem, 0, len(apps))
	for i := range apps {
		items = append(items, toAdminLabAppItem(&apps[i]))
	}

	return &dto.AdminLabAppPagination{
		List:  items,
		Total: total,
		Page:  page,
		Size:  pageSize,
	}, nil
}

// Update 修改应用的元信息与启用状态。
//
// 字段用指针是关键：只想改名时不该把应用停用掉——因此 nil 表示不改，
// 只有显式传了 false 才会停用。
func (s *AdminLabService) Update(id string, req dto.AdminLabAppUpdateRequest) (*dto.AdminLabAppItem, error) {
	app, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: 名称不能为空", ErrLabUploadInvalid)
		}
		app.Name = name
	}
	if req.Description != nil {
		app.Description = strings.TrimSpace(*req.Description)
	}
	if req.EntryFile != nil {
		entry := strings.TrimSpace(*req.EntryFile)
		if entry != "" {
			cleaned, err := cleanArchivePath(entry)
			if err != nil {
				return nil, fmt.Errorf("%w: 入口文件路径非法: %v", ErrLabUploadInvalid, err)
			}
			app.EntryFile = cleaned
		}
	}
	if req.Enabled != nil {
		app.Enabled = *req.Enabled
	}

	if err := s.repo.Update(app); err != nil {
		return nil, err
	}

	item := toAdminLabAppItem(app)
	return &item, nil
}

// Delete 删除应用记录，并顺带删除磁盘上的应用目录。
//
// 顺序与资源删除一致：先删目录再删记录，删目录失败被忽略
// （目录本就不存在也算正常），以数据库记录消失为准。
func (s *AdminLabService) Delete(id string) error {
	app, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// slug 已在安装时校验过，但仍拼一次越界检查：如果历史数据里混进了
	// 异常的 slug，这里的 RemoveAll 会删掉 appsDir 之外的目录。
	dir := filepath.Join(s.appsDir, app.Slug)
	if withinDir(s.appsDir, dir) {
		_ = os.RemoveAll(dir)
	}

	return s.repo.Delete(id)
}

// AdminItem 按 id 取后台条目，供修改后的回读与测试使用。
func (s *AdminLabService) AdminItem(id string) (*dto.AdminLabAppItem, error) {
	app, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	item := toAdminLabAppItem(app)
	return &item, nil
}

// withinDir 判断 target 是否位于 base 之内（含 base 自身）。
//
// 用 filepath.Rel 判断而不是字符串前缀：前缀比较会把 "/a/bc" 误判成在 "/a/b" 内。
// 与 AdminAssetService.LocalPathFromURL 的复核方式是同一思路。
func withinDir(base, target string) bool {
	absBase, err := filepath.Abs(base)
	if err != nil {
		return false
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// isUniqueViolation 判断错误是否是唯一约束冲突。
//
// 依赖驱动返回的错误文本：glebarez/sqlite 不导出可 errors.Is 的类型化错误。
// 代价是替换驱动时这里会失效，表现是「slug 冲突回 500 而不是 400」，
// 属于可接受的降级——安装本身仍然会失败，只是错误分类不够精确。
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "constraint")
}

// toAdminLabAppItem 把模型翻译成后台 DTO。
func toAdminLabAppItem(app *model.LabApp) dto.AdminLabAppItem {
	return dto.AdminLabAppItem{
		ID:          app.ID,
		Slug:        app.Slug,
		Name:        app.Name,
		Description: app.Description,
		Enabled:     app.Enabled,
		EntryFile:   app.EntryFile,
		GoVersion:   app.GoVersion,
		Size:        app.Size,
		UploadedBy:  app.UploadedBy,
		CreatedAt:   app.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   app.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

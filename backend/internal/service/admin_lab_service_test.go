package service

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// repoForTest 建一个绑定测试库的 LabAppRepository。
func repoForTest(db *gorm.DB) *repository.LabAppRepository {
	return repository.NewLabAppRepository(db)
}

// updateReq 造一个只改启用状态的更新请求。
func updateReq(enabled bool) dto.AdminLabAppUpdateRequest {
	return dto.AdminLabAppUpdateRequest{Enabled: &enabled}
}

// dtoUpdateName 造一个只改名称的更新请求（enabled 为 nil，表示不改）。
func dtoUpdateName(name string) dto.AdminLabAppUpdateRequest {
	return dto.AdminLabAppUpdateRequest{Name: &name}
}

// buildZip 把「相对路径 → 内容」打成 zip，用于构造上传样例。
func buildZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range files {
		f, err := w.Create(name)
		require.NoError(t, err)
		_, err = f.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	return buf.Bytes()
}

// fakeGoWasm 造一个「看起来像 Go 产物」的最小 wasm。
//
// 只满足两条校验：\0asm 魔数与 go:buildid 段名。真实产物由 Go 编译器生成，
// 这里的目的是验证校验逻辑本身，不是模拟完整模块结构。
func fakeGoWasm(goVersion string) []byte {
	header := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}
	// custom section：id=0，长度随口给，段名 "go:buildid"。
	section := append([]byte{0x00, 0x10}, []byte("go:buildid")...)
	section = append(section, []byte(" "+goVersion+" ")...)
	return append(header, section...)
}

// newLabTestService 建一个落在临时目录的 AdminLabService，并返回该目录。
func newLabTestService(t *testing.T) (*AdminLabService, string) {
	t.Helper()
	db := testutil.NewTestDB(t)
	dir := t.TempDir()
	return NewAdminLabService(repoForTest(db), dir), dir
}

// TestLabInstall_RejectsPathTraversal 确认 zip 里的越界路径会被拒绝。
//
// 这是整条上传链路最关键的一条：漏了它，一个构造过的 zip 就能把文件写到
// 站点任意位置（覆盖数据库、后端二进制、其它应用的文件）。
func TestLabInstall_RejectsPathTraversal(t *testing.T) {
	svc, dir := newLabTestService(t)

	cases := []struct {
		name string
		path string
	}{
		{"上跳一级", "../evil.wasm"},
		{"上跳多级", "../../evil.wasm"},
		{"绝对路径", "/etc/evil.wasm"},
		{"内嵌上跳", "a/../../evil.wasm"},
		{"反斜杠", `..\evil.wasm`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bundle := buildZip(t, map[string][]byte{
				"index.html": []byte("<html></html>"),
				c.path:       fakeGoWasm("go1.26.8"),
			})

			_, err := svc.Install(LabAppUpload{
				Slug: "traversal-test", Name: "越界测试", Bundle: bundle,
			})
			require.Error(t, err)
			assert.True(t, errors.Is(err, ErrLabUploadInvalid), "应当归类为上传内容非法: %v", err)

			// 关键断言：安装根目录下不应出现任何东西。
			entries, readErr := os.ReadDir(dir)
			require.NoError(t, readErr)
			assert.Empty(t, entries, "被拒绝的上传不应留下任何目录")
		})
	}
}

// TestLabInstall_RejectsNonGoWasm 确认非 Go 产物的 wasm 会被拒绝。
//
// 这不是安全边界（同源 iframe 里 wasm 本来就能做任何事），而是可维护性边界：
// 缺少它，一个 C/Emscripten 产物能装进来，然后在前台以「版本不匹配」的形式炸掉。
func TestLabInstall_RejectsNonGoWasm(t *testing.T) {
	svc, _ := newLabTestService(t)

	// 合法魔数，但没有 go:buildid 段。
	notGo := append([]byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}, []byte("some-other-data")...)
	bundle := buildZip(t, map[string][]byte{
		"index.html": []byte("<html></html>"),
		"app.wasm":   notGo,
	})

	_, err := svc.Install(LabAppUpload{Slug: "not-go", Name: "非 Go 产物", Bundle: bundle})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrLabUploadInvalid))
	assert.Contains(t, err.Error(), "go:buildid")
}

// TestLabInstall_RejectsBadMagic 确认非 wasm 文件被拒绝。
func TestLabInstall_RejectsBadMagic(t *testing.T) {
	svc, _ := newLabTestService(t)

	bundle := buildZip(t, map[string][]byte{
		"index.html": []byte("<html></html>"),
		"app.wasm":   []byte("MZ this is a PE executable, not wasm"),
	})

	_, err := svc.Install(LabAppUpload{Slug: "bad-magic", Name: "坏魔数", Bundle: bundle})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrLabUploadInvalid))
	assert.Contains(t, err.Error(), "魔数")
}

// TestLabInstall_RejectsMissingWasm 确认包里没有 wasm 时被拒绝。
func TestLabInstall_RejectsMissingWasm(t *testing.T) {
	svc, _ := newLabTestService(t)

	bundle := buildZip(t, map[string][]byte{"index.html": []byte("<html></html>")})
	_, err := svc.Install(LabAppUpload{Slug: "no-wasm", Name: "无 wasm", Bundle: bundle})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrLabUploadInvalid))
}

// TestLabInstall_RejectsInvalidSlug 确认 slug 规则生效。
func TestLabInstall_RejectsInvalidSlug(t *testing.T) {
	svc, _ := newLabTestService(t)

	bundle := buildZip(t, map[string][]byte{
		"index.html": []byte("<html></html>"),
		"app.wasm":   fakeGoWasm("go1.26.8"),
	})

	for _, badSlug := range []string{"UpperCase", "under_score", "../escape", "中文", ""} {
		_, err := svc.Install(LabAppUpload{Slug: badSlug, Name: "x", Bundle: bundle})
		require.Errorf(t, err, "slug %q 应当被拒绝", badSlug)
		assert.True(t, errors.Is(err, ErrLabUploadInvalid), "slug %q: %v", badSlug, err)
	}
}

// TestLabInstall_HappyPathAndroidDisabledByDefault 覆盖安装成功的主路径。
//
// 重点断言两件事：产物确实落到了 <appsDir>/<slug>/ 下、并且默认是停用状态。
// 默认停用是这次设计里唯一的「安全默认值」，回归掉了就等于上传即上线。
func TestLabInstall_HappyPathAndroidDisabledByDefault(t *testing.T) {
	svc, dir := newLabTestService(t)

	bundle := buildZip(t, map[string][]byte{
		"index.html":    []byte("<html><body>hello</body></html>"),
		"app.wasm":      fakeGoWasm("go1.26.8"),
		"assets/app.js": []byte("console.log('nested')"),
	})

	item, err := svc.Install(LabAppUpload{
		Slug: "chat", Name: "实时聊天室", Description: "匿名聊天", Bundle: bundle,
	})
	require.NoError(t, err)
	require.NotNil(t, item)

	assert.Equal(t, "chat", item.Slug)
	assert.False(t, item.Enabled, "上传后默认必须是不启用")
	assert.Equal(t, "index.html", item.EntryFile)
	assert.Equal(t, "go1.26.8", item.GoVersion, "应当从 wasm 里解析出 Go 版本")

	// 产物落在按 slug 隔离的目录里，且子目录结构保留。
	entryPath := filepath.Join(dir, "chat", "index.html")
	content, err := os.ReadFile(entryPath)
	require.NoError(t, err, "入口文件应当落盘")
	assert.Contains(t, string(content), "hello")

	nestedPath := filepath.Join(dir, "chat", "assets", "app.js")
	assert.FileExists(t, nestedPath, "子目录文件应当保留层级")

	// 不应该留下任何 .install-* 临时目录。
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, e := range entries {
		assert.NotContains(t, e.Name(), ".install-", "安装成功后临时目录必须被清理")
	}
}

// TestLabInstall_DuplicateSlugRejected 确认 slug 冲突给出可识别的错误。
func TestLabInstall_DuplicateSlugRejected(t *testing.T) {
	svc, _ := newLabTestService(t)

	bundle := buildZip(t, map[string][]byte{
		"index.html": []byte("<html></html>"),
		"app.wasm":   fakeGoWasm("go1.26.8"),
	})

	_, err := svc.Install(LabAppUpload{Slug: "dup", Name: "第一次", Bundle: bundle})
	require.NoError(t, err)

	_, err = svc.Install(LabAppUpload{Slug: "dup", Name: "第二次", Bundle: bundle})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrLabSlugTaken), "应当归类为 slug 冲突: %v", err)
}

// TestLabService_PublicListHidesDisabled 确认公开侧不返回未启用的应用。
//
// 这是「后台控制前台是否展示」这条需求的落点：光有 enabled 列不够，
// 公开查询必须自己过滤，否则把停用状态存下来也没人看。
func TestLabService_PublicListHidesDisabled(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := repoForTest(db)
	adminSvc := NewAdminLabService(repo, t.TempDir())
	pubSvc := NewLabService(repo)

	bundle := buildZip(t, map[string][]byte{
		"index.html": []byte("<html></html>"),
		"app.wasm":   fakeGoWasm("go1.26.8"),
	})
	installed, err := adminSvc.Install(LabAppUpload{Slug: "hidden-app", Name: "未上线", Bundle: bundle})
	require.NoError(t, err)

	// 安装后默认停用：公开列表里不应出现。
	result, err := pubSvc.ListApps("", "", 1, 12)
	require.NoError(t, err)
	assert.Empty(t, result.List, "未启用的应用不应出现在公开列表里")

	// 未启用时按 slug 取详情也应拿不到（与不存在同样处理，避免被探测）。
	got, err := pubSvc.GetEnabledApp("hidden-app")
	require.NoError(t, err)
	assert.Nil(t, got)

	// 启用后应当出现。
	enabled := true
	_, err = adminSvc.Update(installed.ID, updateReq(enabled))
	require.NoError(t, err)

	result, err = pubSvc.ListApps("", "", 1, 12)
	require.NoError(t, err)
	require.Len(t, result.List, 1)
	assert.Equal(t, "hidden-app", result.List[0].Slug)

	got, err = pubSvc.GetEnabledApp("hidden-app")
	require.NoError(t, err)
	require.NotNil(t, got)
}

// TestLabUpdate_PartialUpdateKeepsEnabled 确认「只改名」不会顺手把应用停用。
//
// 字段用指针正是为了这个：rename 请求没带 enabled，就不该改动启用状态。
func TestLabUpdate_PartialUpdateKeepsEnabled(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := repoForTest(db)
	svc := NewAdminLabService(repo, t.TempDir())

	bundle := buildZip(t, map[string][]byte{
		"index.html": []byte("<html></html>"),
		"app.wasm":   fakeGoWasm("go1.26.8"),
	})
	item, err := svc.Install(LabAppUpload{Slug: "rename-me", Name: "旧名字", Bundle: bundle})
	require.NoError(t, err)

	enabled := true
	_, err = svc.Update(item.ID, updateReq(enabled))
	require.NoError(t, err)

	// 只改名称，enabled 传 nil。
	newName := "新名字"
	updated, err := svc.Update(item.ID, dtoUpdateName(newName))
	require.NoError(t, err)
	assert.Equal(t, "新名字", updated.Name)
	assert.True(t, updated.Enabled, "只改名不应把应用停用")
}

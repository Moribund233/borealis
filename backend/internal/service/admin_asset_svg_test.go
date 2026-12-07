package service

import (
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/molder/borealis/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// SVG 是"图片"，但本质是可执行文档：内嵌 <script>、on* 事件属性、<foreignObject>
// 里的 HTML、以及 javascript: 形式的链接，都会被浏览器在图片被直接打开时执行。
// 资源接口是按 file_key 直出的，等于给上传者一个同源脚本执行入口（存储型 XSS）。
//
// 处理策略是"能确认安全才收"：拒绝带可执行内容的 SVG，而不是删掉隐患片段后
// 静默改写用户的文件——改写过的 SVG 看起来提交成功了，实际渲染结果已经变了。

const benignSVG = `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
  <rect width="10" height="10" fill="#00d4ff"/>
</svg>`

func newSVGTestService(t *testing.T) *AdminAssetService {
	t.Helper()
	svc, _ := newAdminAssetService(t)
	return svc
}

func TestAdminAssetService_Upload_BenignSVGIsAccepted(t *testing.T) {
	svc := newSVGTestService(t)
	fh := makeMultipartFile(t, "logo.svg", benignSVG)

	items, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.NoError(t, err, "不含脚本的 SVG 应当可以上传")
	require.Len(t, items, 1)
	assert.Equal(t, "logo.svg", items[0].FileName)
}

func TestAdminAssetService_Upload_RejectsSVGWithScriptTag(t *testing.T) {
	svc := newSVGTestService(t)
	payload := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(document.cookie)</script></svg>`
	fh := makeMultipartFile(t, "evil.svg", payload)

	_, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.Error(t, err)
	assert.Contains(t, strings.ToLower(err.Error()), "svg")
}

func TestAdminAssetService_Upload_RejectsSVGWithEventAttribute(t *testing.T) {
	svc := newSVGTestService(t)
	payload := `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"><rect width="10" height="10"/></svg>`
	fh := makeMultipartFile(t, "evil.svg", payload)

	_, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.Error(t, err)
}

func TestAdminAssetService_Upload_RejectsSVGWithJavascriptHref(t *testing.T) {
	svc := newSVGTestService(t)
	payload := `<svg xmlns="http://www.w3.org/2000/svg"><a href="javascript:alert(1)"><text>x</text></a></svg>`
	fh := makeMultipartFile(t, "evil.svg", payload)

	_, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.Error(t, err)
}

func TestAdminAssetService_Upload_RejectsSVGWithForeignObject(t *testing.T) {
	svc := newSVGTestService(t)
	payload := `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><iframe src="https://example.com"/></foreignObject></svg>`
	fh := makeMultipartFile(t, "evil.svg", payload)

	_, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.Error(t, err)
}

// 被拒绝的上传不能在磁盘上留残留文件——否则文件虽无记录，仍可被猜到路径后直出。
func TestAdminAssetService_Upload_RejectedSVGLeavesNoFile(t *testing.T) {
	svc, uploadDir := newAdminAssetService(t)
	payload := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`
	fh := makeMultipartFile(t, "evil.svg", payload)

	_, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.Error(t, err)

	var written []string
	require.NoError(t, filepath.Walk(uploadDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			written = append(written, path)
		}
		return nil
	}))
	assert.Empty(t, written, "被拒绝的文件不应写盘")
}

// 校验只看扩展名会漏掉"改名成 .svg 的其他类型"；这里确认非 SVG 内容不会被当成 SVG 放行。
func TestAdminAssetService_Upload_SVGThatIsNotActuallySVGIsRejected(t *testing.T) {
	svc := newSVGTestService(t)
	fh := makeMultipartFile(t, "fake.svg", "plain text pretending to be svg")

	_, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.Error(t, err)
}

// 大小写不影响判定：.SVG 与 .svg 走同一套校验。
func TestAdminAssetService_Upload_UppercaseSVGExtensionAlsoChecked(t *testing.T) {
	svc := newSVGTestService(t)
	payload := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`
	fh := makeMultipartFile(t, "EVIL.SVG", payload)

	_, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.Error(t, err)
}

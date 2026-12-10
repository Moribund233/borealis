package handler

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/internal/service"
	"github.com/molder/borealis/pkg/response"
)

// labExecAllowedExts 是允许投递给浏览器的文件扩展名。
//
// .js 是必须的：Go 的 wasm 运行时要靠 wasm_exec.js 引导，应用自带的引导脚本
// 必须能加载，否则整个 wasm 起不来。这一点和「不给任意脚本执行入口」并不冲突——
// 能在同源 iframe 里跑的 wasm 本来就能做任何事，多拦一个 .js 换不到任何安全性，
// 只会让 Go 应用根本无法运行。
//
// 其余类型按用途收敛：只放行应用页面渲染所需的静态资源。
var labExecAllowedExts = map[string]bool{
	".html": true,
	".htm":  true,
	".wasm": true,
	".js":   true,
	".mjs":  true,
	".css":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".svg":  true,
	".webp": true,
	".ico":  true,
	".woff": true,
	".woff2": true,
	".ttf":  true,
	".json": true,
	".txt":  true,
	".map":  true,
}

// LabHandler 处理实验室应用的公开访问。
type LabHandler struct {
	labService *service.LabService
	// appsDir 是后台安装的应用根目录（可写）。
	appsDir string
	// builtinDir 是随仓库发布的只读应用目录，可为空。
	// 查文件时先看 appsDir，再看 builtinDir：同名时以管理员上传的为准。
	builtinDir string
}

// NewLabHandler 绑定依赖并返回实例，自身不发起 IO。
//
// builtinDir 留空表示没有内置应用；它只参与读取，删除应用时不会碰它。
func NewLabHandler(labService *service.LabService, appsDir, builtinDir string) *LabHandler {
	return &LabHandler{labService: labService, appsDir: appsDir, builtinDir: builtinDir}
}

// ListApps 返回前台可见的一页应用（GET /api/lab/apps）。
//
// 只包含已启用的应用；未启用的一律不出现，连「存在但隐藏」这个事实都不暴露。
// q 模糊匹配 slug/名称，slug 精确匹配；page/size 非法时由 service 归一化。
func (h *LabHandler) ListApps(c *gin.Context) {
	q := c.Query("q")
	slug := c.Query("slug")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "12"))

	result, err := h.labService.ListApps(q, slug, page, size)
	if err != nil {
		handleInternalError(c, err, "failed to list lab apps")
		return
	}
	response.OK(c, result)
}

// ServeApp 把某个应用的静态产物直接投递给浏览器（GET /lab/:slug/*filepath）。
//
// 这是整个实验室的核心挂载点：它必须自己完成三件事，不能交给 r.Static——
//   - 只服务 enabled 的应用（r.Static 会无视数据库里的启用状态）；
//   - 拒绝路径穿越（用户在 URL 里写 ../ 就能读到应用目录外的文件）；
//   - 只投递白名单扩展名，不给「在站点源下执行任意脚本」的入口。
//
// 为什么不用前端 iframe 指向 /uploads：上传目录是平铺的、由资源系统管理，
// 而应用是有启用状态、有独立目录、可整体删除的对象，两者的生命周期不同。
//
// 同一应用内不存在的文件一律 404，不回落到 SPA 的 index.html——
// 那会让浏览器把一份 HTML 当 wasm 解析，报出难以定位的语法错误。
func (h *LabHandler) ServeApp(c *gin.Context) {
	slugParam := c.Param("slug")

	// 先确认应用存在且已启用。未启用与不存在同样返回 404，避免被用来探测。
	app, err := h.labService.GetEnabledApp(slugParam)
	if err != nil {
		handleInternalError(c, err, "failed to resolve lab app")
		return
	}
	if app == nil {
		response.NotFound(c, "lab app not found")
		return
	}

	// gin 的 :slug 后接 *filepath，根路径访问时 filepath 是 "/"，归一成入口页。
	relFile := strings.TrimPrefix(c.Param("filepath"), "/")
	if relFile == "" {
		// 目录请求补上入口页；前端 iframe 通常直接请求入口页，这条是兜底。
		relFile = app.EntryFile
	}

	// cleanArchivePath 同时负责拒绝越界与归一化，与安装时的校验复用同一套规则。
	cleaned, err := cleanLabRelPath(relFile)
	if err != nil {
		response.NotFound(c, "lab app file not found")
		return
	}

	ext := strings.ToLower(path.Ext(cleaned))
	if !labExecAllowedExts[ext] {
		// 明确拒绝而不是当附件下载：应用不需要这类文件，静默放行只会扩大攻击面。
		response.NotFound(c, "lab app file not found")
		return
	}

	// 先查可写目录（后台上传的应用），再查内置目录（随仓库发布的示例）。
	// 同名时上传的优先，这样管理员可以用上传覆盖一个内置应用的表现。
	for _, root := range []string{h.appsDir, h.builtinDir} {
		if root == "" {
			continue
		}
		appRoot := filepath.Join(root, app.Slug)
		fullPath := filepath.Join(appRoot, filepath.FromSlash(cleaned))
		// 纵深防御：拼接后再用 Rel 复核一次确实落在应用目录内。
		if !labPathWithin(appRoot, fullPath) {
			continue
		}
		info, err := os.Stat(fullPath)
		if err != nil || info.IsDir() {
			continue
		}
		// 由 gin 按扩展名给出 Content-Type（.wasm 会得到 application/wasm）。
		// 显式设 nosniff 已经在全局中间件里，这里不重复。
		//
		// 必须显式声明 no-cache，不能只靠 c.File 的 Last-Modified：
		// 只有 Last-Modified 而没有 Cache-Control 时，浏览器会做**启发式缓存**
		// （常取文件年龄的 10%），于是重新构建应用后仍拿旧文档。表现出来就是
		// 「改了 index.html 但页面没变」，极难定位。
		//
		// no-cache 不是不缓存：它要求每次带 ETag/Last-Modified 回源校验，
		// 未变更时仍是 304，代价只有一次往返；wasm/JS 同理，保证应用与后台
		// 上传的产物版本一致。
		c.Header("Cache-Control", "no-cache")
		c.File(fullPath)
		return
	}

	response.NotFound(c, "lab app file not found")
}

// cleanLabRelPath 校验并归一化应用内相对路径。
//
// 与 service 层的 cleanArchivePath 规则一致，这里独立实现是为了不让 handler
// 依赖 service 的内部工具函数——两处都拒绝绝对路径、反斜杠与 .. 上跳。
func cleanLabRelPath(name string) (string, error) {
	if name == "" {
		return "", errors.New("empty path")
	}
	if strings.Contains(name, `\`) {
		return "", errors.New("backslash not allowed")
	}
	if path.IsAbs(name) || strings.HasPrefix(name, "/") {
		return "", errors.New("absolute path not allowed")
	}
	cleaned := path.Clean(name)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", errors.New("path escapes app dir")
	}
	if strings.Contains(cleaned, "..") {
		return "", errors.New("path contains parent reference")
	}
	return cleaned, nil
}

// labPathWithin 判断 target 是否位于 base 之内。
func labPathWithin(base, target string) bool {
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

// Command labtool 是实验室应用唯一的构建入口。
//
// 为什么用 Go 而不是 shell/PowerShell 脚本：这个工程本来就必须装 Go 才能编译
// wasm，所以用一个 Go 程序不引入任何新依赖，却同时解决了三件事——
//   - 跨平台：Windows 与 Linux（含 lab-builder 容器）跑同一条命令、同一份逻辑；
//   - 不会分叉：之前 build.ps1 与 entrypoint.sh 各写一遍，已经出现了差异；
//   - 模板一致：new 子命令保证新应用天然符合约定，不需要人肉复制旧应用。
//
// 用法：
//
//	go run ./cmd/labtool new  <name>     # 从模板创建一个新应用
//	go run ./cmd/labtool build [name...] # 构建（不指定则构建全部）
//	go run ./cmd/labtool package <name>  # 打成可上传到后台的 zip
//	go run ./cmd/labtool list            # 列出全部应用
//
// 环境变量 LAB_OUT_DIR 指定构建输出目录，默认 ../backend/data/lab
// （与后端 LAB_APPS_DIR 的默认值一致）。
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/template"
)

// appDirName 是应用源码目录名。与构建产物目录分开：这里是源，产物在 out。
const appDirName = "apps"

// templateDirName 是应用模板目录。
//
// 下划线开头的目录不会被当成应用（见 discoverApps）：模板本身不是可运行的应用，
// 如果被当成一个应用去构建，它会在前台列表里多出一个没有意义的条目。
const templateDirName = "_template"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "new":
		err = runNew(args)
	case "build":
		err = runBuild(args)
	case "package":
		err = runPackage(args)
	case "list":
		err = runList()
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "\n[ERROR] %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	// 用 Printf 拼装而不是把变量插进反引号字符串里：反引号里不能再出现反引号，
	// 之前那样写直接把字符串截断了。
	fmt.Printf(`labtool — 实验室应用的构建工具

用法:
  go run ./cmd/labtool new <name> [W:H]  从模板创建新应用（默认画布 16:10）
  go run ./cmd/labtool build [name...]  构建应用（不指定则全部）
  go run ./cmd/labtool package <name>   打成可上传后台的 zip
  go run ./cmd/labtool list             列出全部应用

约定:
  应用源码在 %s/<name>/，必须是 package main 且带 js/wasm 构建标签
  入口文件为 index.html，构建产物为 boot.wasm + wasm_exec.js
  画布规格（如 9:16）在创建时定死，写进 index.html 的 labMeta.canvas
  下划线开头的目录（如 %s）不视为应用
`, appDirName, templateDirName)
}

// root 返回 lab 模块根目录（本文件所在的 cmd/labtool 的上两级）。
//
// 用可执行文件位置不可靠（go run 会把产物放到临时目录），因此退而用工作目录：
// 所有子命令都要求从 lab/ 目录内执行，这一点在 usage 里写明。
// 传入子命令的相对路径时，统一以当前目录为基准。
func labRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	// 允许从 lab/ 或 lab/cmd/labtool 之类的子目录执行：向上找到含 go.mod 且
	// 有 apps 目录的那一级。
	dir := wd
	for i := 0; i < 4; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			if _, err := os.Stat(filepath.Join(dir, appDirName)); err == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("找不到 lab 根目录（需从 lab/ 或其子目录执行）")
}

// outDir 返回构建输出目录。
func outDir(root string) string {
	if v := strings.TrimSpace(os.Getenv("LAB_OUT_DIR")); v != "" {
		return v
	}
	return filepath.Join(root, "..", "backend", "data", "lab")
}

// parseIntPair 解析 "9:16" 这种画布规格。
//
// 允许 ":" 与 "x" 两种分隔符：写的人不一定会记得用哪个，
// 而它们的含义在这里完全一致，没有必要报错。
func parseIntPair(s string) (int, int, error) {
	s = strings.TrimSpace(s)
	sep := ""
	for _, c := range []string{":", "x", "X", "*"} {
		if strings.Contains(s, c) {
			sep = c
			break
		}
	}
	if sep == "" {
		return 0, 0, fmt.Errorf("画布规格应为 W:H，例如 9:16")
	}
	parts := strings.SplitN(s, sep, 2)
	w, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("画布宽度不是整数: %q", parts[0])
	}
	h, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("画布高度不是整数: %q", parts[1])
	}
	if w <= 0 || h <= 0 {
		return 0, 0, fmt.Errorf("画布宽高必须为正数: %s", s)
	}
	return w, h, nil
}

// runNew 从模板创建一个新应用。
func runNew(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法: labtool new <name> [WxH，默认 16:10]")
	}
	name := strings.TrimSpace(args[0])
	if err := validateAppName(name); err != nil {
		return err
	}

	// 画布规格：应用的设计尺寸，创建时定死。
	// 不传就按 16:10（横向桌面应用的常见比例），竖向应用自己传 9:16。
	canvasW, canvasH := 16, 10
	if len(args) > 1 {
		var err error
		if canvasW, canvasH, err = parseIntPair(args[1]); err != nil {
			return err
		}
	}

	root, err := labRoot()
	if err != nil {
		return err
	}

	srcDir := filepath.Join(root, templateDirName)
	if _, err := os.Stat(srcDir); err != nil {
		return fmt.Errorf("模板目录不存在: %s", srcDir)
	}

	destDir := filepath.Join(root, appDirName, name)
	if _, err := os.Stat(destDir); err == nil {
		return fmt.Errorf("应用已存在: %s", destDir)
	}

	// 模板里的 .tmpl 文件在写出去时去掉后缀，并做变量替换。
	// 只替换 {{.Name}} 这类明确占位符，不做任何模板逻辑——
	// 应用之间应当是独立的源码，不是被生成器套娃出来的形状。
	err = filepath.WalkDir(srcDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}

		target := filepath.Join(destDir, strings.TrimSuffix(rel, ".tmpl"))

		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if strings.HasSuffix(path, ".tmpl") {
			tpl, err := template.New(filepath.Base(path)).Parse(string(content))
			if err != nil {
				return fmt.Errorf("模板解析失败 %s: %w", rel, err)
			}
			var buf strings.Builder
			data := struct {
				Name, Slug, Ident string
				CanvasW, CanvasH  int
			}{
				Name:    name,
				Slug:    name,
				Ident:   jsIdent(name),
				CanvasW: canvasW,
				CanvasH: canvasH,
			}
			if err := tpl.Execute(&buf, data); err != nil {
				return err
			}
			content = []byte(buf.String())
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o644)
	})
	if err != nil {
		return err
	}

	fmt.Printf("已创建应用: %s/apps/%s\n", root, name)
	fmt.Println("下一步:")
	fmt.Printf("  go run ./cmd/labtool build %s\n", name)
	return nil
}

// jsIdent 把应用名转成合法的 JS 标识符片段。
//
// 应用名允许连字符（demo-app），但 window["demo-appPing"] 虽然能被创建，
// 却无法用点号调用、在调试器里也不直观。转成 demo_appPing。
func jsIdent(name string) string {
	return strings.ReplaceAll(name, "-", "_")
}

// validateAppName 校验应用名。
//
// 规则与后端 slug 一致（小写字母、数字、连字符）：应用名会直接成为目录名与
// URL 段，在这里就拦住不合法的名字，比装到后台才发现 slug 非法要好。
func validateAppName(name string) error {
	if name == "" {
		return fmt.Errorf("应用名不能为空")
	}
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-'
		if !ok {
			return fmt.Errorf("应用名只能包含小写字母、数字与连字符，非法字符: %q", r)
		}
	}
	return nil
}

// discoverApps 列出全部可构建的应用。
//
// 跳过下划线开头的目录：那是模板与工具目录，不是应用。
func discoverApps(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, appDirName))
	if err != nil {
		return nil, err
	}
	var apps []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		apps = append(apps, e.Name())
	}
	sort.Strings(apps)
	return apps, nil
}

// runBuild 构建一个或多个应用。
func runBuild(args []string) error {
	root, err := labRoot()
	if err != nil {
		return err
	}

	apps := args
	if len(apps) == 0 {
		if apps, err = discoverApps(root); err != nil {
			return err
		}
		if len(apps) == 0 {
			return fmt.Errorf("%s 下没有任何应用", appDirName)
		}
	}

	wasmExec, err := findWasmExec()
	if err != nil {
		return err
	}

	out := outDir(root)
	for _, app := range apps {
		if err := buildOne(root, out, wasmExec, app); err != nil {
			return err
		}
	}
	return nil
}

// findWasmExec 定位 wasm_exec.js。
//
// 必须用**本机当前 Go** 的那一份：它与编译 wasm 的编译器版本强耦合，
// 版本不一致时浏览器只会抛一个难以定位的运行时异常。
// Go 1.24+ 放在 lib/wasm，更早的在 misc/wasm。
func findWasmExec() (string, error) {
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return "", fmt.Errorf("无法执行 go env GOROOT: %w", err)
	}
	base := strings.TrimSpace(string(goroot))
	for _, rel := range []string{
		filepath.Join("lib", "wasm", "wasm_exec.js"),
		filepath.Join("misc", "wasm", "wasm_exec.js"),
	} {
		p := filepath.Join(base, rel)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("在 %s 下找不到 wasm_exec.js（试过 lib/wasm 与 misc/wasm）", base)
}

// buildOne 构建单个应用并复制静态资源。
func buildOne(root, out, wasmExec, app string) error {
	srcDir := filepath.Join(root, appDirName, app)
	if _, err := os.Stat(srcDir); err != nil {
		return fmt.Errorf("应用不存在: %s", srcDir)
	}
	if _, err := os.Stat(filepath.Join(srcDir, "index.html")); err != nil {
		return fmt.Errorf("应用 %s 缺少 index.html（前台会加载不到入口页）", app)
	}

	destDir := filepath.Join(out, app)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}

	fmt.Printf("=== building %s ===\n", app)

	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w",
		"-o", filepath.Join(destDir, "boot.wasm"), "./"+appDirName+"/"+app)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build 失败 (%s): %w", app, err)
	}

	if err := copyFile(wasmExec, filepath.Join(destDir, "wasm_exec.js")); err != nil {
		return err
	}

	// 复制除 *.go 之外的文件，保留子目录结构。
	// 不复制源码：它不该出现在交付产物里。
	err := filepath.WalkDir(srcDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		return copyFile(path, filepath.Join(destDir, rel))
	})
	if err != nil {
		return err
	}

	info, err := os.Stat(filepath.Join(destDir, "boot.wasm"))
	if err != nil {
		return err
	}
	fmt.Printf("  boot.wasm    %d bytes\n", info.Size())
	fmt.Printf("  output       %s\n", destDir)
	return nil
}

// runPackage 把构建产物打成 zip，用于后台上传。
func runPackage(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法: labtool package <name>")
	}
	app := args[0]

	root, err := labRoot()
	if err != nil {
		return err
	}
	srcDir := filepath.Join(outDir(root), app)
	if _, err := os.Stat(srcDir); err != nil {
		return fmt.Errorf("产物不存在，请先 build: %s", srcDir)
	}

	zipPath := filepath.Join(outDir(root), app+".zip")
	f, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	err = filepath.WalkDir(srcDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		// zip 内一律用正斜杠：规范如此，Windows 的反斜杠会让解压出来的
		// 路径在 Linux 上变成一个奇怪的文件名。
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		src, err := os.Open(path)
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(w, src)
		return err
	})
	if err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}

	info, err := os.Stat(zipPath)
	if err != nil {
		return err
	}
	fmt.Printf("已打包: %s (%d bytes)\n", zipPath, info.Size())
	fmt.Println("可在后台「实验室」页面用这个 zip 上传。")
	return nil
}

// runList 列出全部应用。
func runList() error {
	root, err := labRoot()
	if err != nil {
		return err
	}
	apps, err := discoverApps(root)
	if err != nil {
		return err
	}
	if len(apps) == 0 {
		fmt.Println("没有应用。用 labtool new <name> 创建一个。")
		return nil
	}
	out := outDir(root)
	for _, app := range apps {
		built := "未构建"
		if info, err := os.Stat(filepath.Join(out, app, "boot.wasm")); err == nil {
			built = fmt.Sprintf("已构建 %.1f MB", float64(info.Size())/1024/1024)
		}
		fmt.Printf("%-12s %s\n", app, built)
	}
	return nil
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

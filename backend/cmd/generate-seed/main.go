package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// deterministicID 根据作用域与唯一名称生成稳定的 UUID v5，
// 保证多次重新生成 seed.sql 时主键不变，便于版本控制。
func deterministicID(scope, name string) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(scope+":"+name)).String()
}

func mustDate(s string) *time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return &t
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func sqlEscape(s string) string {
	s = strings.ReplaceAll(s, "'", "''")
	s = strings.ReplaceAll(s, "\\", "\\\\")
	return s
}

// sqlText 把一段文本渲染成完整的 SQL 字符串字面量表达式（含引号）。
//
// 换行必须走 char(10) 拼接，不能直接写进字面量里：internal/seed 的 execSeedSQL
// 是逐行扫描、按行尾分号切语句的，字面量里出现裸换行会被拆成两行并且用空格重新
// 拼起来——结果是作者简介这类多行文案上线后变成一个空格，前后端都看不出来是
// 什么时候丢的。单行文本仍然渲染成普通 '...'，保持 seed.sql 的可读性。
func sqlText(s string) string {
	if !strings.Contains(s, "\n") {
		return "'" + sqlEscape(s) + "'"
	}
	parts := strings.Split(s, "\n")
	quoted := make([]string, 0, len(parts))
	for _, p := range parts {
		quoted = append(quoted, "'"+sqlEscape(p)+"'")
	}
	return strings.Join(quoted, " || char(10) || ")
}

func main() {
	categories := []struct {
		ID    string
		Label string
		Color string
		Count int
		IsNew bool
	}{
		// 配色取自主站设计稿的低饱和色板：青绿 / 天蓝 / 薰衣草 / 赭金 / 玫粉。
		// 不要再退回旧终端主题的高饱和霓虹色（#00d4ff 那一套），它在浅色玻璃
		// 背景上会直接糊掉。
		{ID: deterministicID("category", "Frontend"), Label: "Frontend", Color: "#3b8fd4", Count: 18},
		{ID: deterministicID("category", "Backend"), Label: "Backend", Color: "#2f9d8f", Count: 14},
		{ID: deterministicID("category", "DevOps"), Label: "DevOps", Color: "#8d7cf0", Count: 6},
		{ID: deterministicID("category", "AI / ML"), Label: "AI / ML", Color: "#d4698a", Count: 5, IsNew: true},
		{ID: deterministicID("category", "System Design"), Label: "System Design", Color: "#c08a2e", Count: 8},
		{ID: deterministicID("category", "Career"), Label: "Career", Color: "#a8721f", Count: 3},
	}

	tagMap := map[string]string{
		"Rust": "rust", "Node.js": "node", "Performance": "",
		"React": "react", "Next.js": "ts", "Architecture": "",
		"DevOps": "devops", "LLM": "ai", "Python": "py",
		"Agent": "devops", "Kubernetes": "devops", "SRE": "devops",
		"Go": "go", "etcd": "devops", "gRPC": "devops", "Docker": "devops",
		"CI/CD": "devops", "FastAPI": "py", "VitePress": "ts", "Vue": "react",
		"CLI": "go", "DevTools": "devops", "K8s": "devops", "Prometheus": "devops",
		"Proxy": "devops", "AI": "ai", "OpenAI": "py", "TypeScript": "ts",
		"System Design": "", "Backend": "", "Frontend": "", "CSS": "",
		"Career": "", "Productivity": "",
	}

	// 稳定顺序输出标签，避免 map 遍历随机导致 seed.sql 产生无意义 diff。
	labels := make([]string, 0, len(tagMap))
	for label := range tagMap {
		labels = append(labels, label)
	}
	sort.Strings(labels)

	tagIDs := make(map[string]string, len(tagMap))
	var tags []struct {
		ID        string
		Label     string
		ClassName string
	}
	for _, label := range labels {
		id := deterministicID("tag", label)
		tagIDs[label] = id
		tags = append(tags, struct {
			ID        string
			Label     string
			ClassName string
		}{ID: id, Label: label, ClassName: tagMap[label]})
	}

	// 分类 id 也建一张表：文章行要写 category_id，按 label 反查。
	categoryIDs := make(map[string]string, len(categories))
	for _, c := range categories {
		categoryIDs[c.Label] = c.ID
	}

	posts := []struct {
		ID            string
		Slug          string
		Num           string
		Title         string
		Excerpt       string
		Date          *time.Time
		ReadTime      string
		Status        string
		Featured      bool
		Views         int64
		CategoryLabel string
		TagLabels     []string
	}{
		{
			ID: deterministicID("post", "distributed-scheduler"), Slug: "distributed-scheduler", Num: "042",
			Title:   "我如何用 Rust 重写 Node.js 服务，性能提升 40 倍",
			Excerpt: "一次真实的性能优化之旅。从事件循环的瓶颈，到 Tokio 的异步模型，再到内存安全的权衡——这不是一个\"Rust 银弹\"的故事，而是一次工程决策的复盘。",
			Date:    mustDate("2025-01-18"), ReadTime: "12 分钟", Status: "published", Featured: true, Views: 12400,
			// 分类必须落在 categories 里已存在的 label 上：前台按分类筛选是
			// 按 label 精确匹配的，写错或留空会让那篇文章在任何分类下都查不到。
			CategoryLabel: "Backend",
			TagLabels:     []string{"Rust", "Node.js", "Performance"},
		},
		{
			ID: deterministicID("post", "rsc-truth"), Slug: "rsc-truth", Num: "041",
			Title:   "React Server Components 的真相：它到底解决了什么问题？",
			Excerpt: "RSC 不是银弹。在深入生产环境一年后，我总结出了它的适用场景、陷阱，以及和传统 SSR 的本质区别。附完整架构图。",
			Date:    mustDate("2025-01-10"), ReadTime: "18 分钟", Status: "published", Featured: false, Views: 8900,
			CategoryLabel: "Frontend",
			TagLabels:     []string{"React", "Next.js", "Architecture"},
		},
		{
			ID: deterministicID("post", "back-to-monolith"), Slug: "back-to-monolith", Num: "040",
			Title:   "为什么我放弃了微服务，回到模块化单体",
			Excerpt: "在经历了 18 个微服务的运维噩梦后，我做出了一个\"倒退\"的决定。这篇文章聊聊单体架构在 2025 年的正确打开方式。",
			Date:    mustDate("2024-12-28"), ReadTime: "15 分钟", Status: "published", Featured: false, Views: 7600,
			CategoryLabel: "System Design",
			TagLabels:     []string{"Architecture", "DevOps", "Node.js"},
		},
		{
			ID: deterministicID("post", "llm-code-review-agent"), Slug: "llm-code-review-agent", Num: "039",
			Title:   "用 LLM 构建代码审查 Agent：从 Prompt 到 Production",
			Excerpt: "我开源了一个基于 GPT-4 的自动 Code Review 工具，已经在 500+ PR 上验证。聊聊 Prompt Engineering、RAG、以及如何避免\"AI 幻觉\"。",
			Date:    mustDate("2024-12-15"), ReadTime: "22 分钟", Status: "published", Featured: false, Views: 5300,
			CategoryLabel: "AI / ML",
			TagLabels:     []string{"LLM", "Python", "Agent"},
		},
		{
			ID: deterministicID("post", "k8s-antipatterns"), Slug: "k8s-antipatterns", Num: "038",
			Title:   "Kubernetes 生产环境的 10 个反模式",
			Excerpt: "跑了 3 年 K8s 集群，我总结了最常见的 10 个坑：从资源配额到 HPA 配置，从探针设置到日志收集——每一个都是真金白银换来的教训。",
			Date:    mustDate("2024-12-02"), ReadTime: "20 分钟", Status: "published", Featured: false, Views: 9200,
			CategoryLabel: "DevOps",
			TagLabels:     []string{"Kubernetes", "SRE", "Architecture"},
		},
	}

	projects := []struct {
		ID           string
		Slug         string
		Name         string
		Description  string
		Stars        int
		Language     string
		LangColor    string
		Icon         string
		IconGradient string
		Featured     bool
		UpdatedAt    *time.Time
		TagLabels    []string
	}{
		{
			ID: deterministicID("project", "scheduler"), Slug: "scheduler", Name: "Scheduler — 分布式任务调度引擎",
			Description: "Go + etcd + gRPC 构建的百万级并发调度引擎。支持 Cron 表达式、DAG 工作流、指数退避重试、死信队列。已在生产环境日均调度 2100 万+ 任务。",
			Stars:       1200, Language: "Go", LangColor: "#00ADD8", Icon: "Zap", IconGradient: "linear-gradient(135deg,#2f9d8f,#3b8fd4)", Featured: true,
			UpdatedAt: mustDate("2025-01-15"), TagLabels: []string{"Go", "etcd", "gRPC", "Docker"},
		},
		{
			ID: deterministicID("project", "codereview-agent"), Slug: "codereview-agent", Name: "CodeReview Agent",
			Description: "基于 LLM 的自动代码审查工具。集成 GitHub PR 流程，支持多语言、自定义规则和增量审查。",
			Stars:       847, Language: "Python", LangColor: "#3572A5", Icon: "Wrench", IconGradient: "linear-gradient(135deg,#3b8fd4,#8d7cf0)",
			TagLabels: []string{"LLM", "CI/CD", "FastAPI"},
		},
		{
			ID: deterministicID("project", "blog-starter"), Slug: "blog-starter", Name: "VitePress Blog Starter",
			Description: "开箱即用的技术博客模板。VitePress + GitHub Pages 零成本部署，支持全文搜索、RSS 和评论。",
			Stars:       623, Language: "TypeScript", LangColor: "#3178c6", Icon: "Monitor", IconGradient: "linear-gradient(135deg,#8d7cf0,#d4698a)",
			TagLabels: []string{"VitePress", "Vue"},
		},
		{
			ID: deterministicID("project", "devkit-cli"), Slug: "devkit-cli", Name: "DevKit CLI",
			Description: "开发者日常工具箱 CLI。一键代码生成、Git 工作流管理、环境配置、Docker 辅助。支持插件系统。",
			Stars:       512, Language: "Go", LangColor: "#00ADD8", Icon: "Settings", IconGradient: "linear-gradient(135deg,#2f9d8f,#3b8fd4)",
			TagLabels: []string{"CLI", "DevTools"},
		},
		{
			ID: deterministicID("project", "observability-stack"), Slug: "observability-stack", Name: "Observability Stack",
			Description: "轻量级可观测性方案。OpenTelemetry + Prometheus + Grafana 一体化部署，含预构建面板和告警规则。",
			Stars:       389, Language: "HCL", LangColor: "#f18e33", Icon: "BarChart3", IconGradient: "linear-gradient(135deg,#c08a2e,#d4698a)",
			TagLabels: []string{"K8s", "Prometheus"},
		},
		{
			ID: deterministicID("project", "package-proxy"), Slug: "package-proxy", Name: "Package Proxy",
			Description: "npm/pip/go 模块代理缓存服务。私有仓库 + 智能缓存 + 依赖审计，提升 CI 构建速度 60%。",
			Stars:       276, Language: "Rust", LangColor: "#DE4C36", Icon: "Package", IconGradient: "linear-gradient(135deg,#d4698a,#8d7cf0)",
			TagLabels: []string{"Rust", "Proxy"},
		},
		{
			ID: deterministicID("project", "ai-commit"), Slug: "ai-commit", Name: "AI Commit",
			Description: "AI 驱动的 Git 提交信息生成器。分析 diff 生成规范化的 Conventional Commits 信息，支持多语言。",
			Stars:       198, Language: "Python", LangColor: "#3572A5", Icon: "Bot", IconGradient: "linear-gradient(135deg,#3b8fd4,#2f9d8f)",
			TagLabels: []string{"AI", "OpenAI"},
		},
	}

	var buf bytes.Buffer
	buf.WriteString("-- Borealis seed data\n")
	buf.WriteString("-- Generated by cmd/generate-seed; do not edit manually unless you know what you are doing.\n\n")

	buf.WriteString("-- categories\n")
	for _, c := range categories {
		fmt.Fprintf(&buf, "INSERT INTO categories (id, label, color, count, is_new, created_at, updated_at) VALUES ('%s', '%s', '%s', %d, %d, datetime('now'), datetime('now'));\n",
			c.ID, sqlEscape(c.Label), sqlEscape(c.Color), c.Count, boolInt(c.IsNew))
	}
	buf.WriteString("\n")

	buf.WriteString("-- tags\n")
	for _, t := range tags {
		fmt.Fprintf(&buf, "INSERT INTO tags (id, label, class_name, created_at, updated_at) VALUES ('%s', '%s', '%s', datetime('now'), datetime('now'));\n",
			t.ID, sqlEscape(t.Label), sqlEscape(t.ClassName))
	}
	buf.WriteString("\n")

	buf.WriteString("-- posts\n")
	for _, p := range posts {
		publishedAt := "NULL"
		if p.Date != nil {
			publishedAt = fmt.Sprintf("'%s'", p.Date.Format("2006-01-02 15:04:05-07:00"))
		}
		// category_id 用 NULL 而不是空串表示"没有分类"：前台按分类筛选是
		// JOIN categories 的，空串会变成一次永远匹配不上的关联，看起来像数据丢了。
		categoryID := "NULL"
		if id, ok := categoryIDs[p.CategoryLabel]; ok {
			categoryID = "'" + id + "'"
		}
		fmt.Fprintf(&buf, "INSERT INTO posts (id, slug, num, title, excerpt, content, date, read_time, status, featured, views, cover_url, published_at, category_id, created_at, updated_at) VALUES ('%s', '%s', '%s', '%s', '%s', '', '%s', '%s', '%s', %d, %d, '', %s, %s, datetime('now'), datetime('now'));\n",
			p.ID, sqlEscape(p.Slug), sqlEscape(p.Num), sqlEscape(p.Title), sqlEscape(p.Excerpt), p.Date.Format("2006-01-02 15:04:05-07:00"), sqlEscape(p.ReadTime), p.Status, boolInt(p.Featured), p.Views, publishedAt, categoryID)
	}
	buf.WriteString("\n")

	buf.WriteString("-- post_tags\n")
	for _, p := range posts {
		for _, label := range p.TagLabels {
			fmt.Fprintf(&buf, "INSERT INTO post_tags (post_id, tag_id) VALUES ('%s', '%s');\n", p.ID, tagIDs[label])
		}
	}
	buf.WriteString("\n")

	buf.WriteString("-- projects\n")
	for _, p := range projects {
		updatedAt := "datetime('now')"
		if p.UpdatedAt != nil {
			updatedAt = fmt.Sprintf("'%s'", p.UpdatedAt.Format("2006-01-02 15:04:05-07:00"))
		}
		fmt.Fprintf(&buf, "INSERT INTO projects (id, slug, name, description, stars, language, lang_color, icon, icon_gradient, featured, links, updated_at, created_at) VALUES ('%s', '%s', '%s', '%s', %d, '%s', '%s', '%s', '%s', %d, '[]', %s, datetime('now'));\n",
			p.ID, sqlEscape(p.Slug), sqlEscape(p.Name), sqlEscape(p.Description), p.Stars, sqlEscape(p.Language), sqlEscape(p.LangColor), sqlEscape(p.Icon), sqlEscape(p.IconGradient), boolInt(p.Featured), updatedAt)
	}
	buf.WriteString("\n")

	buf.WriteString("-- project_tags\n")
	for _, p := range projects {
		for _, label := range p.TagLabels {
			fmt.Fprintf(&buf, "INSERT INTO project_tags (project_id, tag_id) VALUES ('%s', '%s');\n", p.ID, tagIDs[label])
		}
	}
	buf.WriteString("\n")

	socialJSON, _ := json.Marshal([]map[string]string{
		{"label": "GitHub", "url": "https://github.com"},
		{"label": "Twitter", "url": "https://twitter.com"},
		{"label": "RSS", "url": "/rss.xml"},
		{"label": "Mail", "url": "mailto:hello@example.com"},
	})
	// 导航只存"哪些入口被隐藏"，不再下发入口列表本身：path、文案、图标与顺序
	// 都由前端路由表（layouts/siteRoutes.ts）定义，后端描述前端路由必然过时。
	// id 是与前端 SITE_ROUTES 约定的稳定标识，改名会让已存的隐藏项失效。
	// 默认全部可见，与"没有配置"时的行为一致。
	navJSON, _ := json.Marshal(map[string][]string{
		"hidden": {},
	})
	techStackJSON, _ := json.Marshal([]map[string]any{
		{"name": "TypeScript", "level": 95},
		{"name": "React / Next", "level": 92},
		{"name": "Node.js", "level": 90},
		{"name": "Go", "level": 82},
		{"name": "Python", "level": 78},
		{"name": "Rust", "level": 55},
		{"name": "K8s / Docker", "level": 80},
	})
	// 顶栏天气与「今日一句」是后台可编辑的展示文案，设计稿里两者都是静态示例值。
	weatherJSON, _ := json.Marshal(map[string]string{
		"temperature": "18°",
		"city":        "上海",
		"condition":   "晴",
	})
	dailyQuoteJSON, _ := json.Marshal(map[string]string{
		"text":   "简单是可靠的前提。",
		"author": "Edsger W. Dijkstra",
	})
	projectStatsJSON, _ := json.Marshal(map[string]string{
		"total":        "12",
		"stars":        "2.4k",
		"forks":        "340",
		"contributors": "86",
	})
	ghStatsJSON, _ := json.Marshal(map[string]any{
		"repos":         24,
		"stars":         2845,
		"forks":         340,
		"contributions": 1247,
		"openIssues":    12,
		"openPRs":       4,
	})
	languagesJSON, _ := json.Marshal([]map[string]any{
		{"name": "Go", "pct": 35, "color": "#00ADD8"},
		{"name": "TypeScript", "pct": 28, "color": "#3178c6"},
		{"name": "Python", "pct": 18, "color": "#3572A5"},
		{"name": "Rust", "pct": 12, "color": "#DE4C36"},
		{"name": "HCL", "pct": 7, "color": "#f18e33"},
	})
	topReposJSON, _ := json.Marshal([]map[string]string{
		{"name": "scheduler", "stars": "1.2k"},
		{"name": "codereview-agent", "stars": "847"},
		{"name": "blog-starter", "stars": "623"},
		{"name": "devkit-cli", "stars": "512"},
	})

	buf.WriteString("-- site_configs\n")
	// 站点文案对齐新设计稿：标题不再是终端路径 "~/dev/blog"，简介取设计稿的
	// meta description。path / boot_lines 属于旧终端主题的装饰数据，已随视觉
	// 改版从接口约定中移除，这里不再生成。
	// Hero 大标题与代码块完全由配置驱动（前端不再写死），换行经 sqlText 的
	// char(10) 拼接生成，避免被逐行执行的 seed loader 压成空格。
	heroLine1 := `console.log("Hi, I'm {name}.")`
	heroLine2 := "const me = {\n  role: \"{role}\",\n  focus: [\"distributed systems\", \"DX\", \"AI infra\"],\n  coffee: Infinity,\n};"

	configs := []struct{ key, value, group string }{
		{"title", "Borealis", "site"},
		{"description", "Nexus Chen 的个人博客：架构、性能，以及偶尔的诗。", "site"},
		{"version", "v2.4.1", "site"},
		{"hero_line1", heroLine1, "site"},
		{"hero_line2", heroLine2, "site"},
		{"hero_sub", "", "site"},
		{"weather", string(weatherJSON), "site"},
		{"daily_quote", string(dailyQuoteJSON), "site"},
		{"author_name", "Nexus Chen", "author"},
		{"author_handle", "@nexus_dev", "author"},
		{"author_role", "Full-Stack Engineer", "author"},
		{"author_bio", "写代码 · 造轮子 · 偶尔写诗。\n八年全栈，远程工作，常在上海。", "author"},
		{"author_location", "上海 · 远程", "author"},
		{"author_email", "hello@example.com", "author"},
		{"author_reading", "Designing Data-Intensive Applications", "author"},
		{"author_listening", "Lo-fi Beats", "author"},
		{"author_status", "正在做 v2.5", "author"},
		{"author_avatar", "", "author"},
		{"stats_posts", "42", "stats"},
		{"stats_reads", "128k", "stats"},
		{"stats_projects", "12", "stats"},
		{"stats_stars", "2.4k", "stats"},
		{"social", string(socialJSON), "site"},
		{"navigation", string(navJSON), "site"},
		{"tech_stack", string(techStackJSON), "site"},
		{"project_stats", string(projectStatsJSON), "stats"},
		{"gh_stats", string(ghStatsJSON), "stats"},
		{"languages", string(languagesJSON), "stats"},
		{"top_repos", string(topReposJSON), "stats"},
	}
	for _, c := range configs {
		// value 用 sqlText 渲染：作者简介是唯一的多行值，换行要经 char(10) 拼接
		// 才不会在逐行执行时被压成空格。key 与 group 固定是单行短标识。
		fmt.Fprintf(&buf, "INSERT INTO site_configs (id, key, value, \"group\", created_at, updated_at) VALUES ('%s', '%s', %s, '%s', datetime('now'), datetime('now'));\n",
			deterministicID("site", c.key), sqlEscape(c.key), sqlText(c.value), sqlEscape(c.group))
	}

	if err := os.MkdirAll("data", 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile("data/seed.sql", buf.Bytes(), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("Generated data/seed.sql")
}

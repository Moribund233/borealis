package service

import (
	"encoding/json"

	"github.com/molder/borealis/internal/dto"
)

// parseJSONSlice 将 JSON 字符串解析为切片，为空或失败时返回默认值。
func parseJSONSlice[T any](s string, def []T) []T {
	if s == "" {
		return def
	}
	var v []T
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return def
	}
	return v
}

// parseSitePath 解析站点路径 JSON，为空或失败时返回默认值。
func parseSitePath(s string, def dto.SitePath) dto.SitePath {
	if s == "" {
		return def
	}
	var p dto.SitePath
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		return def
	}
	return p
}

// parseAdminSitePath 解析管理员站点路径 JSON，为空或失败时返回默认值。
func parseAdminSitePath(s string, def dto.AdminSitePath) dto.AdminSitePath {
	if s == "" {
		return def
	}
	var p dto.AdminSitePath
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		return def
	}
	return p
}

// parseProjectStats 解析项目统计 JSON，失败时返回默认值。
func parseProjectStats(s string) dto.ProjectStats {
	stats := defaultProjectStats()
	if s == "" {
		return stats
	}
	var parsed dto.ProjectStats
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return stats
	}
	return parsed
}

// parseGhStats 解析 GitHub 统计 JSON，失败时返回默认值。
func parseGhStats(s string) dto.GhStats {
	stats := defaultGhStats()
	if s == "" {
		return stats
	}
	var parsed dto.GhStats
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return stats
	}
	return parsed
}

// defaultSitePath 返回默认站点路径信息。
func defaultSitePath() dto.SitePath {
	return dto.SitePath{
		User: "dev",
		Host: "nexus",
		Dir:  "~/blog",
	}
}

// defaultAdminSitePath 返回管理员站点配置默认路径信息。
func defaultAdminSitePath() dto.AdminSitePath {
	return dto.AdminSitePath{
		User: "dev",
		Host: "nexus",
		Dir:  "~/blog",
	}
}

// defaultTechStack 返回默认技术栈数据。
func defaultTechStack() []dto.TechStack {
	return []dto.TechStack{
		{Name: "TypeScript", Level: 95},
		{Name: "React / Next", Level: 92},
		{Name: "Node.js", Level: 90},
		{Name: "Go", Level: 82},
		{Name: "Python", Level: 78},
		{Name: "Rust", Level: 55},
		{Name: "K8s / Docker", Level: 80},
	}
}

// defaultBootLines 返回默认启动终端输出行。
func defaultBootLines() []string {
	return []string{
		"[ OK ] Starting nexus.blog kernel...",
		"[ OK ] Loading modules: react, node, go, rust",
		"[ OK ] Mounting /dev/creativity",
		"[ OK ] Initializing neural network...",
		"[ OK ] Brewing coffee ☕☕☕",
		"[ OK ] Welcome, developer.",
	}
}

// defaultProjectStats 返回默认项目统计。
func defaultProjectStats() dto.ProjectStats {
	return dto.ProjectStats{
		Total:        "12",
		Stars:        "2.4k",
		Forks:        "340",
		Contributors: "86",
	}
}

// defaultGhStats 返回默认 GitHub 统计。
func defaultGhStats() dto.GhStats {
	return dto.GhStats{
		Repos:         24,
		Stars:         2845,
		Forks:         340,
		Contributions: 1247,
		OpenIssues:    12,
		OpenPRs:       4,
	}
}

// defaultLanguages 返回默认语言分布。
func defaultLanguages() []dto.Language {
	return []dto.Language{
		{Name: "Go", Pct: 35, Color: "#00ADD8"},
		{Name: "TypeScript", Pct: 28, Color: "#3178c6"},
		{Name: "Python", Pct: 18, Color: "#3572A5"},
		{Name: "Rust", Pct: 12, Color: "#DE4C36"},
		{Name: "HCL", Pct: 7, Color: "#f18e33"},
	}
}

// defaultTopRepos 返回默认热门仓库。
func defaultTopRepos() []dto.TopRepo {
	return []dto.TopRepo{
		{Name: "scheduler", Stars: "1.2k"},
		{Name: "codereview-agent", Stars: "847"},
		{Name: "blog-starter", Stars: "623"},
		{Name: "devkit-cli", Stars: "512"},
	}
}

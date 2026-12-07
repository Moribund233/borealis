package service

import (
	"encoding/json"

	"github.com/molder/borealis/internal/dto"
)

// parseJSONSlice 把存储的 JSON 数组解析成切片，空串或解析失败时返回 def。
//
// def 由调用方提供，通常是该字段的内置默认数据；注意返回值可能是 def 本身，
// 调用方不应修改它（会污染后续调用共享的同一份默认值）。
// 泛型参数 T 只要能被 encoding/json 反序列化即可。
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

// parseProjectStats 解析项目统计 JSON，空串或解析失败时返回内置默认值。
//
// 与 parseJSONSlice 一样采用"失败即默认"策略，且不做逐字段兜底：JSON 只要能被
// 成功解析，缺失字段就保持零值，不会再被默认值填充。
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

// parseGhStats 解析 GitHub 统计 JSON，空串或解析失败时返回内置默认值。
//
// 失败即默认的语义与 parseProjectStats 一致：能解析但字段不全时保持零值。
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

// parseWeather 解析天气 JSON，空串或解析失败时返回内置默认值。
//
// 与其它 JSON 字段一致采用"失败即默认"：能解析但字段不全时保持零值，
// 不会逐字段补默认值——那会让"用户显式清空某个字段"和"字段缺失"不可区分。
func parseWeather(s string) dto.Weather {
	def := defaultWeather()
	if s == "" {
		return def
	}
	var parsed dto.Weather
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return def
	}
	return parsed
}

// parseDailyQuote 解析「今日一句」JSON，空串或解析失败时返回内置默认值。
func parseDailyQuote(s string) dto.DailyQuote {
	def := defaultDailyQuote()
	if s == "" {
		return def
	}
	var parsed dto.DailyQuote
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return def
	}
	return parsed
}

// defaultWeather 是顶栏天气胶囊在"没配过"时的初始文案，给新站点用。
//
// 这不是实时气象数据，只是一个看起来不空的初始值；管理员在后台改天气字段后
// 就完全以配置为准。三个字段都留空则前端不渲染天气胶囊。
func defaultWeather() dto.Weather {
	return dto.Weather{
		Temperature: "18°",
		City:        "上海",
		Condition:   "晴",
	}
}

// defaultDailyQuote 是「今日一句」的初始文案，同样只用于未配置的新站点。
//
// Text 为空时前端整块不渲染，因此想隐藏它只要在后台清空即可。
func defaultDailyQuote() dto.DailyQuote {
	return dto.DailyQuote{
		Text:   "简单是可靠的前提。",
		Author: "Edsger W. Dijkstra",
	}
}

// defaultTechStack 是首页技术栈展示的硬编码数据，Level 表示百分比（0-100）。
//
// 每次调用都重新构造切片，调用方可以随意追加或改写元素。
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

// defaultProjectStats 是首页项目统计的占位字符串，Total/Stars 等原样展示，
// 后端不做数值解析，因此 "2.4k" 这类写法是合法的。
func defaultProjectStats() dto.ProjectStats {
	return dto.ProjectStats{
		Total:        "12",
		Stars:        "2.4k",
		Forks:        "340",
		Contributors: "86",
	}
}

// defaultGhStats 是 GitHub 统计卡片在没配 gh_stats 时的硬编码数值。
//
// 这些数字不会被后台同步覆盖，除非管理员在设置里写入新的 gh_stats JSON。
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

// defaultLanguages 是语言分布环形图的硬编码数据；Pct 之和刻意取 100，
// 前端按原值画扇区，不做归一化。
//
// Color 是各语言的品牌色，与站点主题无关，不要跟着主题改。
func defaultLanguages() []dto.Language {
	return []dto.Language{
		{Name: "Go", Pct: 35, Color: "#00ADD8"},
		{Name: "TypeScript", Pct: 28, Color: "#3178c6"},
		{Name: "Python", Pct: 18, Color: "#3572A5"},
		{Name: "Rust", Pct: 12, Color: "#DE4C36"},
		{Name: "HCL", Pct: 7, Color: "#f18e33"},
	}
}

// defaultTopRepos 是热门仓库卡片的硬编码数据；Stars 同样是展示用字符串。
func defaultTopRepos() []dto.TopRepo {
	return []dto.TopRepo{
		{Name: "scheduler", Stars: "1.2k"},
		{Name: "codereview-agent", Stars: "847"},
		{Name: "blog-starter", Stars: "623"},
		{Name: "devkit-cli", Stars: "512"},
	}
}

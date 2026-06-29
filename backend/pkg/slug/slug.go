// Package slug 提供 URL 友好的 slug 生成与唯一性处理工具。
package slug

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	// 将非字母数字、非中文字符替换为连字符。
	nonAlphaNumHan = regexp.MustCompile(`[^a-z0-9\p{Han}]+`)
	// 合并多个连字符。
	multiHyphen = regexp.MustCompile(`-+`)
	// 清理首尾连字符。
	trimHyphen = regexp.MustCompile(`^-+|-+$`)
)

// Generate 将标题转换为 URL 友好的 slug。
//
// 转换规则：小写、保留中文字符、将其他非字母数字字符替换为连字符、
// 多个连字符合并、去除首尾连字符。
func Generate(title string) string {
	s := strings.ToLower(title)
	s = normalizeRunes(s)
	s = nonAlphaNumHan.ReplaceAllString(s, "-")
	s = trimHyphen.ReplaceAllString(s, "")
	s = multiHyphen.ReplaceAllString(s, "-")
	return s
}

// GenerateWithSuffix 生成 slug，若基础 slug 已被占用，则追加短后缀。
//
// exists 函数用于检查 slug 是否已存在。
func GenerateWithSuffix(title string, exists func(string) bool) string {
	base := Generate(title)
	if base == "" {
		base = "post"
	}
	if !exists(base) {
		return base
	}

	for i := 2; i < 1000; i++ {
		candidate := base + "-" + intToString(i)
		if !exists(candidate) {
			return candidate
		}
	}
	return base
}

func normalizeRunes(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case unicode.Is(unicode.Han, r):
			// 中文字符保留原样，后续 regexp 会替换为非字母数字。
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return b.String()
}

func intToString(n int) string {
	if n == 0 {
		return "0"
	}
	var chars []byte
	for n > 0 {
		chars = append(chars, byte('0'+n%10))
		n /= 10
	}
	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}
	return string(chars)
}

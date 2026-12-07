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

// Generate 把标题转成 URL 友好的 slug。
//
// 规则：整体转小写、保留汉字、其余非字母数字字符折叠成连字符、多连字符合并、
// 去掉首尾连字符。标题全部由符号组成时会得到空串，调用方需自行兜底；
// 需要唯一性时改用 GenerateWithSuffix。本函数不做长度限制。
func Generate(title string) string {
	s := strings.ToLower(title)
	s = normalizeRunes(s)
	s = nonAlphaNumHan.ReplaceAllString(s, "-")
	s = trimHyphen.ReplaceAllString(s, "")
	s = multiHyphen.ReplaceAllString(s, "-")
	return s
}

// GenerateWithSuffix 生成 slug，基础形式被占用时追加数字后缀。
//
// exists 由调用方注入，通常包一层数据库唯一性查询；它会被反复调用，因此不要传入
// 有副作用的函数，也注意它会被调用多次。后缀从 2 开始递增到 999，全部占用时
// 退回不加后缀的 base（此时一定会冲突，调用方需自行处理唯一约束报错）。
// 标题无法生成有效 slug 时基础形式固定为 "post"。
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

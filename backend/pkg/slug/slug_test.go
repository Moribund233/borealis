package slug

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerate(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"Hello World", "hello-world"},
		{"  Multiple   Spaces  ", "multiple-spaces"},
		{"Go & Rust: A Comparison", "go-rust-a-comparison"},
		{"中文标题测试", "中文标题测试"},
		{"---leading-trailing---", "leading-trailing"},
		{"", ""},
	}

	for _, tc := range cases {
		assert.Equal(t, tc.expected, Generate(tc.input), "input: %s", tc.input)
	}
}

func TestGenerateWithSuffix(t *testing.T) {
	callCount := 0
	exists := func(s string) bool {
		callCount++
		return s == "hello-world"
	}

	slug := GenerateWithSuffix("Hello World", exists)
	assert.Equal(t, "hello-world-2", slug)
	assert.GreaterOrEqual(t, callCount, 2)
}

func TestGenerateWithSuffix_EmptyTitle(t *testing.T) {
	exists := func(string) bool { return false }
	assert.Equal(t, "post", GenerateWithSuffix("", exists))
}

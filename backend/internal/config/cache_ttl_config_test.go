package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 缓存 TTL 需要可配置：默认值适合单实例博客，但有人想调到 0（永不过期，
// 完全依赖后台显式失效）或调长以减少回源。这组测试锁住解析行为。

func TestLoad_CacheTTL_DefaultIsFiveMinutes(t *testing.T) {
	t.Setenv("CACHE_TTL_SECONDS", "")

	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, 300, cfg.CacheTTLSeconds)
}

func TestLoad_CacheTTL_Custom(t *testing.T) {
	t.Setenv("CACHE_TTL_SECONDS", "30")

	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, 30, cfg.CacheTTLSeconds)
}

// 0 是合法值，表示永不过期，不能被 "空值回落默认" 的逻辑吃掉。
func TestLoad_CacheTTL_ZeroMeansNeverExpire(t *testing.T) {
	t.Setenv("CACHE_TTL_SECONDS", "0")

	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, 0, cfg.CacheTTLSeconds)
}

// 非法与负数回落默认值：负数在 time.Duration 上等价于"永不过期"，
// 但那是显式配置 0 的语义，写错负数的更可能是笔误。
func TestLoad_CacheTTL_InvalidFallsBackToDefault(t *testing.T) {
	for _, raw := range []string{"abc", "-5", "1.5"} {
		t.Setenv("CACHE_TTL_SECONDS", raw)
		cfg, err := Load("")
		require.NoError(t, err)
		assert.Equal(t, 300, cfg.CacheTTLSeconds, "CACHE_TTL_SECONDS=%q 应回落默认值", raw)
	}
}

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_ReleaseMode_DefaultJWTSecret_ReturnsError(t *testing.T) {
	t.Setenv("SERVER_MODE", "release")
	t.Setenv("JWT_SECRET", "change-me-in-production")
	t.Setenv("DEFAULT_ADMIN_PASSWORD", "strong-password")

	_, err := Load("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "JWT_SECRET")
}

func TestLoad_ReleaseMode_EmptyJWTSecret_ReturnsError(t *testing.T) {
	t.Setenv("SERVER_MODE", "release")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DEFAULT_ADMIN_PASSWORD", "strong-password")

	_, err := Load("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "JWT_SECRET")
}

func TestLoad_ReleaseMode_CustomJWTSecret_OK(t *testing.T) {
	t.Setenv("SERVER_MODE", "release")
	t.Setenv("JWT_SECRET", "custom-secret-for-release")
	t.Setenv("DEFAULT_ADMIN_PASSWORD", "strong-password")

	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, "custom-secret-for-release", cfg.JWTSecret)
}

func TestLoad_DebugMode_DefaultJWTSecret_OK(t *testing.T) {
	t.Setenv("SERVER_MODE", "debug")
	t.Setenv("JWT_SECRET", "change-me-in-production")

	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, "change-me-in-production", cfg.JWTSecret)
}

func TestLoad_TrustedProxiesAndZeroRateLimit(t *testing.T) {
	t.Setenv("SERVER_MODE", "debug")
	t.Setenv("TRUSTED_PROXIES", "172.18.0.0/16, 10.0.0.0/8")
	t.Setenv("RATE_LIMIT_RPS", "0")

	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, "172.18.0.0/16, 10.0.0.0/8", cfg.TrustedProxies)
	assert.Equal(t, 0, cfg.RateLimitRPS)
}

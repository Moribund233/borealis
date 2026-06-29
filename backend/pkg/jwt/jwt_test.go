package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	return NewManager("test-secret-for-jwt-only", time.Hour, 7*24*time.Hour)
}

func TestManager_GeneratePair(t *testing.T) {
	m := newTestManager(t)
	access, refresh, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)
	assert.NotEmpty(t, access)
	assert.NotEmpty(t, refresh)
	assert.NotEqual(t, access, refresh)
}

func TestManager_ParseAccessToken(t *testing.T) {
	m := newTestManager(t)
	access, _, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	claims, err := m.ParseAccessToken(access)
	require.NoError(t, err)
	assert.Equal(t, "admin-001", claims.AdminID)
	assert.Equal(t, "admin", claims.Username)
	assert.Equal(t, "owner", claims.Role)
	assert.Equal(t, TokenTypeAccess, claims.Type)
	assert.NotEmpty(t, claims.TokenID)
}

func TestManager_ParseRefreshToken(t *testing.T) {
	m := newTestManager(t)
	_, refresh, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	claims, err := m.ParseRefreshToken(refresh)
	require.NoError(t, err)
	assert.Equal(t, TokenTypeRefresh, claims.Type)
}

func TestManager_ParseAccessToken_WithRefreshToken(t *testing.T) {
	m := newTestManager(t)
	_, refresh, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	_, err = m.ParseAccessToken(refresh)
	assert.Error(t, err)
}

func TestManager_ParseExpiredToken(t *testing.T) {
	m := NewManager("test-secret", -time.Hour, -time.Hour)
	access, _, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	_, err = m.ParseAccessToken(access)
	assert.Error(t, err)
}

func TestManager_ParseInvalidToken(t *testing.T) {
	m := newTestManager(t)
	_, err := m.ParseAccessToken("invalid-token")
	assert.Error(t, err)
}

func TestManager_Refresh(t *testing.T) {
	m := newTestManager(t)
	_, refresh, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	access, newRefresh, err := m.Refresh(refresh)
	require.NoError(t, err)
	assert.NotEmpty(t, access)
	assert.NotEmpty(t, newRefresh)

	claims, err := m.ParseAccessToken(access)
	require.NoError(t, err)
	assert.Equal(t, "admin-001", claims.AdminID)
}

func TestManager_Refresh_WithAccessToken(t *testing.T) {
	m := newTestManager(t)
	access, _, err := m.GeneratePair("admin-001", "admin", "owner")
	require.NoError(t, err)

	_, _, err = m.Refresh(access)
	assert.Error(t, err)
}

func TestManager_AccessExpiry(t *testing.T) {
	m := NewManager("secret", 2*time.Hour, 7*24*time.Hour)
	assert.Equal(t, 2*time.Hour, m.AccessExpiry())
	assert.Equal(t, 7*24*time.Hour, m.RefreshExpiry())
}

package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminSettingsService_GetSettings_Default(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	svc := NewAdminSettingsService(cfgRepo, nil)

	settings, err := svc.GetSettings()
	require.NoError(t, err)
	assert.True(t, settings.RSS)
	assert.True(t, settings.Comments)
	assert.Equal(t, "Borealis", settings.SEO.Title)
}

func TestAdminSettingsService_UpdateAndGet(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	cfgRepo := repository.NewSiteConfigRepository(db)
	svc := NewAdminSettingsService(cfgRepo, nil)

	require.NoError(t, svc.UpdateSettings(dto.AdminSystemSettings{
		SEO: dto.AdminSEOSettings{
			Title:       "Updated Blog",
			Description: "Updated Desc",
			Keywords:    "go, rust",
		},
		RSS:      false,
		Comments: false,
		Backup:   true,
	}))

	settings, err := svc.GetSettings()
	require.NoError(t, err)
	assert.Equal(t, "Updated Blog", settings.SEO.Title)
	assert.False(t, settings.RSS)
	assert.False(t, settings.Comments)
	assert.True(t, settings.Backup)
}

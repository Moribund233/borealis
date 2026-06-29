package repository

import (
	"testing"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSiteConfigRepository_FindByKey(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewSiteConfigRepository(db)
	cfg, err := repo.FindByKey("title")
	require.NoError(t, err)
	assert.Equal(t, "~/dev/blog", cfg.Value)
}

func TestSiteConfigRepository_FindByGroup(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewSiteConfigRepository(db)
	configs, err := repo.FindByGroup("stats")
	require.NoError(t, err)
	assert.Len(t, configs, 4)
}

func TestSiteConfigRepository_BatchSave(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewSiteConfigRepository(db)

	// 更新已有 key 并插入新 key
	require.NoError(t, repo.BatchSave([]model.SiteConfig{
		{Key: "title", Value: "Updated Blog", Group: "site"},
		{Key: "new_key", Value: "new_value", Group: "site"},
	}))

	cfg, err := repo.FindByKey("title")
	require.NoError(t, err)
	assert.Equal(t, "Updated Blog", cfg.Value)

	cfg, err = repo.FindByKey("new_key")
	require.NoError(t, err)
	assert.Equal(t, "new_value", cfg.Value)
}

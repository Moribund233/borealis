package repository

import (
	"testing"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssetRepository_CreateAndFind(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := NewAssetRepository(db)

	asset := &model.Asset{
		FileName:    "test.png",
		FileKey:     "asset-key-1",
		URL:         "/uploads/2026/01/asset-key-1.png",
		MimeType:    "image/png",
		Size:        1024,
		StorageType: model.StorageTypeLocal,
		UploadedBy:  "admin-id",
	}
	require.NoError(t, repo.Create(asset))
	require.NotEmpty(t, asset.ID)

	found, err := repo.FindByID(asset.ID)
	require.NoError(t, err)
	assert.Equal(t, "test.png", found.FileName)
	assert.Equal(t, "asset-key-1", found.FileKey)
}

func TestAssetRepository_FindByFileKey(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := NewAssetRepository(db)

	asset := &model.Asset{
		FileName:    "doc.md",
		FileKey:     "asset-key-md",
		URL:         "/uploads/2026/01/asset-key-md.md",
		MimeType:    "text/markdown",
		Size:        256,
		StorageType: model.StorageTypeLocal,
		UploadedBy:  "admin-id",
	}
	require.NoError(t, repo.Create(asset))

	found, err := repo.FindByFileKey("asset-key-md")
	require.NoError(t, err)
	assert.Equal(t, "doc.md", found.FileName)

	_, err = repo.FindByFileKey("non-existent")
	assert.Error(t, err)
}

func TestAssetRepository_FindAllAdmin(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := NewAssetRepository(db)

	require.NoError(t, repo.Create(&model.Asset{
		FileName: "a.png", FileKey: "k1", MimeType: "image/png", Size: 100, StorageType: model.StorageTypeLocal,
	}))
	require.NoError(t, repo.Create(&model.Asset{
		FileName: "b.md", FileKey: "k2", MimeType: "text/markdown", Size: 200, StorageType: model.StorageTypeLocal,
	}))

	assets, total, err := repo.FindAllAdmin(AssetAdminListQuery{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, assets, 2)

	// 按 MIME 类型筛选
	assets, total, err = repo.FindAllAdmin(AssetAdminListQuery{MimeType: "image/png", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Equal(t, "a.png", assets[0].FileName)

	// 按文件名搜索
	assets, total, err = repo.FindAllAdmin(AssetAdminListQuery{Search: "b.md", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
}

func TestAssetRepository_Delete(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := NewAssetRepository(db)

	asset := &model.Asset{FileName: "tmp.txt", FileKey: "k-del", MimeType: "text/plain", Size: 10, StorageType: model.StorageTypeLocal}
	require.NoError(t, repo.Create(asset))

	require.NoError(t, repo.Delete(asset.ID))

	_, err := repo.FindByID(asset.ID)
	assert.Error(t, err)
}

func TestAssetRepository_ExistsByFileKey(t *testing.T) {
	db := testutil.NewTestDB(t)
	repo := NewAssetRepository(db)

	require.NoError(t, repo.Create(&model.Asset{FileName: "x.png", FileKey: "exists-key", MimeType: "image/png", Size: 1, StorageType: model.StorageTypeLocal}))

	exists, err := repo.ExistsByFileKey("exists-key")
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = repo.ExistsByFileKey("not-exists")
	require.NoError(t, err)
	assert.False(t, exists)
}

package service

import (
	"mime/multipart"
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newKindTestService 建一套带种子数据的资源服务。
func newKindTestService(t *testing.T) (*AdminAssetService, *repository.AssetRepository) {
	t.Helper()

	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)
	repo := repository.NewAssetRepository(db)
	svc := NewAdminAssetService(repo, db, t.TempDir(), 1024*1024, "/uploads")
	return svc, repo
}

// createAsset 直接落库造一条资源，绕过上传流程（这里只关心 kind）。
func createAsset(t *testing.T, repo *repository.AssetRepository, name string, kind model.AssetKind) *model.Asset {
	t.Helper()
	asset := &model.Asset{
		FileName:    name,
		FileKey:     "key-" + name,
		URL:         "/uploads/" + name,
		MimeType:    "image/png",
		Size:        128,
		StorageType: model.StorageTypeLocal,
		UploadedBy:  "admin",
		Kind:        kind,
	}
	require.NoError(t, repo.Create(asset))
	return asset
}

// 按用途筛选必须只返回对应类别——这是后台"壁纸"标签页的全部依据。
func TestAdminAssetService_List_FiltersByKind(t *testing.T) {
	svc, repo := newKindTestService(t)

	createAsset(t, repo, "cover.png", model.AssetKindGeneral)
	createAsset(t, repo, "wall-1.png", model.AssetKindWallpaper)
	createAsset(t, repo, "wall-2.png", model.AssetKindWallpaper)

	wallpapers, err := svc.List(dto.AdminAssetListRequest{Kind: "wallpaper", Page: 1, PageSize: 50})
	require.NoError(t, err)
	assert.EqualValues(t, 2, wallpapers.Total)
	for _, item := range wallpapers.List {
		assert.Equal(t, "wallpaper", item.Kind)
	}

	general, err := svc.List(dto.AdminAssetListRequest{Kind: "general", Page: 1, PageSize: 50})
	require.NoError(t, err)
	assert.EqualValues(t, 1, general.Total)
	assert.Equal(t, "cover.png", general.List[0].FileName)

	// 不传 kind 表示不限，两类都要出现
	all, err := svc.List(dto.AdminAssetListRequest{Page: 1, PageSize: 50})
	require.NoError(t, err)
	assert.EqualValues(t, 3, all.Total)
}

// 非法 kind 在筛选时按"不限"处理：这是读操作，筛错了最多返回全部，
// 不该让整个列表 400。
func TestAdminAssetService_List_InvalidKindFallsBackToAll(t *testing.T) {
	svc, repo := newKindTestService(t)

	createAsset(t, repo, "a.png", model.AssetKindGeneral)
	createAsset(t, repo, "b.png", model.AssetKindWallpaper)

	result, err := svc.List(dto.AdminAssetListRequest{Kind: "not-a-kind", Page: 1, PageSize: 50})
	require.NoError(t, err)
	assert.EqualValues(t, 2, result.Total)
}

// 改用途是写操作，必须真的落库并回传新值。
func TestAdminAssetService_UpdateKind(t *testing.T) {
	svc, repo := newKindTestService(t)
	asset := createAsset(t, repo, "promote.png", model.AssetKindGeneral)

	updated, err := svc.UpdateKind(asset.ID, model.AssetKindWallpaper)
	require.NoError(t, err)
	assert.Equal(t, "wallpaper", updated.Kind)

	// 再查一次确认真的写进库里了，而不是只改了返回值
	stored, err := repo.FindByID(asset.ID)
	require.NoError(t, err)
	assert.Equal(t, model.AssetKindWallpaper, stored.Kind)

	// 可以改回去
	back, err := svc.UpdateKind(asset.ID, model.AssetKindGeneral)
	require.NoError(t, err)
	assert.Equal(t, "general", back.Kind)
}

// 非法 kind 在写操作里必须报错，不能像筛选那样宽容：
// 写进一个拼错的值会让资源从所有筛选里消失。
func TestAdminAssetService_UpdateKind_RejectsInvalid(t *testing.T) {
	svc, repo := newKindTestService(t)
	asset := createAsset(t, repo, "x.png", model.AssetKindGeneral)

	_, err := svc.UpdateKind(asset.ID, "wallpapers")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid asset kind")

	// 空值同样拒绝：调用方必须显式给一个用途
	_, err = svc.UpdateKind(asset.ID, "")
	require.Error(t, err)

	// 原值没被改动
	stored, err := repo.FindByID(asset.ID)
	require.NoError(t, err)
	assert.Equal(t, model.AssetKindGeneral, stored.Kind)
}

// 不存在的 id 必须报错（供 handler 转 404），不能静默返回成功。
func TestAdminAssetService_UpdateKind_UnknownID(t *testing.T) {
	svc, _ := newKindTestService(t)

	_, err := svc.UpdateKind("00000000-0000-0000-0000-000000000000", model.AssetKindWallpaper)
	require.Error(t, err)
}

// 上传时可以指定用途；不指定则落成 general。
func TestAdminAssetService_Upload_RespectsKind(t *testing.T) {
	svc, _ := newKindTestService(t)

	fh := makeMultipartFile(t, "bg.png", "png-bytes")

	items, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindWallpaper)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "wallpaper", items[0].Kind)

	// 空 kind 落到 general
	items2, err := svc.Upload([]*multipart.FileHeader{makeMultipartFile(t, "c.png", "x")}, "admin-1", "")
	require.NoError(t, err)
	assert.Equal(t, "general", items2[0].Kind)
}

// 非法 kind 应当整批拒绝，不产生任何落库记录。
func TestAdminAssetService_Upload_RejectsInvalidKind(t *testing.T) {
	svc, repo := newKindTestService(t)

	before, err := svc.List(dto.AdminAssetListRequest{Page: 1, PageSize: 100})
	require.NoError(t, err)

	_, err = svc.Upload([]*multipart.FileHeader{makeMultipartFile(t, "z.png", "x")}, "admin-1", "bogus")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid asset kind")

	after, err := svc.List(dto.AdminAssetListRequest{Page: 1, PageSize: 100})
	require.NoError(t, err)
	assert.Equal(t, before.Total, after.Total, "非法 kind 不该留下任何记录")

	// 顺带确认仓库确实没被写过
	_, err = repo.FindByFileKey("anything")
	assert.Error(t, err)
}

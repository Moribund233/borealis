package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newRefsTestService 建一套带种子数据的资源服务，返回库连接以便造引用。
func newRefsTestService(t *testing.T) (*AdminAssetService, *model.Asset) {
	t.Helper()

	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)
	repo := repository.NewAssetRepository(db)
	svc := NewAdminAssetService(repo, db, t.TempDir(), 1024*1024, "/uploads")

	asset := &model.Asset{
		FileName:    "cover.png",
		FileKey:     "11111111-2222-3333-4444-555555555555",
		URL:         "/uploads/2026/01/11111111-2222-3333-4444-555555555555.png",
		MimeType:    "image/png",
		Size:        1024,
		StorageType: model.StorageTypeLocal,
		UploadedBy:  "admin",
	}
	require.NoError(t, repo.Create(asset))
	return svc, asset
}

// 没有任何内容引用时也要返回非 nil 的空列表，前端不必判空。
func TestAdminAssetService_GetRefs_NoReferences(t *testing.T) {
	svc, asset := newRefsTestService(t)

	refs, err := svc.GetRefs(asset.ID)
	require.NoError(t, err)

	assert.Equal(t, asset.ID, refs.AssetID)
	assert.Equal(t, asset.URL, refs.URL)
	assert.Equal(t, 0, refs.Total)
	assert.NotNil(t, refs.List, "空引用必须是 []，不能是 nil")
	assert.Empty(t, refs.List)
}

// 文章封面引用必须被找到——这正是删图毁掉历史封面的那个场景。
func TestAdminAssetService_GetRefs_FindsPostCover(t *testing.T) {
	svc, asset := newRefsTestService(t)

	post := &model.Post{
		Slug:     "post-referencing-cover",
		Title:    "封面引用测试",
		Status:   model.PostStatusPublished,
		CoverURL: asset.URL,
	}
	require.NoError(t, svc.db.Create(post).Error)

	refs, err := svc.GetRefs(asset.ID)
	require.NoError(t, err)

	assert.Equal(t, 1, refs.Total)
	require.Len(t, refs.List, 1)
	assert.Equal(t, "post", refs.List[0].Kind)
	assert.Equal(t, post.ID, refs.List[0].ID)
	assert.Equal(t, post.Title, refs.List[0].Title)
}

// 项目图标与文章封面是两个不同的字段，都要查。
func TestAdminAssetService_GetRefs_FindsProjectIcon(t *testing.T) {
	svc, asset := newRefsTestService(t)

	project := &model.Project{
		Slug: "project-referencing-icon",
		Name: "图标引用测试",
		Icon: asset.URL,
	}
	require.NoError(t, svc.db.Create(project).Error)

	refs, err := svc.GetRefs(asset.ID)
	require.NoError(t, err)

	require.Len(t, refs.List, 1)
	assert.Equal(t, "project", refs.List[0].Kind)
	assert.Equal(t, project.ID, refs.List[0].ID)
}

// 作者头像是站点配置项，不在业务表里。
//
// 种子数据本身就会写入 author_avatar，所以这里改成覆盖既有行而不是新建，
// 否则会撞上 site_configs.key 的唯一约束。
func TestAdminAssetService_GetRefs_FindsAuthorAvatar(t *testing.T) {
	svc, asset := newRefsTestService(t)

	err := svc.db.Model(&model.SiteConfig{}).
		Where(`"key" = ?`, "author_avatar").
		Update("value", asset.URL).Error
	require.NoError(t, err)

	refs, err := svc.GetRefs(asset.ID)
	require.NoError(t, err)

	require.Len(t, refs.List, 1)
	assert.Equal(t, "site", refs.List[0].Kind)
	assert.Equal(t, "author_avatar", refs.List[0].ID)
}

// 多处引用要全部列出，Total 是总数。
func TestAdminAssetService_GetRefs_MultipleReferences(t *testing.T) {
	svc, asset := newRefsTestService(t)

	for _, slug := range []string{"post-a", "post-b"} {
		require.NoError(t, svc.db.Create(&model.Post{
			Slug: slug, Title: slug, Status: model.PostStatusDraft, CoverURL: asset.URL,
		}).Error)
	}

	refs, err := svc.GetRefs(asset.ID)
	require.NoError(t, err)

	assert.Equal(t, 2, refs.Total)
	assert.Len(t, refs.List, 2)
	for _, ref := range refs.List {
		assert.Equal(t, "post", ref.Kind)
	}
}

// 精确匹配而非子串：URL 里带 UUID，模糊匹配会把别的图也算进来。
func TestAdminAssetService_GetRefs_DoesNotMatchSimilarURLs(t *testing.T) {
	svc, asset := newRefsTestService(t)

	require.NoError(t, svc.db.Create(&model.Post{
		Slug:     "post-with-similar-cover",
		Title:    "相似但不相同的封面",
		Status:   model.PostStatusDraft,
		CoverURL: asset.URL + ".bak",
	}).Error)

	refs, err := svc.GetRefs(asset.ID)
	require.NoError(t, err)

	assert.Equal(t, 0, refs.Total, "只是前缀相同不算引用")
}

// 资源不存在要报错，让 handler 能回 404，而不是伪装成"没人引用"。
func TestAdminAssetService_GetRefs_UnknownAssetReturnsError(t *testing.T) {
	svc, _ := newRefsTestService(t)

	_, err := svc.GetRefs("00000000-0000-0000-0000-000000000000")
	assert.Error(t, err)
}

// 批量操作必须去重：同一篇勾两次不该执行两次。
func TestRunBatch_DeduplicatesIDs(t *testing.T) {
	var calls []string
	result := runBatch(dto.BatchActionPublish, []string{"a", "b", "a", "b", "c"}, nil, func(id string) error {
		calls = append(calls, id)
		return nil
	})

	assert.Equal(t, []string{"a", "b", "c"}, calls)
	assert.Equal(t, 3, result.Total)
	assert.Equal(t, 3, result.Succeeded)
	assert.Equal(t, 0, result.Failed)
}

// 单条失败不影响其余，明细里要能看出是哪一条失败。
func TestRunBatch_ContinuesAfterFailure(t *testing.T) {
	result := runBatch("delete", []string{"ok-1", "boom", "ok-2"}, nil, func(id string) error {
		if id == "boom" {
			return assert.AnError
		}
		return nil
	})

	assert.Equal(t, 3, result.Total)
	assert.Equal(t, 2, result.Succeeded)
	assert.Equal(t, 1, result.Failed)
	require.Len(t, result.Results, 3)

	failed := result.Results[1]
	assert.Equal(t, "boom", failed.ID)
	assert.False(t, failed.OK)
	assert.NotEmpty(t, failed.Error)
}

// 空列表不 panic，返回零结果。
func TestRunBatch_EmptyIDs(t *testing.T) {
	result := runBatch(dto.BatchActionDelete, nil, nil, func(string) error { return nil })

	assert.Equal(t, 0, result.Total)
	assert.Empty(t, result.Results)
}

// 不存在的目标必须报失败，不能被单条接口"影响 0 行也算成功"的语义吞掉。
func TestRunBatch_MissingTargetIsReportedAsFailure(t *testing.T) {
	var applied []string
	result := runBatch("publish", []string{"exists", "ghost"}, func(id string) (bool, error) {
			return id == "exists", nil
		}, func(id string) error {
			applied = append(applied, id)
			return nil
		},
	)

	assert.Equal(t, []string{"exists"}, applied, "不存在的目标不该被交给 apply")
	assert.Equal(t, 1, result.Succeeded)
	assert.Equal(t, 1, result.Failed)

	assert.False(t, result.Results[1].OK)
	assert.Equal(t, "not found", result.Results[1].Error)
}

// 查库本身出错时不能伪装成"目标不存在"：那是服务端故障，文案要如实透出。
func TestRunBatch_ExistenceCheckErrorIsPropagated(t *testing.T) {
	result := runBatch("publish", []string{"a"}, func(string) (bool, error) {
		return false, assert.AnError
	}, func(string) error {
		t.Fatal("apply 不该被调用")
		return nil
	})

	assert.Equal(t, 1, result.Failed)
	assert.Equal(t, assert.AnError.Error(), result.Results[0].Error)
}

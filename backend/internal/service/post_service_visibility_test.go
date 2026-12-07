package service

import (
	"testing"
	"time"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createDraftPost 造一篇草稿文章，用于验证公开侧不会泄漏未发布内容。
func createDraftPost(t *testing.T, postRepo *repository.PostRepository, slug, title string) *model.Post {
	t.Helper()
	date := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	post := &model.Post{
		Slug:    slug,
		Title:   title,
		Excerpt: "excerpt of " + slug,
		Content: "secret body of " + slug,
		Date:    &date,
		Status:  model.PostStatusDraft,
	}
	require.NoError(t, postRepo.Create(post, nil))
	return post
}

func TestPostService_GetPost_DraftIsNotPublic(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	createDraftPost(t, postRepo, "secret-draft", "未发布的草稿")

	svc := NewPostService(postRepo, NewSiteCache())
	post, err := svc.GetPost("secret-draft")
	require.NoError(t, err)
	assert.Nil(t, post, "草稿不应能被匿名按 slug 读到")
}

func TestPostService_GetPost_DraftDoesNotIncrementViews(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	draft := createDraftPost(t, postRepo, "secret-draft-2", "另一篇草稿")

	svc := NewPostService(postRepo, NewSiteCache())
	_, err := svc.GetPost("secret-draft-2")
	require.NoError(t, err)

	reloaded, err := postRepo.FindByID(draft.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), reloaded.Views, "被拒绝的草稿访问不应产生阅读量")
}

func TestPostService_GetFeaturedPost_IgnoresDraft(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	// 把唯一一篇特色文章（seed 中的 rsc-truth）改成草稿，同时再造一篇更新的草稿特色文章。
	require.NoError(t, db.Model(&model.Post{}).Where("featured = ?", true).Update("featured", false).Error)
	createDraftPost(t, postRepo, "draft-featured", "草稿特色文章")
	require.NoError(t, db.Model(&model.Post{}).Where("slug = ?", "draft-featured").Update("featured", true).Error)

	svc := NewPostService(postRepo, NewSiteCache())
	featured, err := svc.GetFeaturedPost()
	require.NoError(t, err)
	assert.Nil(t, featured, "特色文章也不应把草稿暴露到首页")
}

func TestPostService_GetRelatedPosts_DraftSlugIsNotUsable(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	createDraftPost(t, postRepo, "secret-draft-3", "第三篇草稿")

	svc := NewPostService(postRepo, NewSiteCache())
	related, err := svc.GetRelatedPosts("secret-draft-3", 4)
	require.NoError(t, err)
	assert.Empty(t, related, "草稿 slug 不应被用来推导相关文章")
}

func TestPostService_GetPrevNext_DraftSlugIsNotUsable(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	createDraftPost(t, postRepo, "secret-draft-4", "第四篇草稿")

	svc := NewPostService(postRepo, NewSiteCache())
	nav, err := svc.GetPrevNext("secret-draft-4")
	require.NoError(t, err)
	require.NotNil(t, nav)
	assert.Nil(t, nav.Prev)
	assert.Nil(t, nav.Next)
}

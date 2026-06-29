package repository

import (
	"testing"

	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostRepository_FindBySlug(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	post, err := repo.FindBySlug("distributed-scheduler")
	require.NoError(t, err)
	assert.Equal(t, "我如何用 Rust 重写 Node.js 服务，性能提升 40 倍", post.Title)
	assert.Len(t, post.Tags, 3)
}

func TestPostRepository_FindFeatured(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	post, err := repo.FindFeatured()
	require.NoError(t, err)
	assert.True(t, post.Featured)
}

func TestPostRepository_FindAll(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	posts, total, err := repo.FindAll("", model.PostStatusPublished, "latest", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, posts, 5)
}

func TestPostRepository_FindAll_ByTag(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	posts, total, err := repo.FindAll("Rust", model.PostStatusPublished, "latest", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, posts, 1)
}

func TestPostRepository_Count(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	count, err := repo.Count()
	require.NoError(t, err)
	assert.Equal(t, int64(5), count)
}

func TestPostRepository_CountByStatus(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	published, err := repo.CountByStatus(model.PostStatusPublished)
	require.NoError(t, err)
	assert.Equal(t, int64(5), published)

	drafts, err := repo.CountByStatus(model.PostStatusDraft)
	require.NoError(t, err)
	assert.Equal(t, int64(0), drafts)
}

func TestPostRepository_CountFeatured(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	count, err := repo.CountFeatured()
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
}

func TestPostRepository_SumViews(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	total, err := repo.SumViews()
	require.NoError(t, err)
	assert.Greater(t, total, int64(0))
}

func TestPostRepository_FindRecentPublished(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	posts, err := repo.FindRecentPublished(3)
	require.NoError(t, err)
	assert.Len(t, posts, 3)
	assert.Equal(t, "distributed-scheduler", posts[0].Slug)
}

func TestPostRepository_FindPublishedForArchive(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	posts, err := repo.FindPublishedForArchive(model.PostStatusPublished)
	require.NoError(t, err)
	assert.Len(t, posts, 5)

	for _, p := range posts {
		assert.NotNil(t, p.Date)
		assert.NotEmpty(t, p.Slug)
		assert.NotEmpty(t, p.Title)
		// 归档查询不应加载正文与摘要
		assert.Empty(t, p.Content)
		assert.Empty(t, p.Excerpt)
	}
}

func TestPostRepository_FindAllAdmin(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	posts, total, err := repo.FindAllAdmin(AdminListQuery{
		Page:     1,
		PageSize: 10,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, posts, 5)
}

func TestPostRepository_FindAllAdmin_BySearch(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	posts, total, err := repo.FindAllAdmin(AdminListQuery{
		Search:   "Rust",
		Page:     1,
		PageSize: 10,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, posts, 1)
}

func TestPostRepository_FindByID(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	existing, err := repo.FindBySlug("distributed-scheduler")
	require.NoError(t, err)

	post, err := repo.FindByID(existing.ID)
	require.NoError(t, err)
	assert.Equal(t, existing.ID, post.ID)
	assert.Equal(t, existing.Title, post.Title)
}

func TestPostRepository_CreateUpdateDelete(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	tagRepo := NewTagRepository(db)
	tags, err := tagRepo.FindAll()
	require.NoError(t, err)
	require.NotEmpty(t, tags)

	post := &model.Post{
		Slug:    "test-post",
		Title:   "Test Post",
		Excerpt: "Test excerpt",
		Content: "Test content",
		Status:  model.PostStatusDraft,
	}
	err = repo.Create(post, []string{tags[0].ID})
	require.NoError(t, err)
	assert.NotEmpty(t, post.ID)

	created, err := repo.FindByID(post.ID)
	require.NoError(t, err)
	assert.Len(t, created.Tags, 1)

	created.Title = "Updated Title"
	err = repo.Update(created, []string{tags[0].ID, tags[1].ID})
	require.NoError(t, err)

	updated, err := repo.FindByID(post.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Title", updated.Title)
	assert.Len(t, updated.Tags, 2)

	err = repo.Delete(post.ID)
	require.NoError(t, err)

	_, err = repo.FindByID(post.ID)
	assert.Error(t, err)
}

func TestPostRepository_UpdateStatus(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	post, err := repo.FindBySlug("distributed-scheduler")
	require.NoError(t, err)

	err = repo.UpdateStatus(post.ID, model.PostStatusDraft)
	require.NoError(t, err)

	updated, err := repo.FindByID(post.ID)
	require.NoError(t, err)
	assert.Equal(t, model.PostStatusDraft, updated.Status)
}

func TestPostRepository_UpdateFeatured(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewPostRepository(db)
	post, err := repo.FindBySlug("distributed-scheduler")
	require.NoError(t, err)

	err = repo.UpdateFeatured(post.ID, false)
	require.NoError(t, err)

	updated, err := repo.FindByID(post.ID)
	require.NoError(t, err)
	assert.False(t, updated.Featured)
}

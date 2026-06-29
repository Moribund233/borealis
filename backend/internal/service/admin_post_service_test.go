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

func TestAdminPostService_List(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminPostService(repository.NewPostRepository(db), repository.NewTagRepository(db), nil)
	result, err := svc.List(dto.AdminPostListRequest{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(5), result.Total)
	assert.Len(t, result.List, 5)
}

func TestAdminPostService_List_WithSearch(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminPostService(repository.NewPostRepository(db), repository.NewTagRepository(db), nil)
	result, err := svc.List(dto.AdminPostListRequest{Search: "Rust", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
	assert.Len(t, result.List, 1)
}

func TestAdminPostService_GetByID(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	svc := NewAdminPostService(postRepo, repository.NewTagRepository(db), nil)
	existing, err := postRepo.FindBySlug("distributed-scheduler")
	require.NoError(t, err)

	post, err := svc.GetByID(existing.ID)
	require.NoError(t, err)
	require.NotNil(t, post)
	assert.Equal(t, existing.Title, post.Title)
}

func TestAdminPostService_Create(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	tagRepo := repository.NewTagRepository(db)
	tags, err := tagRepo.FindAll()
	require.NoError(t, err)
	require.NotEmpty(t, tags)

	svc := NewAdminPostService(repository.NewPostRepository(db), tagRepo, nil)
	post, err := svc.Create(dto.CreatePostRequest{
		Title:    "New Test Post",
		Excerpt:  "Excerpt",
		Content:  "Content",
		Status:   string(model.PostStatusDraft),
		TagIDs:   []string{tags[0].ID},
		ReadTime: "5 min",
	})
	require.NoError(t, err)
	require.NotNil(t, post)
	assert.NotEmpty(t, post.ID)
	assert.Equal(t, "new-test-post", post.Slug)
	assert.Equal(t, "New Test Post", post.Title)
	assert.Len(t, post.Tags, 1)
}

func TestAdminPostService_Create_AutoSlug(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminPostService(repository.NewPostRepository(db), repository.NewTagRepository(db), nil)
	post, err := svc.Create(dto.CreatePostRequest{
		Title:   "distributed-scheduler",
		Content: "Content",
	})
	require.NoError(t, err)
	require.NotNil(t, post)
	assert.Equal(t, "distributed-scheduler-2", post.Slug)
}

func TestAdminPostService_Create_DuplicateSlug(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminPostService(repository.NewPostRepository(db), repository.NewTagRepository(db), nil)
	post, err := svc.Create(dto.CreatePostRequest{
		Title:   "Test",
		Slug:    "distributed-scheduler",
		Content: "Content",
	})
	assert.Error(t, err)
	assert.Nil(t, post)
}

func TestAdminPostService_Update(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	tagRepo := repository.NewTagRepository(db)
	tags, err := tagRepo.FindAll()
	require.NoError(t, err)

	svc := NewAdminPostService(postRepo, tagRepo, nil)
	existing, err := postRepo.FindBySlug("distributed-scheduler")
	require.NoError(t, err)

	updated, err := svc.Update(existing.ID, dto.UpdatePostRequest{
		Title:   "Updated Title",
		Content: "Updated Content",
		TagIDs:  []string{tags[0].ID},
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "Updated Title", updated.Title)
	assert.Equal(t, "Updated Content", updated.Content)
}

func TestAdminPostService_Delete(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	svc := NewAdminPostService(postRepo, repository.NewTagRepository(db), nil)
	existing, err := postRepo.FindBySlug("distributed-scheduler")
	require.NoError(t, err)

	err = svc.Delete(existing.ID)
	require.NoError(t, err)

	deleted, err := svc.GetByID(existing.ID)
	require.NoError(t, err)
	assert.Nil(t, deleted)
}

func TestAdminPostService_Publish(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	svc := NewAdminPostService(postRepo, repository.NewTagRepository(db), nil)
	existing, err := postRepo.FindBySlug("distributed-scheduler")
	require.NoError(t, err)

	err = svc.Publish(existing.ID)
	require.NoError(t, err)

	post, err := postRepo.FindByID(existing.ID)
	require.NoError(t, err)
	assert.Equal(t, model.PostStatusPublished, post.Status)
}

func TestAdminPostService_Feature(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	postRepo := repository.NewPostRepository(db)
	svc := NewAdminPostService(postRepo, repository.NewTagRepository(db), nil)
	existing, err := postRepo.FindBySlug("rsc-truth")
	require.NoError(t, err)

	err = svc.Feature(existing.ID, true)
	require.NoError(t, err)

	post, err := postRepo.FindByID(existing.ID)
	require.NoError(t, err)
	assert.True(t, post.Featured)
}

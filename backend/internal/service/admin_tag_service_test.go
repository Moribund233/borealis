package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminTagService_List(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminTagService(repository.NewTagRepository(db))
	result, err := svc.List(dto.AdminTagListRequest{Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, int64(34), result.Total)
	assert.Len(t, result.List, 10)
}

func TestAdminTagService_List_WithSearch(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminTagService(repository.NewTagRepository(db))
	result, err := svc.List(dto.AdminTagListRequest{Search: "Kubernetes", Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, int64(1), result.Total)
	assert.Len(t, result.List, 1)
	assert.Equal(t, "Kubernetes", result.List[0].Label)
}

func TestAdminTagService_GetByID(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	tagRepo := repository.NewTagRepository(db)
	svc := NewAdminTagService(tagRepo)
	existing, err := tagRepo.FindByLabel("Go")
	require.NoError(t, err)

	tag, err := svc.GetByID(existing.ID)
	require.NoError(t, err)
	require.NotNil(t, tag)
	assert.Equal(t, "Go", tag.Label)
	assert.Equal(t, "go", tag.ClassName)
}

func TestAdminTagService_GetByID_NotFound(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminTagService(repository.NewTagRepository(db))
	tag, err := svc.GetByID("non-existent-id")
	require.NoError(t, err)
	assert.Nil(t, tag)
}

func TestAdminTagService_Create(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminTagService(repository.NewTagRepository(db))
	tag, err := svc.Create(dto.CreateTagRequest{
		Label:     "NewTag",
		ClassName: "new",
		Color:     "#ff0000",
	})
	require.NoError(t, err)
	require.NotNil(t, tag)
	assert.NotEmpty(t, tag.ID)
	assert.Equal(t, "NewTag", tag.Label)
	assert.Equal(t, "new", tag.ClassName)
	assert.Equal(t, "#ff0000", tag.Color)
	assert.Equal(t, int64(0), tag.PostCount)
	assert.Equal(t, int64(0), tag.ProjectCount)
}

func TestAdminTagService_Create_DuplicateLabel(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminTagService(repository.NewTagRepository(db))
	tag, err := svc.Create(dto.CreateTagRequest{
		Label: "Go",
	})
	assert.Error(t, err)
	assert.Nil(t, tag)
}

func TestAdminTagService_Update(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	tagRepo := repository.NewTagRepository(db)
	svc := NewAdminTagService(tagRepo)
	existing, err := tagRepo.FindByLabel("Go")
	require.NoError(t, err)

	updated, err := svc.Update(existing.ID, dto.UpdateTagRequest{
		Label:     "Golang",
		ClassName: "golang",
		Color:     "#00ADD8",
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "Golang", updated.Label)
	assert.Equal(t, "golang", updated.ClassName)
	assert.Equal(t, "#00ADD8", updated.Color)
}

func TestAdminTagService_Update_DuplicateLabel(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	tagRepo := repository.NewTagRepository(db)
	svc := NewAdminTagService(tagRepo)
	existing, err := tagRepo.FindByLabel("Go")
	require.NoError(t, err)

	updated, err := svc.Update(existing.ID, dto.UpdateTagRequest{
		Label: "Rust",
	})
	assert.Error(t, err)
	assert.Nil(t, updated)
}

func TestAdminTagService_Update_NotFound(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminTagService(repository.NewTagRepository(db))
	updated, err := svc.Update("non-existent-id", dto.UpdateTagRequest{
		Label: "Whatever",
	})
	require.NoError(t, err)
	assert.Nil(t, updated)
}

func TestAdminTagService_Delete(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	tagRepo := repository.NewTagRepository(db)
	svc := NewAdminTagService(tagRepo)

	// 创建一个未被引用的标签
	tag, err := svc.Create(dto.CreateTagRequest{Label: "ToBeDeleted"})
	require.NoError(t, err)

	err = svc.Delete(tag.ID)
	require.NoError(t, err)

	deleted, err := svc.GetByID(tag.ID)
	require.NoError(t, err)
	assert.Nil(t, deleted)
}

func TestAdminTagService_Delete_Referenced(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	tagRepo := repository.NewTagRepository(db)
	svc := NewAdminTagService(tagRepo)
	existing, err := tagRepo.FindByLabel("Go")
	require.NoError(t, err)

	err = svc.Delete(existing.ID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "referenced")
}

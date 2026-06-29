package service

import (
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminProjectService_List(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminProjectService(repository.NewProjectRepository(db), repository.NewTagRepository(db))
	result, err := svc.List(dto.AdminProjectListRequest{Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, int64(7), result.Total)
	assert.Len(t, result.List, 7)
}

func TestAdminProjectService_List_WithSearch(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminProjectService(repository.NewProjectRepository(db), repository.NewTagRepository(db))
	result, err := svc.List(dto.AdminProjectListRequest{Search: "Scheduler", Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, int64(1), result.Total)
	assert.Len(t, result.List, 1)
}

func TestAdminProjectService_List_WithLanguage(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminProjectService(repository.NewProjectRepository(db), repository.NewTagRepository(db))
	result, err := svc.List(dto.AdminProjectListRequest{Language: "Python", Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, int64(2), result.Total)
	assert.Len(t, result.List, 2)
}

func TestAdminProjectService_GetByID(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	projectRepo := repository.NewProjectRepository(db)
	svc := NewAdminProjectService(projectRepo, repository.NewTagRepository(db))
	existing, err := projectRepo.FindBySlug("scheduler")
	require.NoError(t, err)

	project, err := svc.GetByID(existing.ID)
	require.NoError(t, err)
	require.NotNil(t, project)
	assert.Equal(t, existing.Name, project.Name)
}

func TestAdminProjectService_Create(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	tagRepo := repository.NewTagRepository(db)
	tags, err := tagRepo.FindAll()
	require.NoError(t, err)
	require.NotEmpty(t, tags)

	svc := NewAdminProjectService(repository.NewProjectRepository(db), tagRepo)
	project, err := svc.Create(dto.CreateProjectRequest{
		Name:         "New Test Project",
		Description:  "A test project created in unit test",
		Stars:        100,
		Language:     "Go",
		LangColor:    "#00ADD8",
		Icon:         "Zap",
		IconGradient: "linear-gradient(135deg,#00d4ff,#b967ff)",
		Featured:     false,
		TagIDs:       []string{tags[0].ID},
		Links: []dto.AdminProjectLink{
			{Label: "GitHub", URL: "https://github.com/test/project"},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, project)
	assert.NotEmpty(t, project.ID)
	assert.Equal(t, "new-test-project", project.Slug)
	assert.Equal(t, "New Test Project", project.Name)
	assert.Len(t, project.Tags, 1)
	assert.Len(t, project.Links, 1)
}

func TestAdminProjectService_Create_AutoSlug(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminProjectService(repository.NewProjectRepository(db), repository.NewTagRepository(db))
	project, err := svc.Create(dto.CreateProjectRequest{
		Name: "scheduler",
	})
	require.NoError(t, err)
	require.NotNil(t, project)
	assert.Equal(t, "scheduler-2", project.Slug)
}

func TestAdminProjectService_Create_DuplicateSlug(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewAdminProjectService(repository.NewProjectRepository(db), repository.NewTagRepository(db))
	project, err := svc.Create(dto.CreateProjectRequest{
		Name: "Duplicate Slug",
		Slug: "scheduler",
	})
	assert.Error(t, err)
	assert.Nil(t, project)
}

func TestAdminProjectService_Update(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	projectRepo := repository.NewProjectRepository(db)
	tagRepo := repository.NewTagRepository(db)
	tags, err := tagRepo.FindAll()
	require.NoError(t, err)

	svc := NewAdminProjectService(projectRepo, tagRepo)
	existing, err := projectRepo.FindBySlug("scheduler")
	require.NoError(t, err)

	updated, err := svc.Update(existing.ID, dto.UpdateProjectRequest{
		Name:         "Updated Project Name",
		Description:  "Updated description",
		Stars:        999,
		Language:     "Rust",
		LangColor:    "#DE4C36",
		Icon:         "Zap",
		IconGradient: "linear-gradient(135deg,#ff6b9d,#b967ff)",
		Featured:     true,
		TagIDs:       []string{tags[0].ID},
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "Updated Project Name", updated.Name)
	assert.Equal(t, "Updated description", updated.Description)
	assert.Equal(t, int64(999), updated.Stars)
	assert.Equal(t, "Rust", updated.Language)
	assert.Len(t, updated.Tags, 1)
}

func TestAdminProjectService_Delete(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	projectRepo := repository.NewProjectRepository(db)
	svc := NewAdminProjectService(projectRepo, repository.NewTagRepository(db))
	existing, err := projectRepo.FindBySlug("scheduler")
	require.NoError(t, err)

	err = svc.Delete(existing.ID)
	require.NoError(t, err)

	deleted, err := svc.GetByID(existing.ID)
	require.NoError(t, err)
	assert.Nil(t, deleted)
}

func TestAdminProjectService_Feature(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	projectRepo := repository.NewProjectRepository(db)
	svc := NewAdminProjectService(projectRepo, repository.NewTagRepository(db))
	existing, err := projectRepo.FindBySlug("codereview-agent")
	require.NoError(t, err)
	require.False(t, existing.Featured)

	err = svc.Feature(existing.ID, true)
	require.NoError(t, err)

	project, err := projectRepo.FindByID(existing.ID)
	require.NoError(t, err)
	assert.True(t, project.Featured)
}

func TestAdminProjectService_Unfeature(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	projectRepo := repository.NewProjectRepository(db)
	svc := NewAdminProjectService(projectRepo, repository.NewTagRepository(db))
	existing, err := projectRepo.FindBySlug("scheduler")
	require.NoError(t, err)
	require.True(t, existing.Featured)

	err = svc.Feature(existing.ID, false)
	require.NoError(t, err)

	project, err := projectRepo.FindByID(existing.ID)
	require.NoError(t, err)
	assert.False(t, project.Featured)
}

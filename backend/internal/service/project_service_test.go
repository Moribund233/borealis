package service

import (
	"testing"

	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectService_ListProjects(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewProjectService(repository.NewProjectRepository(db), NewSiteCache())
	result, err := svc.ListProjects("", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(7), result.Total)
	assert.Len(t, result.List, 7)
	assert.Equal(t, "scheduler", result.List[0].Slug)
}

func TestProjectService_ListProjects_ByLanguage(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewProjectService(repository.NewProjectRepository(db), NewSiteCache())
	result, err := svc.ListProjects("Python", 1, 10)
	require.NoError(t, err)
	assert.Len(t, result.List, 2)
}

func TestProjectService_GetFeaturedProject(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewProjectService(repository.NewProjectRepository(db), NewSiteCache())
	project, err := svc.GetFeaturedProject()
	require.NoError(t, err)
	require.NotNil(t, project)
	assert.True(t, project.Featured)
}

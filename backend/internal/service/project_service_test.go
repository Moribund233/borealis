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
	projects, err := svc.ListProjects("")
	require.NoError(t, err)
	assert.Len(t, projects, 7)
	assert.Equal(t, "scheduler", projects[0].Slug)
}

func TestProjectService_ListProjects_ByLanguage(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewProjectService(repository.NewProjectRepository(db), NewSiteCache())
	projects, err := svc.ListProjects("Python")
	require.NoError(t, err)
	assert.Len(t, projects, 2)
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

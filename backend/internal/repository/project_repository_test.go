package repository

import (
	"testing"

	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectRepository_FindAll(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewProjectRepository(db)
	projects, err := repo.FindAll("", "")
	require.NoError(t, err)
	assert.Len(t, projects, 7)
}

func TestProjectRepository_FindAll_ByLanguage(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewProjectRepository(db)
	projects, err := repo.FindAll("Go", "")
	require.NoError(t, err)
	assert.Len(t, projects, 2)
}

func TestProjectRepository_FindFeatured(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewProjectRepository(db)
	project, err := repo.FindFeatured()
	require.NoError(t, err)
	assert.True(t, project.Featured)
	assert.Equal(t, "scheduler", project.Slug)
}

func TestProjectRepository_Count(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewProjectRepository(db)
	count, err := repo.Count()
	require.NoError(t, err)
	assert.Equal(t, int64(7), count)
}

func TestProjectRepository_CountFeatured(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewProjectRepository(db)
	count, err := repo.CountFeatured()
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
}

func TestProjectRepository_FindRecentUpdated(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewProjectRepository(db)
	projects, err := repo.FindRecentUpdated(3)
	require.NoError(t, err)
	assert.Len(t, projects, 3)
}

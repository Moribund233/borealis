package repository

import (
	"testing"

	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryRepository_FindAll(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)
	categories, err := repo.FindAll()
	require.NoError(t, err)
	assert.Len(t, categories, 6)
}

func TestCategoryRepository_Count(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewCategoryRepository(db)
	count, err := repo.Count()
	require.NoError(t, err)
	assert.Equal(t, int64(6), count)
}

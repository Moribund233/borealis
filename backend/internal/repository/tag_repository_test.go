package repository

import (
	"testing"

	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTagRepository_FindAll(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewTagRepository(db)
	tags, err := repo.FindAll()
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(tags), 10)
}

func TestTagRepository_FindByLabel(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewTagRepository(db)
	tag, err := repo.FindByLabel("Go")
	require.NoError(t, err)
	assert.Equal(t, "go", tag.ClassName)
}

func TestTagRepository_Count(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	repo := NewTagRepository(db)
	count, err := repo.Count()
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(10))
}

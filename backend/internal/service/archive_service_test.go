package service

import (
	"testing"

	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArchiveService_GetArchive(t *testing.T) {
	db := testutil.NewTestDB(t)
	testutil.SeedTestDB(t, db)

	svc := NewArchiveService(repository.NewPostRepository(db), NewSiteCache())
	archive, err := svc.GetArchive()
	require.NoError(t, err)
	require.Len(t, archive, 2)
	assert.Equal(t, 2025, archive[0].Year)
	assert.Equal(t, 2024, archive[1].Year)
}

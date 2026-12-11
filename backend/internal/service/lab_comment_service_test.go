package service

import (
	"errors"
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newLabCommentTestService(t *testing.T, enabled bool) *LabCommentService {
	t.Helper()
	db := testutil.NewTestDB(t)
	labRepo := repository.NewLabAppRepository(db)
	require.NoError(t, labRepo.Create(&model.LabApp{
		Slug:      "astro",
		Name:      "astro",
		Enabled:   enabled,
		EntryFile: "index.html",
	}))
	return NewLabCommentService(repository.NewLabCommentRepository(db), labRepo)
}

func TestLabCommentService_CreateAndList(t *testing.T) {
	svc := newLabCommentTestService(t, true)

	item, err := svc.Create(dto.CreateLabCommentRequest{
		Slug: "astro", Author: "游客 a3f2", Content: "第一条",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, item.ID)

	result, err := svc.List("astro")
	require.NoError(t, err)
	require.Len(t, result.List, 1)
	assert.Equal(t, "第一条", result.List[0].Content)
	assert.Equal(t, int64(1), result.Total)
}

func TestLabCommentService_AdminListAndDelete(t *testing.T) {
	svc := newLabCommentTestService(t, true)
	for _, text := range []string{"第一条", "第二条"} {
		_, err := svc.Create(dto.CreateLabCommentRequest{Slug: "astro", Author: "游客 a3f2", Content: text})
		require.NoError(t, err)
	}

	result, err := svc.AdminList(dto.AdminLabCommentListRequest{Slug: "astro"})
	require.NoError(t, err)
	require.Equal(t, int64(2), result.Total)

	require.NoError(t, svc.Delete(result.List[0].ID))
	after, err := svc.AdminList(dto.AdminLabCommentListRequest{Slug: "astro"})
	require.NoError(t, err)
	assert.Equal(t, int64(1), after.Total)
}

func TestLabCommentService_DisabledAppHidesEverything(t *testing.T) {
	svc := newLabCommentTestService(t, false)

	_, err := svc.Create(dto.CreateLabCommentRequest{
		Slug: "astro", Author: "游客 a3f2", Content: "不该被接受",
	})
	assert.True(t, errors.Is(err, ErrLabCommentAppNotFound))

	result, err := svc.List("astro")
	require.NoError(t, err)
	assert.Empty(t, result.List)
}

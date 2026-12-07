package service

import (
	"bytes"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/internal/model"
	"github.com/molder/borealis/internal/repository"
	"github.com/molder/borealis/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAdminAssetService(t *testing.T) (*AdminAssetService, string) {
	t.Helper()
	db := testutil.NewTestDB(t)
	uploadDir := t.TempDir()
	repo := repository.NewAssetRepository(db)
	return NewAdminAssetService(repo, db, uploadDir, 1024*1024, "/uploads"), uploadDir
}

func makeMultipartFile(t *testing.T, filename, content string) *multipart.FileHeader {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	fw, err := w.CreateFormFile("file", filename)
	require.NoError(t, err)
	_, err = fw.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, w.Close())

	_, params, err := mime.ParseMediaType(w.FormDataContentType())
	require.NoError(t, err)
	reader := multipart.NewReader(&b, params["boundary"])
	form, err := reader.ReadForm(int64(b.Len()) + 1024)
	require.NoError(t, err)
	t.Cleanup(func() { _ = form.RemoveAll() })

	files := form.File["file"]
	require.Len(t, files, 1)
	return files[0]
}

func TestAdminAssetService_Upload(t *testing.T) {
	svc, uploadDir := newAdminAssetService(t)
	fh := makeMultipartFile(t, "hello.png", "fake image content")

	items, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.NoError(t, err)
	require.Len(t, items, 1)

	item := items[0]
	assert.Equal(t, "hello.png", item.FileName)
	assert.Equal(t, "admin-1", item.UploadedBy)
	assert.NotEmpty(t, item.FileKey)
	assert.NotEmpty(t, item.URL)
	assert.True(t, strings.HasPrefix(item.URL, "/uploads/"))
	assert.NotContains(t, item.URL, "\\")
	assert.Contains(t, item.MimeType, "image")

	// 验证磁盘文件已写入
	localPath, err := svc.LocalPathFromURL(item.URL)
	require.NoError(t, err)
	_, err = os.Stat(localPath)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(localPath, uploadDir))
}

func TestAdminAssetService_Upload_URLUsesForwardSlash(t *testing.T) {
	svc, _ := newAdminAssetService(t)
	fh := makeMultipartFile(t, "hello.png", "fake image content")

	items, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.NoError(t, err)
	require.Len(t, items, 1)

	url := items[0].URL
	assert.True(t, strings.HasPrefix(url, "/uploads/"))
	assert.NotContains(t, url, "\\")

	// URL 应能正确映射回本地文件
	localPath, err := svc.LocalPathFromURL(url)
	require.NoError(t, err)
	_, err = os.Stat(localPath)
	require.NoError(t, err)
}

func TestAdminAssetService_LocalPathFromURL_PathTraversal(t *testing.T) {
	svc, _ := newAdminAssetService(t)

	_, err := svc.LocalPathFromURL("/uploads/../../etc/passwd")
	assert.Error(t, err)

	_, err = svc.LocalPathFromURL("/uploads/")
	assert.Error(t, err)
}

func TestAdminAssetService_Upload_Markdown(t *testing.T) {
	svc, _ := newAdminAssetService(t)
	fh := makeMultipartFile(t, "note.md", "# Hello")

	items, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "note.md", items[0].FileName)
	assert.Equal(t, "text/markdown; charset=utf-8", items[0].MimeType)
}

func TestAdminAssetService_Upload_DisallowedType(t *testing.T) {
	svc, _ := newAdminAssetService(t)
	fh := makeMultipartFile(t, "malware.exe", "MZ")

	_, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "file type not allowed")
}

func TestAdminAssetService_Upload_ExceedsMaxSize(t *testing.T) {
	db := testutil.NewTestDB(t)
	uploadDir := t.TempDir()
	repo := repository.NewAssetRepository(db)
	svc := NewAdminAssetService(repo, db, uploadDir, 5, "/uploads")

	fh := makeMultipartFile(t, "big.png", "this is more than five bytes")

	_, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "exceeds max upload size")
}

func TestAdminAssetService_List(t *testing.T) {
	svc, _ := newAdminAssetService(t)
	fh1 := makeMultipartFile(t, "a.png", "a")
	fh2 := makeMultipartFile(t, "b.md", "b")
	_, err := svc.Upload([]*multipart.FileHeader{fh1, fh2}, "admin-1", model.AssetKindGeneral)
	require.NoError(t, err)

	result, err := svc.List(dto.AdminAssetListRequest{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), result.Total)
	assert.Len(t, result.List, 2)
}

func TestAdminAssetService_Delete(t *testing.T) {
	svc, _ := newAdminAssetService(t)
	fh := makeMultipartFile(t, "delete-me.png", "content")
	items, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.NoError(t, err)

	localPath, err := svc.LocalPathFromURL(items[0].URL)
	require.NoError(t, err)
	_, err = os.Stat(localPath)
	require.NoError(t, err)

	require.NoError(t, svc.Delete(items[0].ID))

	_, err = os.Stat(localPath)
	assert.True(t, os.IsNotExist(err))
}

func TestAdminAssetService_GetByFileKey(t *testing.T) {
	svc, _ := newAdminAssetService(t)
	fh := makeMultipartFile(t, "find-me.png", "x")
	items, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.NoError(t, err)

	asset, err := svc.GetByFileKey(items[0].FileKey)
	require.NoError(t, err)
	assert.Equal(t, items[0].ID, asset.ID)
}

func TestAdminAssetService_LocalPath(t *testing.T) {
	svc, uploadDir := newAdminAssetService(t)
	fh := makeMultipartFile(t, "local.png", "x")
	items, err := svc.Upload([]*multipart.FileHeader{fh}, "admin-1", model.AssetKindGeneral)
	require.NoError(t, err)

	localPath, err := svc.LocalPath(items[0].FileKey)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(localPath, uploadDir))
	assert.True(t, strings.HasSuffix(localPath, filepath.Ext(items[0].FileName)))
}

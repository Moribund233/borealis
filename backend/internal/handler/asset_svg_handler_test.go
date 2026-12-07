package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/molder/borealis/internal/dto"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 端到端确认上传入口真的拦住了带脚本的 SVG：service 层单测已覆盖校验逻辑，
// 这里补的是"handler 会把 service 的拒绝翻译成 400"以及"合法 SVG 仍能上传"。

const benignSVG = `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><circle cx="4" cy="4" r="4"/></svg>`

func TestAdminAssetHandler_Upload_RejectsScriptedSVG(t *testing.T) {
	r, _ := newAdminAssetTestServer(t)
	token := adminLogin(t, r)

	rec := performUploadRequest(r, "/api/admin/upload", token, "evil.svg",
		`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Contains(t, resp.Message, "not allowed")
}

func TestAdminAssetHandler_Upload_AcceptsBenignSVG(t *testing.T) {
	r, _ := newAdminAssetTestServer(t)
	token := adminLogin(t, r)

	rec := performUploadRequest(r, "/api/admin/upload", token, "logo.svg", benignSVG)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var items []dto.AdminAssetItem
	require.NoError(t, json.Unmarshal(data, &items))
	require.Len(t, items, 1)
	assert.Equal(t, "logo.svg", items[0].FileName)
}

// 被拒绝的上传不应留下任何资产记录（磁盘残留由 service 层测试覆盖）。
func TestAdminAssetHandler_Upload_RejectedSVGIsNotListed(t *testing.T) {
	r, _ := newAdminAssetTestServer(t)
	token := adminLogin(t, r)

	rec := performUploadRequest(r, "/api/admin/upload", token, "evil.svg",
		`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	listRec := performAdminRequest(r, http.MethodGet, "/api/admin/assets", token, nil)
	require.Equal(t, http.StatusOK, listRec.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &resp))
	data, _ := json.Marshal(resp.Data)
	var page dto.AdminAssetPagination
	require.NoError(t, json.Unmarshal(data, &page))
	assert.Empty(t, page.List)
}

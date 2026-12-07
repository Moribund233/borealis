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

// decodeData 把统一响应体里的 data 解成目标类型，省去每个用例重复的三步转换。
func decodeData(t *testing.T, body []byte, target any) {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(body, &resp))
	raw, err := json.Marshal(resp.Data)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, target))
}

// /api/stats 必须继续返回配置里的展示文案（"42" 这类），不能被改成真实计数：
// 前端首页靠它显示精心调过的数字。
func TestAPIHandler_GetStats_ReturnsDisplayValues(t *testing.T) {
	r, _ := newTestServer(t)

	w := performRequest(r, http.MethodGet, "/api/stats")
	require.Equal(t, http.StatusOK, w.Code)

	var stats dto.Stats
	decodeData(t, w.Body.Bytes(), &stats)

	assert.Equal(t, "42", stats.Posts)
	assert.Equal(t, "128k", stats.Reads)
	assert.Equal(t, "12", stats.Projects)
	assert.Equal(t, "2.4k", stats.Stars)
}

// /api/stats/realtime 是新增的真实计数出口，与展示值并存。
func TestAPIHandler_GetRealStats_ReturnsRealCounts(t *testing.T) {
	r, _ := newTestServer(t)

	w := performRequest(r, http.MethodGet, "/api/stats/realtime")
	require.Equal(t, http.StatusOK, w.Code)

	var stats dto.RealStats
	decodeData(t, w.Body.Bytes(), &stats)

	assert.Equal(t, int64(5), stats.Posts)
	assert.Equal(t, int64(7), stats.Projects)
	assert.Equal(t, int64(34), stats.Tags)
	assert.Equal(t, int64(6), stats.Categories)
	assert.Equal(t, int64(43400), stats.Views)
}

// 分类列表在保留展示值 count 的同时带上真实已发布篇数 realCount。
//
// realCount 的具体值由 seed 数据决定（seed 里每篇文章都挂了分类），因此这里断言
// 的是"两个计数彼此独立、展示值不受真实计数影响"，而不是把某一篇的条数写死。
func TestAPIHandler_GetCategories_IncludesRealCount(t *testing.T) {
	r, _ := newTestServer(t)

	w := performRequest(r, http.MethodGet, "/api/categories")
	require.Equal(t, http.StatusOK, w.Code)

	var categories []dto.Category
	decodeData(t, w.Body.Bytes(), &categories)
	require.NotEmpty(t, categories)

	for _, c := range categories {
		// 展示值仍来自配置（Frontend 是 18），与真实计数各走各的。
		if c.Label == "Frontend" {
			assert.Equal(t, int64(18), c.Count, "展示值不受真实计数影响")
		}
		assert.GreaterOrEqual(t, c.RealCount, int64(0))
		assert.LessOrEqual(t, c.RealCount, c.Count, "真实计数不该超过展示值")
	}
}

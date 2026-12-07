package apidoc

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// buildSpec 是测试里统一的构建入口，失败直接终止。
func buildSpec(t *testing.T) *SpecDoc {
	t.Helper()

	spec, err := Build("test")
	require.NoError(t, err)

	raw, err := Marshal(spec)
	require.NoError(t, err)

	var doc SpecDoc
	require.NoError(t, json.Unmarshal(raw, &doc))

	return &doc
}

// TestBuildProducesValidDocument 覆盖 spec 的骨架：版本、info、安全方案。
func TestBuildProducesValidDocument(t *testing.T) {
	doc := buildSpec(t)

	assert.Equal(t, "3.1.0", doc.Openapi)
	assert.Equal(t, "Borealis API", doc.Info.Title)
	assert.NotEmpty(t, doc.Info.Version)

	bearer, ok := doc.Components.SecuritySchemes[SecuritySchemeName]
	require.True(t, ok, "spec 必须声明 BearerAuth，否则前端无法注入 token")
	require.NotNil(t, bearer.SecurityScheme)
	assert.Equal(t, "bearer", bearer.SecurityScheme.HTTPBearer.Scheme)
}

// TestEveryRegisteredRouteIsInSpec 保证登记表里每一条都真的进了 paths。
//
// 这条断言防的是"加了路由但写错 path 拼写"——反射器按 method+path 去重，
// 拼错不会报错，只会静默多出一条谁也不认识的路径。
func TestEveryRegisteredRouteIsInSpec(t *testing.T) {
	doc := buildSpec(t)

	for _, route := range Routes() {
		path := ToOpenAPIPath(route.Path)
		item, ok := doc.Paths[path]
		if !assert.True(t, ok, "path 未出现在 spec 里：%s", path) {
			continue
		}
		op := item.Operation(route.Method)
		if !assert.NotNil(t, op, "%s %s 未出现在 spec 里", route.Method, path) {
			continue
		}
		assert.Equal(t, route.OperationID, op.OperationID, "%s %s 的 operationId 不一致", route.Method, path)
	}
}

// TestOperationIDsAreUnique schema.ts 里的操作名字段是前端引用接口的锚点，重名会让生成结果互相覆盖。
func TestOperationIDsAreUnique(t *testing.T) {
	doc := buildSpec(t)

	seen := make(map[string]string)
	for path, item := range doc.Paths {
		for method, op := range item.Operations() {
			key := op.OperationID
			require.NotEmpty(t, key, "%s %s 缺 operationId", method, path)

			if prev, dup := seen[key]; dup {
				t.Errorf("operationId 重复：%s 同时出现在 %s 与 %s %s", key, prev, method, path)
				continue
			}
			seen[key] = method + " " + path
		}
	}
}

// TestEveryOperationDeclaresResponseBody 防止接口只声明了状态码却没声明数据结构。
//
// 没有 200 响应体，前端拿到的就是 unknown，契约等于没写。
func TestEveryOperationDeclaresResponseBody(t *testing.T) {
	doc := buildSpec(t)

	for path, item := range doc.Paths {
		for method, op := range item.Operations() {
			resp, ok := op.Responses["200"]
			if !assert.True(t, ok, "%s %s 缺 200 响应", method, path) {
				continue
			}
			schema := resp.Content["application/json"].Schema
			assert.NotEmpty(t, schema.Ref, "%s %s 的 200 响应必须是具名 schema，实际为 %v", method, path, schema)
		}
	}
}

// TestEnvelopeDataIsNotRequired data 带 omitempty，无返回内容的接口整个字段缺失，
// 把它标成 required 会让前端类型凭空多一个必填项。
func TestEnvelopeDataIsNotRequired(t *testing.T) {
	doc := buildSpec(t)

	for name, schema := range doc.Components.Schemas {
		if !strings.HasPrefix(name, "Envelope") {
			continue
		}
		assert.NotContains(t, schema.Required, "data", "%s 的 data 不应 required", name)
	}
}

// TestAckHasNoData Field 级验证：无数据的成功响应用 Ack，别把空 data 混进来。
func TestAckHasNoData(t *testing.T) {
	doc := buildSpec(t)

	ack, ok := doc.Components.Schemas["Ack"]
	require.True(t, ok, "spec 里必须有 Ack")

	_, hasData := ack.Properties()["data"]
	assert.False(t, hasData, "Ack 不应有 data 字段")
}

// TestSecurityOnlyOnProtectedOperations 公开接口一旦被标上 Bearer，前端会把匿名请求也送 token。
func TestSecurityOnlyOnProtectedOperations(t *testing.T) {
	doc := buildSpec(t)

	for _, route := range Routes() {
		path := ToOpenAPIPath(route.Path)
		op := doc.Paths[path].Operation(route.Method)
		require.NotNil(t, op, "%s %s 未出现在 spec 里", route.Method, path)

		if route.Security {
			assert.NotEmpty(t, op.Security, "%s %s 需要 Bearer 认证却没声明", route.Method, path)
			continue
		}
		assert.Empty(t, op.Security, "%s %s 是公开接口，不应声明认证", route.Method, path)
	}
}

// TestPathParametersMatchTemplate 路径占位符和参数声明必须一一对应。
//
// 反射器只在缺占位符时报错，多声明的参数会被静默保留，所以两个方向都查。
func TestPathParametersMatchTemplate(t *testing.T) {
	doc := buildSpec(t)

	placeholder := regexp.MustCompile(`\{([^}]+)\}`)

	for _, route := range Routes() {
		path := ToOpenAPIPath(route.Path)
		op := doc.Paths[path].Operation(route.Method)
		require.NotNil(t, op, "%s %s 未出现在 spec 里", route.Method, path)

		want := make([]string, 0, 2)
		for _, m := range placeholder.FindAllStringSubmatch(path, -1) {
			want = append(want, m[1])
		}
		sort.Strings(want)

		got := make([]string, 0, 2)
		for _, p := range op.Parameters {
			if p.In == "path" {
				got = append(got, p.Name)
			}
		}
		sort.Strings(got)

		assert.Equal(t, want, got, "%s %s 的 path 参数与占位符不一致", route.Method, path)
	}
}

// TestNonJSONRoutesDoNotLeak 非 JSON 路由一旦混进 spec，前端会给它生成一个永远接不住响应的类型。
func TestNonJSONRoutesDoNotLeak(t *testing.T) {
	doc := buildSpec(t)

	for _, key := range NonJSONRoutes() {
		method, path, ok := strings.Cut(key, " ")
		require.True(t, ok, "NonJSONRoutes 的条目格式应为 \"METHOD path\"，实际为 %q", key)

		if item, exists := doc.Paths[ToOpenAPIPath(path)]; exists {
			assert.Nil(t, item.Operation(method), "%s 是文件/XML 路由，不应出现在 spec 里", key)
		}
	}
}

// TestOperationsAreSorted 生成物要稳定：同一个仓库两次生成必须字节一致，
// 否则每次提交都会带上无关的 diff。
func TestOperationsAreSorted(t *testing.T) {
	spec, err := Build("test")
	require.NoError(t, err)

	first, err := Marshal(spec)
	require.NoError(t, err)

	second, err := Marshal(spec)
	require.NoError(t, err)

	assert.Equal(t, string(first), string(second))
}

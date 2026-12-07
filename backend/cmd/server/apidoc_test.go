package main

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/molder/borealis/internal/apidoc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// placeholder 提取 gin 路由模板里的 :param 段。
var placeholder = regexp.MustCompile(`:([A-Za-z_][A-Za-z0-9_]*)`)

// TestSpecCoversEveryRoute 是契约与路由的唯一同步闸门。
//
// router.go 里加了一条 JSON 接口却忘了往 apidoc.Routes() 登记，这条测试会红；
// 反之登记了却删掉路由，生成出来的 spec 里就会出现打不通的路径。
// 两种漂移都比"前端拿到 unknown 类型"好排查得多。
func TestSpecCoversEveryRoute(t *testing.T) {
	r, _ := newRouterTestServer(t)

	registered := make(map[string]struct{}, 128)
	for _, info := range r.Routes() {
		registered[info.Method+" "+info.Path] = struct{}{}
	}

	documented := make(map[string]struct{}, 128)
	for _, route := range apidoc.Routes() {
		documented[route.Method+" "+route.Path] = struct{}{}
	}

	exempt := make(map[string]struct{}, 8)
	for _, key := range apidoc.NonJSONRoutes() {
		exempt[key] = struct{}{}
	}

	var undocumented []string
	for key := range registered {
		if _, ok := documented[key]; ok {
			continue
		}
		if _, ok := exempt[key]; ok {
			continue
		}
		undocumented = append(undocumented, key)
	}
	assert.Empty(t, undocumented, "这些路由既没写进 apidoc.Routes()，也没列进 NonJSONRoutes()")

	var orphaned []string
	for _, route := range apidoc.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := registered[key]; !ok {
			orphaned = append(orphaned, key)
		}
	}
	assert.Empty(t, orphaned, "这些路由已登记但 router.go 里没有")

	// 清单是手写的，路由删掉后条目会残留；不强制失败，留个提示即可。
	for key := range exempt {
		if _, ok := registered[key]; !ok {
			t.Logf("NonJSONRoutes 里的 %s 在 router.go 里已不存在，可以删掉", key)
		}
	}
}

// TestSpecPathParametersMatchGin 保证 spec 声明的 path 参数名与 gin 的 :param 段一致。
//
// 名字对不上时实际取参用 c.Param("slug") 会拿到空串，
// 这类错误在线上表现为 404 而不是 500，光看日志很难定位。
func TestSpecPathParametersMatchGin(t *testing.T) {
	doc := loadSpec(t)

	ginParams := make(map[string][]string, 128)
	r, _ := newRouterTestServer(t)
	for _, info := range r.Routes() {
		var names []string
		for _, m := range placeholder.FindAllStringSubmatch(info.Path, -1) {
			names = append(names, m[1])
		}
		sort.Strings(names)
		ginParams[info.Method+" "+info.Path] = names
	}

	for _, route := range apidoc.Routes() {
		want, ok := ginParams[route.Method+" "+route.Path]
		if !ok {
			continue
		}

		op := doc.Paths[apidoc.ToOpenAPIPath(route.Path)].Operation(route.Method)
		require.NotNil(t, op, "%s %s 未出现在 spec 里", route.Method, route.Path)

		var got []string
		for _, p := range op.Parameters {
			if p.In == "path" {
				got = append(got, p.Name)
			}
		}
		sort.Strings(got)

		assert.Equal(t, want, got, "%s %s 的 path 参数与 gin 路由不一致", route.Method, route.Path)
	}
}

// TestSpecIsSerializable 生成物必须能落盘成合法 JSON，cmd/openapi 才有意义。
func TestSpecIsSerializable(t *testing.T) {
	spec, err := apidoc.Build("test")
	require.NoError(t, err)

	raw, err := apidoc.Marshal(spec)
	require.NoError(t, err)

	var doc map[string]any
	require.NoError(t, json.Unmarshal(raw, &doc))

	paths, ok := doc["paths"].(map[string]any)
	require.True(t, ok)
	assert.NotEmpty(t, paths)
}

// loadSpec 生成并解析一份 spec，供本文件的断言使用。
func loadSpec(t *testing.T) *specDocument {
	t.Helper()

	spec, err := apidoc.Build("test")
	require.NoError(t, err)

	raw, err := apidoc.Marshal(spec)
	require.NoError(t, err)

	var doc specDocument
	require.NoError(t, json.Unmarshal(raw, &doc))

	return &doc
}

// specDocument 只声明测试要用到的字段，避免把生成库的结构体绑进测试。
type specDocument struct {
	Paths map[string]pathItemDoc `json:"paths"`
}

type pathItemDoc struct {
	Get     *operationDoc `json:"get"`
	Put     *operationDoc `json:"put"`
	Post    *operationDoc `json:"post"`
	Delete  *operationDoc `json:"delete"`
	Patch   *operationDoc `json:"patch"`
	Head    *operationDoc `json:"head"`
	Options *operationDoc `json:"options"`
	Trace   *operationDoc `json:"trace"`
}

// Operation 按 HTTP 方法取操作，未注册返回 nil。
func (p pathItemDoc) Operation(method string) *operationDoc {
	switch strings.ToUpper(method) {
	case "GET":
		return p.Get
	case "PUT":
		return p.Put
	case "POST":
		return p.Post
	case "DELETE":
		return p.Delete
	case "PATCH":
		return p.Patch
	case "HEAD":
		return p.Head
	case "OPTIONS":
		return p.Options
	case "TRACE":
		return p.Trace
	default:
		return nil
	}
}

type operationDoc struct {
	OperationID string                 `json:"operationId"`
	Parameters  []parameterDoc         `json:"parameters"`
	Responses   map[string]responseDoc `json:"responses"`
}

type parameterDoc struct {
	Name string `json:"name"`
	In   string `json:"in"`
}

type responseDoc struct {
	Content map[string]struct {
		Schema struct {
			Ref string `json:"$ref"`
		} `json:"schema"`
	} `json:"content"`
}

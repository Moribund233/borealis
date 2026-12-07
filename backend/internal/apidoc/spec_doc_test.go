package apidoc

import (
	"encoding/json"
	"strings"
)

// 这组类型是 spec 的只读投影，只覆盖测试里要用到的字段。
//
// 直接用 openapi31 的结构体反序列化也能跑，但那会把测试和生成库的内部形状绑死；
// 用独立投影更接近前端真正读到的 JSON，出问题时断言失败也更直白。
type SpecDoc struct {
	Openapi    string     `json:"openapi"`
	Info       SpecInfo   `json:"info"`
	Paths      PathsDoc   `json:"paths"`
	Components Components `json:"components"`
}

type SpecInfo struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type PathsDoc map[string]PathItem

type PathItem struct {
	Get     *Operation `json:"get,omitempty"`
	Put     *Operation `json:"put,omitempty"`
	Post    *Operation `json:"post,omitempty"`
	Delete  *Operation `json:"delete,omitempty"`
	Patch   *Operation `json:"patch,omitempty"`
	Head    *Operation `json:"head,omitempty"`
	Options *Operation `json:"options,omitempty"`
	Trace   *Operation `json:"trace,omitempty"`
}

// Operation 按 HTTP 方法取一个操作，未注册时返回 nil。
func (p PathItem) Operation(method string) *Operation {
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

// Operations 返回该路径下全部已注册的方法，键为小写方法名。
func (p PathItem) Operations() map[string]*Operation {
	all := map[string]*Operation{
		"get": p.Get, "put": p.Put, "post": p.Post, "delete": p.Delete,
		"patch": p.Patch, "head": p.Head, "options": p.Options, "trace": p.Trace,
	}

	out := make(map[string]*Operation, 8)
	for method, op := range all {
		if op != nil {
			out[method] = op
		}
	}

	return out
}

type Operation struct {
	Tags        []string              `json:"tags"`
	Summary     string                `json:"summary"`
	OperationID string                `json:"operationId"`
	Parameters  []Parameter           `json:"parameters"`
	Responses   map[string]Response   `json:"responses"`
	Security    []map[string][]string `json:"security"`
}

type Parameter struct {
	Name string `json:"name"`
	In   string `json:"in"`
}

type Response struct {
	Description string               `json:"description"`
	Content     map[string]MediaType `json:"content"`
}

type MediaType struct {
	Schema SchemaRef `json:"schema"`
}

// SchemaRef 同时覆盖"具名引用"和"内联 schema"两种形态。
type SchemaRef struct {
	Ref      string                     `json:"$ref"`
	Type     json.RawMessage            `json:"type"`
	Required []string                   `json:"required"`
	Props    map[string]json.RawMessage `json:"properties"`
}

// Properties 暴露 properties 的字段名集合，便于断言"有没有这个字段"。
func (s SchemaRef) Properties() map[string]json.RawMessage { return s.Props }

type Components struct {
	Schemas         map[string]SchemaRef           `json:"schemas"`
	SecuritySchemes map[string]SecuritySchemeOrRef `json:"securitySchemes"`
}

type SecuritySchemeOrRef struct {
	SecurityScheme *SecurityScheme `json:"-"`
}

// UnmarshalJSON 同时接受 { $ref } 与内联定义两种写法。
func (s *SecuritySchemeOrRef) UnmarshalJSON(data []byte) error {
	var raw struct {
		Scheme       string `json:"scheme"`
		BearerFormat string `json:"bearerFormat"`
		HTTP         struct {
			Scheme       string `json:"scheme"`
			BearerFormat string `json:"bearerFormat"`
		} `json:"httpBearer"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	s.SecurityScheme = &SecurityScheme{
		HTTPBearer: &SecuritySchemeHTTPBearer{
			Scheme:       firstNonEmpty(raw.HTTP.Scheme, raw.Scheme),
			BearerFormat: firstNonEmpty(raw.HTTP.BearerFormat, raw.BearerFormat),
		},
	}

	return nil
}

type SecurityScheme struct {
	HTTPBearer *SecuritySchemeHTTPBearer `json:"httpBearer"`
}

type SecuritySchemeHTTPBearer struct {
	Scheme       string `json:"scheme"`
	BearerFormat string `json:"bearerFormat"`
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

package apidoc

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/swaggest/jsonschema-go"
	"github.com/swaggest/openapi-go"
	"github.com/swaggest/openapi-go/openapi31"
)

// SecuritySchemeName 是 spec 里 Bearer 认证方案的名字，前端客户端据此注入 token。
const SecuritySchemeName = "BearerAuth"

// colonParam 匹配 gin 的 :param 写法；OpenAPI 只认 {param}。
var colonParam = regexp.MustCompile(`:([A-Za-z_][A-Za-z0-9_]*)`)

// ToOpenAPIPath 把 gin 的路由模板转成 OpenAPI 的路径模板。
//
// gin 的 *filepath 通配段在 JSON 契约里没有意义，转换后仍保留占位符，
// 只是对应的路由本就不会出现在 spec 里。
func ToOpenAPIPath(path string) string {
	return colonParam.ReplaceAllString(path, "{$1}")
}

// Build 反射全部登记的路由，返回完整的 OpenAPI 3.1 文档。
//
// 任何一条路由登记错误（缺 path 参数、缺响应体、operationId 重复）都会让
// Build 返回错误而不是产出残缺的 spec——契约生成失败必须是显式失败。
func Build(version string) (*openapi31.Spec, error) {
	reflector := openapi31.NewReflector()
	reflector.DefaultOptions = append(reflector.DefaultOptions,
		jsonschema.InterceptDefName(shortDefName),
		jsonschema.InterceptProp(requireBindingRequired),
	)

	spec := reflector.Spec
	spec.Openapi = "3.1.0"
	spec.Info = openapi31.Info{
		Title:       "Borealis API",
		Description: stringPtr("个人博客与作品集站点的 JSON 接口契约。响应统一为 {code,message,data} 信封，data 在无返回内容时整体缺失。"),
		Version:     version,
	}
	spec.Servers = []openapi31.Server{{URL: "/", Description: stringPtr("同源部署")}}
	spec.Tags = []openapi31.Tag{
		{Name: tagPublic, Description: stringPtr("公开只读接口")},
		{Name: tagAuth, Description: stringPtr("登录与会话")},
		{Name: tagPost, Description: stringPtr("后台文章管理")},
		{Name: tagProject, Description: stringPtr("后台项目管理")},
		{Name: tagTaxon, Description: stringPtr("标签与分类")},
		{Name: tagAsset, Description: stringPtr("静态资源")},
		{Name: tagOps, Description: stringPtr("仪表盘、贡献日历与评论审核")},
		{Name: tagOwner, Description: stringPtr("owner 专属：站点配置、备份与导出")},
	}

	spec.ComponentsEns().WithSecuritySchemesItem(SecuritySchemeName, openapi31.SecuritySchemeOrReference{
		SecurityScheme: &openapi31.SecurityScheme{
			Description: stringPtr("登录接口返回的 access_token，请求时放在 Authorization 头，格式为 Bearer <token>。"),
			HTTPBearer:  &openapi31.SecuritySchemeHTTPBearer{Scheme: "bearer", BearerFormat: stringPtr("JWT")},
		},
	})

	b := builder{reflector: reflector}
	for _, route := range Routes() {
		if err := b.add(route); err != nil {
			return nil, fmt.Errorf("%s %s: %w", route.Method, route.Path, err)
		}
	}

	return spec, nil
}

type builder struct {
	reflector *openapi31.Reflector
}

func (b *builder) add(route Route) error {
	oc, err := b.reflector.NewOperationContext(route.Method, ToOpenAPIPath(route.Path))
	if err != nil {
		return err
	}

	oc.SetID(route.OperationID)
	if route.Summary != "" {
		oc.SetSummary(route.Summary)
	}
	if len(route.Tags) > 0 {
		oc.SetTags(route.Tags...)
	}
	if route.Security {
		oc.AddSecurity(SecuritySchemeName)
	}

	for _, req := range route.Requests {
		oc.AddReqStructure(req)
	}

	oc.AddRespStructure(route.Response, openapi.WithHTTPStatus(200))

	// 错误响应体在所有失败路径上形状一致，逐条登记以便前端统一处理。
	for _, status := range route.Errors {
		oc.AddRespStructure(ErrorBody{}, openapi.WithHTTPStatus(status))
	}

	return b.reflector.AddOperation(oc)
}

// requireBindingRequired 把 gin 的 binding:"required" 升格成 JSON Schema 的 required。
//
// 反射器只认 required:"true"，不认 gin 的 binding tag；契约若漏掉这层映射，
// 前端就会以为 title/label 之类的字段可以空着提交。
func requireBindingRequired(params jsonschema.InterceptPropParams) error {
	if !params.Processed || params.ParentSchema == nil {
		return nil
	}
	if !hasTagValue(params.Field.Tag.Get("binding"), "required") {
		return nil
	}

	for _, name := range params.ParentSchema.Required {
		if name == params.Name {
			return nil
		}
	}
	params.ParentSchema.Required = append(params.ParentSchema.Required, params.Name)

	return nil
}

// hasTagValue 判断逗号分隔的 tag 里是否有某个字面量（gin 的 binding tag 语法）。
func hasTagValue(tag, want string) bool {
	for _, part := range strings.Split(tag, ",") {
		if part == want {
			return true
		}
	}
	return false
}

func stringPtr(s string) *string {
	return &s
}

// shortDefName 把反射器默认的全限定定义名压短。
//
// 默认名会把泛型实参的包路径整段拼进去（如
// EnvelopeGithubComMolderBorealisInternalDtoPostDetail），生成的 TS 类型名长得没法读；
// 这里只留类型名本身，schema.ts 里就是 EnvelopeDtoPostDetail。
// shortDefName 把反射器默认的定义名压短。
//
// 泛型实例化的默认名会把实参的包路径整段拼进来，长且难读
// （EnvelopeGithubComMolderBorealisInternalDtoPostDetail），而且 Envelope[T]
// 与 Envelope[[]T] 会撞成一个名字，第二个被改写成 …Type2。这里重排成
// EnvelopePostDetail / EnvelopeListTag 这种一读就知道形状的名字。
func shortDefName(t reflect.Type, defaultDefName string) string {
	name := t.Name()
	if !strings.Contains(name, "[") {
		// 非泛型类型默认名已经可读，只去掉包目录带来的 Apidoc 前缀。
		return strings.TrimPrefix(defaultDefName, "Apidoc")
	}

	name = strings.ReplaceAll(name, "github.com/molder/borealis/internal/", "")
	name = strings.ReplaceAll(name, "[]", "List")
	name = strings.ReplaceAll(name, "dto.", "")
	name = strings.ReplaceAll(name, "apidoc.", "")
	name = strings.NewReplacer("[", "", "]", "", "*", "", " ", "").Replace(name)

	if name == "" {
		return defaultDefName
	}
	return name
}

// Marshal 序列化 spec，统一缩进，便于在 git diff 里审阅契约变更。
func Marshal(spec *openapi31.Spec) ([]byte, error) {
	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

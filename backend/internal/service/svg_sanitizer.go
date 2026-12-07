package service

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// SVG 是唯一一种"图片却能执行脚本"的上传类型：内嵌 <script>、on* 事件属性、
// javascript: 链接、以及 <foreignObject> 里包住的 HTML，都会在浏览器直接打开
// 该文件时执行。资源接口按 file_key 原样直出，这不是理论风险。
//
// 这里的策略是"只接受能证明无害的 SVG"：
//   - 必须能被严格解析为 XML，且根元素是 svg；
//   - 不含会执行或会引入外部文档的元素；
//   - 不含任何 on* 事件属性；
//   - 链接类属性不得使用 javascript:/vbscript: 协议；
//   - 拒绝 DTD 与实体声明（XXE 与实体膨胀）。
//
// 不做"删掉危险片段后照常保存"：文件被悄悄改写过、渲染结果变了却不报错，
// 比直接拒绝更难排查。判定失败一律原样拒绝，由上传者自行清理后重传。

// errInvalidSVG 是所有 SVG 校验失败的统一根因；细节通过 %w 包装保留。
var errInvalidSVG = errors.New("invalid svg")

// svgForbiddenElements 是带脚本执行能力或能载入外部文档的元素（小写本地名）。
var svgForbiddenElements = map[string]bool{
	"script":        true,
	"foreignobject": true, // 内嵌任意 HTML，可绕过上面所有检查
	"iframe":        true,
	"object":        true,
	"embed":         true,
	"handler":       true, // SVG Tiny 1.2 的事件处理器
	"listener":      true,
}

// svgForbiddenAttrPrefixes 是声明式事件绑定的属性前缀。
var svgForbiddenAttrPrefixes = []string{"on"}

// svgURLAttributes 是可能携带协议的属性；只对它们做协议检查，避免误伤
// 形如 fill="javascript-colored" 这种正常取值。
var svgURLAttributes = map[string]bool{
	"href":       true,
	"src":        true,
	"action":     true,
	"formaction": true,
	"xlink:href": true,
	"data":       true,
	"poster":     true,
}

// svgForbiddenSchemes 是会被当作脚本执行的伪协议。
var svgForbiddenSchemes = []string{"javascript:", "vbscript:"}

// validateSVG 检查 SVG 内容是否可以安全直出；通过返回 nil，否则返回包装了
// errInvalidSVG 的具体原因（原因里不含文件内容，可以直接回给用户）。
func validateSVG(data []byte) error {
	trimmed := bytes.TrimLeft(data, " \t\r\n")
	if len(trimmed) == 0 {
		return fmt.Errorf("%w: file is empty", errInvalidSVG)
	}
	// 带 UTF-8 BOM 的文件同样合法，解析前去掉。
	trimmed = bytes.TrimPrefix(trimmed, []byte{0xEF, 0xBB, 0xBF})
	if !bytes.HasPrefix(trimmed, []byte("<")) {
		return fmt.Errorf("%w: content is not xml", errInvalidSVG)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	// SVG 里合法的 UTF-8 字符不应因为编码声明被拒；这里保持严格，交由解析器判断。
	decoder.Strict = true

	seenRoot := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: cannot parse xml: %v", errInvalidSVG, err)
		}

		switch t := token.(type) {
		case xml.Directive:
			// DTD / 实体声明：一律拒绝，本站的 SVG 不需要它们。
			if directiveHasEntityDeclaration(string(t)) {
				return fmt.Errorf("%w: dtd and entity declarations are not allowed", errInvalidSVG)
			}
			return fmt.Errorf("%w: xml directives are not allowed", errInvalidSVG)

		case xml.ProcInst:
			// <?xml ...?> 是正常声明，其余处理指令（如 xml-stylesheet）不接受。
			if !strings.EqualFold(t.Target, "xml") {
				return fmt.Errorf("%w: processing instruction %q is not allowed", errInvalidSVG, t.Target)
			}

		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			if !seenRoot {
				if local != "svg" {
					return fmt.Errorf("%w: root element must be svg, got %q", errInvalidSVG, t.Name.Local)
				}
				seenRoot = true
			}
			if svgForbiddenElements[local] {
				return fmt.Errorf("%w: element %q is not allowed", errInvalidSVG, t.Name.Local)
			}
			if err := checkSVGAttributes(t.Attr); err != nil {
				return err
			}
		}
	}

	if !seenRoot {
		return fmt.Errorf("%w: no svg root element", errInvalidSVG)
	}
	return nil
}

// checkSVGAttributes 校验单个元素上的属性：拒绝事件属性与脚本伪协议。
func checkSVGAttributes(attrs []xml.Attr) error {
	for _, attr := range attrs {
		name := strings.ToLower(attr.Name.Local)
		for _, prefix := range svgForbiddenAttrPrefixes {
			if strings.HasPrefix(name, prefix) {
				return fmt.Errorf("%w: event attribute %q is not allowed", errInvalidSVG, attr.Name.Local)
			}
		}

		qualified := name
		if attr.Name.Space != "" {
			qualified = strings.ToLower(attr.Name.Space) + ":" + name
		}
		if !svgURLAttributes[qualified] && !svgURLAttributes[name] {
			continue
		}
		if scheme := dangerousURLScheme(attr.Value); scheme != "" {
			return fmt.Errorf("%w: attribute %q uses the %s scheme", errInvalidSVG, attr.Name.Local, scheme)
		}
	}
	return nil
}

// dangerousURLScheme 返回属性值里出现的危险伪协议（已归一化大小写与空白），
// 没有则返回空串。
//
// 浏览器解析 URL 前会忽略前导控制字符与空白，并把制表符/换行从协议中剔除，
// 因此 "java\tscript:"、"  javascript:" 都能执行，这里做同样的归一化再比对。
func dangerousURLScheme(value string) string {
	normalized := strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v' || r == ' ' {
			return -1
		}
		return r
	}, strings.ToLower(value))

	for _, scheme := range svgForbiddenSchemes {
		if strings.Contains(normalized, scheme) {
			return strings.TrimSuffix(scheme, ":")
		}
	}
	return ""
}

// directiveHasEntityDeclaration 判断 DTD 里是否声明了实体。
func directiveHasEntityDeclaration(directive string) bool {
	return strings.Contains(strings.ToUpper(directive), "<!ENTITY")
}

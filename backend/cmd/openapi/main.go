// Command openapi 导出版本化的 OpenAPI 文档。
//
// 用法：
//
//	go run ./cmd/openapi > ../openapi.json
//
// 产物是前端契约的唯一来源，提交进仓库；前端用 openapi-typescript 从它生成
// schema.ts，因此这里刻意不做任何联网或读库操作，纯反射。
package main

import (
	"fmt"
	"os"

	"github.com/molder/borealis/internal/apidoc"
)

// version 是写进 info.version 的契约版本，与代码同仓演进，
// 手动递增以标记破坏性变更。
const version = "0.1.0"

func main() {
	spec, err := apidoc.Build(version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "build openapi spec: %v\n", err)
		os.Exit(1)
	}

	data, err := apidoc.Marshal(spec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal openapi spec: %v\n", err)
		os.Exit(1)
	}

	if _, err := os.Stdout.Write(data); err != nil {
		fmt.Fprintf(os.Stderr, "write openapi spec: %v\n", err)
		os.Exit(1)
	}
}

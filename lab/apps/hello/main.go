//go:build js && wasm

// Package main 是实验室的示例应用：一个最小的 Go WebAssembly 页面。
//
// 它的作用不是「演示」，而是**验证整条链路**：能编译成 wasm、能被 iframe 加载、
// 能通过中继与其他会话互通。真正的应用（如聊天室）按同样的骨架写。
//
// 构建：  go run ./cmd/labtool build hello
// 产物：  backend/data/lab/hello/{boot.wasm,wasm_exec.js,index.html}
package main

import (
	"fmt"
	"syscall/js"
)

func main() {
	doc := js.Global().Get("document")
	status := doc.Call("getElementById", "status")
	if !status.Truthy() {
		// 页面结构不对（比如被当独立文件打开时），什么都不做，不要 panic：
		// 一个挂载点的 DOM 缺失不应该让整个应用白屏。
		select {}
	}

	status.Set("textContent", "Go WebAssembly 已启动")

	js.Global().Set("labHello", js.FuncOf(func(this js.Value, args []js.Value) any {
		name := "world"
		if len(args) > 0 && args[0].Type() == js.TypeString {
			name = args[0].String()
		}
		return fmt.Sprintf("hello, %s (from Go)", name)
	}))

	// main 必须阻塞：返回会让 Go 运行时退出，wasm 实例随之失效。
	// 这也是为什么它必须跑在 iframe 里——浏览器没有「停止运行时」的接口。
	select {}
}

//go:build js && wasm

// Package main 实现实验室的第一个应用：无数据库、无状态的匿名实时聊天室。
//
// 设计要点：
//
//  1. **服务端不理解聊天**。消息通过 /api/lab/relay 这个通用中继转发，
//     后端只有「把 channel 内的消息发给同 channel 其它连接」这一件事。
//     聊天协议（消息格式、系统提示、在线人数）全部在这个文件里。
//
//  2. **绝对无状态**。没有任何持久化，房间随最后一个连接断开即销毁。
//     新用户永远看不到历史消息——这是「会话结束立即销毁」的直接后果，
//     不是缺陷。
//
//  3. **匿名身份由客户端生成**。服务端不鉴权，所以 ID 只能在这里随机。
//     它存在的意义是「区分这条消息是谁发的」，而不是身份认证：
//     任何人都可以伪造别人的 ID。这是匿名聊天室的固有属性。
//
//  4. **不做 HTML 渲染**。消息一律走 textContent，不拼 innerHTML。
//     否则任何人都能往别人的页面里注入任意 HTML —— 在共享域名的同源
//     iframe 里，那等于 XSS 了整个站点。
package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"syscall/js"
	"time"
)

// 客户端协议。所有字段用短名，减少每帧体积。
type inbound struct {
	// T 消息类型："msg" 普通发言；其它值忽略。
	T string `json:"t"`
	// B 正文。
	B string `json:"b"`
}

// outbound 是发出去的消息。
type outbound struct {
	T string `json:"t"`
	// U 发送者随机 ID（仅用于区分气泡归属）。
	U string `json:"u"`
	// B 正文。
	B string `json:"b"`
	// TS 发送时间（毫秒）。
	TS int64 `json:"ts"`
	// S 系统消息标记：不显示头像与昵称，居中显示。
	S bool `json:"s,omitempty"`
}

const (
	maxInputRunes = 500
	// 客户端本地最多保留的条目数。纯前端裁剪，不影响服务端。
	maxMessages = 200
)

// 全局状态。Go 侧的状态只在 main goroutine 里读写，
// JS 回调也由同一个运行时调度，因此这里不加锁是安全的；
// 但声明成包级变量便于回调函数访问。
var (
	ws         js.Value
	myID       string
	connected  bool
	mu         sync.Mutex
	connecting bool
)

func main() {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		select {}
	}

	// 页面还没渲染完时先等着，避免拿不到 DOM 元素。
	if !waitForElement(doc, "status") {
		select {}
	}

	myID = randomID()
	setText(doc, "me-id", "#"+myID)

	bindUI(doc)
	connect(doc)

	// main 必须阻塞：返回会让 Go 运行时退出，wasm 实例随之失效。
	select {}
}

// connect 建立到中继的 WebSocket 连接。
//
// channel 固定为 "chat"：所有访客进同一个房间。多房间/房间列表属于
// 更复杂的产品需求，这里刻意不做（YAGNI），真要房间用 query 参数即可。
func connect(doc js.Value) {
	mu.Lock()
	if connecting {
		mu.Unlock()
		return
	}
	connecting = true
	mu.Unlock()

	go func() {
		defer func() {
			mu.Lock()
			connecting = false
			mu.Unlock()
		}()

		loc := js.Global().Get("location")
		// 用 wss:// 还是 ws:// 跟随页面协议：HTTPS 页面无法建立 ws:// 连接。
		proto := "ws://"
		if loc.Get("protocol").String() == "https:" {
			proto = "wss://"
		}
		url := fmt.Sprintf("%s%s/api/lab/relay?channel=chat", proto, loc.Get("host").String())

		setStatus(doc, "connecting…", "text-yellow")

		// 用浏览器的原生 WebSocket 而不是 coder/websocket：
		// 这里是浏览器环境，原生 API 直接可用，不需要再给产物增加依赖体积。
		wsCtor := js.Global().Get("WebSocket")
		socket := wsCtor.New(url)
		ws = socket

		socket.Set("onopen", js.FuncOf(func(this js.Value, args []js.Value) any {
			connected = true
			setStatus(doc, "已连接", "text-green")
			appendSystem(doc, "已进入聊天室")
			setEnabled(doc, "send-btn", true)
			return nil
		}))

		socket.Set("onmessage", js.FuncOf(func(this js.Value, args []js.Value) any {
			if len(args) == 0 {
				return nil
			}
			raw := args[0].Get("data").String()
			var msg outbound
			if err := json.Unmarshal([]byte(raw), &msg); err != nil {
				// 不是我们的协议就忽略：中继是通用的，可能有别的应用在同一
				// channel 里说话（实际不会，但不要因此崩掉）。
				return nil
			}
			if msg.S {
				appendSystem(doc, msg.B)
				return nil
			}
			appendMessage(doc, msg)
			return nil
		}))

		socket.Set("onclose", js.FuncOf(func(this js.Value, args []js.Value) any {
			connected = false
			setEnabled(doc, "send-btn", false)
			setStatus(doc, "已断开，3 秒后重连…", "text-red")
			// 简单重连：中继重启或网络抖动后用户不需要手动刷新页面。
			time.AfterFunc(3*time.Second, func() { connect(doc) })
			return nil
		}))

		socket.Set("onerror", js.FuncOf(func(this js.Value, args []js.Value) any {
			setStatus(doc, "连接出错", "text-red")
			return nil
		}))
	}()
}

// bindUI 绑定输入框与发送按钮。
func bindUI(doc js.Value) {
	input := doc.Call("getElementById", "msg-input")
	btn := doc.Call("getElementById", "send-btn")
	if !input.Truthy() || !btn.Truthy() {
		return
	}

	send := js.FuncOf(func(this js.Value, args []js.Value) any {
		text := strings.TrimSpace(input.Get("value").String())
		if text == "" {
			return nil
		}

		// 按 rune 截断而不是按字节：中文按字节截会把一个字劈成两半，
		// 结果是乱码而不是「太长了」。
		if r := []rune(text); len(r) > maxInputRunes {
			text = string(r[:maxInputRunes])
		}

		if !connected || !ws.Truthy() {
			appendSystem(doc, "尚未连接，消息未发送")
			return nil
		}

		payload, err := json.Marshal(outbound{
			T:  "msg",
			U:  myID,
			B:  text,
			TS: time.Now().UnixMilli(),
		})
		if err != nil {
			return nil
		}

		// 中继会把消息广播给包括自己在内的所有人，因此这里**不**本地追加，
		// 等回显即可：本地先加一次、再收到回显就会重复两条。
		// 唯一的代价是弱网下自己的消息会稍有延迟，换来的是去重逻辑为零。
		ws.Call("send", string(payload))
		input.Set("value", "")
		return nil
	})
	btn.Call("addEventListener", "click", send)

	// Enter 发送，Shift+Enter 换行（输入框是多行 textarea）。
	input.Call("addEventListener", "keydown", js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		e := args[0]
		if e.Get("key").String() == "Enter" && !e.Get("shiftKey").Truthy() {
			e.Call("preventDefault")
			send.Invoke()
		}
		return nil
	}))

	setEnabled(doc, "send-btn", false)
}

// appendMessage 追加一条用户消息。
func appendMessage(doc js.Value, msg outbound) {
	list := doc.Call("getElementById", "messages")
	if !list.Truthy() {
		return
	}

	mine := msg.U == myID

	wrap := doc.Call("createElement", "div")
	wrap.Set("className", "row " + map[bool]string{true: "mine", false: "theirs"}[mine])

	meta := doc.Call("createElement", "div")
	meta.Set("className", "meta")
	// 用 textContent 设置用户可控内容：绝不走 innerHTML。
	meta.Set("textContent", displayName(msg.U)+" · "+formatTime(msg.TS))

	bubble := doc.Call("createElement", "div")
	bubble.Set("className", "bubble")
	bubble.Set("textContent", msg.B)

	wrap.Call("appendChild", meta)
	wrap.Call("appendChild", bubble)
	list.Call("appendChild", wrap)

	trimMessages(list)
	scrollToBottom(doc)
}

// appendSystem 追加一条系统提示。
func appendSystem(doc js.Value, text string) {
	list := doc.Call("getElementById", "messages")
	if !list.Truthy() {
		return
	}
	el := doc.Call("createElement", "div")
	el.Set("className", "sys")
	el.Set("textContent", text)
	list.Call("appendChild", el)

	trimMessages(list)
	scrollToBottom(doc)
}

// trimMessages 只保留最近 maxMessages 条，避免长时间停留后 DOM 无限增长。
func trimMessages(list js.Value) {
	for list.Get("childElementCount").Int() > maxMessages {
		first := list.Get("firstElementChild")
		if !first.Truthy() {
			return
		}
		list.Call("removeChild", first)
	}
}

func scrollToBottom(doc js.Value) {
	list := doc.Call("getElementById", "messages")
	if list.Truthy() {
		list.Set("scrollTop", list.Get("scrollHeight"))
	}
}

// displayName 把随机 ID 渲染成「访客 a3f2」。
//
// 用 ID 的前 4 位而不是完整 ID：完整 UUID 会把气泡标题撑得很长，
// 而 4 位在同一房间的几十人里碰撞概率可以忽略。
func displayName(id string) string {
	if id == "" {
		return "访客"
	}
	if len(id) > 4 {
		return "访客 " + id[:4]
	}
	return "访客 " + id
}

func formatTime(ms int64) string {
	if ms == 0 {
		return ""
	}
	return time.UnixMilli(ms).Format("15:04")
}

// randomID 生成一个 8 位随机十六进制 ID。
func randomID() string {
	const hex = "0123456789abcdef"
	b := make([]byte, 8)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := range b {
		b[i] = hex[r.Intn(len(hex))]
	}
	return string(b)
}

// waitForElement 轮询等待某个 DOM 元素出现，最多 5 秒。
func waitForElement(doc js.Value, id string) bool {
	for i := 0; i < 50; i++ {
		if doc.Call("getElementById", id).Truthy() {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

func setText(doc js.Value, id, text string) {
	el := doc.Call("getElementById", id)
	if el.Truthy() {
		el.Set("textContent", text)
	}
}

// setStatus 更新状态文字与颜色类。
func setStatus(doc js.Value, text, class string) {
	el := doc.Call("getElementById", "status")
	if el.Truthy() {
		el.Set("textContent", text)
		el.Set("className", class)
	}
}

func setEnabled(doc js.Value, id string, enabled bool) {
	el := doc.Call("getElementById", id)
	if el.Truthy() {
		el.Set("disabled", !enabled)
	}
}

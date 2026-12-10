//go:build js && wasm

// Package main 实现实验室应用：贪吃蛇。
//
// 这个应用的存在意义是**给模板补一个「有现实压力」的样例**：动画循环、键盘输入、
// canvas 绘制、暂停/重开、最高分持久化。比起 hello 那种一次性的 DOM 写入，
// 它更接近真实应用要处理的问题。
//
// 几个关键设计：
//
//  1. **游戏状态只在 Go 里**。JS 侧只有一个 rAF 循环调用 tick()，
//     没有 DOM 事件直接改状态，避免两边各持一份导致不同步。
//
//  2. **canvas 需要自己取色**。CSS 变量管不到 2D context 的 fillStyle，
//     因此每帧通过 currentTheme() 读主题并用 getComputedStyle 取色值——
//     这正是模板里提供 currentTheme() 的场景，纯 CSS 解决不了。
//
//  3. **速度按帧计数而不是按时间**（早期实现）。改成按时间步进是必要的：
//     否则显示器 60Hz 与 144Hz 下蛇的速度不一样。
package main

import (
	"fmt"
	"math/rand"
	"strings"
	"syscall/js"
	"time"
)

const (
	gridW = 24
	gridH = 24
	// cellPx 是逻辑格子大小；canvas 实际像素再乘 devicePixelRatio。
	cellPx = 20

	// 基础步进间隔：随得分加快，但设下限避免快到无法反应。
	baseStepMs = 150
	minStepMs  = 70

	// 每个食物增加的分数。
	scorePerFood = 10
)

type point struct{ x, y int }

type game struct {
	body  []point // body[0] 是头
	dir   point
	next  point // 缓冲下一次转向，避免一帧内连按两次导致自撞
	food  point
	score int
	best  int
	dead  bool
	pause bool
	// started 表示玩家按过方向键。
	//
	// 为什么需要它：蛇的初始方向是向右，如果开局就自动移动，从 x=12 走到
	// 右边界只有 12 步（约 1.8 秒）——玩家往往还在看界面就已经撞死了。
	// 因此开局保持静止，等第一次按键才开始计时。
	started bool

	// stepMs 当前步进间隔，随得分递减。
	stepMs    float64
	accMs     float64 // 累加经过的时间，超过 stepMs 就走一步
	lastFrame time.Time
}

var (
	g     = newGame()
	doc   js.Value
	ctx2d js.Value
)

func main() {
	doc = js.Global().Get("document")
	if !doc.Truthy() {
		select {}
	}

	canvas := doc.Call("getElementById", "board")
	if !canvas.Truthy() {
		select {}
	}

	// 按设备像素比放大，避免高分屏上画出来是糊的。
	dpr := js.Global().Get("devicePixelRatio")
	if !dpr.Truthy() || dpr.Float() <= 0 {
		dpr = js.ValueOf(1)
	}

	// 显示尺寸交给 CSS 填满画布盒：写死 480px 会让宿主给了更大空间时
	// 画布仍只有 480px，四周一片空白。棋盘是正方形，盒子也是（1:1）。
	canvas.Get("style").Set("width", "100%")
	canvas.Get("style").Set("height", "100%")

	// 绘制缓冲按**实际显示尺寸**分配，而不是写死的逻辑尺寸：
	// 只把 CSS 拉到 100% 而缓冲留在 480，浏览器会放大位图，画面发糊。
	// logical = gridW*cellPx 是绘制代码使用的坐标范围，这里把缓冲与缩放
	// 一起按「显示宽度 / logical」放大，绘制代码一行都不用改。
	logical := float64(gridW * cellPx)
	cssW := canvas.Get("clientWidth").Float()
	if cssW <= 0 {
		cssW = logical
	}
	// 缓冲区按显示像素 × dpr，缩放系数把 logical 映射到缓冲区。
	scale := (cssW / logical) * dpr.Float()
	bufPx := int(logical * scale)
	canvas.Set("width", bufPx)
	canvas.Set("height", bufPx)

	ctx2d = canvas.Call("getContext", "2d")
	if !ctx2d.Truthy() {
		select {}
	}
	// 把坐标系统一到「逻辑格」：绘制代码里用的还是 0..logical。
	ctx2d.Call("scale", scale, scale)

	doc.Call("addEventListener", "keydown", js.FuncOf(onKey))

	// 页面按钮：开始/重开、暂停。
	doc.Call("getElementById", "restart").Call("addEventListener", "click", js.FuncOf(
		func(this js.Value, args []js.Value) any {
			g = newGame()
			return nil
		}))

	doc.Call("getElementById", "pause").Call("addEventListener", "click", js.FuncOf(
		func(this js.Value, args []js.Value) any {
			if g.dead {
				return nil
			}
			g.pause = !g.pause
			updateHud()
			return nil
		}))

	g.best = loadBest()

	// 游戏主循环。
	//
	// 用 rAF 而不是 setInterval：rAF 与浏览器绘制同步，切到后台会自动暂停，
	// 不会在用户看不见的时候空转烧 CPU。
	//
	// dt 用真实帧间隔而不是固定值：不同刷新率下速度才一致。
	g.lastFrame = time.Now()
	js.Global().Call("requestAnimationFrame", js.FuncOf(loop))

	updateHud()

	// 通知宿主撤掉加载遮罩。
	js.Global().Call("postMessageToParent")

	// 调试入口：返回 JSON 字符串而不是 Go 的 map/slice。
	// Go 的 wasm 桥只能直接转换 string/bool/数字，把 map[string]any 交给
	// js.ValueOf 会 panic 并让整个运行时退出——这类错误在浏览器里表现为
	// 「Go program has already exited」，极难与游戏逻辑问题区分开。
	js.Global().Set("snakeDebug", js.FuncOf(func(this js.Value, args []js.Value) any {
		return fmt.Sprintf(
			`{"dead":%t,"pause":%t,"score":%d,"len":%d,"head":[%d,%d],"dir":[%d,%d],"food":[%d,%d],"stepMs":%.0f}`,
			g.dead, g.pause, g.score, len(g.body),
			g.body[0].x, g.body[0].y, g.dir.x, g.dir.y,
			g.food.x, g.food.y, g.stepMs)
	}))

	select {}
}

// loop 是每帧回调。
func loop(this js.Value, args []js.Value) any {
	now := time.Now()
	dt := float64(now.Sub(g.lastFrame).Milliseconds())
	g.lastFrame = now

	// 切页回来时 dt 可能是几十秒，直接累积会让蛇瞬移一大截。
	// 截断到两帧的量级，相当于「最多补两步」。
	if dt > 100 {
		dt = 100
	}

	if !g.dead && !g.pause && g.started {
		g.accMs += dt
		for g.accMs >= g.stepMs {
			g.accMs -= g.stepMs
			step()
			if g.dead {
				break
			}
		}
	}

	draw()
	js.Global().Call("requestAnimationFrame", js.FuncOf(loop))
	return nil
}

func newGame() *game {
	mid := point{gridW / 2, gridH / 2}
	game := &game{
		// 初始三节，朝右。
		body: []point{mid, {mid.x - 1, mid.y}, {mid.x - 2, mid.y}},
		dir:  point{1, 0},
		next: point{1, 0},
		stepMs: baseStepMs,
	}
	game.food = game.randomFood()
	return game
}

// randomFood 在空格子里随机放一个食物。
//
// 棋盘 24×24=576 格，蛇占几十格，随机重试几乎必然一次命中；
// 但如果蛇真的填满棋盘，重试会变成死循环，因此加了次数上限。
func (gm *game) randomFood() point {
	occupied := make(map[point]bool, len(gm.body))
	for _, p := range gm.body {
		occupied[p] = true
	}
	for i := 0; i < 1000; i++ {
		p := point{rand.Intn(gridW), rand.Intn(gridH)}
		if !occupied[p] {
			return p
		}
	}
	// 棋盘几乎填满：找第一个空格。
	for y := 0; y < gridH; y++ {
		for x := 0; x < gridW; x++ {
			p := point{x, y}
			if !occupied[p] {
				return p
			}
		}
	}
	return point{-1, -1} // 没有空格了，胜利状态
}

// step 推进一步。
func step() {
	// 应用缓冲的方向。反向输入被忽略：直接掉头等于自杀，
	// 而玩家按得快时很容易误触。
	g.dir = g.next

	head := point{g.body[0].x + g.dir.x, g.body[0].y + g.dir.y}

	// 撞墙。这里选择「撞墙即死」而不是穿墙——
	// 穿墙会让游戏变成单纯的追食物，缺少空间压力。
	if head.x < 0 || head.y < 0 || head.x >= gridW || head.y >= gridH {
		g.dead = true
		saveBestIfNeeded(g.score)
		return
	}

	// 撞自己。注意：尾巴这一格下一步会移走，所以撞尾巴不算死。
	// 简化处理为「除最后一节外都算」，对体验影响极小，代码少一截。
	for i := 0; i < len(g.body)-1; i++ {
		if g.body[i] == head {
			g.dead = true
			saveBestIfNeeded(g.score)
			return
		}
	}

	g.body = append([]point{head}, g.body...)

	if head == g.food {
		g.score += scorePerFood
		if g.score > g.best {
			g.best = g.score
			saveBest(g.best)
		}
		// 每吃一个加快一点，但有下限。
		g.stepMs -= 4
		if g.stepMs < minStepMs {
			g.stepMs = minStepMs
		}
		g.food = g.randomFood()
		updateHud()
	} else {
		// 没吃到就砍掉尾巴，保持长度不变。
		g.body = g.body[:len(g.body)-1]
	}
}

// draw 重绘整帧。
//
// 每帧全量重绘而不是做增量：24×24 的棋盘最多 576 个矩形，
// 这点开销远小于维护增量状态带来的复杂度。
func draw() {
	if !ctx2d.Truthy() {
		return
	}

	colors := readThemeColors()

	w := float64(gridW * cellPx)
	h := float64(gridH * cellPx)

	ctx2d.Set("fillStyle", colors.bg)
	ctx2d.Call("fillRect", 0, 0, w, h)

	// 网格：极淡，只用来帮玩家判断距离。
	ctx2d.Set("fillStyle", colors.grid)
	for y := 0; y < gridH; y++ {
		for x := 0; x < gridW; x++ {
			if (x+y)%2 == 0 {
				continue
			}
			ctx2d.Call("fillRect",
				float64(x*cellPx), float64(y*cellPx),
				float64(cellPx), float64(cellPx))
		}
	}

	// 食物
	if g.food.x >= 0 {
		ctx2d.Set("fillStyle", colors.food)
		drawCell(g.food, 3)
	}

	// 蛇：头用强调色，身体渐次变淡，方便一眼看出朝向。
	for i, p := range g.body {
		if i == 0 {
			ctx2d.Set("fillStyle", colors.head)
			drawCell(p, 1)
		} else {
			ctx2d.Set("fillStyle", colors.body)
			drawCell(p, 2)
		}
	}

	if g.dead || g.pause || !g.started {
		// 半透明遮罩 + 文字提示
		ctx2d.Set("fillStyle", colors.overlay)
		ctx2d.Call("fillRect", 0, 0, w, h)

		ctx2d.Set("fillStyle", colors.head)
		ctx2d.Set("font", "600 20px ui-monospace, monospace")
		ctx2d.Set("textAlign", "center")
		ctx2d.Set("textBaseline", "middle")

		text := "游戏结束"
		sub := "按空格重新开始"
		switch {
		case g.dead:
			// 保持默认文案
		case g.pause:
			text = "已暂停"
			sub = "按空格继续"
		case !g.started:
			text = "准备开始"
			sub = "按方向键或 WASD 启动"
		}
		ctx2d.Call("fillText", text, w/2, h/2-14)
		ctx2d.Set("font", "12px ui-monospace, monospace")
		ctx2d.Set("fillStyle", colors.dim)
		ctx2d.Call("fillText", sub, w/2, h/2+12)
	}
}

// drawCell 画一个格子，inset 是内缩像素，让方块之间留缝。
func drawCell(p point, inset int) {
	ctx2d.Call("fillRect",
		float64(p.x*cellPx+inset),
		float64(p.y*cellPx+inset),
		float64(cellPx-inset*2),
		float64(cellPx-inset*2))
}

// themeColors 是从 CSS 变量里取出来的实际色值。
type themeColors struct {
	bg      string
	grid    string
	head    string
	body    string
	food    string
	overlay string
	dim     string
}

// readThemeColors 读取当前主题的配色。
//
// 为什么必须在 Go 里读：canvas 的 fillStyle 不认 CSS 变量，
// 只能拿到具体色值。这也是模板提供 currentTheme() 的意义所在——
// 纯 CSS 能解决的场景不要走这条路，canvas 这类才需要。
//
// 每帧都读一次 getComputedStyle 是有意的：主题切换时会立刻反映到画面上，
// 而这个调用在 60fps 下的开销可以忽略（浏览器会缓存样式计算）。
//
// 透明度是这里的关键：棋盘本身也要半透明，否则一整块实色会把宿主透出来的
// 壁纸完全盖住——应用看起来像贴了一张不搭调的白纸。用与 .lab-panel 同量级的
// alpha（深色 0.42 / 浅色 0.5），既能压住网格保证可读，又不遮背景。
func readThemeColors() themeColors {
	cs := js.Global().Call("getComputedStyle", doc.Get("documentElement"))
	get := func(name string) string {
		return strings.TrimSpace(cs.Call("getPropertyValue", name).String())
	}

	accent := get("--lab-accent")
	green := get("--lab-green")
	dim := get("--lab-text-dim")

	isLight := doc.Get("documentElement").Get("classList").Call("contains", "light").Bool()

	if isLight {
		return themeColors{
			// 浅色：白色系半透明，壁纸的亮部不会被压灰
			bg:   "rgba(255, 255, 255, 0.42)",
			grid: "rgba(0, 140, 170, 0.06)",
			head: accent,
			body: "rgba(0, 140, 170, 0.50)",
			food: green,
			// 遮罩比棋盘底色只深一点点：两层半透明叠加后仍要能看见壁纸，
			// 否则整个应用会变成一块不透明白板（实测过）。
			overlay: "rgba(255, 255, 255, 0.55)",
			dim:     dim,
		}
	}
	return themeColors{
		// 深色：深蓝半透明，比实色柔和，壁纸能隐约透出
		bg:      "rgba(10, 14, 26, 0.34)",
		grid:    "rgba(0, 212, 255, 0.05)",
		head:    accent,
		body:    "rgba(0, 212, 255, 0.42)",
		food:    green,
		overlay: "rgba(10, 14, 26, 0.55)",
		dim:     dim,
	}
}

// onKey 处理方向键与空格。
func onKey(this js.Value, args []js.Value) any {
	if len(args) == 0 {
		return nil
	}
	key := args[0].Get("key").String()

	// 方向键与 WASD 都支持：习惯不同的人都有。
	// 关键约束是**不能反向**：直接掉头会让蛇立刻撞到自己。
	tryDir := func(dx, dy int) {
		// 与「上一次实际生效的方向」比较，而不是缓冲中的 next：
		// 否则同一帧内连按 上→右 会被判定为合法而直接自撞。
		if g.dir.x == -dx && g.dir.y == -dy {
			return
		}
		g.next = point{dx, dy}
	}

	switch key {
	case "ArrowUp", "w", "W":
		tryDir(0, -1)
	case "ArrowDown", "s", "S":
		tryDir(0, 1)
	case "ArrowLeft", "a", "A":
		tryDir(-1, 0)
	case "ArrowRight", "d", "D":
		tryDir(1, 0)
	case " ":
		if g.dead {
			g = newGame()
		} else {
			g.pause = !g.pause
		}
		updateHud()
		args[0].Call("preventDefault")
		return nil
	default:
		return nil
	}

	// 第一次方向键同时充当「开始」。
	// 若按的是与当前方向相反的键，tryDir 会忽略它，这里也不该把游戏启动起来——
	// 否则玩家按「左」想让蛇向左，结果只是把游戏启动了，蛇还往右跑。
	if !g.started && !g.dead {
		g.started = true
		updateHud()
	}

	// 阻止方向键与空格滚动页面：应用在 iframe 里，滚动父页会很突兀。
	args[0].Call("preventDefault")
	return nil
}

// updateHud 更新分数与最高分显示。
func updateHud() {
	set := func(id, text string) {
		el := doc.Call("getElementById", id)
		if el.Truthy() {
			el.Set("textContent", text)
		}
	}
	set("score", itoa(g.score))
	set("best", itoa(g.best))

	status := "进行中"
	switch {
	case g.dead:
		status = "已结束"
	case g.pause:
		status = "已暂停"
	case !g.started:
		status = "等待开始"
	}
	set("state", status)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	// 分数不会是负数，简单转换即可。
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// ---- 最高分持久化 ----
//
// 存在 localStorage 里：这是纯客户端状态，没有理由为它开后端接口。
//
// 注意 iframe 是同源的（allow-same-origin），因此读写的是站点自己的
// localStorage。键名带应用前缀，避免与站点的键撞车。
const bestKey = "borealis.lab.snake.best"

func loadBest() int {
	ls := js.Global().Get("localStorage")
	if !ls.Truthy() {
		return 0
	}
	v := ls.Call("getItem", bestKey)
	if !v.Truthy() {
		return 0
	}
	n, err := parseInt(v.String())
	if err != nil {
		return 0
	}
	return n
}

func saveBest(n int) {
	ls := js.Global().Get("localStorage")
	if !ls.Truthy() {
		return
	}
	ls.Call("setItem", bestKey, itoa(n))
}

func saveBestIfNeeded(score int) {
	if score > g.best {
		g.best = score
		saveBest(score)
	}
	updateHud()
}

// parseInt 解析十进制非负整数。
func parseInt(s string) (int, error) {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, errInvalid
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}

var errInvalid = &parseError{}

type parseError struct{}

func (e *parseError) Error() string { return "invalid integer" }

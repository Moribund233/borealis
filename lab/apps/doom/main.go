//go:build js && wasm

// Package main 是一个 Wolfenstein 风格的伪 3D 光线投射（raycasting）游戏。
//
// 它和贪吃蛇的区别不只是「多一个维度」：这里每一列像素都要做一次 DDA 射线
// 求交、采样纹理、做距离雾化和 z-buffer 遮挡。这是真正让 Go wasm 有价值的
// 场景——逐像素循环在 JS 里也能写，但 Go 的紧凑数值循环在 wasm 里
// 更容易保持可读和可维护。
//
// 渲染管线：
//   1. 用 DDA 为每一列求最近墙面距离，画出带纹理的垂直墙条
//   2. 用相机逆矩阵把敌人投影成屏幕空间精灵，与 z-buffer 比较后绘制
//   3. 通过 ImageData 一次性把像素推到 canvas，再叠加 HUD
//
// 透明度同样保留：地板与天空不写入像素（alpha=0），壁纸从后面透出来。
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"syscall/js"
	"time"
)

// ---- 渲染常量 ----
const (
	// 内部渲染分辨率。320×200 是经典分辨率，逐像素循环才不会拖慢帧率。
	RW = 320
	RH = 200

	// 视野平面长度：0.66 对应约 66° FOV（tan(33°)≈0.65）。
	planeLen = 0.66

	moveSpeed = 3.0
	rotSpeed  = 2.4

	// 射击：需要命中的角度余弦阈值与最大距离。
	shootCos   = 0.965 // cos(15°)
	shootRange = 13.0
	shootDmg   = 40
)

// ---- 世界地图 ----
// 用矩形构造而不是手数字符串，避免列数写错导致地图出现洞。
const (
	MW = 24
	MH = 24
)

var world [MH][MW]int

func rect(x0, y0, x1, y1, t int) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if x >= 0 && x < MW && y >= 0 && y < MH {
				world[y][x] = t
			}
		}
	}
}

func buildWorld() {
	// 全部清空后重建，保证函数可重复调用。
	world = [MH][MW]int{}

	// 外墙
	rect(0, 0, MW-1, 0, 1)
	rect(0, MH-1, MW-1, MH-1, 1)
	rect(0, 0, 0, MH-1, 1)
	rect(MW-1, 0, MW-1, MH-1, 1)

	// 内部墙体刻意稀疏：每一堵都是"隔断"而非"围墙"，
	// 两端都留出至少 2 格通道。这样任何区域都连通，
	// 玩家和敌人都能自由移动——之前那版把出生点围死了，
	// 六个敌人全被墙挡住，一个都看不见（实测 spritePixels 恒为 0）。

	// 上半区的横向隔断（留左右通道）
	rect(5, 5, 17, 5, 2)
	// 上半区的纵向隔断（留上下通道）
	rect(11, 1, 11, 3, 3)
	rect(11, 7, 11, 9, 3)

	// 下半区的横向隔断（在中间断开）
	rect(3, 17, 9, 17, 3)
	rect(14, 17, 20, 17, 3)

	// 下半区的纵向隔断
	rect(7, 18, 7, 21, 4)
	rect(16, 12, 16, 15, 4)

	// 中央大厅的四根柱子（2×2，彼此远离）
	rect(6, 10, 7, 11, 1)
	rect(16, 9, 17, 10, 1)
	rect(11, 13, 12, 14, 1)

	// 几块装饰性的短墙
	rect(3, 12, 4, 12, 2)
	rect(19, 6, 20, 6, 2)
}

// ---- 游戏状态 ----
type enemy struct {
	x, y   float64
	hp     int
	alive  bool
	flash  int     // 受击闪白帧数
	attack int     // 攻击冷却帧数
	phase  float64 // 动画相位，用于上下浮动
}

// spriteVis 是投影到屏幕空间的敌人，用于深度排序。
type spriteVis struct {
	idx     int
	dist    float64
	screenX int
	spriteH int
}

type game struct {
	x, y float64 // 玩家位置
	dirX, dirY float64
	planeX, planeY float64

	health int
	ammo   int
	kills  int
	total  int

	dead  bool
	win   bool
	muzzle int // 枪口火焰剩余帧
	frame  int
	// grace 是开局保护帧数：给玩家时间看清界面、找到敌人。
	grace int

	enemies []enemy

	// 调试计数：上一帧画了多少精灵像素、投影了几个精灵。
	spritePixels int
	spriteCount  int
}

var g *game

func newGame() *game {
	buildWorld()

	// 玩家出生在中央开阔大厅，朝东。
	gm := &game{
		x: 12.5, y: 11.0,
		dirX: 1, dirY: 0,
		planeX: 0, planeY: planeLen,
		health: 100,
		ammo:   26,
		grace:  90, // 约 1.5 秒（60fps）
	}
	// 敌人分布在各个方向，部分在视野内、部分在拐角后，
	// 让玩家一开始就能看到威胁，同时保留探索空间。
	// 敌人尽量远离出生点，且分散在各处：
	// 开局不应该有多个敌人同时贴身。远处的敌人会在玩家靠近后才激活。
	spawns := [][2]float64{
		{20.5, 11.0}, // 正东
		{15.5, 3.5},  // 东北角
		{4.5, 8.5},   // 西北角
		{14.5, 20.5}, // 东南角
		{4.5, 15.5},  // 西南角
		{21.5, 20.5}, // 远东南
	}
	for _, s := range spawns {
		// 若恰好落在墙里（地图改动时可能发生），往外找一格空地。
		x, y := s[0], s[1]
		if world[int(y)][int(x)] != 0 {
			x, y = findOpen(x, y)
		}
		gm.enemies = append(gm.enemies, enemy{x: x, y: y, hp: 80, alive: true})
	}
	gm.total = len(gm.enemies)
	return gm
}

func findOpen(x, y float64) (float64, float64) {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			nx, ny := int(x)+dx, int(y)+dy
			if nx > 0 && ny > 0 && nx < MW-1 && ny < MH-1 && world[ny][nx] == 0 {
				return float64(nx) + 0.5, float64(ny) + 0.5
			}
		}
	}
	return x, y
}

// ---- 输入 ----
var keys = map[string]bool{}
var (
	doc       js.Value
	rafCB     js.Func
	keyDownCB js.Func
	keyUpCB   js.Func
	clickCB   js.Func
)

func bindInput() {
	keyDownCB = js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		k := strings.ToLower(args[0].Get("key").String())
		keys[k] = true

		if k == " " || strings.HasPrefix(k, "arrow") {
			args[0].Call("preventDefault")
		}
		if k == " " {
			shoot()
		}
		if k == "r" && (g.dead || g.win) {
			g = newGame()
			updateHUD()
		}
		return nil
	})
	keyUpCB = js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		keys[strings.ToLower(args[0].Get("key").String())] = false
		return nil
	})
	clickCB = js.FuncOf(func(this js.Value, args []js.Value) any {
		shoot()
		return nil
	})

	doc.Call("addEventListener", "keydown", keyDownCB)
	doc.Call("addEventListener", "keyup", keyUpCB)
	doc.Call("getElementById", "view").Call("addEventListener", "click", clickCB)
}

func shoot() {
	if g.dead || g.win {
		return
	}
	if g.ammo <= 0 {
		return
	}
	g.ammo--
	g.muzzle = 5

	// 找正前方最近、且有视线的敌人。
	bestDist := shootRange
	var target *enemy
	for i := range g.enemies {
		e := &g.enemies[i]
		if !e.alive {
			continue
		}
		dx, dy := e.x-g.x, e.y-g.y
		dist := math.Hypot(dx, dy)
		if dist > shootRange || dist < 0.001 {
			continue
		}
		// 与朝向的夹角余弦
		dot := (dx*g.dirX + dy*g.dirY) / dist
		if dot < shootCos {
			continue
		}
		if !clearLine(g.x, g.y, e.x, e.y) {
			continue
		}
		if dist < bestDist {
			bestDist = dist
			target = e
		}
	}

	if target != nil {
		target.hp -= shootDmg
		target.flash = 4
		if target.hp <= 0 {
			target.alive = false
			g.kills++
			if g.kills >= g.total {
				g.win = true
			}
		}
	}
	updateHUD()
}

// hitsEnemy 判断某个位置是否与活着的敌人重叠。
// 半径 0.45 略小于敌人半宽，留出一点贴身空间但不允许穿过。
func hitsEnemy(x, y float64) bool {
	for _, e := range g.enemies {
		if !e.alive {
			continue
		}
		if math.Hypot(x-e.x, y-e.y) < 0.45 {
			return true
		}
	}
	return false
}

// clearLine 沿射线步进检查有没有墙挡住。
func clearLine(x0, y0, x1, y1 float64) bool {
	steps := int(math.Hypot(x1-x0, y1-y0) * 8)
	if steps < 1 {
		return true
	}
	for i := 1; i < steps; i++ {
		t := float64(i) / float64(steps)
		x, y := x0+(x1-x0)*t, y0+(y1-y0)*t
		if world[int(y)][int(x)] != 0 {
			return false
		}
	}
	return true
}

// ---- 逐帧更新 ----
func update(dt float64) {
	if g.dead || g.win {
		return
	}
	g.frame++
	if g.grace > 0 {
		g.grace--
	}

	// 移动：W/S 前后，A/D 平移，左右方向键转身。
	var forward, strafe, turn float64
	if keys["w"] || keys["arrowup"] {
		forward += 1
	}
	if keys["s"] || keys["arrowdown"] {
		forward -= 1
	}
	if keys["a"] {
		strafe -= 1
	}
	if keys["d"] {
		strafe += 1
	}
	if keys["arrowleft"] {
		turn -= 1
	}
	if keys["arrowright"] {
		turn += 1
	}
	// Q/E 也是转身，方便不习惯方向键的玩家。
	if keys["q"] {
		turn -= 1
	}
	if keys["e"] {
		turn += 1
	}

	if turn != 0 {
		rotate(g, turn*rotSpeed*dt)
	}

	step := moveSpeed * dt
	if keys["shift"] {
		step *= 1.6
	}

	// plane 向量本身就是「相机右方向 × tan(FOV/2)」，归一化后即为右方向。
	// 平移直接沿 plane 走即可，不需要再除以 planeLen。
	nx := g.x + (g.dirX*forward+g.planeX*strafe)*step
	ny := g.y + (g.dirY*forward+g.planeY*strafe)*step

	// 分轴碰撞：允许沿墙滑动，比直接拒绝整个移动自然。
	// 同时检查敌人：不能穿过敌人，否则精灵会贴到眼前放大成一片色块，
	// 既不好看也让「近战攻击」失去意义。
	if world[int(g.y)][int(nx)] == 0 && !hitsEnemy(nx, g.y) {
		g.x = nx
	}
	if world[int(ny)][int(g.x)] == 0 && !hitsEnemy(g.x, ny) {
		g.y = ny
	}

	if g.muzzle > 0 {
		g.muzzle--
	}

	// 敌人 AI：在感知范围内追玩家，靠近则攻击。
	for i := range g.enemies {
		e := &g.enemies[i]
		if !e.alive {
			continue
		}
		if e.flash > 0 {
			e.flash--
		}
		if e.attack > 0 {
			e.attack--
		}

		dx, dy := g.x-e.x, g.y-e.y
		dist := math.Hypot(dx, dy)
		// 感知范围 6：敌人不会隔着半个地图发现玩家，
		// 否则开局所有敌人一起冲过来，玩家来不及反应。
		if dist > 5 || dist < 0.001 {
			continue
		}

		// 只有看得见玩家时才追：隔着墙追会让敌人卡在墙里抖动。
		if !clearLine(e.x, e.y, g.x, g.y) {
			continue
		}

		if dist > 0.9 {
			// 敌人移动速度降到 0.45：玩家有足够时间瞄准与后退。
			spd := 0.45 * dt
			nxe := e.x + dx/dist*spd
			nye := e.y + dy/dist*spd
			if world[int(e.y)][int(nxe)] == 0 {
				e.x = nxe
			}
			if world[int(nye)][int(e.x)] == 0 {
				e.y = nye
			}
		} else if e.attack == 0 && g.grace == 0 && g.frame%2 == 0 {
			// 攻击间隔 45 帧，且开局保护期内不造成伤害；
			// g.frame%2 再加一层节流：多个敌人贴身时不会在同一帧把玩家秒掉。
			g.health -= 6
			e.attack = 50
			if g.health <= 0 {
				g.health = 0
				g.dead = true
			}
		}

		e.phase += dt * 6
	}

	updateHUD()
}

func rotate(gm *game, a float64) {
	c, s := math.Cos(a), math.Sin(a)
	dx, dy := gm.dirX, gm.dirY
	gm.dirX = dx*c - dy*s
	gm.dirY = dx*s + dy*c
	px, py := gm.planeX, gm.planeY
	gm.planeX = px*c - py*s
	gm.planeY = px*s + py*c
}

// ---- 渲染 ----
var (
	ctx2d   js.Value
	imgData js.Value
	pixels  []byte
	zbuffer [RW]float64
)

func setPixel(x, y int, r, g, b, a int) {
	if x < 0 || x >= RW || y < 0 || y >= RH {
		return
	}
	i := (y*RW + x) * 4
	pixels[i] = byte(r)
	pixels[i+1] = byte(g)
	pixels[i+2] = byte(b)
	pixels[i+3] = byte(a)
}

// wallColor 是 64×64 的程序化纹理，不需要外部资源。
func wallColor(tex, tx, ty int) (int, int, int) {
	tx &= 63
	ty &= 63
	switch tex {
	case 1: // 砖墙
		row := ty / 8
		off := 0
		if row%2 == 1 {
			off = 8
		}
		if (tx+off)%16 < 2 || ty%8 < 2 {
			return 70, 34, 30
		}
		v := ((tx*7 + ty*13) % 17) - 8
		return 150 + v, 72 + v/2, 52 + v/2
	case 2: // 蓝灰石墙
		if tx%16 < 2 || ty%16 < 2 {
			return 40, 58, 82
		}
		v := ((tx*11 + ty*5) % 21) - 10
		return 88 + v, 110 + v, 140 + v
	case 3: // 绿色金属板
		if ty%8 < 2 {
			return 30, 70, 58
		}
		v := ((tx*3 + ty*17) % 13) - 6
		return 52 + v, 120 + v, 92 + v
	case 4: // 金色门
		if tx%16 < 2 || ty%32 < 2 {
			return 110, 74, 20
		}
		v := ((tx*5 + ty*7) % 19) - 9
		return 170 + v, 130 + v, 44 + v/2
	}
	return 120, 120, 120
}

// spriteColor 是敌人精灵：红棕色身体、发光眼睛、两只角。
// alpha=0 的部分透明，让背景与壁纸能透出来。
func spriteColor(tx, ty int) (r, g, b, a int) {
	if tx < 0 || tx >= 32 || ty < 0 || ty >= 32 {
		return 0, 0, 0, 0
	}
	// 角
	if ty < 10 && ((tx > 4 && tx < 9) || (tx > 22 && tx < 27)) {
		return 210, 200, 175, 255
	}
	// 身体椭圆
	dx := float64(tx-16) / 10
	dy := float64(ty-19) / 12
	if dx*dx+dy*dy <= 1 {
		// 眼睛
		if ty >= 12 && ty <= 16 && ((tx >= 10 && tx <= 13) || (tx >= 19 && tx <= 22)) {
			return 255, 220, 60, 255
		}
		// 嘴
		if ty >= 23 && ty <= 26 && tx >= 12 && tx <= 19 && (tx+ty)%3 == 0 {
			return 40, 12, 12, 255
		}
		v := ((tx*13 + ty*7) % 15) - 7
		return 150 + v, 48 + v/2, 36 + v/2, 255
	}
	return 0, 0, 0, 0
}

func render() {
	// 清空像素：alpha=0 让壁纸透出来。
	for i := range pixels {
		pixels[i] = 0
	}

	// 地板与 ceiling：极淡的主题色带，保留透明感。
	// 上限 alpha 60/255 —— 再高就会变成一块实心色板。
	for y := 0; y < RH; y++ {
		var a int
		var r, g, b int
		if y < RH/2 {
			// 天空：暗蓝
			a = 44
			r, g, b = 12, 22, 44
		} else {
			// 地面：深灰绿
			a = 60
			r, g, b = 18, 26, 30
		}
		for x := 0; x < RW; x++ {
			setPixel(x, y, r, g, b, a)
		}
	}

	// 墙面：每列一条 DDA 射线。
	for x := 0; x < RW; x++ {
		cameraX := 2*float64(x)/float64(RW) - 1
		rayX := g.dirX + g.planeX*cameraX
		rayY := g.dirY + g.planeY*cameraX

		mapX, mapY := int(g.x), int(g.y)
		deltaX := math.Abs(1 / rayX)
		deltaY := math.Abs(1 / rayY)

		var stepX, stepY int
		var sideDistX, sideDistY float64
		if rayX < 0 {
			stepX = -1
			sideDistX = (g.x - float64(mapX)) * deltaX
		} else {
			stepX = 1
			sideDistX = (float64(mapX) + 1 - g.x) * deltaX
		}
		if rayY < 0 {
			stepY = -1
			sideDistY = (g.y - float64(mapY)) * deltaY
		} else {
			stepY = 1
			sideDistY = (float64(mapY) + 1 - g.y) * deltaY
		}

		hit := 0
		side := 0
		for hit == 0 {
			if sideDistX < sideDistY {
				sideDistX += deltaX
				mapX += stepX
				side = 0
			} else {
				sideDistY += deltaY
				mapY += stepY
				side = 1
			}
			if mapX < 0 || mapY < 0 || mapX >= MW || mapY >= MH {
				hit = 1
				break
			}
			hit = world[mapY][mapX]
		}

		// 垂直于相机平面的距离，避免鱼眼畸变。
		var perp float64
		if side == 0 {
			perp = sideDistX - deltaX
		} else {
			perp = sideDistY - deltaY
		}
		if perp < 0.05 {
			perp = 0.05
		}
		zbuffer[x] = perp

		lineH := int(float64(RH) / perp)
		start := -lineH/2 + RH/2
		end := lineH/2 + RH/2

		// 纹理横坐标
		var wallX float64
		if side == 0 {
			wallX = g.y + perp*rayY
		} else {
			wallX = g.x + perp*rayX
		}
		wallX -= math.Floor(wallX)
		texX := int(wallX * 64)
		if (side == 0 && rayX > 0) || (side == 1 && rayY < 0) {
			texX = 63 - texX
		}

		// 距离雾化：越远越暗，但保留不透明度。
		fog := 1 / (1 + perp*0.13)
		if fog < 0.22 {
			fog = 0.22
		}
		if side == 1 {
			fog *= 0.78 // 侧面稍暗，增加立体感
		}

		step := 64.0 / float64(lineH)
		texPos := (float64(maxInt(start, 0)) - RH/2 + float64(lineH)/2) * step
		for y := maxInt(start, 0); y <= minInt(end, RH-1); y++ {
			texY := int(texPos) & 63
			texPos += step
			r, gg, b := wallColor(hit, texX, texY)
			setPixel(x, y,
				int(float64(r)*fog), int(float64(gg)*fog), int(float64(b)*fog), 255)
		}
	}

	// 敌人精灵：按距离从远到近画，近处自然覆盖远处。
	var list []spriteVis
	for i := range g.enemies {
		e := &g.enemies[i]
		if !e.alive {
			continue
		}
		sx, sy := e.x-g.x, e.y-g.y
		invDet := 1.0 / (g.planeX*g.dirY - g.dirX*g.planeY)
		transformX := invDet * (g.dirY*sx - g.dirX*sy)
		transformY := invDet * (-g.planeY*sx + g.planeX*sy)
		if transformY <= 0.2 {
			continue
		}
		screenX := int((float64(RW) / 2) * (1 + transformX/transformY))
		h := int(math.Abs(float64(RH) / transformY))
		// 贴脸时限制精灵高度：没有碰撞体积的敌人靠太近会填满整个画面，
		// 变成一块看不出形状的色板。限制后最多占屏幕高的 3/4。
		if h > RH*3/4 {
			h = RH * 3 / 4
		}
		list = append(list, spriteVis{
			idx: i, dist: transformY, screenX: screenX, spriteH: h,
		})
	}
	// 简单插入排序（敌人只有几个，不值得 sort.Slice 的反射开销）。
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j].dist > list[j-1].dist; j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}

	g.spriteCount = len(list)
	g.spritePixels = 0

	for _, v := range list {
		e := &g.enemies[v.idx]
		// 精灵高度按距离缩放；动画相位让它轻微上下浮动。
		// 上下浮动幅度按精灵高度取 4%，比固定像素更自然。
		floatY := int(math.Sin(e.phase) * float64(v.spriteH) * 0.04)
		drawStartY := -v.spriteH/2 + RH/2 + floatY
		drawEndY := v.spriteH/2 + RH/2 + floatY
		// 精灵宽度：按 32:32 的比例，用高度即可。
		drawStartX := v.screenX - v.spriteH/2
		drawEndX := v.screenX + v.spriteH/2

		for stripe := maxInt(drawStartX, 0); stripe < minInt(drawEndX, RW); stripe++ {
			// 深度测试：精灵比该列墙面远就被遮挡。
			if v.dist >= zbuffer[stripe] {
				continue
			}
			texX := int((float64(stripe-drawStartX) / float64(drawEndX-drawStartX)) * 32)
			for y := maxInt(drawStartY, 0); y < minInt(drawEndY, RH); y++ {
				texY := int((float64(y-drawStartY) / float64(drawEndY-drawStartY)) * 32)
				r, gg, b, a := spriteColor(texX, texY)
				if a == 0 {
					continue
				}
				fog := 1 / (1 + v.dist*0.10)
				if fog < 0.3 {
					fog = 0.3
				}
				if e.flash > 0 {
					r, gg, b = 255, 220, 220
				}
				setPixel(stripe, y,
					int(float64(r)*fog), int(float64(gg)*fog), int(float64(b)*fog), 255)
				g.spritePixels++
			}
		}
	}

	// 把 Go 侧的字节缓冲一次性推到 JS 的 Uint8ClampedArray。
	js.CopyBytesToJS(imgData.Get("data"), pixels)
	ctx2d.Call("putImageData", imgData, 0, 0)

	// 叠加准星与枪口火焰。这两层用 canvas 绘制而不是像素缓冲：
	// 它们不该被雾化，也不该写进 z-buffer。
	if g.muzzle > 0 {
		ctx2d.Set("fillStyle", "rgba(255,210,80,0.55)")
		ctx2d.Call("fillRect", RW/2-6, RH/2-6, 12, 12)
	}
	ctx2d.Set("fillStyle", "rgba(120,255,190,0.9)")
	ctx2d.Call("fillRect", RW/2-1, RH/2-1, 2, 2)

	// 状态大字：结束或胜利。
	if g.dead || g.win {
		ctx2d.Set("fillStyle", "rgba(6,10,20,0.72)")
		ctx2d.Call("fillRect", 0, RH/2-30, RW, 60)
		ctx2d.Set("fillStyle", "#ff5370")
		ctx2d.Set("font", "600 20px ui-monospace, monospace")
		ctx2d.Set("textAlign", "center")
		if g.dead {
			ctx2d.Call("fillText", "YOU DIED", RW/2, RH/2-2)
		} else {
			ctx2d.Set("fillStyle", "#05ffa1")
			ctx2d.Call("fillText", "YOU WIN", RW/2, RH/2-2)
		}
		ctx2d.Set("fillStyle", "#c8d3e8")
		ctx2d.Set("font", "11px ui-monospace, monospace")
		ctx2d.Call("fillText", "press R to restart", RW/2, RH/2+16)
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ---- HUD ----
func updateHUD() {
	set := func(id, text string) {
		el := doc.Call("getElementById", id)
		if el.Truthy() {
			el.Set("textContent", text)
		}
	}
	set("hp", strconv.Itoa(g.health))
	set("ammo", strconv.Itoa(g.ammo))
	set("kills", fmt.Sprintf("%d/%d", g.kills, g.total))
}

// ---- 启动 ----
func main() {
	doc = js.Global().Get("document")
	if !doc.Truthy() {
		select {}
	}
	canvas := doc.Call("getElementById", "view")
	if !canvas.Truthy() {
		select {}
	}

	ctx2d = canvas.Call("getContext", "2d")
	if !ctx2d.Truthy() {
		select {}
	}
	// 关闭平滑，保持像素风。
	ctx2d.Set("imageSmoothingEnabled", false)

	imgData = ctx2d.Call("createImageData", RW, RH)
	pixels = make([]byte, RW*RH*4)

	g = newGame()
	bindInput()
	updateHUD()

	// 调试接口：返回 JSON 字符串。
	// 注意不能返回 Go 的 map/slice —— syscall/js 无法转换，会 panic
	// 并让整个 wasm 运行时退出（表现为 "Go program has already exited"）。
	js.Global().Set("doomDebug", js.FuncOf(func(this js.Value, args []js.Value) any {
		return fmt.Sprintf(
			`{"x":%.2f,"y":%.2f,"hp":%d,"ammo":%d,"kills":%d,"dead":%t,"win":%t,"enemies":%d,"sprites":%d,"spritePixels":%d}`,
			g.x, g.y, g.health, g.ammo, g.kills, g.dead, g.win, aliveCount(),
			g.spriteCount, g.spritePixels)
	}))

	// 通知宿主撤掉加载遮罩。
	js.Global().Call("postMessageToParent")

	last := time.Now()
	rafCB = js.FuncOf(func(this js.Value, args []js.Value) any {
		now := time.Now()
		dt := now.Sub(last).Seconds()
		last = now
		if dt > 0.1 {
			dt = 0.1
		}
		update(dt)
		render()
		js.Global().Call("requestAnimationFrame", rafCB)
		return nil
	})
	js.Global().Call("requestAnimationFrame", rafCB)

	select {}
}

func aliveCount() int {
	n := 0
	for _, e := range g.enemies {
		if e.alive {
			n++
		}
	}
	return n
}

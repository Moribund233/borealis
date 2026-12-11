# Lab — 实验室应用

每个 Go WebAssembly 应用一个目录，放在 `apps/<name>/`。构建、打包、新建都通过
`cmd/labtool` 完成，它同时也是容器里用的那份代码，所以本机与 CI 的行为一致。

```
lab/
├── _template/          新应用的模板（下划线开头，不会被当成应用）
│   ├── main.go.tmpl
│   └── index.html.tmpl
├── apps/
│   ├── astro/          天体物理模拟：史瓦西/Kerr 黑洞 + 中子星（WebGL 零测地线积分）
│   ├── chat/           匿名实时聊天室
│   ├── doom/           伪 3D 光线投射射击
│   ├── hello/          最小示例，用来验证整条链路
│   └── snake/          贪吃蛇（canvas）
├── cmd/labtool/        唯一的构建入口
└── go.mod
```

## 快速开始

```bash
cd lab

go run ./cmd/labtool new my-app      # 1. 从模板创建
go run ./cmd/labtool build my-app    # 2. 构建
go run ./cmd/labtool package my-app  # 3.（可选）打成可上传的 zip
go run ./cmd/labtool list            # 查看状态
```

在容器里构建（宿主机不需要装 Go）：

```bash
docker compose --profile build build lab-builder
docker compose --profile build run --rm lab-builder          # 全部应用
docker compose --profile build run --rm lab-builder chat     # 单个应用
```

## 容器规范与职责边界

lab 页有三层容器。**缩放只发生在宿主，应用只负责铺满**.

| 层 | 归属 | 职责 |
|---|---|---|
| 第一层：路由页内容区 | 宿主 | `PageTransition` → 页面根节点 → `LabViewport` 的一条 `flex-1 min-h-0` 高度链，随视口伸缩 |
| 第二层：播放器 `#lab-player` | 宿主 | 带边框的固定区域（等同「视频播放器」）。两种视图模式下**边框恒定** |
| iframe | 宿主 | **始终铺满播放器**，两种模式尺寸一致 |
| 画面 `#stage` | 应用 | 按宿主注入的 `--fit-w/--fit-h` 摆好并居中 |
| 面板 `#panel` | **应用** | 浮在播放器右上角，不随视图模式改变位置 |

**第二层在 normal / fill 两种模式下是同一块、同一尺寸的区域。** 面包屑和描述
在两种模式下都显示——它们一旦按模式隐藏，第二层就会跟着变高变矮，两种模式
看到的就不是同一块区域了。

### 视图模式：由宿主换算成画面尺寸

应用**不认识** normal / fill。宿主算好画面该多大，写成 CSS 变量
`--fit-w` / `--fit-h` 注入应用的 `<html>`：

| 模式 | 规则 |
|---|---|
| **normal** | 按设计尺寸 1:1 显示，**不放大**；播放器装不下才等比缩小 |
| **fill** | 铺满播放器。`CONTAIN=true` 等比取最大内接矩形，否则宽高各拉各的 |
| **fullscreen** | 覆盖视口，按 fill 处理 |

判断标准只有一条：**拉伸后内容会变形吗？** 会 → `CONTAIN = true`。

- **chat（360×640，`CONTAIN = false`）** —— 「强制拉伸」的示例。normal 下是
  9:16 竖屏手机布局，fill 时铺满整个横向播放器，比例从 0.56 变成约 1.7。
  聊天是流式文字布局，宽度变大是**收益**（每行能放更多内容），不是变形。
  这是两种策略里更难理解的一侧，所以留一个现成的例子。
- **贪吃蛇（480×480）/ DOOM（960×600），`CONTAIN = true`** —— 「等比」的示例。
  逐像素渲染，拉伸会让画面细节和命中判定一起失真。

注意上报的是**同比例的像素尺寸**，不是比例本身：normal 按像素 1:1 显示，
写 `9 / 16` 会得到一个 9×16 像素的窗口。chat 用 360×640（9:16 的手机逻辑分辨率）。

### 为什么 iframe 不再跟着画面缩放

面板是应用画在**播放器区域右上角**的浮层，不是画面的一部分。如果 iframe 只有
画面那么大，面板就只能挤在画面里——normal 下它紧贴着画布，看起来像画面的一
部分，和 fill 的浮层观感完全不同。把 iframe 拉满、只让 `#stage` 缩放之后，
面板在两种模式下都浮在同一处。

### 缩放收回到宿主的理由

改造前 normal / fill 的差异全在应用侧 CSS 的 `data-view` 分支里，而宿主给的
iframe 两种模式尺寸完全一样，于是「fill」只是把应用自己的 padding 归零——实测
snake 两种模式只差 10px。边框也是应用画的、fill 下还写了 `border: 0`，切到
fill「播放器」的边界就消失了。

现在这套规则只有一份实现（`frontend/src/utils/frameSize.ts`），带单元测试。
应用侧删掉了全部 `data-view` 分支。

### 像素画面为什么要报整数倍尺寸

DOOM 的 canvas 缓冲是 320×200，配 `image-rendering: pixelated`。上报的显示
尺寸必须是它的**整数倍且同比例**：

- 比例不同（如 1280×768 = 1.667）→ canvas 被拉伸，整个场景压扁；
- 非整数倍（如 1253×783 = 3.92）→ 最近邻缩放让部分像素占 4px、部分占 3px，
  竖直线出现粗细不匀的条纹。

所以 DOOM 报 960×600（3 倍）。报 4 倍（1280×800）会因高度超过常见播放器
内容盒而触发缩小，反倒落进非整数倍。

高度链是一条，不靠 `calc(100vh - Npx)` 硬猜壳层开销——那种写法改一个
padding 就会错位。视口缩小，第二层跟着缩小。

要滚动也只在内层发生，永远不会把整页撑出滚动条。

## 应用脚手架分层

`labtool new` 生成五个文件，**各自职责是硬的**，换应用时只改后两个：

| 文件 | 层 | 职责 |
|---|---|---|
| `index.html` | 结构层 | 三层结构：`#canvas-area` / `#canvas-wrap` / `#app` + `#panel` |
| `app.css` | 样式层 | 主题变量 / 画布层 / 面板层 / 视图模式 / 通用组件 / 应用专有 |
| `lab.js` | 契约层 | 主题、画布规格、**面板渲染**、与宿主通信 |
| `boot.js` | 启动层 | 拉起 `boot.wasm`、上报就绪 |
| `main.go` | 逻辑层 | 业务状态与渲染 |

`lab.js` 里只有两块是应用专有的，改这两个即可：

```js
// 画布规格
var CANVAS_W = 9;
var CANVAS_H = 16;

// 面板内容：操作提示 + 自定义段（计分板 / HUD）
var PANEL = {
  enabled: true,
  title: '计分板',
  hints: [{ keys: ['W', 'A', 'S', 'D'], label: '移动' }],
  extra: '<div class="stat"><div class="label">分数</div>' +
         '<div class="value" id="score">0</div></div>',
};
```

`extra` 是自定义 HTML 段，Go 侧照常往里面的 id 写数值——面板与业务逻辑之间
只通过 DOM id 耦合，没有额外协议。

### 宿主与应用的协议只有三条

| 方向 | 消息 | 用途 |
|---|---|---|
| 应用 → 宿主 | `borealis:lab-meta` `{panel, width, height, contain}` | 有没有面板 + 画布规格 |
| 宿主 → 应用 | `borealis:lab-panel` `{open}` | 面板该开还是该关 |
| 应用 → 宿主 | `borealis:lab-ready` `{ok}` | 启动完成 / 失败 |

就这三条。**没有**面板内容、没有任何文案——那些全是应用自己的事。

注意 `borealis:lab-view` 已经**移除**：视图模式不再下发给应用，而是由宿主换算
成 `--fit-w` / `--fit-h` 直接写进应用的样式，见上文「视图模式」。

### 面板是泛化的

「面板」不是「操作提示」。它是那块可以放**任何应用自有 UI**的浮动区域，
操作提示只是它的一个固定分段：

| 应用 | 操作提示 | 自定义段 |
|---|---|---|
| doom | 移动/转身/射击/奔跑/重开 | 生命值 / 弹药 / 击杀 |
| snake | 方向键/WASD/空格 | 分数 / 最高分 / 状态 + 暂停重开 |
| hello | 无 | 一行说明文字（演示用） |
| chat | **完全没有面板**（面板是可选的） |

应用自己决定面板里画什么、长什么样。宿主只做两件事：显示那个开关按钮
（依据 `meta.panel`），以及在点击时发 `borealis:lab-panel`。

### 画布规格在创建应用时定死

画布规格 = 应用的**设计尺寸**（像素），不是容器尺寸。**不能在运行时去量
iframe**：量到的是宿主给的框，不是设计尺寸，按它布局会把变形固化进应用。

```bash
go run ./cmd/labtool new chat 9:16     # 竖向应用
go run ./cmd/labtool new snake         # 缺省 16:10
```

生成后由应用自己在 `lab.js` 里声明，并随 `lab-meta` 上报给宿主：

```js
var CANVAS_W = 480;      // 设计宽度（像素）
var CANVAS_H = 480;      // 设计高度（像素）
var CONTAIN = true;      // fill 时是否等比

var CANVAS = { width: CANVAS_W, height: CANVAS_H, contain: CONTAIN };
var meta = { panel: true, width: CANVAS.width, height: CANVAS.height, contain: CANVAS.contain };
```

流式布局（没有固定画面）把 `CANVAS_W/H` 置 0，宿主会一直铺满。

### 应用侧为什么不再需要 `cqh`

原来应用要用容器查询单位自己算内接：

```css
.canvas-area { height: 100%; container-type: size; }
.canvas      { width: min(100%, 56.25cqh); aspect-ratio: 9 / 16; }
```

那套写法有两个实测坑（少了 `container-type` 则 `cqh` 无参照；`#canvas-area`
少了 `height: 100%` 会在 `align-items:center` 下塌成 0，画布缩成 2×2 像素）。

现在这些**整体删除了**：缩放由宿主算完，应用只写

```css
#canvas-area { width: var(--fit-w); height: var(--fit-h); }
```

不必再和 `aspect-ratio` / `cqh` 打交道，也就不会再踩上面两个坑。

### 前端不负责应用的任何视觉决策

这条边界必须守住，否则每加一个应用都要改前端：

| 关注点 | 归属 |
|---|---|
| 应用内渲染内容、控件、状态面板 | **应用自己** |
| 面板内容与面板样式 | **应用自己** |
| 设计尺寸与缩放偏好（上报） | **应用自己** |
| 应用内文案与翻译 | **应用自己** |
| 播放器区域尺寸与画面缩放 | 宿主 |
| 面板开关按钮（有无 / 点击） | 宿主 |

应用上报两件事（都在 `borealis:lab-meta` 里）：

```js
window.borealisLab.meta({
  panel: true,        // 有没有面板。内容是应用自己画的
  width: 480,         // 设计宽度（像素），0 = 流式布局
  height: 480,        // 设计高度（像素）
  contain: true,      // fill 时等比缩放（像素画面用 true）
});
```

`panel: false` 或省略 → 宿主不显示开关按钮，也不渲染任何面板。应用甚至可以
完全不放 `<aside id="panel">`（chat 就是这样）。

宿主在 iframe 就绪后会发 `borealis:lab-meta-request` 主动索取一次，
避免应用首次上报早于宿主监听器挂载而丢失。

宿主收到规格后把画面尺寸写进应用的 `--fit-w` / `--fit-h`。走 CSS 变量而不是
再发一条消息：样式必须和尺寸同步，走消息会有一帧不同步（画面先按旧尺寸闪一下）。

### 静态产物的缓存

`/labapp/*` 由后端 `ServeApp` 投递，显式带 `Cache-Control: no-cache`。
只靠 `c.File` 的 `Last-Modified` 是不够的：只有修改时间而没有 `Cache-Control`
时，浏览器会做**启发式缓存**（常取文件年龄的 10%），于是重新 `labtool build`
之后页面仍拿旧文档——表现为「改了 index.html 但没生效」，极难定位。

`no-cache` 不是不缓存：它要求每次带校验头回源，未变更时仍是 304。


`labtool new` 生成的应用开箱就有下面这些，不需要各自重写：

### 模板自带的基础能力

### 背景透明

应用嵌在站点的终端窗体里，宿主自己负责壁纸与压暗层。**应用再铺一层不透明底色，
透明效果就永远看不见了**——所以模板的 `html, body` 是 `background: transparent`，
只在需要可读性的容器上用半透明底板：

```css
.lab-panel {
  background: var(--lab-surface);      /* 深色 55% / 浅色 62% */
  border: 1px solid var(--lab-border);
  backdrop-filter: blur(8px);
}
```

这需要三处配合，缺一处透明就失效：

| 位置 | 要点 |
|---|---|
| 应用 `html/body` | `background: transparent` |
| 应用 `:root` | **`color-scheme: normal`**（见下） |
| 宿主 iframe | `bg-transparent`，不能是 `bg-surface` |
| 宿主页面底板 | `/lab/<slug>` 不加 `.content-surface`（见 `PageTransition.tsx`） |

#### 最容易踩的坑：`color-scheme`

**不要写 `color-scheme: dark` 或 `light`。** 声明它会让浏览器为根元素绘制一个
*不透明* 的默认画布（深色主题下是深色底），于是 `html/body` 上的
`background: transparent` 形同虚设——壁纸透不过来。

这个坑极其难查，因为 `getComputedStyle(html).backgroundColor` 返回值是
`rgba(0, 0, 0, 0)`，看起来完全正常，画面却是一片纯色。排查时只能盯着渲染结果，
不能只看计算样式。模板统一用 `color-scheme: normal`，控件配色我们自己控制。

### 跟随前台主题

应用是独立 iframe 文档，拿不到站点的 `html.dark` 和 CSS 变量，主题只能由宿主注入。
两条来源缺一不可：

| 来源 | 用途 |
|---|---|
| `?theme=dark\|light&lang=zh\|en` | 第一帧就用对配色，避免先白一下再变色 |
| `postMessage({type:'borealis:lab-theme'})` | 站点里切换主题时实时跟随，无需重载 |

接收端在 `index.html` 里，只接受 `e.source === window.parent` 且 type 匹配的消息——
同源 iframe 里任何脚本都能 postMessage，不能照单全收。

模板提供两套 CSS 变量（`--lab-surface` / `--lab-text` / `--lab-accent` 等），
色值直接取自站点配色表，避免应用看起来像另一个产品。Go 侧若需要判断当前主题
（例如在 canvas 里手绘配色），用模板里的 `currentTheme()`。

### 其它

- `.lab-panel` 半透明底板 + 模糊，文字压在壁纸上仍可读
- 滚动条跟随主题，不出现突兀的亮色系统滚动条
- `prefers-reduced-motion` 下关闭动画
- 主题变更会触发 Go 侧的 `render()` 重绘

## 应用必须遵守的约定

这四条不是风格建议，构建脚本与后端都依赖它们：

1. **`package main` + `//go:build js && wasm`**
   没有构建标签时，`go build ./...` 在宿主平台上会尝试编译 `syscall/js` 并失败，
   整个模块的 vet/test 都跑不起来。

2. **`main()` 永不返回**
   Go 的 wasm 运行时一旦 `main` 返回就整体退出，实例失效。所有回调挂在 JS 事件上，
   因此结尾必须是 `select {}`。这也是应用必须放在 iframe 里的原因：
   浏览器没有「停止 Go 运行时」的接口，只有销毁整个文档。

3. **必须有 `index.html`**
   后端按记录的 `entry_file` 加载入口页，构建脚本也会检查它是否存在。

4. **应用名只含小写字母、数字、连字符**
   名称直接成为目录名与 URL 段。`labtool new` 会在创建时校验，
   因为它同时也会被用作后端 slug。

## 产物与加载协议

```
backend/data/lab/<name>/
├── boot.wasm        go build -o 的输出
├── wasm_exec.js     从编译器所在 GOROOT 复制
└── index.html 等    应用目录下的非 .go 文件
```

### 就绪上报（必做）

应用启动完成后**必须**通知宿主，否则加载遮罩会一直转：

```js
window.parent.postMessage({ type: 'borealis:lab-ready' }, window.location.origin);
```

失败时也要上报（带 `ok: false`），宿主会撤掉遮罩让用户看到应用自己画的错误。

为什么不能靠 iframe 的 `onLoad`：那只表示 HTML 文档加载完，此刻 `boot.wasm`
（2~4MB）往往还在下载。据此撤遮罩会立刻露出一片空白。模板与所有应用都已内置这段。

`wasm_exec.js` 的版本必须与编译 `boot.wasm` 的 Go **完全一致**，否则浏览器只会抛一个
难以定位的运行时错误。所以它由构建工具从 `GOROOT` 复制，而不是提交进仓库。

产物目录可由 `LAB_OUT_DIR` 覆盖；默认值与后端 `LAB_APPS_DIR` 一致，
本地 `go run ./cmd/server` 会直接读到。

## 运行时边界

应用在**沙箱 iframe** 里加载，因此：

- 不继承站点样式（Tailwind 等），必须自带 CSS；
- 有独立的 `document`、`location`、`localStorage`；
- 但仍是**同源**（`allow-scripts allow-same-origin` 缺一不可，否则加载不了自己的
  wasm），所以能读到父页面的 `sessionStorage`。安全边界不在沙箱，而在
  「只有 owner 能上传应用」。

需要与后端交互时：

- 普通请求走 `/api/*`（同源，无需处理 CORS）；
- 多人在线场景走通用中继 `/api/lab/relay?channel=<name>`，它是一个不落库、
  不鉴权、房间随最后一个连接销毁的消息广播器。

## 新增应用时别做的事

- **别复制 `_template`**：用 `labtool new`，它会正确处理名称替换与 JS 标识符
  （`demo-app` → `demo_appPing`，连字符在 JS 里无法用点号调用）。
- **别提交 `boot.wasm`**：产物由构建生成，`.gitignore` 已覆盖。
- **别在应用里拼 `innerHTML` 渲染用户输入**：同源 iframe 里等于把 XSS
  放大到整个站点。用 `textContent`。
- **别给 `html/body` 加不透明背景**：那会盖掉壁纸，让「透明」这个能力失效。
- **别写 `color-scheme: dark|light`**：它会引入不透明的默认画布，且计算样式查不出来，
  只能靠肉眼对比渲染结果才发现。
- **别写死颜色**：用 `var(--lab-*)`，否则切到浅色主题时会出现看不清的深色块。

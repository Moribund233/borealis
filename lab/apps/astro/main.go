//go:build js && wasm

// Package main 实现实验室应用「天体物理模拟」：史瓦西黑洞、Kerr 自旋黑洞
// 与中子星的 WebGL 实时渲染，可通过面板切换。

//
// 物理模型（几何单位取 Rs = 2GM/c² = 1，事件视界在 r = 1）：
//
//  1. 光线走零测地线。赤道面近似下 Binet 方程为 u'' + u = 3/2·Rs·u²，
//     写成笛卡尔形式就是 d²r⃗/dλ² = -3/2·Rs·h²·r⃗ / r⁵，其中
//     h = |r⃗ × v⃗| 是守恒角动量。片元着色器逐步积分它——引力透镜、
//     光子环、黑洞阴影都是算出来的，不是画上去的贴图。
//
//  2. 吸积盘在赤道面 y=0，内缘取 ISCO = 3Rs（史瓦西最内稳定圆轨道），
//     外缘 14Rs。圆轨道速度 β = sqrt(Rs/2r)。
//
//  3. 颜色来自两个相对论效应相乘：多普勒因子 1/(γ(1-β·n̂)) 与
//     引力红移 sqrt(1-Rs/r)。bolometric 强度按 g⁴ 累加，
//     于是迎面一侧更亮更蓝、背面更暗更红——电影里那道亮弧的成因。
//
//  4. 可选的第二个黑洞用两颗史瓦西场的**线性叠加**：每颗的偏折只取决于
//     光线相对它的碰撞参数。这是薄透镜近似，不是严格两体解——真实的双黑洞
//     时空是动态的，会辐射引力波并并合。叠加能展示双阴影与互相扭曲的背景。
//
//  5. Kerr 模式加入弱场 Lense-Thirring 参考系拖拽项（量级正确、强度为近似），
//     并按 Bardeen 公式把 ISCO 随自旋内缩。不是严格的 Kerr 测地线积分。
//
//  6. 中子星模式把终端条件从视界换成扁球表面（赤道/极半径 1.06）：光子球在
//     表面之内，强透镜让观测者看到超过一半的表面。表面温度不是均匀的——
//     强磁场把热流导向磁极，形成两个热点；倾斜磁轴随自转扫过视线，
//     束流周期性对准观测者，也就是脉冲星的灯塔效应。
//
// 状态边界：相机、时间、帧率都在 Go 侧；着色器只负责每个像素的积分。
// 场景是太空，刻意不跟随站点明暗主题；面板本身由 CSS 变量跟随。
package main

import (
	"fmt"
	"math"
	"syscall/js"
	"time"
)

// 俯仰上限留 4° 余量：正好 ±90° 时 cross(up, forward) 退化，相机基向量会失效。
const maxPitch = 1.5 // ≈ 86°

const vertexSrc = `#version 300 es
void main() {
  // 无顶点缓冲的全屏三角形：gl_VertexID 生成 (0,0) (2,0) (0,2)
  vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
  gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}`

const fragmentSrc = `#version 300 es
precision highp float;

uniform vec2  uRes;
uniform float uTime;
uniform float uYaw;
uniform float uPitch;
uniform float uDist;
uniform vec3  uBH2Pos;   // 第二颗黑洞中心；Rs2 = 0 表示未添加
uniform float uBH2Rs;
uniform float uType;     // 0 史瓦西 / 1 Kerr / 2 中子星
uniform float uSpin;     // Kerr 自旋参数 a = J/(Mc)，0..0.98

out vec4 fragColor;

const int   STEPS = 360;
const float RS    = 1.0;
const float DISK_IN = 3.0;   // ISCO = 6GM/c² = 3Rs
const float DISK_OUT = 14.0;
const float NS_R    = 1.7;   // 中子星赤道半径（Rs 单位，紧致度 ~0.29，接近上限）
const vec3  NS_SHAPE = vec3(1.0, 0.94, 1.0); // 自转造成的扁率：赤道比极半径大 ~6%

// Bardeen 公式：顺行最内稳定圆轨道（单位 Rs，Rs=2M）。
float isco(float a) {
  float z1 = 1.0 + pow(1.0 - a * a, 1.0 / 3.0)
                 * (pow(1.0 + a, 1.0 / 3.0) + pow(1.0 - a, 1.0 / 3.0));
  float z2 = sqrt(3.0 * a * a + z1 * z1);
  return 0.5 * (3.0 + z2 - sqrt((3.0 - z1) * (3.0 + z1 + 2.0 * z2)));
}

float hash21(vec2 p) {
  p = fract(p * vec2(123.34, 456.21));
  p += dot(p, p + 45.32);
  return fract(p.x * p.y);
}

float noise(vec2 p) {
  vec2 i = floor(p), f = fract(p);
  f = f * f * (3.0 - 2.0 * f);
  return mix(mix(hash21(i), hash21(i + vec2(1.0, 0.0)), f.x),
             mix(hash21(i + vec2(0.0, 1.0)), hash21(i + vec2(1.0, 1.0)), f.x), f.y);
}

// 远端星空：视线最终方向决定星点，于是背景也被引力透镜扭曲。
vec3 stars(vec3 rd) {
  vec2 s = vec2(atan(rd.z, rd.x), asin(clamp(rd.y, -1.0, 1.0)));
  vec2 g = s * vec2(90.0, 60.0);
  vec2 id = floor(g);
  vec2 f = fract(g) - 0.5;
  float h = hash21(id);
  float star = 0.0;
  if (h > 0.968) {
    star = smoothstep(0.09, 0.0, length(f)) * (0.5 + 0.5 * hash21(id + 7.0));
    star *= (h - 0.968) / 0.032;
  }
  float dust = smoothstep(0.997, 1.0, hash21(floor(s * 190.0))) * 0.22;
  return vec3(0.004, 0.006, 0.014)
       + star * vec3(0.9, 0.95, 1.0) * 1.7
       + dust * vec3(0.6, 0.7, 1.0);
}

void main() {
  vec2 uv = (gl_FragCoord.xy - 0.5 * uRes) / uRes.y;

  // 相机：绕原点环绕，默认几乎与盘面共面（电影里那种侧视角度）。
  float cy = cos(uYaw),  sy = sin(uYaw);
  float cp = cos(uPitch), sp = sin(uPitch);
  vec3 camPos = uDist * vec3(cy * cp, sp, sy * cp);
  vec3 fwd = normalize(-camPos);
  vec3 right = normalize(cross(vec3(0.0, 1.0, 0.0), fwd));
  vec3 up = cross(fwd, right);
  vec3 dir = normalize(fwd + (uv.x * right + uv.y * up) * 1.35);
  vec3 pos = camPos;

  // 每颗黑洞的偏折由光线相对它的碰撞参数决定；叠加近似下各自守恒。
  vec3 d1 = pos;
  vec3 L1 = cross(d1, dir);
  float h1 = dot(L1, L1);
  vec3 d2 = pos - uBH2Pos;
  vec3 L2 = cross(d2, dir);
  float h2 = dot(L2, L2);
  float rin = (uType > 0.5 && uType < 1.5) ? isco(uSpin) : DISK_IN;

  // 脉冲星：磁轴相对自转轴倾斜，随自转扫过视线。
  float tilt = 1.1;   // 磁轴接近垂直于自转轴，赤道视线能看到明显脉冲
  float phase = uTime * 1.1;
  vec3 magAxis = normalize(vec3(sin(tilt) * cos(phase), cos(tilt), sin(tilt) * sin(phase)));
  float jetBeta = 0.9;
  float jetGamma = 1.0 / sqrt(1.0 - jetBeta * jetBeta);

  vec3 col = vec3(0.0);
  vec3 prev = pos;
  bool escaped = false;

  for (int i = 0; i < STEPS; i++) {
    // 角动量 h1/h2 守恒，只算一次；但相对两颗黑洞的位置每步都要更新。
    d1 = pos;
    d2 = pos - uBH2Pos;
    float r2 = dot(d1, d1);
    float r = sqrt(r2);
    float r2sq = dot(d2, d2);
    float r2d = sqrt(r2sq);
    if (uType > 1.5) {
      // 中子星：扁球表面。强磁场把热量导向两个磁极，束流随磁轴旋转扫过视线。
      vec3 sp = d1 / (NS_R * NS_SHAPE);
      if (dot(sp, sp) < 1.0) {
        vec3 n = normalize(d1 / (NS_SHAPE * NS_SHAPE));
        vec3 sv = normalize(cross(vec3(0.0, 1.0, 0.0), d1));
        float beta = 0.12;                                  // 表面自转近似
        float gamma = 1.0 / sqrt(1.0 - beta * beta);
        float dopp = 1.0 / (gamma * (1.0 - beta * dot(sv, normalize(dir))));
        float grav = sqrt(max(1.0 - RS / NS_R, 0.001));
        float g = clamp(dopp * grav, 0.05, 3.0);
        vec3 toObs = -normalize(dir);
        float mu = clamp(dot(n, toObs), 0.0, 1.0);
        float pole = abs(dot(n, magAxis));
        // 磁极帽：中心最热，边缘还有一圈环状热斑；壳层带一点磁场纹理。
        float hot = 0.35 + 2.8 * pow(pole, 12.0)
                  + 0.5 * exp(-pow((pole - 0.6) / 0.12, 2.0));
        float crust = 0.85 + 0.15 * noise(d1.xz * 2.5 + n.y * 3.0);
        // 温度越高越偏蓝白，冷的赤道区偏暗红。
        vec3 surf = mix(vec3(1.0, 0.32, 0.12), vec3(0.72, 0.86, 1.0),
                        clamp((hot - 0.35) / 2.8, 0.0, 1.0));
        float beam = 0.35 + 0.65 * pow(max(dot(magAxis, toObs), 0.0), 2.0);
        col += surf * pow(g, 3.5) * mu * hot * beam * crust * 0.45;
        break;
      }
    } else if (r < RS) {
      break;                                                // 穿过主黑洞视界
    }
    if (uBH2Rs > 0.0 && r2d < uBH2Rs) break;               // 穿过伴洞视界
    if (r > 60.0 && r2d > 60.0 && dot(pos, dir) > 0.0) { escaped = true; break; }

    // 近任一黑洞用小步长，远处放大步长，把有限步数用在弯曲最强的地方。
    float rmin = min(r, uBH2Rs > 0.0 ? r2d : r);
    float dt = clamp(0.04 * rmin - 0.01, 0.01, 0.7);

    // 穿过赤道面：检查是否落在吸积盘上并累加辐射。
    if (uType < 1.5 && prev.y * pos.y < 0.0) {              // 中子星模式不放吸积盘
      float f = prev.y / (prev.y - pos.y);
      vec3 hit = mix(prev, pos, f);
      float rd = length(hit.xz);
      if (rd > rin && rd < DISK_OUT) {
        float beta = sqrt(0.5 * RS / rd);                // 圆轨道速度 v/c
        float gamma = 1.0 / sqrt(1.0 - beta * beta);
        vec3 vdir = normalize(cross(vec3(0.0, 1.0, 0.0), hit));
        vec3 photon = normalize(dir);
        float dopp = 1.0 / (gamma * (1.0 - beta * dot(vdir, photon)));
        float grav = sqrt(max(1.0 - RS / rd, 0.001));
        float g = clamp(dopp * grav, 0.05, 3.0);

        // 开普勒差分旋转：内圈转得更快，把湍流图案卷起来，
        // 取代规则同心波纹那种「唱片纹」的廉价感。
        float omega = uTime * 1.6 / pow(rd, 1.5);
        float cs = cos(omega), sn = sin(omega);
        vec2 q = vec2(hit.x * cs - hit.z * sn, hit.x * sn + hit.z * cs);
        float turb = 0.55 + 0.45 * noise(q * 1.3) + 0.18 * noise(q * 3.1);

        // 薄盘温度向外递减；指数放缓以保留可见的外盘。
        // ISCO 外侧的内边界层再叠一个亮环——绕到阴影背后就是光子环。
        float emiss = (pow(rin / rd, 0.8)
                    + 2.2 * exp(-pow((rd - rin - 0.35) / 0.4, 2.0)))
                    * smoothstep(DISK_OUT, DISK_OUT - 2.0, rd);
        float t = clamp((rd - rin) / (DISK_OUT - rin), 0.0, 1.0);
        vec3 emit = mix(vec3(1.0, 0.95, 0.85), vec3(1.0, 0.34, 0.08), t);
        // bolometric 强度 ∝ g⁴，且 g>1 时黑体谱偏蓝、g<1 时偏红。
        vec3 shift = mix(vec3(1.0, 0.62, 0.42), vec3(0.72, 0.88, 1.25),
                         clamp((g - 0.7) / 0.8, 0.0, 1.0));
        col += emit * shift * pow(g, 4.0) * emiss * turb * 0.14;
      }
    }

    // 相对论喷流：沿磁轴双向喷射，同步辐射沿路径累积。
    // 螺旋结点随磁轴旋转；迎面那一侧按多普勒因子增亮。
    if (uType > 1.5 && r > NS_R * 1.05) {
      float s = dot(d1, magAxis);
      vec3 perp = d1 - s * magAxis;
      float rad = length(perp);
      float w = 0.3 + 0.08 * abs(s);
      float profile = exp(-rad * rad / (w * w)) * exp(-abs(s) / 9.0)
                    + 0.4 * exp(-rad * rad / 0.5) * exp(-abs(s) / 2.5);
      if (profile > 0.002) {
        vec3 vjet = sign(s) * magAxis * jetBeta;
        float dop = 1.0 / (jetGamma * (1.0 - dot(vjet, -normalize(dir))));
        vec3 ref = abs(magAxis.y) < 0.9 ? vec3(0.0, 1.0, 0.0) : vec3(1.0, 0.0, 0.0);
        vec3 e1 = normalize(cross(magAxis, ref));
        vec3 e2 = cross(magAxis, e1);
        float az = atan(dot(perp, e2), dot(perp, e1));
        float knot = 0.6 + 0.4 * sin(s * 3.5 - phase * 2.0 + az * 2.0);
        col += vec3(0.55, 0.75, 1.0) * profile * knot
             * pow(clamp(dop, 0.05, 3.0), 3.0) * dt * 0.15;
      }
    }

    // d²r⃗/dλ² = -3/2·Rs·h²·r⃗ / r⁵ —— 零测地线的笛卡尔形式，两颗相加
    vec3 acc = -1.5 * RS * h1 * d1 / (r2 * r2 * r);
    if (uBH2Rs > 0.0) {
      acc -= 1.5 * uBH2Rs * h2 * d2 / (r2sq * r2sq * r2d);
    }
    if (uType > 0.5 && uType < 1.5 && uSpin > 0.0) {
      // 弱场 Lense-Thirring：绕自旋轴的拖曳 ∝ a·(axis × v)/r³，
      // 系数是量级正确的近似，未解 Kerr 测地线。
      acc += uSpin * 0.25 * cross(vec3(0.0, 1.0, 0.0), normalize(dir)) / (r2 * r);
    }
    prev = pos;
    dir += acc * dt;
    pos += dir * dt;
  }

  // 只有真正逃逸的光线才看得到星空；截断的近环光线保持黑色，
  // 免得本该是光子环的地方冒出错误的星点。
  if (escaped) col += stars(normalize(dir));

  // 场景 pass 只写线性光到纹理；色调映射与辉光留给合成 pass。
  fragColor = vec4(col, 1.0);
}`

const brightSrc = `#version 300 es
precision highp float;
uniform sampler2D uScene;
uniform vec2 uRes;
out vec4 fragColor;
void main() {
  vec3 c = texture(uScene, gl_FragCoord.xy / uRes).rgb;
  float l = max(max(c.r, c.g), c.b);
  fragColor = vec4(c * (max(l - 0.62, 0.0) / max(l, 0.001)), 1.0);
}`

const blurSrc = `#version 300 es
precision highp float;
uniform sampler2D uTex;
uniform vec2 uRes;
uniform vec2 uDir;   // 一个纹素的步长，横向或纵向
out vec4 fragColor;
void main() {
  vec2 uv = gl_FragCoord.xy / uRes;
  vec3 s = texture(uTex, uv).rgb * 0.227027;
  s += (texture(uTex, uv + uDir * 1.384615).rgb
      + texture(uTex, uv - uDir * 1.384615).rgb) * 0.316216;
  s += (texture(uTex, uv + uDir * 3.230769).rgb
      + texture(uTex, uv - uDir * 3.230769).rgb) * 0.070270;
  fragColor = vec4(s, 1.0);
}`

const compositeSrc = `#version 300 es
precision highp float;
uniform sampler2D uScene;
uniform sampler2D uBloom;
uniform vec2 uRes;
out vec4 fragColor;
float hash(vec2 p) { return fract(sin(dot(p, vec2(12.9898, 78.233))) * 43758.5453); }
vec3 aces(vec3 x) {
  return clamp((x * (2.51 * x + 0.03)) / (x * (2.43 * x + 0.59) + 0.14), 0.0, 1.0);
}
void main() {
  vec2 uv = gl_FragCoord.xy / uRes;
  vec3 c = texture(uScene, uv).rgb + texture(uBloom, uv).rgb * 0.55;
  c = aces(c * 1.15);
  c = pow(max(c, 0.0), vec3(1.0 / 2.2));
  c += (hash(gl_FragCoord.xy) - 0.5) / 255.0;   // 抖动，消除渐变色带
  fragColor = vec4(c, 1.0);
}`

// target 是一个离屏渲染目标（颜色纹理 + 帧缓冲）。
type target struct{ tex, fbo js.Value }

var (
	doc      js.Value
	canvas   js.Value
	gl       js.Value
	statusEl js.Value

	sceneProg, brightProg, blurProg, compositeProg js.Value
	uRes, uTime, uYaw, uPitch, uDist js.Value
	uBH2Pos, uBH2Rs          js.Value
	uType, uSpin             js.Value
	uBrightScene, uBrightRes js.Value
	uBlurTex, uBlurRes, uBlurDir js.Value
	uCompScene, uCompBloom, uCompRes js.Value

	sceneT, bloomA, bloomB target
	tw, th                 int

	// 相机与运行时状态只在 Go 侧持有。
	yaw, pitch, dist = 0.55, 0.10, 18.0
	objType          int // 0 史瓦西 / 1 Kerr / 2 中子星
	spin             = 0.9
	bh2On            bool
	bh2Sep, bh2Mass  = 10.0, 0.5
	dragging         bool
	lastX, lastY     float64
	paused           bool
	simTime          float64
	lastFrame        time.Time
	fpsStart         time.Time
	frames           int
	fps              int

	// js.FuncOf 的回调必须保活：被 GC 回收后 JS 侧再调用会失败。
	funcs []js.Func
	raf   js.Func
)

func main() {
	doc = js.Global().Get("document")
	canvas = doc.Call("getElementById", "gl")
	statusEl = doc.Call("getElementById", "status")
	if !canvas.Truthy() || !initGL() {
		select {}
	}

	bindInput()

	raf = keep(js.FuncOf(draw))
	js.Global().Call("requestAnimationFrame", raf)

	// main 必须阻塞：返回会让 Go 运行时退出，wasm 实例失效。
	select {}
}

func keep(fn js.Func) js.Func {
	funcs = append(funcs, fn)
	return fn
}

func fail(msg string) {
	if statusEl.Truthy() {
		statusEl.Set("textContent", msg)
		statusEl.Get("classList").Call("add", "show")
	}
	js.Global().Get("borealisLab").Call("ready", false, msg)
}

func initGL() bool {
	gl = canvas.Call("getContext", "webgl2", js.ValueOf(map[string]any{"antialias": false}))
	if !gl.Truthy() {
		fail("需要 WebGL2 支持，当前浏览器未提供")
		return false
	}

	sceneProg = makeProgram(fragmentSrc)
	brightProg = makeProgram(brightSrc)
	blurProg = makeProgram(blurSrc)
	compositeProg = makeProgram(compositeSrc)
	if !sceneProg.Truthy() || !brightProg.Truthy() || !blurProg.Truthy() || !compositeProg.Truthy() {
		return false
	}

	uRes = gl.Call("getUniformLocation", sceneProg, "uRes")
	uTime = gl.Call("getUniformLocation", sceneProg, "uTime")
	uYaw = gl.Call("getUniformLocation", sceneProg, "uYaw")
	uPitch = gl.Call("getUniformLocation", sceneProg, "uPitch")
	uDist = gl.Call("getUniformLocation", sceneProg, "uDist")
	uBH2Pos = gl.Call("getUniformLocation", sceneProg, "uBH2Pos")
	uBH2Rs = gl.Call("getUniformLocation", sceneProg, "uBH2Rs")
	uType = gl.Call("getUniformLocation", sceneProg, "uType")
	uSpin = gl.Call("getUniformLocation", sceneProg, "uSpin")

	uBrightScene = gl.Call("getUniformLocation", brightProg, "uScene")
	uBrightRes = gl.Call("getUniformLocation", brightProg, "uRes")
	uBlurTex = gl.Call("getUniformLocation", blurProg, "uTex")
	uBlurRes = gl.Call("getUniformLocation", blurProg, "uRes")
	uBlurDir = gl.Call("getUniformLocation", blurProg, "uDir")
	uCompScene = gl.Call("getUniformLocation", compositeProg, "uScene")
	uCompBloom = gl.Call("getUniformLocation", compositeProg, "uBloom")
	uCompRes = gl.Call("getUniformLocation", compositeProg, "uRes")

	// 先建 1×1 的占位目标，之后按画布尺寸重建。
	sceneT = makeTarget(1, 1)
	bloomA = makeTarget(1, 1)
	bloomB = makeTarget(1, 1)
	tw, th = 1, 1
	return true
}

func makeProgram(fsSrc string) js.Value {
	vs := compile(gl.Get("VERTEX_SHADER"), vertexSrc)
	fs := compile(gl.Get("FRAGMENT_SHADER"), fsSrc)
	if !vs.Truthy() || !fs.Truthy() {
		return js.Undefined()
	}
	p := gl.Call("createProgram")
	gl.Call("attachShader", p, vs)
	gl.Call("attachShader", p, fs)
	gl.Call("linkProgram", p)
	if !gl.Call("getProgramParameter", p, gl.Get("LINK_STATUS")).Bool() {
		fail("着色器链接失败: " + gl.Call("getProgramInfoLog", p).String())
		return js.Undefined()
	}
	return p
}

func makeTarget(w, h int) target {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	tex := gl.Call("createTexture")
	gl.Call("bindTexture", gl.Get("TEXTURE_2D"), tex)
	gl.Call("texParameteri", gl.Get("TEXTURE_2D"), gl.Get("TEXTURE_MIN_FILTER"), gl.Get("LINEAR"))
	gl.Call("texParameteri", gl.Get("TEXTURE_2D"), gl.Get("TEXTURE_MAG_FILTER"), gl.Get("LINEAR"))
	gl.Call("texParameteri", gl.Get("TEXTURE_2D"), gl.Get("TEXTURE_WRAP_S"), gl.Get("CLAMP_TO_EDGE"))
	gl.Call("texParameteri", gl.Get("TEXTURE_2D"), gl.Get("TEXTURE_WRAP_T"), gl.Get("CLAMP_TO_EDGE"))
	gl.Call("texImage2D", gl.Get("TEXTURE_2D"), 0, gl.Get("RGBA8"), w, h, 0,
		gl.Get("RGBA"), gl.Get("UNSIGNED_BYTE"), js.ValueOf(nil))
	fbo := gl.Call("createFramebuffer")
	gl.Call("bindFramebuffer", gl.Get("FRAMEBUFFER"), fbo)
	gl.Call("framebufferTexture2D", gl.Get("FRAMEBUFFER"), gl.Get("COLOR_ATTACHMENT0"),
		gl.Get("TEXTURE_2D"), tex, 0)
	return target{tex: tex, fbo: fbo}
}

func freeTarget(t target) {
	if t.tex.Truthy() {
		gl.Call("deleteTexture", t.tex)
	}
	if t.fbo.Truthy() {
		gl.Call("deleteFramebuffer", t.fbo)
	}
}

func bindTarget(t target, w, h int) {
	gl.Call("bindFramebuffer", gl.Get("FRAMEBUFFER"), t.fbo)
	gl.Call("viewport", 0, 0, w, h)
}

func bindTex(unit int, tex js.Value) {
	gl.Call("activeTexture", gl.Get("TEXTURE0").Int()+unit)
	gl.Call("bindTexture", gl.Get("TEXTURE_2D"), tex)
}

func fullscreen() {
	gl.Call("drawArrays", gl.Get("TRIANGLES"), 0, 3)
}

func compile(typ js.Value, src string) js.Value {
	s := gl.Call("createShader", typ)
	gl.Call("shaderSource", s, src)
	gl.Call("compileShader", s)
	if !gl.Call("getShaderParameter", s, gl.Get("COMPILE_STATUS")).Bool() {
		fail("着色器编译失败: " + gl.Call("getShaderInfoLog", s).String())
		return js.Undefined()
	}
	return s
}

func bindInput() {
	canvas.Call("addEventListener", "pointerdown", keep(js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]
		dragging = true
		lastX, lastY = e.Get("clientX").Float(), e.Get("clientY").Float()
		canvas.Call("setPointerCapture", e.Get("pointerId"))
		return nil
	})))

	canvas.Call("addEventListener", "pointermove", keep(js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]
		// pointerup 在 iframe 里可能丢失；用 buttons 复核，避免鼠标只是
		// 经过画布时视角也跟着乱转。
		if !dragging || e.Get("buttons").Int()&1 == 0 {
			dragging = false
			return nil
		}
		x, y := e.Get("clientX").Float(), e.Get("clientY").Float()
		yaw -= (x - lastX) * 0.006
		pitch = clamp(pitch+(y-lastY)*0.005, -maxPitch, maxPitch)
		lastX, lastY = x, y
		updatePanel()
		return nil
	})))

	for _, ev := range []string{"pointerup", "pointercancel"} {
		ev := ev
		clearDrag := keep(js.FuncOf(func(this js.Value, args []js.Value) any {
			dragging = false
			return nil
		}))
		canvas.Call("addEventListener", ev, clearDrag)
		// 指针被捕获后若在上层文档释放，canvas 收不到 pointerup，
		// 在 window 上再挂一层兜底。
		js.Global().Call("addEventListener", ev, clearDrag)
	}

	canvas.Call("addEventListener", "wheel", keep(js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]
		e.Call("preventDefault")
		dist = clamp(dist*math.Exp(e.Get("deltaY").Float()*0.001), 6, 40)
		updatePanel()
		return nil
	})))

	// 面板控件：宿主只提供按钮，状态与物理参数全在 Go 侧。
	bindButton := func(id string, onClick func()) {
		el := doc.Call("getElementById", id)
		if !el.Truthy() {
			return
		}
		el.Call("addEventListener", "click", keep(js.FuncOf(func(this js.Value, args []js.Value) any {
			onClick()
			updatePanel()
			return nil
		})))
	}
	bindButton("obj-toggle", func() { objType = (objType + 1) % 3 })
	bindButton("spin-toggle", func() { spin = nextValue(spin, []float64{0, 0.5, 0.9, 0.98}) })
	bindButton("bh2-toggle", func() { bh2On = !bh2On })
	bindButton("bh2-sep", func() { bh2Sep = nextValue(bh2Sep, []float64{6, 10, 16, 24}) })
	bindButton("bh2-mass", func() { bh2Mass = nextValue(bh2Mass, []float64{0.25, 0.5, 1, 1.5}) })

	doc.Call("addEventListener", "keydown", keep(js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]
		switch e.Get("key").String() {
		case "ArrowLeft":
			yaw -= 0.06
		case "ArrowRight":
			yaw += 0.06
		case "ArrowUp":
			pitch = clamp(pitch+0.03, -maxPitch, maxPitch)
		case "ArrowDown":
			pitch = clamp(pitch-0.03, -maxPitch, maxPitch)
		case " ":
			paused = !paused
		case "r", "R":
			yaw, pitch, dist, paused, simTime = 0.55, 0.10, 18.0, false, 0
		default:
			return nil
		}
		e.Call("preventDefault")
		updatePanel()
		return nil
	})))
}

func draw(this js.Value, args []js.Value) any {
	dt := 0.0
	if !lastFrame.IsZero() {
		dt = time.Since(lastFrame).Seconds()
	}
	lastFrame = time.Now()
	if !paused {
		simTime += dt
	}

	frames++
	if fpsStart.IsZero() {
		fpsStart = time.Now()
	}
	if elapsed := time.Since(fpsStart).Seconds(); elapsed >= 1 {
		fps = int(float64(frames) / elapsed)
		frames, fpsStart = 0, time.Now()
		updatePanel()
	}

	// 逐像素积分很吃 GPU：内部分辨率封顶 960px，CSS 负责放大到画布盒。
	w, h := canvas.Get("clientWidth").Int(), canvas.Get("clientHeight").Int()
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	bw, bh := w, h
	if w > 960 {
		s := 960.0 / float64(w)
		bw, bh = int(float64(w)*s+0.5), int(float64(h)*s+0.5)
	}
	if canvas.Get("width").Int() != bw {
		canvas.Set("width", bw)
	}
	if canvas.Get("height").Int() != bh {
		canvas.Set("height", bh)
	}

	// 脉冲通量按同一磁轴几何在 Go 侧算一份，给面板做量级参考。
	if frames%6 == 0 {
		flux, phase := pulseFlux()
		setText("stat-flux", fmt.Sprintf("%.2f · %.0f°", flux, phase))
	}

	bw2, bh2 := bw/2, bh/2
	if bw2 < 1 {
		bw2 = 1
	}
	if bh2 < 1 {
		bh2 = 1
	}
	if bw != tw || bh != th {
		freeTarget(sceneT)
		freeTarget(bloomA)
		freeTarget(bloomB)
		sceneT = makeTarget(bw, bh)
		bloomA = makeTarget(bw2, bh2)
		bloomB = makeTarget(bw2, bh2)
		tw, th = bw, bh
	}

	// 1. 场景：逐像素积分，线性光写进离屏纹理。
	bindTarget(sceneT, bw, bh)
	gl.Call("useProgram", sceneProg)
	gl.Call("uniform2f", uRes, bw, bh)
	gl.Call("uniform1f", uTime, simTime)
	gl.Call("uniform1f", uYaw, yaw)
	gl.Call("uniform1f", uPitch, pitch)
	gl.Call("uniform1f", uDist, dist)
	bh2rs := 0.0
	if bh2On {
		bh2rs = bh2Mass
	}
	gl.Call("uniform3f", uBH2Pos, bh2Sep, 0, 0)
	gl.Call("uniform1f", uBH2Rs, bh2rs)
	gl.Call("uniform1f", uType, objType)
	gl.Call("uniform1f", uSpin, spin)
	fullscreen()

	// 2. 亮部提取，降到半分辨率。
	bindTarget(bloomA, bw2, bh2)
	gl.Call("useProgram", brightProg)
	bindTex(0, sceneT.tex)
	gl.Call("uniform1i", uBrightScene, 0)
	gl.Call("uniform2f", uBrightRes, bw2, bh2)
	fullscreen()

	// 3. 可分离高斯模糊：横 → 纵。
	bindTarget(bloomB, bw2, bh2)
	gl.Call("useProgram", blurProg)
	bindTex(0, bloomA.tex)
	gl.Call("uniform1i", uBlurTex, 0)
	gl.Call("uniform2f", uBlurRes, bw2, bh2)
	gl.Call("uniform2f", uBlurDir, 1.0/float64(bw2), 0)
	fullscreen()

	bindTarget(bloomA, bw2, bh2)
	bindTex(0, bloomB.tex)
	gl.Call("uniform2f", uBlurDir, 0, 1.0/float64(bh2))
	fullscreen()

	// 4. 合成：场景 + 辉光 → ACES → gamma → 抖动，输出到画布。
	gl.Call("bindFramebuffer", gl.Get("FRAMEBUFFER"), js.ValueOf(nil))
	gl.Call("viewport", 0, 0, bw, bh)
	gl.Call("useProgram", compositeProg)
	bindTex(0, sceneT.tex)
	bindTex(1, bloomA.tex)
	gl.Call("uniform1i", uCompScene, 0)
	gl.Call("uniform1i", uCompBloom, 1)
	gl.Call("uniform2f", uCompRes, bw, bh)
	fullscreen()

	js.Global().Call("requestAnimationFrame", raf)
	return nil
}

// pulseFlux 返回脉冲星束流对准观测者的相对通量与磁轴相位，
// 与着色器里 magAxis / tilt 的几何保持一致，用于面板读数。
func pulseFlux() (float64, float64) {
	tilt, phase := 1.1, simTime*1.1
	mx := math.Sin(tilt) * math.Cos(phase)
	my := math.Cos(tilt)
	mz := math.Sin(tilt) * math.Sin(phase)
	fx, fy, fz := -math.Cos(yaw)*math.Cos(pitch), -math.Sin(pitch), -math.Sin(yaw)*math.Cos(pitch)
	align := math.Max(0, -(mx*fx+my*fy+mz*fz))
	return 0.35 + 0.65*align*align, math.Mod(phase*180/math.Pi, 360)
}

// nextValue 让面板按钮在一组取值间循环。
func nextValue(cur float64, vals []float64) float64 {
	for i, v := range vals {
		if math.Abs(v-cur) < 1e-6 {
			return vals[(i+1)%len(vals)]
		}
	}
	return vals[0]
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func setText(id, text string) {
	el := doc.Call("getElementById", id)
	if el.Truthy() {
		el.Set("textContent", text)
	}
}

// updatePanel 写回面板数值。面板 HTML 由 lab.js 的 PANEL.extra 提供，
// 两边只通过 DOM id 耦合。
func updatePanel() {
	setText("stat-dist", fmt.Sprintf("%.1f Rs", dist))
	setText("stat-pitch", fmt.Sprintf("%.0f°", pitch*180/math.Pi))
	setText("stat-fps", fmt.Sprintf("%d", fps))

	// ISCO 处迎面侧的最大增益，用来说明多普勒束流有多强。
	r := 3.0
	beta := math.Sqrt(0.5 / r)
	gamma := 1 / math.Sqrt(1-beta*beta)
	g := math.Sqrt(1-1/r) / (gamma * (1 - beta))
	setText("stat-g", fmt.Sprintf("×%.2f", g))

	setText("obj-toggle", []string{"史瓦西黑洞", "Kerr 黑洞", "中子星"}[objType])
	setText("spin-toggle", fmt.Sprintf("a=%.2f", spin))
	setText("bh2-toggle", map[bool]string{true: "移除", false: "添加"}[bh2On])
	setText("bh2-sep", fmt.Sprintf("%.0f Rs", bh2Sep))
	setText("bh2-mass", fmt.Sprintf("%.2f Rs", bh2Mass))
}

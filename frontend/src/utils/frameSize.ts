/**
 * 实验室应用的画面尺寸计算。
 *
 * 这块规则以前分散在 5 个应用的 `app.css` 里（各自一份 `data-view` 分支），
 * 宿主给的 iframe 两种模式尺寸却完全一样，于是 "fill" 只是把应用自己的
 * padding 归零——实测 snake 在两种模式下只差 10px。现在收拢到这一个函数，
 * 宿主算完直接写进 iframe 尺寸，应用只需要铺满。
 */

/** 视图模式。fullscreen 复用 fill 的算法。 */
export type FrameView = 'normal' | 'fill';

/** 应用上报的画布规格。 */
export interface CanvasSpec {
  /** 设计宽度，0 表示未上报/无固定画面。 */
  width: number;
  /** 设计高度，0 表示未上报/无固定画面。 */
  height: number;
  /** fill 时是否等比缩放。 */
  contain: boolean;
}

export interface FrameSize {
  width: number | string;
  height: number | string;
}

/** 未上报时的兜底：无固定比例、可拉伸（= 改造前的行为）。 */
export const NO_CANVAS: CanvasSpec = { width: 0, height: 0, contain: false };

/**
 * 算出画面在播放器里的实际像素尺寸。
 *
 *   normal — 按设计尺寸 1:1，**不放大**；播放器装不下才等比缩小。
 *            这样小画面不会被硬撑（doom 的 320×200 就保持 320×200），
 *            大画面也不会被裁掉。
 *   fill   — 铺满播放器。contain 时等比取最大内接矩形，否则宽高各拉各的。
 *
 * 没有设计尺寸的应用（width/height 为 0，典型是聊天室这类流式布局）两种模式
 * 都铺满：它本来就没有「画面」可缩放。
 */
export function computeFrameSize(
  view: FrameView,
  spec: CanvasSpec,
  box: { w: number; h: number },
): FrameSize {
  // 容器还没量到尺寸：先占满，等 ResizeObserver 回报后自然收敛。
  if (box.w <= 0 || box.h <= 0) return { width: '100%', height: '100%' };

  const { width: cw, height: ch, contain } = spec;

  // 没有固定画面：铺满，交给应用自己排流式布局。
  if (cw <= 0 || ch <= 0) return { width: '100%', height: '100%' };

  const ratio = cw / ch;

  if (view === 'normal') {
    // 原始尺寸优先：装得下就 1:1，装不下才等比缩到能装下。
    // 用 Math.min(1, ...) 而不是 Math.max：放大只发生在 fill。
    const scale = Math.min(1, box.w / cw, box.h / ch);
    return { width: Math.round(cw * scale), height: Math.round(ch * scale) };
  }

  // fill：contain 等比内接，否则拉伸铺满。
  if (contain) {
    return box.w / box.h > ratio
      ? { width: Math.round(box.h * ratio), height: box.h }
      : { width: box.w, height: Math.round(box.w / ratio) };
  }
  return { width: '100%', height: '100%' };
}

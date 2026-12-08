import { APPEARANCE_STORAGE_KEY, DEFAULT_APPEARANCE } from './types';
import type { AppearanceState, ThemeMode, ResolvedTheme } from './types';

/** 读取本地外观偏好；损坏或缺失时回落到默认值。 */
export function loadAppearance(): AppearanceState {
  try {
    const raw = localStorage.getItem(APPEARANCE_STORAGE_KEY);
    if (!raw) return { ...DEFAULT_APPEARANCE };
    const parsed = JSON.parse(raw) as Partial<AppearanceState>;
    return {
      themeMode: normalizeMode(parsed.themeMode),
      wallpaperId: typeof parsed.wallpaperId === 'string' ? parsed.wallpaperId : null,
      wallpaperName: typeof parsed.wallpaperName === 'string' ? parsed.wallpaperName : null,
      wallpaperUrl: typeof parsed.wallpaperUrl === 'string' ? parsed.wallpaperUrl : null,
      scrimOpacity: clampScrim(parsed.scrimOpacity),
    };
  } catch {
    return { ...DEFAULT_APPEARANCE };
  }
}

export function saveAppearance(state: AppearanceState): void {
  try {
    localStorage.setItem(APPEARANCE_STORAGE_KEY, JSON.stringify(state));
  } catch {
    // 隐私模式或配额耗尽时忽略，主题仍在本次会话内生效。
  }
}

export function normalizeMode(value: unknown): ThemeMode {
  return value === 'light' || value === 'dark' || value === 'system' ? value : DEFAULT_APPEARANCE.themeMode;
}

export function clampScrim(value: unknown): number {
  const n = typeof value === 'number' ? value : DEFAULT_APPEARANCE.scrimOpacity;
  return Math.min(100, Math.max(0, Math.round(n)));
}

export function systemPrefersDark(): boolean {
  return typeof window.matchMedia === 'function'
    ? window.matchMedia('(prefers-color-scheme: dark)').matches
    : false;
}

export function resolveTheme(mode: ThemeMode, systemDark: boolean): ResolvedTheme {
  return mode === 'system' ? (systemDark ? 'dark' : 'light') : mode;
}

/** 主题对应的 meta theme-color，浅色用亮底、暗色沿用原站色。 */
export function themeColorFor(theme: ResolvedTheme): string {
  return theme === 'dark' ? '#0a0e1a' : '#f7f9fc';
}

/**
 * 终端窗体的透明参数。
 *
 * 滑块越大越不透明。为了让"透明"始终可用又不牺牲可读性：
 * - 窗体不透明度有下限 PANE_MIN，滑到底也只到半透明，不会变成完全透视；
 * - 壁纸遮罩只承担一部分压暗，避免和窗体透明度叠加后把壁纸彻底盖住。
 * 没选壁纸时窗体与遮罩都是实色，视觉效果与改造前一致。
 */
export interface PaneMetrics {
  paneAlpha: number;
  scrimAlpha: number;
  blurPx: number;
  /** 窗体内面板色的基座透明度；1 表示完全不透明。 */
  cardAlpha: number;
  cardAlphaAlt: number;
}

const PANE_MIN = 0.30;
const PANE_RANGE = 0.40;
const SCRIM_MIN = 0.03;
const SCRIM_RANGE = 0.10;
const CARD_MIN = 0.34;
const CARD_RANGE = 0.42;
// 模糊只用来去掉壁纸的锐利边缘，过度模糊会让壁纸完全看不出内容
const BLUR_MAX = 2;

export function paneMetrics(scrimOpacity: number, hasWallpaper: boolean): PaneMetrics {
  // 没有壁纸时全部回到实色，与改造前一致
  if (!hasWallpaper) {
    return { paneAlpha: 1, scrimAlpha: 1, blurPx: 0, cardAlpha: 1, cardAlphaAlt: 1 };
  }
  const v = clampScrim(scrimOpacity) / 100;
  const cardAlpha = CARD_MIN + v * CARD_RANGE;
  return {
    paneAlpha: PANE_MIN + v * PANE_RANGE,
    // 遮罩留个下限，滑到最透也有一点压暗，亮色壁纸上文字仍然清楚
    scrimAlpha: SCRIM_MIN + v * SCRIM_RANGE,
    blurPx: BLUR_MAX,
    cardAlpha,
    // 次级面板再透一点，保留层次
    cardAlphaAlt: Math.max(0.30, cardAlpha - 0.08),
  };
}

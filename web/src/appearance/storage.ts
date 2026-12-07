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

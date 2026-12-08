import {
  createContext, useCallback, useContext, useEffect, useMemo, useState,
} from 'react';
import type { ReactNode } from 'react';
import type { AppearanceState, ResolvedTheme, ThemeMode, Wallpaper } from './types';
import {
  loadAppearance, paneMetrics, resolveTheme, saveAppearance, systemPrefersDark, themeColorFor,
} from './storage';

interface AppearanceContextValue {
  state: AppearanceState;
  resolvedTheme: ResolvedTheme;
  setThemeMode: (mode: ThemeMode) => void;
  setWallpaper: (wallpaper: Wallpaper | null) => void;
  setScrimOpacity: (value: number) => void;
}

const AppearanceContext = createContext<AppearanceContextValue | null>(null);

export function AppearanceProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AppearanceState>(loadAppearance);
  const [systemDark, setSystemDark] = useState(systemPrefersDark);

  // 监听系统主题变化（仅 system 模式实际影响展示）。
  useEffect(() => {
    if (typeof window.matchMedia !== 'function') return;
    const mq = window.matchMedia('(prefers-color-scheme: dark)');
    const onChange = (e: MediaQueryListEvent) => setSystemDark(e.matches);
    mq.addEventListener('change', onChange);
    return () => mq.removeEventListener('change', onChange);
  }, []);

  const resolvedTheme = resolveTheme(state.themeMode, systemDark);

  // 同步 <html> class 与 theme-color meta。
  useEffect(() => {
    const root = document.documentElement;
    if (resolvedTheme === 'dark') root.classList.add('dark');
    else root.classList.remove('dark');

    const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]');
    if (meta) meta.content = themeColorFor(resolvedTheme);
  }, [resolvedTheme]);

  // 持久化偏好。
  useEffect(() => {
    saveAppearance(state);
  }, [state]);

  // 把透明参数写进 CSS 变量，供壁纸层与终端窗体共用同一套取值。
  useEffect(() => {
    const root = document.documentElement;
    const { paneAlpha, scrimAlpha, blurPx, cardAlpha, cardAlphaAlt } =
      paneMetrics(state.scrimOpacity, !!state.wallpaperId);
    root.style.setProperty('--pane-alpha', String(paneAlpha));
    root.style.setProperty('--scrim-alpha', String(scrimAlpha));
    root.style.setProperty('--wp-blur', `${blurPx}px`);
    root.style.setProperty('--card-alpha-2', String(cardAlpha));
    root.style.setProperty('--card-alpha-3', String(cardAlphaAlt));
  }, [state.scrimOpacity, state.wallpaperId]);

  const setThemeMode = useCallback((themeMode: ThemeMode) => {
    setState(prev => ({ ...prev, themeMode }));
  }, []);

  const setWallpaper = useCallback((wallpaper: Wallpaper | null) => {
    setState(prev => wallpaper
      ? {
          ...prev,
          wallpaperId: wallpaper.id,
          wallpaperName: wallpaper.name,
          wallpaperUrl: wallpaper.url,
        }
      : { ...prev, wallpaperId: null, wallpaperName: null, wallpaperUrl: null });
  }, []);

  const setScrimOpacity = useCallback((value: number) => {
    setState(prev => ({ ...prev, scrimOpacity: Math.min(100, Math.max(0, Math.round(value))) }));
  }, []);

  const value = useMemo(
    () => ({ state, resolvedTheme, setThemeMode, setWallpaper, setScrimOpacity }),
    [state, resolvedTheme, setThemeMode, setWallpaper, setScrimOpacity],
  );

  return <AppearanceContext.Provider value={value}>{children}</AppearanceContext.Provider>;
}

export function useAppearance(): AppearanceContextValue {
  const ctx = useContext(AppearanceContext);
  if (!ctx) throw new Error('useAppearance must be used within AppearanceProvider');
  return ctx;
}

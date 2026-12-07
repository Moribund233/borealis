// 外观偏好类型：主题模式与壁纸选择都只存在浏览器本地，不落后端。

export type ThemeMode = 'light' | 'dark' | 'system';

export type ResolvedTheme = 'light' | 'dark';

export interface Wallpaper {
  id: string;
  name: string;
  url: string;
}

export interface AppearanceState {
  themeMode: ThemeMode;
  wallpaperId: string | null;
  wallpaperName: string | null;
  wallpaperUrl: string | null;
  /** 壁纸遮罩不透明度，0-100；数值越大文字越容易阅读。 */
  scrimOpacity: number;
}

export const DEFAULT_APPEARANCE: AppearanceState = {
  themeMode: 'dark',
  wallpaperId: null,
  wallpaperName: null,
  wallpaperUrl: null,
  scrimOpacity: 60,
};

export const APPEARANCE_STORAGE_KEY = 'borealis.appearance';

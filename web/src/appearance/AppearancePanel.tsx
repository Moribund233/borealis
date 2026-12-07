import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { useQuery } from '@tanstack/react-query';
import {
  Check, Image as ImageIcon, Loader2, Monitor, Moon, RotateCcw, Sun, X,
} from 'lucide-react';
import { fetchWallpapers } from '../services/api';
import type { Wallpaper } from '../services/api';
import type { ThemeMode } from './types';
import { useAppearance } from './AppearanceProvider';
import { useI18n } from '../i18n/LocaleProvider';
import type { MessageKey } from '../i18n/locales';

const THEME_OPTIONS: { mode: ThemeMode; labelKey: MessageKey; icon: typeof Sun }[] = [
  { mode: 'light', labelKey: 'appearance.theme.light', icon: Sun },
  { mode: 'dark', labelKey: 'appearance.theme.dark', icon: Moon },
  { mode: 'system', labelKey: 'appearance.theme.system', icon: Monitor },
];

interface AppearancePanelProps {
  /** 触发器在视口中的位置，用于把面板定位到按钮上方。 */
  anchor: { top: number; right: number };
  onClose: () => void;
}

export default function AppearancePanel({ anchor, onClose }: AppearancePanelProps) {
  const { state, setThemeMode, setWallpaper, setScrimOpacity } = useAppearance();
  const { t } = useI18n();
  const panelRef = useRef<HTMLDivElement>(null);
  const [tab, setTab] = useState<'theme' | 'wallpaper'>('theme');

  const { data: wallpapers, isLoading, isError } = useQuery({
    queryKey: ['wallpapers'],
    queryFn: fetchWallpapers,
    enabled: tab === 'wallpaper',
    staleTime: 1000 * 60 * 5,
  });

  // 点击外部或 Esc 关闭。面板通过 portal 挂在 body 下，需同时忽略触发器本身。
  useEffect(() => {
    const onPointerDown = (e: PointerEvent) => {
      const t = e.target as Node;
      if (panelRef.current?.contains(t)) return;
      if ((t as Element).closest?.('[data-appearance-toggle]')) return;
      onClose();
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    document.addEventListener('pointerdown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [onClose]);

  const panel = (
    <div
      ref={panelRef}
      className="fixed w-[300px] max-w-[calc(100vw-24px)] bg-surface-2 border border-border rounded-lg shadow-[0_16px_48px_rgba(0,0,0,0.4)] z-[9997] overflow-hidden font-mono text-xs"
      style={{ bottom: Math.max(8, window.innerHeight - anchor.top + 8), right: Math.max(8, window.innerWidth - anchor.right) }}
      role="dialog"
      aria-label={t('appearance.title')}
    >
      <div className="flex items-center justify-between px-3.5 py-2.5 border-b border-border">
        <span className="text-text font-bold flex items-center gap-1.5">
          <ImageIcon className="w-3.5 h-3.5 text-cyan" /> {t('appearance.title')}
        </span>
        <button onClick={onClose} className="text-text-dim hover:text-cyan" aria-label={t('common.close')}>
          <X className="w-3.5 h-3.5" />
        </button>
      </div>

      <div className="flex border-b border-border">
        {(['theme', 'wallpaper'] as const).map(key => (
          <button
            key={key}
            onClick={() => setTab(key)}
            className={`flex-1 py-2 transition-colors ${
              tab === key ? 'text-cyan border-b-2 border-cyan' : 'text-text-dim hover:text-text'
            }`}
          >
            {key === 'theme' ? t('appearance.tab.theme') : t('appearance.tab.wallpaper')}
          </button>
        ))}
      </div>

      {tab === 'theme' ? (
        <div className="p-3 space-y-2">
          {THEME_OPTIONS.map(({ mode, labelKey, icon: Icon }) => (
            <button
              key={mode}
              onClick={() => setThemeMode(mode)}
              className={`w-full flex items-center gap-2.5 px-3 py-2 rounded border transition-colors ${
                state.themeMode === mode
                  ? 'border-cyan/40 bg-cyan/10 text-cyan'
                  : 'border-border bg-surface-3 text-text-dim hover:border-cyan/30 hover:text-text'
              }`}
            >
              <Icon className="w-4 h-4" />
              <span className="flex-1 text-left">{t(labelKey)}</span>
              {state.themeMode === mode && <Check className="w-3.5 h-3.5" />}
            </button>
          ))}
        </div>
      ) : (
        <div className="p-3">
          {isLoading && (
            <div className="flex items-center justify-center py-6 text-text-dim gap-2">
              <Loader2 className="w-4 h-4 animate-spin" /> {t('appearance.wallpaper.loading')}
            </div>
          )}
          {isError && (
            <div className="py-6 text-center text-red">{t('appearance.wallpaper.failed')}</div>
          )}
          {!isLoading && !isError && (wallpapers?.length ?? 0) === 0 && (
            <div className="py-6 text-center text-text-dim">{t('appearance.wallpaper.empty')}</div>
          )}

          {!!wallpapers?.length && (
            <>
              <div className="grid grid-cols-3 gap-2 max-h-[200px] overflow-y-auto">
                {wallpapers.map((wp: Wallpaper) => (
                  <button
                    key={wp.id}
                    onClick={() => setWallpaper(wp)}
                    title={wp.name}
                    className={`relative aspect-video rounded overflow-hidden border transition-all ${
                      state.wallpaperId === wp.id
                        ? 'border-cyan ring-1 ring-cyan'
                        : 'border-border hover:border-cyan/50'
                    }`}
                  >
                    <img src={wp.url} alt={wp.name} className="w-full h-full object-cover" />
                    {state.wallpaperId === wp.id && (
                      <span className="absolute inset-0 flex items-center justify-center bg-cyan/20">
                        <Check className="w-4 h-4 text-cyan" />
                      </span>
                    )}
                  </button>
                ))}
              </div>

              <div className="mt-3 flex items-center gap-2">
                <button
                  onClick={() => setWallpaper(null)}
                  className="flex items-center gap-1 px-2 py-1 rounded border border-border text-text-dim hover:border-cyan hover:text-cyan transition-colors"
                >
                  <RotateCcw className="w-3 h-3" /> {t('appearance.wallpaper.default')}
                </button>
              </div>

              {state.wallpaperId && (
                <div className="mt-3">
                  <div className="flex items-center justify-between text-text-dim mb-1">
                    <span>{t('appearance.wallpaper.scrim')}</span>
                    <span>{state.scrimOpacity}%</span>
                  </div>
                  <input
                    type="range"
                    min={0}
                    max={100}
                    value={state.scrimOpacity}
                    onChange={e => setScrimOpacity(Number(e.target.value))}
                    className="w-full accent-cyan"
                  />
                </div>
              )}
            </>
          )}
        </div>
      )}
    </div>
  );

  return createPortal(panel, document.body);
}

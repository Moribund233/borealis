import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { useQuery } from '@tanstack/react-query';
import {
  Cloud, CloudFog, CloudLightning, CloudRain, CloudSnow, CloudSun, Sun, Wind, X,
} from 'lucide-react';
import { fetchSite } from '../../services/api';
import type { MessageKey } from '../../i18n/locales';
import { useI18n } from '../../i18n/LocaleProvider';

/**
 * 底部时钟展开面板：沿用主题/语言面板的定位与样式（锚点 + portal + shadow-pop），
 * 常规绘制大号数字时钟与天气，不用弹窗遮罩、不用 ASCII 艺术字。
 */

interface ClockPanelProps {
  /** 触发器在视口中的位置，用于把面板定位到按钮上方。 */
  anchor: { top: number; right: number };
  onClose: () => void;
}

// condition 关键词 → 图标 + i18n 文案
const WEATHER: { match: RegExp; icon: typeof Sun; label: MessageKey }[] = [
  { match: /雷|thunder|storm/i, icon: CloudLightning, label: 'weather.storm' },
  { match: /雪|snow/i, icon: CloudSnow, label: 'weather.snow' },
  { match: /雨|drizzle|shower|rain/i, icon: CloudRain, label: 'weather.rain' },
  { match: /雾|fog|mist|haze/i, icon: CloudFog, label: 'weather.fog' },
  { match: /风|wind/i, icon: Wind, label: 'weather.wind' },
  { match: /多云|阴|cloudy|overcast|cloud/i, icon: Cloud, label: 'weather.cloudy' },
  { match: /晴|sunny|clear|sun/i, icon: Sun, label: 'weather.sunny' },
];

function weatherInfo(condition?: string): { icon: typeof Sun; label: MessageKey } {
  if (!condition) return { icon: CloudSun, label: 'weather.unknown' };
  return WEATHER.find(w => w.match.test(condition)) ?? { icon: CloudSun, label: 'weather.unknown' };
}

export default function ClockPanel({ anchor, onClose }: ClockPanelProps) {
  const { t } = useI18n();
  const { data: site } = useQuery({ queryKey: ['site'], queryFn: fetchSite });
  const panelRef = useRef<HTMLDivElement>(null);
  const [now, setNow] = useState(new Date());

  useEffect(() => {
    const id = setInterval(() => setNow(new Date()), 1000);
    return () => clearInterval(id);
  }, []);

  // 点击外部或 Esc 关闭（与主题/语言面板一致；需忽略触发器本身）。
  useEffect(() => {
    const onPointerDown = (e: PointerEvent) => {
      const target = e.target as Node;
      if (panelRef.current?.contains(target)) return;
      if ((target as Element).closest?.('[data-clock-toggle]')) return;
      onClose();
    };
    const onKeyDown = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose(); };
    document.addEventListener('pointerdown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [onClose]);

  const h = String(now.getHours()).padStart(2, '0');
  const m = String(now.getMinutes()).padStart(2, '0');
  const s = String(now.getSeconds()).padStart(2, '0');

  const weather = site?.weather;
  const hasWeather = Boolean(weather?.temperature || weather?.condition || weather?.city);
  const info = weatherInfo(weather?.condition);
  const Icon = info.icon;

  const panel = (
    <div
      ref={panelRef}
      className="fixed w-[360px] max-w-[calc(100vw-24px)] bg-surface-2 border border-border rounded-lg shadow-pop z-[9997] overflow-hidden font-mono text-xs"
      style={{ bottom: Math.max(8, window.innerHeight - anchor.top + 8), right: Math.max(8, window.innerWidth - anchor.right) }}
      role="dialog"
      aria-label={t('clock.title')}
    >
      {/* 标题栏：与主题/语言面板一致的紧凑头部 */}
      <div className="flex items-center justify-between px-3.5 py-2.5 border-b border-border">
        <span className="text-text font-bold flex items-center gap-1.5">
          <Icon className="w-3.5 h-3.5 text-cyan" /> {t('clock.title')}
        </span>
        <button onClick={onClose} className="text-text-dim hover:text-cyan" aria-label={t('common.close')}>
          <X className="w-3.5 h-3.5" />
        </button>
      </div>

      {/* 大号数字时钟 */}
      <div className="px-4 py-5 text-center">
        <div className="text-cyan font-mono text-[44px] leading-none tracking-widest tabular-nums">
          {h}<span className="text-text-dim">:</span>{m}<span className="text-text-dim">:</span>{s}
        </div>
        <div className="mt-2 text-text-dim text-[11px]">
          {now.toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit', weekday: 'long' })}
        </div>
      </div>

      {/* 天气 */}
      <div className="px-4 pb-4">
        <div className="border-t border-border pt-3">
          {hasWeather ? (
            <div className="flex items-center gap-3">
              <Icon className="w-9 h-9 text-yellow shrink-0" />
              <div className="min-w-0">
                <div className="flex items-baseline gap-2">
                  <span className="text-2xl font-bold text-text">{weather?.temperature}</span>
                  <span className="text-text-dim text-[11px]">{weather?.condition || t(info.label)}</span>
                </div>
                <div className="text-text-dim text-[11px] mt-0.5 flex items-center gap-1">
                  <span className="text-purple">{weather?.city}</span>
                </div>
              </div>
            </div>
          ) : (
            <div className="text-center text-text-dim py-2">{t('clock.noWeather')}</div>
          )}
        </div>
      </div>
    </div>
  );

  return createPortal(panel, document.body);
}

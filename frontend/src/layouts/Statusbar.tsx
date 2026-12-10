import { useState, useEffect, useRef } from 'react';
import { AlertTriangle, BatteryFull, Check, Clock as ClockIcon, GitBranch, Zap } from 'lucide-react';
import AppearanceToggle from '../appearance/AppearanceToggle';
import LocaleToggle from '../i18n/LocaleToggle';
import ClockPanel from '../components/clock/ClockPanel';
import { useI18n } from '../i18n/LocaleProvider';

export default function Statusbar() {
  const { t } = useI18n();
  return (
    <div className="flex items-center justify-between px-3 h-7 bg-surface-2 border-t border-border text-[11px] text-text-dim shrink-0 overflow-hidden">
      <div className="flex items-center gap-2 sm:gap-4 flex-1 min-w-0 overflow-hidden">
        <span className="bg-cyan text-surface px-2 h-full flex items-center font-bold leading-none shrink-0">{t('statusbar.normal')}</span>
        <div className="hidden sm:flex items-center gap-4 truncate">
          <span className="text-purple truncate flex items-center gap-1"><GitBranch className="w-3 h-3" /> main</span>
          <span className="text-green truncate flex items-center gap-1"><Check className="w-3 h-3" /> {t('statusbar.synced')}</span>
          <span className="truncate flex items-center gap-1"><Zap className="w-3 h-3" /> {t('statusbar.errors', { count: 0 })}</span>
          <span className="text-yellow truncate flex items-center gap-1"><AlertTriangle className="w-3 h-3" /> {t('statusbar.warnings', { count: 2 })}</span>
        </div>
      </div>
      {/* 窄屏优先保留可操作的控件（模式、语言、主题、时钟），装饰性状态只在 sm 以上显示。 */}
      <div className="flex items-center gap-2 sm:gap-4 shrink-0">
        <LocaleToggle />
        <AppearanceToggle />
        <span className="hidden sm:inline">UTF-8</span>
        <span className="hidden sm:inline">LF</span>
        <span className="hidden sm:inline">Markdown</span>
        <Clock />
        <span className="hidden sm:flex items-center gap-1"><BatteryFull className="w-3 h-3" /> 100%</span>
      </div>
    </div>
  );
}

function Clock() {
  const { t } = useI18n();
  const [time, setTime] = useState(new Date());
  const [open, setOpen] = useState(false);
  const [anchor, setAnchor] = useState({ top: 0 });
  const btnRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    const id = setInterval(() => setTime(new Date()), 1000);
    return () => clearInterval(id);
  }, []);

  const h = String(time.getHours()).padStart(2, '0');
  const m = String(time.getMinutes()).padStart(2, '0');
  const s = String(time.getSeconds()).padStart(2, '0');

  const toggle = () => {
    if (!open && btnRef.current) {
      const r = btnRef.current.getBoundingClientRect();
      setAnchor({ top: r.top });
    }
    setOpen(v => !v);
  };

  return (
    <div data-clock-toggle className="relative">
      <button
        ref={btnRef}
        onClick={toggle}
        className="flex items-center gap-1 hover:text-cyan transition-colors"
        title={t('clock.title')}
        aria-label={t('clock.title')}
        aria-expanded={open}
      >
        <ClockIcon className="w-3 h-3" /> {h}:{m}:{s}
      </button>
      {open && <ClockPanel anchor={anchor} onClose={() => setOpen(false)} />}
    </div>
  );
}

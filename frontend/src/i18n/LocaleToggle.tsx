import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Check, Languages } from 'lucide-react';
import { LOCALES } from './locales';
import type { Locale } from './locales';
import { useI18n } from './LocaleProvider';

const LANGUAGE_NAMES: Record<Locale, string> = { zh: '简体中文', en: 'English' };

export default function LocaleToggle() {
  const { locale, setLocale } = useI18n();
  const [open, setOpen] = useState(false);
  const [anchor, setAnchor] = useState({ top: 0, right: 0 });
  const btnRef = useRef<HTMLButtonElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onPointerDown = (e: PointerEvent) => {
      const t = e.target as Node;
      if (panelRef.current?.contains(t)) return;
      if ((t as Element).closest?.('[data-locale-toggle]')) return;
      setOpen(false);
    };
    const onKeyDown = (e: KeyboardEvent) => { if (e.key === 'Escape') setOpen(false); };
    document.addEventListener('pointerdown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [open]);

  const toggle = () => {
    if (!open && btnRef.current) {
      const r = btnRef.current.getBoundingClientRect();
      setAnchor({ top: r.top, right: r.right });
    }
    setOpen(v => !v);
  };

  return (
    <div data-locale-toggle className="relative">
      <button
        ref={btnRef}
        onClick={toggle}
        className="flex items-center gap-1 text-text-dim hover:text-cyan transition-colors"
        title="Language / 语言"
        aria-label="Language"
        aria-expanded={open}
      >
        <Languages className="w-3 h-3" />
      </button>
      {open && createPortal(
        <div
          ref={panelRef}
          className="fixed w-[160px] bg-surface-2 border border-border rounded-lg shadow-[0_16px_48px_rgba(0,0,0,0.4)] z-[9997] overflow-hidden font-mono text-xs"
          style={{ bottom: Math.max(8, window.innerHeight - anchor.top + 8), right: Math.max(8, window.innerWidth - anchor.right) }}
          role="dialog"
          aria-label="Language"
        >
          <div className="px-3 py-2 border-b border-border text-text-dim text-[10px] uppercase tracking-wider">
            Language / 语言
          </div>
          {LOCALES.map(code => (
            <button
              key={code}
              onClick={() => { setLocale(code); setOpen(false); }}
              className={`w-full flex items-center justify-between px-3 py-2 text-left transition-colors ${
                locale === code ? 'text-cyan bg-cyan/10' : 'text-text-dim hover:text-text hover:bg-surface-3'
              }`}
            >
              {LANGUAGE_NAMES[code]}
              {locale === code && <Check className="w-3 h-3" />}
            </button>
          ))}
        </div>,
        document.body,
      )}
    </div>
  );
}

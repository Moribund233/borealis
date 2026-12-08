import { useRef, useState } from 'react';
import { Palette } from 'lucide-react';
import AppearancePanel from './AppearancePanel';
import { useI18n } from '../i18n/LocaleProvider';

export default function AppearanceToggle() {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const [anchor, setAnchor] = useState({ top: 0, right: 0 });
  const btnRef = useRef<HTMLButtonElement>(null);

  const toggle = () => {
    if (!open && btnRef.current) {
      const r = btnRef.current.getBoundingClientRect();
      setAnchor({ top: r.top, right: r.right });
    }
    setOpen(v => !v);
  };

  return (
    <div data-appearance-toggle className="relative">
      <button
        ref={btnRef}
        onClick={toggle}
        className="flex items-center gap-1 text-text-dim hover:text-cyan transition-colors"
        title={t('appearance.open')}
        aria-label={t('appearance.open')}
        aria-expanded={open}
      >
        <Palette className="w-3 h-3" />
      </button>
      {open && <AppearancePanel anchor={anchor} onClose={() => setOpen(false)} />}
    </div>
  );
}

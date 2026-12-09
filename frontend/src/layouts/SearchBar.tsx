import { useState } from 'react';
import { Search } from 'lucide-react';
import SearchModal from '../components/search/SearchModal';
import { useI18n } from '../i18n/LocaleProvider';

/**
 * 侧边栏搜索触发按钮。
 *
 * 点开后弹出终端风格的搜索窗（SearchModal），不再跳转独立结果页——
 * 弹窗更贴近"IDE 里 ctrl+shift+f"的直觉，也不会把读者从当前文章带走。
 */
export default function SearchBar() {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        aria-label={t('search.open')}
        className="flex items-center gap-2 w-[calc(100%-1.5rem)] mx-3 mb-3 px-3 py-2 bg-surface-3 border border-border rounded text-xs text-text-dim hover:border-cyan hover:text-text transition-colors"
      >
        <Search className="w-4 h-4 shrink-0" />
        <span className="flex-1 text-left truncate">{t('search.placeholder')}</span>
      </button>
      <SearchModal open={open} onClose={() => setOpen(false)} />
    </>
  );
}

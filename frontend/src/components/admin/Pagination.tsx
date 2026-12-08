import { ChevronLeft, ChevronRight } from 'lucide-react';
import { useI18n } from '../../i18n/LocaleProvider';

interface PaginationProps {
  page: number;
  totalPages: number;
  /** 当前页条数与总数，用于 "Showing x of y"。 */
  shown: number;
  total: number;
  onChange: (page: number) => void;
}

/**
 * 列表分页条。
 *
 * 页码按钮的窗口算法原先在五个页面里逐字重复（PostList / ProjectList / TagList /
 * CommentList），这里收敛成一处，避免改一处漏四处。
 */
export default function Pagination({ page, totalPages, shown, total, onChange }: PaginationProps) {
  const { t } = useI18n();

  // 最多显示 5 个页码，并让当前页尽量居中；接近两端时收拢窗口。
  const windowSize = Math.min(totalPages, 5);
  const start = Math.max(1, Math.min(page - 2, totalPages - windowSize + 1));

  return (
    <div className="flex items-center justify-between px-3.5 py-3 border-t border-border text-[11px] text-text-dim">
      <div>{t('common.showing', { shown, total })}</div>
      <div className="flex gap-1">
        <button
          onClick={() => onChange(Math.max(1, page - 1))}
          disabled={page <= 1}
          className="flex items-center gap-1 px-2 py-1 rounded border border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan transition-all text-[11px] font-mono disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
        >
          <ChevronLeft className="w-3 h-3" /> {t('action.prev')}
        </button>

        {Array.from({ length: windowSize }, (_, i) => start + i).map(p => (
          <button
            key={p}
            onClick={() => onChange(p)}
            className={`px-2.5 py-1 rounded border text-[11px] font-mono cursor-pointer transition-all ${
              p === page
                ? 'bg-cyan/15 border-cyan text-cyan'
                : 'border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan'
            }`}
          >
            {p}
          </button>
        ))}

        <button
          onClick={() => onChange(Math.min(totalPages, page + 1))}
          disabled={page >= totalPages}
          className="flex items-center gap-1 px-2 py-1 rounded border border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan transition-all text-[11px] font-mono disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
        >
          {t('action.next')} <ChevronRight className="w-3 h-3" />
        </button>
      </div>
    </div>
  );
}

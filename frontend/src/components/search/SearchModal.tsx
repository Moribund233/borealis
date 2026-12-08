import { useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { Loader2, RotateCcw, Search } from 'lucide-react';
import { fetchPosts, searchPosts } from '../../services/api';
import { pickRandom } from '../../utils/pickRandom';
import { useI18n } from '../../i18n/LocaleProvider';

interface SearchModalProps {
  open: boolean;
  onClose: () => void;
}

/** 结果行需要的最小字段集：搜索命中与空查询推荐共用一套渲染。 */
interface Row {
  id?: string;
  slug?: string;
  title?: string;
  excerpt?: string;
  readTime?: string;
}

/**
 * 终端风格的全文搜索弹窗（替代原先跳转 /search 独立页面）。
 *
 * 交互按命令行 grep 的直觉走：输入即查（200ms 防抖），↑/↓ 选中，回车打开，
 * Esc 或点击遮罩关闭。没输关键词时推荐 4 篇随机文章，可点「换一批」重掷。
 * 弹窗 portal 到 body，避免被侧边栏的 overflow 裁掉，也躲开 terminal-pane 的
 * 半透明继承，保证弹窗本身不透明。
 */
export default function SearchModal({ open, onClose }: SearchModalProps) {
  const { t } = useI18n();
  const navigate = useNavigate();
  const inputRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLDivElement>(null);

  const [q, setQ] = useState('');
  const [debounced, setDebounced] = useState('');
  const [active, setActive] = useState(0);
  // 仅用于「换一批」：改一下就重新洗牌推荐位。
  const [seed, setSeed] = useState(0);

  // 每次打开都从空查询开始，并聚焦输入框。
  useEffect(() => {
    if (!open) return;
    setQ('');
    setDebounced('');
    setActive(0);
    setSeed(0);
    const id = setTimeout(() => inputRef.current?.focus(), 30);
    return () => clearTimeout(id);
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const id = setTimeout(() => setDebounced(q.trim()), 200);
    return () => clearTimeout(id);
  }, [q, open]);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [open, onClose]);

  const {
    data, isFetching, isError, refetch,
  } = useQuery({
    queryKey: ['search', debounced],
    queryFn: () => searchPosts(debounced),
    enabled: open && debounced.length > 0,
    retry: false,
    staleTime: 1000 * 60,
  });

  // 推荐池：取最近一页文章，本地洗牌。后端没有随机推荐接口，这样不必新增契约。
  const { data: pool } = useQuery({
    queryKey: ['search-suggestions'],
    queryFn: () => fetchPosts(1, 20),
    enabled: open,
    staleTime: 1000 * 60 * 5,
    retry: false,
  });

  const suggestions = useMemo(
    () => pickRandom(pool?.list ?? [], 4),
    // seed 只用来触发重新洗牌，故意参与依赖
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [pool, seed],
  );

  const rows: Row[] = debounced.length > 0 ? (data?.list ?? []) : suggestions;

  useEffect(() => {
    setActive(0);
  }, [debounced, seed]);

  // 上下键选中项要始终可见。
  useEffect(() => {
    listRef.current?.children[active]?.scrollIntoView({ block: 'nearest' });
  }, [active]);

  if (!open) return null;

  const go = (slug?: string) => {
    if (!slug) return;
    onClose();
    navigate(`/article/${slug}`);
  };

  const onInputKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setActive(i => Math.min(i + 1, Math.max(0, rows.length - 1)));
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActive(i => Math.max(i - 1, 0));
    } else if (e.key === 'Enter') {
      e.preventDefault();
      go(rows[active]?.slug);
    }
  };

  const searching = debounced.length > 0;

  const modal = (
    <div
      className="fixed inset-0 z-[9998] flex items-start justify-center pt-[12vh] px-3 bg-[var(--overlay)] backdrop-blur-sm"
      onClick={e => { if (e.target === e.currentTarget) onClose(); }}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={t('search.open')}
        className="w-[680px] max-w-full bg-surface-2 border border-border rounded-lg shadow-modal overflow-hidden flex flex-col font-mono"
      >
        {/* Titlebar */}
        <div className="flex items-center gap-2 px-3 py-2 bg-surface-3 border-b border-border">
          <div className="flex gap-1.5 shrink-0">
            <div className="w-2.5 h-2.5 rounded-full bg-mac-red" />
            <div className="w-2.5 h-2.5 rounded-full bg-mac-yellow" />
            <div className="w-2.5 h-2.5 rounded-full bg-mac-green" />
          </div>
          <span className="ml-1 text-[11px] text-text-dim truncate">
            nexus@borealis: ~$ grep -r '{debounced || '...'}'
          </span>
        </div>

        {/* 输入行 */}
        <div className="flex items-center gap-2 px-3 py-2.5 border-b border-border">
          <Search className="w-4 h-4 text-cyan shrink-0" />
          <input
            ref={inputRef}
            value={q}
            onChange={e => setQ(e.target.value)}
            onKeyDown={onInputKeyDown}
            placeholder={t('search.placeholder')}
            aria-label={t('search.placeholder')}
            className="flex-1 min-w-0 bg-transparent border-none outline-none text-sm text-text placeholder:text-text-dim"
          />
          {isFetching && searching && <Loader2 className="w-3.5 h-3.5 text-text-dim animate-spin shrink-0" />}
        </div>

        {/* 空查询时的小标题：推荐 + 换一批 */}
        {!searching && (
          <div className="flex items-center justify-between px-3 pt-2 pb-1 text-[10px] text-text-dim">
            <span className="uppercase tracking-wider">{t('search.suggest')}</span>
            <button
              type="button"
              onClick={() => setSeed(s => s + 1)}
              className="flex items-center gap-1 hover:text-cyan transition-colors"
            >
              <RotateCcw className="w-3 h-3" /> {t('search.refresh')}
            </button>
          </div>
        )}

        {/* 结果 */}
        <div ref={listRef} className="max-h-[46vh] overflow-y-auto pb-1">
          {searching && isError ? (
            <div className="px-3 py-8 text-center text-xs text-red">
              {t('state.loadFailed')}{' '}
              <button onClick={() => refetch()} className="underline hover:text-cyan">
                {t('action.retry')}
              </button>
            </div>
          ) : rows.length === 0 ? (
            <div className="px-3 py-8 text-center text-xs text-text-dim">
              {isFetching ? t('common.loading') : searching ? t('search.noResults') : t('search.emptyQuery')}
            </div>
          ) : (
            rows.map((item, i) => (
              <button
                key={item.id ?? item.slug ?? i}
                type="button"
                onClick={() => go(item.slug)}
                onMouseEnter={() => setActive(i)}
                className={`w-full text-left px-3 py-2 border-l-2 transition-colors ${
                  i === active
                    ? 'bg-cyan/5 border-cyan'
                    : 'border-transparent hover:bg-surface-3'
                }`}
              >
                <div className="flex items-baseline gap-2">
                  <span className="text-[13px] font-sans text-text truncate flex-1">{item.title}</span>
                  <span className="text-[10px] text-text-dim shrink-0">{item.readTime}</span>
                </div>
                <div className="text-xs text-text-dim line-clamp-2 mt-0.5">{item.excerpt}</div>
              </button>
            ))
          )}
        </div>

        {/* 底部提示 */}
        <div className="flex items-center justify-between gap-3 px-3 py-1.5 border-t border-border text-[10px] text-text-dim">
          <span>{searching && data ? t('search.hits', { count: data.total }) : ''}</span>
          <span className="shrink-0">↑↓ select · ↵ open · esc close</span>
        </div>
      </div>
    </div>
  );

  return createPortal(modal, document.body);
}

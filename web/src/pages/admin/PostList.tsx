import { useEffect, useState, useCallback } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import {
  Search, Filter, ChevronLeft, ChevronRight,
  Check, X, Star, Pin, Eye, Trash2, Plus,
} from 'lucide-react';
import {
  fetchAdminPosts, deleteAdminPost, publishAdminPost, unpublishAdminPost,
  featureAdminPost, unfeatureAdminPost,
  pinAdminPost, unpinAdminPost,
} from '../../services/adminApi';
import type { AdminPostListItem, AdminPostPagination, BatchAction } from '../../services/adminApi';
import { batchAdminPosts } from '../../services/adminApi';
import { useI18n } from '../../i18n/LocaleProvider';

const STATUS_CFG: Record<string, { labelKey: Parameters<ReturnType<typeof useI18n>['t']>[0]; cls: string }> = {
  published:  { labelKey: 'option.published', cls: 'text-green border-green/20 bg-green/10' },
  draft:      { labelKey: 'option.draft',     cls: 'text-yellow border-yellow/20 bg-yellow/10' },
  scheduled:  { labelKey: 'option.scheduled', cls: 'text-cyan border-cyan/20 bg-cyan/10' },
};

export default function PostList() {
  const { t } = useI18n();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const token = searchParams.get('token') || '';
  const navTo = (path: string) => navigate(`${path}${token ? `?token=${token}` : ''}`);
  const [data, setData] = useState<AdminPostPagination | null>(null);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState('');
  const [page, setPage] = useState(1);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [batchMsg, setBatchMsg] = useState('');
  const [batchBusy, setBatchBusy] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetchAdminPosts({ search, status, page, page_size: 15 });
      setData(res);
    } finally {
      setLoading(false);
    }
  }, [search, status, page]);

  useEffect(() => { load(); }, [load]);

  const togglePublish = async (post: AdminPostListItem) => {
    if (post.status === 'published') {
      await unpublishAdminPost(post.id);
    } else {
      await publishAdminPost(post.id);
    }
    load();
  };

  const toggleFeature = async (post: AdminPostListItem) => {
    if (post.featured) {
      await unfeatureAdminPost(post.id);
    } else {
      await featureAdminPost(post.id);
    }
    load();
  };

  const togglePin = async (post: AdminPostListItem) => {
    if (post.topped) {
      await unpinAdminPost(post.id);
    } else {
      await pinAdminPost(post.id);
    }
    load();
  };

  const handleDelete = async (id: string) => {
    await deleteAdminPost(id);
    load();
  };

  const toggleSelect = (id: string) => {
    setSelected(prev => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id); else next.add(id);
      return next;
    });
  };

  const toggleSelectAll = () => {
    const ids = data?.list.map(p => p.id) ?? [];
    const allSelected = ids.length > 0 && ids.every(id => selected.has(id));
    setSelected(allSelected ? new Set() : new Set(ids));
  };

  const handleBatch = async (action: BatchAction) => {
    if (selected.size === 0 || batchBusy) return;
    if (action === 'delete' && !window.confirm(t('batch.confirmDelete', { count: selected.size }))) return;
    setBatchBusy(true);
    setBatchMsg('');
    try {
      const res = await batchAdminPosts(action, Array.from(selected));
      setBatchMsg(t('batch.result', { succeeded: res.succeeded, total: res.total, failed: res.failed }));
      setSelected(new Set());
      load();
    } catch (err) {
      setBatchMsg(err instanceof Error ? err.message : t('editor.saveFailed'));
    } finally {
      setBatchBusy(false);
    }
  };

  const totalPages = data ? Math.ceil(data.total / data.size) : 1;

  return (
    <div className="max-w-full space-y-5 fade-in">
      {/* Header */}
      <div className="flex items-start justify-between gap-5 flex-wrap">
        <div>
          <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent leading-tight">
            ls -la ./content/posts/
          </h1>
          <div className="text-xs text-text-dim mt-1">
            <span className="text-purple">pwd</span> = <span className="text-green">~/content/posts</span>{' '}
            <span className="text-text-dim">|</span>{' '}
            <span className="text-cyan">wc -l</span> = <span className="text-yellow">{data?.total ?? '...'}</span>
          </div>
        </div>
        <button
          onClick={() => navTo('new')}
          className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer"
        >
          <Plus className="w-3 h-3" /> {t('editor.newPost')}
        </button>
      </div>

      {/* Filter bar */}
      <div className="flex items-center gap-3 px-4 py-3 bg-surface-2 border border-border rounded-lg flex-wrap">
        <div className="flex items-center gap-2 flex-1 min-w-[200px]">
          <Search className="w-3.5 h-3.5 text-text-dim shrink-0" />
          <input
            className="flex-1 bg-surface-3 border border-border rounded px-2.5 py-1.5 text-xs text-text font-mono outline-none focus:border-cyan transition-colors"
            placeholder="grep -i ..."
            value={search}
            onChange={e => { setSearch(e.target.value); setPage(1); }}
          />
          <kbd className="text-[10px] px-1.5 py-0.5 bg-surface border border-border rounded text-text-dim">/</kbd>
        </div>

        <div className="flex items-center gap-2">
          <Filter className="w-3 h-3 text-text-dim" />
          <select
            className="bg-surface-3 border border-border rounded px-2 py-1.5 text-[11px] text-text-dim font-mono outline-none focus:border-cyan cursor-pointer"
            value={status}
            onChange={e => { setStatus(e.target.value); setPage(1); }}
          >
            <option value="">{t('label.allStatus')}</option>
            <option value="published">{t('option.published')}</option>
            <option value="draft">{t('option.draft')}</option>
            <option value="scheduled">{t('option.scheduled')}</option>
          </select>
        </div>

        <div className="text-[11px] text-text-dim ml-auto">
          {t('common.showing', { shown: data?.list.length ?? 0, total: data?.total ?? 0 })} ·{' '}
          <span className="text-yellow">{page}/{totalPages}</span>
        </div>
      </div>

      {/* Batch toolbar */}
      {selected.size > 0 && (
        <div className="flex items-center gap-2 px-4 py-2.5 bg-cyan/[0.06] border border-cyan/30 rounded-lg flex-wrap text-[11px] font-mono">
          <span className="text-cyan font-bold">{t('batch.selected', { count: selected.size })}</span>
          <span className="text-text-dim">{t('batch.actionLabel')}</span>
          {([
            ['publish', 'batch.publish'], ['unpublish', 'batch.unpublish'],
            ['feature', 'batch.feature'], ['unfeature', 'batch.unfeature'],
            ['pin', 'batch.pin'], ['unpin', 'batch.unpin'], ['delete', 'batch.delete'],
          ] as [BatchAction, Parameters<typeof t>[0]][]).map(([action, key]) => (
            <button
              key={action}
              onClick={() => handleBatch(action)}
              disabled={batchBusy}
              className={`px-2 py-1 rounded border transition-all cursor-pointer disabled:opacity-50 ${
                action === 'delete'
                  ? 'border-red/40 text-red hover:bg-red/10'
                  : 'border-border text-text-dim hover:border-cyan hover:text-cyan'
              }`}
            >
              {t(key)}
            </button>
          ))}
          <button onClick={() => setSelected(new Set())} className="ml-auto text-text-dim hover:text-cyan cursor-pointer">
            {t('batch.clear')}
          </button>
        </div>
      )}

      {/* 批量结果独立展示：选择清空后工具栏会消失，消息必须留在页面上 */}
      {batchMsg && (
        <div className="text-[11px] font-mono text-green px-1">{batchMsg}</div>
      )}

      {/* Table */}
      <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full border-collapse">
            <thead>
              <tr className="bg-surface-3 border-b border-border">
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-8">
                  <input type="checkbox" checked={!!data?.list.length && data.list.every(p => selected.has(p.id))} onChange={toggleSelectAll}
                    className="accent-cyan cursor-pointer w-3 h-3" aria-label="select all" />
                </th>
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal">{t('label.title')}</th>
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-24">{t('label.status')}</th>
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-20">{t('label.views')}</th>
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-28">{t('label.date')}</th>
                <th className="text-right px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-28">{t('label.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={6} className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</td></tr>
              ) : data?.list.length === 0 ? (
                <tr><td colSpan={6} className="text-center py-12 text-text-dim text-sm">{t('empty.posts')}</td></tr>
              ) : (
                data?.list.map(post => {
                  const sc = STATUS_CFG[post.status] || STATUS_CFG.draft;
                  return (
                    <tr key={post.id} className="border-b border-border/50 hover:bg-cyan/[0.03] transition-colors">
                      <td className="px-3.5 py-3 align-middle">
                        <div className="flex flex-col gap-1 items-start">
                          <input type="checkbox" checked={selected.has(post.id)} onChange={() => toggleSelect(post.id)}
                            className="accent-cyan cursor-pointer w-3 h-3" aria-label={`select ${post.title}`} />
                          <div className="flex gap-0.5">
                            {post.featured && <Star className="w-3 h-3 text-yellow fill-yellow" />}
                            {post.topped && <Pin className="w-3 h-3 text-cyan" />}
                          </div>
                        </div>
                      </td>
                      <td className="px-3.5 py-3 align-middle">
                        <div className="text-sm text-text hover:text-cyan cursor-pointer transition-colors"
                          onClick={() => navTo(`edit/${post.id}`)}>
                          {post.title}
                        </div>
                        <div className="flex gap-2 items-center text-[11px] text-text-dim mt-0.5">
                          {post.tags.map(t => (
                            <span key={t.id} className="text-[10px] px-1.5 py-0.5 rounded bg-surface-3 border border-border text-text-dim">
                              {t.label}
                            </span>
                          ))}
                          {post.slug && (
                            <>
                              <span className="opacity-30">/</span>
                              <span>{post.slug}</span>
                            </>
                          )}
                        </div>
                      </td>
                      <td className="px-3.5 py-3 align-middle">
                        <span className={`inline-flex items-center gap-1 text-[10px] px-2 py-0.5 rounded border ${sc.cls}`}>
                          {post.status === 'published' ? <Check className="w-2.5 h-2.5" /> : <X className="w-2.5 h-2.5" />}
                          {t(sc.labelKey)}
                        </span>
                      </td>
                      <td className="px-3.5 py-3 align-middle text-sm text-text-dim">
                        <span className="flex items-center gap-1">
                          <Eye className="w-3 h-3" /> {post.views}
                        </span>
                      </td>
                      <td className="px-3.5 py-3 align-middle text-sm text-text-dim">
                        {post.date || post.created_at}
                      </td>
                      <td className="px-3.5 py-3 align-middle text-right">
                        <div className="flex gap-1 justify-end">
                          <button
                            onClick={() => togglePin(post)}
                            className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-cyan hover:text-cyan transition-all font-mono cursor-pointer"
                            title={post.topped ? t('batch.unpin') : t('batch.pin')}
                          >
                            <Pin className="w-3 h-3" />
                          </button>
                          <button
                            onClick={() => navTo(`edit/${post.id}`)}
                            className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-cyan hover:text-cyan transition-all font-mono cursor-pointer"
                            title={t('action.edit')}
                          >{t('action.edit')}</button>
                          <button
                            onClick={() => togglePublish(post)}
                            className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-cyan hover:text-cyan transition-all font-mono cursor-pointer"
                            title={post.status === 'published' ? t('batch.unpublish') : t('batch.publish')}
                          >
                            {post.status === 'published' ? t('batch.unpublish') : t('batch.publish')}
                          </button>
                          <button
                            onClick={() => toggleFeature(post)}
                            className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-cyan hover:text-cyan transition-all font-mono cursor-pointer"
                            title={post.featured ? t('batch.unfeature') : t('batch.feature')}
                          >
                            {post.featured ? t('batch.unfeature') : t('batch.feature')}
                          </button>
                          <button
                            onClick={() => handleDelete(post.id)}
                            className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-red hover:text-red transition-all font-mono cursor-pointer"
                          >
                            <Trash2 className="w-3 h-3" />
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination */}
        {data && (
          <div className="flex items-center justify-between px-3.5 py-3 border-t border-border text-[11px] text-text-dim">
            <div>
              {t('common.showing', { shown: data.list.length, total: data.total })}
            </div>
            <div className="flex gap-1">
              <button
                onClick={() => setPage(p => Math.max(1, p - 1))}
                disabled={page <= 1}
                className="flex items-center gap-1 px-2 py-1 rounded border border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan transition-all text-[11px] font-mono disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
              >
                <ChevronLeft className="w-3 h-3" /> {t('action.prev')}
              </button>
              {Array.from({ length: Math.min(totalPages, 5) }, (_, i) => {
                const start = Math.max(1, Math.min(page - 2, totalPages - 4));
                const p = start + i;
                if (p > totalPages) return null;
                return (
                  <button
                    key={p}
                    onClick={() => setPage(p)}
                    className={`px-2.5 py-1 rounded border text-[11px] font-mono cursor-pointer transition-all ${
                      p === page
                        ? 'bg-cyan/15 border-cyan text-cyan'
                        : 'border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan'
                    }`}
                  >
                    {p}
                  </button>
                );
              })}
              <button
                onClick={() => setPage(p => Math.min(totalPages, p + 1))}
                disabled={page >= totalPages}
                className="flex items-center gap-1 px-2 py-1 rounded border border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan transition-all text-[11px] font-mono disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
              >
                {t('action.next')} <ChevronRight className="w-3 h-3" />
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

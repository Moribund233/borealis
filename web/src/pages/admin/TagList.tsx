import { useEffect, useState, useCallback } from 'react';
import {
  Tag, Search, ChevronLeft, ChevronRight,
  Pencil, Trash2, Plus, Check, X,
} from 'lucide-react';
import {
  fetchAdminTags, createAdminTag, updateAdminTag, deleteAdminTag,
} from '../../services/adminApi';
import type { AdminTagItem, AdminTagPagination } from '../../services/adminApi';
import { useI18n } from '../../i18n/LocaleProvider';

export default function TagList() {
  const { t } = useI18n();
  const [data, setData] = useState<AdminTagPagination | null>(null);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState('');
  const [page, setPage] = useState(1);
  const [editing, setEditing] = useState<string | null>(null);
  const [editLabel, setEditLabel] = useState('');
  const [createMode, setCreateMode] = useState(false);
  const [newLabel, setNewLabel] = useState('');

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetchAdminTags({ search, page, page_size: 20 });
      setData(res);
    } finally {
      setLoading(false);
    }
  }, [search, page]);

  useEffect(() => { load(); }, [load]);

  const handleCreate = async () => {
    const label = newLabel.trim();
    if (!label) return;
    await createAdminTag({ label });
    setNewLabel('');
    setCreateMode(false);
    load();
  };

  const handleUpdate = async (id: string) => {
    const label = editLabel.trim();
    if (!label) return;
    await updateAdminTag(id, { label });
    setEditing(null);
    load();
  };

  const handleDelete = async (id: string) => {
    await deleteAdminTag(id);
    load();
  };

  const startEdit = (tag: AdminTagItem) => {
    setEditing(tag.id);
    setEditLabel(tag.label);
  };

  const totalPages = data ? Math.ceil(data.total / data.size) : 1;

  return (
    <div className="max-w-full space-y-5 fade-in">
      <div className="flex items-start justify-between gap-5 flex-wrap">
        <div>
          <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent leading-tight">
            ls -la ./content/tags/
          </h1>
          <div className="text-xs text-text-dim mt-1">
            <span className="text-purple">pwd</span> = <span className="text-green">~/content/tags</span>{' '}
            <span className="text-text-dim">|</span>{' '}
            <span className="text-cyan">wc -l</span> = <span className="text-yellow">{data?.total ?? '...'}</span>
          </div>
        </div>
      </div>

      <div className="flex items-center gap-3 px-4 py-3 bg-surface-2 border border-border rounded-lg flex-wrap">
        <div className="flex items-center gap-2 flex-1 min-w-[200px]">
          <Search className="w-3.5 h-3.5 text-text-dim shrink-0" />
          <input
            className="flex-1 bg-surface-3 border border-border rounded px-2.5 py-1.5 text-xs text-text font-mono outline-none focus:border-cyan transition-colors"
            placeholder="grep -i ..."
            value={search}
            onChange={e => { setSearch(e.target.value); setPage(1); }}
          />
        </div>

        <button
          onClick={() => { setCreateMode(true); setNewLabel(''); }}
          className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer"
        >
          <Plus className="w-3 h-3" /> New Tag
        </button>

        <div className="text-[11px] text-text-dim ml-auto">
          <span className="text-green">{data?.total ?? 0}</span> tags
          {' · '}
          <span className="text-yellow">{page}/{totalPages}</span> pages
        </div>
      </div>

      {/* Inline create */}
      {createMode && (
        <div className="flex items-center gap-2 px-4 py-3 bg-surface-2 border border-cyan/30 rounded-lg">
          <Tag className="w-3.5 h-3.5 text-cyan shrink-0" />
          <input
            className="flex-1 bg-surface-3 border border-border rounded px-2.5 py-1.5 text-xs text-text font-mono outline-none focus:border-cyan transition-colors"
            placeholder="tag label"
            value={newLabel}
            autoFocus
            onChange={e => setNewLabel(e.target.value)}
            onKeyDown={e => { if (e.key === 'Enter') handleCreate(); if (e.key === 'Escape') setCreateMode(false); }}
          />
          <button onClick={handleCreate} className="px-2 py-1 text-[10px] rounded border border-green/30 bg-green/10 text-green hover:bg-green/20 transition-all font-mono cursor-pointer"><Check className="w-3 h-3" /></button>
          <button onClick={() => setCreateMode(false)} className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-red hover:text-red transition-all font-mono cursor-pointer"><X className="w-3 h-3" /></button>
        </div>
      )}

      <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full border-collapse">
            <thead>
              <tr className="bg-surface-3 border-b border-border">
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal">{t('label.label')}</th>
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal">{t('label.class')}</th>
                <th className="text-right px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-28">{t('label.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={3} className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</td></tr>
              ) : data?.list.length === 0 ? (
                <tr><td colSpan={3} className="text-center py-12 text-text-dim text-sm">{t('empty.tags')}</td></tr>
              ) : (
                data?.list.map(tag => (
                  <tr key={tag.id} className="border-b border-border/50 hover:bg-cyan/[0.03] transition-colors">
                    <td className="px-3.5 py-3 align-middle">
                      {editing === tag.id ? (
                        <div className="flex items-center gap-2">
                          <input
                            className="bg-surface-3 border border-border rounded px-2 py-1 text-xs text-text font-mono outline-none focus:border-cyan transition-colors w-40"
                            value={editLabel}
                            autoFocus
                            onChange={e => setEditLabel(e.target.value)}
                            onKeyDown={e => { if (e.key === 'Enter') handleUpdate(tag.id); if (e.key === 'Escape') setEditing(null); }}
                          />
                          <button onClick={() => handleUpdate(tag.id)} className="px-1.5 py-1 text-[10px] rounded border border-green/30 bg-green/10 text-green hover:bg-green/20 transition-all font-mono cursor-pointer"><Check className="w-3 h-3" /></button>
                          <button onClick={() => setEditing(null)} className="px-1.5 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-red hover:text-red transition-all font-mono cursor-pointer"><X className="w-3 h-3" /></button>
                        </div>
                      ) : (
                        <div className="flex items-center gap-2 text-sm text-text">
                          <Tag className="w-3.5 h-3.5 text-text-dim" />
                          {tag.label}
                        </div>
                      )}
                    </td>
                    <td className="px-3.5 py-3 align-middle">
                      {tag.class_name && (
                        <span className="text-[10px] px-1.5 py-0.5 rounded bg-surface-3 border border-border text-text-dim">
                          {tag.class_name}
                        </span>
                      )}
                    </td>
                    <td className="px-3.5 py-3 align-middle text-right">
                      <div className="flex gap-1 justify-end">
                        <button
                          onClick={() => startEdit(tag)}
                          className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-cyan hover:text-cyan transition-all font-mono cursor-pointer"
                        >
                          <Pencil className="w-3 h-3" />
                        </button>
                        <button
                          onClick={() => handleDelete(tag.id)}
                          className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-red hover:text-red transition-all font-mono cursor-pointer"
                        >
                          <Trash2 className="w-3 h-3" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {data && (
          <div className="flex items-center justify-between px-3.5 py-3 border-t border-border text-[11px] text-text-dim">
            <div>
              Showing <span className="text-cyan">{data.list.length}</span> of{' '}
              <span className="text-green">{data.total}</span> tags
            </div>
            <div className="flex gap-1">
              <button
                onClick={() => setPage(p => Math.max(1, p - 1))}
                disabled={page <= 1}
                className="flex items-center gap-1 px-2 py-1 rounded border border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan transition-all text-[11px] font-mono disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
              >
                <ChevronLeft className="w-3 h-3" /> Prev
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
                Next <ChevronRight className="w-3 h-3" />
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

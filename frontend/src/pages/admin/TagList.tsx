import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import {
  Tag, Search, Pencil, Trash2, Plus, Check, X,
} from 'lucide-react';
import {
  fetchAdminTags, createAdminTag, updateAdminTag, deleteAdminTag,
} from '../../services/adminApi';
import type { AdminTagItem } from '../../types/admin';
import { useListQuery } from '../../hooks/useListQuery';
import Pagination from '../../components/admin/Pagination';
import LoadError from '../../components/ui/LoadError';
import { useI18n } from '../../i18n/LocaleProvider';

export default function TagList() {
  const { t } = useI18n();
  const qc = useQueryClient();
  const {
    data, loading, isError, error, refetch, search, setSearch, page, setPage, totalPages,
  } = useListQuery<AdminTagItem>('admin-tags', params => fetchAdminTags(params));

  const [editing, setEditing] = useState<string | null>(null);
  const [editLabel, setEditLabel] = useState('');
  const [createMode, setCreateMode] = useState(false);
  const [newLabel, setNewLabel] = useState('');

  // 写操作成功后统一失效列表查询，页面不再手工 reload()。
  const invalidate = () => qc.invalidateQueries({ queryKey: ['admin-tags'] });
  const createMut = useMutation({ mutationFn: (label: string) => createAdminTag({ label }), onSuccess: invalidate });
  const updateMut = useMutation({
    mutationFn: (v: { id: string; label: string }) => updateAdminTag(v.id, { label: v.label }),
    onSuccess: invalidate,
  });
  const deleteMut = useMutation({ mutationFn: (id: string) => deleteAdminTag(id), onSuccess: invalidate });

  const handleCreate = async () => {
    const label = newLabel.trim();
    if (!label) return;
    await createMut.mutateAsync(label);
    setNewLabel('');
    setCreateMode(false);
  };

  const handleUpdate = async (id: string) => {
    const label = editLabel.trim();
    if (!label) return;
    await updateMut.mutateAsync({ id, label });
    setEditing(null);
  };

  const handleDelete = async (id: string) => {
    await deleteMut.mutateAsync(id);
  };

  const startEdit = (tag: AdminTagItem) => {
    setEditing(tag.id);
    setEditLabel(tag.label);
  };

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
            onChange={e => setSearch(e.target.value)}
          />
        </div>

        <button
          onClick={() => { setCreateMode(true); setNewLabel(''); }}
          className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer"
        >
          <Plus className="w-3 h-3" /> {t('action.create')} Tag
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
                <th className="text-left px-3.5 py-2.5 text-text-dim uppercase tracking-wider font-normal label-meta">{t('label.label')}</th>
                <th className="text-left px-3.5 py-2.5 text-text-dim uppercase tracking-wider font-normal label-meta">{t('label.class')}</th>
                <th className="text-right px-3.5 py-2.5 text-text-dim uppercase tracking-wider font-normal label-meta w-28">{t('label.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {isError ? (
              <tr><td colSpan={3} className="py-6 px-3"><LoadError error={error} onRetry={() => refetch()} what="tags" /></td></tr>
            ) : loading ? (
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
          <Pagination
            page={page}
            totalPages={totalPages}
            shown={data.list.length}
            total={data.total}
            onChange={setPage}
          />
        )}
      </div>
    </div>
  );
}

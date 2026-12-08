import { useEffect, useState, useCallback } from 'react';
import {
  ChevronLeft, ChevronRight,
  Check, Trash2,
} from 'lucide-react';
import {
  fetchAdminComments, approveAdminComment, rejectAdminComment, deleteAdminComment,
} from '../../services/adminApi';
import type { AdminCommentPagination } from '../../services/adminApi';
import { useI18n } from '../../i18n/LocaleProvider';

export default function CommentList() {
  const { t } = useI18n();
  const [data, setData] = useState<AdminCommentPagination | null>(null);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetchAdminComments({ page, pageSize: 20 });
      setData(res);
    } finally {
      setLoading(false);
    }
  }, [page]);

  useEffect(() => { load(); }, [load]);

  const handleApprove = async (id: string) => {
    await approveAdminComment(id);
    load();
  };

  const handleReject = async (id: string) => {
    await rejectAdminComment(id);
    load();
  };

  const handleDelete = async (id: string) => {
    await deleteAdminComment(id);
    load();
  };

  const totalPages = data ? Math.ceil(data.total / data.size) : 1;

  return (
    <div className="max-w-full space-y-5 fade-in">
      <div className="flex items-start justify-between gap-5 flex-wrap">
        <div>
          <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent leading-tight">
            cat ./var/log/comments
          </h1>
          <div className="text-xs text-text-dim mt-1">
            <span className="text-purple">pwd</span> = <span className="text-green">~/var/log/comments</span>{' '}
            <span className="text-text-dim">|</span>{' '}
            <span className="text-cyan">wc -l</span> = <span className="text-yellow">{data?.total ?? '...'}</span>
          </div>
        </div>
      </div>

      <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full border-collapse">
            <thead>
              <tr className="bg-surface-3 border-b border-border">
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal">{t('label.author')}</th>
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal">{t('label.contentShort')}</th>
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-40">{t('nav.articles')}</th>
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-24">{t('label.status')}</th>
                <th className="text-left px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-28">{t('label.date')}</th>
                <th className="text-right px-3.5 py-2.5 text-[10px] text-text-dim uppercase tracking-wider font-normal w-24">{t('label.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={6} className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</td></tr>
              ) : data?.list.length === 0 ? (
                <tr><td colSpan={6} className="text-center py-12 text-text-dim text-sm">{t('empty.comments')}</td></tr>
              ) : (
                data?.list.map(comment => (
                  <tr key={comment.id} className="border-b border-border/50 hover:bg-cyan/[0.03] transition-colors">
                    <td className="px-3.5 py-3 align-middle">
                      <div className="text-sm text-text">{comment.author}</div>
                      <div className="text-[11px] text-text-dim">{comment.email}</div>
                    </td>
                    <td className="px-3.5 py-3 align-middle text-sm text-text-dim max-w-xs truncate">
                      {comment.content}
                    </td>
                    <td className="px-3.5 py-3 align-middle text-sm text-text-dim truncate max-w-[160px]">
                      {comment.postTitle}
                    </td>
                    <td className="px-3.5 py-3 align-middle">
                      {comment.isApproved ? (
                        <span className="inline-flex items-center gap-1 text-[10px] px-2 py-0.5 rounded border text-green border-green/20 bg-green/10">
                          <Check className="w-2.5 h-2.5" /> {t('status.approved')}
                        </span>
                      ) : (
                        <span className="inline-flex items-center gap-1 text-[10px] px-2 py-0.5 rounded border text-yellow border-yellow/20 bg-yellow/10">
                          {t('status.pending')}
                        </span>
                      )}
                    </td>
                    <td className="px-3.5 py-3 align-middle text-sm text-text-dim">
                      {comment.createdAt}
                    </td>
                    <td className="px-3.5 py-3 align-middle text-right">
                      <div className="flex gap-1 justify-end">
                        {!comment.isApproved && (
                          <button
                            onClick={() => handleApprove(comment.id)}
                            className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-green hover:text-green transition-all font-mono cursor-pointer"
                          >
                            {t('action.approve')}
                          </button>
                        )}
                        {comment.isApproved && (
                          <button
                            onClick={() => handleReject(comment.id)}
                            className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-yellow hover:text-yellow transition-all font-mono cursor-pointer"
                          >
                            {t('action.reject')}
                          </button>
                        )}
                        <button
                          onClick={() => handleDelete(comment.id)}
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
              {t('comment.showing', { shown: data.list.length, total: data.total })}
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

import { Fragment, useEffect, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { Check, Trash2 } from 'lucide-react';
import {
  fetchAdminComments, fetchAdminLabComments,
  approveAdminComment, rejectAdminComment, replyAdminComment,
  deleteAdminComment, deleteAdminLabComment,
} from '../../services/adminApi';
import type { AdminCommentItem, AdminLabCommentItem } from '../../types/admin';
import { useListQuery } from '../../hooks/useListQuery';
import Pagination from '../../components/admin/Pagination';
import LoadError from '../../components/ui/LoadError';
import { useI18n } from '../../i18n/LocaleProvider';

type Source = 'posts' | 'lab';
type Row = (AdminCommentItem & { source: 'posts' }) | (AdminLabCommentItem & { source: 'lab' });

/**
 * 评论管理同时承载两种落库评论：文章评论与实验室应用的气泡评论。
 * 它们分属两张表、两套接口，但都是「评论」，没有必要为后者单开一个后台入口。
 */
export default function CommentList() {
  const { t } = useI18n();
  const queryClient = useQueryClient();
  const [source, setSource] = useState<Source>('posts');
  const [replyingTo, setReplyingTo] = useState<string | null>(null);
  const [replyDraft, setReplyDraft] = useState('');

  const {
    data, loading, isError, error, refetch, page, setPage, totalPages,
  } = useListQuery<Row>(
    source === 'posts' ? 'admin-comments' : 'admin-comments-lab',
    async ({ page, page_size }) => {
      if (source === 'posts') {
        const res = await fetchAdminComments({ page, pageSize: page_size });
        return { ...res, list: res.list.map(r => ({ ...r, source: 'posts' as const })) };
      }
      const res = await fetchAdminLabComments({ page, pageSize: page_size });
      return { ...res, list: res.list.map(r => ({ ...r, source: 'lab' as const })) };
    },
    { filter: { source } },
  );

  // 两种评论数量不同，切来源时停留在旧页码会看到空页。
  useEffect(() => setPage(1), [source, setPage]);

  const queryKey = [source === 'posts' ? 'admin-comments' : 'admin-comments-lab'];
  const invalidate = () => queryClient.invalidateQueries({ queryKey });

  const handleApprove = async (id: string) => {
    await approveAdminComment(id);
    invalidate();
  };

  const handleReject = async (id: string) => {
    await rejectAdminComment(id);
    invalidate();
  };

  const handleDelete = async (row: Row) => {
    if (row.source === 'posts') await deleteAdminComment(row.id);
    else await deleteAdminLabComment(row.id);
    invalidate();
  };

  const handleReply = async (id: string) => {
    if (!replyDraft.trim()) return;
    await replyAdminComment(id, replyDraft.trim());
    setReplyingTo(null);
    setReplyDraft('');
    invalidate();
  };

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
        <div className="flex gap-1.5">
          {(['posts', 'lab'] as Source[]).map(s => (
            <button
              key={s}
              onClick={() => setSource(s)}
              className={`px-2.5 py-1 text-[11px] font-mono border rounded cursor-pointer transition-colors ${
                source === s
                  ? 'border-cyan/40 text-cyan bg-cyan/10'
                  : 'border-border text-text-dim hover:text-cyan'
              }`}
            >
              {t(s === 'posts' ? 'admin.commentSource.posts' : 'admin.commentSource.lab')}
            </button>
          ))}
        </div>
      </div>

      <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full border-collapse">
            <thead>
              <tr className="bg-surface-3 border-b border-border">
                <th className="px-3.5 py-2.5 text-left font-normal uppercase tracking-wider text-text-dim label-meta">{t('label.author')}</th>
                <th className="px-3.5 py-2.5 text-left font-normal uppercase tracking-wider text-text-dim label-meta">{t('label.contentShort')}</th>
                <th className="w-40 px-3.5 py-2.5 text-left font-normal uppercase tracking-wider text-text-dim label-meta">{t('nav.articles')}</th>
                <th className="w-24 px-3.5 py-2.5 text-left font-normal uppercase tracking-wider text-text-dim label-meta">{t('label.status')}</th>
                <th className="w-28 px-3.5 py-2.5 text-left font-normal uppercase tracking-wider text-text-dim label-meta">{t('label.date')}</th>
                <th className="w-48 px-3.5 py-2.5 text-right font-normal uppercase tracking-wider text-text-dim label-meta">{t('label.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {isError ? (
                <tr><td colSpan={6} className="px-3 py-6"><LoadError error={error} onRetry={() => refetch()} what="comments" /></td></tr>
              ) : loading ? (
                <tr><td colSpan={6} className="py-12 text-center text-sm text-text-dim">{t('common.loading')}</td></tr>
              ) : data?.list.length === 0 ? (
                <tr><td colSpan={6} className="py-12 text-center text-sm text-text-dim">{t('empty.comments')}</td></tr>
              ) : (
                data?.list.map(row => (
                  <Fragment key={row.id}>
                  <tr className="border-b border-border/50 transition-colors hover:bg-cyan/[0.03]">
                    <td className="px-3.5 py-3 align-middle">
                      <div className="text-sm text-text">{row.author}</div>
                      {row.source === 'posts' && (
                        <div className="text-[11px] text-text-dim">{row.email}</div>
                      )}
                    </td>
                    <td className="max-w-xs px-3.5 py-3 align-middle text-sm text-text-dim">{row.content}</td>
                    <td className="max-w-[160px] truncate px-3.5 py-3 align-middle text-sm text-text-dim">
                      {row.source === 'posts' ? row.postTitle : `lab/${row.slug}`}
                    </td>
                    <td className="px-3.5 py-3 align-middle">
                      {row.source === 'posts' ? (
                        row.isApproved ? (
                          <span className="inline-flex items-center gap-1 rounded border border-green/20 bg-green/10 px-2 py-0.5 text-[10px] text-green">
                            <Check className="h-2.5 w-2.5" /> {t('status.approved')}
                          </span>
                        ) : (
                          <span className="inline-flex items-center rounded border border-yellow/20 bg-yellow/10 px-2 py-0.5 text-[10px] text-yellow">
                            {t('status.pending')}
                          </span>
                        )
                      ) : <span className="text-text-dim">—</span>}
                    </td>
                    <td className="px-3.5 py-3 align-middle text-sm text-text-dim">{row.createdAt}</td>
                    <td className="px-3.5 py-3 text-right align-middle">
                      <div className="flex justify-end gap-1 whitespace-nowrap">
                        {row.source === 'posts' && (
                          <button
                            onClick={() => { setReplyingTo(replyingTo === row.id ? null : row.id); setReplyDraft(''); }}
                            className="cursor-pointer rounded border border-border bg-surface-3 px-2 py-1 font-mono text-[10px] text-text-dim transition-all hover:border-cyan hover:text-cyan"
                          >
                            {t('action.reply')}
                          </button>
                        )}
                        {row.source === 'posts' && !row.isApproved && (
                          <button
                            onClick={() => handleApprove(row.id)}
                            className="cursor-pointer rounded border border-border bg-surface-3 px-2 py-1 font-mono text-[10px] text-text-dim transition-all hover:border-green hover:text-green"
                          >
                            {t('action.approve')}
                          </button>
                        )}
                        {row.source === 'posts' && row.isApproved && (
                          <button
                            onClick={() => handleReject(row.id)}
                            className="cursor-pointer rounded border border-border bg-surface-3 px-2 py-1 font-mono text-[10px] text-text-dim transition-all hover:border-yellow hover:text-yellow"
                          >
                            {t('action.reject')}
                          </button>
                        )}
                        <button
                          onClick={() => handleDelete(row)}
                          className="cursor-pointer rounded border border-border bg-surface-3 px-2 py-1 text-[10px] text-text-dim transition-all hover:border-red hover:text-red"
                        >
                          <Trash2 className="h-3 w-3" />
                        </button>
                      </div>
                    </td>
                  </tr>
                  {row.source === 'posts' && replyingTo === row.id && (
                    <tr className="border-b border-border/50 bg-surface-3/40">
                      <td colSpan={6} className="px-3.5 py-3">
                        <div className="flex items-center gap-2">
                          <input
                            value={replyDraft}
                            onChange={e => setReplyDraft(e.target.value)}
                            onKeyDown={e => { if (e.key === 'Enter') void handleReply(row.id); }}
                            maxLength={10000}
                            placeholder={t('article.replyingTo', { name: row.author })}
                            className="min-w-0 flex-1 rounded border border-border bg-surface-2 px-2 py-1.5 text-xs text-text placeholder:text-text-dim focus:border-cyan/50 focus:outline-none"
                          />
                          <button
                            onClick={() => void handleReply(row.id)}
                            disabled={!replyDraft.trim()}
                            className="cursor-pointer rounded border border-cyan/40 px-2 py-1 font-mono text-[10px] text-cyan hover:bg-cyan/10 disabled:opacity-40"
                          >
                            {t('action.reply')}
                          </button>
                          <button
                            onClick={() => { setReplyingTo(null); setReplyDraft(''); }}
                            className="cursor-pointer rounded border border-border px-2 py-1 font-mono text-[10px] text-text-dim hover:text-text"
                          >
                            {t('common.cancel')}
                          </button>
                        </div>
                      </td>
                    </tr>
                  )}
                  </Fragment>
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

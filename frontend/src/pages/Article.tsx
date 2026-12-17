import { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { Calendar, CheckCircle2, Clock, Copy, Eye } from 'lucide-react';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { fetchPost, fetchRelatedPosts, fetchPrevNext, fetchPostComments, fetchSite, createComment } from '../services/api';
import LoadError from '../components/ui/LoadError';
import ArticleSkeleton from '../components/skeleton/ArticleSkeleton';
import Breadcrumb from '../components/ui/Breadcrumb';
import Tag from '../components/ui/Tag';
import { useI18n } from '../i18n/LocaleProvider';
import { guestAuthor } from '../utils/identity';
import type { CommentItem } from '../types';

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

function CodeBlock({ language, value }: { language?: string; value: string }) {
  return (
    <div className="bg-surface-2 border border-border rounded-lg my-6 overflow-hidden">
      <div className="bg-surface-3 px-4 py-1.5 font-mono text-[11px] text-text-dim border-b border-border flex items-center gap-2">
        <div className="flex gap-1">
          <div className="w-2 h-2 rounded-full bg-mac-red" />
          <div className="w-2 h-2 rounded-full bg-mac-yellow" />
          <div className="w-2 h-2 rounded-full bg-mac-green" />
        </div>
        <span className="ml-auto text-purple">{language ?? 'code'}</span>
        <span className="cursor-pointer hover:text-cyan" onClick={() => navigator.clipboard.writeText(value)}>
          <Copy className="w-4 h-4" />
        </span>
      </div>
      <pre className="p-4 font-mono text-[13px] leading-relaxed overflow-x-auto text-text">{value}</pre>
    </div>
  );
}

// 目录锚点用标题在 markdown 中的字符偏移，和 ArticleToc.extractHeadings 一致。
type MdHeadingProps = React.ComponentPropsWithoutRef<'h2'> & {
  node?: { position?: { start?: { offset?: number } } };
};

const MD_COMPONENTS = {
  h2({ children, node, ...props }: MdHeadingProps) {
    return (
      <h2 id={`sec-${node?.position?.start?.offset ?? 0}`} className="font-mono text-xl font-bold mt-10 mb-4 pb-2 border-b border-border text-cyan flex items-center gap-2" {...props}>
        <span className="text-purple text-lg">{'//'}</span>{children}
      </h2>
    );
  },
  h3({ children, node, ...props }: MdHeadingProps) {
    return (
      <h3 id={`sec-${node?.position?.start?.offset ?? 0}`} className="font-mono text-lg font-semibold mt-8 mb-3 text-text" {...props}>
        <span className="text-text-dim">## </span>{children}
      </h3>
    );
  },
  blockquote({ children, ...props }: React.ComponentPropsWithoutRef<'blockquote'>) {
    return (
      <blockquote className="border-l-3 border-purple py-4 px-5 my-6 bg-purple/5 rounded-r-lg italic text-text-dim" {...props}>
        {children}
      </blockquote>
    );
  },
  code({ className, children, ...props }: React.ComponentPropsWithoutRef<'code'>) {
    const match = /language-(\w+)/.exec(className ?? '');
    const value = String(children).replace(/\n$/, '');
    if (match) {
      return <CodeBlock language={match[1]} value={value} />;
    }
    return (
      <code className="bg-surface-3 border border-border rounded px-1.5 py-0.5 text-[13px] text-cyan font-mono" {...props}>
        {children}
      </code>
    );
  },
  a({ children, href, ...props }: React.ComponentPropsWithoutRef<'a'>) {
    return (
      <a href={href} className="text-cyan underline underline-offset-2 decoration-cyan/30 hover:decoration-cyan" {...props}>
        {children}
      </a>
    );
  },
  ul({ children, ...props }: React.ComponentPropsWithoutRef<'ul'>) {
    return <ul className="ml-6 mb-4 space-y-2" {...props}>{children}</ul>;
  },
  li({ children, ...props }: React.ComponentPropsWithoutRef<'li'>) {
    return <li className="marker:text-cyan" {...props}>{children}</li>;
  },
  p({ children, ...props }: React.ComponentPropsWithoutRef<'p'>) {
    return <p className="mb-4" {...props}>{children}</p>;
  },
  /*
   * 表格：remark-gfm 已经能解析 GFM 表格，但没有对应渲染器时内容会被压成
   * 一行纯文本（"指标之前之后 P99 420ms 240ms"）。这里补上终端风格的表格。
   */
  table({ children, ...props }: React.ComponentPropsWithoutRef<'table'>) {
    return (
      <div className="overflow-x-auto my-6">
        <table className="w-full border-collapse text-[13px] font-mono" {...props}>{children}</table>
      </div>
    );
  },
  thead({ children, ...props }: React.ComponentPropsWithoutRef<'thead'>) {
    return <thead className="bg-surface-3 border-b border-border" {...props}>{children}</thead>;
  },
  th({ children, ...props }: React.ComponentPropsWithoutRef<'th'>) {
    return (
      <th className="text-left px-3 py-2 text-[11px] uppercase tracking-wider text-cyan font-semibold border border-border" {...props}>
        {children}
      </th>
    );
  },
  td({ children, ...props }: React.ComponentPropsWithoutRef<'td'>) {
    return <td className="px-3 py-2 border border-border text-text" {...props}>{children}</td>;
  },
};

export default function Article() {
  const { t } = useI18n();
  const { slug } = useParams<{ slug: string }>();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { data: post, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['post', slug],
    queryFn: () => fetchPost(slug ?? ''),
    enabled: !!slug,
    // 文章不存在属于"确定失败"，重试没有意义，直接展示错误态。
    retry: false,
  });
  const { data: nav } = useQuery({
    queryKey: ['post-nav', slug],
    queryFn: () => fetchPrevNext(slug ?? ''),
    enabled: !!slug,
  });
  const { data: related } = useQuery({
    queryKey: ['post-related', slug],
    queryFn: () => fetchRelatedPosts(slug ?? ''),
    enabled: !!slug,
  });
  const { data: comments } = useQuery({
    queryKey: ['post-comments', slug],
    queryFn: () => fetchPostComments(slug ?? ''),
    enabled: !!slug,
  });
  const { data: site } = useQuery({ queryKey: ['site'], queryFn: fetchSite });

  const [draft, setDraft] = useState('');
  const [notice, setNotice] = useState('');
  // 正在回复哪条评论；为空时提交的是顶层评论。
  const [replyTo, setReplyTo] = useState<{ id: string; author: string } | null>(null);
  const submitComment = useMutation({
    mutationFn: (content: string) => createComment(post?.id ?? '', guestAuthor(), content, replyTo?.id),
    onSuccess: () => {
      setDraft('');
      setReplyTo(null);
      setNotice(t('article.commentSent'));
      // 先发布后审核：提交后立刻重新取公开列表，让新评论马上出现。
      queryClient.invalidateQueries({ queryKey: ['post-comments', slug] });
    },
    onError: () => setNotice(t('article.commentFailed')),
  });

  if (isLoading) {
    return (
      <div>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'posts', path: '/' },
          { label: '...' },
        ]} />
        <ArticleSkeleton />
      </div>
    );
  }

  // 失败与"文章不存在"分开处理：前者可重试，后者是确定结果。
  if (isError) {
    return (
      <div>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'posts', path: '/' },
          { label: slug ?? '...' },
        ]} />
        <LoadError error={error} onRetry={() => refetch()} what={slug ?? undefined} />
      </div>
    );
  }

  if (!post) {
    return (
      <div className="text-center py-20 text-text-dim">
        <div className="text-4xl mb-4">404</div>
        <div>{t('label.articleNotFound')}</div>
      </div>
    );
  }

  const author = site?.author;

  // 楼中楼只有一层：开放列表里 parentId 恒指向顶层评论。父评论被删掉的回复
  // 没有宿主可挂，按顶层展示，免得永远藏在没人看得见的楼层里。
  const commentList = comments?.list ?? [];
  const commentById = new Map(commentList.map(c => [c.id, c]));
  const rootComments = commentList.filter(c => !c.parentId || !commentById.has(c.parentId));
  const repliesOf = (parentId: string) => commentList.filter(c => c.parentId === parentId);

  const renderComment = (c: CommentItem, nested: boolean) => (
    <div className="bg-surface-2 border border-border rounded-lg p-4">
      <div className="flex items-center gap-2 mb-2 flex-wrap">
        <span className="text-xs text-cyan font-bold">{c.author}</span>
        {c.isWebmaster && (
          <span className="rounded border border-purple/30 bg-purple/10 px-1.5 py-0.5 text-[10px] text-purple">
            {t('article.webmaster')}
          </span>
        )}
        {nested && c.replyTo && (
          <span className="text-[10px] text-text-dim">{t('article.replyingTo', { name: c.replyTo })}</span>
        )}
        <span className="text-[10px] text-text-dim">{c.createdAt}</span>
        <button
          type="button"
          onClick={() => setReplyTo({ id: c.id, author: c.author })}
          className="ml-auto cursor-pointer text-[10px] text-text-dim transition-colors hover:text-cyan"
        >
          {t('article.reply')}
        </button>
      </div>
      <div className="whitespace-pre-wrap break-words text-sm text-text-dim">{c.content}</div>
    </div>
  );

  return (
    <motion.div variants={{ animate: { transition: { staggerChildren: 0.1 } } }} initial="initial" animate="animate">
      <motion.div variants={fadeUp}>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'posts', path: '/' },
          { label: post.slug },
        ]} />
      </motion.div>

      <motion.article variants={fadeUp}>
        <header className="mb-8 border-b border-border pb-6">
          <div className="flex gap-4 text-xs text-text-dim mb-3 flex-wrap items-center">
            <span className="text-purple">ln:{post.num}</span>
            <span className="flex items-center gap-1"><Calendar className="w-3 h-3" /> {post.date}</span>
            <span className="text-yellow flex items-center gap-1"><Clock className="w-3 h-3" /> {post.readTime}</span>
            <span className="flex items-center gap-1"><Eye className="w-3 h-3" /> {post.views}</span>
            <span className="text-green flex items-center gap-1"><CheckCircle2 className="w-3 h-3" /> {t('label.published')}</span>
          </div>
          <h1 className="font-sans text-xl sm:text-2xl md:text-4xl font-bold leading-tight mb-4 bg-gradient-to-r from-cyan to-purple bg-clip-text text-transparent break-words">
            {post.title}
          </h1>
          <div className="flex gap-1.5 flex-wrap">
            {post.tags.map(t => (
              <Tag key={t.label} label={t.label} className={t.className} />
            ))}
          </div>
        </header>

        {/*
         * 正文宽度：原先是固定 max-w-[720px]，在高分屏（如 1922px 视口）下只占
         * 一半不到，右侧大片留白。这里改为随视口增长的上限：
         *   - 小屏保持 720px（阅读舒适区）
         *   - 2xl 放宽到 900px，超宽屏到 1040px
         * 仍设上限是因为纯文本一行超过约 100 字符后，眼球回扫会明显变累。
         */}
        <div className="font-sans text-base leading-[1.85] text-text w-full max-w-[720px] 2xl:max-w-[900px] min-[1800px]:max-w-[1040px] article-body break-words">
          <ReactMarkdown remarkPlugins={[remarkGfm]} components={MD_COMPONENTS}>
            {post.content ?? ''}
          </ReactMarkdown>
        </div>
      </motion.article>

      {/* Article nav */}
      <motion.nav
        variants={fadeUp}
        className="grid grid-cols-1 sm:grid-cols-2 gap-4 mt-12 pt-6 border-t border-border"
      >
        {nav?.prev ? (
          <button
            onClick={() => navigate(`/article/${nav.prev!.slug}`)}
            className="text-left p-4 bg-surface-2 border border-border rounded-lg hover:border-cyan/30 hover:bg-surface-3 transition-all w-full cursor-pointer"
          >
            <div className="text-[10px] text-text-dim uppercase tracking-wider">{t('article.prev')}</div>
            <div className="text-sm text-cyan mt-1 font-sans break-words">{nav.prev.title}</div>
          </button>
        ) : <div />}
        {nav?.next ? (
          <button
            onClick={() => navigate(`/article/${nav.next!.slug}`)}
            className="text-right p-4 bg-surface-2 border border-border rounded-lg hover:border-cyan/30 hover:bg-surface-3 transition-all w-full cursor-pointer"
          >
            <div className="text-[10px] text-text-dim uppercase tracking-wider">{t('article.next')}</div>
            <div className="text-sm text-cyan mt-1 font-sans break-words">{nav.next.title}</div>
          </button>
        ) : <div />}
      </motion.nav>

      {/* Author card */}
      {author && (
        <motion.div
          variants={fadeUp}
          className="mt-10 p-6 bg-surface-2 border border-border rounded-lg flex-col sm:flex-row sm:items-start gap-5 items-center text-center sm:text-left"
        >
          <div className="w-16 h-16 rounded-full bg-gradient-to-br from-cyan to-purple flex items-center justify-center text-2xl text-surface shrink-0">
            {author.name?.charAt(0) ?? 'M'}
          </div>
          <div className="flex-1">
            <div className="text-base font-bold text-text font-sans">{author.name}</div>
            <div className="text-xs text-cyan mt-0.5">{author.handle}</div>
            <div className="text-[13px] text-text-dim mt-2 leading-relaxed break-words">{author.bio}</div>
          </div>
        </motion.div>
      )}

      {/* Related */}
      {related && related.length > 0 && (
        <motion.div variants={fadeUp} className="mt-10">
          <h3 className="text-sm text-text mb-4 font-mono flex items-center gap-2">
            <span className="text-purple">{'//'}</span>Related Posts
          </h3>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            {related.map(r => (
              <div
                key={r.id}
                onClick={() => navigate(`/article/${r.slug}`)}
                className="bg-surface-2 border border-border rounded-lg p-4 cursor-pointer hover:border-cyan/30 hover:-translate-y-0.5 transition-all"
              >
                <div className="text-sm text-text font-sans font-semibold mb-1 break-words">{r.title}</div>
                <div className="text-[11px] text-text-dim break-words">{r.date}</div>
              </div>
            ))}
          </div>
        </motion.div>
      )}

      {/* Comments */}
      <motion.div variants={fadeUp} className="mt-10 pt-6 border-t border-border">
        <h3 className="text-sm text-text mb-4 font-mono flex items-center gap-2">
          <span className="text-purple">{'//'}</span>Comments ({comments?.total ?? 0})
        </h3>
        <div className="bg-surface-2 border border-border rounded-lg p-4 mb-5">
          {replyTo && (
            <div className="mb-2 flex items-center gap-2 text-[11px] text-cyan">
              <span>{t('article.replyingTo', { name: replyTo.author })}</span>
              <button
                type="button"
                onClick={() => setReplyTo(null)}
                className="cursor-pointer text-text-dim transition-colors hover:text-text"
              >
                {t('article.cancelReply')}
              </button>
            </div>
          )}
          <textarea
            value={draft}
            onChange={e => { setDraft(e.target.value); setNotice(''); }}
            placeholder={t('article.commentPlaceholder')}
            rows={3}
            maxLength={10000}
            className="w-full bg-transparent border border-border rounded p-3 text-sm text-text placeholder:text-text-dim resize-y focus:outline-none focus:border-cyan/50"
          />
          <div className="flex items-center gap-3 mt-3 flex-wrap">
            <button
              type="button"
              disabled={!draft.trim() || submitComment.isPending}
              onClick={() => submitComment.mutate(draft.trim())}
              className="px-3 py-1.5 text-xs font-mono border border-cyan/40 text-cyan bg-cyan/10 rounded hover:bg-cyan/20 disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
            >
              {t('article.commentSubmit')}
            </button>
            <span className="text-[11px] text-text-dim">{t('article.commentHint')}</span>
          </div>
          {notice && <div className="text-[11px] text-yellow mt-2">{notice}</div>}
        </div>
        {comments && comments.list.length > 0 ? (
          <div className="space-y-4">
            {rootComments.map(c => (
              <div key={c.id} className="space-y-3">
                {renderComment(c, false)}
                {repliesOf(c.id).length > 0 && (
                  <div className="ml-4 space-y-2 border-l-2 border-cyan/20 pl-4 sm:ml-6">
                    {repliesOf(c.id).map(r => renderComment(r, true))}
                  </div>
                )}
              </div>
            ))}
          </div>
        ) : (
          <div className="bg-surface-2 border border-dashed border-border rounded-lg p-8 text-center text-text-dim text-[13px] leading-relaxed">
            {t('article.noComments')}
          </div>
        )}
      </motion.div>
    </motion.div>
  );
}

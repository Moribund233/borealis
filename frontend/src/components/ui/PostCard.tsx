import { useNavigate } from 'react-router-dom';
import { Calendar, CheckCircle2, Clock } from 'lucide-react';
import type { Post } from '../../types';
import Tag from './Tag';
import { useI18n } from '../../i18n/LocaleProvider';

export default function PostCard({ post }: { post: Post }) {
  const { t } = useI18n();
  const navigate = useNavigate();

  return (
    <article
      onClick={() => navigate(`/article/${post.slug}`)}
      className="bg-surface-2 border border-border rounded p-5 cursor-pointer transition-all duration-250 hover:border-cyan/30 hover:translate-x-1 hover:bg-surface-3 relative overflow-hidden group"
    >
      <div className="absolute left-0 top-0 bottom-0 w-0.5 bg-cyan scale-y-0 group-hover:scale-y-100 transition-transform duration-250 origin-top" />
      <div className="flex gap-3 text-[11px] text-text-dim mb-2 items-center flex-wrap">
        <span className="text-purple">ln:{post.num}</span>
        <span className="flex items-center gap-1"><Calendar className="w-3 h-3" /> {post.date}</span>
        <span className="text-yellow flex items-center gap-1"><Clock className="w-3 h-3" /> {post.readTime}</span>
        <span className="ml-auto text-green shrink-0 flex items-center gap-1"><CheckCircle2 className="w-3 h-3" /> {t('label.published')}</span>
      </div>
      <h3 className="text-lg font-semibold text-text mb-2 font-sans break-words">
        <span className="text-text-dim font-normal font-mono text-sm mr-2">#</span>
        {post.title}
      </h3>
      <p className="text-[13px] text-text-dim leading-relaxed mb-3 break-words">{post.excerpt}</p>
      <div className="flex gap-1.5 flex-wrap">
        {post.tags.map(t => (
          <Tag key={t.label} label={t.label} className={t.className} />
        ))}
      </div>
    </article>
  );
}

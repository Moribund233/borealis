import { useNavigate } from 'react-router-dom';
import { Calendar, CheckCircle2, Clock } from 'lucide-react';
import type { Post } from '../../types';
import { resolveAssetUrl } from '../../services/api';
import Tag from './Tag';
import { useI18n } from '../../i18n/LocaleProvider';

/**
 * 文章卡片。
 *
 * 有封面图时在右侧留出图位，并做「左侧模糊 → 右侧清晰」的渐变过渡：
 * 用两层同样的图叠起来，底层高斯模糊、上层用 mask 只在右半边可见，
 * 中间再用一层横向渐变蒙版把图的左边缘融进卡片背景，避免出现生硬的矩形边。
 * 没有封面的文章保持原来的纯文字排版。
 */
export default function PostCard({ post }: { post: Post }) {
  const { t } = useI18n();
  const navigate = useNavigate();

  const cover = resolveAssetUrl(post.coverUrl);

  return (
    <article
      onClick={() => navigate(`/article/${post.slug}`)}
      className="bg-surface-2 border border-border rounded cursor-pointer transition-all duration-250 hover:border-cyan/30 hover:translate-x-1 hover:bg-surface-3 relative overflow-hidden group"
    >
      <div className="absolute left-0 top-0 bottom-0 w-0.5 bg-cyan scale-y-0 group-hover:scale-y-100 transition-transform duration-250 origin-top z-10" />

      {/* 封面图位：仅在有封面时占位，避免无图文章右侧留白 */}
      {cover && (
        <div className="absolute right-0 top-0 bottom-0 w-[45%] max-w-[340px] pointer-events-none overflow-hidden rounded-r">
          {/* 底层：模糊版铺满，负责左侧那一半的柔和过渡 */}
          <img
            src={cover}
            alt=""
            aria-hidden
            className="absolute inset-0 w-full h-full object-cover blur-[10px] scale-110 opacity-60"
          />
          {/* 上层：清晰版，只从中段开始显现，右端保持完整清晰 */}
          <img
            src={cover}
            alt=""
            aria-hidden
            className="absolute inset-0 w-full h-full object-cover"
            style={{
              maskImage: 'linear-gradient(to right, transparent 0%, rgba(0,0,0,0.15) 30%, black 72%, black 100%)',
              WebkitMaskImage: 'linear-gradient(to right, transparent 0%, rgba(0,0,0,0.15) 30%, black 72%, black 100%)',
            }}
          />
          {/* 融合层：左侧与卡片底色无缝衔接，右侧逐渐放开，避免出现矩形硬边 */}
          <div
            className="absolute inset-0"
            style={{
              background:
                'linear-gradient(to right, rgb(var(--surface-2)) 0%, rgb(var(--surface-2)/0.92) 14%, rgb(var(--surface-2)/0.5) 38%, rgb(var(--surface-2)/0.08) 68%, transparent 100%)',
            }}
          />
          {/* 顶部/底部再压一层，让图片与卡片上下边也自然收进去 */}
          <div
            className="absolute inset-0"
            style={{
              background:
                'linear-gradient(to bottom, rgb(var(--surface-2)/0.55) 0%, transparent 18%, transparent 82%, rgb(var(--surface-2)/0.55) 100%)',
            }}
          />
          {/* 悬浮时轻微提亮，与卡片整体动效呼应 */}
          <div className="absolute inset-0 bg-cyan/0 group-hover:bg-cyan/[0.05] transition-colors duration-250" />
        </div>
      )}

      <div className={`relative p-5 ${cover ? 'pr-[46%]' : ''}`}>
        <div className="flex gap-3 text-[11px] text-text-dim mb-2 items-center flex-wrap">
          <span className="text-purple">ln:{post.num}</span>
          <span className="flex items-center gap-1"><Calendar className="w-3 h-3" /> {post.date}</span>
          {/* 已发布标记放在阅读时长左侧，与其它元信息同组；右侧留给封面图 */}
          <span className="text-green shrink-0 flex items-center gap-1"><CheckCircle2 className="w-3 h-3" /> {t('label.published')}</span>
          <span className="text-yellow flex items-center gap-1"><Clock className="w-3 h-3" /> {post.readTime}</span>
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
      </div>
    </article>
  );
}

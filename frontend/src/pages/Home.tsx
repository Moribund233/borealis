import { useMemo, useState } from 'react';
import type { ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { FileText, Flame, Package, Rocket, Tag as TagIcon } from 'lucide-react';
import { fetchPosts, fetchFeaturedPost, fetchSite } from '../services/api';
import PostCard from '../components/ui/PostCard';
import PostCardSkeleton from '../components/skeleton/PostCardSkeleton';
import Tag from '../components/ui/Tag';
import LoadError from '../components/ui/LoadError';
import { useI18n } from '../i18n/LocaleProvider';

type TabKey = 'latest' | 'popular' | 'tagged' | 'series';

const stagger = {
  animate: { transition: { staggerChildren: 0.08 } },
};

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

/**
 * 给代码块做通用语法着色：文案仍全部来自配置，这里只按 token 类型分色，
 * 不写死任何具体内容。识别三类：关键字（const）、字符串（"..."）、数字与常量。
 * 用 split 保留分隔符，逐段判断，避免用 dangerouslySetInnerHTML。
 */
function colorizeCode(text: string): ReactNode[] {
  const parts = text.split(/("[^"]*"|'[^']*'|`[^`]*`|\b(?:const|let|var|return|new|import|from|true|false)\b|\bInfinity\b|\b\d+\b)/g);
  return parts.map((part, i) => {
    if (/^["'`]/.test(part)) {
      return <span key={i} className="text-green">{part}</span>;
    }
    if (/^(const|let|var|return|new|import|from|true|false)$/.test(part)) {
      return <span key={i} className="text-purple">{part}</span>;
    }
    if (/^(Infinity|\d+)$/.test(part)) {
      return <span key={i} className="text-cyan">{part}</span>;
    }
    return part;
  });
}

export default function Home() {
  const { t } = useI18n();
  const [activeTab, setActiveTab] = useState<TabKey>('latest');
  const {
    data: postsPage, isLoading: postsLoading, isError: postsError, error, refetch,
  } = useQuery({ queryKey: ['posts'], queryFn: () => fetchPosts(1, 10) });
  // featured 与站点信息属于装饰性内容：失败时安静降级，不打断主列表。
  const { data: featured } = useQuery({ queryKey: ['featured'], queryFn: fetchFeaturedPost, retry: false });
  const { data: site } = useQuery({ queryKey: ['site'], queryFn: fetchSite });

  const allPosts = postsPage?.list ?? [];

  // 四个标签各自给出真实的筛选/排序口径，不再只是静态装饰。
  const posts = useMemo(() => {
    switch (activeTab) {
      case 'popular':
        return [...allPosts].sort((a, b) => (b.views ?? 0) - (a.views ?? 0));
      case 'tagged':
        return allPosts.filter(p => (p.tags ?? []).length > 0);
      case 'series':
        return [...allPosts].sort((a, b) => String(a.num ?? '').localeCompare(String(b.num ?? '')));
      default:
        return allPosts;
    }
  }, [allPosts, activeTab]);

  return (
    <motion.div variants={stagger} initial="initial" animate="animate">
      {/* Breadcrumb */}
      <motion.div variants={fadeUp} className="text-xs text-text-dim mb-4 font-mono">
        ~/blog <span className="text-cyan">›</span> posts <span className="text-cyan">›</span> <span className="text-cyan">index</span>
      </motion.div>

      {/* Hero：文案完全来自后台配置（site.hero），前端不留硬编码兜底。
          配置里的 {name} / {role} 占位符在渲染时替换成作者信息；
          line2 是多行代码块，保留换行显示。 */}
      <motion.div variants={fadeUp} className="mb-10">
        <h1 className="font-mono text-[28px] sm:text-[32px] md:text-[42px] font-bold leading-tight mb-3 break-words bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
          {(site?.hero.line1 ?? '')
            .replace('{name}', site?.author.name ?? '')
            .replace('{role}', site?.author.role ?? '')}
        </h1>
        <div className="text-xs sm:text-sm text-text-dim font-mono break-all sm:break-words whitespace-pre-line">
          {colorizeCode(
            (site?.hero.line2 ?? '')
              .replace('{name}', site?.author.name ?? '')
              .replace('{role}', site?.author.role ?? ''),
          )}
          <span className="inline-block w-2.5 h-[18px] bg-cyan align-middle ml-0.5 animate-blink" />
        </div>
      </motion.div>

      {/* Tabs：latest 显示全部，popular 按浏览量排序，tagged 只显示带标签的，series 按编号分组 */}
      <motion.div variants={fadeUp} className="flex gap-0.5 border-b border-border mb-6 flex-wrap">
        {[
          { icon: <FileText className="w-3.5 h-3.5" />, label: 'latest.md', key: 'latest' as const },
          { icon: <Flame className="w-3.5 h-3.5" />, label: 'popular.md', key: 'popular' as const },
          { icon: <TagIcon className="w-3.5 h-3.5" />, label: 'tagged.md', key: 'tagged' as const },
          { icon: <Package className="w-3.5 h-3.5" />, label: 'series/', key: 'series' as const },
        ].map(tab => (
          <button
            key={tab.key}
            onClick={() => setActiveTab(tab.key)}
            className={`flex items-center gap-1.5 px-4 py-2 text-xs whitespace-nowrap border-b-2 transition-all hover:text-text hover:bg-text/[0.05] cursor-pointer ${
              tab.key === activeTab ? 'text-cyan border-cyan bg-cyan/5' : 'text-text-dim border-transparent'
            }`}
          >
            {tab.icon} {tab.label}
          </button>
        ))}
      </motion.div>

      {/* Featured */}
      {featured && (
        <motion.div
          variants={fadeUp}
          className="relative bg-gradient-to-br from-purple/8 to-cyan/8 border border-purple/20 rounded-lg p-5 mb-6 overflow-hidden"
        >
          <span className="absolute top-3 right-3 px-2 py-0.5 rounded-full text-[9px] tracking-wider font-bold font-mono bg-purple/15 text-purple border border-purple/30">
            FEATURED
          </span>
          <h3 className="font-sans text-xl font-bold text-text mb-2 break-words flex items-center gap-2">
            <Rocket className="w-5 h-5 text-purple" /> {featured.title}
          </h3>
          <p className="text-[13px] text-text-dim leading-relaxed mb-3 break-words">{featured.excerpt}</p>
          <div className="flex gap-1.5 flex-wrap">
            {featured.tags.map(t => (
              <Tag key={t.label} label={t.label} className={t.className} />
            ))}
          </div>
        </motion.div>
      )}

      {/* Post list */}
      <motion.div variants={fadeUp} className="flex flex-col gap-4">
        {postsError ? (
          <LoadError error={error} onRetry={() => refetch()} what="posts.md" />
        ) : postsLoading || !posts ? (
          Array.from({ length: 4 }).map((_, i) => <PostCardSkeleton key={i} />)
        ) : posts.length === 0 ? (
          <div className="text-center py-16 text-text-dim text-sm">{t('empty.posts')}</div>
        ) : (
          posts.map(post => (
            <motion.div key={post.id} variants={fadeUp}>
              <PostCard post={post} />
            </motion.div>
          ))
        )}
      </motion.div>
    </motion.div>
  );
}

import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { FileText, Flame, Package, Tag as TagIcon } from 'lucide-react';
import { fetchPosts } from '../services/api';
import PostCard from '../components/ui/PostCard';
import PostCardSkeleton from '../components/skeleton/PostCardSkeleton';
import LoadError from '../components/ui/LoadError';
import Breadcrumb from '../components/ui/Breadcrumb';
import { useI18n } from '../i18n/LocaleProvider';

type TabKey = 'latest' | 'popular' | 'tagged' | 'series';

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

/**
 * 文章列表页（/posts）。
 *
 * 侧边栏「文章」一直指向 /posts，但此前前端从未实现这个路由，点进去只会落到
 * 404。这里提供与首页一致的四个视图口径（最新 / 热门 / 带标签 / 编号序），
 * 但去掉首页的自我介绍区，专做列表。
 */
export default function Posts() {
  const { t } = useI18n();
  const [activeTab, setActiveTab] = useState<TabKey>('latest');

  const {
    data, isLoading, isError, error, refetch,
  } = useQuery({ queryKey: ['posts'], queryFn: () => fetchPosts(1, 20) });

  const allPosts = data?.list ?? [];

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
    <motion.div initial="initial" animate="animate">
      <Breadcrumb items={[{ label: '~/blog', path: '/' }, { label: 'posts' }]} />

      <motion.div variants={fadeUp} className="flex items-end justify-between gap-4 mb-6 flex-wrap">
        <div>
          <h1 className="font-mono text-[26px] sm:text-[30px] font-bold leading-tight bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
            ls -la ./posts/
          </h1>
          <div className="text-xs text-text-dim mt-1">
            <span className="text-purple">pwd</span> = <span className="text-green">~/posts</span>{' '}
            <span>|</span>{' '}
            <span className="text-cyan">wc -l</span> ={' '}
            <span className="text-yellow">{data?.total ?? '...'}</span>
          </div>
        </div>
      </motion.div>

      {/* 视图切换 */}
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

      <motion.div variants={fadeUp} className="flex flex-col gap-4">
        {isError ? (
          <LoadError error={error} onRetry={() => refetch()} what="posts" />
        ) : isLoading ? (
          Array.from({ length: 5 }).map((_, i) => <PostCardSkeleton key={i} />)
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

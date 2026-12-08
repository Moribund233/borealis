import { useQuery } from '@tanstack/react-query';
import { useSearchParams, Link } from 'react-router-dom';
import { Search as SearchIcon } from 'lucide-react';
import { searchPosts } from '../services/api';
import { useI18n } from '../i18n/LocaleProvider';
import Breadcrumb from '../components/ui/Breadcrumb';
import LoadError from '../components/ui/LoadError';

/**
 * 搜索结果页：侧边栏搜索框回车后跳到这里。
 *
 * 之前搜索框没有任何行为，现在有了真实入口，所以需要一个承接结果的页面。
 */
export default function Search() {
  const { t } = useI18n();
  const [params] = useSearchParams();
  const q = params.get('q') ?? '';

  const {
    data, isLoading, isError, error, refetch,
  } = useQuery({
    queryKey: ['search', q],
    queryFn: () => searchPosts(q),
    enabled: q.trim().length > 0,
    retry: false,
  });

  return (
    <div className="space-y-5 fade-in">
      <Breadcrumb items={[
        { label: '~/blog', path: '/' },
        { label: `grep "${q}"` },
      ]} />

      <div className="flex items-center gap-2">
        <SearchIcon className="w-4 h-4 text-cyan" />
        <h1 className="font-mono text-lg text-text">
          <span className="text-purple">grep</span> {q || '...'}
        </h1>
        {data && (
          <span className="text-xs text-text-dim ml-auto">
            {t('search.hits', { count: data.total })}
          </span>
        )}
      </div>

      {!q.trim() ? (
        <div className="text-center py-16 text-text-dim text-sm">{t('search.emptyQuery')}</div>
      ) : isError ? (
        <LoadError error={error} onRetry={() => refetch()} what={`grep "${q}"`} />
      ) : isLoading ? (
        <div className="text-center py-16 text-text-dim text-sm">{t('common.loading')}</div>
      ) : (data?.list ?? []).length === 0 ? (
        <div className="text-center py-16 text-text-dim text-sm">{t('search.noResults')}</div>
      ) : (
        <div className="flex flex-col gap-3">
          {(data?.list ?? []).map(item => (
            <Link
              key={item.id}
              to={`/article/${item.slug}`}
              className="block p-4 bg-surface-2 border border-border rounded-lg hover:border-cyan/30 hover:bg-surface-3 transition-all no-underline"
            >
              <div className="text-sm font-sans font-semibold text-text mb-1">{item.title}</div>
              <div className="text-xs text-text-dim line-clamp-2">{item.excerpt}</div>
              <div className="text-[10px] text-text-dim mt-2 font-mono">{item.readTime}</div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}

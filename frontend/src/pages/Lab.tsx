import { useDeferredValue, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { ChevronLeft, ChevronRight, FlaskConical, ArrowRight, Search } from 'lucide-react';
import { fetchLabApps } from '../services/api';
import Breadcrumb from '../components/ui/Breadcrumb';
import LoadError from '../components/ui/LoadError';
import { useI18n } from '../i18n/LocaleProvider';

const PAGE_SIZE = 6;

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

/** 与卡片同尺寸的占位块，避免加载完成时列表突然跳变。 */
function AppSkeleton() {
  return Array.from({ length: PAGE_SIZE }, (_, i) => (
    <div key={i} className="p-4 bg-surface-2 border border-border rounded-lg animate-pulse">
      <div className="h-4 w-2/3 rounded bg-surface-3 mb-3" />
      <div className="h-3 w-full rounded bg-surface-3 mb-2" />
      <div className="h-3 w-1/2 rounded bg-surface-3" />
    </div>
  ));
}

/**
 * 实验室首页：列出所有已启用的 Go WebAssembly 应用。
 *
 * 列表来自后端分页接口（GET /api/lab/apps?q=&page=&size=），未启用的应用
 * 根本不会出现在响应里，因此这里不需要、也不应该再做一次启用状态过滤——
 * 过滤写两处迟早对不上。
 */
export default function Lab() {
  const { t } = useI18n();
  const [q, setQ] = useState('');
  const [page, setPage] = useState(1);
  // 输入即时回填，取数等停顿后再发；避免每敲一个字就打一次后端。
  const deferredQ = useDeferredValue(q);

  const {
    data, isLoading, isError, error, refetch,
  } = useQuery({
    queryKey: ['lab-apps', deferredQ, page],
    queryFn: () => fetchLabApps({ q: deferredQ, page, size: PAGE_SIZE }),
  });

  const list = data?.list ?? [];
  const total = data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  const search = (value: string) => {
    setQ(value);
    setPage(1);
  };

  return (
    <motion.div variants={{ animate: { transition: { staggerChildren: 0.08 } } }} initial="initial" animate="animate">
      <motion.div variants={fadeUp}>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'lab' },
        ]} />
      </motion.div>

      <motion.div variants={fadeUp} className="mb-6">
        <h1 className="font-mono text-2xl sm:text-3xl md:text-4xl font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent break-words">
          Lab
        </h1>
        <div className="text-sm text-text-dim mt-1 flex items-center gap-2">
          <FlaskConical className="w-3.5 h-3.5" />
          {t('lab.subtitle')}
        </div>
      </motion.div>

      <motion.div variants={fadeUp} className="mb-2 flex items-center gap-2 px-3 py-2 bg-surface-2 border border-border rounded-lg focus-within:border-cyan transition-colors">
        <Search className="w-4 h-4 text-text-dim shrink-0" />
        <input
          value={q}
          onChange={e => search(e.target.value)}
          placeholder={t('lab.search.placeholder')}
          aria-label={t('lab.search.placeholder')}
          className="flex-1 min-w-0 bg-transparent outline-none text-[13px] text-text placeholder:text-text-dim"
        />
      </motion.div>

      {/* 贴搜索框右下的极简翻页：无边框无底色，只保留必要的页码与翻页键。 */}
      {!isError && !isLoading && total > 0 && (
        <div className="mb-3 flex items-center justify-end gap-1.5 font-mono text-[11px] text-text-dim">
          <button
            onClick={() => setPage(p => Math.max(1, p - 1))}
            disabled={page <= 1}
            aria-label={t('action.prev')}
            className="p-0.5 hover:text-cyan transition-colors disabled:opacity-30 disabled:cursor-not-allowed"
          >
            <ChevronLeft className="w-3.5 h-3.5" />
          </button>
          <span className="tabular-nums">{page} / {totalPages}</span>
          <span className="ml-1 tabular-nums">· {t('lab.pager.total', { total })}</span>
          <button
            onClick={() => setPage(p => Math.min(totalPages, p + 1))}
            disabled={page >= totalPages}
            aria-label={t('action.next')}
            className="p-0.5 hover:text-cyan transition-colors disabled:opacity-30 disabled:cursor-not-allowed"
          >
            <ChevronRight className="w-3.5 h-3.5" />
          </button>
        </div>
      )}

      {isError ? (
        <LoadError error={error} onRetry={() => refetch()} what="lab apps" />
      ) : isLoading ? (
        <div className="grid grid-cols-2 gap-4"><AppSkeleton /></div>
      ) : list.length === 0 ? (
        <motion.div
          variants={fadeUp}
          className="text-center py-20 border border-dashed border-border rounded-lg"
        >
          <FlaskConical className="w-8 h-8 mx-auto text-text-dim mb-3" />
          <div className="text-sm text-text-dim">{q ? t('lab.search.empty') : t('lab.empty')}</div>
        </motion.div>
      ) : (
        <>
          {/* 固定两列：一页固定 6 个，翻页而不是让整页越滚越长。 */}
          <div className="grid grid-cols-2 gap-4">
            {list.map(app => (
              <Link
                key={app.id}
                to={`/lab/${app.slug}`}
                className="group flex flex-col gap-2 p-4 bg-surface-2 border border-border rounded-lg no-underline transition-all hover:border-cyan/40 hover:bg-cyan/[0.03]"
              >
                <div className="flex items-center gap-2">
                  <FlaskConical className="w-4 h-4 text-purple shrink-0" />
                  <span className="font-sans text-sm font-bold text-text break-words">{app.name}</span>
                  <ArrowRight className="w-3.5 h-3.5 ml-auto shrink-0 text-text-dim transition-transform group-hover:translate-x-0.5 group-hover:text-cyan" />
                </div>
                <div className="text-xs text-text-dim leading-relaxed line-clamp-2 break-words">
                  {app.description || t('lab.noDescription')}
                </div>
                <div className="mt-auto pt-2 flex items-center gap-2">
                  <span className="text-[10px] font-mono text-text-dim bg-surface-3 px-1.5 py-0.5 rounded">
                    wasm
                  </span>
                  <span className="text-[10px] font-mono text-text-dim truncate">/lab/{app.slug}</span>
                </div>
              </Link>
            ))}
          </div>
        </>
      )}
    </motion.div>
  );
}

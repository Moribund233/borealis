import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { FlaskConical, ArrowRight, Cpu } from 'lucide-react';
import { fetchLabApps } from '../services/api';
import Breadcrumb from '../components/ui/Breadcrumb';
import LoadError from '../components/ui/LoadError';
import { useI18n } from '../i18n/LocaleProvider';

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

/**
 * 实验室首页：列出所有已启用的 Go WebAssembly 应用。
 *
 * 列表数据来自后端（GET /api/lab/apps），未启用的应用根本不会出现在响应里，
 * 因此这里不需要、也不应该再做一次启用状态过滤——过滤写两处迟早对不上。
 */
export default function Lab() {
  const { t } = useI18n();
  const {
    data: apps, isLoading, isError, error, refetch,
  } = useQuery({ queryKey: ['lab-apps'], queryFn: fetchLabApps });

  const list = apps ?? [];

  return (
    <motion.div variants={{ animate: { transition: { staggerChildren: 0.08 } } }} initial="initial" animate="animate">
      <motion.div variants={fadeUp}>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'lab' },
        ]} />
      </motion.div>

      <motion.div variants={fadeUp} className="mb-10">
        <h1 className="font-mono text-2xl sm:text-3xl md:text-4xl font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent break-words">
          Lab
        </h1>
        <div className="text-sm text-text-dim mt-1 flex items-center gap-2">
          <Cpu className="w-3.5 h-3.5" />
          {t('lab.subtitle', { count: list.length })}
        </div>
      </motion.div>

      {isError ? (
        <LoadError error={error} onRetry={() => refetch()} what="lab apps" />
      ) : isLoading ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          {Array.from({ length: 2 }).map((_, i) => (
            <div key={i} className="h-32 bg-surface-2 border border-border rounded-lg animate-pulse" />
          ))}
        </div>
      ) : list.length === 0 ? (
        <motion.div
          variants={fadeUp}
          className="text-center py-20 border border-dashed border-border rounded-lg"
        >
          <FlaskConical className="w-8 h-8 mx-auto text-text-dim mb-3" />
          <div className="text-sm text-text-dim">{t('lab.empty')}</div>
        </motion.div>
      ) : (
        <motion.div variants={fadeUp} className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          {list.map(app => (
            <Link
              key={app.id}
              to={`/lab/${app.slug}`}
              className="group flex flex-col gap-2 p-5 bg-surface-2 border border-border rounded-lg no-underline transition-all hover:border-cyan/40 hover:bg-cyan/[0.03]"
            >
              <div className="flex items-center gap-2">
                <FlaskConical className="w-4 h-4 text-purple shrink-0" />
                <span className="font-sans text-base font-bold text-text break-words">{app.name}</span>
                <ArrowRight className="w-3.5 h-3.5 ml-auto text-text-dim transition-transform group-hover:translate-x-0.5 group-hover:text-cyan" />
              </div>
              <div className="text-[13px] text-text-dim leading-relaxed break-words">
                {app.description || t('lab.noDescription')}
              </div>
              <div className="mt-auto pt-2 flex items-center gap-2">
                <span className="text-[10px] font-mono text-text-dim bg-surface-3 px-1.5 py-0.5 rounded">
                  wasm
                </span>
                <span className="text-[10px] font-mono text-text-dim">/lab/{app.slug}</span>              </div>
            </Link>
          ))}
        </motion.div>
      )}
    </motion.div>
  );
}

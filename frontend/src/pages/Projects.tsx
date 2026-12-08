import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { Zap, Wrench, Monitor, Settings, BarChart3, Package, Bot } from 'lucide-react';
import { fetchProjects, fetchSite } from '../services/api';
import ProjectCard from '../components/ui/ProjectCard';
import ProjectCardSkeleton from '../components/skeleton/ProjectCardSkeleton';
import Tag from '../components/ui/Tag';
import Breadcrumb from '../components/ui/Breadcrumb';
import LoadError from '../components/ui/LoadError';
import { useI18n } from '../i18n/LocaleProvider';

const ICON_MAP: Record<string, React.ReactNode> = {
  Zap: <Zap className="w-6 h-6" />,
  Wrench: <Wrench className="w-6 h-6" />,
  Monitor: <Monitor className="w-6 h-6" />,
  Settings: <Settings className="w-6 h-6" />,
  BarChart3: <BarChart3 className="w-6 h-6" />,
  Package: <Package className="w-6 h-6" />,
  Bot: <Bot className="w-6 h-6" />,
};

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

const FILTERS = ['All', 'Go', 'TypeScript', 'Rust', 'Python', 'DevOps'] as const;

export default function Projects() {
  const { t } = useI18n();
  const {
    data: projects, isLoading, isError, error, refetch,
  } = useQuery({ queryKey: ['projects'], queryFn: () => fetchProjects() });
  const { data: site } = useQuery({ queryKey: ['site'], queryFn: fetchSite });
  const [activeFilter, setActiveFilter] = useState('All');

  const list = projects?.list ?? [];
  const filtered = list.filter(p => {
    if (activeFilter === 'All') return true;
    return p.tags.some(t => t.label.toLowerCase().includes(activeFilter.toLowerCase()));
  });

  const featured = list.find(p => p.featured);

  return (
    <motion.div variants={{ animate: { transition: { staggerChildren: 0.08 } } }} initial="initial" animate="animate">
      <motion.div variants={fadeUp}>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'projects' },
        ]} />
      </motion.div>

      {/* Hero */}
      <motion.div variants={fadeUp} className="mb-10">
        <div className="flex justify-between items-end gap-5 flex-wrap">
          <div>
            <h1 className="font-mono text-2xl sm:text-3xl md:text-4xl font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent break-words">
              Projects
            </h1>
            <div className="text-sm text-text-dim mt-1">
              {t('projects.subtitle', { count: list.length, stars: site?.stats.stars ?? '...' })}
            </div>
          </div>
        </div>

        <div className="flex gap-6 flex-wrap mt-6">
          {[
            ['Total', String(site?.projectStats.total ?? list.length)],
            ['Stars', site?.projectStats.stars ?? '...'],
            ['Forks', site?.projectStats.forks ?? '...'],
            ['Contributors', site?.projectStats.contributors ?? '...'],
          ].map(([l, n]) => (
            <div key={l} className="text-center p-3 bg-surface-2 border border-border rounded-lg min-w-[100px]">
              <div className="text-2xl font-bold text-cyan font-mono">{n}</div>
              <div className="text-[10px] text-text-dim uppercase tracking-wider mt-1">{l}</div>
            </div>
          ))}
        </div>
      </motion.div>

      {/* Featured */}
      {featured && (
        <motion.div
          variants={fadeUp}
          className="bg-gradient-to-br from-purple/8 to-cyan/8 border border-purple/20 rounded-lg p-7 mb-8 relative overflow-hidden"
        >
          <span className="absolute top-2.5 right-4 text-[9px] text-purple tracking-wider font-bold">{t('label.featured')}</span>
          <div className="flex flex-col sm:flex-row sm:items-center gap-3 mb-3">
            <div
              className="w-12 h-12 rounded-xl flex items-center justify-center text-2xl shrink-0"
              style={{ background: featured.iconGradient }}
            >
              {ICON_MAP[featured.icon] ?? <Package className="w-6 h-6" />}
            </div>
            <div className="flex-1 min-w-0">
              <h2 className="font-sans text-xl font-bold text-text break-words">{featured.name}</h2>
            </div>
            <div className="flex gap-2 flex-wrap">
              {featured.links?.map((link, i) => (
                <a
                  key={i}
                  href={link.url}
                  className="flex items-center gap-1 px-3 py-1.5 bg-surface-3 border border-border rounded text-[11px] text-text-dim hover:text-cyan hover:border-cyan transition-all no-underline"
                >
                  {link.label}
                </a>
              ))}
            </div>
          </div>
          <p className="text-sm text-text-dim leading-relaxed mb-4 max-w-[600px] break-words">{featured.description}</p>
          <div className="flex items-center gap-1.5 flex-wrap">
            {featured.tags.map(t => (
              <Tag key={t.label} label={t.label} className={t.className} />
            ))}
            {featured.updatedAt && (
              <span className="text-[11px] text-text-dim ml-auto">{featured.updatedAt}</span>
            )}
          </div>
        </motion.div>
      )}

      {/* Filters */}
      <motion.div variants={fadeUp} className="flex gap-2 mb-6 flex-wrap">
        {FILTERS.map(f => (
          <button
            key={f}
            onClick={() => setActiveFilter(f)}
            className={`px-3.5 py-1.5 text-[11px] font-mono bg-surface-2 border border-border rounded text-text-dim cursor-pointer transition-all hover:border-cyan/30 hover:text-text ${
              activeFilter === f
                ? 'bg-cyan/10 border-cyan text-cyan'
                : ''
            }`}
          >
            {f}
          </button>
        ))}
      </motion.div>

      {/* Project grid */}
      <motion.div variants={fadeUp} className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        {isError ? (
          <div className="sm:col-span-2">
            <LoadError error={error} onRetry={() => refetch()} what="projects" />
          </div>
        ) : isLoading ? (
          Array.from({ length: 6 }).map((_, i) => <ProjectCardSkeleton key={i} />)
        ) : filtered.length === 0 ? (
          <div className="sm:col-span-2 text-center py-16 text-text-dim text-sm">{t('empty.projects')}</div>
        ) : (
          filtered.map(project => (
            <motion.div key={project.id} variants={fadeUp}>
              <ProjectCard project={project} />
            </motion.div>
          ))
        )}
      </motion.div>
    </motion.div>
  );
}
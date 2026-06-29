import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { ChevronDown } from 'lucide-react';
import type { ArchiveYear } from '../types';
import { fetchArchive } from '../services/api';
import Breadcrumb from '../components/ui/Breadcrumb';
import Tag from '../components/ui/Tag';

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

const DOT_CLASS: Record<string, string> = {
  cyan: 'bg-cyan',
  purple: 'bg-purple',
  green: 'bg-green',
  yellow: 'bg-yellow',
  pink: 'bg-pink',
  orange: 'bg-orange',
  red: 'bg-red',
};

export default function Archive() {
  const { data: archive, isLoading } = useQuery({ queryKey: ['archive'], queryFn: fetchArchive }) as { data: ArchiveYear[] | undefined; isLoading: boolean };
  const [collapsed, setCollapsed] = useState<Record<number, boolean>>({});

  const toggleYear = (year: number) => {
    setCollapsed(prev => ({ ...prev, [year]: !prev[year] }));
  };

  return (
    <motion.div variants={{ animate: { transition: { staggerChildren: 0.08 } } }} initial="initial" animate="animate">
      <motion.div variants={fadeUp}>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'archive' },
        ]} />
      </motion.div>

      {/* Hero */}
      <motion.div variants={fadeUp} className="mb-8">
        <h1 className="font-mono text-2xl sm:text-3xl md:text-[2.8rem] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent mb-1 break-words">
          Archive
        </h1>
        <div className="text-sm text-text-dim mb-4">全部文章 · 共 42 篇 · 覆盖 6 个分类</div>
        <div className="flex gap-6 flex-wrap">
          {[
            ['Total', '42'],
            ['2025', '7'],
            ['2024', '21'],
            ['2023', '14'],
            ['Categories', '6'],
            ['Reads', '128k'],
          ].map(([l, n]) => (
            <span key={l} className="font-mono text-xs text-text-dim">
              {l} <span className="text-text font-bold">{n}</span>
            </span>
          ))}
        </div>
      </motion.div>

      {/* Archive years */}
      {isLoading && Array.from({ length: 3 }).map((_, i) => (
        <div key={i} className="mb-6 animate-pulse">
          <div className="h-8 w-32 bg-surface-3 rounded mb-2" />
          <div className="h-12 w-full bg-surface-3 rounded" />
        </div>
      ))}
      {archive?.map((year, yi) => (
            <motion.section key={year.year} variants={fadeUp} className="mb-6">
              <div
                className="flex items-center gap-2 py-2 border-b border-border cursor-pointer select-none"
                onClick={() => toggleYear(year.year)}
              >
                <ChevronDown
                  className={`w-4 h-4 text-text-dim transition-transform duration-200 ${
                    collapsed[year.year] ? '-rotate-90' : ''
                  }`}
                />
                <span className="font-mono text-2xl font-bold text-text">{year.year}</span>
                <span className="text-xs text-text-dim">— {year.months.reduce((sum, m) => sum + m.entries.length, 0)} posts</span>
              </div>

              {!collapsed[year.year] && (
                <div className="pt-2">
                  {year.months.map(month => (
                    <div key={month.month} className="mb-4">
                      <div className="font-mono text-xs text-purple mb-2 tracking-wide">▸ {month.month}</div>
                      {month.entries.map(entry => (
                        <div
                          key={entry.date + entry.title}
                          className="flex items-center gap-3 py-1.5 px-2 rounded border-l-2 border-transparent hover:bg-cyan/[0.04] hover:border-l-cyan cursor-pointer transition-all flex-wrap"
                        >
                          <span className="font-mono text-xs text-text-dim min-w-[56px] shrink-0">{entry.date}</span>
                          <span className={`w-[7px] h-[7px] rounded-full shrink-0 ${DOT_CLASS[entry.dotColor] || 'bg-text-dim'}`} />
                          <span className="flex-1 min-w-0 text-sm break-words">{entry.title}</span>
                          <div className="flex gap-1 flex-wrap">
                            {entry.tags.map(t => (
                              <Tag key={t.label} label={t.label} className={t.className} />
                            ))}
                          </div>
                          <span className="font-mono text-[11px] text-text-dim shrink-0">{entry.readTime}</span>
                        </div>
                      ))}
                    </div>
                  ))}
                </div>
              )}
            </motion.section>
          ))}
    </motion.div>
  );
}

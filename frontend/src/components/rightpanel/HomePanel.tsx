import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { BookOpen, Code, Coffee, Globe, Headphones, Mail, MapPin, Rss } from 'lucide-react';
import { fetchContribution } from '../../services/api';
import type { SiteInfo, ContributionCalendar } from '../../types';
import { useI18n } from '../../i18n/LocaleProvider';
import { PanelSection } from './PanelSection';
import RssModal from './RssModal';

const SOCIAL_ICONS: Record<string, typeof Globe> = {
  github: Code,
  rss: Rss,
  mail: Mail,
};

/** 首页右栏：作者名片、数字统计、技术栈、活跃度、社交、近况。 */
export default function HomePanel({ site, onOpenTerminal }: { site?: SiteInfo; onOpenTerminal?: () => void }) {
  const { t } = useI18n();
  const { data: contrib } = useQuery({ queryKey: ['contribution'], queryFn: fetchContribution });
  const [rssOpen, setRssOpen] = useState(false);
  const author = site?.author;
  const stats = site?.stats;

  return (
    <div>
      <div
        onClick={onOpenTerminal}
        className="text-center pb-5 border-b border-border mb-5 cursor-pointer"
      >
        <div className="w-24 h-24 mx-auto mb-3 rounded-full bg-gradient-to-br from-cyan to-purple p-0.5 relative">
          {author?.avatar ? (
            <img src={author.avatar} alt="avatar" className="w-full h-full rounded-full object-cover" />
          ) : (
            <div className="w-full h-full rounded-full bg-surface flex items-center justify-center text-2xl font-bold text-text-dim">
              {(author?.name ?? '?').charAt(0)}
            </div>
          )}
          <div className="absolute bottom-1 right-1 w-4 h-4 bg-green border-3 border-surface-2 rounded-full" />
        </div>
        <div className="text-[16px] font-bold text-text font-sans">{author?.name ?? '...'}</div>
        <div className="text-xs text-cyan mt-0.5">{author?.handle ?? ''}</div>
        <div className="text-[11px] text-text-dim mt-2 leading-relaxed whitespace-pre-line break-words">
          {author?.bio ?? ''}
        </div>
      </div>

      <div className="grid grid-cols-2 gap-2 mb-5">
        {[
          { n: stats?.posts ?? '...', l: 'Posts' },
          { n: stats?.reads ?? '...', l: 'Reads' },
          { n: stats?.projects ?? '...', l: 'Projects' },
          { n: stats?.stars ?? '...', l: 'Stars' },
        ].map(s => (
          <div key={s.l} className="bg-surface-3 border border-border p-2.5 rounded text-center">
            <div className="text-xl font-bold text-cyan font-mono">{s.n}</div>
            <div className="text-[10px] text-text-dim uppercase tracking-wider mt-0.5">{s.l}</div>
          </div>
        ))}
      </div>

      <PanelSection title="panel.techStack">
        <div className="flex flex-col gap-2">
          {(site?.techStack ?? []).map(t => (
            <div key={t.name} className="flex items-center gap-2.5 text-xs">
              <span className="flex-1 text-text">{t.name}</span>
              <div className="flex-[2] h-1 bg-surface-3 rounded-full overflow-hidden">
                <div
                  className="h-full rounded-full bg-gradient-to-r from-cyan to-purple transition-all duration-1000"
                  style={{ width: `${t.level}%` }}
                />
              </div>
              <span className="text-[10px] text-text-dim w-[30px] text-right">{t.level}</span>
            </div>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="panel.activity">
        <ActivityGraph contrib={contrib} />
      </PanelSection>

      <PanelSection title="panel.connect">
        <div className="flex gap-2 flex-wrap">
          {(site?.social ?? []).map(s => {
            const Icon = SOCIAL_ICONS[s.label.toLowerCase()] ?? Globe;
            // RSS 走站内订阅浮层，而不是直接跳到浏览器原生 XML 视图。
            const isRss = s.label.toLowerCase() === 'rss';
            return (
              <a
                key={s.label}
                href={s.url}
                onClick={isRss ? e => { e.preventDefault(); setRssOpen(true); } : undefined}
                className="flex flex-1 min-w-[70px] items-center justify-center gap-1 py-2 bg-surface-3 border border-border rounded text-[11px] text-text-dim hover:text-cyan hover:border-cyan transition-all hover:-translate-y-0.5 no-underline"
              >
                <Icon className="w-3.5 h-3.5" />
                {s.label}
              </a>
            );
          })}
        </div>
      </PanelSection>

      <PanelSection title="label.currently">
        <div className="text-xs text-text-dim leading-relaxed break-words">
          <div className="flex items-center gap-1.5"><BookOpen className="w-3.5 h-3.5 shrink-0" /><span className="shrink-0 whitespace-nowrap">{t('rightPanel.reading')}</span><span className="text-yellow min-w-0">{author?.reading ?? ''}</span></div>
          <div className="flex items-center gap-1.5"><Headphones className="w-3.5 h-3.5 shrink-0" /><span className="shrink-0 whitespace-nowrap">{t('rightPanel.listening')}</span><span className="text-green min-w-0">{author?.listening ?? ''}</span></div>
          <div className="flex items-center gap-1.5"><Coffee className="w-3.5 h-3.5 shrink-0" /><span className="shrink-0 whitespace-nowrap">{t('rightPanel.status')}</span><span className="text-cyan min-w-0">{author?.status ?? ''}</span></div>
          <div className="flex items-center gap-1.5"><MapPin className="w-3.5 h-3.5 shrink-0" /><span className="shrink-0 whitespace-nowrap">{t('rightPanel.location')}</span><span className="text-purple min-w-0">{author?.location ?? ''}</span></div>
        </div>
      </PanelSection>

      <RssModal isOpen={rssOpen} onClose={() => setRssOpen(false)} />
    </div>
  );
}

/** 贡献日历热力图：26 列 × 7 行，按 intensity 分级着色。 */
function ActivityGraph({ contrib }: { contrib?: ContributionCalendar }) {
  const cells = contrib
    ? contrib.contributions.flat().map((d, i) => {
        const lvl = Number(d.intensity);
        let cls = 'bg-surface-3';
        if (lvl >= 4) cls = 'bg-cyan shadow-[0_0_4px_rgb(var(--cyan)/0.5)]';
        else if (lvl >= 3) cls = 'bg-cyan/60';
        else if (lvl >= 2) cls = 'bg-cyan/40';
        else if (lvl >= 1) cls = 'bg-cyan/20';
        return <div key={i} className={`aspect-square rounded-sm ${cls}`} title={`${d.date}: ${d.count}`} />;
      })
    : Array.from({ length: 182 }, (_, i) => <div key={i} className="aspect-square rounded-sm bg-surface-3" />);

  return (
    <div className="grid grid-cols-26 gap-0.5 mt-2 overflow-hidden">
      {cells}
    </div>
  );
}

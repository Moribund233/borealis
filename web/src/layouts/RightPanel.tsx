import { useLocation } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { BookOpen, Code, Coffee, Globe, Headphones, Mail, MapPin, Rss, X } from 'lucide-react';
import { fetchSite, fetchContribution, fetchArchive, fetchCategories, fetchTags } from '../services/api';
import type { SiteInfo, ContributionCalendar } from '../types';
import { useI18n } from '../i18n/LocaleProvider';
import type { MessageKey } from '../i18n/locales';

const SOCIAL_ICONS: Record<string, typeof Globe> = {
  github: Code,
  rss: Rss,
  mail: Mail,
};

interface RightPanelProps {
  isOpen: boolean;
  onClose: () => void;
  onOpenTerminal: () => void;
}

export default function RightPanel({ isOpen, onClose, onOpenTerminal }: RightPanelProps) {
  const location = useLocation();
  const path = location.pathname;
  const { data: site } = useQuery({ queryKey: ['site'], queryFn: fetchSite });

  let content: React.ReactNode;
  if (path.startsWith('/article/')) {
    content = <ArticlePanel site={site} />;
  } else if (path === '/archive') {
    content = <ArchivePanel site={site} />;
  } else if (path === '/projects') {
    content = <ProjectsPanel site={site} />;
  } else {
    content = <HomePanel site={site} onOpenTerminal={onOpenTerminal} />;
  }

  return (
    <>
      {isOpen && (
        <div
          className="fixed inset-0 bg-black/60 z-20"
          onClick={onClose}
        />
      )}

      <aside
        onDoubleClick={onOpenTerminal}
        className={`
          bg-surface-2 border-l border-border shrink-0 w-[300px] select-none
          ${isOpen
            ? 'fixed right-0 top-9 bottom-7 z-30 overflow-y-auto'
            : 'hidden xl:block xl:overflow-y-auto'
          }
        `}
      >
        <div className="p-5 min-h-full flex flex-col">
          {isOpen && (
            <div className="flex justify-end mb-3">
              <button
                onClick={onClose}
                className="text-text-dim hover:text-cyan text-sm"
              >
                <X className="w-4 h-4" />
              </button>
            </div>
          )}

          {content}
        </div>
      </aside>
    </>
  );
}

function PanelTitle({ children }: { children: string }) {
  return (
    <div className="flex items-center gap-1.5 text-[10px] text-text-dim uppercase tracking-wider mb-2.5">
      <span className="text-purple">{'//'}</span>
      {children}
    </div>
  );
}

function PanelSection({ title, children }: { title: MessageKey; children: React.ReactNode }) {
  const { t } = useI18n();
  return (
    <div className="mb-5">
      <PanelTitle>{t(title)}</PanelTitle>
      {children}
    </div>
  );
}

/* ── Home / Default Panel ── */
function HomePanel({ site, onOpenTerminal }: { site?: SiteInfo; onOpenTerminal?: () => void }) {
  const { t } = useI18n();
  const { data: contrib } = useQuery({ queryKey: ['contribution'], queryFn: fetchContribution });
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
            return (
              <a
                key={s.label}
                href={s.url}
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
          <div className="flex items-center gap-1.5"><BookOpen className="w-3.5 h-3.5" /> {t('rightPanel.reading')}<span className="text-yellow">{author?.reading ?? ''}</span></div>
          <div className="flex items-center gap-1.5"><Headphones className="w-3.5 h-3.5" /> {t('rightPanel.listening')}<span className="text-green">{author?.listening ?? ''}</span></div>
          <div className="flex items-center gap-1.5"><Coffee className="w-3.5 h-3.5" /> {t('rightPanel.status')}<span className="text-cyan">{author?.status ?? ''}</span></div>
          <div className="flex items-center gap-1.5"><MapPin className="w-3.5 h-3.5" /> {t('rightPanel.location')}<span className="text-purple">{author?.location ?? ''}</span></div>
        </div>
      </PanelSection>
    </div>
  );
}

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

/* ── Article Panel ── */
function ArticlePanel({ site }: { site?: SiteInfo }) {
  const { t } = useI18n();
  const { data: tags } = useQuery({ queryKey: ['tags'], queryFn: fetchTags });

  return (
    <div>
      <PanelSection title="panel.onThisPage">
        <div className="text-xs text-text-dim">{t('rightPanel.scrollHighlight')}</div>
      </PanelSection>

      <PanelSection title="panel.author">
        <div className="flex gap-3 items-center mb-3">
          <div className="w-10 h-10 rounded-full bg-gradient-to-br from-cyan to-purple flex items-center justify-center text-base text-surface shrink-0">
            {site?.author?.name?.charAt(0) ?? 'M'}
          </div>
          <div>
            <div className="text-[13px] text-text font-sans font-semibold">{site?.author?.name}</div>
            <div className="text-[11px] text-text-dim">{site?.author?.handle}</div>
          </div>
        </div>
        <div className="flex gap-1.5 flex-wrap">
          {(site?.social ?? []).slice(0, 2).map(s => (
            <a
              key={s.label}
              href={s.url}
              className="flex flex-1 min-w-[60px] items-center justify-center gap-1 py-1.5 bg-surface-3 border border-border rounded text-[10px] text-text-dim hover:text-cyan hover:border-cyan transition-all hover:-translate-y-0.5 no-underline"
            >
              {s.label}
            </a>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="panel.tags">
        <div className="flex gap-1.5 flex-wrap">
          {(tags ?? []).slice(0, 10).map(t => (
            <span key={t.label} className={`tag-${t.className || 'default'}`}>{t.label}</span>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="panel.readingProgress">
        <div className="h-1 bg-surface-3 rounded-full overflow-hidden">
          <div
            id="progress-bar"
            className="h-full w-0 rounded-full bg-gradient-to-r from-cyan to-purple transition-all duration-100"
          />
        </div>
        <div id="progress-text" className="text-[11px] text-text-dim mt-1.5 text-right">0%</div>
      </PanelSection>
    </div>
  );
}

/* ── Archive Panel ── */
function ArchivePanel({ site }: { site?: SiteInfo }) {
  const { data: archive } = useQuery({ queryKey: ['archive'], queryFn: fetchArchive });
  const { data: categories } = useQuery({ queryKey: ['categories'], queryFn: fetchCategories });
  const { data: tags } = useQuery({ queryKey: ['tags'], queryFn: fetchTags });

  return (
    <div>
      <PanelSection title="panel.byYear">
        <div className="flex flex-col gap-1">
          {(archive ?? []).slice(0, 5).map(y => {
            const count = y.months.reduce((s, m) => s + m.entries.length, 0);
            return (
              <div key={y.year} className="flex items-center justify-between py-1 px-2 rounded bg-surface-3 text-xs">
                {y.year}
                <span className="text-cyan font-mono text-[11px]">{count}</span>
              </div>
            );
          })}
        </div>
      </PanelSection>

      <PanelSection title="panel.monthlyActivity">
        <MonthlyHeatmap archive={archive} />
      </PanelSection>

      <PanelSection title="nav.categories">
        <div className="flex flex-col gap-1">
          {(categories ?? []).slice(0, 6).map(cat => (
            <div key={cat.label} className="flex items-center gap-2">
              <span className="text-xs text-text w-[90px] shrink-0">{cat.label}</span>
              <div className="flex-1 h-[6px] bg-surface-3 rounded-full overflow-hidden">
                <div
                  className={`h-full rounded-full transition-all duration-300`}
                  style={{ width: `${Math.min(100, cat.count * 6)}%`, background: cat.color }}
                />
              </div>
              <span className="font-mono text-[11px] text-text-dim w-5 text-right">{cat.count}</span>
            </div>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="panel.popularTags">
        <div className="flex flex-wrap gap-1">
          {(tags ?? []).slice(0, 12).map(t => (
            <span
              key={t.label}
              className="px-1.5 py-0.5 rounded bg-surface-3 text-text-dim cursor-pointer hover:bg-cyan/10 hover:text-cyan transition-colors text-xs"
            >
              {t.label}
            </span>
          ))}
        </div>
      </PanelSection>
    </div>
  );
}

function MonthlyHeatmap({ archive }: { archive?: { year: number; months: { month: string; entries: unknown[] }[] }[] }) {
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  const levels = archive
    ? months.map((_, i) => {
        const count = archive.reduce((sum, y) => {
          const m = y.months.find(m => m.month.startsWith(months[i].slice(0, 3)));
          return sum + (m ? m.entries.length : 0);
        }, 0);
        return Math.min(4, count);
      })
    : [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0];

  return (
    <div>
      <div className="grid grid-cols-12 gap-1">
        {months.map((m, i) => (
          <div
            key={m}
            className={`aspect-square rounded-sm ${
              levels[i] === 0 ? 'bg-surface-3' :
              levels[i] === 1 ? 'bg-cyan/15' :
              levels[i] === 2 ? 'bg-cyan/30' :
              levels[i] === 3 ? 'bg-cyan/50' :
              'bg-cyan/75'
            }`}
          />
        ))}
      </div>
      <div className="grid grid-cols-12 gap-1 mt-1">
        {months.map(m => (
          <div key={m} className="text-[9px] text-center text-text-dim">{m.slice(0, 3)}</div>
        ))}
      </div>
    </div>
  );
}

/* ── Projects Panel ── */
function ProjectsPanel({ site }: { site?: SiteInfo }) {
  const { t } = useI18n();
  const gh = site?.ghStats;

  return (
    <div>
      <div className="text-center py-5 bg-surface-3 border border-border rounded-lg mb-5">
        <Code className="w-10 h-10 mx-auto mb-2 text-text-dim" />
        <div className="text-2xl font-bold text-text font-mono">{gh?.stars?.toLocaleString() ?? '...'}</div>
        <div className="text-[11px] text-text-dim mt-1">{t('label.totalStars')}</div>
      </div>

      <PanelSection title="panel.githubStats">
        {[
          ['Repos', String(gh?.repos ?? '...')],
          ['Stars', gh?.stars?.toLocaleString() ?? '...'],
          ['Forks', String(gh?.forks ?? '...')],
          ['Contributions (year)', String(gh?.contributions ?? '...')],
          ['Open Issues', String(gh?.openIssues ?? '...')],
          ['Open PRs', String(gh?.openPRs ?? '...')],
        ].map(([l, v]) => (
          <div key={l} className="flex justify-between py-2 text-xs border-b border-border last:border-b-0">
            <span className="text-text-dim">{l}</span>
            <span className="text-cyan">{v}</span>
          </div>
        ))}
      </PanelSection>

      <PanelSection title="panel.languages">
        <div className="flex h-[6px] rounded-full overflow-hidden mb-3">
          {(site?.languages ?? []).map(l => (
            <div
              key={l.name}
              className="transition-all duration-300"
              style={{ width: `${l.pct}%`, background: l.color }}
            />
          ))}
        </div>
        <div className="flex flex-col gap-1.5">
          {(site?.languages ?? []).map(l => (
            <div key={l.name} className="flex items-center gap-2 text-xs">
              <span className="w-2 h-2 rounded-full shrink-0" style={{ background: l.color }} />
              <span className="flex-1 text-text">{l.name}</span>
              <span className="text-text-dim">{l.pct}%</span>
            </div>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="panel.topRepos">
        {(site?.topRepos ?? []).map(r => (
          <div key={r.name} className="flex items-center gap-2 py-2 border-b border-border last:border-b-0 text-xs">
            <span className="flex-1 text-cyan cursor-pointer hover:underline">{r.name}</span>
            <span className="text-yellow">{r.stars}</span>
          </div>
        ))}
      </PanelSection>
    </div>
  );
}
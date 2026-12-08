import { Code } from 'lucide-react';
import type { SiteInfo } from '../../types';
import { useI18n } from '../../i18n/LocaleProvider';
import { PanelSection } from './PanelSection';

/** 项目页右栏：GitHub 概览、语言占比、热门仓库。 */
export default function ProjectsPanel({ site }: { site?: SiteInfo }) {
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

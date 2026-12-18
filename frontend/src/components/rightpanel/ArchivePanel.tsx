import { useQuery } from '@tanstack/react-query';
import { fetchArchive, fetchCategories, fetchTags } from '../../services/api';
import type { ArchiveYear } from '../../types';
import { PanelSection } from './PanelSection';

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/** 归档页右栏：按年份汇总、月度热力图、分类占比、热门标签。 */
export default function ArchivePanel() {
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
                  className="h-full rounded-full transition-all duration-300"
                  style={{ width: `${Math.min(100, (cat.realCount ?? cat.count) * 6)}%`, background: cat.color }}
                />
              </div>
              <span className="font-mono text-[11px] text-text-dim w-5 text-right">{cat.realCount ?? cat.count}</span>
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

/** 12 个月的热力方块，按各月文章总数取 0–4 级。 */
function MonthlyHeatmap({ archive }: { archive?: ArchiveYear[] }) {
  const levels = archive
    ? MONTHS.map((_, i) => {
        const count = archive.reduce((sum, y) => {
          const m = y.months.find(m => m.month.startsWith(MONTHS[i].slice(0, 3)));
          return sum + (m ? m.entries.length : 0);
        }, 0);
        return Math.min(4, count);
      })
    : MONTHS.map(() => 0);

  return (
    <div>
      <div className="grid grid-cols-12 gap-1">
        {MONTHS.map((m, i) => (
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
        {MONTHS.map(m => (
          <div key={m} className="text-[9px] text-center text-text-dim">{m.slice(0, 3)}</div>
        ))}
      </div>
    </div>
  );
}

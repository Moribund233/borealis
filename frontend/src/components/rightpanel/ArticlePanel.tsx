import { useQuery } from '@tanstack/react-query';
import { fetchTags } from '../../services/api';
import type { SiteInfo } from '../../types';
import { useI18n } from '../../i18n/LocaleProvider';
import Tag from '../ui/Tag';
import { PanelSection } from './PanelSection';

/** 文章页右栏：作者信息、标签云、阅读进度条。 */
export default function ArticlePanel({ site }: { site?: SiteInfo }) {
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
          {/* 之前用的是 tag-${className}，但项目里从未定义过 .tag-* 规则，
              标签只剩裸文字。改用 Tag 组件按 class_name 映射配色。 */}
          {(tags ?? []).slice(0, 10).map(t => (
            <Tag key={t.label} label={t.label} className={t.className} />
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

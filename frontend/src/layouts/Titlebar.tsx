import { useQuery } from '@tanstack/react-query';
import { Menu, MoreVertical } from 'lucide-react';
import { fetchSite } from '../services/api';
import { useI18n } from '../i18n/LocaleProvider';

interface TitlebarProps {
  onMenuClick: () => void;
  onPanelClick: () => void;
}

export default function Titlebar({ onMenuClick, onPanelClick }: TitlebarProps) {
  const { t } = useI18n();
  const { data: site } = useQuery({ queryKey: ['site'], queryFn: fetchSite });

  return (
    <div className="flex items-center gap-4 px-3 h-9 bg-surface-2 border-b border-border text-xs text-text-dim shrink-0">
      <div className="flex gap-1.5">
        <div className="w-3 h-3 rounded-full bg-[#ff5f57]" />
        <div className="w-3 h-3 rounded-full bg-[#febc2e]" />
        <div className="w-3 h-3 rounded-full bg-[#28c840]" />
      </div>

      <button
        onClick={onMenuClick}
        className="md:hidden text-text-dim hover:text-cyan px-1"
        title={t('action.toggleSidebar')}
      >
        <Menu className="w-4 h-4" />
      </button>

      <div className="flex-1 min-w-0 text-center text-text truncate">
        <span className="text-green">{site?.path?.user ?? 'dev'}</span>
        <span className="text-text-dim">@</span>
        <span className="text-purple">{site?.path?.host ?? 'nexus'}</span>
        <span className="text-text-dim">:</span>
        <span className="text-cyan">{site?.path?.dir ?? '~'}</span>
        <span className="text-text-dim">$</span>
        <span> cat ./posts/index.md</span>
      </div>

      <button
        onClick={onPanelClick}
        className="xl:hidden text-text-dim hover:text-cyan px-1"
        title={t('action.togglePanel')}
      >
        <MoreVertical className="w-4 h-4" />
      </button>

      <div className="text-text-dim hidden sm:block">{site?.version ?? ''} · utf-8</div>
    </div>
  );
}
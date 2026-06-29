import { Menu, MoreVertical } from 'lucide-react';
import { SITE } from '../config/constants';

interface TitlebarProps {
  onMenuClick: () => void;
  onPanelClick: () => void;
}

export default function Titlebar({ onMenuClick, onPanelClick }: TitlebarProps) {
  return (
    <div className="flex items-center gap-4 px-3 h-9 bg-surface-2 border-b border-border text-xs text-text-dim shrink-0">
      <div className="flex gap-1.5">
        <div className="w-3 h-3 rounded-full bg-[#ff5f57]" />
        <div className="w-3 h-3 rounded-full bg-[#febc2e]" />
        <div className="w-3 h-3 rounded-full bg-[#28c840]" />
      </div>

      {/* Mobile/tablet toggle buttons */}
      <button
        onClick={onMenuClick}
        className="md:hidden text-text-dim hover:text-cyan px-1"
        title="Toggle sidebar"
      >
        <Menu className="w-4 h-4" />
      </button>

      <div className="flex-1 min-w-0 text-center text-text truncate">
        <span className="text-green">{SITE.path.user}</span>
        <span className="text-text-dim">@</span>
        <span className="text-purple">{SITE.path.host}</span>
        <span className="text-text-dim">:</span>
        <span className="text-cyan">{SITE.path.dir}</span>
        <span className="text-text-dim">$</span>
        <span> cat ./posts/index.md</span>
      </div>

      <button
        onClick={onPanelClick}
        className="xl:hidden text-text-dim hover:text-cyan px-1"
        title="Toggle panel"
      >
        <MoreVertical className="w-4 h-4" />
      </button>

      <div className="text-text-dim hidden sm:block">{SITE.version} · utf-8</div>
    </div>
  );
}

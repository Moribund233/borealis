import { Star, Zap, Wrench, Monitor, Settings, BarChart3, Package, Bot } from 'lucide-react';
import type { Project } from '../../types';
import Tag from './Tag';

const ICON_MAP: Record<string, React.ReactNode> = {
  Zap: <Zap className="w-5 h-5" />,
  Wrench: <Wrench className="w-5 h-5" />,
  Monitor: <Monitor className="w-5 h-5" />,
  Settings: <Settings className="w-5 h-5" />,
  BarChart3: <BarChart3 className="w-5 h-5" />,
  Package: <Package className="w-5 h-5" />,
  Bot: <Bot className="w-5 h-5" />,
};

function resolveIcon(icon: string): React.ReactNode {
  return ICON_MAP[icon] ?? <Package className="w-5 h-5" />;
}

export default function ProjectCard({ project }: { project: Project }) {
  return (
    <div className="bg-surface-2 border border-border rounded-lg p-6 cursor-pointer transition-all duration-300 hover:border-cyan/30 hover:translate-x-1 hover:bg-surface-3 relative overflow-hidden group">
      <div className="absolute left-0 top-0 bottom-0 w-0.5 bg-cyan scale-y-0 group-hover:scale-y-100 transition-transform duration-250 origin-top" />
      <div className="flex items-center gap-3 mb-3">
        <div
          className="w-10 h-10 rounded-lg flex items-center justify-center text-lg shrink-0"
          style={{ background: project.iconGradient }}
        >
          {resolveIcon(project.icon)}
        </div>
        <div className="flex-1 min-w-0">
          <h3 className="text-lg font-semibold text-text font-sans break-words">{project.name}</h3>
        </div>
        <div className="text-xs text-yellow flex items-center gap-1"><Star className="w-3 h-3" /> {project.stars}</div>
      </div>
      <p className="text-[13px] text-text-dim leading-relaxed mb-3.5 break-words">{project.description}</p>
      <div className="flex items-center gap-2 flex-wrap">
        <span className="flex items-center gap-1 text-[11px] text-text-dim mr-auto">
          <span className="w-2 h-2 rounded-full inline-block" style={{ background: project.langColor }} />
          {project.language}
        </span>
        {project.tags.map(t => (
          <Tag key={t.label} label={t.label} className={t.className} />
        ))}
      </div>
    </div>
  );
}
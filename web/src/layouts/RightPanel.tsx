import { useLocation } from 'react-router-dom';
import { BookOpen, Code, Coffee, Headphones, MapPin, Terminal, X } from 'lucide-react';
import { SITE } from '../config/constants';

interface RightPanelProps {
  isOpen: boolean;
  onClose: () => void;
  onOpenTerminal: () => void;
}

export default function RightPanel({ isOpen, onClose, onOpenTerminal }: RightPanelProps) {
  const location = useLocation();
  const path = location.pathname;

  let content: React.ReactNode;
  if (path.startsWith('/article/')) {
    content = <ArticlePanel />;
  } else if (path === '/archive') {
    content = <ArchivePanel />;
  } else if (path === '/projects') {
    content = <ProjectsPanel />;
  } else {
    content = <HomePanel />;
  }

  return (
    <>
      {/* Overlay backdrop on tablet/mobile */}
      {isOpen && (
        <div
          className="fixed inset-0 bg-black/60 z-20"
          onClick={onClose}
        />
      )}

      {/* Right panel: hidden on tablet/mobile, visible from xl up. Overlay when toggled. */}
      <aside
        onDoubleClick={onOpenTerminal}
        title="双击打开模拟终端"
        className={`
          bg-surface-2 border-l border-border shrink-0 w-[300px] select-none
          ${isOpen
            ? 'fixed right-0 top-9 bottom-7 z-30 overflow-y-auto'
            : 'hidden xl:block xl:overflow-y-auto'
          }
        `}
      >
        <div className="p-5 min-h-full flex flex-col">
          {/* Close button for overlay */}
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

          {/* Terminal hint */}
          <div
            onClick={onOpenTerminal}
            className="mt-auto pt-4 border-t border-border flex items-center justify-center gap-1.5 text-[10px] text-text-dim hover:text-cyan cursor-pointer transition-colors"
          >
            <Terminal className="w-3 h-3" />
            <span>双击此区域打开终端</span>
          </div>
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

/* ── Home / Default Panel ── */
function HomePanel() {
  return (
    <div>
      <div className="text-center pb-5 border-b border-border mb-5">
        <div className="w-24 h-24 mx-auto mb-3 rounded-full bg-gradient-to-br from-cyan to-purple p-0.5 relative">
          <div className="w-full h-full rounded-full bg-surface" />
          <div className="absolute bottom-1 right-1 w-4 h-4 bg-green border-3 border-surface-2 rounded-full" />
        </div>
        <div className="text-[16px] font-bold text-text font-sans">{SITE.author.name}</div>
        <div className="text-xs text-cyan mt-0.5">{SITE.author.handle}</div>
        <div className="text-[11px] text-text-dim mt-2 leading-relaxed whitespace-pre-line break-words">
          {SITE.author.bio}
        </div>
      </div>

      <div className="grid grid-cols-2 gap-2 mb-5">
        {[
          { n: SITE.stats.posts, l: 'Posts' },
          { n: SITE.stats.reads, l: 'Reads' },
          { n: SITE.stats.projects, l: 'Projects' },
          { n: SITE.stats.stars, l: 'Stars' },
        ].map(s => (
          <div key={s.l} className="bg-surface-3 border border-border p-2.5 rounded text-center">
            <div className="text-xl font-bold text-cyan font-mono">{s.n}</div>
            <div className="text-[10px] text-text-dim uppercase tracking-wider mt-0.5">{s.l}</div>
          </div>
        ))}
      </div>

      <PanelSection title="Tech Stack">
        <div className="flex flex-col gap-2">
          {SITE.techStack.map(t => (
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

      <PanelSection title="Activity · 26 weeks">
        <ActivityGraph />
      </PanelSection>

      <PanelSection title="Connect">
        <div className="flex gap-2 flex-wrap">
          {SITE.social.map(s => (
            <a
              key={s.label}
              href={s.url}
              className="flex flex-1 min-w-[70px] items-center justify-center gap-1 py-2 bg-surface-3 border border-border rounded text-[11px] text-text-dim hover:text-cyan hover:border-cyan transition-all hover:-translate-y-0.5 no-underline"
            >
              {s.icon} {s.label}
            </a>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="Currently">
        <div className="text-xs text-text-dim leading-relaxed break-words">
          <div className="flex items-center gap-1.5"><BookOpen className="w-3.5 h-3.5" /> 在读：<span className="text-yellow">{SITE.author.reading}</span></div>
          <div className="flex items-center gap-1.5"><Headphones className="w-3.5 h-3.5" /> 在听：<span className="text-green">{SITE.author.listening}</span></div>
          <div className="flex items-center gap-1.5"><Coffee className="w-3.5 h-3.5" /> 状态：<span className="text-cyan">{SITE.author.status}</span></div>
          <div className="flex items-center gap-1.5"><MapPin className="w-3.5 h-3.5" /> 位置：<span className="text-purple">{SITE.author.location}</span></div>
        </div>
      </PanelSection>
    </div>
  );
}

function PanelSection({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="mb-5">
      <PanelTitle>{title}</PanelTitle>
      {children}
    </div>
  );
}

function ActivityGraph() {
  const cells = Array.from({ length: 182 }, (_, i) => {
    const r = Math.random();
    let lvl = '';
    if (r > 0.92) lvl = 'bg-cyan shadow-[0_0_4px_rgba(0,212,255,0.5)]';
    else if (r > 0.78) lvl = 'bg-cyan/60';
    else if (r > 0.55) lvl = 'bg-cyan/40';
    else if (r > 0.3) lvl = 'bg-cyan/20';
    else lvl = 'bg-surface-3';
    return <div key={i} className={`aspect-square rounded-sm ${lvl}`} />;
  });

  return (
    <div className="grid grid-cols-26 gap-0.5 mt-2 overflow-hidden">
      {cells}
    </div>
  );
}

/* ── Article Panel ── */
function ArticlePanel() {
  return (
    <div>
      <PanelSection title="On This Page">
        <div className="text-xs text-text-dim">加载中...</div>
      </PanelSection>

      <PanelSection title="Article Info">
        {[
          ['Words', '3,847'],
          ['Code Lines', '126'],
          ['Status', 'Published'],
          ['Series', '#7 of 12'],
        ].map(([l, v]) => (
          <div key={l} className="flex justify-between py-1.5 text-xs border-b border-border last:border-b-0">
            <span className="text-text-dim">{l}</span>
            <span className="text-cyan">{v}</span>
          </div>
        ))}
      </PanelSection>

      <PanelSection title="Author">
        <div className="flex gap-3 items-center mb-3">
          <div className="w-10 h-10 rounded-full bg-gradient-to-br from-cyan to-purple flex items-center justify-center text-base text-surface shrink-0">
            M
          </div>
          <div>
            <div className="text-[13px] text-text font-sans font-semibold">{SITE.author.name}</div>
            <div className="text-[11px] text-text-dim">{SITE.author.handle}</div>
          </div>
        </div>
        <div className="flex gap-1.5 flex-wrap">
          {SITE.social.slice(0, 2).map(s => (
            <a
              key={s.label}
              href={s.url}
              className="flex flex-1 min-w-[60px] items-center justify-center gap-1 py-1.5 bg-surface-3 border border-border rounded text-[10px] text-text-dim hover:text-cyan hover:border-cyan transition-all hover:-translate-y-0.5 no-underline"
            >
              {s.icon} {s.label}
            </a>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="Tags">
        <div className="flex gap-1.5 flex-wrap">
          {['Go', 'Distributed', 'etcd', 'gRPC', 'Scheduler'].map(t => (
            <span key={t} className="tag-devops">{t}</span>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="Reading Progress">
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
function ArchivePanel() {
  return (
    <div>
      <PanelSection title="By Year">
        <div className="flex flex-col gap-1">
          {[
            ['2025', '7'],
            ['2024', '21'],
            ['2023', '14'],
          ].map(([y, c]) => (
            <div key={y} className="flex items-center justify-between py-1 px-2 rounded bg-surface-3 text-xs">
              {y}
              <span className="text-cyan font-mono text-[11px]">{c}</span>
            </div>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="Monthly Activity">
        <MonthlyHeatmap />
      </PanelSection>

      <PanelSection title="Categories">
        <div className="flex flex-col gap-1">
          {[
            ['Frontend', '100%', 'bg-cyan', '18'],
            ['Backend', '77%', 'bg-purple', '14'],
            ['System Design', '44%', 'bg-yellow', '8'],
            ['DevOps', '33%', 'bg-orange', '6'],
            ['AI/ML', '27%', 'bg-pink', '5'],
            ['Career', '16%', 'bg-green', '3'],
          ].map(([name, w, color, count]) => (
            <div key={name} className="flex items-center gap-2">
              <span className="text-xs text-text w-[90px] shrink-0">{name}</span>
              <div className="flex-1 h-[6px] bg-surface-3 rounded-full overflow-hidden">
                <div className={`h-full rounded-full ${color}`} style={{ width: w }} />
              </div>
              <span className="font-mono text-[11px] text-text-dim w-5 text-right">{count}</span>
            </div>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="Popular Tags">
        <div className="flex flex-wrap gap-1">
          {[
            ['Go', 'xl'], ['React', 'xxl'], ['TypeScript', 'xl'],
            ['Rust', 'lg'], ['Python', 'md'], ['Kubernetes', 'lg'],
            ['Architecture', 'xxl'], ['LLM', 'xl'], ['Node.js', 'lg'],
            ['DevOps', 'md'], ['System Design', 'lg'], ['Performance', 'sm'],
          ].map(([t, size]) => (
            <span
              key={String(t)}
              className={`px-1.5 py-0.5 rounded bg-surface-3 text-text-dim cursor-pointer hover:bg-cyan/10 hover:text-cyan transition-colors ${
                size === 'xxl' ? 'text-base' :
                size === 'xl' ? 'text-sm' :
                size === 'lg' ? 'text-xs' :
                size === 'md' ? 'text-[11px]' : 'text-[10px]'
              }`}
            >
              {String(t)}
            </span>
          ))}
        </div>
      </PanelSection>
    </div>
  );
}

function MonthlyHeatmap() {
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  const levels = [2, 0, 1, 1, 1, 3, 3, 3, 3, 3, 4, 2];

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
            title={`${m} — lv${levels[i]}`}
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
function ProjectsPanel() {
  return (
    <div>
      <div className="text-center py-5 bg-surface-3 border border-border rounded-lg mb-5">
        <Code className="w-10 h-10 mx-auto mb-2 text-text-dim" />
        <div className="text-2xl font-bold text-text font-mono">2,845</div>
        <div className="text-[11px] text-text-dim mt-1">Total GitHub Stars</div>
      </div>

      <PanelSection title="GitHub Stats">
        {[
          ['Repos', '24'],
          ['Stars', '2,845'],
          ['Forks', '340'],
          ['Contributions (year)', '1,247'],
          ['Open Issues', '12'],
          ['Open PRs', '4'],
        ].map(([l, v]) => (
          <div key={l} className="flex justify-between py-2 text-xs border-b border-border last:border-b-0">
            <span className="text-text-dim">{l}</span>
            <span className="text-cyan">{v}</span>
          </div>
        ))}
      </PanelSection>

      <PanelSection title="Languages">
        <div className="flex h-[6px] rounded-full overflow-hidden mb-3">
          {SITE.languages.map(l => (
            <div
              key={l.name}
              className="transition-all duration-300"
              style={{ width: `${l.pct}%`, background: l.color }}
            />
          ))}
        </div>
        <div className="flex flex-col gap-1.5">
          {SITE.languages.map(l => (
            <div key={l.name} className="flex items-center gap-2 text-xs">
              <span className="w-2 h-2 rounded-full shrink-0" style={{ background: l.color }} />
              <span className="flex-1 text-text">{l.name}</span>
              <span className="text-text-dim">{l.pct}%</span>
            </div>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="Top Repos">
        {SITE.topRepos.map(r => (
          <div key={r.name} className="flex items-center gap-2 py-2 border-b border-border last:border-b-0 text-xs">
            <span className="flex-1 text-cyan cursor-pointer hover:underline">{r.name}</span>
            <span className="text-yellow">{r.stars}</span>
          </div>
        ))}
      </PanelSection>
    </div>
  );
}

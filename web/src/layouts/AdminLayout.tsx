import { useState, useEffect } from 'react';
import { Outlet, useNavigate, useLocation, useSearchParams } from 'react-router-dom';
import {
  LayoutDashboard, FileText, FolderGit, Tag, MessageSquare,
  Users, Settings, Globe, Menu, X, Images, RefreshCw,
  LogOut, Circle, GitBranch, Zap, TriangleAlert, Key, Timer,
} from 'lucide-react';
import { ADMIN_SIDEBAR } from '../services/adminApi';

const ICON_MAP: Record<string, React.ReactNode> = {
  LayoutDashboard: <LayoutDashboard className="w-[15px] h-[15px]" />,
  FileText: <FileText className="w-[15px] h-[15px]" />,
  FolderGit: <FolderGit className="w-[15px] h-[15px]" />,
  Tag: <Tag className="w-[15px] h-[15px]" />,
  MessageSquare: <MessageSquare className="w-[15px] h-[15px]" />,
  Users: <Users className="w-[15px] h-[15px]" />,
  Settings: <Settings className="w-[15px] h-[15px]" />,
  Globe: <Globe className="w-[15px] h-[15px]" />,
  Menu: <Menu className="w-[15px] h-[15px]" />,
  Images: <Images className="w-[15px] h-[15px]" />,
  RefreshCw: <RefreshCw className="w-[15px] h-[15px]" />,
};

const NAV_GROUPS = [
  { title: 'Dashboard', items: ADMIN_SIDEBAR.DASHBOARD },
  { title: 'System', items: ADMIN_SIDEBAR.SYSTEM },
];

function Sidebar({ currentPath, token, isOpen, onClose }: { currentPath: string; token: string; isOpen: boolean; onClose: () => void }) {
  const navigate = useNavigate();
  const navTo = (path: string) => navigate(`${path}${token ? `?token=${token}` : ''}`);

  const handleNav = (path: string) => {
    navTo(path);
    onClose();
  };

  return (
    <>
      {isOpen && (
        <div className="fixed inset-0 bg-black/60 z-20 md:hidden" onClick={onClose} />
      )}
      <aside className={`
        overflow-y-auto border-r border-border bg-surface-2
        ${isOpen
          ? 'fixed left-0 top-9 bottom-7 w-60 z-30'
          : 'hidden md:block md:w-full'
        }
      `}>
        <style>{`
          .sidebar-scroll::-webkit-scrollbar { width: 6px; }
          .sidebar-scroll::-webkit-scrollbar-thumb { background: var(--border); }
        `}</style>
        <div className="sidebar-scroll h-full overflow-y-auto py-2">
          {isOpen && (
            <div className="flex justify-end px-4 pb-2">
              <button onClick={onClose} className="text-text-dim hover:text-cyan text-sm">
                <X className="w-4 h-4" />
              </button>
            </div>
          )}
          {NAV_GROUPS.map(group => (
            <div key={group.title}>
              <div className="flex items-center gap-1.5 px-4 py-2.5 text-[10px] text-text-dim uppercase tracking-wider">
                <span className="text-purple">{'//'}</span>
                {group.title}
              </div>
              {group.items.map(item => {
                const isActive = currentPath === `/admin/${item.key}` || (item.key === 'dashboard' && currentPath === '/admin');
                return (
                  <div
                    key={item.key}
                    onClick={() => handleNav(`/admin/${item.key === 'dashboard' ? '' : item.key}`)}
                    className={[
                      'flex items-center gap-2.5 px-5 py-1.5 text-sm cursor-pointer transition-all duration-150',
                      'border-l-2 hover:bg-[rgba(0,212,255,0.04)] hover:text-cyan',
                      isActive ? 'border-l-cyan bg-[rgba(0,212,255,0.08)] text-cyan' : 'border-l-transparent text-text',
                    ].join(' ')}
                  >
                    <span className="w-4 flex items-center justify-center shrink-0">{ICON_MAP[item.icon]}</span>
                    <span>{item.label}</span>
                  </div>
                );
              })}
            </div>
          ))}

          <div className="h-px bg-border mx-4 my-2" />

          <div
            onClick={() => {
              sessionStorage.removeItem('borealis_admin_token');
              sessionStorage.removeItem('borealis_admin_token_at');
              navigate('/');
            }}
            className="flex items-center gap-2.5 px-5 py-1.5 text-sm cursor-pointer text-red hover:bg-[rgba(255,83,112,0.06)] border-l-2 border-l-transparent transition-all mt-1"
          >
            <LogOut className="w-[15px] h-[15px]" />
            <span>退出</span>
          </div>
        </div>
      </aside>
    </>
  );
}

function AdminTitlebar({ section, onMenuClick }: { section: string; onMenuClick: () => void }) {
  const labels: Record<string, string> = {
    dashboard: '概览',
    posts: '文章管理',
    projects: '项目管理',
    tags: '标签管理',
    comments: '评论管理',
    account: '账号管理',
    settings: '站点设置',
    assets: '资源管理',
    site: '作者资料',
    nav: '导航管理',
    backups: '备份管理',
  };
  const label = labels[section] || '站点管理';
  return (
    <div className="flex items-center gap-3 px-3 py-0 text-xs text-text-dim border-b border-border bg-surface-2">
      <button onClick={onMenuClick} className="md:hidden text-text-dim hover:text-cyan px-0.5" title="Toggle sidebar">
        <Menu className="w-4 h-4" />
      </button>
      <div className="flex gap-1.5 max-sm:hidden">
        <span className="w-3 h-3 rounded-full" style={{ background: '#ff5f57' }} />
        <span className="w-3 h-3 rounded-full" style={{ background: '#febc2e' }} />
        <span className="w-3 h-3 rounded-full" style={{ background: '#28c840' }} />
      </div>
      <div className="flex-1 text-center">
        <span className="text-green">borealis</span>
        <span className="text-text-dim">@</span>
        <span className="text-purple">admin</span>
        <span className="text-text-dim">:</span>
        <span className="text-cyan">~/{section === 'dashboard' ? '' : section}</span>
        <span className="text-text-dim">$</span>
        <span className="text-text-dim ml-2 max-sm:hidden">./manage.sh — {label}</span>
      </div>
      <div className="flex items-center gap-2 max-sm:hidden">
        <span className="w-1.5 h-1.5 rounded-full bg-green shadow-[0_0_6px_#05ffa1] animate-pulse" />
        <span className="text-green">online</span>
        <span className="text-text-dim">v2.4.1</span>
      </div>
    </div>
  );
}

function AdminStatusbar() {
  const [time, setTime] = useState('');

  useEffect(() => {
    const fn = () => {
      const d = new Date();
      setTime(
        String(d.getHours()).padStart(2, '0') + ':' +
        String(d.getMinutes()).padStart(2, '0') + ':' +
        String(d.getSeconds()).padStart(2, '0')
      );
    };
    fn();
    const id = setInterval(fn, 1000);
    return () => clearInterval(id);
  }, []);

  return (
    <div className="flex items-center px-3 py-0 text-[11px] text-text-dim border-t border-border bg-surface-2 gap-4">
      <span className="bg-cyan text-surface px-2.5 py-0.5 h-full flex items-center font-bold text-[10px] tracking-wider -my-0.5 shrink-0">
        ADMIN
      </span>
      <span className="text-green max-sm:hidden"><GitBranch className="w-3 h-3 inline" /> main</span>
      <span className="max-sm:hidden"><Circle className="w-2 h-2 inline text-green fill-green" /> 2 req/s</span>
      <span className="max-sm:hidden"><Zap className="w-3 h-3 inline" /> 0.24 load</span>
      <span className="text-red max-sm:hidden"><TriangleAlert className="w-3 h-3 inline" /> 2 alerts</span>
      <div className="ml-auto flex gap-4 items-center">
        <span className="text-yellow max-sm:hidden"><Key className="w-3 h-3 inline" /> admin_4a3f2b</span>
        <span><Timer className="w-3 h-3 inline" /> {time}</span>
      </div>
    </div>
  );
}

export default function AdminLayout() {
  const location = useLocation();
  const [searchParams] = useSearchParams();
  const token = searchParams.get('token') || '';
  const sectionRaw = location.pathname.replace('/admin/', '') || 'dashboard';
  const section = sectionRaw.startsWith('posts') ? 'posts'
    : sectionRaw.startsWith('projects') ? 'projects' : sectionRaw;
  const [sidebarOpen, setSidebarOpen] = useState(false);

  return (
    <div className="h-screen w-full overflow-hidden bg-surface text-text font-mono grid grid-rows-[36px_1fr_28px]">
      <div
        className="fixed inset-0 pointer-events-none z-0"
        style={{
          backgroundImage: `
            linear-gradient(rgba(0,212,255,0.02) 1px, transparent 1px),
            linear-gradient(90deg, rgba(0,212,255,0.02) 1px, transparent 1px)
          `,
          backgroundSize: '40px 40px',
        }}
      />
      <div
        className="fixed inset-0 pointer-events-none z-0"
        style={{
          background: `
            radial-gradient(ellipse at 20% 0%, rgba(185,103,255,0.06), transparent 50%),
            radial-gradient(ellipse at 80% 100%, rgba(0,212,255,0.06), transparent 50%)
          `,
        }}
      />
      <div
        className="fixed inset-0 pointer-events-none z-[1] opacity-[0.03]"
        style={{
          backgroundImage:
            'repeating-linear-gradient(0deg, transparent, transparent 2px, rgba(0,255,65,0.08) 2px, rgba(0,255,65,0.08) 4px)',
        }}
      />

      <div className="relative z-10">
        <AdminTitlebar section={section} onMenuClick={() => setSidebarOpen(true)} />
      </div>

      <div className="relative z-10 grid grid-cols-1 md:grid-cols-[220px_1fr] overflow-hidden">
        <Sidebar currentPath={location.pathname} token={token} isOpen={sidebarOpen} onClose={() => setSidebarOpen(false)} />
        <main className="overflow-y-auto p-7 md:p-9">
          <Outlet />
        </main>
      </div>

      <div className="relative z-10">
        <AdminStatusbar />
      </div>
    </div>
  );
}

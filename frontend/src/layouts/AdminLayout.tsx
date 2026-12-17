import { useState, useEffect } from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import {
  LayoutDashboard, FileText, FolderGit, Tag, MessageSquare,
  Users, Settings, Globe, Menu, X, Images, RefreshCw,
  LogOut, Circle, GitBranch, Zap, TriangleAlert, Key, Timer, FlaskConical,
} from 'lucide-react';
import { ADMIN_SIDEBAR } from '../services/adminApi';
import { clearToken } from '../utils/apiClient';
import AppearanceLayer from '../appearance/AppearanceLayer';
import AppearanceToggle from '../appearance/AppearanceToggle';
import LocaleToggle from '../i18n/LocaleToggle';
import { useI18n } from '../i18n/LocaleProvider';
import type { MessageKey } from '../i18n/locales';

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
  FlaskConical: <FlaskConical className="w-[15px] h-[15px]" />,
};

const NAV_GROUPS: { titleKey: MessageKey; items: typeof ADMIN_SIDEBAR.OVERVIEW }[] = [
  { titleKey: 'admin.group.dashboard', items: ADMIN_SIDEBAR.OVERVIEW },
  { titleKey: 'admin.group.content', items: ADMIN_SIDEBAR.CONTENT },
  { titleKey: 'admin.group.system', items: ADMIN_SIDEBAR.SYSTEM },
];

function Sidebar({ currentPath, isOpen, onClose }: { currentPath: string; isOpen: boolean; onClose: () => void }) {
  const { t } = useI18n();
  const navigate = useNavigate();
  const navTo = (path: string) => navigate(path);

  const handleNav = (path: string) => {
    navTo(path);
    onClose();
  };

  return (
    <>
      {isOpen && (
        <div className="fixed inset-0 bg-[var(--overlay)] z-20 md:hidden" onClick={onClose} />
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
            <div key={group.titleKey}>
              <div className="flex items-center gap-1.5 px-4 py-2.5 text-[10px] text-text-dim uppercase tracking-wider">
                <span className="text-purple">{'//'}</span>
                {t(group.titleKey)}
              </div>
              {group.items.map(item => {
                const isActive = currentPath === `/admin/${item.key}` || (item.key === 'dashboard' && currentPath === '/admin');
                return (
                  <div
                    key={item.key}
                    onClick={() => handleNav(`/admin/${item.key === 'dashboard' ? '' : item.key}`)}
                    className={[
                      'flex items-center gap-2.5 px-5 py-1.5 text-sm cursor-pointer transition-all duration-150',
                      'border-l-2 hover:bg-cyan/[0.04] hover:text-cyan',
                      isActive ? 'border-l-cyan bg-cyan/[0.08] text-cyan' : 'border-l-transparent text-text',
                    ].join(' ')}
                  >
                    <span className="w-4 flex items-center justify-center shrink-0">{ICON_MAP[item.icon]}</span>
                    <span>{t(item.labelKey as MessageKey)}</span>
                  </div>
                );
              })}
            </div>
          ))}

          <div className="h-px bg-border mx-4 my-2" />

          <div
            onClick={() => {
              clearToken();
              navigate('/');
            }}
            className="flex items-center gap-2.5 px-5 py-1.5 text-sm cursor-pointer text-red hover:bg-red/[0.06] border-l-2 border-l-transparent transition-all mt-1"
          >
            <LogOut className="w-[15px] h-[15px]" />
            <span>{t('admin.logout')}</span>
          </div>
        </div>
      </aside>
    </>
  );
}

function AdminTitlebar({ section, onMenuClick }: { section: string; onMenuClick: () => void }) {
  const { t } = useI18n();
  const labels: Record<string, MessageKey> = {
    dashboard: 'admin.section.dashboard',
    posts: 'admin.section.posts',
    projects: 'admin.section.projects',
    tags: 'admin.section.tags',
    comments: 'admin.section.comments',
    account: 'admin.section.account',
    settings: 'admin.section.settings',
    assets: 'admin.section.assets',
    site: 'admin.section.site',
    nav: 'admin.section.nav',
    backups: 'admin.section.backups',
    lab: 'admin.section.lab',
  };
  const label = t(labels[section] || 'admin.section.default');
  return (
    <div className="flex h-full items-center gap-3 px-3 py-0 text-xs text-text-dim border-b border-border bg-surface-2">
      <button onClick={onMenuClick} className="md:hidden text-text-dim hover:text-cyan px-0.5" title={t('action.toggleSidebar')}>
        <Menu className="w-4 h-4" />
      </button>
      <div className="flex gap-1.5 max-sm:hidden">
        <span className="w-3 h-3 rounded-full" style={{ background: 'rgb(var(--mac-red))' }} />
        <span className="w-3 h-3 rounded-full" style={{ background: 'rgb(var(--mac-yellow))' }} />
        <span className="w-3 h-3 rounded-full" style={{ background: 'rgb(var(--mac-green))' }} />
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
        <span className="w-1.5 h-1.5 rounded-full bg-green shadow-[0_0_6px_rgb(var(--green)_/_0.8)] animate-pulse" />
        <span className="text-green">{t('admin.statusbar.online')}</span>
        <span className="text-text-dim">v2.4.1</span>
      </div>
    </div>
  );
}

function AdminStatusbar() {
  const { t } = useI18n();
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
    <div className="flex h-full items-center px-3 py-0 text-[11px] text-text-dim border-t border-border bg-surface-2 gap-4">
      <span className="bg-cyan text-surface px-2.5 py-0.5 h-full flex items-center font-bold text-[10px] tracking-wider shrink-0">
        {t('admin.statusbar.admin')}
      </span>
      <span className="text-green max-sm:hidden"><GitBranch className="w-3 h-3 inline" /> main</span>
      <span className="max-sm:hidden"><Circle className="w-2 h-2 inline text-green fill-green" /> 2 req/s</span>
      <span className="max-sm:hidden"><Zap className="w-3 h-3 inline" /> 0.24 load</span>
      <span className="text-red max-sm:hidden"><TriangleAlert className="w-3 h-3 inline" /> 2 alerts</span>
      <div className="ml-auto flex gap-4 items-center">
        <span className="text-yellow max-sm:hidden"><Key className="w-3 h-3 inline" /> admin_4a3f2b</span>
        <LocaleToggle />
        <AppearanceToggle />
        <span><Timer className="w-3 h-3 inline" /> {time}</span>
      </div>
    </div>
  );
}

export default function AdminLayout() {
  const location = useLocation();
  const sectionRaw = location.pathname.replace('/admin/', '') || 'dashboard';
  const section = sectionRaw.startsWith('posts') ? 'posts'
    : sectionRaw.startsWith('projects') ? 'projects' : sectionRaw;
  const [sidebarOpen, setSidebarOpen] = useState(false);

  return (
    <div className="h-screen w-full overflow-hidden bg-surface text-text font-mono grid grid-rows-[36px_1fr_28px]">
      <AppearanceLayer />

      <div className="relative z-10">
        <AdminTitlebar section={section} onMenuClick={() => setSidebarOpen(true)} />
      </div>

      <div className="relative z-10 grid grid-cols-1 md:grid-cols-[220px_1fr] overflow-hidden terminal-pane">
        <Sidebar currentPath={location.pathname} isOpen={sidebarOpen} onClose={() => setSidebarOpen(false)} />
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

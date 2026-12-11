import { Link, useLocation } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { Calendar, Tag, X } from 'lucide-react';
import { fetchNavigation, fetchCategories, fetchArchive } from '../services/api';
import type { Category, ArchiveYear } from '../types';
import { useI18n } from '../i18n/LocaleProvider';
import type { MessageKey } from '../i18n/locales';
import { SITE_ROUTES, visibleRoutes } from './siteRoutes';
import type { SiteRoute } from './siteRoutes';
import SearchBar from './SearchBar';
import ArticleToc from '../components/ui/ArticleToc';

interface SidebarProps {
  isOpen: boolean;
  onClose: () => void;
}

export default function Sidebar({ isOpen, onClose }: SidebarProps) {
  const { t } = useI18n();
  return (
    <>
      {isOpen && (
        <div
          className="fixed inset-0 bg-[var(--overlay)] z-20"
          onClick={onClose}
        />
      )}

      <aside
        className={`
          bg-surface-2 border-r border-border py-3 shrink-0
          ${isOpen
            ? 'fixed left-0 top-9 bottom-7 w-60 z-30 overflow-y-auto'
            : 'hidden md:block md:w-60 md:overflow-y-auto'
          }
        `}
      >
        {isOpen && (
          <div className="flex justify-end px-4 pb-2">
            <button
              onClick={onClose}
              className="text-text-dim hover:text-cyan text-sm"
              title={t('common.close')}
            >
              <X className="w-4 h-4" />
            </button>
          </div>
        )}
        <SidebarContent onNavigate={onClose} />
      </aside>
    </>
  );
}

function SidebarContent({ onNavigate }: { onNavigate: () => void }) {
  const { pathname } = useLocation();
  // 入口本身来自 SITE_ROUTES；后端只告诉哪些被隐藏了。
  const { data: nav } = useQuery({ queryKey: ['navigation'], queryFn: fetchNavigation });
  const { data: categories } = useQuery({ queryKey: ['categories'], queryFn: fetchCategories });
  const { data: archive } = useQuery({ queryKey: ['archive'], queryFn: fetchArchive });

  const hidden = nav?.hidden ?? [];

  const archiveLinks = archive?.slice(0, 3).map((y: ArchiveYear) => ({
    label: String(y.year),
    count: y.months.reduce((s: number, m) => s + m.entries.length, 0),
  })) ?? [];

  return (
    <>
      <SearchBar />

      {/* 移动端没有右栏，文章目录放在这里，和桌面端共用同一个组件。 */}
      {pathname.startsWith('/article/') && (
        <div className="mt-3">
          <SectionTitle i18nKey="panel.onThisPage" />
          <ArticleToc compact />
        </div>
      )}

      <SectionTitle i18nKey="nav.explorer" />
      <div>
        {visibleRoutes(SITE_ROUTES.explorer, hidden).map(item => (
          <RouteItem key={item.id} route={item} onNavigate={onNavigate} />
        ))}
      </div>

      <div className="mt-3">
        <SectionTitle i18nKey="nav.categories" />
        {(categories ?? []).map((cat: Category) => (
          <TreeItem
            key={cat.label}
            icon={<Tag className="w-4 h-4" style={{ color: cat.color }} />}
            label={cat.label}
            badge={String(cat.count)}
            isNew={cat.isNew}
          />
        ))}
      </div>

      <div className="mt-3">
        <SectionTitle i18nKey="nav.archiveSection" />
        {archiveLinks.map((item: { label: string; count: number }) => (
          <TreeItem
            key={item.label}
            icon={<Calendar className="w-4 h-4" />}
            label={item.label}
            badge={String(item.count)}
          />
        ))}
      </div>

      <div className="mt-3">
        <SectionTitle i18nKey="nav.links" />
        <div>
          {visibleRoutes(SITE_ROUTES.links, hidden).map(item => (
            <RouteItem key={item.id} route={item} onNavigate={onNavigate} />
          ))}
        </div>
      </div>
    </>
  );
}

function SectionTitle({ i18nKey }: { i18nKey: MessageKey }) {
  const { t } = useI18n();
  return (
    <div className="flex items-center gap-1.5 px-4 py-1.5 text-text-dim uppercase tracking-wider label-meta">
      {/* 分组标题用 "#" 而不是倒三角：终端主题里 "#" 是分节记号，
          而倒三角会让人以为这里可以折叠——这些分组并没有折叠行为。 */}
      <span className="text-cyan select-none">#</span>
      {t(i18nKey)}
    </div>
  );
}

/** 由前端路由表驱动的入口项：图标、文案、顺序都来自 SITE_ROUTES。 */
function RouteItem({ route, onNavigate }: { route: SiteRoute; onNavigate?: () => void }) {
  const { t } = useI18n();
  const Icon = route.icon;
  return (
    <Link
      to={route.path}
      onClick={onNavigate}
      className="flex items-center gap-2 px-4 py-1.5 pl-6 text-[13px] font-sans text-text hover:bg-cyan/5 transition-colors duration-150 group no-underline"
    >
      <Icon className="w-4 h-4 text-text-dim" />
      <span className="flex-1">{t(route.labelKey)}</span>
    </Link>
  );
}

interface TreeItemProps {
  icon?: string | React.ReactNode;
  label: string;
  badge?: string | null;
  isNew?: boolean;
}

function TreeItem({ icon, label, badge, isNew }: TreeItemProps) {
  return (
    <div className="flex items-center gap-2 px-4 py-1.5 pl-6 text-[13px] font-sans text-text cursor-pointer hover:bg-cyan/5 transition-colors duration-150 group">
      {typeof icon === 'string' ? <span className="text-sm">{icon}</span> : icon}
      <span className="flex-1">{label}</span>
      {badge && (
        <span
          className={`text-[10px] px-1.5 py-0.5 rounded-full ${
            isNew ? 'bg-green/15 text-green' : 'bg-surface-3 text-text-dim'
          }`}
        >
          {badge}
        </span>
      )}
    </div>
  );
}

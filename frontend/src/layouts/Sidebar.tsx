import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { Calendar, ChevronDown, Diamond, Search, X } from 'lucide-react';
import { fetchNavigation, fetchCategories, fetchArchive } from '../services/api';
import type { NavItem, Category, ArchiveYear } from '../types';
import { useI18n, useNavLabel } from '../i18n/LocaleProvider';
import type { MessageKey } from '../i18n/locales';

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
          className="fixed inset-0 bg-black/60 z-20"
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
  const { data: nav } = useQuery({ queryKey: ['navigation'], queryFn: fetchNavigation });
  const { data: categories } = useQuery({ queryKey: ['categories'], queryFn: fetchCategories });
  const { data: archive } = useQuery({ queryKey: ['archive'], queryFn: fetchArchive });

  const archiveLinks = archive?.slice(0, 3).map((y: ArchiveYear) => ({
    label: String(y.year),
    count: y.months.reduce((s: number, m) => s + m.entries.length, 0),
  })) ?? [];

  return (
    <>
      <SearchBar />
      <SectionTitle i18nKey="nav.explorer" />
      <div className="pl-4">
        {(nav?.explorer ?? []).map((item: NavItem) => (
          <NavTreeItem key={item.path || item.label} item={item} onNavigate={onNavigate} />
        ))}
      </div>

      <div className="mt-3">
        <SectionTitle i18nKey="nav.categories" />
        {(categories ?? []).map((cat: Category) => (
          <TreeItem
            key={cat.label}
            icon={<Diamond className="w-4 h-4" style={{ color: cat.color }} />}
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
        {(nav?.links ?? []).map((item: NavItem) => (
          <NavTreeItem key={item.path || item.label} item={item} onNavigate={onNavigate} />
        ))}
      </div>
    </>
  );
}

function SearchBar() {
  return (
    <div className="flex items-center gap-2 mx-3 mb-3 px-3 py-2 bg-surface-3 border border-border rounded text-xs text-text-dim">
      <Search className="w-4 h-4" />
      <input
        type="text"
        placeholder="grep -r '...'"
        className="flex-1 bg-transparent border-none outline-none text-text font-mono text-xs"
      />
    </div>
  );
}

function SectionTitle({ i18nKey }: { i18nKey: MessageKey }) {
  const { t } = useI18n();
  return (
    <div className="flex items-center gap-1.5 px-4 py-1.5 text-text-dim uppercase tracking-wider label-meta">
      <ChevronDown className="w-3 h-3" />
      {t(i18nKey)}
    </div>
  );
}

function NavTreeItem({ item, onNavigate }: { item: NavItem; onNavigate?: () => void }) {
  const label = useNavLabel(item.label, item.path);
  return (
    <TreeItem
      label={label}
      path={item.path}
      badge={item.badge}
      onNavigate={onNavigate}
    />
  );
}

interface TreeItemProps {
  icon?: string | React.ReactNode;
  label: string;
  badge?: string | null;
  isNew?: boolean;
  path?: string;
  onNavigate?: () => void;
}

function TreeItem({ icon, label, badge, isNew, path, onNavigate }: TreeItemProps) {
  const content = (
    <>
      {typeof icon === 'string' ? <span className="text-sm">{icon}</span> : icon}
      <span className="flex-1">{label}</span>
      {badge && (
        <span
          className={`text-[10px] px-1.5 py-0.5 rounded-full ${
            isNew
              ? 'bg-green/15 text-green'
              : 'bg-surface-3 text-text-dim'
          }`}
        >
          {badge}
        </span>
      )}
    </>
  );

  const className =
    // 界面文案走 font-sans：等宽栈会把中文压进 12px 的等宽格子里，笔画糊成一团。
    // 提到 13px 并允许中文用比例字体，是可读性最关键的一步。
    'flex items-center gap-2 px-4 py-1.5 pl-6 text-[13px] font-sans text-text cursor-pointer hover:bg-cyan/5 transition-colors duration-150 group no-underline';

  if (path && path !== '#') {
    return (
      <Link
        to={path}
        onClick={onNavigate}
        className={className}
      >
        {content}
      </Link>
    );
  }

  return (
    <div className={className}>
      {content}
    </div>
  );
}
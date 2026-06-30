import { Link } from 'react-router-dom';
import { Calendar, ChevronDown, Diamond, Search, X } from 'lucide-react';
import { NAV } from '../config/navigation';

interface SidebarProps {
  isOpen: boolean;
  onClose: () => void;
}

export default function Sidebar({ isOpen, onClose }: SidebarProps) {
  return (
    <>
      {/* Overlay backdrop on mobile */}
      {isOpen && (
        <div
          className="fixed inset-0 bg-black/60 z-20"
          onClick={onClose}
        />
      )}

      {/* Sidebar: hidden on mobile, visible from md up. Overlay when toggled. */}
      <aside
        className={`
          bg-surface-2 border-r border-border py-3 shrink-0
          ${isOpen
            ? 'fixed left-0 top-9 bottom-7 w-60 z-30 overflow-y-auto'
            : 'hidden md:block md:w-60 md:overflow-y-auto'
          }
        `}
      >
        {/* Close button for overlay */}
        {isOpen && (
          <div className="flex justify-end px-4 pb-2">
            <button
              onClick={onClose}
              className="text-text-dim hover:text-cyan text-sm"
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
  return (
    <>
      <SearchBar />
      <SectionTitle>Explorer</SectionTitle>
      <div className="pl-4">
        {NAV.EXPLORER.map(item => (
          <TreeItem
            key={item.label}
            icon={item.icon}
            label={item.label}
            path={item.path}
            onNavigate={onNavigate}
          />
        ))}
      </div>

      <div className="mt-3">
        <SectionTitle>Categories</SectionTitle>
        {NAV.CATEGORIES.map(cat => (
          <TreeItem
            key={cat.label}
            icon={<Diamond className="w-4 h-4" style={{ color: cat.color }} />}
            label={cat.label}
            badge={String(cat.count)}
            isNew={'isNew' in cat && cat.isNew}
          />
        ))}
      </div>

      <div className="mt-3">
        <SectionTitle>Archive</SectionTitle>
        {NAV.ARCHIVE_LINKS.map(item => (
          <TreeItem
            key={item.label}
            icon={<Calendar className="w-4 h-4" />}
            label={item.label}
            badge={String(item.count)}
          />
        ))}
      </div>

      <div className="mt-3">
        <SectionTitle>Links</SectionTitle>
        {NAV.LINKS.map(item => (
          <TreeItem
            key={item.label}
            icon={item.icon}
            label={item.label}
            path={item.path}
            onNavigate={onNavigate}
          />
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

function SectionTitle({ children }: { children: string }) {
  return (
    <div className="flex items-center gap-1.5 px-4 py-1.5 text-[10px] text-text-dim uppercase tracking-wider">
      <ChevronDown className="w-3 h-3" />
      {children}
    </div>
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
    'flex items-center gap-2 px-4 py-1 pl-6 text-xs text-text cursor-pointer hover:bg-cyan/5 transition-colors duration-150 group no-underline';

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

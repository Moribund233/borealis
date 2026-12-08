import { useLocation } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { X } from 'lucide-react';
import { fetchSite } from '../services/api';
import HomePanel from '../components/rightpanel/HomePanel';
import ArticlePanel from '../components/rightpanel/ArticlePanel';
import ArchivePanel from '../components/rightpanel/ArchivePanel';
import ProjectsPanel from '../components/rightpanel/ProjectsPanel';

interface RightPanelProps {
  isOpen: boolean;
  onClose: () => void;
  onOpenTerminal: () => void;
}

/**
 * 桌面端右侧栏。
 *
 * 只负责容器（抽屉/固定列的显隐）与按路由选择面板；各面板的内容与取数
 * 分别放在 components/rightpanel/ 下，避免一个文件里堆四套面板。
 */
export default function RightPanel({ isOpen, onClose, onOpenTerminal }: RightPanelProps) {
  const location = useLocation();
  const path = location.pathname;
  const { data: site } = useQuery({ queryKey: ['site'], queryFn: fetchSite });

  let content: React.ReactNode;
  if (path.startsWith('/article/')) {
    content = <ArticlePanel site={site} />;
  } else if (path === '/archive') {
    content = <ArchivePanel />;
  } else if (path === '/projects') {
    content = <ProjectsPanel site={site} />;
  } else {
    content = <HomePanel site={site} onOpenTerminal={onOpenTerminal} />;
  }

  return (
    <>
      {isOpen && (
        <div
          className="fixed inset-0 bg-[var(--overlay)] z-20"
          onClick={onClose}
        />
      )}

      <aside
        onDoubleClick={onOpenTerminal}
        className={`
          bg-surface-2 border-l border-border shrink-0 w-[300px] select-none
          ${isOpen
            ? 'fixed right-0 top-9 bottom-7 z-30 overflow-y-auto'
            : 'hidden xl:block xl:overflow-y-auto'
          }
        `}
      >
        <div className="p-5 min-h-full flex flex-col">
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
        </div>
      </aside>
    </>
  );
}

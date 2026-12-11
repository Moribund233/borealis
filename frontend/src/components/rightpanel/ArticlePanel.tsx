import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { fetchTags } from '../../services/api';
import type { SiteInfo } from '../../types';
import Tag from '../ui/Tag';
import ArticleToc from '../ui/ArticleToc';
import { PanelSection } from './PanelSection';

/** 文章页右栏：作者信息、标签云、阅读进度条。 */
export default function ArticlePanel({ site }: { site?: SiteInfo }) {
  const { data: tags } = useQuery({ queryKey: ['tags'], queryFn: fetchTags });
  const [progress, setProgress] = useState(0);

  // 滚动容器是 ShellLayout 的 <main>，不是 window——监听 window 永远读不到滚动。
  // 文章是异步渲染的：mount 时 main 还没有可滚动高度，所以还要在内容变化时重算。
  useEffect(() => {
    const main = document.querySelector('main');
    if (!main) return;
    const update = () => {
      const scrollable = main.scrollHeight - main.clientHeight;
      const next = scrollable <= 0 ? 0 : Math.min(100, Math.max(0, (main.scrollTop / scrollable) * 100));
      // 进度条自身的 DOM 变化也会触发 observer；值没变就不 setState，避免循环。
      setProgress(prev => Math.abs(prev - next) < 0.5 ? prev : next);
    };
    let scheduled = false;
    const schedule = () => {
      if (scheduled) return;
      scheduled = true;
      requestAnimationFrame(() => { scheduled = false; update(); });
    };
    update();
    const observer = new MutationObserver(schedule);
    observer.observe(main, { childList: true, subtree: true });
    main.addEventListener('scroll', schedule, { passive: true });
    window.addEventListener('resize', schedule);
    return () => {
      observer.disconnect();
      main.removeEventListener('scroll', schedule);
      window.removeEventListener('resize', schedule);
    };
  }, []);

  return (
    <div>
      <PanelSection title="panel.onThisPage">
        <ArticleToc />
      </PanelSection>

      <PanelSection title="panel.author">
        <div className="flex gap-3 items-center mb-3">
          <div className="w-10 h-10 rounded-full bg-gradient-to-br from-cyan to-purple flex items-center justify-center text-base text-surface shrink-0">
            {site?.author?.name?.charAt(0) ?? 'M'}
          </div>
          <div>
            <div className="text-[13px] text-text font-sans font-semibold">{site?.author?.name}</div>
            <div className="text-[11px] text-text-dim">{site?.author?.handle}</div>
          </div>
        </div>
        <div className="flex gap-1.5 flex-wrap">
          {(site?.social ?? []).slice(0, 2).map(s => (
            <a
              key={s.label}
              href={s.url}
              className="flex flex-1 min-w-[60px] items-center justify-center gap-1 py-1.5 bg-surface-3 border border-border rounded text-[10px] text-text-dim hover:text-cyan hover:border-cyan transition-all hover:-translate-y-0.5 no-underline"
            >
              {s.label}
            </a>
          ))}
        </div>
      </PanelSection>

      <PanelSection title="panel.tags">
        <div className="flex gap-1.5 flex-wrap">
          {/* 之前用的是 tag-${className}，但项目里从未定义过 .tag-* 规则，
              标签只剩裸文字。改用 Tag 组件按 class_name 映射配色。 */}
          {(tags ?? []).slice(0, 10).map(t => (
            <Tag key={t.label} label={t.label} className={t.className} />
          ))}
        </div>
      </PanelSection>

      <PanelSection title="panel.readingProgress">
        <div className="h-1 bg-surface-3 rounded-full overflow-hidden">
          <div
            className="h-full rounded-full bg-gradient-to-r from-cyan to-purple transition-all duration-100"
            style={{ width: `${progress}%` }}
          />
        </div>
        <div className="text-[11px] text-text-dim mt-1.5 text-right">{Math.round(progress)}%</div>
      </PanelSection>
    </div>
  );
}

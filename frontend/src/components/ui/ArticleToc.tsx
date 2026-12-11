import { useEffect, useMemo, useState } from 'react';
import { useLocation } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { fetchPost } from '../../services/api';
import { useI18n } from '../../i18n/LocaleProvider';

interface Heading {
  id: string;
  level: number;
  text: string;
}

/**
 * 从原始 markdown 提取二三级标题，id 用标题在正文中的字符偏移——
 * 正文渲染器 MD_COMPONENTS 用同一个偏移给 <h2>/<h3> 设 id，两边不需要 slugify，
 * 中文标题也不会因为转写规则不一致而对不上。
 */
export function extractHeadings(content?: string): Heading[] {
  if (!content) return [];
  const result: Heading[] = [];
  const re = /^(#{2,3})\s+(.+?)\s*#*$/gm;
  let match: RegExpExecArray | null;
  while ((match = re.exec(content)) !== null) {
    result.push({
      id: `sec-${match.index}`,
      level: match[1].length,
      text: match[2].replace(/[*_`~]/g, '').trim(),
    });
  }
  return result;
}

export default function ArticleToc({ compact = false }: { compact?: boolean }) {
  const { t } = useI18n();
  const { pathname } = useLocation();
  const slug = pathname.startsWith('/article/') ? pathname.slice('/article/'.length) : '';
  const { data: post } = useQuery({
    queryKey: ['post', slug],
    queryFn: () => fetchPost(slug),
    enabled: !!slug,
  });
  const headings = useMemo(() => extractHeadings(post?.content), [post?.content]);
  const [active, setActive] = useState('');

  useEffect(() => {
    const main = document.querySelector('main');
    if (!main || headings.length === 0) return;
    const update = () => {
      const threshold = main.getBoundingClientRect().top + 120;
      let current = headings[0].id;
      for (const h of headings) {
        const el = document.getElementById(h.id);
        if (el && el.getBoundingClientRect().top <= threshold) current = h.id;
      }
      setActive(prev => (prev === current ? prev : current));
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
  }, [headings]);

  if (headings.length === 0) {
    return <div className="text-xs text-text-dim">{t('rightPanel.scrollHighlight')}</div>;
  }

  return (
    <nav className={compact ? 'space-y-0.5' : 'space-y-1'}>
      {headings.map(h => (
        <button
          key={h.id}
          type="button"
          onClick={() => document.getElementById(h.id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })}
          className={`w-full text-left font-sans rounded transition-colors cursor-pointer ${
            compact ? 'px-4 py-1 pl-6 text-[13px]' : 'px-2 py-1 text-xs'
          } ${
            active === h.id
              ? 'text-cyan bg-cyan/10'
              : 'text-text-dim hover:text-cyan hover:bg-cyan/5'
          }`}
        >
          {h.level === 3 && <span className="text-text-dim mr-1">··</span>}
          <span className="truncate">{h.text}</span>
        </button>
      ))}
    </nav>
  );
}

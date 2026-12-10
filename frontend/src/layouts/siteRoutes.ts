import {
  Archive, FolderGit2, Home, Info, FlaskConical, Layers,
} from 'lucide-react';
import type { MessageKey } from '../i18n/locales';

/**
 * 侧边栏入口表 —— 全站导航的唯一定义处。
 *
 * 页面本来就是前端实现的，路由、图标、顺序、文案都属于前端知识；让后端下发
 * 导航项会把同一份事实拆成两处：后端写死一个前端不存在的 path 就是死链，
 * 后端给的 label 也参与不了 i18n（只能靠 PATH_LABELS 反查抵消），图标和顺序
 * 更是无从表达。
 *
 * 因此后端只存"哪些入口被隐藏"（NavigationState.hidden），这里用稳定的 id
 * 与之对接。id 一旦发布就不要改：它会被持久化在 site_config 里。
 */
export interface SiteRoute {
  /** 稳定标识，用于与后端存的隐藏列表对应；不要随意改名。 */
  id: string;
  path: string;
  labelKey: MessageKey;
  icon: typeof Home;
}

export const SITE_ROUTES: { explorer: SiteRoute[]; links: SiteRoute[] } = {
  explorer: [
    { id: 'home', path: '/', labelKey: 'nav.home', icon: Home },
    { id: 'posts', path: '/posts', labelKey: 'nav.articles', icon: FolderGit2 },
    { id: 'projects', path: '/projects', labelKey: 'nav.projects', icon: Layers },
    { id: 'lab', path: '/lab', labelKey: 'nav.lab', icon: FlaskConical },
    { id: 'archive', path: '/archive', labelKey: 'nav.archive', icon: Archive },
  ],
  links: [
    { id: 'about', path: '/about', labelKey: 'nav.about', icon: Info },
  ],
};

/** 所有入口的扁平列表，后台编辑器用来渲染可勾选项。 */
export const ALL_ROUTES: SiteRoute[] = [...SITE_ROUTES.explorer, ...SITE_ROUTES.links];

/**
 * 按隐藏列表过滤入口。
 *
 * 未知 id 直接忽略：后端可能比前端先升级，存了一个当前前端还不认识的入口，
 * 这时应当"什么都不隐藏"，而不是把侧栏搞坏。
 */
export function visibleRoutes(
  group: SiteRoute[],
  hidden: readonly string[],
): SiteRoute[] {
  if (hidden.length === 0) return group;
  const hiddenSet = new Set(hidden);
  return group.filter(route => !hiddenSet.has(route.id));
}

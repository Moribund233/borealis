import type { operations } from '../types/api.generated';
import type {
  PostPagination, Post, PostNavigation,
  ProjectPagination, Project, ArchiveYear, SiteInfo,
  NavigationState, Category, ContributionCalendar,
  CommentListResult, CommentItem, LabCommentListResult, LabCommentItem, SiteStats, Tag,
  RealStats, SearchResult, LabAppPagination,
} from '../types';
import { API_BASE_URL, apiOrigin } from '../config/api';

/**
 * 后端返回的资源 URL 是根相对路径（/uploads/...），在同源部署时可直接用；
 * 但 API 单独部署（本地开发 localhost:8080 / 网关不同源）时会指向前端站点导致 404。
 * 这里把根相对路径指回 API 所在 origin。
 */
export function resolveAssetUrl(url?: string | null): string {
  if (!url) return '';
  if (/^[a-z][a-z0-9+.-]*:\/\//i.test(url) || url.startsWith('data:') || url.startsWith('//')) return url;
  if (url.startsWith('/')) {
    return `${apiOrigin()}${url}`;
  }
  return url;
}

type PostQuery = NonNullable<operations['listPosts']['parameters']['query']>;
type ProjectQuery = NonNullable<operations['listProjects']['parameters']['query']>;
type LabAppQuery = NonNullable<operations['listLabApps']['parameters']['query']>;
type CreateCommentBody = NonNullable<NonNullable<operations['createComment']['requestBody']>['content']['application/json']>;
type CreateLabCommentBody = NonNullable<NonNullable<operations['createLabComment']['requestBody']>['content']['application/json']>;

async function publicGet<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    headers: { 'Content-Type': 'application/json' },
  });
  const body = await res.json().catch(() => null);
  if (!res.ok) throw new Error(body?.message || `API ${res.status}: ${res.statusText}`);
  if (!body || body.code !== 0) throw new Error(body?.message || `API error code ${body?.code}`);
  return body.data as T;
}

async function publicPost<T>(path: string, payload?: unknown): Promise<T> {
  const res = await fetch(`${API_BASE_URL}${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: payload ? JSON.stringify(payload) : undefined,
  });
  const body = await res.json().catch(() => null);
  if (!res.ok) throw new Error(body?.message || `API ${res.status}: ${res.statusText}`);
  if (!body || body.code !== 0) throw new Error(body?.message || `API error code ${body?.code}`);
  return body.data as T;
}

// ===== Posts =====

export async function fetchPosts(page: PostQuery['page'] = 1, size: PostQuery['size'] = 10): Promise<PostPagination> {
  const qs = new URLSearchParams({ page: String(page), size: String(size) });
  return publicGet<PostPagination>(`/posts?${qs}`);
}

/**
 * 注意：下面这些取数函数**不吞异常**。
 *
 * 早期实现用 `catch { return null }` 把失败伪装成"没有数据"，页面无法区分
 * "接口挂了"和"本来就没有内容"，React Query 的 isError/重试也永远不会触发。
 * 现在异常一律上抛，由调用方的 isError 分支展示错误态。
 */
export async function fetchPost(slug: string): Promise<Post> {
  return publicGet<Post>(`/posts/${slug}`);
}

export async function fetchFeaturedPost(): Promise<Post> {
  return publicGet<Post>('/posts/featured');
}

export async function fetchRelatedPosts(slug: string, limit = 4): Promise<Post[]> {
  return publicGet<Post[]>(`/posts/${slug}/related?limit=${limit}`);
}

export async function fetchPrevNext(slug: string): Promise<PostNavigation> {
  return publicGet<PostNavigation>(`/posts/${slug}/prev-next`);
}

export async function fetchPostComments(slug: string): Promise<CommentListResult> {
  return publicGet<CommentListResult>(`/posts/${slug}/comments`);
}

// ===== Projects =====

export async function fetchProjects(language?: ProjectQuery['language']): Promise<ProjectPagination> {
  const qs = language ? `?language=${encodeURIComponent(language)}` : '';
  return publicGet<ProjectPagination>(`/projects${qs}`);
}

export async function fetchFeaturedProject(): Promise<Project> {
  return publicGet<Project>('/projects/featured');
}

// ===== Archive =====

export async function fetchArchive(): Promise<ArchiveYear[]> {
  return publicGet<ArchiveYear[]>('/archive');
}

// ===== Site =====

export async function fetchSite(): Promise<SiteInfo> {
  const site = await publicGet<SiteInfo>('/site');
  if (site.author?.avatar) {
    return { ...site, author: { ...site.author, avatar: resolveAssetUrl(site.author.avatar) } };
  }
  return site;
}

export async function fetchNavigation(): Promise<NavigationState> {
  return publicGet<NavigationState>('/navigation');
}

export async function fetchStats(): Promise<SiteStats> {
  return publicGet<SiteStats>('/stats');
}

/** 实时统计（绕过缓存），供终端 neofetch 展示真实数字。 */
export async function fetchRealStats(): Promise<RealStats> {
  return publicGet<RealStats>('/stats/realtime');
}

/** 全文搜索文章。 */
export async function searchPosts(q: string, page = 1, size = 10): Promise<SearchResult> {
  const qs = new URLSearchParams({ q, page: String(page), size: String(size) });
  return publicGet<SearchResult>(`/search?${qs}`);
}

export async function fetchTags(): Promise<Tag[]> {
  return publicGet<Tag[]>('/tags');
}

export async function fetchCategories(): Promise<Category[]> {
  return publicGet<Category[]>('/categories');
}

// ===== Wallpapers =====

type WallpaperDTO = NonNullable<
  NonNullable<operations['listWallpapers']['responses']['200']['content']['application/json']['data']>
>[number];

// 契约字段为可选，实际返回恒有值，这里收紧成必填以匹配本地偏好结构。
export type Wallpaper = { [K in keyof WallpaperDTO]-?: NonNullable<WallpaperDTO[K]> };

export async function fetchWallpapers(): Promise<Wallpaper[]> {
  const items = await publicGet<Wallpaper[]>('/wallpapers');
  return items.map(wp => ({ ...wp, url: resolveAssetUrl(wp.url) }));
}

// ===== Contribution =====

export async function fetchContribution(): Promise<ContributionCalendar> {
  return publicGet<ContributionCalendar>('/contribution');
}

// ===== 实验室 =====

/**
 * 实验室应用列表：后端只返回已启用的应用，未启用的连存在性都不暴露。
 *
 * 返回的条目带 entry_file，前台据此拼 iframe 的 src：
 * `${apiOrigin()}/lab/${slug}/${entry_file}`。
 * slug 精确匹配供应用宿主页反查入口文件，q 模糊搜索供列表页使用。
 */
export async function fetchLabApps(params: LabAppQuery = {}): Promise<LabAppPagination> {
  const qs = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') qs.set(key, String(value));
  });
  const suffix = qs.toString();
  return publicGet<LabAppPagination>(`/lab/apps${suffix ? `?${suffix}` : ''}`);
}

// ===== Comments =====

export async function createComment(postId: string, author: string, content: string, parentId?: string, email?: string): Promise<CommentItem> {
  const payload: CreateCommentBody = { postId, author, content, email, parentId };
  return publicPost<CommentItem>('/comments', payload);
}

export async function fetchLabComments(slug: string): Promise<LabCommentListResult> {
  const qs = new URLSearchParams({ slug });
  return publicGet<LabCommentListResult>(`/lab/comments?${qs}`);
}

export async function createLabComment(slug: string, author: string, content: string): Promise<LabCommentItem> {
  const payload: CreateLabCommentBody = { slug, author, content };
  return publicPost<LabCommentItem>('/lab/comments', payload);
}

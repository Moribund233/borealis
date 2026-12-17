/**
 * 后台 API 调用层。
 *
 * 类型全部来自 types/admin.ts（由 OpenAPI 契约派生），本文件只负责拼请求。
 * 这样契约一变，跑一次 api:generate 就能在编译期暴露不匹配，而不是等到运行时
 * 某个字段读成 undefined。
 */
import { apiGet, apiDelete, apiPost, apiPut, apiRaw, downloadFile, ApiError } from '../utils/apiClient';
import type { components } from '../types/api.generated';
import type {
  AdminDashboardResponse,
  AdminContributionStatus,
  AdminPostDetail,
  AdminPostPagination,
  AdminPostQuery,
  CreatePostRequest,
  UpdatePostRequest,
  BatchAction,
  AdminBatchResult,
  AdminProjectDetail,
  AdminProjectPagination,
  AdminProjectQuery,
  CreateProjectRequest,
  UpdateProjectRequest,
  AdminTagItem,
  AdminTagPagination,
  AdminTagQuery,
  CreateTagRequest,
  UpdateTagRequest,
  AdminCategory,
  AdminCategoryQuery,
  AdminCommentPagination,
  AdminCommentQuery,
  AdminLabCommentPagination,
  AdminLabCommentQuery,
  AdminBackupItem,
  BackupRestoreResult,
  AdminSiteConfig,
  AdminNavigation,
  AdminSystemSettings,
  AdminProfile,
  AdminAssetItem,
  AdminAssetPagination,
  AdminAssetRefs,
  AdminLabAppItem,
  AdminLabAppPagination,
  AdminLabAppQuery,
  UpdateLabAppRequest,
} from '../types/admin';

type S = components['schemas'];

// ===== Dashboard =====

export async function fetchDashboard(): Promise<AdminDashboardResponse> {
  return apiGet<AdminDashboardResponse>('/admin/dashboard');
}

export async function fetchContributionStatus(): Promise<AdminContributionStatus> {
  return apiGet<AdminContributionStatus>('/admin/contribution');
}

export async function refreshContributionCalendar(): Promise<void> {
  await apiPost('/admin/contribution/refresh');
}

// ===== Posts =====

export async function fetchAdminPosts(query: AdminPostQuery = {}): Promise<AdminPostPagination> {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v !== undefined && v !== null && v !== '') params.set(k, String(v));
  }
  const qs = params.toString();
  return apiGet<AdminPostPagination>(`/admin/posts${qs ? '?' + qs : ''}`);
}

export async function fetchAdminPostByID(id: string): Promise<AdminPostDetail> {
  return apiGet<AdminPostDetail>(`/admin/posts/${id}`);
}

export async function createAdminPost(req: CreatePostRequest): Promise<AdminPostDetail> {
  return apiPost<AdminPostDetail>('/admin/posts', req);
}

export async function updateAdminPost(id: string, req: UpdatePostRequest): Promise<AdminPostDetail> {
  return apiPut<AdminPostDetail>(`/admin/posts/${id}`, req);
}

export async function deleteAdminPost(id: string): Promise<void> {
  await apiDelete(`/admin/posts/${id}`);
}

/** 文章状态切换 + 批量操作共用的单条动作端点。 */
export async function publishAdminPost(id: string): Promise<void> {
  await apiPost(`/admin/posts/${id}/publish`);
}

export async function unpublishAdminPost(id: string): Promise<void> {
  await apiPost(`/admin/posts/${id}/unpublish`);
}

export async function featureAdminPost(id: string): Promise<void> {
  await apiPost(`/admin/posts/${id}/feature`);
}

export async function unfeatureAdminPost(id: string): Promise<void> {
  await apiPost(`/admin/posts/${id}/unfeature`);
}

export async function pinAdminPost(id: string): Promise<void> {
  await apiPost(`/admin/posts/${id}/pin`);
}

export async function unpinAdminPost(id: string): Promise<void> {
  await apiPost(`/admin/posts/${id}/unpin`);
}

// 批量操作：逐条执行，不追求原子性；返回汇总与逐条明细供前端展示部分成功。
export async function batchAdminPosts(action: BatchAction, ids: string[]): Promise<AdminBatchResult> {
  return apiPost<AdminBatchResult>('/admin/posts/batch', { action, ids });
}

// ===== Projects =====

export async function fetchAdminProjects(query: AdminProjectQuery = {}): Promise<AdminProjectPagination> {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v !== undefined && v !== null && v !== '') params.set(k, String(v));
  }
  const qs = params.toString();
  return apiGet<AdminProjectPagination>(`/admin/projects${qs ? '?' + qs : ''}`);
}

export async function fetchAdminProjectByID(id: string): Promise<AdminProjectDetail> {
  return apiGet<AdminProjectDetail>(`/admin/projects/${id}`);
}

export async function createAdminProject(req: CreateProjectRequest): Promise<AdminProjectDetail> {
  return apiPost<AdminProjectDetail>('/admin/projects', req);
}

export async function updateAdminProject(id: string, req: UpdateProjectRequest): Promise<AdminProjectDetail> {
  return apiPut<AdminProjectDetail>(`/admin/projects/${id}`, req);
}

export async function deleteAdminProject(id: string): Promise<void> {
  await apiDelete(`/admin/projects/${id}`);
}

export async function featureAdminProject(id: string): Promise<void> {
  await apiPost(`/admin/projects/${id}/feature`);
}

export async function unfeatureAdminProject(id: string): Promise<void> {
  await apiPost(`/admin/projects/${id}/unfeature`);
}

// ===== Comments =====

export async function fetchAdminComments(query: AdminCommentQuery = {}): Promise<AdminCommentPagination> {
  const params = new URLSearchParams();
  // 后端按字符串 "true"/"false" 解析 approved，传 1/0 会被当空值（不过滤）。
  if (query.approved !== undefined) params.set('approved', String(query.approved));
  if (query.search) params.set('search', query.search);
  if (query.page) params.set('page', String(query.page));
  if (query.pageSize) params.set('pageSize', String(query.pageSize));
  const qs = params.toString();
  return apiGet<AdminCommentPagination>(`/admin/comments${qs ? '?' + qs : ''}`);
}

export async function approveAdminComment(id: string): Promise<void> {
  await apiPost(`/admin/comments/${id}/approve`);
}

export async function rejectAdminComment(id: string): Promise<void> {
  await apiPost(`/admin/comments/${id}/reject`);
}

export async function replyAdminComment(id: string, content: string): Promise<void> {
  await apiPost(`/admin/comments/${id}/reply`, { content });
}

export async function deleteAdminComment(id: string): Promise<void> {
  await apiDelete(`/admin/comments/${id}`);
}

export async function fetchAdminLabComments(query: AdminLabCommentQuery = {}): Promise<AdminLabCommentPagination> {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v !== undefined && v !== null && v !== '') params.set(k, String(v));
  }
  const qs = params.toString();
  return apiGet<AdminLabCommentPagination>(`/admin/lab/comments${qs ? '?' + qs : ''}`);
}

export async function deleteAdminLabComment(id: string): Promise<void> {
  await apiDelete(`/admin/lab/comments/${id}`);
}

// ===== Tags =====

export async function fetchAdminTags(query: AdminTagQuery = {}): Promise<AdminTagPagination> {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v !== undefined && v !== null && v !== '') params.set(k, String(v));
  }
  const qs = params.toString();
  return apiGet<AdminTagPagination>(`/admin/tags${qs ? '?' + qs : ''}`);
}

export async function createAdminTag(req: CreateTagRequest): Promise<AdminTagItem> {
  return apiPost<AdminTagItem>('/admin/tags', req);
}

export async function updateAdminTag(id: string, req: UpdateTagRequest): Promise<AdminTagItem> {
  return apiPut<AdminTagItem>(`/admin/tags/${id}`, req);
}

export async function deleteAdminTag(id: string): Promise<void> {
  await apiDelete(`/admin/tags/${id}`);
}

// ===== Categories =====

/**
 * 后台编辑器用的分类列表。
 *
 * 必须走 /admin/categories：公开的 GET /categories 不返回 id，编辑器拿它做
 * option value 会全部变成 undefined，导致文章保存时丢失分类。
 */
export async function fetchAdminCategories(query: AdminCategoryQuery = {}): Promise<AdminCategory[]> {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v !== undefined && v !== null && v !== '') params.set(k, String(v));
  }
  const qs = params.toString();
  const page = await apiGet<{ list?: AdminCategory[] | null }>(`/admin/categories${qs ? '?' + qs : ''}`);
  return page.list ?? [];
}

// ===== Backup =====

export async function fetchAdminBackups(): Promise<AdminBackupItem[]> {
  return apiGet<AdminBackupItem[]>('/admin/backups');
}

export async function createAdminBackup(): Promise<AdminBackupItem> {
  return apiPost<AdminBackupItem>('/admin/backup');
}

export async function deleteAdminBackup(fileName: string): Promise<void> {
  await apiDelete(`/admin/backups/${encodeURIComponent(fileName)}`);
}

export async function restoreAdminBackup(fileName: string): Promise<BackupRestoreResult> {
  return apiPost<BackupRestoreResult>(`/admin/backups/${encodeURIComponent(fileName)}/restore`);
}

/** 备份文件下载：带 Bearer 取回 blob 保存，令牌不进 URL。 */
export async function downloadAdminBackup(fileName: string): Promise<void> {
  await downloadFile(`/admin/backups/${encodeURIComponent(fileName)}`, fileName);
}

/** 导出站点 JSON：同样走带鉴权的 blob 下载。 */
export async function exportAdminJSON(): Promise<void> {
  await downloadFile('/admin/export', `borealis-export-${new Date().toISOString().slice(0, 10)}.json`);
}

// ===== Site Settings =====

/**
 * 读取站点配置。
 *
 * 契约里 author / social / hero 都是可空字段（库里没有对应 key 时后端就返回空），
 * 而编辑页是整体覆盖写，必须持有完整结构，因此这里统一补空。
 */
export async function fetchAdminSiteConfig(): Promise<AdminSiteConfig> {
  const raw = await apiGet<S['DtoAdminSiteConfig']>('/admin/site');
  return {
    ...raw,
    author: raw.author ?? {},
    social: raw.social ?? [],
    hero: raw.hero ?? {},
  };
}

export async function updateAdminSiteConfig(config: AdminSiteConfig): Promise<void> {
  await apiPut('/admin/site', config);
}

// ===== Account =====

export async function fetchAdminProfile(): Promise<AdminProfile> {
  return apiGet<AdminProfile>('/admin/profile');
}

export async function updateAdminProfile(username: string, email: string): Promise<void> {
  await apiPut('/admin/profile', { username, email });
}

export async function changeAdminPassword(oldPassword: string, newPassword: string): Promise<void> {
  await apiPut('/admin/password', { old_password: oldPassword, new_password: newPassword });
}

// ===== Settings =====

export async function fetchSystemSettings(): Promise<AdminSystemSettings> {
  return apiGet<AdminSystemSettings>('/admin/settings');
}

export async function updateSystemSettings(settings: AdminSystemSettings): Promise<void> {
  await apiPut('/admin/settings', settings);
}

// ===== Assets =====

export async function fetchAdminAssets(page: number = 1, page_size: number = 20): Promise<AdminAssetPagination> {
  return apiGet<AdminAssetPagination>(`/admin/assets?page=${page}&page_size=${page_size}`);
}

/** 上传走 multipart，不能套 JSON 信封，因此用 apiRaw 共享鉴权头。 */
export async function uploadAdminAssets(files: File[]): Promise<AdminAssetItem[]> {
  const form = new FormData();
  for (const f of files) form.append('files', f);

  const res = await apiRaw('/admin/upload', { method: 'POST', body: form });
  const json = await res.json().catch(() => null);
  if (!res.ok || !json || json.code !== 0) {
    throw new Error(json?.message || `上传失败 (${res.status})`);
  }
  return json.data;
}

export async function deleteAdminAsset(id: string): Promise<void> {
  await apiDelete(`/admin/assets/${id}`);
}

export async function fetchAdminAssetRefs(id: string): Promise<AdminAssetRefs> {
  return apiGet<AdminAssetRefs>(`/admin/assets/${id}/refs`);
}

export async function updateAdminAssetKind(id: string, kind: 'general' | 'wallpaper'): Promise<void> {
  await apiPut(`/admin/assets/${id}`, { kind });
}

// ===== Navigation =====

export async function fetchAdminNavigation(): Promise<AdminNavigation> {
  return apiGet<AdminNavigation>('/admin/navigation');
}

export async function updateAdminNavigation(nav: AdminNavigation): Promise<void> {
  await apiPut('/admin/navigation', nav);
}

// ===== 实验室 =====

/**
 * 上传一个应用 zip 包（owner）。
 *
 * 走 apiRaw 而不是 apiPost：multipart 请求不能带 Content-Type: application/json，
 * 也不能把 FormData 交给 JSON.stringify。apiRaw 会在 401 时自动续期。
 *
 * 后端默认把新装应用设为「未启用」，因此上传成功后还必须调 updateAdminLabApp
 * 打开 enabled 才会出现在前台。
 */
export async function uploadAdminLabApp(form: {
  file: File;
  slug?: string;
  name: string;
  description?: string;
}): Promise<AdminLabAppItem> {
  const body = new FormData();
  body.append('file', form.file);
  if (form.slug) body.append('slug', form.slug);
  body.append('name', form.name);
  if (form.description) body.append('description', form.description);

  const res = await apiRaw('/admin/lab/apps', { method: 'POST', body });
  if (!res.ok) {
    const err = await res.json().catch(() => null);
    throw new ApiError(err?.message || `上传失败 (${res.status})`, res.status);
  }
  const payload = await res.json();
  if (!payload || payload.code !== 0) {
    throw new ApiError(payload?.message || '上传失败', res.status);
  }
  return payload.data as AdminLabAppItem;
}

export async function fetchAdminLabApps(
  query: AdminLabAppQuery = {},
): Promise<AdminLabAppPagination> {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v !== undefined && v !== null && v !== '') params.set(k, String(v));
  }
  const qs = params.toString();
  return apiGet<AdminLabAppPagination>(`/admin/lab/apps${qs ? '?' + qs : ''}`);
}

export async function updateAdminLabApp(
  id: string,
  req: UpdateLabAppRequest,
): Promise<AdminLabAppItem> {
  return apiPut<AdminLabAppItem>(`/admin/lab/apps/${id}`, req);
}

export async function deleteAdminLabApp(id: string): Promise<void> {
  await apiDelete(`/admin/lab/apps/${id}`);
}

// ===== 侧边栏结构 =====

export interface AdminSidebarItem {
  label: string;
  labelKey: string;
  key: string;
  icon: string;
}

export const ADMIN_SIDEBAR = {
  OVERVIEW: [
    { label: '概览', labelKey: 'admin.section.dashboard', key: 'dashboard', icon: 'LayoutDashboard' },
  ],
  CONTENT: [
    { label: '文章', labelKey: 'admin.section.posts', key: 'posts', icon: 'FileText' },
    { label: '项目', labelKey: 'admin.section.projects', key: 'projects', icon: 'FolderGit' },
    { label: '标签', labelKey: 'admin.section.tags', key: 'tags', icon: 'Tag' },
    { label: '评论', labelKey: 'admin.section.comments', key: 'comments', icon: 'MessageSquare' },
    { label: '资源', labelKey: 'admin.section.assets', key: 'assets', icon: 'Images' },
    { label: '实验室', labelKey: 'admin.section.lab', key: 'lab', icon: 'FlaskConical' },
  ],
  SYSTEM: [
    { label: '账号', labelKey: 'admin.section.account', key: 'account', icon: 'Users' },
    { label: '设置', labelKey: 'admin.section.settings', key: 'settings', icon: 'Settings' },
    { label: '作者', labelKey: 'admin.section.site', key: 'site', icon: 'Globe' },
    { label: '导航', labelKey: 'admin.section.nav', key: 'nav', icon: 'Menu' },
    { label: '备份', labelKey: 'admin.section.backups', key: 'backups', icon: 'RefreshCw' },
  ],
} satisfies Record<string, AdminSidebarItem[]>;

// 页面历史上从 services/adminApi 直接 import 类型，这里统一转出，
// 让调用点的 import 路径保持稳定。
export type { AdminCategory, AdminNavigation, AdminProfile } from '../types/admin';

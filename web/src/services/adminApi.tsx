import { apiGet, apiDelete, apiPost, apiPut } from '../utils/apiClient';

export interface AdminDashboardStats {
  total_posts: number;
  published_posts: number;
  draft_posts: number;
  featured_posts: number;
  total_projects: number;
  featured_projects: number;
  total_tags: number;
  total_categories: number;
  total_views: number;
}

export interface AdminDashboardRecentPost {
  id: string;
  slug: string;
  title: string;
  date: string;
  status: string;
}

export interface AdminDashboardRecentProject {
  id: string;
  slug: string;
  name: string;
  updated: string;
}

export interface AdminDashboardTodo {
  drafts_without_cover: number;
  pending_comments: number;
}

export interface AdminDashboardResponse {
  stats: AdminDashboardStats;
  recent_posts: AdminDashboardRecentPost[];
  recent_projects: AdminDashboardRecentProject[];
  todo: AdminDashboardTodo;
}

export interface AdminActivity {
  time: string;
  message: string;
  tag: 'post' | 'edit' | 'sys';
}

export interface HealthItem {
  name: string;
  status: 'up' | 'warn' | 'down';
  latency: string;
}

export async function fetchDashboard(): Promise<AdminDashboardResponse> {
  return apiGet<AdminDashboardResponse>('/admin/dashboard');
}

// ===== Posts =====

export interface AdminPostTag {
  id: string;
  label: string;
}

export interface AdminPostListItem {
  id: string;
  slug: string;
  num: string;
  title: string;
  excerpt: string;
  date: string;
  read_time: string;
  status: string;
  featured: boolean;
  topped: boolean;
  views: number;
  cover_url: string;
  tags: AdminPostTag[];
  created_at: string;
  updated_at: string;
}

export interface AdminPostPagination {
  list: AdminPostListItem[];
  total: number;
  page: number;
  size: number;
}

export interface AdminPostQuery {
  search?: string;
  status?: string;
  tag?: string;
  date_from?: string;
  date_to?: string;
  sort?: string;
  page?: number;
  page_size?: number;
}

export async function fetchAdminPosts(query: AdminPostQuery = {}): Promise<AdminPostPagination> {
  const params = new URLSearchParams();
  if (query.search) params.set('search', query.search);
  if (query.status) params.set('status', query.status);
  if (query.tag) params.set('tag', query.tag);
  if (query.date_from) params.set('date_from', query.date_from);
  if (query.date_to) params.set('date_to', query.date_to);
  if (query.sort) params.set('sort', query.sort);
  if (query.page) params.set('page', String(query.page));
  if (query.page_size) params.set('page_size', String(query.page_size));
  const qs = params.toString();
  return apiGet<AdminPostPagination>(`/admin/posts${qs ? '?' + qs : ''}`);
}

export async function deleteAdminPost(id: string): Promise<void> {
  await apiDelete(`/admin/posts/${id}`);
}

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

// AdminPostDetail 文章详情（含内容和分类）。
export interface AdminPostDetail extends AdminPostListItem {
  content: string;
  category_id: string;
}

export async function fetchAdminPostByID(id: string): Promise<AdminPostDetail> {
  return apiGet<AdminPostDetail>(`/admin/posts/${id}`);
}

export interface CreatePostRequest {
  title: string;
  slug?: string;
  num?: string;
  excerpt?: string;
  content?: string;
  date?: string;
  read_time?: string;
  status?: string;
  featured?: boolean;
  topped?: boolean;
  cover_url?: string;
  category_id?: string;
  tag_ids?: string[];
}

export async function createAdminPost(req: CreatePostRequest): Promise<AdminPostDetail> {
  return apiPost<AdminPostDetail>('/admin/posts', req);
}

export interface UpdatePostRequest {
  title: string;
  slug?: string;
  num?: string;
  excerpt?: string;
  content?: string;
  date?: string;
  read_time?: string;
  status?: string;
  featured?: boolean;
  topped?: boolean;
  cover_url?: string;
  category_id?: string;
  tag_ids?: string[];
}

export async function updateAdminPost(id: string, req: UpdatePostRequest): Promise<AdminPostDetail> {
  return apiPut<AdminPostDetail>(`/admin/posts/${id}`, req);
}

// 批量操作：逐条执行，不追求原子性；返回汇总与逐条明细供前端展示部分成功。
export type BatchAction = 'publish' | 'unpublish' | 'feature' | 'unfeature' | 'pin' | 'unpin' | 'delete';

export interface AdminBatchItemResult {
  id: string;
  ok: boolean;
  error?: string;
}

export interface AdminBatchResult {
  action: string;
  total: number;
  succeeded: number;
  failed: number;
  results: AdminBatchItemResult[];
}

export async function batchAdminPosts(action: BatchAction, ids: string[]): Promise<AdminBatchResult> {
  return apiPost<AdminBatchResult>('/admin/posts/batch', { action, ids });
}

// ===== Projects =====

export interface AdminProjectLink {
  label: string;
  url: string;
}

export interface AdminProjectListItem {
  id: string;
  name: string;
  slug: string;
  description: string;
  stars: number;
  language: string;
  lang_color: string;
  icon: string;
  icon_gradient: string;
  featured: boolean;
  updated_at: string;
  tags: AdminPostTag[];
  links: AdminProjectLink[];
}

export interface AdminProjectPagination {
  list: AdminProjectListItem[];
  total: number;
  page: number;
  size: number;
}

export interface AdminProjectQuery {
  search?: string;
  featured?: string;
  sort?: string;
  page?: number;
  page_size?: number;
}

export async function fetchAdminProjects(query: AdminProjectQuery = {}): Promise<AdminProjectPagination> {
  const params = new URLSearchParams();
  if (query.search) params.set('search', query.search);
  if (query.featured) params.set('featured', query.featured);
  if (query.sort) params.set('sort', query.sort);
  if (query.page) params.set('page', String(query.page));
  if (query.page_size) params.set('page_size', String(query.page_size));
  const qs = params.toString();
  return apiGet<AdminProjectPagination>(`/admin/projects${qs ? '?' + qs : ''}`);
}

export async function deleteAdminProject(id: string): Promise<void> {
  await apiDelete(`/admin/projects/${id}`);
}

export interface AdminProjectDetail extends AdminProjectListItem {
  category_id: string;
}

export async function fetchAdminProjectByID(id: string): Promise<AdminProjectDetail> {
  return apiGet<AdminProjectDetail>(`/admin/projects/${id}`);
}

export interface CreateProjectRequest {
  name: string;
  slug?: string;
  description?: string;
  stars?: number;
  language?: string;
  lang_color?: string;
  icon?: string;
  icon_gradient?: string;
  featured?: boolean;
  links?: AdminProjectLink[];
  category_id?: string;
  tag_ids?: string[];
}

export async function createAdminProject(req: CreateProjectRequest): Promise<AdminProjectDetail> {
  return apiPost<AdminProjectDetail>('/admin/projects', req);
}

export interface UpdateProjectRequest {
  name: string;
  slug?: string;
  description?: string;
  stars?: number;
  language?: string;
  lang_color?: string;
  icon?: string;
  icon_gradient?: string;
  featured?: boolean;
  links?: AdminProjectLink[];
  category_id?: string;
  tag_ids?: string[];
}

export async function updateAdminProject(id: string, req: UpdateProjectRequest): Promise<AdminProjectDetail> {
  return apiPut<AdminProjectDetail>(`/admin/projects/${id}`, req);
}

export async function featureAdminProject(id: string): Promise<void> {
  await apiPost(`/admin/projects/${id}/feature`);
}

export async function unfeatureAdminProject(id: string): Promise<void> {
  await apiPost(`/admin/projects/${id}/unfeature`);
}

// ===== Comments =====

// 注意：后端 AdminCommentItem 的 JSON 字段是 camelCase（与其它 admin DTO 的
// snake_case 不一致），这里必须按契约声明，否则整页字段都会读成 undefined。
export interface AdminCommentItem {
  id: string;
  postId: string;
  postTitle?: string;
  author: string;
  email: string;
  content: string;
  isApproved: boolean;
  createdAt: string;
}

export interface AdminCommentPagination {
  list: AdminCommentItem[];
  total: number;
  page: number;
  size: number;
}

export interface AdminCommentQuery {
  approved?: boolean;
  search?: string;
  page?: number;
  pageSize?: number;
}

export async function fetchAdminComments(query: AdminCommentQuery = {}): Promise<AdminCommentPagination> {
  const params = new URLSearchParams();
  // 后端按字符串 "true"/"false" 解析 approved，传 1/0 会被当空值（不过滤）。
  if (query.approved !== undefined) params.set('approved', query.approved ? 'true' : 'false');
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

export async function deleteAdminComment(id: string): Promise<void> {
  await apiDelete(`/admin/comments/${id}`);
}

// ===== Tags =====

export interface AdminTagItem {
  id: string;
  label: string;
  class_name: string;
  color: string;
}

export interface AdminTagPagination {
  list: AdminTagItem[];
  total: number;
  page: number;
  size: number;
}

export interface AdminTagQuery {
  search?: string;
  page?: number;
  page_size?: number;
}

export async function fetchAdminTags(query: AdminTagQuery = {}): Promise<AdminTagPagination> {
  const params = new URLSearchParams();
  if (query.search) params.set('search', query.search);
  if (query.page) params.set('page', String(query.page));
  if (query.page_size) params.set('page_size', String(query.page_size));
  const qs = params.toString();
  return apiGet<AdminTagPagination>(`/admin/tags${qs ? '?' + qs : ''}`);
}

export interface CreateTagRequest {
  label: string;
  class_name?: string;
  color?: string;
}

export async function createAdminTag(req: CreateTagRequest): Promise<AdminTagItem> {
  return apiPost<AdminTagItem>('/admin/tags', req);
}

export interface UpdateTagRequest {
  label?: string;
  class_name?: string;
  color?: string;
}

export async function updateAdminTag(id: string, req: UpdateTagRequest): Promise<AdminTagItem> {
  return apiPut<AdminTagItem>(`/admin/tags/${id}`, req);
}

export async function deleteAdminTag(id: string): Promise<void> {
  await apiDelete(`/admin/tags/${id}`);
}

// ===== Backup =====

export interface AdminBackupItem {
  fileName: string;
  fileSize: number;
  createdAt: string;
}

export async function fetchAdminBackups(): Promise<AdminBackupItem[]> {
  return apiGet<AdminBackupItem[]>('/admin/backups');
}

export async function createAdminBackup(): Promise<AdminBackupItem> {
  return apiPost<AdminBackupItem>('/admin/backup');
}

export async function deleteAdminBackup(fileName: string): Promise<void> {
  await apiDelete(`/admin/backups/${fileName}`);
}

export interface BackupRestoreResult {
  restoredFrom: string;
  safetyBackup: string;
  restoredTables: string[];
}

export async function restoreAdminBackup(fileName: string): Promise<BackupRestoreResult> {
  return apiPost<BackupRestoreResult>(`/admin/backups/${encodeURIComponent(fileName)}/restore`);
}

export async function exportAdminJSON(): Promise<void> {
  const token = sessionStorage.getItem('borealis_admin_token');
  const base = process.env.REACT_APP_API_BASE_URL || 'http://localhost:3992/api';
  window.open(`${base}/admin/export?token=${token}`, '_blank');
}

// ===== Site Settings =====

export interface AdminSiteConfig {
  title: string;
  description: string;
  version: string;
  path: {
    user: string;
    host: string;
    dir: string;
  };
  author: {
    name: string;
    handle: string;
    role: string;
    bio: string;
    location: string;
    email: string;
    reading: string;
    listening: string;
    status: string;
    avatar: string;
  };
  stats: {
    posts: string;
    reads: string;
    projects: string;
    stars: string;
  };
  social: { label: string; url: string }[];
}

export async function fetchAdminSiteConfig(): Promise<AdminSiteConfig> {
  return apiGet<AdminSiteConfig>('/admin/site');
}

export async function updateAdminSiteConfig(config: AdminSiteConfig): Promise<void> {
  await apiPut('/admin/site', config);
}

// ===== Account =====

export interface AdminProfile {
  admin_id: string;
  username: string;
  email: string;
  role: string;
}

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

export interface AdminSEOSettings {
  title: string;
  description: string;
  keywords: string;
}

export interface AdminSystemSettings {
  seo: AdminSEOSettings;
  rss: boolean;
  comments: boolean;
  backup: boolean;
}

export async function fetchSystemSettings(): Promise<AdminSystemSettings> {
  return apiGet<AdminSystemSettings>('/admin/settings');
}

export async function updateSystemSettings(settings: AdminSystemSettings): Promise<void> {
  await apiPut('/admin/settings', settings);
}

// ===== Categories =====

export interface AdminCategory {
  id: string;
  label: string;
  color: string;
  count: number;
  is_new: boolean;
}

export async function fetchCategories(): Promise<AdminCategory[]> {
  return apiGet<AdminCategory[]>('/categories');
}

// ===== Contribution Calendar =====

export interface AdminContributionStatus {
  username: string;
  total: number;
  cachedAt: string;
  nextRefresh: string;
  autoRefresh: boolean;
}

export async function fetchContributionStatus(): Promise<AdminContributionStatus> {
  return apiGet<AdminContributionStatus>('/admin/contribution');
}

export async function refreshContributionCalendar(): Promise<void> {
  await apiPost<null>('/admin/contribution/refresh');
}

// ===== Assets =====

export interface AdminAssetItem {
  id: string;
  file_name: string;
  file_key: string;
  url: string;
  mime_type: string;
  size: number;
  uploaded_by: string;
  created_at: string;
  kind: 'general' | 'wallpaper' | string;
}

export interface AdminAssetPagination {
  list: AdminAssetItem[];
  total: number;
  page: number;
  size: number;
}

export async function fetchAdminAssets(page: number = 1, page_size: number = 20): Promise<AdminAssetPagination> {
  return apiGet<AdminAssetPagination>(`/admin/assets?page=${page}&page_size=${page_size}`);
}

export async function uploadAdminAssets(files: File[]): Promise<AdminAssetItem[]> {
  const token = sessionStorage.getItem('borealis_admin_token');
  const base = process.env.REACT_APP_API_BASE_URL || 'http://localhost:3992/api';
  const form = new FormData();
  for (const f of files) form.append('files', f);
  const res = await fetch(`${base}/admin/upload`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}` },
    body: form,
  });
  const json = await res.json();
  if (json.code !== 0) throw new Error(json.message || 'Upload failed');
  return json.data;
}

export async function deleteAdminAsset(id: string): Promise<void> {
  await apiDelete(`/admin/assets/${id}`);
}

export interface AdminAssetRef {
  kind: 'post' | 'project' | 'site' | string;
  id: string;
  title: string;
}

export interface AdminAssetRefs {
  asset_id: string;
  url: string;
  total: number;
  list: AdminAssetRef[];
}

export async function fetchAdminAssetRefs(id: string): Promise<AdminAssetRefs> {
  return apiGet<AdminAssetRefs>(`/admin/assets/${id}/refs`);
}

export async function updateAdminAssetKind(id: string, kind: 'general' | 'wallpaper'): Promise<void> {
  await apiPut(`/admin/assets/${id}`, { kind });
}

// ===== Navigation =====

export interface AdminNavItem {
  label: string;
  path: string;
  badge?: string;
}

export interface AdminNavigation {
  explorer: AdminNavItem[];
  links: AdminNavItem[];
}

export async function fetchAdminNavigation(): Promise<AdminNavigation> {
  return apiGet<AdminNavigation>('/admin/navigation');
}

export async function updateAdminNavigation(nav: AdminNavigation): Promise<void> {
  await apiPut('/admin/navigation', nav);
}

export const ADMIN_SIDEBAR = {
  DASHBOARD: [
    { label: '概览', labelKey: 'admin.section.dashboard', key: 'dashboard', icon: 'LayoutDashboard' },
    { label: '文章', labelKey: 'admin.section.posts', key: 'posts', icon: 'FileText' },
    { label: '项目', labelKey: 'admin.section.projects', key: 'projects', icon: 'FolderGit' },
    { label: '标签', labelKey: 'admin.section.tags', key: 'tags', icon: 'Tag' },
    { label: '评论', labelKey: 'admin.section.comments', key: 'comments', icon: 'MessageSquare' },
  ],
  SYSTEM: [
    { label: '账号', labelKey: 'admin.section.account', key: 'account', icon: 'Users' },
    { label: '设置', labelKey: 'admin.section.settings', key: 'settings', icon: 'Settings' },
    { label: '作者', labelKey: 'admin.section.site', key: 'site', icon: 'Globe' },
    { label: '导航', labelKey: 'admin.section.nav', key: 'nav', icon: 'Menu' },
    { label: '资源', labelKey: 'admin.section.assets', key: 'assets', icon: 'Images' },
    { label: '备份', labelKey: 'admin.section.backups', key: 'backups', icon: 'RefreshCw' },
  ],
} satisfies Record<string, { label: string; labelKey: string; key: string; icon: string }[]>;

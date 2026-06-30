import { apiGet } from '../utils/apiClient';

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

export const ADMIN_SIDEBAR = {
  DASHBOARD: [
    { label: '仪表盘', key: 'dashboard', icon: 'LayoutDashboard' },
    { label: '文章', key: 'posts', icon: 'FileText' },
    { label: '项目', key: 'projects', icon: 'FolderGit' },
    { label: '分类', key: 'categories', icon: 'Tag' },
    { label: '评论', key: 'comments', icon: 'MessageSquare' },
  ],
  SYSTEM: [
    { label: '用户', key: 'users', icon: 'Users' },
    { label: '设置', key: 'settings', icon: 'Settings' },
    { label: '统计', key: 'analytics', icon: 'BarChart3' },
    { label: '日志', key: 'logs', icon: 'ClipboardList' },
  ],
  TOOLS: [
    { label: '数据库', key: 'database', icon: 'Database' },
    { label: '缓存', key: 'cache', icon: 'RefreshCw' },
    { label: 'Webhook', key: 'webhook', icon: 'Cable' },
  ],
};

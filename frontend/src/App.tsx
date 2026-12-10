import { lazy, Suspense } from 'react';
import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ShellLayout from './layouts/ShellLayout';
import AdminLayout from './layouts/AdminLayout';
import AdminGuard from './components/auth/AdminGuard';
import ErrorBoundary from './components/errors/ErrorBoundary';
import NotFound from './pages/NotFound';

/**
 * 路由级代码分割。
 *
 * 公开页面保持同步加载（首屏路径最短）；后台页面与依赖 MDEditor 的编辑器全部
 * 懒加载，避免把所有访客都拖进一个大 chunk——编辑器加上 MDEditor 体积可观，
 * 而只有登录后的管理员才会用到。
 */
const Home = lazy(() => import('./pages/Home'));
const About = lazy(() => import('./pages/About'));
const Article = lazy(() => import('./pages/Article'));
const Archive = lazy(() => import('./pages/Archive'));
const Projects = lazy(() => import('./pages/Projects'));
const Posts = lazy(() => import('./pages/Posts'));
const Lab = lazy(() => import('./pages/Lab'));
const LabApp = lazy(() => import('./pages/LabApp'));

const AdminDashboard = lazy(() => import('./pages/admin/Dashboard'));
const AdminPostList = lazy(() => import('./pages/admin/PostList'));
const AdminPostEditor = lazy(() => import('./pages/admin/PostEditor'));
const AdminProjectList = lazy(() => import('./pages/admin/ProjectList'));
const AdminProjectEditor = lazy(() => import('./pages/admin/ProjectEditor'));
const AdminCommentList = lazy(() => import('./pages/admin/CommentList'));
const AdminTagList = lazy(() => import('./pages/admin/TagList'));
const AdminBackupList = lazy(() => import('./pages/admin/BackupList'));
const AdminAccount = lazy(() => import('./pages/admin/Account'));
const AdminSettings = lazy(() => import('./pages/admin/Settings'));
const AdminAssetManager = lazy(() => import('./pages/admin/AssetManager'));
const AdminSiteEditor = lazy(() => import('./pages/admin/SiteEditor'));
const AdminNavEditor = lazy(() => import('./pages/admin/NavEditor'));
const AdminLabAdmin = lazy(() => import('./pages/admin/LabAdmin'));

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1000 * 60 * 5,
      retry: 1,
    },
  },
});

/** 懒加载路由的过渡态：与站点终端风格一致的轻量占位。 */
function RouteFallback() {
  return (
    <div className="flex items-center justify-center py-16 font-mono text-xs text-text-dim">
      <span className="text-purple">{'//'}</span>
      <span className="ml-2">loading</span>
      <span className="ml-1 animate-blink">_</span>
    </div>
  );
}

/**
 * 页面级错误边界 + 懒加载包裹。
 *
 * 放在 layout 的 outlet 内容层，这样某个页面渲染崩掉时外壳（导航、状态栏）仍然
 * 可用，管理员能直接切到别的页面，而不是整站白屏。
 */
function Page({ children }: { children: React.ReactNode }) {
  return (
    <ErrorBoundary>
      <Suspense fallback={<RouteFallback />}>{children}</Suspense>
    </ErrorBoundary>
  );
}

function App() {
  return (
    <ErrorBoundary title="APP ERROR" hint="应用启动时发生异常，请重试或刷新页面。">
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <Routes>
            <Route element={<ShellLayout />}>
              <Route index element={<Page><Home /></Page>} />
              <Route path="about" element={<Page><About /></Page>} />
              <Route path="article/:slug" element={<Page><Article /></Page>} />
              <Route path="archive" element={<Page><Archive /></Page>} />
              <Route path="projects" element={<Page><Projects /></Page>} />
              <Route path="posts" element={<Page><Posts /></Page>} />
              {/* 实验室：/lab 是应用列表，/lab/:slug 是单个应用的 iframe 宿主。 */}
              <Route path="lab" element={<Page><Lab /></Page>} />
              <Route path="lab/:slug" element={<Page><LabApp /></Page>} />
            </Route>
            <Route
              path="admin"
              element={
                <AdminGuard>
                  <AdminLayout />
                </AdminGuard>
              }
            >
              <Route index element={<Page><AdminDashboard /></Page>} />
              <Route path="posts" element={<Page><AdminPostList /></Page>} />
              <Route path="posts/new" element={<Page><AdminPostEditor /></Page>} />
              <Route path="posts/edit/:id" element={<Page><AdminPostEditor /></Page>} />
              <Route path="projects" element={<Page><AdminProjectList /></Page>} />
              <Route path="projects/new" element={<Page><AdminProjectEditor /></Page>} />
              <Route path="projects/edit/:id" element={<Page><AdminProjectEditor /></Page>} />
              <Route path="comments" element={<Page><AdminCommentList /></Page>} />
              <Route path="tags" element={<Page><AdminTagList /></Page>} />
              <Route path="backups" element={<Page><AdminBackupList /></Page>} />
              <Route path="account" element={<Page><AdminAccount /></Page>} />
              <Route path="settings" element={<Page><AdminSettings /></Page>} />
              <Route path="assets" element={<Page><AdminAssetManager /></Page>} />
              <Route path="site" element={<Page><AdminSiteEditor /></Page>} />
              <Route path="nav" element={<Page><AdminNavEditor /></Page>} />
              <Route path="lab" element={<Page><AdminLabAdmin /></Page>} />
            </Route>
            {/* 兜底 404：没有这条时未知路径什么都不渲染，只剩一片背景色。 */}
            <Route path="*" element={<NotFound />} />
          </Routes>
        </BrowserRouter>
      </QueryClientProvider>
    </ErrorBoundary>
  );
}

export default App;

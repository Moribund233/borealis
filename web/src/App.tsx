import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ShellLayout from './layouts/ShellLayout';
import AdminLayout from './layouts/AdminLayout';
import Home from './pages/Home';
import About from './pages/About';
import Article from './pages/Article';
import Archive from './pages/Archive';
import Projects from './pages/Projects';
import AdminGuard from './components/auth/AdminGuard';
import AdminDashboard from './pages/admin/Dashboard';
import AdminPostList from './pages/admin/PostList';
import AdminProjectList from './pages/admin/ProjectList';
import AdminCommentList from './pages/admin/CommentList';
import AdminTagList from './pages/admin/TagList';
import AdminBackupList from './pages/admin/BackupList';
import AdminAccount from './pages/admin/Account';
import AdminSettings from './pages/admin/Settings';
import AdminPostEditor from './pages/admin/PostEditor';
import AdminProjectEditor from './pages/admin/ProjectEditor';
import AdminAssetManager from './pages/admin/AssetManager';
import AdminSiteEditor from './pages/admin/SiteEditor';
import AdminNavEditor from './pages/admin/NavEditor';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1000 * 60 * 5,
      retry: 1,
    },
  },
});

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <Routes>
          <Route element={<ShellLayout />}>
            <Route index element={<Home />} />
            <Route path="about" element={<About />} />
            <Route path="article/:slug" element={<Article />} />
            <Route path="archive" element={<Archive />} />
            <Route path="projects" element={<Projects />} />
          </Route>
          <Route
            path="admin"
            element={
              <AdminGuard>
                <AdminLayout />
              </AdminGuard>
            }
          >
            <Route index element={<AdminDashboard />} />
            <Route path="posts" element={<AdminPostList />} />
            <Route path="posts/new" element={<AdminPostEditor />} />
            <Route path="posts/edit/:id" element={<AdminPostEditor />} />
            <Route path="projects" element={<AdminProjectList />} />
            <Route path="projects/new" element={<AdminProjectEditor />} />
            <Route path="projects/edit/:id" element={<AdminProjectEditor />} />
            <Route path="comments" element={<AdminCommentList />} />
            <Route path="tags" element={<AdminTagList />} />
            <Route path="backups" element={<AdminBackupList />} />
            <Route path="account" element={<AdminAccount />} />
            <Route path="settings" element={<AdminSettings />} />
            <Route path="assets" element={<AdminAssetManager />} />
            <Route path="site" element={<AdminSiteEditor />} />
            <Route path="nav" element={<AdminNavEditor />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </QueryClientProvider>
  );
}

export default App;

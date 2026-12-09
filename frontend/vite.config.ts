import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// 开发期把 /api、/uploads 与 /rss.xml 代理到后端，避免本地跨域；
// 生产由 openresty 同源反代，前端只发根相对路径请求。
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      '/api': { target: 'http://localhost:8080', changeOrigin: true },
      '/uploads': { target: 'http://localhost:8080', changeOrigin: true },
      // RSS 由后端生成，不是 SPA 路由；整页请求直接代理到后端。
      '/rss.xml': { target: 'http://localhost:8080', changeOrigin: true },
    },
  },
  build: {
    outDir: 'dist',
    sourcemap: false,
  },
});

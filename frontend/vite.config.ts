import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// 开发期把 /api、/uploads、/labapp 与 /rss.xml 代理到后端，避免本地跨域；
// 生产由 openresty 同源反代，前端只发根相对路径请求。
export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      // ws: true 是必须的：实验室中继走 /api/lab/relay，是一个 WebSocket 升级请求。
      // 不开这个选项时 Vite 只做普通 HTTP 转发，握手会被挂住——表现是聊天室
      // 永远停在 "connecting…"，控制台里还没有报错。
      '/api': { target: 'http://localhost:8080', changeOrigin: true, ws: true },
      '/uploads': { target: 'http://localhost:8080', changeOrigin: true },
      // RSS 由后端生成，不是 SPA 路由；整页请求直接代理到后端。
      '/rss.xml': { target: 'http://localhost:8080', changeOrigin: true },
      // 实验室应用的静态产物。注意不是 /lab：/lab 是前端路由（列表与宿主页），
      // 与产物分开，前端与网关的规则才不会有歧义。
      '/labapp': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: 'dist',
    sourcemap: false,
  },
});

import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: {
    // 只跑纯逻辑测试（工具函数、契约映射）；组件渲染不在本轮范围内。
    environment: 'node',
    include: ['src/**/*.{test,spec}.{ts,tsx}'],
  },
});

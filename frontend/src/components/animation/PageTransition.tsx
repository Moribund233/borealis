import { motion } from 'framer-motion';
import { useLocation } from 'react-router-dom';

/**
 * 页面切换动画，同时承担"内容底板"职责。
 *
 * 这一层是每个路由页面唯一的统一挂载点，把 content-surface 放这里，
 * 所有页面（首页 hero、精选文章、文章正文、归档、关于…）都能一次覆盖，
 * 不用逐页去补背景。透明度由 --surface-2-a 控制，跟随外观面板滑块。
 *
 * 例外：实验室应用页（/lab/<slug>）不加底板。
 * 应用自己就是视觉主体，它想做的是「浮在壁纸上」；再垫一层内容底板，
 * 壁纸就被压在两级半透明之下（终端窗格 39% + 底板 43%，合成约 65%），
 * 深色主题下几乎完全看不出来——实测过，那不是透明度没生效，
 * 而是被正确绘制却看不见。
 */
export default function PageTransition({ children }: { children: React.ReactNode }) {
  const location = useLocation();

  // /lab/<slug> 但**不是** /lab 本身：列表页仍然需要底板来保证卡片可读。
  const isLabApp = /^\/lab\/[^/]+$/.test(location.pathname);

  return (
    <motion.div
      key={location.pathname}
      initial={{ opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -10 }}
      transition={{ duration: 0.25, ease: 'easeOut' }}
      className={
        isLabApp
          // 保留与站点其它页面一致的外层容器（边框/圆角/留白），
          // 但不加 content-surface 底板：那会把壁纸压暗到看不见。
          // flex-1 + min-h-0：在 main 的 flex 列里拿到确定高度，
          // 页面根节点就能把高度链一路传下去的视口（见 LabApp）。
          ? 'flex-1 min-h-0 h-full flex flex-col rounded-lg border border-border p-3'
          : 'content-surface rounded-lg border border-border p-4 sm:p-5 min-h-full'
      }
    >
      {children}
    </motion.div>
  );
}

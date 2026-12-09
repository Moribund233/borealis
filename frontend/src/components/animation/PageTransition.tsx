import { motion } from 'framer-motion';
import { useLocation } from 'react-router-dom';

/**
 * 页面切换动画，同时承担"内容底板"职责。
 *
 * 这一层是每个路由页面唯一的统一挂载点，把 content-surface 放这里，
 * 所有页面（首页 hero、精选文章、文章正文、归档、关于…）都能一次覆盖，
 * 不用逐页去补背景。透明度由 --surface-2-a 控制，跟随外观面板滑块。
 */
export default function PageTransition({ children }: { children: React.ReactNode }) {
  const location = useLocation();

  return (
    <motion.div
      key={location.pathname}
      initial={{ opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -10 }}
      transition={{ duration: 0.25, ease: 'easeOut' }}
      className="content-surface rounded-lg border border-border p-4 sm:p-5"
    >
      {children}
    </motion.div>
  );
}

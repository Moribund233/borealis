import { useEffect, useState } from 'react';
import { Outlet, useLocation, useNavigate } from 'react-router-dom';
import { AnimatePresence } from 'framer-motion';
import Titlebar from './Titlebar';
import Sidebar from './Sidebar';
import Statusbar from './Statusbar';
import RightPanel from './RightPanel';
import BootScreen from '../components/animation/BootScreen';
import GlowEffect from '../components/animation/GlowEffect';
import PageTransition from '../components/animation/PageTransition';
import TerminalModal from '../components/terminal/TerminalModal';
import AppearanceLayer from '../appearance/AppearanceLayer';
import { SESSION_EXPIRED_EVENT } from '../utils/apiClient';

export default function ShellLayout() {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [panelOpen, setPanelOpen] = useState(false);
  const [terminalOpen, setTerminalOpen] = useState(false);
  const location = useLocation();
  const navigate = useNavigate();

  /*
   * 会话过期时把用户带回登录流程，而不是静默留在首页。
   *
   * 两个入口：apiClient 在 401 且续期失败后跳 /?expired=1（整页跳转），
   * 或者本来就在首页时派发 SESSION_EXPIRED_EVENT（免刷新）。两者都打开终端
   * 登录，用户能立刻看到"需要重新登录"。
   */
  useEffect(() => {
    const openLogin = () => setTerminalOpen(true);

    const params = new URLSearchParams(location.search);
    if (params.get('expired') === '1') {
      setTerminalOpen(true);
      // 清掉标记，避免刷新页面时反复弹窗
      navigate(location.pathname, { replace: true });
    }

    window.addEventListener(SESSION_EXPIRED_EVENT, openLogin);
    return () => window.removeEventListener(SESSION_EXPIRED_EVENT, openLogin);
  }, [location.search, location.pathname, navigate]);

  return (
    <>
      <BootScreen />
      <GlowEffect />
      <TerminalModal isOpen={terminalOpen} onClose={() => setTerminalOpen(false)} />

      <AppearanceLayer />

      <div className="relative z-10 grid grid-cols-1 grid-rows-[36px_1fr_28px] h-screen w-full max-w-full overflow-hidden">
        <Titlebar
          onMenuClick={() => setSidebarOpen(true)}
          onPanelClick={() => setPanelOpen(true)}
        />

        <div className="grid grid-cols-1 md:grid-cols-[240px_1fr] xl:grid-cols-[240px_1fr_300px] overflow-hidden w-full min-w-0 terminal-pane">
          <Sidebar isOpen={sidebarOpen} onClose={() => setSidebarOpen(false)} />

          {/* 实验室应用页需要确定高度才能做出「固定容器 + 内部滚动」，
              因此对它启用 flex 布局：h-full 才有可解析的父高度。
              其它页面维持原来的滚动容器语义。 */}
          <main className={
            /^\/lab\/[^/]+$/.test(location.pathname)
              ? 'overflow-hidden relative p-2 sm:p-2 md:p-3 min-w-0 flex flex-col'
              : 'overflow-y-auto overflow-x-hidden relative p-2 sm:p-2 md:p-3 min-w-0'
          }>
            <AnimatePresence mode="wait">
              <PageTransition key={location.pathname}>
                <Outlet />
              </PageTransition>
            </AnimatePresence>
          </main>

          <RightPanel
            isOpen={panelOpen}
            onClose={() => setPanelOpen(false)}
            onOpenTerminal={() => setTerminalOpen(true)}
          />
        </div>

        <Statusbar />
      </div>
    </>
  );
}

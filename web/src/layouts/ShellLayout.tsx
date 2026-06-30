import { useState } from 'react';
import { Outlet, useLocation } from 'react-router-dom';
import { AnimatePresence } from 'framer-motion';
import Titlebar from './Titlebar';
import Sidebar from './Sidebar';
import Statusbar from './Statusbar';
import RightPanel from './RightPanel';
import BootScreen from '../components/animation/BootScreen';
import GlowEffect from '../components/animation/GlowEffect';
import PageTransition from '../components/animation/PageTransition';
import TerminalModal from '../components/terminal/TerminalModal';

export default function ShellLayout() {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [panelOpen, setPanelOpen] = useState(false);
  const [terminalOpen, setTerminalOpen] = useState(false);
  const location = useLocation();

  return (
    <>
      <BootScreen />
      <GlowEffect />
      <TerminalModal isOpen={terminalOpen} onClose={() => setTerminalOpen(false)} />

      <div
        className="fixed inset-0 pointer-events-none z-0"
        style={{
          backgroundImage: `
            linear-gradient(rgba(0,212,255,0.03) 1px, transparent 1px),
            linear-gradient(90deg, rgba(0,212,255,0.03) 1px, transparent 1px)
          `,
          backgroundSize: '40px 40px',
        }}
      />
      <div
        className="fixed inset-0 pointer-events-none z-0"
        style={{
          background: `
            radial-gradient(ellipse at 20% 0%, rgba(185,103,255,0.08), transparent 50%),
            radial-gradient(ellipse at 80% 100%, rgba(0,212,255,0.08), transparent 50%)
          `,
        }}
      />

      <div className="relative z-10 grid grid-rows-[36px_1fr_28px] h-screen w-full max-w-full overflow-hidden">
        <Titlebar
          onMenuClick={() => setSidebarOpen(true)}
          onPanelClick={() => setPanelOpen(true)}
        />

        <div className="grid grid-cols-1 md:grid-cols-[240px_1fr] xl:grid-cols-[240px_1fr_300px] overflow-hidden w-full min-w-0">
          <Sidebar isOpen={sidebarOpen} onClose={() => setSidebarOpen(false)} />

          <main className="overflow-y-auto overflow-x-hidden relative p-4 md:p-5 sm:p-3 min-w-0">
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

import { useNavigate } from 'react-router-dom';
import { motion } from 'framer-motion';
import { LogOut, LayoutDashboard, FileText, FolderGit, Settings, Users } from 'lucide-react';
import { useI18n } from '../i18n/LocaleProvider';
import type { MessageKey } from '../i18n/locales';

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

const MENU: { labelKey: MessageKey; icon: React.ReactNode; color: string }[] = [
  { labelKey: 'admin.nav.dashboard', icon: <LayoutDashboard className="w-4 h-4" />, color: 'text-cyan' },
  { labelKey: 'admin.nav.posts', icon: <FileText className="w-4 h-4" />, color: 'text-purple' },
  { labelKey: 'admin.nav.projects', icon: <FolderGit className="w-4 h-4" />, color: 'text-green' },
  { labelKey: 'admin.nav.users', icon: <Users className="w-4 h-4" />, color: 'text-yellow' },
  { labelKey: 'admin.nav.settings', icon: <Settings className="w-4 h-4" />, color: 'text-pink' },
];

export default function Admin() {
  const { t } = useI18n();
  const navigate = useNavigate();

  const handleLogout = () => {
    sessionStorage.removeItem('borealis_admin_auth');
    sessionStorage.removeItem('borealis_admin_auth_at');
    navigate('/');
  };

  return (
    <div className="min-h-screen bg-surface text-text font-sans">
      <header className="h-14 border-b border-border bg-surface-2 px-5 flex items-center justify-between">
        <div className="flex items-center gap-2">
          <span className="w-2.5 h-2.5 rounded-full bg-green" />
          <span className="font-mono text-sm text-text">borealis-admin</span>
          <span className="text-[10px] text-text-dim ml-2 px-1.5 py-0.5 border border-border rounded">v2.4.1</span>
        </div>
        <button
          onClick={handleLogout}
          className="flex items-center gap-1.5 text-xs text-text-dim hover:text-red transition-colors"
        >
          <LogOut className="w-3.5 h-3.5" />
          {t('admin.logoutPanel')}
        </button>
      </header>

      <main className="p-6 max-w-6xl mx-auto">
        <motion.div variants={fadeUp} initial="initial" animate="animate">
          <h1 className="text-2xl font-bold font-mono mb-1">{t('admin.adminPanel')}</h1>
          <p className="text-sm text-text-dim mb-6">{t('admin.welcome')}</p>
        </motion.div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {MENU.map((item, idx) => (
            <motion.div
              key={item.labelKey}
              variants={fadeUp}
              initial="initial"
              animate="animate"
              transition={{ delay: idx * 0.05 }}
              className="bg-surface-2 border border-border rounded-lg p-5 hover:border-cyan/30 transition-colors group cursor-pointer"
            >
              <div className={`mb-3 ${item.color}`}>{item.icon}</div>
              <div className="font-semibold text-text mb-1 group-hover:text-cyan transition-colors">
                {t(item.labelKey)}
              </div>
              <div className="text-xs text-text-dim">{t('admin.comingSoon')}</div>
            </motion.div>
          ))}
        </div>

        <motion.div
          variants={fadeUp}
          initial="initial"
          animate="animate"
          transition={{ delay: 0.3 }}
          className="mt-6 p-4 bg-surface-2 border border-border rounded-lg text-xs text-text-dim font-mono"
        >
          <div>{'>'} {t('admin.sessionNote1')}</div>
          <div>{'>'} {t('admin.sessionNote2')}</div>
          <div>{'>'} {t('admin.sessionNote3')}</div>
        </motion.div>
      </main>
    </div>
  );
}

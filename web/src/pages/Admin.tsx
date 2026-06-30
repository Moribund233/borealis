import { useNavigate } from 'react-router-dom';
import { motion } from 'framer-motion';
import { LogOut, LayoutDashboard, FileText, FolderGit, Settings, Users } from 'lucide-react';

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

const MENU = [
  { label: '仪表盘', icon: <LayoutDashboard className="w-4 h-4" />, color: 'text-cyan' },
  { label: '文章管理', icon: <FileText className="w-4 h-4" />, color: 'text-purple' },
  { label: '项目管理', icon: <FolderGit className="w-4 h-4" />, color: 'text-green' },
  { label: '用户管理', icon: <Users className="w-4 h-4" />, color: 'text-yellow' },
  { label: '系统设置', icon: <Settings className="w-4 h-4" />, color: 'text-pink' },
];

export default function Admin() {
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
          退出后台
        </button>
      </header>

      <main className="p-6 max-w-6xl mx-auto">
        <motion.div variants={fadeUp} initial="initial" animate="animate">
          <h1 className="text-2xl font-bold font-mono mb-1">站长后台</h1>
          <p className="text-sm text-text-dim mb-6">欢迎回来，Nexus。以下是目前可用的管理模块入口。</p>
        </motion.div>

        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {MENU.map((item, idx) => (
            <motion.div
              key={item.label}
              variants={fadeUp}
              initial="initial"
              animate="animate"
              transition={{ delay: idx * 0.05 }}
              className="bg-surface-2 border border-border rounded-lg p-5 hover:border-cyan/30 transition-colors group cursor-pointer"
            >
              <div className={`mb-3 ${item.color}`}>{item.icon}</div>
              <div className="font-semibold text-text mb-1 group-hover:text-cyan transition-colors">
                {item.label}
              </div>
              <div className="text-xs text-text-dim">模块建设中，敬请期待</div>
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
          <div>{'>'} 当前会话通过模拟终端验证创建</div>
          <div>{'>'} 有效期 30 分钟，退出后需重新执行 sudo auth admin</div>
          <div>{'>'} 后续将接入真实后端鉴权接口</div>
        </motion.div>
      </main>
    </div>
  );
}

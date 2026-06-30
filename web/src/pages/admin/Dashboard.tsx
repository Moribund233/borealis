import { useEffect, useState } from 'react';
import {
  FileText, Eye, MessageSquare, Zap,
  Pencil, Trash2, Save, Search, Clipboard, RefreshCw, AlertTriangle, Terminal,
  Check, X, Dot,
} from 'lucide-react';
import { fetchDashboard, fetchContributionStatus, refreshContributionCalendar } from '../../services/adminApi';
import type { AdminDashboardResponse, AdminContributionStatus } from '../../services/adminApi';

const STATUS_COLORS: Record<string, string> = {
  published: 'text-green border-green/20 bg-green/10',
  draft: 'text-yellow border-yellow/20 bg-yellow/10',
  scheduled: 'text-cyan border-cyan/20 bg-cyan/10',
};

const STATUS_LABELS: Record<string, string> = {
  published: '已发布',
  draft: '草稿',
  scheduled: '定时',
};

const TOOLS = [
  { label: '新建文章', icon: Pencil, color: '' },
  { label: '清理缓存', icon: Trash2, color: '' },
  { label: '备份系统', icon: Save, color: '' },
  { label: '重新索引', icon: Search, color: '' },
  { label: '生成 Sitemap', icon: Clipboard, color: '' },
  { label: '检查更新', icon: RefreshCw, color: '' },
  { label: '重启服务', icon: AlertTriangle, color: 'danger' },
  { label: '终端', icon: Terminal, color: '' },
];

function StatCard({
  icon: Icon,
  label,
  value,
  unit,
  change,
  changeUp,
}: {
  icon: typeof FileText;
  label: string;
  value: string;
  unit: string;
  change: string;
  changeUp?: boolean;
}) {
  return (
    <div className="bg-surface-2 border border-border rounded-lg p-4 relative overflow-hidden group hover:border-cyan/20 hover:-translate-y-0.5 transition-all duration-250">
      <div className="absolute right-3 top-3 opacity-[0.08] group-hover:opacity-[0.12] transition-opacity">
        <Icon className="w-7 h-7" />
      </div>
      <div className="text-[10px] text-text-dim uppercase tracking-wider mb-2">{label}</div>
      <div className="text-[28px] font-bold text-text font-mono">
        {value}<span className="text-sm text-text-dim font-normal ml-0.5">{unit}</span>
      </div>
      <div className={`text-[11px] mt-1 ${changeUp ? 'text-green' : ''}`}>
        {change}
      </div>
    </div>
  );
}

function QuickTools() {
  const [states, setStates] = useState<Record<string, string>>({});

  const handleClick = (label: string) => {
    setStates(prev => ({ ...prev, [label]: 'running' }));
    setTimeout(() => {
      setStates(prev => ({ ...prev, [label]: 'done' }));
      setTimeout(() => {
        setStates(prev => {
          const next = { ...prev };
          delete next[label];
          return next;
        });
      }, 1500);
    }, 600);
  };

  return (
    <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border text-[11px] text-text-dim uppercase tracking-wider">
        <span><span className="text-purple tracking-normal">{'//'}</span> 快捷工具</span>
        <span className="bg-surface-3 px-1.5 py-0.5 rounded-full text-[10px] text-cyan tracking-normal">
          {TOOLS.length} tools
        </span>
      </div>
      <div className="grid grid-cols-2 gap-2 p-4">
        {TOOLS.map(t => {
          const state = states[t.label];
          const Icon = t.icon;
          return (
            <div
              key={t.label}
              onClick={() => handleClick(t.label)}
              className={[
                'flex flex-col items-center gap-1.5 py-3 px-2 bg-surface-3 border border-border rounded',
                'text-center cursor-pointer transition-all duration-200 font-mono text-[11px] text-text-dim leading-tight',
                t.color === 'danger'
                  ? 'hover:border-red hover:text-red hover:bg-red/5'
                  : 'hover:border-cyan hover:text-cyan hover:bg-cyan/5',
                state === 'running' ? 'border-cyan text-cyan' : '',
                state === 'done' ? 'border-green text-green' : '',
              ].join(' ')}
            >
              {state === 'running' ? (
                <RefreshCw className="w-5 h-5 animate-spin" />
              ) : state === 'done' ? (
                <Check className="w-5 h-5" />
              ) : (
                <Icon className="w-5 h-5" />
              )}
              <span>{state === 'done' ? t.label : t.label}</span>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function TerminalPanel() {
  return (
    <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border text-[11px] text-text-dim uppercase tracking-wider">
        <span><span className="text-purple tracking-normal">{'//'}</span> 系统终端</span>
        <span className="bg-surface-3 px-1.5 py-0.5 rounded-full text-[10px] text-cyan tracking-normal">
          session #404
        </span>
      </div>
      <div className="p-4 text-xs font-mono space-y-1">
        <div>
          <span className="text-green">nexus@admin:~$</span> ./status.sh
        </div>
        <div><Check className="w-3 h-3 inline text-green mr-1" /><span className="text-text-dim">System online · uptime 14d 7h</span></div>
        <div><Check className="w-3 h-3 inline text-green mr-1" /><span className="text-text-dim">Memory: 342MB / 1GB</span></div>
        <div><Check className="w-3 h-3 inline text-green mr-1" /><span className="text-text-dim">Disk: 2.4GB / 10GB</span></div>
        <div><AlertTriangle className="w-3 h-3 inline text-yellow mr-1" /><span className="text-text-dim">DB pool: 85% (17/20 conn)</span></div>
        <div><X className="w-3 h-3 inline text-red mr-1" /><span className="text-text-dim">404 rate: 2.3% ↑</span></div>
        <div className="mt-1">
          <span className="text-green">nexus@admin:~$</span>{' '}
          <span className="inline-block w-2 h-4 bg-cyan animate-pulse" />
        </div>
      </div>
    </div>
  );
}

function RecentPosts({ posts }: { posts: AdminDashboardResponse['recent_posts'] }) {
  return (
    <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border text-[11px] text-text-dim uppercase tracking-wider">
        <span><span className="text-purple tracking-normal">{'//'}</span> 最近文章</span>
        <span className="bg-surface-3 px-1.5 py-0.5 rounded-full text-[10px] text-cyan tracking-normal">
          {posts.length}
        </span>
      </div>
      <div className="divide-y divide-border/50 text-xs">
        {posts.map(p => (
          <div key={p.id} className="px-4 py-2.5 flex items-center gap-3">
            <span className={`inline-flex items-center gap-1 px-1.5 py-0.5 rounded border text-[9px] font-medium ${STATUS_COLORS[p.status] || ''}`}>
              <Dot className="w-2.5 h-2.5 p-0 -ml-0.5" />
              {STATUS_LABELS[p.status] || p.status}
            </span>
            <span className="flex-1 truncate">{p.title}</span>
            <span className="text-text-dim shrink-0 font-mono text-[10px]">{p.date}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

function RecentProjects({ projects }: { projects: AdminDashboardResponse['recent_projects'] }) {
  return (
    <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border text-[11px] text-text-dim uppercase tracking-wider">
        <span><span className="text-purple tracking-normal">{'//'}</span> 最近项目</span>
        <span className="bg-surface-3 px-1.5 py-0.5 rounded-full text-[10px] text-cyan tracking-normal">
          {projects.length}
        </span>
      </div>
      <div className="divide-y divide-border/50 text-xs">
        {projects.map(p => (
          <div key={p.id} className="px-4 py-2.5 flex items-center gap-3">
            <span className="w-1.5 h-1.5 rounded-full bg-purple shrink-0" />
            <span className="flex-1 truncate">{p.name}</span>
            <span className="text-text-dim shrink-0 font-mono text-[10px]">{p.updated}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

function ContributionPanel() {
  const [status, setStatus] = useState<AdminContributionStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [msg, setMsg] = useState('');

  const load = () => {
    setLoading(true);
    fetchContributionStatus()
      .then(setStatus)
      .catch(e => setMsg(e.message))
      .finally(() => setLoading(false));
  };

  useEffect(() => { load(); }, []);

  const handleRefresh = async () => {
    setRefreshing(true);
    setMsg('');
    try {
      await refreshContributionCalendar();
      setMsg('刷新成功');
      load();
    } catch (e) {
      setMsg(e instanceof Error ? e.message : '刷新失败');
    } finally {
      setRefreshing(false);
    }
  };

  return (
    <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border text-[11px] text-text-dim uppercase tracking-wider">
        <span><span className="text-purple tracking-normal">{'//'}</span> 贡献日历</span>
        <div className="flex items-center gap-2">
          {msg && <span className={`text-[10px] ${msg.includes('成功') ? 'text-green' : 'text-red'}`}>{msg}</span>}
          <button
            onClick={handleRefresh}
            disabled={refreshing}
            className="flex items-center gap-1 px-2 py-1 rounded text-[10px] border border-border bg-surface-3 hover:border-cyan hover:text-cyan transition-colors disabled:opacity-50 cursor-pointer"
          >
            <RefreshCw className={`w-3 h-3 ${refreshing ? 'animate-spin' : ''}`} />
            {refreshing ? '刷新中...' : '刷新'}
          </button>
        </div>
      </div>
      <div className="p-4 text-xs font-mono space-y-1.5">
        {loading ? (
          <div className="text-text-dim">加载中...</div>
        ) : status ? (
          <>
            <div className="flex justify-between">
              <span className="text-text-dim">用户名</span>
              <span className="text-green">{status.username}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-text-dim">总贡献</span>
              <span className="text-cyan font-bold">{status.total}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-text-dim">缓存时间</span>
              <span className="text-text">{status.cachedAt || '-'}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-text-dim">下次刷新</span>
              <span className="text-text">{status.nextRefresh || '-'}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-text-dim">自动刷新</span>
              <span className={status.autoRefresh ? 'text-green' : 'text-text-dim'}>{status.autoRefresh ? '启用' : '禁用'}</span>
            </div>
          </>
        ) : (
          <div className="text-red">无法加载贡献日历状态</div>
        )}
      </div>
    </div>
  );
}

function SessionInfo() {
  return (
    <div className="text-[11px] text-text-dim border-t border-border pt-3 pb-1">
      <span className="text-purple">{'{'}</span>{' '}
      session: <span className="text-green">&quot;admin_4a3f2b&quot;</span>,{' '}
      expires: <span className="text-yellow">&quot;30min&quot;</span>,{' '}
      ip: <span className="text-cyan">&quot;127.0.0.1&quot;</span>,{' '}
      auth: <span className="text-green">&quot;sudo auth admin&quot;</span>{' '}
      <span className="text-purple">{'}'}</span>
    </div>
  );
}

export default function AdminDashboard() {
  const [data, setData] = useState<AdminDashboardResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchDashboard()
      .then(setData)
      .catch(e => setError(e.message))
      .finally(() => setLoading(false));
  }, []);

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64 text-text-dim">
        <RefreshCw className="w-5 h-5 animate-spin mr-2" />
        loading dashboard...
      </div>
    );
  }

  if (error || !data) {
    return (
      <div className="flex items-center justify-center h-64 text-red">
        <AlertTriangle className="w-5 h-5 mr-2" />
        {error || '无法加载仪表盘'}
      </div>
    );
  }

  const { stats, todo } = data;

  return (
    <div className="space-y-5 max-w-full">
      <div className="flex items-start justify-between gap-5 flex-wrap">
        <div>
          <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent leading-tight">
            sudo ./dashboard.sh
          </h1>
          <div className="text-xs text-text-dim mt-1">
            <span className="text-purple">status</span> = <span className="text-green">&quot;online&quot;</span>{' '}
            {/* 欢迎回来 */}
          </div>
        </div>
      </div>

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
        <StatCard icon={FileText} label="总文章" value={String(stats.total_posts)} unit="posts" change={`${stats.published_posts} 已发布 · ${stats.draft_posts} 草稿`} changeUp />
        <StatCard icon={Eye} label="总阅读量" value={String(stats.total_views)} unit="views" change="来自所有文章" changeUp />
        <StatCard icon={MessageSquare} label="待审评论" value={String(todo.pending_comments)} unit="pending" change={`${todo.drafts_without_cover} 篇无封面草稿`} />
        <StatCard icon={Zap} label="项目数" value={String(stats.total_projects)} unit="projects" change={`${stats.featured_projects} 个精选`} changeUp />
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
        <QuickTools />
        <RecentPosts posts={data.recent_posts} />
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-2 gap-5">
        <RecentProjects projects={data.recent_projects} />
        <TerminalPanel />
      </div>

      <div className="grid grid-cols-1 gap-5">
        <ContributionPanel />
      </div>

      <SessionInfo />
    </div>
  );
}

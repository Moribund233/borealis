import { useEffect, useState } from 'react';
import {
  FileText, Eye, MessageSquare, Zap,
  Pencil, Trash2, Save, Search, Clipboard, RefreshCw, AlertTriangle, Terminal,
  Check, X, Dot,
} from 'lucide-react';
import { fetchDashboard, fetchContributionStatus, refreshContributionCalendar } from '../../services/adminApi';
import type { AdminDashboardResponse, AdminContributionStatus } from '../../services/adminApi';
import { useI18n } from '../../i18n/LocaleProvider';
import type { MessageKey } from '../../i18n/locales';

const STATUS_COLORS: Record<string, string> = {
  published: 'text-green border-green/20 bg-green/10',
  draft: 'text-yellow border-yellow/20 bg-yellow/10',
  scheduled: 'text-cyan border-cyan/20 bg-cyan/10',
};

const STATUS_LABELS: Record<string, MessageKey> = {
  published: 'dash.status.published',
  draft: 'dash.status.draft',
  scheduled: 'dash.status.scheduled',
};

const TOOLS: { labelKey: MessageKey; icon: typeof Pencil; color: string }[] = [
  { labelKey: 'dash.tool.newPost', icon: Pencil, color: '' },
  { labelKey: 'dash.tool.clearCache', icon: Trash2, color: '' },
  { labelKey: 'dash.tool.backup', icon: Save, color: '' },
  { labelKey: 'dash.tool.reindex', icon: Search, color: '' },
  { labelKey: 'dash.tool.sitemap', icon: Clipboard, color: '' },
  { labelKey: 'dash.tool.checkUpdates', icon: RefreshCw, color: '' },
  { labelKey: 'dash.tool.restart', icon: AlertTriangle, color: 'danger' },
  { labelKey: 'dash.tool.terminal', icon: Terminal, color: '' },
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
  const { t: tr } = useI18n();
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
        <span><span className="text-purple tracking-normal">{'//'}</span> {tr('dash.section.quickTools')}</span>
        <span className="bg-surface-3 px-1.5 py-0.5 rounded-full text-[10px] text-cyan tracking-normal">
          {TOOLS.length} tools
        </span>
      </div>
      <div className="grid grid-cols-2 gap-2 p-4">
        {TOOLS.map(t => {
          const state = states[t.labelKey];
          const Icon = t.icon;
          return (
            <div
              key={t.labelKey}
              onClick={() => handleClick(t.labelKey)}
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
              <span>{tr(t.labelKey)}</span>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function TerminalPanel() {
  const { t: tr } = useI18n();
  return (
    <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border text-[11px] text-text-dim uppercase tracking-wider">
        <span><span className="text-purple tracking-normal">{'//'}</span> {tr('dash.section.terminal')}</span>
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
  const { t: tr } = useI18n();
  return (
    <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border text-[11px] text-text-dim uppercase tracking-wider">
        <span><span className="text-purple tracking-normal">{'//'}</span> {tr('dash.section.recentPosts')}</span>
        <span className="bg-surface-3 px-1.5 py-0.5 rounded-full text-[10px] text-cyan tracking-normal">
          {posts.length}
        </span>
      </div>
      <div className="divide-y divide-border/50 text-xs">
        {posts.map(p => (
          <div key={p.id} className="px-4 py-2.5 flex items-center gap-3">
            <span className={`inline-flex items-center gap-1 px-1.5 py-0.5 rounded border text-[9px] font-medium ${STATUS_COLORS[p.status] || ''}`}>
              <Dot className="w-2.5 h-2.5 p-0 -ml-0.5" />
              {tr(STATUS_LABELS[p.status]) || p.status}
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
  const { t: tr } = useI18n();
  return (
    <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border text-[11px] text-text-dim uppercase tracking-wider">
        <span><span className="text-purple tracking-normal">{'//'}</span> {tr('dash.section.recentProjects')}</span>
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
  const { t: tr } = useI18n();
  const [status, setStatus] = useState<AdminContributionStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [msg, setMsg] = useState<{ key?: MessageKey; raw?: string; ok?: boolean }>({});

  const load = () => {
    setLoading(true);
    fetchContributionStatus()
      .then(setStatus)
      .catch(e => setMsg({ raw: e.message, ok: false }))
      .finally(() => setLoading(false));
  };

  useEffect(() => { load(); }, []);

  const handleRefresh = async () => {
    setRefreshing(true);
    setMsg({});
    try {
      await refreshContributionCalendar();
      setMsg({ key: 'dash.contribution.refreshOk', ok: true });
      load();
    } catch (e) {
      setMsg({ raw: e instanceof Error ? e.message : tr('dash.contribution.refreshFail'), ok: false });
    } finally {
      setRefreshing(false);
    }
  };

  return (
    <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-border text-[11px] text-text-dim uppercase tracking-wider">
        <span><span className="text-purple tracking-normal">{'//'}</span> {tr('dash.section.contribution')}</span>
        <div className="flex items-center gap-2">
          {(msg.key || msg.raw) && <span className={`text-[10px] ${msg.ok ? 'text-green' : 'text-red'}`}>{msg.key ? tr(msg.key) : msg.raw}</span>}
          <button
            onClick={handleRefresh}
            disabled={refreshing}
            className="flex items-center gap-1 px-2 py-1 rounded text-[10px] border border-border bg-surface-3 hover:border-cyan hover:text-cyan transition-colors disabled:opacity-50 cursor-pointer"
          >
            <RefreshCw className={`w-3 h-3 ${refreshing ? 'animate-spin' : ''}`} />
            {refreshing ? tr('dash.contribution.refreshing') : tr('dash.contribution.refresh')}
          </button>
        </div>
      </div>
      <div className="p-4 text-xs font-mono space-y-1.5">
        {loading ? (
          <div className="text-text-dim">{tr('common.loading')}</div>
        ) : status ? (
          <>
            <div className="flex justify-between">
              <span className="text-text-dim">{tr('dash.contribution.username')}</span>
              <span className="text-green">{status.username}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-text-dim">{tr('dash.contribution.total')}</span>
              <span className="text-cyan font-bold">{status.total}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-text-dim">{tr('dash.contribution.cacheTime')}</span>
              <span className="text-text">{status.cachedAt || '-'}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-text-dim">{tr('dash.contribution.nextRefresh')}</span>
              <span className="text-text">{status.nextRefresh || '-'}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-text-dim">{tr('dash.contribution.autoRefresh')}</span>
              <span className={status.autoRefresh ? 'text-green' : 'text-text-dim'}>{status.autoRefresh ? tr('dash.contribution.enabled') : tr('dash.contribution.disabled')}</span>
            </div>
          </>
        ) : (
          <div className="text-red">{tr('dash.contribution.loadFail')}</div>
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
  const { t: tr } = useI18n();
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
        {tr('dash.loadingDashboard')}
      </div>
    );
  }

  if (error || !data) {
    return (
      <div className="flex items-center justify-center h-64 text-red">
        <AlertTriangle className="w-5 h-5 mr-2" />
        {error || tr('dash.loadFail')}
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
        <StatCard icon={FileText} label={tr('dash.stat.totalPosts')} value={String(stats.total_posts)} unit="posts" change={`${stats.published_posts} ${tr('dash.stat.published')} · ${stats.draft_posts} ${tr('dash.stat.draft')}`} changeUp />
        <StatCard icon={Eye} label={tr('dash.stat.totalViews')} value={String(stats.total_views)} unit="views" change={tr('dash.stat.fromAllPosts')} changeUp />
        <StatCard icon={MessageSquare} label={tr('dash.stat.pendingComments')} value={String(todo.pending_comments)} unit="pending" change={`${todo.drafts_without_cover} ${tr('dash.stat.draftsWithoutCover')}`} />
        <StatCard icon={Zap} label={tr('dash.stat.totalProjects')} value={String(stats.total_projects)} unit="projects" change={`${stats.featured_projects} ${tr('dash.stat.featured')}`} changeUp />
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

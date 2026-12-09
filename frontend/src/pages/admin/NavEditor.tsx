import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import {
  Save, Check, X, ArrowLeft, Eye, EyeOff,
} from 'lucide-react';
import { fetchAdminNavigation, updateAdminNavigation } from '../../services/adminApi';
import type { AdminNavigation } from '../../types/admin';
import { ALL_ROUTES } from '../../layouts/siteRoutes';
import type { MessageKey } from '../../i18n/locales';
import LoadError from '../../components/ui/LoadError';
import { useI18n } from '../../i18n/LocaleProvider';

/**
 * 导航编辑器：只控制"哪些入口显示"。
 *
 * 入口列表来自前端路由表 ALL_ROUTES——path、文案、图标、顺序都是前端的事，
 * 后台不再维护条目列表（那样会生出后端写死一个不存在的路由、label 与 i18n
 * 打架的问题）。这里存的仅仅是隐藏集合。
 */
export default function NavEditor() {
  const { t } = useI18n();
  const navigate = useNavigate();
  const qc = useQueryClient();

  const {
    data: loaded, isLoading, isError, error, refetch,
  } = useQuery({ queryKey: ['admin-navigation'], queryFn: fetchAdminNavigation });

  // 本地副本：整体覆盖写，编辑期间不能直接改 query 缓存。
  const [hidden, setHidden] = useState<Set<string>>(new Set());
  const [msg, setMsg] = useState<{ key?: MessageKey; raw?: string }>({});
  const [msgOk, setMsgOk] = useState(false);

  useEffect(() => {
    setHidden(new Set(loaded?.hidden ?? []));
  }, [loaded]);

  const saveMut = useMutation({
    mutationFn: (data: AdminNavigation) => updateAdminNavigation(data),
    onSuccess: () => {
      setMsg({ key: 'navEditor.saved' });
      setMsgOk(true);
      qc.invalidateQueries({ queryKey: ['admin-navigation'] });
      qc.invalidateQueries({ queryKey: ['navigation'] });
    },
    onError: (err) => {
      setMsg({ raw: err instanceof Error ? err.message : t('navEditor.saveFailed') });
      setMsgOk(false);
    },
  });

  const toggle = (id: string) => {
    setHidden(prev => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const handleSave = () => {
    setMsg({});
    saveMut.mutate({ hidden: [...hidden] });
  };

  if (isError) {
    return <LoadError error={error} onRetry={() => refetch()} what="navigation" />;
  }

  if (isLoading) {
    return <div className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</div>;
  }

  return (
    <div className="w-full max-w-none space-y-6 fade-in">
      <div className="flex items-center justify-between">
        <div>
          <div className="flex items-center gap-3">
            <button onClick={() => navigate('/admin')} className="text-text-dim hover:text-text p-1 cursor-pointer">
              <ArrowLeft className="w-4 h-4" />
            </button>
            <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
              navigation
            </h1>
          </div>
          <div className="text-xs text-text-dim mt-1 ml-8">
            <span className="text-purple">~</span>
            <span className="text-text-dim">/</span>
            <span className="text-cyan">config</span>
            <span className="text-text-dim">/</span>
            <span className="text-green">nav.json</span>
          </div>
        </div>
        <div className="flex items-center gap-3">
          {(msg.key || msg.raw) && (
            <span className={`flex items-center gap-1 text-xs ${msgOk ? 'text-green' : 'text-red'}`}>
              {msgOk ? <Check className="w-3 h-3" /> : <X className="w-3 h-3" />}
              {msg.key ? t(msg.key) : msg.raw}
            </span>
          )}
          <button
            onClick={handleSave}
            disabled={saveMut.isPending}
            className="flex items-center gap-1.5 px-4 py-2 text-xs rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer disabled:opacity-50"
          >
            <Save className="w-3 h-3" /> {saveMut.isPending ? t('common.saving') : t('common.save')}
          </button>
        </div>
      </div>

      <p className="text-xs text-text-dim leading-relaxed max-w-2xl">
        {t('navEditor.hint')}
      </p>

      <div className="bg-surface-2 border border-border rounded-lg p-5">
        <div className="space-y-2">
          {ALL_ROUTES.map(route => {
            const isHidden = hidden.has(route.id);
            const Icon = route.icon;
            return (
              <div
                key={route.id}
                className="flex items-center gap-3 p-2.5 bg-surface-3 rounded border border-border"
              >
                <Icon className={`w-4 h-4 ${isHidden ? 'text-text-dim' : 'text-cyan'}`} />
                <span className={`flex-1 text-[13px] ${isHidden ? 'text-text-dim line-through' : 'text-text'}`}>
                  {t(route.labelKey)}
                </span>
                <code className="text-[11px] text-text-dim font-mono">{route.path}</code>
                <button
                  onClick={() => toggle(route.id)}
                  className={`flex items-center gap-1 px-2.5 py-1 rounded text-[11px] border transition-colors cursor-pointer ${
                    isHidden
                      ? 'border-border text-text-dim hover:border-cyan hover:text-cyan'
                      : 'border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20'
                  }`}
                >
                  {isHidden ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
                  {isHidden ? t('navEditor.hidden') : t('navEditor.visible')}
                </button>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}

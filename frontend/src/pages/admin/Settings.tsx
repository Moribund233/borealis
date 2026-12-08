import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Globe, ToggleLeft, Save, Check, X,
} from 'lucide-react';
import {
  fetchSystemSettings, updateSystemSettings,
} from '../../services/adminApi';
import type { AdminSystemSettings } from '../../types/admin';
import LoadError from '../../components/ui/LoadError';
import { useI18n } from '../../i18n/LocaleProvider';
import type { MessageKey } from '../../i18n/locales';

const DEFAULTS: AdminSystemSettings = {
  seo: { title: '', description: '', keywords: '' },
  rss: true,
  comments: true,
  backup: false,
};

export default function Settings() {
  const { t } = useI18n();
  const qc = useQueryClient();

  const {
    data: loaded, isLoading, isError, error, refetch,
  } = useQuery({ queryKey: ['admin-settings'], queryFn: fetchSystemSettings });

  const [settings, setSettings] = useState<AdminSystemSettings>(DEFAULTS);
  const [msg, setMsg] = useState<{ key?: MessageKey; raw?: string }>({});
  const [ok, setOk] = useState(false);

  // 配置拉回来后回填表单；后续编辑不再被覆盖。
  useEffect(() => {
    if (loaded) setSettings(loaded);
  }, [loaded]);

  const saveMut = useMutation({
    mutationFn: () => updateSystemSettings(settings),
    onSuccess: () => {
      setMsg({ key: 'settings.saved' });
      setOk(true);
      qc.invalidateQueries({ queryKey: ['admin-settings'] });
    },
    onError: (err) => {
      setMsg({ raw: err instanceof Error ? err.message : t('settings.saveFailed') });
      setOk(false);
    },
  });

  const handleSave = () => {
    setMsg({});
    saveMut.mutate();
  };

  if (isError) {
    return <LoadError error={error} onRetry={() => refetch()} what="site.conf" />;
  }

  if (isLoading) {
    return <div className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</div>;
  }

  return (
    <div className="w-full max-w-none space-y-6 fade-in">
      <div>
        <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent leading-tight">
          site.conf
        </h1>
        <div className="text-xs text-text-dim mt-1">
          <span className="text-purple">~</span>
          <span className="text-text-dim">/</span>
          <span className="text-yellow">config</span>
          <span className="text-text-dim">/</span>
          <span className="text-green">settings.json</span>
        </div>
      </div>

      {/* 两块配置在大屏并排，避免窄栏挤在左边、右侧留大片空白 */}
      <div className="grid grid-cols-1 xl:grid-cols-2 gap-5 items-start">
      {/* SEO */}
      <div className="bg-surface-2 border border-border rounded-lg p-5">
        <h2 className="text-sm font-bold text-text mb-4 flex items-center gap-2">
          <Globe className="w-4 h-4 text-cyan" /> {t('settings.seo')}
        </h2>
        <div className="space-y-3">
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('settings.siteTitle')}</label>
            <input
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={settings.seo.title}
              onChange={e => setSettings(s => ({ ...s, seo: { ...s.seo, title: e.target.value } }))}
            />
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('settings.description')}</label>
            <textarea
              rows={3}
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors resize-none"
              value={settings.seo.description}
              onChange={e => setSettings(s => ({ ...s, seo: { ...s.seo, description: e.target.value } }))}
            />
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('settings.keywords')}</label>
            <input
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={settings.seo.keywords}
              onChange={e => setSettings(s => ({ ...s, seo: { ...s.seo, keywords: e.target.value } }))}
            />
          </div>
        </div>
      </div>

      {/* Toggles */}
      <div className="bg-surface-2 border border-border rounded-lg p-5">
        <h2 className="text-sm font-bold text-text mb-4 flex items-center gap-2">
          <ToggleLeft className="w-4 h-4 text-purple" /> {t('settings.features')}
        </h2>
        <div className="space-y-3">
          {([
            { key: 'rss' as const, labelKey: 'settings.rss' as MessageKey },
            { key: 'comments' as const, labelKey: 'settings.comments' as MessageKey },
            { key: 'backup' as const, labelKey: 'settings.backup' as MessageKey },
          ]).map(({ key, labelKey }) => (
            <label key={key} className="flex items-center gap-3 cursor-pointer group">
              <div
                onClick={() => setSettings(s => ({ ...s, [key]: !s[key] }))}
                className={`relative w-9 h-5 rounded-full transition-colors cursor-pointer ${
                  settings[key] ? 'bg-cyan/40' : 'bg-surface-3'
                }`}
              >
                <div
                  className={`absolute top-0.5 w-4 h-4 rounded-full bg-text transition-all ${
                    settings[key] ? 'left-[18px]' : 'left-0.5'
                  }`}
                />
              </div>
              <span className="text-sm text-text group-hover:text-text-bright transition-colors">{t(labelKey)}</span>
            </label>
          ))}
        </div>
      </div>
      </div>

      {/* Save */}
      <div className="flex items-center gap-3">
        <button
          onClick={handleSave}
          disabled={saveMut.isPending}
          className="flex items-center gap-1.5 px-4 py-2 text-xs rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer disabled:opacity-50"
        >
          <Save className="w-3 h-3" /> {saveMut.isPending ? t('common.saving') : t('common.save')}
        </button>
        {(msg.key || msg.raw) && (
          <span className={`flex items-center gap-1 text-xs ${ok ? 'text-green' : 'text-red'}`}>
            {ok ? <Check className="w-3 h-3" /> : <X className="w-3 h-3" />}
            {msg.key ? t(msg.key) : msg.raw}
          </span>
        )}
      </div>
    </div>
  );
}

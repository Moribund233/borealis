import { useEffect, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import {
  Save, Check, X, ArrowLeft, Plus, Trash2,
} from 'lucide-react';
import {
  fetchAdminSiteConfig, updateAdminSiteConfig,
} from '../../services/adminApi';
import type { AdminSiteConfig } from '../../services/adminApi';
import { useI18n } from '../../i18n/LocaleProvider';

export default function SiteConfig() {
  const { t } = useI18n();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const token = searchParams.get('token') || '';
  const navTo = (path: string) => navigate(`${path}${token ? `?token=${token}` : ''}`);

  const [config, setConfig] = useState<AdminSiteConfig | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState('');
  const [msgOk, setMsgOk] = useState(false);

  useEffect(() => {
    fetchAdminSiteConfig()
      .then(d => {
        if (d) {
          if (!d.social) d.social = [];
          setConfig(d);
        }
      })
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  const update = <K extends keyof AdminSiteConfig>(key: K, value: AdminSiteConfig[K]) => {
    if (!config) return;
    setConfig({ ...config, [key]: value });
  };

  const updateAuthor = <K extends keyof AdminSiteConfig['author']>(key: K, value: string) => {
    if (!config) return;
    setConfig({ ...config, author: { ...config.author, [key]: value } });
  };

  const updateSocial = (idx: number, field: 'label' | 'url', value: string) => {
    if (!config) return;
    const social = [...config.social];
    social[idx] = { ...social[idx], [field]: value };
    setConfig({ ...config, social });
  };

  const addSocial = () => {
    if (!config) return;
    setConfig({ ...config, social: [...config.social, { label: '', url: '' }] });
  };

  const removeSocial = (idx: number) => {
    if (!config) return;
    setConfig({ ...config, social: config.social.filter((_, i) => i !== idx) });
  };

  const handleSave = async () => {
    if (!config) return;
    setSaving(true);
    setMsg('');
    try {
      await updateAdminSiteConfig(config);
      setMsg(t('editor.siteSaved'));
      setMsgOk(true);
    } catch (err) {
      setMsg(err instanceof Error ? err.message : t('editor.saveFailed'));
      setMsgOk(false);
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <div className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</div>;
  }
  if (!config) {
    return <div className="text-center py-12 text-text-dim text-sm">{t('admin.loadFailed.site')}</div>;
  }

  return (
    <div className="max-w-4xl space-y-6 fade-in">
      <div className="flex items-center justify-between">
        <div>
          <div className="flex items-center gap-3">
            <button onClick={() => navTo('/admin')} className="text-text-dim hover:text-text p-1 cursor-pointer">
              <ArrowLeft className="w-4 h-4" />
            </button>
            <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
              author.json
            </h1>
          </div>
          <div className="text-xs text-text-dim mt-1 ml-8">
            <span className="text-purple">~</span>
            <span className="text-text-dim">/</span>
            <span className="text-cyan">config</span>
            <span className="text-text-dim">/</span>
            <span className="text-green">author.json</span>
          </div>
        </div>
        <div className="flex items-center gap-3">
          {msg && (
            <span className={`flex items-center gap-1 text-xs ${msgOk ? 'text-green' : 'text-red'}`}>
              {msgOk ? <Check className="w-3 h-3" /> : <X className="w-3 h-3" />}
              {msg}
            </span>
          )}
          <button
            onClick={handleSave}
            disabled={saving}
            className="flex items-center gap-1.5 px-4 py-2 text-xs rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer disabled:opacity-50"
          >
            <Save className="w-3 h-3" /> {saving ? 'Saving...' : 'Save'}
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Basic Info */}
        <div className="bg-surface-2 border border-border rounded-lg p-5">
          <h2 className="text-sm font-bold text-text mb-4">{t('label.siteInfo')}</h2>
          <div className="space-y-3">
            <div>
              <label className="text-[11px] text-text-dim block mb-1">{t('label.title')}</label>
              <input className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
                value={config.title} onChange={e => update('title', e.target.value)} />
            </div>
            <div>
              <label className="text-[11px] text-text-dim block mb-1">{t('label.description')}</label>
              <textarea rows={2} className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan resize-none"
                value={config.description} onChange={e => update('description', e.target.value)} />
            </div>
            <div>
              <label className="text-[11px] text-text-dim block mb-1">{t('label.version')}</label>
              <input className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
                value={config.version} onChange={e => update('version', e.target.value)} />
            </div>
          </div>
        </div>

        {/* Path */}
        <div className="bg-surface-2 border border-border rounded-lg p-5">
          <h2 className="text-sm font-bold text-text mb-4">{t('label.path')}</h2>
          <div className="space-y-3">
            {(['user', 'host', 'dir'] as const).map(f => (
              <div key={f}>
                <label className="text-[11px] text-text-dim block mb-1 capitalize">{f}</label>
                <input className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
                  value={config.path[f]} onChange={e => {
                    const p = { ...config.path, [f]: e.target.value };
                    setConfig({ ...config, path: p });
                  }} />
              </div>
            ))}
          </div>
        </div>

        {/* Author */}
        <div className="bg-surface-2 border border-border rounded-lg p-5">
          <h2 className="text-sm font-bold text-text mb-4">{t('label.author')}</h2>
          <div className="space-y-3">
            {(['name', 'handle', 'role', 'location', 'email', 'reading', 'listening', 'status', 'avatar'] as const).map(f => (
              <div key={f}>
                <label className="text-[11px] text-text-dim block mb-1 capitalize">{f === 'handle' ? 'Handle' : f}</label>
                <input className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
                  value={config.author[f]} onChange={e => updateAuthor(f, e.target.value)} />
              </div>
            ))}
            <div>
              <label className="text-[11px] text-text-dim block mb-1">{t('label.bio')}</label>
              <textarea rows={3} className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan resize-none"
                value={config.author.bio} onChange={e => updateAuthor('bio', e.target.value)} />
            </div>
          </div>
        </div>

        {/* Social Links */}
        <div className="bg-surface-2 border border-border rounded-lg p-5">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-sm font-bold text-text">{t('label.socialLinks')}</h2>
            <button onClick={addSocial} className="flex items-center gap-1 text-[11px] text-cyan hover:text-cyan/80 font-mono cursor-pointer">
              <Plus className="w-3 h-3" /> Add
            </button>
          </div>
          <div className="space-y-2">
            {config.social.map((s, i) => (
              <div key={i} className="flex gap-2 items-center">
                <input className="flex-1 bg-surface-3 border border-border rounded px-2.5 py-1.5 text-xs text-text font-mono outline-none focus:border-cyan"
                  placeholder={t('label.label')} value={s.label} onChange={e => updateSocial(i, 'label', e.target.value)} />
                <input className="flex-[2] bg-surface-3 border border-border rounded px-2.5 py-1.5 text-xs text-text font-mono outline-none focus:border-cyan"
                  placeholder="https://..." value={s.url} onChange={e => updateSocial(i, 'url', e.target.value)} />
                <button onClick={() => removeSocial(i)} className="text-text-dim hover:text-red p-1 cursor-pointer">
                  <Trash2 className="w-3 h-3" />
                </button>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

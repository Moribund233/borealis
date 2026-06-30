import { useEffect, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import {
  Save, Check, X, ArrowLeft, Plus, Trash2, GripVertical,
} from 'lucide-react';
import {
  fetchAdminNavigation, updateAdminNavigation,
} from '../../services/adminApi';
import type { AdminNavigation, AdminNavItem } from '../../services/adminApi';

export default function NavEditor() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const token = searchParams.get('token') || '';
  const navTo = (path: string) => navigate(`${path}${token ? `?token=${token}` : ''}`);

  const [nav, setNav] = useState<AdminNavigation | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState('');
  const [msgOk, setMsgOk] = useState(false);

  useEffect(() => {
    fetchAdminNavigation()
      .then(setNav)
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  const updateItem = (section: keyof AdminNavigation, idx: number, field: keyof AdminNavItem, value: string) => {
    if (!nav) return;
    const items = [...nav[section]];
    items[idx] = { ...items[idx], [field]: value };
    setNav({ ...nav, [section]: items });
  };

  const addItem = (section: keyof AdminNavigation) => {
    if (!nav) return;
    setNav({ ...nav, [section]: [...nav[section], { label: '', path: '', badge: '' }] });
  };

  const removeItem = (section: keyof AdminNavigation, idx: number) => {
    if (!nav) return;
    setNav({ ...nav, [section]: nav[section].filter((_, i) => i !== idx) });
  };

  const handleSave = async () => {
    if (!nav) return;
    setSaving(true);
    setMsg('');
    try {
      await updateAdminNavigation(nav);
      setMsg('Navigation saved');
      setMsgOk(true);
    } catch (err) {
      setMsg(err instanceof Error ? err.message : 'Save failed');
      setMsgOk(false);
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <div className="text-center py-12 text-text-dim text-sm">Loading...</div>;
  }
  if (!nav) {
    return <div className="text-center py-12 text-text-dim text-sm">Failed to load navigation.</div>;
  }

  const sections: { key: keyof AdminNavigation; label: string }[] = [
    { key: 'explorer', label: 'Explorer' },
    { key: 'links', label: 'Quick Links' },
  ];

  return (
    <div className="max-w-4xl space-y-6 fade-in">
      <div className="flex items-center justify-between">
        <div>
          <div className="flex items-center gap-3">
            <button onClick={() => navTo('/admin')} className="text-text-dim hover:text-text p-1 cursor-pointer">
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

      {sections.map(({ key, label }) => (
        <div key={key} className="bg-surface-2 border border-border rounded-lg p-5">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-sm font-bold text-text">
              {label} <span className="text-text-dim text-[11px] font-normal">({nav[key].length} items)</span>
            </h2>
            <button onClick={() => addItem(key)} className="flex items-center gap-1 text-[11px] text-cyan hover:text-cyan/80 font-mono cursor-pointer">
              <Plus className="w-3 h-3" /> Add
            </button>
          </div>
          <div className="space-y-2">
            {nav[key].length === 0 && (
              <div className="text-center py-6 text-text-dim text-xs">No items yet. Click "Add" to create one.</div>
            )}
            {nav[key].map((item, idx) => (
              <div key={idx} className="flex items-center gap-2 p-2 bg-surface-3 rounded border border-border">
                <GripVertical className="w-3 h-3 text-text-dim cursor-grab" />
                <input className="flex-1 bg-surface-2 border border-border rounded px-2.5 py-1.5 text-xs text-text font-mono outline-none focus:border-cyan"
                  placeholder="Label" value={item.label} onChange={e => updateItem(key, idx, 'label', e.target.value)} />
                <input className="flex-[2] bg-surface-2 border border-border rounded px-2.5 py-1.5 text-xs text-text font-mono outline-none focus:border-cyan"
                  placeholder="/path" value={item.path} onChange={e => updateItem(key, idx, 'path', e.target.value)} />
                <input className="w-20 bg-surface-2 border border-border rounded px-2.5 py-1.5 text-xs text-text-dim font-mono outline-none focus:border-cyan"
                  placeholder="Badge" value={item.badge || ''} onChange={e => updateItem(key, idx, 'badge', e.target.value)} />
                <button onClick={() => removeItem(key, idx)} className="text-text-dim hover:text-red p-1 cursor-pointer">
                  <Trash2 className="w-3 h-3" />
                </button>
              </div>
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}

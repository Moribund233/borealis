import { useEffect, useState } from 'react';
import { useParams, useNavigate, useSearchParams } from 'react-router-dom';
import {
  ArrowLeft, Save, Check, X, Tag, Plus, Trash2,
} from 'lucide-react';
import {
  fetchAdminProjectByID, createAdminProject, updateAdminProject,
  fetchAdminTags, fetchCategories,
} from '../../services/adminApi';
import type { AdminTagItem, AdminCategory, AdminProjectLink } from '../../services/adminApi';
import { useI18n } from '../../i18n/LocaleProvider';

export default function ProjectEditor() {
  const { t } = useI18n();
  const { id } = useParams();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const token = searchParams.get('token') || '';
  const navTo = (path: string) => navigate(`${path}${token ? `?token=${token}` : ''}`);
  const isEdit = Boolean(id);

  const [name, setName] = useState('');
  const [slug, setSlug] = useState('');
  const [description, setDescription] = useState('');
  const [stars, setStars] = useState(0);
  const [language, setLanguage] = useState('');
  const [langColor, setLangColor] = useState('');
  const [icon, setIcon] = useState('');
  const [iconGradient, setIconGradient] = useState('');
  const [featured, setFeatured] = useState(false);
  const [categoryId, setCategoryId] = useState('');
  const [tagIds, setTagIds] = useState<string[]>([]);
  const [links, setLinks] = useState<AdminProjectLink[]>([{ label: '', url: '' }]);

  const [tags, setTags] = useState<AdminTagItem[]>([]);
  const [categories, setCategories] = useState<AdminCategory[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState('');
  const [msgOk, setMsgOk] = useState(false);

  useEffect(() => {
    Promise.all([
      fetchAdminTags({ page_size: 100 }),
      fetchCategories(),
      id ? fetchAdminProjectByID(id) : Promise.resolve(null),
    ]).then(([tagData, catData, project]) => {
      setTags(tagData.list);
      setCategories(catData);
      if (project) {
        setName(project.name);
        setSlug(project.slug);
        setDescription(project.description);
        setStars(project.stars);
        setLanguage(project.language);
        setLangColor(project.lang_color);
        setIcon(project.icon);
        setIconGradient(project.icon_gradient);
        setFeatured(project.featured);
        setCategoryId(project.category_id);
        setTagIds(project.tags.map(t => t.id));
        if (project.links.length > 0) setLinks(project.links);
      }
    }).finally(() => setLoading(false));
  }, [id]);

  const toggleTag = (tid: string) => {
    setTagIds(prev => prev.includes(tid) ? prev.filter(t => t !== tid) : [...prev, tid]);
  };

  const updateLink = (idx: number, field: 'label' | 'url', value: string) => {
    setLinks(prev => prev.map((l, i) => i === idx ? { ...l, [field]: value } : l));
  };

  const addLink = () => setLinks(prev => [...prev, { label: '', url: '' }]);
  const removeLink = (idx: number) => setLinks(prev => prev.filter((_, i) => i !== idx));

  const handleSave = async () => {
    if (!name.trim()) {
      setMsg(t('editor.nameRequired'));
      setMsgOk(false);
      return;
    }
    setSaving(true);
    setMsg('');
    try {
      const body = {
        name, slug, description, stars, language, lang_color: langColor,
        icon, icon_gradient: iconGradient, featured, category_id: categoryId,
        tag_ids: tagIds, links: links.filter(l => l.label || l.url),
      };
      if (isEdit) {
        await updateAdminProject(id!, body);
        setMsg(t('editor.projectUpdated'));
      } else {
        const created = await createAdminProject(body);
        setMsg(t('editor.projectCreated'));
        navigate(`/admin/projects/edit/${created.id}?token=${token}`, { replace: true });
      }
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

  return (
    <div className="max-w-4xl space-y-6 fade-in">
      <div className="flex items-center justify-between">
        <div>
          <div className="flex items-center gap-3">
            <button onClick={() => navTo('/admin/projects')} className="text-text-dim hover:text-text p-1 cursor-pointer">
              <ArrowLeft className="w-4 h-4" />
            </button>
            <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
              {isEdit ? 'edit project' : 'new project'}
            </h1>
          </div>
          <div className="text-xs text-text-dim mt-1 ml-8">
            <span className="text-purple">~</span>
            <span className="text-text-dim">/</span>
            <span className="text-cyan">content</span>
            <span className="text-text-dim">/</span>
            <span className="text-green">{slug || 'untitled'}</span>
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

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 space-y-4">
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.name')} *</label>
            <input
              className="w-full bg-surface-3 border border-border rounded px-3 py-2.5 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={name}
              onChange={e => setName(e.target.value)}
              placeholder="Project name..."
            />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="text-[11px] text-text-dim block mb-1">{t('label.slug')}</label>
              <input
                className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
                value={slug}
                onChange={e => setSlug(e.target.value)}
                placeholder="auto-generate"
              />
            </div>
            <div>
              <label className="text-[11px] text-text-dim block mb-1">{t('label.stars')}</label>
              <input
                type="number"
                className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
                value={stars}
                onChange={e => setStars(Number(e.target.value))}
              />
            </div>
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.description')}</label>
            <textarea
              rows={4}
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors resize-none"
              value={description}
              onChange={e => setDescription(e.target.value)}
              placeholder="Project description..."
            />
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.links')}</label>
            <div className="space-y-2">
              {links.map((link, i) => (
                <div key={i} className="flex gap-2 items-center">
                  <input
                    className="flex-1 bg-surface-3 border border-border rounded px-2.5 py-1.5 text-xs text-text font-mono outline-none focus:border-cyan"
                    placeholder={t('label.label')}
                    value={link.label}
                    onChange={e => updateLink(i, 'label', e.target.value)}
                  />
                  <input
                    className="flex-[2] bg-surface-3 border border-border rounded px-2.5 py-1.5 text-xs text-text font-mono outline-none focus:border-cyan"
                    placeholder="https://..."
                    value={link.url}
                    onChange={e => updateLink(i, 'url', e.target.value)}
                  />
                  <button onClick={() => removeLink(i)} className="text-text-dim hover:text-red p-1 cursor-pointer">
                    <Trash2 className="w-3 h-3" />
                  </button>
                </div>
              ))}
              <button onClick={addLink} className="flex items-center gap-1 text-[11px] text-cyan hover:text-cyan/80 transition-colors font-mono cursor-pointer">
                <Plus className="w-3 h-3" /> Add Link
              </button>
            </div>
          </div>
        </div>

        <div className="space-y-4">
          <div className="bg-surface-2 border border-border rounded-lg p-4">
            <h3 className="text-xs font-bold text-text mb-3">{t('label.meta')}</h3>
            <div className="space-y-3">
              <div className="grid grid-cols-2 gap-2">
                <div>
                  <label className="text-[11px] text-text-dim block mb-1">{t('label.language')}</label>
                  <input
                    className="w-full bg-surface-3 border border-border rounded px-2.5 py-2 text-xs text-text font-mono outline-none focus:border-cyan"
                    value={language}
                    onChange={e => setLanguage(e.target.value)}
                    placeholder="Go"
                  />
                </div>
                <div>
                  <label className="text-[11px] text-text-dim block mb-1">{t('label.color')}</label>
                  <input
                    className="w-full bg-surface-3 border border-border rounded px-2.5 py-2 text-xs text-text font-mono outline-none focus:border-cyan"
                    value={langColor}
                    onChange={e => setLangColor(e.target.value)}
                    placeholder="#00ADD8"
                  />
                </div>
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.icon')}</label>
                <input
                  className="w-full bg-surface-3 border border-border rounded px-2.5 py-2 text-xs text-text font-mono outline-none focus:border-cyan"
                  value={icon}
                  onChange={e => setIcon(e.target.value)}
                  placeholder="Zap"
                />
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.iconGradient')}</label>
                <input
                  className="w-full bg-surface-3 border border-border rounded px-2.5 py-2 text-xs text-text font-mono outline-none focus:border-cyan"
                  value={iconGradient}
                  onChange={e => setIconGradient(e.target.value)}
                  placeholder="linear-gradient(...)"
                />
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.category')}</label>
                <select
                  className="w-full bg-surface-3 border border-border rounded px-2.5 py-2 text-xs text-text font-mono outline-none focus:border-cyan"
                  value={categoryId}
                  onChange={e => setCategoryId(e.target.value)}
                >
                  <option value="">{t('label.none')}</option>
                  {categories.map(c => (
                    <option key={c.id} value={c.id}>{c.label}</option>
                  ))}
                </select>
              </div>
              <label className="flex items-center gap-2 cursor-pointer text-xs text-text-dim">
                <input type="checkbox" checked={featured} onChange={e => setFeatured(e.target.checked)} className="accent-cyan" />
                Featured
              </label>
            </div>
          </div>

          <div className="bg-surface-2 border border-border rounded-lg p-4">
            <h3 className="text-xs font-bold text-text mb-3 flex items-center gap-2">
              <Tag className="w-3 h-3 text-green" /> Tags
            </h3>
            <div className="flex flex-wrap gap-1.5">
              {tags.map(t => (
                <button
                  key={t.id}
                  onClick={() => toggleTag(t.id)}
                  className={`px-2 py-1 text-[10px] rounded border font-mono cursor-pointer transition-all ${
                    tagIds.includes(t.id)
                      ? 'bg-cyan/20 border-cyan/40 text-cyan'
                      : 'bg-surface-3 border-border text-text-dim hover:text-text'
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  ArrowLeft, Save, Check, X, Tag, Plus, Trash2,
} from 'lucide-react';
import {
  fetchAdminProjectByID, createAdminProject, updateAdminProject,
  fetchAdminTags, fetchAdminCategories,
} from '../../services/adminApi';
import type { AdminTagItem, AdminCategory, AdminProjectLink } from '../../types/admin';
import { useI18n } from '../../i18n/LocaleProvider';

/** 项目表单的字段集合：与 DtoCreateProjectRequest / DtoUpdateProjectRequest 对应。 */
interface ProjectForm {
  name: string;
  slug: string;
  description: string;
  stars: number;
  language: string;
  langColor: string;
  icon: string;
  iconGradient: string;
  featured: boolean;
  categoryId: string;
  tagIds: string[];
  links: AdminProjectLink[];
}

const EMPTY_FORM: ProjectForm = {
  name: '',
  slug: '',
  description: '',
  stars: 0,
  language: '',
  langColor: '',
  icon: '',
  iconGradient: '',
  featured: false,
  categoryId: '',
  tagIds: [],
  links: [{ label: '', url: '' }],
};

export default function ProjectEditor() {
  const { t } = useI18n();
  const { id } = useParams();
  const navigate = useNavigate();
  const navTo = (path: string) => navigate(path);
  const isEdit = Boolean(id);

  const [form, setForm] = useState<ProjectForm>(EMPTY_FORM);

  const [tags, setTags] = useState<AdminTagItem[]>([]);
  const [categories, setCategories] = useState<AdminCategory[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState('');
  const [msgOk, setMsgOk] = useState(false);

  /** 更新单个字段；字段名与 ProjectForm 绑定，写错名字会在编译期报错。 */
  const update = <K extends keyof ProjectForm>(key: K, value: ProjectForm[K]) => {
    setForm(prev => ({ ...prev, [key]: value }));
  };

  useEffect(() => {
    Promise.all([
      fetchAdminTags({ page_size: 100 }),
      fetchAdminCategories(),
      id ? fetchAdminProjectByID(id) : Promise.resolve(null),
    ]).then(([tagData, catData, project]) => {
      setTags(tagData.list);
      setCategories(catData);
      if (project) {
        setForm({
          name: project.name,
          slug: project.slug,
          description: project.description,
          stars: project.stars,
          language: project.language,
          langColor: project.lang_color,
          icon: project.icon,
          iconGradient: project.icon_gradient,
          featured: project.featured,
          categoryId: project.category_id,
          tagIds: project.tags.map(t => t.id),
          links: project.links.length > 0 ? project.links : [{ label: '', url: '' }],
        });
      }
    }).finally(() => setLoading(false));
  }, [id]);

  const toggleTag = (tid: string) => {
    setForm(prev => ({
      ...prev,
      tagIds: prev.tagIds.includes(tid)
        ? prev.tagIds.filter(t => t !== tid)
        : [...prev.tagIds, tid],
    }));
  };

  const updateLink = (idx: number, field: 'label' | 'url', value: string) => {
    setForm(prev => ({
      ...prev,
      links: prev.links.map((l, i) => i === idx ? { ...l, [field]: value } : l),
    }));
  };

  const addLink = () => {
    setForm(prev => ({ ...prev, links: [...prev.links, { label: '', url: '' }] }));
  };

  const removeLink = (idx: number) => {
    setForm(prev => ({ ...prev, links: prev.links.filter((_, i) => i !== idx) }));
  };

  const handleSave = async () => {
    if (!form.name.trim()) {
      setMsg(t('editor.nameRequired'));
      setMsgOk(false);
      return;
    }
    setSaving(true);
    setMsg('');
    try {
      // 字段映射集中在这里：界面用 camelCase，契约用 snake_case。
      const body = {
        name: form.name,
        slug: form.slug,
        description: form.description,
        stars: form.stars,
        language: form.language,
        lang_color: form.langColor,
        icon: form.icon,
        icon_gradient: form.iconGradient,
        featured: form.featured,
        category_id: form.categoryId,
        tag_ids: form.tagIds,
        links: form.links.filter(l => l.label || l.url),
      };
      if (isEdit) {
        await updateAdminProject(id!, body);
        setMsg(t('editor.projectUpdated'));
      } else {
        const created = await createAdminProject(body);
        setMsg(t('editor.projectCreated'));
        navigate(`/admin/projects/edit/${created.id}`, { replace: true });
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
    <div className="w-full max-w-none space-y-6 fade-in">
      <div className="flex items-center justify-between">
        <div>
          <div className="flex items-center gap-3">
            <button onClick={() => navTo('/admin/projects')} className="text-text-dim hover:text-text p-1 cursor-pointer">
              <ArrowLeft className="w-4 h-4" />
            </button>
            <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
              {isEdit ? t('editor.editProject') : t('editor.newProject')}
            </h1>
          </div>
          <div className="text-xs text-text-dim mt-1 ml-8">
            <span className="text-purple">~</span>
            <span className="text-text-dim">/</span>
            <span className="text-cyan">content</span>
            <span className="text-text-dim">/</span>
            <span className="text-green">{form.slug || 'untitled'}</span>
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
            <Save className="w-3 h-3" /> {saving ? t('common.saving') : t('common.save')}
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 space-y-4">
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.name')} *</label>
            <input
              className="w-full bg-surface-3 border border-border rounded px-3 py-2.5 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={form.name}
              onChange={e => update('name', e.target.value)}
              placeholder="Project name..."
            />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="text-[11px] text-text-dim block mb-1">{t('label.slug')}</label>
              <input
                className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
                value={form.slug}
                onChange={e => update('slug', e.target.value)}
                placeholder="auto-generate"
              />
            </div>
            <div>
              <label className="text-[11px] text-text-dim block mb-1">{t('label.stars')}</label>
              <input
                type="number"
                className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
                value={form.stars}
                onChange={e => update('stars', Number(e.target.value))}
              />
            </div>
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.description')}</label>
            <textarea
              rows={4}
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors resize-none"
              value={form.description}
              onChange={e => update('description', e.target.value)}
              placeholder="Project description..."
            />
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.links')}</label>
            <div className="space-y-2">
              {form.links.map((link, i) => (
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
                    value={form.language}
                    onChange={e => update('language', e.target.value)}
                    placeholder="Go"
                  />
                </div>
                <div>
                  <label className="text-[11px] text-text-dim block mb-1">{t('label.color')}</label>
                  <input
                    className="w-full bg-surface-3 border border-border rounded px-2.5 py-2 text-xs text-text font-mono outline-none focus:border-cyan"
                    value={form.langColor}
                    onChange={e => update('langColor', e.target.value)}
                    placeholder="#00ADD8"
                  />
                </div>
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.icon')}</label>
                <input
                  className="w-full bg-surface-3 border border-border rounded px-2.5 py-2 text-xs text-text font-mono outline-none focus:border-cyan"
                  value={form.icon}
                  onChange={e => update('icon', e.target.value)}
                  placeholder="Zap"
                />
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.iconGradient')}</label>
                <input
                  className="w-full bg-surface-3 border border-border rounded px-2.5 py-2 text-xs text-text font-mono outline-none focus:border-cyan"
                  value={form.iconGradient}
                  onChange={e => update('iconGradient', e.target.value)}
                  placeholder="linear-gradient(...)"
                />
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.category')}</label>
                <select
                  className="w-full bg-surface-3 border border-border rounded px-2.5 py-2 text-xs text-text font-mono outline-none focus:border-cyan"
                  value={form.categoryId}
                  onChange={e => update('categoryId', e.target.value)}
                >
                  <option value="">{t('label.none')}</option>
                  {categories.map(c => (
                    <option key={c.id} value={c.id}>{c.label}</option>
                  ))}
                </select>
              </div>
              <label className="flex items-center gap-2 cursor-pointer text-xs text-text-dim">
                <input type="checkbox" checked={form.featured} onChange={e => update('featured', e.target.checked)} className="accent-cyan" />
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
                    form.tagIds.includes(t.id)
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

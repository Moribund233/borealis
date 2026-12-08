import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import MDEditor from '@uiw/react-md-editor';
import {
  ArrowLeft, Save, Check, X, Tag, Globe, Image,
} from 'lucide-react';
import {
  fetchAdminPostByID, createAdminPost, updateAdminPost,
  fetchAdminTags, fetchAdminCategories,
} from '../../services/adminApi';
import type { AdminTagItem, AdminCategory } from '../../types/admin';
import { useI18n } from '../../i18n/LocaleProvider';

/** 文章表单的字段集合：与 DtoCreatePostRequest / DtoUpdatePostRequest 一一对应。 */
interface PostForm {
  title: string;
  slug: string;
  num: string;
  excerpt: string;
  content: string;
  date: string;
  readTime: string;
  status: string;
  featured: boolean;
  topped: boolean;
  coverUrl: string;
  categoryId: string;
  tagIds: string[];
}

const EMPTY_FORM: PostForm = {
  title: '',
  slug: '',
  num: '',
  excerpt: '',
  content: '',
  date: '',
  readTime: '',
  status: 'draft',
  featured: false,
  topped: false,
  coverUrl: '',
  categoryId: '',
  tagIds: [],
};

export default function PostEditor() {
  const { t } = useI18n();
  const { id } = useParams();
  const navigate = useNavigate();
  const navTo = (path: string) => navigate(path);
  const isEdit = Boolean(id);

  const [form, setForm] = useState<PostForm>(EMPTY_FORM);

  const [tags, setTags] = useState<AdminTagItem[]>([]);
  const [categories, setCategories] = useState<AdminCategory[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState('');
  const [msgOk, setMsgOk] = useState(false);

  /** 更新单个字段；字段名与 PostForm 绑定，写错名字会在编译期报错。 */
  const update = <K extends keyof PostForm>(key: K, value: PostForm[K]) => {
    setForm(prev => ({ ...prev, [key]: value }));
  };

  useEffect(() => {
    Promise.all([
      fetchAdminTags({ page_size: 100 }),
      fetchAdminCategories(),
      id ? fetchAdminPostByID(id) : Promise.resolve(null),
    ]).then(([tagData, catData, post]) => {
      setTags(tagData.list);
      setCategories(catData);
      if (post) {
        setForm({
          title: post.title,
          slug: post.slug,
          num: post.num,
          excerpt: post.excerpt,
          content: post.content,
          date: post.date,
          readTime: post.read_time,
          status: post.status,
          featured: post.featured,
          topped: post.topped,
          coverUrl: post.cover_url,
          categoryId: post.category_id,
          tagIds: post.tags.map(t => t.id),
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

  const handleSave = async () => {
    if (!form.title.trim()) {
      setMsg(t('editor.titleRequired'));
      setMsgOk(false);
      return;
    }
    setSaving(true);
    setMsg('');
    try {
      // 字段映射集中在这里：界面用 camelCase，契约用 snake_case。
      const body = {
        title: form.title,
        slug: form.slug,
        num: form.num,
        excerpt: form.excerpt,
        content: form.content,
        date: form.date,
        read_time: form.readTime,
        status: form.status,
        featured: form.featured,
        topped: form.topped,
        cover_url: form.coverUrl,
        category_id: form.categoryId,
        tag_ids: form.tagIds,
      };
      if (isEdit) {
        await updateAdminPost(id!, body);
        setMsg(t('editor.postUpdated'));
      } else {
        const created = await createAdminPost(body);
        setMsg(t('editor.postCreated'));
        navigate(`/admin/posts/edit/${created.id}`, { replace: true });
      }
      setMsgOk(true);
    } catch (err) {
      setMsg(err instanceof Error ? err.message : t('editor.saveFailed'));
      setMsgOk(false);
    } finally {
      setSaving(false);
    }
  };

  /**
   * 编辑器高度跟视窗走：视窗越高一次能写的正文越多。
   *
   * 注意这两个 hook 必须留在 `if (loading) return` 之前——提前 return 会导致
   * 后续渲染少调用 hook，React 会直接抛 "Rendered more hooks than during the
   * previous render"。最低 420px，避免大屏上正文区只剩一条缝。
   */
  const [editorHeight, setEditorHeight] = useState(() =>
    Math.max(420, Math.round(window.innerHeight * 0.62)));

  useEffect(() => {
    const onResize = () => setEditorHeight(Math.max(420, Math.round(window.innerHeight * 0.62)));
    window.addEventListener('resize', onResize);
    return () => window.removeEventListener('resize', onResize);
  }, []);

  if (loading) {
    return <div className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</div>;
  }

  return (
    <div className="w-full max-w-none space-y-6 fade-in" data-color-mode="dark">
      <div className="flex items-center justify-between">
        <div>
          <div className="flex items-center gap-3">
            <button onClick={() => navTo('/admin/posts')} className="text-text-dim hover:text-text p-1 cursor-pointer">
              <ArrowLeft className="w-4 h-4" />
            </button>
            <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
              {isEdit ? t('editor.editPost') : t('editor.newPost')}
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

      {/* 正文区在小屏堆叠，xl 及以上把侧栏压到 320px、正文吃掉剩余宽度 */}
      <div className="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_320px] gap-6 items-start">
        <div className="space-y-4 min-w-0">
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.title')} *</label>
            <input
              className="w-full bg-surface-3 border border-border rounded px-3 py-2.5 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={form.title}
              onChange={e => update('title', e.target.value)}
              placeholder="Post title..."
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
              <label className="text-[11px] text-text-dim block mb-1">{t('label.num')}</label>
              <input
                className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
                value={form.num}
                onChange={e => update('num', e.target.value)}
                placeholder="042"
              />
            </div>
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.excerpt')}</label>
            <textarea
              rows={3}
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors resize-none"
              value={form.excerpt}
              onChange={e => update('excerpt', e.target.value)}
              placeholder="Brief summary..."
            />
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.content')}</label>
            <div className="border border-border rounded overflow-hidden">
              <MDEditor
                value={form.content}
                onChange={v => update('content', v || '')}
                height={editorHeight}
                preview="live"
              />
            </div>
          </div>
        </div>

        <div className="space-y-4">
          <div className="bg-surface-2 border border-border rounded-lg p-4">
            <h3 className="text-xs font-bold text-text mb-3 flex items-center gap-2">
              <Globe className="w-3 h-3 text-cyan" /> Status
            </h3>
            <select
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
              value={form.status}
              onChange={e => update('status', e.target.value)}
            >
              <option value="draft">{t('option.draft')}</option>
              <option value="published">{t('option.published')}</option>
              <option value="scheduled">{t('option.scheduled')}</option>
            </select>
            <div className="mt-3 space-y-2">
              <label className="flex items-center gap-2 cursor-pointer text-xs text-text-dim">
                <input type="checkbox" checked={form.featured} onChange={e => update('featured', e.target.checked)} className="accent-cyan" />
                Featured
              </label>
              <label className="flex items-center gap-2 cursor-pointer text-xs text-text-dim">
                <input type="checkbox" checked={form.topped} onChange={e => update('topped', e.target.checked)} className="accent-cyan" />
                Pinned
              </label>
            </div>
          </div>

          <div className="bg-surface-2 border border-border rounded-lg p-4">
            <h3 className="text-xs font-bold text-text mb-3">{t('label.meta')}</h3>
            <div className="space-y-3">
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.date')}</label>
                <input
                  type="date"
                  className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
                  value={form.date}
                  onChange={e => update('date', e.target.value)}
                />
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.readTime')}</label>
                <input
                  className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
                  value={form.readTime}
                  onChange={e => update('readTime', e.target.value)}
                  placeholder="12 min"
                />
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.category')}</label>
                <select
                  className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
                  value={form.categoryId}
                  onChange={e => update('categoryId', e.target.value)}
                >
                  <option value="">{t('label.none')}</option>
                  {categories.map(c => (
                    <option key={c.id} value={c.id}>{c.label}</option>
                  ))}
                </select>
              </div>
            </div>
          </div>

          <div className="bg-surface-2 border border-border rounded-lg p-4">
            <h3 className="text-xs font-bold text-text mb-3 flex items-center gap-2">
              <Image className="w-3 h-3 text-purple" /> Cover
            </h3>
            <input
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
              value={form.coverUrl}
              onChange={e => update('coverUrl', e.target.value)}
              placeholder="https://..."
            />
            {form.coverUrl && (
              <img src={form.coverUrl} alt="cover" className="mt-2 w-full h-24 object-cover rounded border border-border" />
            )}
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

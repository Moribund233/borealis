import { useEffect, useState } from 'react';
import { useParams, useNavigate, useSearchParams } from 'react-router-dom';
import MDEditor from '@uiw/react-md-editor';
import {
  ArrowLeft, Save, Check, X, Tag, Globe, Image,
} from 'lucide-react';
import {
  fetchAdminPostByID, createAdminPost, updateAdminPost,
  fetchAdminTags, fetchCategories,
} from '../../services/adminApi';
import type { AdminTagItem, AdminCategory } from '../../services/adminApi';
import { useI18n } from '../../i18n/LocaleProvider';

export default function PostEditor() {
  const { t } = useI18n();
  const { id } = useParams();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const token = searchParams.get('token') || '';
  const navTo = (path: string) => navigate(`${path}${token ? `?token=${token}` : ''}`);
  const isEdit = Boolean(id);

  const [title, setTitle] = useState('');
  const [slug, setSlug] = useState('');
  const [num, setNum] = useState('');
  const [excerpt, setExcerpt] = useState('');
  const [content, setContent] = useState('');
  const [date, setDate] = useState('');
  const [readTime, setReadTime] = useState('');
  const [status, setStatus] = useState('draft');
  const [featured, setFeatured] = useState(false);
  const [topped, setTopped] = useState(false);
  const [coverUrl, setCoverUrl] = useState('');
  const [categoryId, setCategoryId] = useState('');
  const [tagIds, setTagIds] = useState<string[]>([]);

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
      id ? fetchAdminPostByID(id) : Promise.resolve(null),
    ]).then(([tagData, catData, post]) => {
      setTags(tagData.list);
      setCategories(catData);
      if (post) {
        setTitle(post.title);
        setSlug(post.slug);
        setNum(post.num);
        setExcerpt(post.excerpt);
        setContent(post.content);
        setDate(post.date);
        setReadTime(post.read_time);
        setStatus(post.status);
        setFeatured(post.featured);
        setTopped(post.topped);
        setCoverUrl(post.cover_url);
        setCategoryId(post.category_id);
        setTagIds(post.tags.map(t => t.id));
      }
    }).finally(() => setLoading(false));
  }, [id]);

  const toggleTag = (tid: string) => {
    setTagIds(prev => prev.includes(tid) ? prev.filter(t => t !== tid) : [...prev, tid]);
  };

  const handleSave = async () => {
    if (!title.trim()) {
      setMsg(t('editor.titleRequired'));
      setMsgOk(false);
      return;
    }
    setSaving(true);
    setMsg('');
    try {
      const body = {
        title, slug, num, excerpt, content, date, read_time: readTime,
        status, featured, topped, cover_url: coverUrl,
        category_id: categoryId, tag_ids: tagIds,
      };
      if (isEdit) {
        await updateAdminPost(id!, body);
        setMsg(t('editor.postUpdated'));
      } else {
        const created = await createAdminPost(body);
        setMsg(t('editor.postCreated'));
        navigate(`/admin/posts/edit/${created.id}?token=${token}`, { replace: true });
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
    <div className="max-w-4xl space-y-6 fade-in" data-color-mode="dark">
      <div className="flex items-center justify-between">
        <div>
          <div className="flex items-center gap-3">
            <button onClick={() => navTo('/admin/posts')} className="text-text-dim hover:text-text p-1 cursor-pointer">
              <ArrowLeft className="w-4 h-4" />
            </button>
            <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent">
              {isEdit ? 'edit post' : 'new post'}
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
            <label className="text-[11px] text-text-dim block mb-1">{t('label.title')} *</label>
            <input
              className="w-full bg-surface-3 border border-border rounded px-3 py-2.5 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
              value={title}
              onChange={e => setTitle(e.target.value)}
              placeholder="Post title..."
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
              <label className="text-[11px] text-text-dim block mb-1">{t('label.num')}</label>
              <input
                className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors"
                value={num}
                onChange={e => setNum(e.target.value)}
                placeholder="042"
              />
            </div>
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.excerpt')}</label>
            <textarea
              rows={3}
              className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan transition-colors resize-none"
              value={excerpt}
              onChange={e => setExcerpt(e.target.value)}
              placeholder="Brief summary..."
            />
          </div>
          <div>
            <label className="text-[11px] text-text-dim block mb-1">{t('label.content')}</label>
            <div className="border border-border rounded overflow-hidden">
              <MDEditor
                value={content}
                onChange={v => setContent(v || '')}
                height={500}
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
              value={status}
              onChange={e => setStatus(e.target.value)}
            >
              <option value="draft">{t('option.draft')}</option>
              <option value="published">{t('option.published')}</option>
              <option value="scheduled">{t('option.scheduled')}</option>
            </select>
            <div className="mt-3 space-y-2">
              <label className="flex items-center gap-2 cursor-pointer text-xs text-text-dim">
                <input type="checkbox" checked={featured} onChange={e => setFeatured(e.target.checked)} className="accent-cyan" />
                Featured
              </label>
              <label className="flex items-center gap-2 cursor-pointer text-xs text-text-dim">
                <input type="checkbox" checked={topped} onChange={e => setTopped(e.target.checked)} className="accent-cyan" />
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
                  value={date}
                  onChange={e => setDate(e.target.value)}
                />
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.readTime')}</label>
                <input
                  className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
                  value={readTime}
                  onChange={e => setReadTime(e.target.value)}
                  placeholder="12 min"
                />
              </div>
              <div>
                <label className="text-[11px] text-text-dim block mb-1">{t('label.category')}</label>
                <select
                  className="w-full bg-surface-3 border border-border rounded px-3 py-2 text-sm text-text font-mono outline-none focus:border-cyan"
                  value={categoryId}
                  onChange={e => setCategoryId(e.target.value)}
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
              value={coverUrl}
              onChange={e => setCoverUrl(e.target.value)}
              placeholder="https://..."
            />
            {coverUrl && (
              <img src={coverUrl} alt="cover" className="mt-2 w-full h-24 object-cover rounded border border-border" />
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

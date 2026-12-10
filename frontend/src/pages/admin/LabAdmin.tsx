import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import {
  ArrowLeft, Upload, Check, X, Eye, EyeOff, Trash2, FlaskConical, Paperclip,
} from 'lucide-react';
import {
  fetchAdminLabApps, uploadAdminLabApp, updateAdminLabApp, deleteAdminLabApp,
} from '../../services/adminApi';
import type { AdminLabAppItem } from '../../types/admin';
import LoadError from '../../components/ui/LoadError';
import { useI18n } from '../../i18n/LocaleProvider';

/**
 * 实验室应用管理页：上传、启用/停用、删除。
 *
 * 上传与删除在后端只对 owner 开放，editor 调用会拿到 403——页面不做角色判断，
 * 因为前端拿不到权威角色信息，按角色隐藏按钮只会制造「看不到却打得通」的假象。
 * 真正的边界在路由上（见 router.go 的 owner 分组）。
 */
export default function LabAdmin() {
  const { t } = useI18n();
  const navigate = useNavigate();
  const qc = useQueryClient();

  const {
    data, isLoading, isError, error, refetch,
  } = useQuery({ queryKey: ['admin-lab-apps'], queryFn: () => fetchAdminLabApps() });

  const [file, setFile] = useState<File | null>(null);
  const [name, setName] = useState('');
  const [slug, setSlug] = useState('');
  const [description, setDescription] = useState('');
  const [msg, setMsg] = useState<{ text: string; ok: boolean } | null>(null);

  const invalidate = () => {
    qc.invalidateQueries({ queryKey: ['admin-lab-apps'] });
    // 前台列表用的是另一个 query key，启用状态变化必须一并失效。
    qc.invalidateQueries({ queryKey: ['lab-apps'] });
  };

  const uploadMut = useMutation({
    mutationFn: () => uploadAdminLabApp({
      file: file as File,
      name,
      slug: slug || undefined,
      description: description || undefined,
    }),
    onSuccess: () => {
      setMsg({ text: t('labAdmin.uploaded'), ok: true });
      setFile(null);
      setName('');
      setSlug('');
      setDescription('');
      invalidate();
    },
    onError: (err) => {
      setMsg({ text: err instanceof Error ? err.message : t('labAdmin.uploadFailed'), ok: false });
    },
  });

  const toggleMut = useMutation({
    mutationFn: (app: AdminLabAppItem) => updateAdminLabApp(app.id, { enabled: !app.enabled }),
    onSuccess: invalidate,
    onError: (err) => {
      setMsg({ text: err instanceof Error ? err.message : t('labAdmin.updateFailed'), ok: false });
    },
  });

  const deleteMut = useMutation({
    mutationFn: (id: string) => deleteAdminLabApp(id),
    onSuccess: () => {
      setMsg({ text: t('labAdmin.deleted'), ok: true });
      invalidate();
    },
    onError: (err) => {
      setMsg({ text: err instanceof Error ? err.message : t('labAdmin.deleteFailed'), ok: false });
    },
  });

  const handleUpload = (e: React.FormEvent) => {
    e.preventDefault();
    setMsg(null);
    if (!file || !name.trim()) return;
    uploadMut.mutate();
  };

  const apps = data?.list ?? [];

  if (isError) {
    return <LoadError error={error} onRetry={() => refetch()} what="lab apps" />;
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
              lab
            </h1>
          </div>
          <div className="text-xs text-text-dim mt-1 ml-8">
            <span className="text-purple">~</span>
            <span className="text-text-dim">/</span>
            <span className="text-cyan">apps</span>
            <span className="text-text-dim">/</span>
            <span className="text-green">wasm.zip</span>
          </div>
        </div>
        {msg && (
          <span className={`flex items-center gap-1 text-xs ${msg.ok ? 'text-green' : 'text-red'}`}>
            {msg.ok ? <Check className="w-3 h-3" /> : <X className="w-3 h-3" />}
            {msg.text}
          </span>
        )}
      </div>

      {/* 上传表单 */}
      <form onSubmit={handleUpload} className="bg-surface-2 border border-border rounded-lg p-5 space-y-3">
        <div className="flex items-center gap-2 text-xs text-text-dim">
          <FlaskConical className="w-3.5 h-3.5 text-purple" />
          {t('labAdmin.uploadHint')}
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <label className="block">
            <span className="text-[11px] text-text-dim">{t('label.name')}</span>
            <input
              value={name}
              onChange={e => setName(e.target.value)}
              className="mt-1 w-full bg-surface-3 border border-border rounded px-2.5 py-1.5 text-[13px] text-text font-mono outline-none focus:border-cyan/50"
              required
            />
          </label>
          <label className="block">
            <span className="text-[11px] text-text-dim">{t('labAdmin.slug')}</span>
            <input
              value={slug}
              onChange={e => setSlug(e.target.value)}
              placeholder="chat-room"
              className="mt-1 w-full bg-surface-3 border border-border rounded px-2.5 py-1.5 text-[13px] text-text font-mono outline-none focus:border-cyan/50"
            />
            <span className="text-[10px] text-text-dim mt-1 block">{t('labAdmin.slugHint')}</span>
          </label>
          <label className="block md:col-span-2">
            <span className="text-[11px] text-text-dim">{t('label.description')}</span>
            <input
              value={description}
              onChange={e => setDescription(e.target.value)}
              className="mt-1 w-full bg-surface-3 border border-border rounded px-2.5 py-1.5 text-[13px] text-text font-mono outline-none focus:border-cyan/50"
            />
          </label>
        </div>

        <div className="flex items-center gap-3 flex-wrap">
          {/* 原生 file input 的"选择文件 / 未选择任何文件"是浏览器内建文案：
              既无法翻译，也无法套用终端风格。这里把 input 视觉隐藏，
              用 label 做按钮——点击 label 会转发到内部 input，行为不变。 */}
          <input
            id="lab-app-bundle"
            type="file"
            accept=".zip,application/zip"
            onChange={e => setFile(e.target.files?.[0] ?? null)}
            className="sr-only"
          />
          <label
            htmlFor="lab-app-bundle"
            className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] font-mono rounded border border-dashed border-border text-text-dim cursor-pointer transition-colors hover:border-cyan/50 hover:text-cyan"
          >
            <Paperclip className="w-3 h-3" />
            {t('labAdmin.chooseFile')}
          </label>

          {file ? (
            <span className="flex items-center gap-1.5 min-w-0 text-[11px] font-mono">
              <span className="text-cyan truncate max-w-[260px]">{file.name}</span>
              <span className="text-text-dim shrink-0">
                {(file.size / 1024).toFixed(0)} KB
              </span>
            </span>
          ) : (
            <span className="text-[11px] font-mono text-text-dim">
              {t('labAdmin.noFile')}
            </span>
          )}

          <button
            type="submit"
            disabled={!file || !name.trim() || uploadMut.isPending}
            className="flex items-center gap-1.5 px-4 py-2 text-xs rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed md:ml-auto"
          >
            <Upload className="w-3 h-3" />
            {uploadMut.isPending ? t('labAdmin.uploading') : t('labAdmin.upload')}
          </button>
        </div>
      </form>

      {/* 应用列表：卡片网格，与前台 /lab 的布局保持一致。
          一致不是为了好看——同一个应用在前后台出现的形态不同，会让人怀疑
          「这到底是不是同一个东西」。 */}
      {isLoading ? (
        <div className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</div>
      ) : apps.length === 0 ? (
        <div className="text-center py-12 text-text-dim text-sm">{t('labAdmin.empty')}</div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-3">
          {apps.map(app => (
            <div
              key={app.id}
              className={`flex flex-col gap-2 p-4 bg-surface-2 border rounded-lg transition-colors ${
                app.enabled ? 'border-border hover:border-cyan/40' : 'border-border/60'
              }`}
            >
              {/* 标题行 */}
              <div className="flex items-center gap-2 min-w-0">
                <FlaskConical className={`w-4 h-4 shrink-0 ${app.enabled ? 'text-cyan' : 'text-text-dim'}`} />
                <span className={`font-sans text-[13px] font-bold truncate ${app.enabled ? 'text-text' : 'text-text-dim'}`}>
                  {app.name}
                </span>
                {!app.enabled && (
                  <span className="ml-auto shrink-0 text-[9px] font-mono px-1.5 py-0.5 rounded bg-surface-3 text-text-dim">
                    {t('labAdmin.disabled')}
                  </span>
                )}
              </div>

              {/* 描述：固定两行高度，避免不同长度的描述把卡片撑得参差不齐 */}
              <div className="text-[11px] text-text-dim leading-relaxed line-clamp-2 min-h-[2.4em]">
                {app.description || t('lab.noDescription')}
              </div>

              {/* 元信息 */}
              <div className="flex items-center gap-2 flex-wrap text-[10px] font-mono text-text-dim mt-auto pt-1">
                <code className="bg-surface-3 px-1.5 py-0.5 rounded">/{app.slug}</code>
                {app.go_version && <span>{app.go_version}</span>}
                <span>{(app.size / 1024).toFixed(0)} KB</span>
              </div>

              {/* 操作 */}
              <div className="flex items-center gap-1.5 pt-1.5 border-t border-border/60">
                <button
                  onClick={() => toggleMut.mutate(app)}
                  disabled={toggleMut.isPending}
                  className={`flex items-center justify-center gap-1 flex-1 px-2 py-1 rounded text-[11px] border transition-colors cursor-pointer disabled:opacity-50 ${
                    app.enabled
                      ? 'border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20'
                      : 'border-border text-text-dim hover:border-cyan hover:text-cyan'
                  }`}
                  // 按钮文字描述「点击后会发生什么」，而不是「当前是什么状态」：
                  // 状态已经由标题行的「已停用」徽标表达，再让按钮重复一遍状态，
                  // 启用中的应用配一个写着「已启用」的按钮，点下去全部消失，
                  // 这在后台编辑界面上是纯粹的困惑。
                  title={app.enabled ? t('labAdmin.disable') : t('labAdmin.enable')}
                >
                  {app.enabled ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
                  {app.enabled ? t('labAdmin.disable') : t('labAdmin.enable')}
                </button>

                <button
                  onClick={() => {
                    if (window.confirm(t('labAdmin.deleteConfirm', { name: app.name }))) {
                      deleteMut.mutate(app.id);
                    }
                  }}
                  disabled={deleteMut.isPending}
                  className="flex items-center justify-center gap-1 px-2.5 py-1 rounded text-[11px] border border-red/30 text-red hover:bg-red/10 transition-colors cursor-pointer disabled:opacity-50"
                  title={t('labAdmin.delete')}
                >
                  <Trash2 className="w-3 h-3" />
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

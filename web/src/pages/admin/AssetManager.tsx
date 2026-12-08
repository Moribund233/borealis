import { useEffect, useState, useRef, useCallback } from 'react';
import {
  Upload, Trash2, Image as ImageIcon, File, Film, Music, Archive,
} from 'lucide-react';
import {
  fetchAdminAssets, uploadAdminAssets, deleteAdminAsset, fetchAdminAssetRefs, updateAdminAssetKind,
} from '../../services/adminApi';
import type { AdminAssetPagination, AdminAssetItem, AdminAssetRefs } from '../../services/adminApi';
import { useI18n } from '../../i18n/LocaleProvider';

const MIME_ICON: Record<string, React.ReactNode> = {
  image: <ImageIcon className="w-8 h-8 text-cyan" />,
  video: <Film className="w-8 h-8 text-purple" />,
  audio: <Music className="w-8 h-8 text-green" />,
  application: <Archive className="w-8 h-8 text-yellow" />,
};

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function mimeCategory(mime: string): string {
  if (mime.startsWith('image/')) return 'image';
  if (mime.startsWith('video/')) return 'video';
  if (mime.startsWith('audio/')) return 'audio';
  return 'application';
}

export default function AssetManager() {
  const { t } = useI18n();
  const fileRef = useRef<HTMLInputElement>(null);
  const [data, setData] = useState<AdminAssetPagination | null>(null);
  const [loading, setLoading] = useState(true);
  const [uploading, setUploading] = useState(false);
  const [page, setPage] = useState(1);
  // 删除确认：先拉取引用列表，再让用户决定是否删除。
  const [deleteTarget, setDeleteTarget] = useState<AdminAssetItem | null>(null);
  const [deleteRefs, setDeleteRefs] = useState<AdminAssetRefs | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetchAdminAssets(page);
      setData(res);
    } finally {
      setLoading(false);
    }
  }, [page]);

  useEffect(() => { load(); }, [load]);

  const handleUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (!files || files.length === 0) return;
    setUploading(true);
    try {
      await uploadAdminAssets(Array.from(files));
      load();
    } catch (err) {
      alert(err instanceof Error ? err.message : t('asset.uploadFailed'));
    } finally {
      setUploading(false);
      if (fileRef.current) fileRef.current.value = '';
    }
  };

  const confirmDeleteDialog = async (asset: AdminAssetItem) => {
    setDeleteTarget(asset);
    setDeleteRefs(null);
    try {
      setDeleteRefs(await fetchAdminAssetRefs(asset.id));
    } catch {
      setDeleteRefs({ asset_id: asset.id, url: asset.url, total: 0, list: [] });
    }
  };

  const handleDelete = async () => {
    if (!deleteTarget) return;
    await deleteAdminAsset(deleteTarget.id);
    setDeleteTarget(null);
    setDeleteRefs(null);
    load();
  };

  const handleToggleKind = async (asset: AdminAssetItem) => {
    await updateAdminAssetKind(asset.id, asset.kind === 'wallpaper' ? 'general' : 'wallpaper');
    load();
  };

  const refName = (kind: string) => {
    if (kind === 'post') return t('asset.refPost');
    if (kind === 'project') return t('asset.refProject');
    if (kind === 'site') return t('asset.refSite');
    return kind;
  };

  const totalPages = data ? Math.ceil(data.total / data.size) : 1;

  return (
    <div className="max-w-full space-y-5 fade-in">
      <div className="flex items-start justify-between gap-5 flex-wrap">
        <div>
          <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent leading-tight">
            ls -la ./uploads/
          </h1>
          <div className="text-xs text-text-dim mt-1">
            <span className="text-purple">pwd</span> = <span className="text-green">~/uploads</span>{' '}
            <span className="text-text-dim">|</span>{' '}
            <span className="text-cyan">wc -l</span> = <span className="text-yellow">{data?.total ?? '...'}</span>
          </div>
        </div>
        <div className="flex items-center gap-3">
          {uploading && <span className="text-xs text-cyan">{t('asset.uploading')}</span>}
          <input ref={fileRef} type="file" multiple onChange={handleUpload} className="hidden" />
          <button
            onClick={() => fileRef.current?.click()}
            disabled={uploading}
            className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer disabled:opacity-50"
          >
            <Upload className="w-3 h-3" /> Upload
          </button>
        </div>
      </div>

      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-3">
        {loading ? (
          <div className="col-span-full text-center py-12 text-text-dim text-sm">{t('common.loading')}</div>
        ) : data?.list.length === 0 ? (
          <div className="col-span-full text-center py-12 text-text-dim text-sm">{t('empty.assets')}</div>
        ) : (
          data?.list.map(asset => {
            const cat = mimeCategory(asset.mime_type);
            const isImage = cat === 'image';
            return (
              <div key={asset.id} className="group bg-surface-2 border border-border rounded-lg overflow-hidden hover:border-cyan/30 transition-all">
                <div className="h-28 bg-surface-3 flex items-center justify-center overflow-hidden relative">
                  {isImage ? (
                    <img src={asset.url} alt={asset.file_name} className="w-full h-full object-cover" />
                  ) : (
                    MIME_ICON[cat] || <File className="w-8 h-8 text-text-dim" />
                  )}
                  <button
                    onClick={() => confirmDeleteDialog(asset)}
                    className="absolute top-1.5 right-1.5 p-1 rounded bg-black/50 text-text-bright/80 hover:text-red opacity-0 group-hover:opacity-100 transition-all cursor-pointer"
                    title={t('action.delete')}
                  >
                    <Trash2 className="w-3 h-3" />
                  </button>
                </div>
                <div className="px-2.5 py-2">
                  <div className="text-[11px] text-text truncate" title={asset.file_name}>{asset.file_name}</div>
                  <div className="flex items-center justify-between text-[10px] text-text-dim mt-1">
                    <span>{formatSize(asset.size)}</span>
                    <button
                      onClick={() => navigator.clipboard.writeText(asset.url)}
                      className="text-cyan hover:text-cyan/80 transition-colors cursor-pointer"
                      title={t('label.copyUrl')}
                    >
                      copy
                    </button>
                  </div>
                  <button
                    onClick={() => handleToggleKind(asset)}
                    className={`mt-1.5 w-full px-1.5 py-1 text-[10px] rounded border font-mono transition-colors cursor-pointer ${
                      asset.kind === 'wallpaper'
                        ? 'border-purple/40 bg-purple/10 text-purple hover:bg-purple/20'
                        : 'border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan'
                    }`}
                  >
                    {asset.kind === 'wallpaper' ? t('asset.makeGeneral') : t('asset.makeWallpaper')}
                  </button>
                </div>
              </div>
            );
          })
        )}
      </div>

      {data && totalPages > 1 && (
        <div className="flex items-center justify-between text-[11px] text-text-dim">
          <span>
            {t('common.showing', { shown: data.list.length, total: data.total })}
          </span>
          <div className="flex gap-1">
            <button onClick={() => setPage(p => Math.max(1, p - 1))} disabled={page <= 1}
              className="px-2 py-1 rounded border border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan text-[11px] font-mono disabled:opacity-30 cursor-pointer transition-all">
              {t('action.prev')}
            </button>
            <span className="px-2 py-1 text-text-dim">{page}/{totalPages}</span>
            <button onClick={() => setPage(p => Math.min(totalPages, p + 1))} disabled={page >= totalPages}
              className="px-2 py-1 rounded border border-border bg-transparent text-text-dim hover:border-cyan hover:text-cyan text-[11px] font-mono disabled:opacity-30 cursor-pointer transition-all">
              {t('action.next')}
            </button>
          </div>
        </div>
      )}

      {/* 删除确认：展示资源引用，避免误删被文章/项目引用的图片 */}
      {deleteTarget && (
        <div className="fixed inset-0 z-[9996] flex items-center justify-center bg-black/70 backdrop-blur-sm p-4"
          onClick={e => { if (e.target === e.currentTarget) setDeleteTarget(null); }}>
          <div className="w-full max-w-md bg-surface-2 border border-border rounded-lg p-5 font-mono text-xs" role="dialog" aria-label={t('action.delete')}
            style={{ background: 'rgb(var(--surface-2))' }}>
            <div className="text-sm font-bold text-text mb-3">{t('action.delete')}: {deleteTarget.file_name}</div>
            {deleteRefs === null ? (
              <div className="text-text-dim py-4">{t('common.loading')}</div>
            ) : (
              <>
                <div className={`mb-3 ${deleteRefs.total > 0 ? 'text-yellow' : 'text-green'}`}>
                  {deleteRefs.total > 0
                    ? t('asset.refs', { count: deleteRefs.total })
                    : t('asset.noRefs')}
                </div>
                {deleteRefs.total > 0 && (
                  <ul className="mb-4 max-h-40 overflow-y-auto space-y-1 border border-border rounded p-2">
                    {deleteRefs.list.map((ref, i) => (
                      <li key={`${ref.kind}-${ref.id}-${i}`} className="flex gap-2 text-text-dim">
                        <span className="text-purple shrink-0">{refName(ref.kind)}</span>
                        <span className="truncate">{ref.title || ref.id}</span>
                      </li>
                    ))}
                  </ul>
                )}
              </>
            )}
            <div className="flex justify-end gap-2 mt-2">
              <button onClick={() => setDeleteTarget(null)}
                className="px-3 py-1.5 rounded border border-border text-text-dim hover:border-cyan hover:text-cyan cursor-pointer">
                {t('common.cancel')}
              </button>
              <button onClick={handleDelete} disabled={deleteRefs === null}
                className="px-3 py-1.5 rounded border border-red/40 bg-red/10 text-red hover:bg-red/20 cursor-pointer disabled:opacity-50">
                {t('action.delete')}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

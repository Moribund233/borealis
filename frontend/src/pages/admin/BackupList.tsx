import { useEffect, useState, useCallback } from 'react';
import {
  Database, Download, Trash2, Plus, RefreshCw, RotateCcw,
} from 'lucide-react';
import {
  fetchAdminBackups, createAdminBackup, deleteAdminBackup, exportAdminJSON, restoreAdminBackup,
  downloadAdminBackup,
} from '../../services/adminApi';
import type { AdminBackupItem } from '../../types/admin';
import { useI18n } from '../../i18n/LocaleProvider';

export default function BackupList() {
  const { t } = useI18n();
  const [backups, setBackups] = useState<AdminBackupItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [restoreTarget, setRestoreTarget] = useState<string | null>(null);
  const [restoring, setRestoring] = useState(false);
  const [restoreMsg, setRestoreMsg] = useState('');
  const [restoreOk, setRestoreOk] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetchAdminBackups();
      setBackups(res);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { load(); }, [load]);

  const handleCreate = async () => {
    setCreating(true);
    try {
      await createAdminBackup();
      load();
    } finally {
      setCreating(false);
    }
  };

  const handleDelete = async (fileName: string) => {
    await deleteAdminBackup(fileName);
    load();
  };

  const handleRestore = async () => {
    if (!restoreTarget || restoring) return;
    setRestoring(true);
    setRestoreMsg('');
    setRestoreOk(true);
    try {
      const res = await restoreAdminBackup(restoreTarget);
      setRestoreMsg(t('backup.restored', { name: res.restoredFrom, safety: res.safetyBackup }));
      setRestoreOk(true);
      setRestoreTarget(null);
      load();
    } catch (err) {
      setRestoreMsg(err instanceof Error ? err.message : t('backup.restoreFailed'));
      setRestoreOk(false);
    } finally {
      setRestoring(false);
    }
  };

  const formatSize = (bytes: number) => {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  };

  return (
    <div className="max-w-full space-y-5 fade-in">
      <div className="flex items-start justify-between gap-5 flex-wrap">
        <div>
          <h1 className="text-[26px] font-bold bg-gradient-to-r from-cyan via-purple to-pink bg-clip-text text-transparent leading-tight">
            ls -la ./var/backups/
          </h1>
          <div className="text-xs text-text-dim mt-1">
            <span className="text-purple">pwd</span> = <span className="text-green">~/var/backups</span>{' '}
            <span className="text-text-dim">|</span>{' '}
            <span className="text-cyan">wc -l</span> = <span className="text-yellow">{backups.length}</span>
          </div>
        </div>
      </div>

      <div className="flex items-center gap-3 px-4 py-3 bg-surface-2 border border-border rounded-lg flex-wrap">
        <button
          onClick={handleCreate}
          disabled={creating}
          className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all font-mono cursor-pointer disabled:opacity-50"
        >
          {creating ? <RefreshCw className="w-3 h-3 animate-spin" /> : <Plus className="w-3 h-3" />}
          {creating ? t('backup.creating') : t('backup.create')}
        </button>
        <button
          onClick={() => {
            // 导出是带鉴权的 blob 下载，失败必须让管理员看见，不能静默吞掉。
            exportAdminJSON().catch(err => {
              setRestoreOk(false);
              setRestoreMsg(err instanceof Error ? err.message : t('backup.restoreFailed'));
            });
          }}
          className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] rounded border border-purple/30 bg-purple/10 text-purple hover:bg-purple/20 transition-all font-mono cursor-pointer"
        >
          <Download className="w-3 h-3" /> {t('backup.exportJson')}
        </button>
        <div className="text-[11px] text-text-dim ml-auto">
          {t('backup.count', { count: backups.length })}
        </div>
      </div>

      <div className="bg-surface-2 border border-border rounded-lg overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full border-collapse">
            <thead>
              <tr className="bg-surface-3 border-b border-border">
                <th className="text-left px-3.5 py-2.5 text-text-dim uppercase tracking-wider font-normal label-meta">{t('label.file')}</th>
                <th className="text-left px-3.5 py-2.5 text-text-dim uppercase tracking-wider font-normal label-meta w-24">{t('label.size')}</th>
                <th className="text-left px-3.5 py-2.5 text-text-dim uppercase tracking-wider font-normal label-meta w-32">{t('label.created')}</th>
                <th className="text-right px-3.5 py-2.5 text-text-dim uppercase tracking-wider font-normal label-meta w-28">{t('label.actions')}</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={4} className="text-center py-12 text-text-dim text-sm">{t('common.loading')}</td></tr>
              ) : backups.length === 0 ? (
                <tr><td colSpan={4} className="text-center py-12 text-text-dim text-sm">{t('empty.backups')}</td></tr>
              ) : (
                backups.map(b => (
                  <tr key={b.fileName} className="border-b border-border/50 hover:bg-cyan/[0.03] transition-colors">
                    <td className="px-3.5 py-3 align-middle">
                      <div className="flex items-center gap-2 text-sm text-text">
                        <Database className="w-3.5 h-3.5 text-text-dim" />
                        {b.fileName}
                      </div>
                    </td>
                    <td className="px-3.5 py-3 align-middle text-sm text-text-dim">
                      {formatSize(b.fileSize)}
                    </td>
                    <td className="px-3.5 py-3 align-middle text-sm text-text-dim">
                      {b.createdAt}
                    </td>
                    <td className="px-3.5 py-3 align-middle text-right">
                      <div className="flex gap-1 justify-end">
                        <button
                          onClick={() => setRestoreTarget(b.fileName)}
                          className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-purple hover:text-purple transition-all font-mono cursor-pointer"
                          title={t('backup.restore')}
                        >
                          <RotateCcw className="w-3 h-3" />
                        </button>
                        <button
                          onClick={() => downloadAdminBackup(b.fileName)}
                          className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-cyan hover:text-cyan transition-all font-mono cursor-pointer"
                        >
                          <Download className="w-3 h-3" />
                        </button>
                        <button
                          onClick={() => handleDelete(b.fileName)}
                          className="px-2 py-1 text-[10px] rounded border border-border bg-surface-3 text-text-dim hover:border-red hover:text-red transition-all font-mono cursor-pointer"
                        >
                          <Trash2 className="w-3 h-3" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {restoreTarget && (
        <div className="fixed inset-0 z-[9996] flex items-center justify-center bg-[var(--overlay)] backdrop-blur-sm p-4"
          onClick={e => { if (e.target === e.currentTarget) setRestoreTarget(null); }}>
          <div className="w-full max-w-md bg-surface-2 border border-border rounded-lg p-5 font-mono text-xs" role="dialog" aria-label={t('backup.restore')}
            style={{ background: 'rgb(var(--surface-2))' }}>
            <div className="text-sm font-bold text-text mb-3 flex items-center gap-2">
              <RotateCcw className="w-4 h-4 text-purple" /> {t('backup.restore')}
            </div>
            <p className="text-text-dim leading-relaxed mb-2">
              {t('backup.restoreConfirm', { name: restoreTarget })}
            </p>
            <div className="flex justify-end gap-2 mt-4">
              <button onClick={() => setRestoreTarget(null)}
                className="px-3 py-1.5 rounded border border-border text-text-dim hover:border-cyan hover:text-cyan cursor-pointer">
                {t('common.cancel')}
              </button>
              <button onClick={handleRestore} disabled={restoring}
                className="px-3 py-1.5 rounded border border-purple/40 bg-purple/10 text-purple hover:bg-purple/20 cursor-pointer disabled:opacity-50">
                {restoring ? t('common.loading') : t('backup.restore')}
              </button>
            </div>
          </div>
        </div>
      )}
      {restoreMsg && (
        <div className={`text-[11px] mt-2 ${restoreOk ? 'text-green' : 'text-red'}`}>{restoreMsg}</div>
      )}
    </div>
  );
}

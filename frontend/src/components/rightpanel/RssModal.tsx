import { useEffect, useState } from 'react';
import { Check, Copy, ExternalLink, Rss } from 'lucide-react';
import { useI18n } from '../../i18n/LocaleProvider';

/**
 * RSS 订阅浮层。
 *
 * 右侧社交栏的 RSS 图标不再直接跳到浏览器原生 XML 视图（那种白底页面会把人
 * 从终端主题里拽出去），而是弹出这张卡片：显示订阅地址、一键复制、以及打开
 * 原始 feed 的链接。机器消费的 /rss.xml 保持不变。
 */
export default function RssModal({ isOpen, onClose }: { isOpen: boolean; onClose: () => void }) {
  const { t } = useI18n();
  const [copied, setCopied] = useState(false);
  const [failed, setFailed] = useState(false);

  const feedUrl = `${window.location.origin}/rss.xml`;

  useEffect(() => {
    if (!isOpen) {
      setCopied(false);
      setFailed(false);
      return;
    }
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  const copy = async () => {
    // 现代 clipboard API 在非安全上下文/无权限时会挂起或拒绝，
    // 用 execCommand 兜底，保证一键复制在各类环境下都能工作。
    let ok = false;
    try {
      // 某些环境（headless/非安全上下文）里这个 Promise 既不 resolve 也不 reject，
      // 加超时避免把整个复制流程卡死。
      await Promise.race([
        navigator.clipboard.writeText(feedUrl),
        new Promise((_, reject) => setTimeout(() => reject(new Error('timeout')), 800)),
      ]);
      ok = true;
    } catch { /* 走兜底 */ }
    if (!ok) {
      try {
        const ta = document.createElement('textarea');
        ta.value = feedUrl;
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.select();
        ok = document.execCommand('copy');
        ta.remove();
      } catch { /* 都失败则提示手动复制 */ }
    }
    if (ok) {
      setCopied(true);
      setFailed(false);
      setTimeout(() => setCopied(false), 1800);
    } else {
      setFailed(true);
    }
  };

  return (
    <div
      className="fixed inset-0 z-[9998] flex items-center justify-center bg-[var(--overlay)] backdrop-blur-sm"
      onClick={e => { if (e.target === e.currentTarget) onClose(); }}
    >
      <div className="w-[480px] max-w-[92vw] bg-surface border border-border rounded-lg shadow-modal overflow-hidden">
        {/* 标题栏：与终端窗口一致的 mac 三点风格 */}
        <div className="flex items-center gap-2.5 px-4 py-2.5 bg-surface-2 border-b border-border">
          <button
            onClick={onClose}
            className="w-3 h-3 rounded-full bg-mac-red hover:brightness-110"
            aria-label={t('common.close')}
          />
          <div className="w-3 h-3 rounded-full bg-mac-yellow" />
          <div className="w-3 h-3 rounded-full bg-mac-green" />
          <div className="flex-1 text-center text-xs font-mono text-text-dim">{t('rss.modalTitle')}</div>
          <Rss className="w-3.5 h-3.5 text-cyan" />
        </div>

        <div className="p-5 space-y-4">
          <p className="text-xs text-text-dim leading-relaxed font-sans">{t('rss.desc')}</p>

          <div className="flex items-center gap-2">
            <code className="flex-1 min-w-0 px-3 py-2 bg-surface-3 border border-border rounded text-xs font-mono text-cyan truncate select-all">
              {feedUrl}
            </code>
            <button
              onClick={copy}
              className="flex items-center gap-1 px-3 py-2 bg-surface-3 border border-border rounded text-xs text-text-dim hover:text-cyan hover:border-cyan transition-all no-underline"
              title={t('rss.copy')}
            >
              {copied ? <Check className="w-3.5 h-3.5 text-green" /> : <Copy className="w-3.5 h-3.5" />}
              <span>{copied ? t('rss.copied') : t('rss.copy')}</span>
            </button>
          </div>

          {failed && <p className="text-[11px] text-red font-sans">{t('rss.copyFailed')}</p>}

          <div className="flex justify-end">
            <a
              href="/rss.xml"
              target="_blank"
              rel="noopener noreferrer"
              className="flex items-center gap-1.5 text-xs text-text-dim hover:text-cyan transition-colors no-underline"
            >
              <ExternalLink className="w-3.5 h-3.5" />
              {t('rss.openRaw')}
            </a>
          </div>
        </div>
      </div>
    </div>
  );
}

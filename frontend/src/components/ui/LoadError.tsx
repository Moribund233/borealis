import { TriangleAlert, RefreshCw } from 'lucide-react';
import { useI18n } from '../../i18n/LocaleProvider';

interface LoadErrorProps {
  /** 出错对象；用于展示后端返回的具体原因。 */
  error?: unknown;
  /** 重试回调，通常直接传 react-query 的 refetch。 */
  onRetry?: () => void;
  /** 可选的简短上下文，例如"文章列表"。 */
  what?: string;
}

/**
 * 数据加载失败态。
 *
 * 取数函数不再把失败伪装成空数据，各页面必须显式渲染错误态，否则接口挂掉时
 * 用户看到的是一片空白，无法判断是"没有内容"还是"服务不可用"。
 */
export default function LoadError({ error, onRetry, what }: LoadErrorProps) {
  const { t } = useI18n();
  const message = error instanceof Error ? error.message : String(error ?? '');

  return (
    <div className="border border-red/20 bg-red/5 rounded-lg p-5 font-mono text-xs">
      <div className="flex items-center gap-2 text-red font-bold mb-2">
        <TriangleAlert className="w-3.5 h-3.5" />
        {t('state.loadFailed')}
        {what ? <span className="text-text-dim font-normal">— {what}</span> : null}
      </div>
      {message && (
        <div className="text-text-dim mb-3 break-words">
          <span className="text-red">{'[!!]'}</span> {message}
        </div>
      )}
      {onRetry && (
        <button
          onClick={() => onRetry()}
          className="flex items-center gap-1.5 px-3 py-1.5 text-[11px] rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all cursor-pointer"
        >
          <RefreshCw className="w-3 h-3" /> {t('action.retry')}
        </button>
      )}
    </div>
  );
}

import { Component, Fragment, type ErrorInfo, type ReactNode } from 'react';

interface Props {
  children: ReactNode;
  /** 出现异常时展示的备用标题与提示。 */
  title?: string;
  hint?: string;
  /** 重置边界时如何处理：返回 true 表示要重新渲染子树。 */
  onReset?: () => void;
}

interface State {
  error: Error | null;
}

/**
 * 渲染错误边界。
 *
 * React 在渲染期抛出的异常会卸载整棵组件树，没有边界就是彻底白屏——用户既看不到
 * 出错信息，也没有任何恢复入口。这里接住异常并提供"重试"。
 *
 * 只捕获子树渲染/生命周期中的错误，不处理事件回调与异步代码里的异常
 * （那些由各自的 catch 处理）。
 */
export default class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo): void {
    // 保留完整栈信息，便于在控制台定位；生产环境可在此接入上报。
    console.error('[ErrorBoundary]', error, info.componentStack);
  }

  private handleReset = () => {
    this.setState({ error: null });
    this.props.onReset?.();
  };

  render(): ReactNode {
    const { error } = this.state;
    if (!error) return <Fragment>{this.props.children}</Fragment>;

    const title = this.props.title ?? 'RENDER ERROR';
    const hint = this.props.hint ?? '页面渲染时发生异常，可以尝试重试或返回首页。';

    return (
      <div className="min-h-[60vh] flex items-center justify-center p-8 font-mono">
        <div className="max-w-xl w-full border border-border rounded-lg bg-surface-2 p-6">
          <div className="flex items-center gap-2 text-red text-sm mb-3">
            <span className="text-purple">{'//'}</span>
            <span className="font-bold">{title}</span>
          </div>

          <div className="text-xs text-text-dim mb-2">{hint}</div>

          <pre className="text-[11px] text-red/80 bg-surface-3 border border-border rounded p-3 overflow-x-auto whitespace-pre-wrap break-words mb-4">
            {error.message || String(error)}
          </pre>

          <div className="flex gap-2">
            <button
              onClick={this.handleReset}
              className="px-3 py-1.5 text-[11px] rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all cursor-pointer"
            >
              retry
            </button>
            <a
              href="/"
              className="px-3 py-1.5 text-[11px] rounded border border-border bg-surface-3 text-text-dim hover:text-text transition-all"
            >
              home
            </a>
          </div>
        </div>
      </div>
    );
  }
}

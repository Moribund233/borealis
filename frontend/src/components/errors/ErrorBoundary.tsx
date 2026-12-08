import { Component, Fragment, type ErrorInfo, type ReactNode } from 'react';
import { TriangleAlert } from 'lucide-react';
import TerminalWindow from '../ui/TerminalWindow';

interface Props {
  children: ReactNode;
  /** 窗体标题，默认 crash.sh。 */
  title?: string;
  /** 出错时展示在窗体内的说明。 */
  hint?: string;
  onReset?: () => void;
}

interface State {
  error: Error | null;
  /** 重试次数：用于强制重挂子树，并判断重试是否已经无效。 */
  attempt: number;
}

// 与 404 页的 ERROR ASCII 同一风格，但这里是运行时异常而非路由缺失。
const CRASH_ASCII = [
  '  ____ ____      _    ____  _   _ ',
  ' / ___|  _ \\    / \\  / ___|| | | |',
  '| |   | |_) |  / _ \\ \\___ \\| |_| |',
  '| |___|  _ <  / ___ \\ ___) |  _  |',
  ' \\____|_| \\_\\/_/   \\_\\____/|_| |_|',
].join('\n');

/**
 * 渲染错误边界。
 *
 * React 在渲染期抛出的异常会卸载整棵组件树，没有边界就是彻底白屏。这里接住异常，
 * 并用站点的终端窗体呈现——与 404 页共用 TerminalWindow，保持视觉一致。
 *
 * 只捕获子树渲染/生命周期中的错误，不处理事件回调与异步代码里的异常
 * （那些由各自的 catch 处理）。
 */
export default class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null, attempt: 0 };

  static getDerivedStateFromError(error: Error): Partial<State> {
    // 只设置 error，不碰 attempt：重试后再次抛错时必须保留重试次数，
    // 否则永远显示成"第一次失败"，降级提示（reload）永远不会出现。
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo): void {
    // 保留完整栈信息，便于在控制台定位；生产环境可在此接入上报。
    console.error('[ErrorBoundary]', error, info.componentStack);
  }

  /**
   * 重试：清掉错误并递增 attempt，用 key 强制重挂子树。
   *
   * 只清 error 不够——若异常来自组件的旧状态或残留 props，重新渲染会立刻再抛一次，
   * 用户点完看不出任何变化。换 key 让它从干净状态重建；若仍然失败，
   * 下面的 attempt 计数会提示"重试无效"，改建议整页刷新。
   */
  private handleReset = () => {
    this.setState(prev => ({ error: null, attempt: prev.attempt + 1 }));
    this.props.onReset?.();
  };

  private handleReload = () => {
    window.location.reload();
  };

  render(): ReactNode {
    const { error, attempt } = this.state;
    if (!error) {
      return <Fragment key={attempt}>{this.props.children}</Fragment>;
    }

    const title = this.props.title ?? 'nexus@borealis: ~ — crash.sh';
    const hint = this.props.hint ?? '页面渲染时发生异常。可尝试 retry 重新渲染，或回到首页。';
    const retryFailed = attempt > 0;

    return (
      <div className="min-h-[60vh] flex items-center justify-center p-6 font-mono">
        <TerminalWindow className="w-[680px] max-w-full" title={title}>
          <pre className="text-text-dim whitespace-pre mb-4 select-none text-[10px] leading-tight overflow-x-auto">
            {CRASH_ASCII}
          </pre>

          <div className="text-red text-base mb-2 font-bold">
            <TriangleAlert className="w-4 h-4 inline mr-1" />
            RUNTIME CRASH — RENDER FAILURE
          </div>

          <div className="text-red mb-1 text-sm">Uncaught exception during render.</div>
          <div className="text-yellow text-xs mb-3">{hint}</div>

          <div className="border border-red/20 bg-red/5 rounded p-3 mb-4 text-xs">
            <div className="text-text-dim"><span className="text-green">[ok]</span> shell mounted</div>
            <div className="text-text-dim"><span className="text-green">[ok]</span> boundary engaged</div>
            <div className="text-red"><span className="text-red">[!!]</span> component subtree unmounted</div>
            <div className="text-red truncate"><span className="text-red">[!!]</span> {error.message || String(error)}</div>
            {retryFailed && (
              <div className="text-yellow mt-1">
                <span className="text-yellow">[~~]</span> retry #{attempt} failed — 异常可复现，建议整页刷新
              </div>
            )}
          </div>

          <div className="flex items-center gap-3">
            <button
              onClick={this.handleReset}
              className="px-3 py-1.5 text-[11px] rounded border border-cyan/30 bg-cyan/10 text-cyan hover:bg-cyan/20 transition-all cursor-pointer"
            >
              retry
            </button>
            {retryFailed ? (
              <button
                onClick={this.handleReload}
                className="px-3 py-1.5 text-[11px] rounded border border-yellow/30 bg-yellow/10 text-yellow hover:bg-yellow/20 transition-all cursor-pointer"
              >
                reload
              </button>
            ) : (
              <a
                href="/"
                className="px-3 py-1.5 text-[11px] rounded border border-border bg-surface-3 text-text-dim hover:text-text transition-all"
              >
                cd ~
              </a>
            )}
            <span className="text-[11px] text-text-dim ml-auto">
              <span className="text-green">nexus@borealis:~$</span> <span className="animate-blink">_</span>
            </span>
          </div>
        </TerminalWindow>
      </div>
    );
  }
}

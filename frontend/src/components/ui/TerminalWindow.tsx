import type { ReactNode } from 'react';

interface TerminalWindowProps {
  className?: string;
  /** 标题栏文本，形如 nexus@borealis: ~ — <文件名>。 */
  title?: string;
  children: ReactNode;
}

/**
 * 终端窗体：站点终端主题的基础容器（标题栏红黄绿圆点 + 等宽内容区）。
 *
 * 404 页与错误边界共用，保证两者的视觉语言一致；调用方通过 className 决定
 * 尺寸与定位（全屏居中的主窗体、错位的背景窗体等）。
 */
export default function TerminalWindow({ className = '', title = 'nexus@borealis: ~', children }: TerminalWindowProps) {
  return (
    <div
      className={[
        'bg-surface-2 border border-border rounded-lg',
        'shadow-[0_20px_60px_rgba(0,0,0,0.5),0_0_40px_rgba(0,255,65,0.04)]',
        'overflow-hidden font-mono text-sm leading-relaxed text-[#00ff41]',
        className,
      ].join(' ')}
    >
      <div className="flex items-center gap-2 px-3 py-2 bg-surface-3 border-b border-border">
        <div className="w-2.5 h-2.5 rounded-full bg-red" />
        <div className="w-2.5 h-2.5 rounded-full bg-yellow" />
        <div className="w-2.5 h-2.5 rounded-full bg-green" />
        <span className="ml-2 text-[11px] text-text-dim truncate">{title}</span>
      </div>
      <div className="p-4">{children}</div>
    </div>
  );
}

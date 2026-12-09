import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Check, ChevronDown } from 'lucide-react';

/**
 * 主题化下拉框。
 *
 * 原生 <select> 展开后的 <option> 列表由浏览器绘制，无法用 CSS 改成站点的终端
 * 主题（深色主题下会弹出白色原生菜单）。这个组件用 portal + 锚点定位自己绘制
 * 选项列表，风格与主题/语言面板一致；未展开时就是一个按钮，外观与普通输入框统一。
 *
 * 定位优先在触发器下方，空间不足时翻到上方。
 */
export interface SelectOption {
  value: string;
  label: string;
}

interface ThemeSelectProps {
  value: string;
  onChange: (value: string) => void;
  options: SelectOption[];
  /** 触发器额外样式类，用于匹配不同场景（全宽/紧凑）。 */
  className?: string;
  /** 无障碍标签。 */
  ariaLabel?: string;
  /** 没有选中值时的占位文案。 */
  placeholder?: string;
  disabled?: boolean;
  /** 紧凑模式：匹配筛选栏那种小尺寸触发器。 */
  compact?: boolean;
}

interface Anchor {
  left: number;
  top: number;
  right: number;
  bottom: number;
  width: number;
}

export default function ThemeSelect({
  value, onChange, options, className = '', ariaLabel, placeholder, disabled = false, compact = false,
}: ThemeSelectProps) {
  const [open, setOpen] = useState(false);
  const [anchor, setAnchor] = useState<Anchor | null>(null);
  const btnRef = useRef<HTMLButtonElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);

  const current = options.find(o => o.value === value);

  const toggle = () => {
    if (disabled) return;
    if (!open && btnRef.current) {
      const r = btnRef.current.getBoundingClientRect();
      setAnchor({ left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width });
    }
    setOpen(v => !v);
  };

  // 点击外部或 Esc 关闭（忽略触发器自身）。
  useEffect(() => {
    if (!open) return;
    const onPointerDown = (e: PointerEvent) => {
      const target = e.target as Node;
      if (panelRef.current?.contains(target)) return;
      if ((target as Element).closest?.('[data-theme-select]')) return;
      setOpen(false);
    };
    const onKeyDown = (e: KeyboardEvent) => { if (e.key === 'Escape') setOpen(false); };
    document.addEventListener('pointerdown', onPointerDown);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('pointerdown', onPointerDown);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [open]);

  const select = (next: string) => {
    onChange(next);
    setOpen(false);
  };

  // 面板定位：默认在下方；下方空间不足则翻到上方。
  const PANEL_MAX_H = 280;
  const GAP = 4;
  const spaceBelow = anchor ? window.innerHeight - anchor.bottom : 0;
  const openUp = anchor ? spaceBelow < PANEL_MAX_H + GAP && anchor.top > spaceBelow : false;
  const style = anchor ? {
    left: anchor.left,
    width: Math.max(anchor.width, 140),
    ...(openUp
      ? { bottom: window.innerHeight - anchor.top + GAP }
      : { top: anchor.bottom + GAP }),
  } : undefined;

  const panel = open && anchor ? createPortal(
    <div
      ref={panelRef}
      className="fixed z-[9999] bg-surface-2 border border-border rounded-lg shadow-pop overflow-hidden font-mono text-xs py-1"
      style={style}
      role="listbox"
      aria-label={ariaLabel}
    >
      <div className="max-h-[240px] overflow-y-auto">
        {options.map(o => (
          <button
            key={o.value}
            type="button"
            role="option"
            aria-selected={o.value === value}
            onClick={() => select(o.value)}
            className={`w-full flex items-center justify-between gap-2 px-3 py-2 text-left transition-colors ${
              o.value === value
                ? 'text-cyan bg-cyan/10'
                : 'text-text-dim hover:text-text hover:bg-surface-3'
            }`}
          >
            <span className="truncate">{o.label}</span>
            {o.value === value && <Check className="w-3 h-3 shrink-0" />}
          </button>
        ))}
      </div>
    </div>,
    document.body,
  ) : null;

  return (
    <div data-theme-select className="relative inline-block w-full">
      <button
        ref={btnRef}
        type="button"
        onClick={toggle}
        disabled={disabled}
        aria-label={ariaLabel}
        aria-expanded={open}
        aria-haspopup="listbox"
        className={`w-full flex items-center justify-between gap-2 bg-surface-3 border border-border rounded outline-none focus:border-cyan transition-colors cursor-pointer disabled:opacity-50 ${
          compact ? 'px-2 py-1.5 text-[11px] text-text-dim' : 'px-3 py-2 text-sm text-text'
        } ${className}`}
      >
        <span className={`truncate ${current ? '' : 'text-text-dim'}`}>
          {current?.label ?? placeholder ?? ''}
        </span>
        <ChevronDown className={`w-3.5 h-3.5 shrink-0 text-text-dim transition-transform ${open ? 'rotate-180' : ''}`} />
      </button>
      {panel}
    </div>
  );
}

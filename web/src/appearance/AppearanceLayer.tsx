import { useAppearance } from './AppearanceProvider';

/**
 * 全站统一的背景遮罩层（z-0）。
 * 自上而下：壁纸图 → 可读性遮罩 scrim → 网格线 + 双色径向光晕 + CRT 扫描线。
 * 颜色全部来自 CSS 变量，由 <html> 的 dark class 切换；壁纸偏好只存本地。
 */
export default function AppearanceLayer() {
  const { state, resolvedTheme } = useAppearance();
  const { wallpaperUrl, scrimOpacity, wallpaperId } = state;
  const dark = resolvedTheme === 'dark';

  return (
    <div className="fixed inset-0 pointer-events-none z-0 overflow-hidden" aria-hidden="true">
      {wallpaperUrl && (
        <div
          className="absolute inset-0 bg-cover bg-center bg-no-repeat"
          style={{ backgroundImage: `url("${encodeURI(wallpaperUrl)}")` }}
        />
      )}

      {/* 壁纸遮罩：主题不同用不同底色，保证文字对比度；无壁纸时也叠一层主题底色 */}
      <div
        className="absolute inset-0"
        style={{
          backgroundColor: dark
            ? `rgba(10, 14, 26, ${wallpaperId ? scrimOpacity / 100 : 1})`
            : `rgba(247, 249, 252, ${wallpaperId ? scrimOpacity / 100 : 1})`,
        }}
      />

      <div
        className="absolute inset-0"
        style={{
          backgroundImage: `
            linear-gradient(var(--grid-line) 1px, transparent 1px),
            linear-gradient(90deg, var(--grid-line) 1px, transparent 1px)
          `,
          backgroundSize: '40px 40px',
        }}
      />
      <div
        className="absolute inset-0"
        style={{
          background: `
            radial-gradient(ellipse at 20% 0%, var(--glow-purple), transparent 50%),
            radial-gradient(ellipse at 80% 100%, var(--glow-cyan), transparent 50%)
          `,
        }}
      />
      <div
        className="absolute inset-0 opacity-[0.03]"
        style={{
          backgroundImage:
            'repeating-linear-gradient(0deg, transparent, transparent 2px, var(--scanline) 2px, var(--scanline) 4px)',
        }}
      />
    </div>
  );
}

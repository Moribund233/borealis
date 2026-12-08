import { useAppearance } from './AppearanceProvider';

/**
 * 全站统一的背景遮罩层（z-0）。
 * 自上而下：壁纸图（按透明设置轻度模糊）→ 压暗遮罩 → CRT 扫描线。
 * 网格线与双色光晕画在终端窗体（.terminal-pane）自身上，避免被壁纸模糊糊掉。
 * 颜色全部来自 CSS 变量，由 <html> 的 dark class 切换；壁纸偏好只存本地。
 */
export default function AppearanceLayer() {
  const { state } = useAppearance();
  const { wallpaperUrl } = state;

  return (
    <div className="fixed inset-0 pointer-events-none z-0 overflow-hidden" aria-hidden="true">
      {wallpaperUrl && (
        <div
          className="absolute inset-0 bg-cover bg-center bg-no-repeat"
          style={{
            backgroundImage: `url("${encodeURI(wallpaperUrl)}")`,
            // 轻微放大，避免模糊后边缘透出底色；压一点亮度，亮部不会盖住文字
            filter: 'blur(var(--wp-blur, 0px)) brightness(var(--wp-bright, 1))',
            transform: 'scale(1.02)',
          }}
        />
      )}

      {/* 压暗遮罩：让壁纸退到后面，保证窗体上的文字对比度。
          浅色主题额外乘一个系数（--scrim-mult），否则深色壁纸会把亮色界面压成灰的。 */}
      <div
        className="absolute inset-0"
        style={{
          backgroundColor:
            'rgb(var(--surface) / min(1, calc(var(--scrim-alpha) * var(--scrim-mult))))',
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

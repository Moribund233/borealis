/** @type {import('tailwindcss').Config} */
// 颜色统一走 CSS 变量（RGB 通道），由 <html> 的 dark class 切换 light/dark 两套。
// 保留 /10 /30 等透明度修饰符：rgb(var(--x) / <alpha-value>)。
const channel = (name) => `rgb(var(${name}) / <alpha-value>)`;

// 面板色多挂一个基座透明度因子：终端窗体内部把它调低即可整体变半透明，
// 使用同一 token 的 hover/分组变体也会自动跟随，不会出现规则互相覆盖。
const softChannel = (name) => `rgb(var(${name}) / calc(var(${name}-a, 1) * <alpha-value>))`;

module.exports = {
  content: ['./src/**/*.{js,jsx,ts,tsx}'],
  theme: {
    extend: {
      colors: {
        surface: {
          DEFAULT: channel('--surface'),
          2: softChannel('--surface-2'),
          3: softChannel('--surface-3'),
        },
        border: channel('--border'),
        text: {
          DEFAULT: channel('--text'),
          dim: channel('--text-dim'),
          bright: channel('--text-bright'),
        },
        cyan: channel('--cyan'),
        purple: channel('--purple'),
        green: channel('--green'),
        yellow: channel('--yellow'),
        pink: channel('--pink'),
        orange: channel('--orange'),
        red: channel('--red'),
        // 终端正文字色：深色主题是荧光绿，浅色主题换成可读的深绿
        term: channel('--term-green'),
        // macOS 窗口三色圆点
        mac: {
          red: channel('--mac-red'),
          yellow: channel('--mac-yellow'),
          green: channel('--mac-green'),
        },
      },
      boxShadow: {
        // 弹层与窗体的投影也走变量：浅色主题用带蓝调的半透明，不是纯黑
        modal: 'var(--shadow-modal)',
        pop: 'var(--shadow-pop)',
        card: 'var(--shadow-card)',
      },
      gridTemplateColumns: {
        '26': 'repeat(26, minmax(0, 1fr))',
      },
      borderWidth: {
        '3': '3px',
      },
      fontFamily: {
        // 中文回退链单独抽出来：JetBrains Mono / Inter 没有中文字形，
        // 不显式补中文无衬线字体会掉到系统默认等宽字体，小字号下发虚。
        mono: [
          '"JetBrains Mono"',
          'ui-monospace',
          'SFMono-Regular',
          'Menlo',
          'Consolas',
          '"Liberation Mono"',
          'monospace',
          '"PingFang SC"',
          '"Microsoft YaHei"',
          '"Noto Sans SC"',
          '"Hiragino Sans GB"',
          '"Source Han Sans SC"',
          'sans-serif',
        ],
        sans: [
          'Inter',
          'system-ui',
          '-apple-system',
          '"Segoe UI"',
          'Roboto',
          'sans-serif',
          '"PingFang SC"',
          '"Microsoft YaHei"',
          '"Noto Sans SC"',
          '"Hiragino Sans GB"',
          '"Source Han Sans SC"',
          'sans-serif',
        ],
      },
      screens: {
        'sm': '480px',
        'md': '720px',
        'lg': '900px',
        'xl': '1100px',
        '2xl': '1400px',
      },
      keyframes: {
        blink: {
          '0%, 50%': { opacity: '1' },
          '51%, 100%': { opacity: '0' },
        },
        pulse: {
          '0%, 100%': { opacity: '1' },
          '50%': { opacity: '0.5' },
        },
        load: {
          from: { width: '0%' },
          to: { width: '100%' },
        },
      },
      animation: {
        blink: 'blink 1s step-end infinite',
        pulse: 'pulse 2s infinite',
        load: 'load 1.8s ease-out forwards',
      },
    },
  },
  plugins: [],
};

/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./src/**/*.{js,jsx,ts,tsx}'],
  theme: {
    extend: {
      colors: {
        surface: {
          DEFAULT: '#0a0e1a',
          2: '#0f1424',
          3: '#151b2e',
        },
        border: '#1e2740',
        text: {
          DEFAULT: '#c8d3e8',
          dim: '#5a6785',
        },
        cyan: '#00d4ff',
        purple: '#b967ff',
        green: '#05ffa1',
        yellow: '#ffcb6b',
        pink: '#ff6b9d',
        orange: '#ff9f43',
        red: '#ff5370',
      },
      gridTemplateColumns: {
        '26': 'repeat(26, minmax(0, 1fr))',
      },
      borderWidth: {
        '3': '3px',
      },
      fontFamily: {
        mono: ['"JetBrains Mono"', 'monospace'],
        sans: ['Inter', 'sans-serif'],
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

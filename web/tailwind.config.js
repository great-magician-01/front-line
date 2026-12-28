/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        paper: 'var(--paper)',
        paper2: 'var(--paper2)',
        paper3: 'var(--paper3)',
        ink: 'var(--ink)',
        muted: 'var(--muted)',
        faint: 'var(--faint)',
        line: 'var(--line)',
        accent: 'var(--accent)',
        accentdark: 'var(--accentdark)',
        accentbg: 'var(--accentbg)',
        green: 'var(--green)',
        greenbg: 'var(--greenbg)',
        greenline: 'var(--greenline)',
        yellow: 'var(--yellow)',
        yellowbg: 'var(--yellowbg)',
        purple: 'var(--purple)',
        purplebg: 'var(--purplebg)',
        danger: 'var(--danger)',
        dangerbg: 'var(--dangerbg)',
      },
      fontFamily: {
        sans: ['Inter', '"PingFang SC"', '"Microsoft YaHei"', 'sans-serif'],
        serif: ['Georgia', '"Songti SC"', '"SimSun"', 'serif'],
      },
      boxShadow: {
        card: '0 16px 48px var(--shadow)',
        soft: '0 6px 20px var(--shadow-soft)',
      },
      keyframes: {
        fadeIn: { from: { opacity: '0' }, to: { opacity: '1' } },
        slideUp: {
          from: { opacity: '0', transform: 'translateY(8px)' },
          to: { opacity: '1', transform: 'translateY(0)' },
        },
        sheetUp: {
          from: { opacity: '0', transform: 'translateY(24px)' },
          to: { opacity: '1', transform: 'translateY(0)' },
        },
      },
      animation: {
        fadeIn: 'fadeIn 160ms ease-out',
        slideUp: 'slideUp 180ms ease-out',
        sheetUp: 'sheetUp 220ms cubic-bezier(0.22, 1, 0.36, 1)',
      },
    },
  },
  plugins: [],
}

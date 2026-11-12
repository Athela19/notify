/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        brand: {
          50: '#EFF6FF',
          100: '#DBEAFE',
          200: '#BFDBFE',
          300: '#93C5FD',
          400: '#60A5FA',
          500: '#2563EB',
          600: '#1D4ED8',
          700: '#1E40AF',
          800: '#1E3A8A',
          900: '#1E3A8A',
        },
        sidebar: {
          DEFAULT: '#14233F',
          hover: '#1E3457',
        },
        accent: {
          yellow: '#F0C600',
          'yellow-light': '#FFF9DB',
          coral: '#ED6C56',
          'coral-light': '#FFF0EC',
        },
        neutral: {
          0: '#FFFFFF',
          50: '#F7F8FA',
          100: '#F1F5F9',
          200: '#E8ECF2',
          300: '#CBD5E1',
          400: '#94A3B8',
          500: '#64748B',
          600: '#475569',
          700: '#334155',
          800: '#172033',
          900: '#172033',
        },
        success: { DEFAULT: '#16A34A', bg: '#DCFCE7' },
        warning: { DEFAULT: '#D97706', bg: '#FEF3C7' },
        danger: { DEFAULT: '#DC2626', bg: '#FEE2E2' },
        info: { DEFAULT: '#2563EB', bg: '#DBEAFE' },
      },
      fontFamily: {
        sans: ['Inter', 'ui-sans-serif', 'system-ui', '-apple-system', 'BlinkMacSystemFont', 'Segoe UI', 'sans-serif'],
        mono: ['JetBrains Mono', 'ui-monospace', 'SFMono-Regular', 'monospace'],
      },
      borderRadius: {
        sm: '6px',
        md: '8px',
        lg: '12px',
        xl: '14px',
        nav: '9px',
      },
      boxShadow: {
        sm: '0 1px 2px rgba(15, 23, 42, 0.05)',
        md: '0 4px 8px rgba(15, 23, 42, 0.06)',
        lg: '0 12px 24px rgba(15, 23, 42, 0.08)',
        card: '0 2px 8px rgba(15, 23, 42, 0.04)',
        dropdown: '0 8px 24px rgba(15, 23, 42, 0.10)',
      },
      transitionDuration: {
        hover: '120ms',
        dropdown: '150ms',
        modal: '180ms',
        sidebar: '200ms',
      },
      maxWidth: {
        content: '1600px',
      },
      width: {
        sidebar: '240px',
        'sidebar-collapsed': '72px',
      },
      height: {
        header: '72px',
      },
      padding: {
        sidebar: '240px',
        'sidebar-collapsed': '72px',
      },
    },
  },
  plugins: [],
}

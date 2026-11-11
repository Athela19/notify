/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        brand: {
          50: '#EFF6FC',
          100: '#DCEBFA',
          200: '#BBD8F3',
          300: '#8DBBE5',
          400: '#5598D0',
          500: '#2972B6',
          600: '#225F99',
          700: '#1C4D7D',
          800: '#173E65',
          900: '#102D49',
        },
        accent: {
          yellow: '#F0C600',
          'yellow-light': '#FFF9DB',
          coral: '#ED6C56',
          'coral-light': '#FFF0EC',
        },
        neutral: {
          0: '#FFFFFF',
          50: '#F8FAFC',
          100: '#F1F5F9',
          200: '#E2E8F0',
          300: '#CBD5E1',
          400: '#94A3B8',
          500: '#64748B',
          600: '#475569',
          700: '#334155',
          800: '#1E293B',
          900: '#0F172A',
        },
        success: { DEFAULT: '#15803D', bg: '#F0FDF4' },
        warning: { DEFAULT: '#B45309', bg: '#FFFBEB' },
        danger: { DEFAULT: '#DC2626', bg: '#FEF2F2' },
        info: { DEFAULT: '#2563EB', bg: '#EFF6FF' },
      },
      fontFamily: {
        sans: ['Inter', 'ui-sans-serif', 'system-ui', '-apple-system', 'BlinkMacSystemFont', 'Segoe UI', 'sans-serif'],
        mono: ['JetBrains Mono', 'ui-monospace', 'SFMono-Regular', 'monospace'],
      },
      borderRadius: {
        sm: '4px',
        md: '6px',
        lg: '8px',
        xl: '12px',
      },
      boxShadow: {
        sm: '0 1px 2px rgba(15, 23, 42, 0.05)',
        md: '0 4px 8px rgba(15, 23, 42, 0.06)',
        lg: '0 12px 24px rgba(15, 23, 42, 0.08)',
      },
      transitionDuration: {
        hover: '120ms',
        dropdown: '150ms',
        modal: '180ms',
        sidebar: '200ms',
      },
      maxWidth: {
        content: '1440px',
      },
      width: {
        sidebar: '248px',
        'sidebar-collapsed': '72px',
      },
      padding: {
        sidebar: '248px',
        'sidebar-collapsed': '72px',
      },
    },
  },
  plugins: [],
}

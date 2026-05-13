/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,ts,tsx}'],
  theme: {
    extend: {
      colors: {
        void:    '#080E1A',
        base:    '#0F172A',
        panel:   '#1E293B',
        surface: '#293548',
        input:   '#0B1221',

        'border-dim':    '#1E293B',
        'border-mid':    '#334155',
        'border-bright': '#475569',

        'green-dim':    '#166534',
        'green-base':   '#16A34A',
        'green-bright': '#4ADE80',

        'amber-dim':    '#92400E',
        'amber-base':   '#D97706',
        'amber-bright': '#FBBF24',

        'cyan-base':   '#3B82F6',
        'cyan-bright': '#60A5FA',

        'red-base':   '#DC2626',
        'red-bright': '#F87171',

        'text-primary':   '#F1F5F9',
        'text-secondary': '#94A3B8',
        'text-dim':       '#64748B',
      },
      fontFamily: {
        display: ['"Sora"', 'sans-serif'],
        body:    ['"IBM Plex Sans"', 'sans-serif'],
        mono:    ['"IBM Plex Mono"', 'monospace'],
      },
      boxShadow: {
        'green-glow': 'none',
        'amber-glow': 'none',
        'inner-glow': 'none',
      },
      animation: {
        'pulse-led':   'pulse-led 1.8s ease-in-out infinite',
        'flicker':     'flicker 0.15s ease-in-out',
        'blink-caret': 'blink-caret 1.2s step-end infinite',
      },
      keyframes: {
        'pulse-led': {
          '0%, 100%': { opacity: '1'   },
          '50%':      { opacity: '0.4' },
        },
        flicker: {
          '0%, 100%': { opacity: '1'    },
          '50%':      { opacity: '0.95' },
        },
        'blink-caret': {
          '0%, 100%': { opacity: '1' },
          '50%':      { opacity: '0' },
        },
      },
    },
  },
  plugins: [],
}

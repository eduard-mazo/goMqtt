/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,ts,tsx}'],
  theme: {
    extend: {
      colors: {
        void:    '#040608',
        base:    '#080c12',
        panel:   '#0c1219',
        surface: '#111820',
        input:   '#0a1018',

        'border-dim':    '#1a2535',
        'border-mid':    '#253345',
        'border-bright': '#2d4a6a',

        'green-dim':    '#00a64f',
        'green-base':   '#00d466',
        'green-bright': '#00ff7f',

        'amber-dim':    '#b87200',
        'amber-base':   '#e88f00',
        'amber-bright': '#ffb300',

        'cyan-base':  '#00c8e0',
        'cyan-bright':'#00e5ff',

        'red-base':   '#e83030',
        'red-bright': '#ff4444',

        'text-primary':   '#c8d8e8',
        'text-secondary': '#6a8aaa',
        'text-dim':       '#3a5070',
      },
      fontFamily: {
        display: ['"Rajdhani"', 'sans-serif'],
        body:    ['"Outfit"', 'sans-serif'],
        mono:    ['"JetBrains Mono"', 'monospace'],
      },
      boxShadow: {
        'green-glow': '0 0 12px rgba(0, 255, 127, 0.25)',
        'amber-glow': '0 0 12px rgba(255, 179, 0, 0.25)',
        'inner-glow': 'inset 0 0 20px rgba(0, 255, 127, 0.05)',
      },
      animation: {
        'pulse-led':  'pulse-led 2s ease-in-out infinite',
        'flicker':    'flicker 0.15s ease-in-out',
        'scanline':   'scanline 8s linear infinite',
        'blink-caret':'blink-caret 1.2s step-end infinite',
      },
      keyframes: {
        'pulse-led': {
          '0%, 100%': { opacity: '1', boxShadow: '0 0 6px rgba(0, 255, 127, 0.8)' },
          '50%':      { opacity: '0.6', boxShadow: '0 0 2px rgba(0, 255, 127, 0.3)' },
        },
        flicker: {
          '0%, 100%': { opacity: '1' },
          '50%':      { opacity: '0.95' },
        },
        scanline: {
          '0%':   { transform: 'translateY(-100%)' },
          '100%': { transform: 'translateY(100vh)' },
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

import type { Config } from 'tailwindcss'

export default {
  content: [
    './components/**/*.{vue,js,ts}',
    './layouts/**/*.vue',
    './pages/**/*.vue',
    './composables/**/*.{js,ts}',
    './stores/**/*.{js,ts}',
    './app.vue'
  ],
  theme: {
    extend: {
      colors: {
        color1: '#e7edea',
        color2: '#ffc52c',
        color3: '#fb0c06',
        color4: '#030d4f',
        color5: '#ceecef',
        surface: '#ffffff',
        brand: { DEFAULT: '#030d4f', soft: '#e8eaf3' }
      },
      fontFamily: {
        sans: ['"Plus Jakarta Sans"', 'system-ui', '-apple-system', 'sans-serif'],
        ui: ['Inter', 'system-ui', '-apple-system', 'Segoe UI', 'sans-serif']
      },
      borderRadius: {
        '3xl': '1.75rem',
        '4xl': '2.25rem'
      },
      boxShadow: {
        'bento': '0 10px 30px -5px rgba(3, 13, 79, 0.05), 0 4px 12px -2px rgba(3, 13, 79, 0.03)',
        'bento-hover': '0 20px 35px -5px rgba(3, 13, 79, 0.08), 0 8px 16px -4px rgba(3, 13, 79, 0.04)'
      }
    }
  },
  plugins: []
} satisfies Config

/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        app: '#050A18',
        panel: '#0B1224',
        raised: '#0F1A33',
        subtle: '#1B2A4D',
        accent: '#33B1E5',
        ink: {
          DEFAULT: '#FFFFFF',
          soft: '#9FB0D0',
          muted: '#5F6F94',
        },
        sev: {
          critical: '#FF4444',
          high: '#FF8C00',
          medium: '#F5C542',
          low: '#22C55E',
          info: '#33B1E5',
        },
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'IBM Plex Mono', 'monospace'],
      },
      borderRadius: {
        panel: '12px',
        chip: '6px',
      },
    },
  },
  plugins: [],
}

import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// The dev server proxies /api to the Go backend, so the browser talks to ONE origin
// (no CORS needed) and the backend address never appears in frontend code.
const backend = process.env.VITE_BACKEND_URL || 'http://127.0.0.1:9000'

export default defineConfig({
  // Sub-path the site is served from. GitHub Pages project sites use '/<repo>/'.
  base: process.env.VITE_BASE || '/',
  plugins: [react(), tailwindcss()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    proxy: { '/api': { target: backend, changeOrigin: false } },
  },
  preview: {
    host: '127.0.0.1',
    port: 4173,
    proxy: { '/api': { target: backend, changeOrigin: false } },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test-setup.js'],
  },
})

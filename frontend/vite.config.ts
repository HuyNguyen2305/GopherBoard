import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// The dev server proxies /api (REST and WebSocket) to the Go backend, so the
// browser only ever talks to one origin.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': { target: process.env.API_URL ?? 'http://localhost:8080', changeOrigin: true, ws: true },
    },
  },
})

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// The Go studio server serves the production build and the /api endpoints.
// In dev, Vite proxies /api to it so both servers can run side by side.
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
})

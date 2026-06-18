import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// VITE_API_BASE points the frontend at the backend API root. In dev it defaults
// to http://localhost:8080/api/v1; in production the nginx config proxies /api
// so the default is the same-origin relative path.
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})

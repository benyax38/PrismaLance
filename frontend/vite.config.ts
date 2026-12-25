import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'

// En desarrollo, /api se redirige al backend Go para que la cookie de sesión sea del mismo origen.
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': process.env.VITE_API_PROXY ?? 'http://localhost:8080',
    },
  },
  test: {
    environment: 'jsdom',
  },
})

import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, '.', '')

  return {
    plugins: [
      react(),
      tailwindcss(),
    ],
    server: {
      port: Number(env.LAKE_WEB_DEV_PORT || 3000),
      proxy: {
        '/api': {
          target: env.LAKE_DEV_API_URL || 'http://localhost:9080',
          changeOrigin: true,
        },
      },
    },
  }
})

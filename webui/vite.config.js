import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    host: true,
    port: 5173,
    proxy: {
      '/session': 'http://127.0.0.1:3000',
      '/conversations': 'http://127.0.0.1:3000',
      '/users': 'http://127.0.0.1:3000',
    }
  }
})
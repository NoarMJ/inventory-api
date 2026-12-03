import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],

  // In development, forward /api requests to the Go server,
  // so the browser sees one origin and CORS is not needed.
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})

import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: { proxy: { '/api': 'http://localhost:8080' } }, // dev: forward API calls to Go
  test: {
    globals: true,
    environment: 'node',
    coverage: { include: ['src/**/*.ts'], reporter: ['text', 'html'] },
  },
})

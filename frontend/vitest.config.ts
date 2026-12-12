import { defineConfig } from 'vitest/config'

// Konfigurasi test frontend. Unit test logika murni (lib/, services/)
// diletakkan di samping kode sumbernya sebagai *.test.ts — sejajar
// dengan aturan backend: integration lintas-package di backend/tests/.
export default defineConfig({
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.{ts,tsx}'],
  },
})

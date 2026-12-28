import { fileURLToPath } from 'node:url';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';
import { mockApi } from './dev/mock-api.ts';

export default defineConfig(({ mode }) => ({
  // `pnpm dev:mock`: the screens without the backend.
  plugins: [react(), mode === 'mock' && mockApi()],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  server: {
    port: 5173,
    strictPort: true,
    proxy: { '/api': 'http://localhost:8080' },
  },
  // The Content-Security-Policy allows no data: fonts, so small files are not inlined either.
  build: { assetsInlineLimit: 0 },
  test: { environment: 'jsdom', setupFiles: './src/test-setup.ts' },
}));

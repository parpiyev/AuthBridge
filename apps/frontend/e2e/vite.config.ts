import { defineConfig, mergeConfig } from 'vite';
import baseConfig from '../vite.config.ts';

// The app as in development, but in front of the API of the tests.
export default defineConfig((environment) =>
  mergeConfig(baseConfig(environment), {
    // A dev server that runs at the same time keeps its own cache.
    cacheDir: 'node_modules/.vite-e2e',
    server: { proxy: { '/api': 'http://localhost:18080' } },
  }),
);

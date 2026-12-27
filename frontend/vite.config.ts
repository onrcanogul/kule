import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  server: {
    host: '127.0.0.1',
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    fs: { allow: ['..'] },
  },
  build: { target: 'safari15', chunkSizeWarningLimit: 1000 },
  plugins: [react()],
  test: { environment: 'jsdom', env: { TZ: 'Europe/Istanbul' }, setupFiles: './src/test-setup.ts', css: false },
});

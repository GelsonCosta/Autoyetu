import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { TanStackRouterVite } from '@tanstack/router-plugin/vite';
import path from 'path';

export default defineConfig({
  plugins: [
    TanStackRouterVite({
      routesDirectory: './src/routes',
      generatedRouteTree: './src/routeTree.gen.ts',
    }),
    react(),
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
      'next/link': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/navigation': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/image': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/font/google': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/headers': path.resolve(__dirname, './src/lib/next-compat.tsx'),
      'next/cache': path.resolve(__dirname, './src/lib/next-compat.tsx'),
    },
  },
  base: '/app/',
  server: {
    port: 3000,
    cors: true,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        ws: true,
      },
    },
  },
});

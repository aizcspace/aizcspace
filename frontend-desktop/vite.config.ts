import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],

  // 路径别名
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },

  // 开发服务器配置
  server: {
    port: 5173,
    strictPort: true,
    host: '127.0.0.1',
  },

  // 构建配置
  build: {
    target: 'esnext',
    minify: 'esbuild',
    sourcemap: false,
    rollupOptions: {
      output: {
        manualChunks: {
          'vendor': ['react', 'react-dom', 'react-router-dom'],
          'ui': ['lucide-react', 'recharts'],
          'state': ['zustand'],
        },
      },
    },
  },

  // 清除控制台警告
  clearScreen: false,

  // Tauri 环境变量
  envPrefix: ['VITE_', 'TAURI_'],
});

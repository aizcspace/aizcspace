import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

// 代理配置 - 适用于中国网络环境
// 从环境变量读取或使用默认值
const PROXY_TARGET = process.env.HTTP_PROXY || 'http://10.54.0.2:20171';

// 不需要代理的内部地址列表
const NO_PROXY_LIST = [
  'localhost',
  '127.0.0.1',
  '10.*',
  '192.168.*',
  '172.16.*',
  '172.17.*',
  '172.18.*',
  '172.19.*',
  '172.20.*',
  '172.21.*',
  '172.22.*',
  '172.23.*',
  '172.24.*',
  '172.25.*',
  '172.26.*',
  '172.27.*',
  '172.28.*',
  '172.29.*',
  '172.30.*',
  '172.31.*',
  '*.local',
  '*.aizcspace.com',
  '*.gaas-platform.com',
  'aizcspace.com',
  'gaas-platform.com',
  'keycloak.aizcspace.com',
  'api.aizcspace.com',
];

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
      '@packages': path.resolve(__dirname, './src/packages'),
    },
  },
  server: {
    port: 3003,
    host: true,
    headers: {
      'Content-Security-Policy': "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self' https: wss:;",
    },
    proxy: {
      // API 网关代理
      '/api': {
        target: process.env.VITE_GATEWAY_URL || 'http://localhost:8051',
        changeOrigin: true,
        // 配置代理服务器，用于访问国外服务
        configure: (proxy, _options) => {
          proxy.on('error', (err, _req, _res) => {
            console.log('代理错误:', err);
          });
          proxy.on('proxyReq', (proxyReq, req, _res) => {
            console.log('代理请求:', req.method, req.url);
          });
        },
      },
      // Arbitrum RPC 代理 - 需要通过代理访问
      '/rpc/arbitrum': {
        target: 'https://arb1.arbitrum.io',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/rpc\/arbitrum/, '/rpc'),
      },
      // Arbitrum Sepolia 测试网 RPC 代理
      '/rpc/arbitrum-sepolia': {
        target: 'https://sepolia-rollup.arbitrum.io',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/rpc\/arbitrum-sepolia/, '/rpc'),
      },
      // Ethereum RPC 代理
      '/rpc/ethereum': {
        target: 'https://ethereum-rpc.publicnode.com',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/rpc\/ethereum/, ''),
      },
      // Polygon RPC 代理
      '/rpc/polygon': {
        target: 'https://polygon-rpc.com',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/rpc\/polygon/, ''),
      },
      // Base RPC 代理
      '/rpc/base': {
        target: 'https://base-rpc.publicnode.com',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/rpc\/base/, ''),
      },
      // Aptos 节点代理 - 使用 K8S 内部服务域名
      '/rpc/aptos': {
        target: 'http://aptos-localnet.aptos-testnet.svc.cluster.local:8080',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/rpc\/aptos/, '/v1'),
      },
    },
  },
  build: {
    outDir: 'dist',
    sourcemap: true,
    rollupOptions: {
      output: {
        manualChunks: {
          'vendor': ['react', 'react-dom', 'react-router-dom'],
          'ui': ['@radix-ui/react-dialog', '@radix-ui/react-dropdown-menu'],
          'charts': ['echarts', 'recharts'],
          'blockchain': ['@aptos-labs/ts-sdk', 'wagmi', 'viem'],
        },
      },
    },
  },
  // 定义环境变量
  define: {
    // 将代理配置注入到客户端
    __PROXY_CONFIG__: JSON.stringify({
      enabled: true,
      target: PROXY_TARGET,
      noProxy: NO_PROXY_LIST,
    }),
  },
});

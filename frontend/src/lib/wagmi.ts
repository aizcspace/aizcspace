 import { http, createConfig } from 'wagmi'
import { arbitrumSepolia, arbitrum, mainnet, polygon, base } from 'wagmi/chains'
import { injected } from 'wagmi/connectors'
// import { getAllBestNodes } from './rpc-routing'
const CHAIN_ID = Number(import.meta.env.VITE_CHAIN_ID || 42161) // 默认 Arbitrum 主网 (42161)
// ✅ 修复：默认使用主网，除非明确设置为 false
const IS_MAINNET = import.meta.env.VITE_IS_MAINNET !== 'false' // 默认 true，除非显式设置为 false

// 获取正确的域名配置
const getAppUrl = () => {
  if (typeof window !== 'undefined') {
    // 如果是外部域名，使用外部域名
    if (window.location.hostname !== 'localhost' && window.location.hostname !== '127.0.0.1') {
      return window.location.origin;
    }
    // 如果是内部IP，尝试使用外部域名
    if (window.location.hostname.startsWith('10.') || window.location.hostname.startsWith('192.168.')) {
      return 'https://aizcspace.com'; // 使用您的外部域名
    }
  }
  return 'http://localhost:3003';
};

const APP_URL = getAppUrl();

// 主网/测试网清单
const MAINNET_CHAINS = [arbitrum, mainnet, polygon, base]
const TESTNET_CHAINS = [arbitrumSepolia]

// RPC 配置
const CUSTOM_RPC = import.meta.env.VITE_CUSTOM_RPC_URL

// 检测是否在中国网络环境（需要代理）
const NEEDS_PROXY = import.meta.env.VITE_NEEDS_PROXY === 'true' || false;

// 动态获取健康的RPC端点（支持多节点故障切换）- 直接使用官方公共 RPC
// 修改：如果使用代理，则使用 Vite 代理的端点
let finalETH_RPC = NEEDS_PROXY
  ? '/rpc/ethereum'
  : 'https://ethereum-rpc.publicnode.com';
let finalARB_RPC = NEEDS_PROXY
  ? '/rpc/arbitrum'
  : 'https://arb1.arbitrum.io/rpc';
let finalARBS_RPC = NEEDS_PROXY
  ? '/rpc/arbitrum-sepolia'
  : 'https://sepolia-rollup.arbitrum.io/rpc';
let finalPOLYGON_RPC = NEEDS_PROXY
  ? '/rpc/polygon'
  : 'https://polygon-rpc.com';
let finalBASE_RPC = NEEDS_PROXY
  ? '/rpc/base'
  : 'https://base-rpc.publicnode.com';

// 如果是主网，获取健康的RPC端点
if (IS_MAINNET && !CUSTOM_RPC) {
  console.log('🎯 使用主网多节点RPC配置', NEEDS_PROXY ? '(通过代理)' : '(直连)');
  // 如果设置了自定义RPC，优先使用
} else if (CUSTOM_RPC) {
  console.log('🎯 使用自定义 RPC:', CUSTOM_RPC);
  finalETH_RPC = CUSTOM_RPC;
  finalARB_RPC = CUSTOM_RPC;
  finalPOLYGON_RPC = CUSTOM_RPC;
  finalBASE_RPC = CUSTOM_RPC;
}

// ✅ 修复：明确显示当前网络配置
console.log('🌐 钱包网络配置:')
console.log(`  📌 网络模式: ${IS_MAINNET ? '✅ 主网 (Mainnet)' : '⚠️  测试网 (Testnet)'}`)
console.log(`  🔗 默认链ID: ${CHAIN_ID} (${CHAIN_ID === 42161 ? 'Arbitrum 主网' : CHAIN_ID === 421614 ? 'Arbitrum Sepolia 测试网' : '其他'})`)
console.log('  RPC 端点:')
console.log('    Ethereum:', finalETH_RPC)
console.log('    Arbitrum:', finalARB_RPC)
console.log('    Arbitrum Sepolia:', finalARBS_RPC)
console.log('    Polygon:', finalPOLYGON_RPC)
console.log('    Base:', finalBASE_RPC)
console.log('🌐 应用URL:', APP_URL)
console.log('🌐 当前域名:', typeof window !== 'undefined' ? window.location.hostname : 'server-side')

// 为避免“签名链不受支持”，将主网+测试网都注册到 wagmi（钱包在 Sepolia 也可正常签名）
const selectedChains = [...new Set([...(MAINNET_CHAINS as any), ...(TESTNET_CHAINS as any)])]

export const config = createConfig({
  chains: selectedChains as any,
  transports: {
    [mainnet.id]: http(finalETH_RPC),
    [arbitrum.id]: http(finalARB_RPC),
    [arbitrumSepolia.id]: http(finalARBS_RPC),
    [polygon.id]: http(finalPOLYGON_RPC),
    [base.id]: http(finalBASE_RPC),
  },
  connectors: [
    injected({ 
      shimDisconnect: true,
    }),
    // 暂时禁用 WalletConnect 和 Coinbase Wallet 以避免配置错误
    // walletConnect({
    //   projectId: WC_PROJECT_ID,
    //   showQrModal: true,
    //   metadata: {
    //     name: 'AI Innovation Hub',
    //     description: 'Login via WalletConnect',
    //     url: typeof window !== 'undefined' ? window.location.origin : 'http://localhost:3003',
    //     icons: ['https://walletconnect.com/walletconnect-logo.png'],
    //   },
    // }),
    // coinbaseWallet({
    //   appName: 'AI Innovation Hub',
    //   preference: 'eoaOnly',
    // }),
  ],
})

export const defaultChainId = CHAIN_ID



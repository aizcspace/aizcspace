import { http, createConfig } from 'wagmi'
import { arbitrumSepolia, arbitrum, mainnet, polygon, base } from 'wagmi/chains'
import { injected } from 'wagmi/connectors'

// 本地开发配置
const CHAIN_ID = 421614 // Arbitrum Sepolia 测试网
const IS_MAINNET = false

// 本地 RPC 配置
const LOCAL_RPC = {
  arbitrum: 'https://sepolia-rollup.arbitrum.io/rpc',
  ethereum: 'https://sepolia.infura.io/v3/your-project-id',
  polygon: 'https://polygon-mumbai.infura.io/v3/your-project-id',
  base: 'https://sepolia.base.org'
}

// 选择链
const selectedChains = IS_MAINNET ? [arbitrum, mainnet, polygon, base] : [arbitrumSepolia]

export const config = createConfig({
  chains: selectedChains as any,
  transports: {
    [arbitrumSepolia.id]: http(LOCAL_RPC.arbitrum),
    [arbitrum.id]: http(LOCAL_RPC.arbitrum),
    [mainnet.id]: http(LOCAL_RPC.ethereum),
    [polygon.id]: http(LOCAL_RPC.polygon),
    [base.id]: http(LOCAL_RPC.base),
  },
  connectors: [
    injected({ 
      shimDisconnect: true,
    }),
  ],
})

export const defaultChainId = CHAIN_ID

// 本地测试配置
export const LOCAL_CONFIG = {
  chainId: CHAIN_ID,
  isMainnet: IS_MAINNET,
  rpcUrls: LOCAL_RPC,
  appUrl: 'http://localhost:3003'
}






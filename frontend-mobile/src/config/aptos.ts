/**
 * Aptos Network Configuration
 */

export const APTOS_NETWORKS = {
  mainnet: {
    name: 'Mainnet',
    nodeUrl: 'https://fullnode.mainnet.aptoslabs.com/v1',
    chainId: 1,
  },
  testnet: {
    name: 'Testnet',
    nodeUrl: 'https://fullnode.testnet.aptoslabs.com/v1',
    faucetUrl: 'https://faucet.testnet.aptoslabs.com',
    chainId: 2,
  },
  devnet: {
    name: 'Devnet',
    nodeUrl: 'https://fullnode.devnet.aptoslabs.com/v1',
    faucetUrl: 'https://faucet.devnet.aptoslabs.com',
    chainId: 3,
  },
} as const;

export type AptosNetworkType = keyof typeof APTOS_NETWORKS;

/**
 * Get current network configuration
 */
export const getCurrentNetwork = (): AptosNetworkType => {
  const network = process.env.EXPO_PUBLIC_APTOS_NETWORK as AptosNetworkType;
  return network || 'mainnet';
};

/**
 * Token Addresses
 */
export const TOKEN_ADDRESSES = {
  APT: '0x1::aptos_coin::AptosCoin',
  AIZC: process.env.EXPO_PUBLIC_AIZC_ADDRESS || '',
  AIT: process.env.EXPO_PUBLIC_AIT_ADDRESS || '',
} as const;

/**
 * Gas Configuration
 */
export const GAS_CONFIG = {
  maxGasAmount: 10000,
  gasUnitPrice: 100,
  defaultTimeout: 30000, // 30 seconds
} as const;

/**
 * Wallet Configuration
 */
export const WALLET_CONFIG = {
  mnemonicStrength: 128, // 12 words
  derivationPath: "m/44'/637'/0'/0'/0'", // Aptos derivation path
  addressPrefix: '0x',
} as const;

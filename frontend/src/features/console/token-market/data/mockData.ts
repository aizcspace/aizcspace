/**
 * 代币市场模拟数据
 * 包含代币、交易对、市场深度、交易历史等完整数据
 */

// 代币类型定义
export interface Token {
  id: string;
  name: string;
  symbol: string;
  logo: string;
  price: number;
  priceChange24h: number;
  priceChange7d: number;
  marketCap: number;
  volume24h: number;
  circulatingSupply: number;
  totalSupply: number;
  maxSupply?: number;
  fullyDilutedValuation: number;
  rank: number;
  description: string;
  website?: string;
  twitter?: string;
  github?: string;
  tags: string[];
}

// 交易对类型定义
export interface TradingPair {
  id: string;
  symbol: string;
  baseToken: string;
  quoteToken: string;
  price: number;
  priceChange24h: number;
  priceChange24hValue: number;
  volume24h: number;
  volume24hQuote: number;
  high24h: number;
  low24h: number;
  openPrice: number;
  lastPrice: number;
  bidPrice: number;
  askPrice: number;
  bidVolume: number;
  askVolume: number;
  trades24h: number;
  liquidity: number;
  fee: number;
  isFavorite: boolean;
}

// 订单簿条目
export interface OrderBookEntry {
  price: number;
  amount: number;
  total: number;
  count: number;
}

// 订单簿
export interface OrderBook {
  symbol: string;
  timestamp: number;
  bids: OrderBookEntry[];
  asks: OrderBookEntry[];
}

// K线数据
export interface KlineData {
  timestamp: number;
  open: number;
  high: number;
  low: number;
  close: number;
  volume: number;
}

// 交易历史
export interface Trade {
  id: string;
  symbol: string;
  type: 'buy' | 'sell';
  side: 'long' | 'short';
  amount: number;
  price: number;
  total: number;
  fee: number;
  feeCurrency: string;
  timestamp: string;
  status: 'completed' | 'pending' | 'cancelled' | 'failed';
  txHash?: string;
  orderId: string;
}

// 订单
export interface Order {
  id: string;
  symbol: string;
  type: 'market' | 'limit' | 'stop' | 'stop_limit';
  side: 'buy' | 'sell';
  status: 'open' | 'filled' | 'partially_filled' | 'cancelled' | 'expired';
  price: number;
  amount: number;
  filled: number;
  remaining: number;
  total: number;
  avgFillPrice?: number;
  stopPrice?: number;
  createdAt: string;
  updatedAt: string;
  expiresAt?: string;
}

// 用户持仓
export interface Position {
  id: string;
  symbol: string;
  side: 'long' | 'short';
  size: number;
  entryPrice: number;
  markPrice: number;
  liquidationPrice?: number;
  margin: number;
  leverage: number;
  unrealizedPnl: number;
  unrealizedPnlPercent: number;
  realizedPnl: number;
  fundingFee: number;
  openTime: string;
}

// 代币列表
export const MOCK_TOKENS: Token[] = [
  {
    id: 'bitcoin',
    name: 'Bitcoin',
    symbol: 'BTC',
    logo: 'https://cryptologos.cc/logos/bitcoin-btc-logo.svg',
    price: 67543.21,
    priceChange24h: -2.15,
    priceChange7d: 5.23,
    marketCap: 1330000000000,
    volume24h: 28500000000,
    circulatingSupply: 19700000,
    totalSupply: 21000000,
    maxSupply: 21000000,
    fullyDilutedValuation: 1418407410000,
    rank: 1,
    description: 'Bitcoin is a decentralized cryptocurrency originally described in a 2008 whitepaper by a person, or group of people, using the alias Satoshi Nakamoto.',
    website: 'https://bitcoin.org',
    twitter: 'https://twitter.com/bitcoin',
    tags: ['PoW', 'Layer 1', 'Store of Value']
  },
  {
    id: 'ethereum',
    name: 'Ethereum',
    symbol: 'ETH',
    logo: 'https://cryptologos.cc/logos/ethereum-eth-logo.svg',
    price: 3521.45,
    priceChange24h: 1.82,
    priceChange7d: -3.45,
    marketCap: 423000000000,
    volume24h: 15200000000,
    circulatingSupply: 120150000,
    totalSupply: 120150000,
    fullyDilutedValuation: 423000000000,
    rank: 2,
    description: 'Ethereum is a decentralized open-source blockchain system that features its own cryptocurrency, Ether. ETH works as a platform for numerous other cryptocurrencies.',
    website: 'https://ethereum.org',
    twitter: 'https://twitter.com/ethereum',
    github: 'https://github.com/ethereum',
    tags: ['PoS', 'Smart Contracts', 'DeFi']
  },
  {
    id: 'aizc',
    name: 'AI Innovation Chain',
    symbol: 'AIT',
    logo: 'https://api.dicebear.com/7.x/shapes/svg?seed=ait',
    price: 2.589,
    priceChange24h: 15.32,
    priceChange7d: 45.67,
    marketCap: 258900000,
    volume24h: 45600000,
    circulatingSupply: 100000000,
    totalSupply: 1000000000,
    maxSupply: 1000000000,
    fullyDilutedValuation: 2589000000,
    rank: 3,
    description: 'AIT is the native token of AI Innovation Chain, a blockchain platform focused on AI and machine learning applications.',
    website: 'https://aizcspace.com',
    twitter: 'https://twitter.com/aizcspace',
    tags: ['AI', 'Layer 1', 'Web3']
  },
  {
    id: 'aptos',
    name: 'Aptos',
    symbol: 'APT',
    logo: 'https://cryptologos.cc/logos/aptos-apt-logo.svg',
    price: 8.45,
    priceChange24h: -0.52,
    priceChange7d: 2.18,
    marketCap: 3400000000,
    volume24h: 120000000,
    circulatingSupply: 402000000,
    totalSupply: 1102600000,
    fullyDilutedValuation: 9316970000,
    rank: 4,
    description: 'Aptos is a Layer 1 blockchain built with Move programming language, designed for scalability, safety, and reliability.',
    website: 'https://aptosfoundation.org',
    twitter: 'https://twitter.com/aptos_network',
    github: 'https://github.com/aptos-labs',
    tags: ['PoS', 'Move', 'Layer 1']
  },
  {
    id: 'solana',
    name: 'Solana',
    symbol: 'SOL',
    logo: 'https://cryptologos.cc/logos/solana-sol-logo.svg',
    price: 145.32,
    priceChange24h: 8.43,
    priceChange7d: -5.21,
    marketCap: 65000000000,
    volume24h: 3200000000,
    circulatingSupply: 447280000,
    totalSupply: 574530000,
    fullyDilutedValuation: 83490000000,
    rank: 5,
    description: 'Solana is a highly functional open source project that banks on blockchain technology\'s permissionless nature to provide decentralized finance (DeFi) solutions.',
    website: 'https://solana.com',
    twitter: 'https://twitter.com/solana',
    github: 'https://github.com/solana-labs',
    tags: ['PoS', 'Layer 1', 'High Performance']
  },
  {
    id: 'cardano',
    name: 'Cardano',
    symbol: 'ADA',
    logo: 'https://cryptologos.cc/logos/cardano-ada-logo.svg',
    price: 0.4521,
    priceChange24h: -1.23,
    priceChange7d: 3.45,
    marketCap: 16100000000,
    volume24h: 450000000,
    circulatingSupply: 35627000000,
    totalSupply: 45000000000,
    maxSupply: 45000000000,
    fullyDilutedValuation: 20344500000,
    rank: 6,
    description: 'Cardano is a decentralized platform that will allow complex programmable transfers of value in a secure and scalable fashion.',
    website: 'https://cardano.org',
    twitter: 'https://twitter.com/cardano',
    tags: ['PoS', 'Layer 1', 'Smart Contracts']
  },
  {
    id: 'polkadot',
    name: 'Polkadot',
    symbol: 'DOT',
    logo: 'https://cryptologos.cc/logos/polkadot-new-dot-logo.svg',
    price: 7.23,
    priceChange24h: 2.15,
    priceChange7d: -1.87,
    marketCap: 10500000000,
    volume24h: 280000000,
    circulatingSupply: 1452300000,
    totalSupply: 1452300000,
    fullyDilutedValuation: 10500000000,
    rank: 7,
    description: 'Polkadot is an open-source sharding multichain protocol that facilitates the cross-chain transfer of any data or asset types.',
    website: 'https://polkadot.network',
    twitter: 'https://twitter.com/polkadot',
    tags: ['PoS', 'Layer 0', 'Interoperability']
  },
  {
    id: 'chainlink',
    name: 'Chainlink',
    symbol: 'LINK',
    logo: 'https://cryptologos.cc/logos/chainlink-link-logo.svg',
    price: 14.56,
    priceChange24h: 4.32,
    priceChange7d: -2.15,
    marketCap: 8700000000,
    volume24h: 420000000,
    circulatingSupply: 597000000,
    totalSupply: 1000000000,
    fullyDilutedValuation: 14560000000,
    rank: 8,
    description: 'Chainlink is a framework for building Decentralized Oracle Networks (DONs) that bring real-world data onto blockchain networks.',
    website: 'https://chain.link',
    twitter: 'https://twitter.com/chainlink',
    tags: ['Oracle', 'DeFi', 'Infrastructure']
  },
  {
    id: 'polygon',
    name: 'Polygon',
    symbol: 'MATIC',
    logo: 'https://cryptologos.cc/logos/polygon-matic-logo.svg',
    price: 0.7234,
    priceChange24h: -3.45,
    priceChange7d: 1.23,
    marketCap: 6800000000,
    volume24h: 380000000,
    circulatingSupply: 9401000000,
    totalSupply: 10000000000,
    fullyDilutedValuation: 7234000000,
    rank: 9,
    description: 'Polygon is a protocol and a framework for building and connecting Ethereum-compatible blockchain networks.',
    website: 'https://polygon.technology',
    twitter: 'https://twitter.com/0xPolygon',
    tags: ['Layer 2', 'Scaling', 'Ethereum']
  },
  {
    id: 'avalanche',
    name: 'Avalanche',
    symbol: 'AVAX',
    logo: 'https://cryptologos.cc/logos/avalanche-avax-logo.svg',
    price: 35.67,
    priceChange24h: 6.78,
    priceChange7d: -4.32,
    marketCap: 13400000000,
    volume24h: 650000000,
    circulatingSupply: 375800000,
    totalSupply: 435280000,
    maxSupply: 720000000,
    fullyDilutedValuation: 25682400000,
    rank: 10,
    description: 'Avalanche is a layer one blockchain that functions as a platform for decentralized applications and custom blockchain networks.',
    website: 'https://avax.network',
    twitter: 'https://twitter.com/avalancheavax',
    tags: ['PoS', 'Layer 1', 'Subnet']
  },
  {
    id: 'uniswap',
    name: 'Uniswap',
    symbol: 'UNI',
    logo: 'https://cryptologos.cc/logos/uniswap-uni-logo.svg',
    price: 9.87,
    priceChange24h: 3.21,
    priceChange7d: -5.43,
    marketCap: 5920000000,
    volume24h: 180000000,
    circulatingSupply: 600000000,
    totalSupply: 1000000000,
    fullyDilutedValuation: 9870000000,
    rank: 11,
    description: 'Uniswap is a popular decentralized trading protocol, known for its role in facilitating automated trading of decentralized finance (DeFi) tokens.',
    website: 'https://uniswap.org',
    twitter: 'https://twitter.com/Uniswap',
    tags: ['DEX', 'AMM', 'DeFi']
  },
  {
    id: 'aave',
    name: 'Aave',
    symbol: 'AAVE',
    logo: 'https://cryptologos.cc/logos/aave-aave-logo.svg',
    price: 98.45,
    priceChange24h: -1.87,
    priceChange7d: 7.23,
    marketCap: 1470000000,
    volume24h: 95000000,
    circulatingSupply: 14930000,
    totalSupply: 16000000,
    fullyDilutedValuation: 1575200000,
    rank: 12,
    description: 'Aave is a decentralized finance protocol that allows people to lend and borrow crypto.',
    website: 'https://aave.com',
    twitter: 'https://twitter.com/aave',
    tags: ['Lending', 'DeFi', 'Money Market']
  }
];

// 交易对列表
export const MOCK_TRADING_PAIRS: TradingPair[] = [
  {
    id: 'AIT-USDT',
    symbol: 'AIT/USDT',
    baseToken: 'AIT',
    quoteToken: 'USDT',
    price: 2.589,
    priceChange24h: 15.32,
    priceChange24hValue: 0.344,
    volume24h: 45600000,
    volume24hQuote: 118058400,
    high24h: 2.725,
    low24h: 2.234,
    openPrice: 2.245,
    lastPrice: 2.589,
    bidPrice: 2.587,
    askPrice: 2.591,
    bidVolume: 125000,
    askVolume: 98000,
    trades24h: 45678,
    liquidity: 234000000,
    fee: 0.001,
    isFavorite: true
  },
  {
    id: 'BTC-USDT',
    symbol: 'BTC/USDT',
    baseToken: 'BTC',
    quoteToken: 'USDT',
    price: 67543.21,
    priceChange24h: -2.15,
    priceChange24hValue: -1485.12,
    volume24h: 28500000000,
    volume24hQuote: 1925550000000,
    high24h: 69123.45,
    low24h: 66890.12,
    openPrice: 69028.33,
    lastPrice: 67543.21,
    bidPrice: 67541.00,
    askPrice: 67545.50,
    bidVolume: 45.23,
    askVolume: 38.67,
    trades24h: 1234567,
    liquidity: 89000000000,
    fee: 0.001,
    isFavorite: true
  },
  {
    id: 'ETH-USDT',
    symbol: 'ETH/USDT',
    baseToken: 'ETH',
    quoteToken: 'USDT',
    price: 3521.45,
    priceChange24h: 1.82,
    priceChange24hValue: 62.89,
    volume24h: 15200000000,
    volume24hQuote: 53526040000,
    high24h: 3589.12,
    low24h: 3445.67,
    openPrice: 3458.56,
    lastPrice: 3521.45,
    bidPrice: 3520.50,
    askPrice: 3522.40,
    bidVolume: 1256.78,
    askVolume: 987.34,
    trades24h: 987654,
    liquidity: 45600000000,
    fee: 0.001,
    isFavorite: true
  },
  {
    id: 'APT-USDT',
    symbol: 'APT/USDT',
    baseToken: 'APT',
    quoteToken: 'USDT',
    price: 8.45,
    priceChange24h: -0.52,
    priceChange24hValue: -0.044,
    volume24h: 120000000,
    volume24hQuote: 1014000000,
    high24h: 8.67,
    low24h: 8.23,
    openPrice: 8.494,
    lastPrice: 8.45,
    bidPrice: 8.44,
    askPrice: 8.46,
    bidVolume: 45678,
    askVolume: 38901,
    trades24h: 234567,
    liquidity: 890000000,
    fee: 0.001,
    isFavorite: false
  },
  {
    id: 'SOL-USDT',
    symbol: 'SOL/USDT',
    baseToken: 'SOL',
    quoteToken: 'USDT',
    price: 145.32,
    priceChange24h: 8.43,
    priceChange24hValue: 11.29,
    volume24h: 3200000000,
    volume24hQuote: 465024000000,
    high24h: 148.90,
    low24h: 133.45,
    openPrice: 134.03,
    lastPrice: 145.32,
    bidPrice: 145.25,
    askPrice: 145.39,
    bidVolume: 5678.90,
    askVolume: 4321.56,
    trades24h: 567890,
    liquidity: 12000000000,
    fee: 0.001,
    isFavorite: true
  },
  {
    id: 'ETH-BTC',
    symbol: 'ETH/BTC',
    baseToken: 'ETH',
    quoteToken: 'BTC',
    price: 0.0521,
    priceChange24h: 3.87,
    priceChange24hValue: 0.0019,
    volume24h: 450000000,
    volume24hQuote: 23445000,
    high24h: 0.0534,
    low24h: 0.0501,
    openPrice: 0.0502,
    lastPrice: 0.0521,
    bidPrice: 0.0520,
    askPrice: 0.0522,
    bidVolume: 1234.56,
    askVolume: 987.65,
    trades24h: 234567,
    liquidity: 3400000000,
    fee: 0.001,
    isFavorite: false
  },
  {
    id: 'ADA-USDT',
    symbol: 'ADA/USDT',
    baseToken: 'ADA',
    quoteToken: 'USDT',
    price: 0.4521,
    priceChange24h: -1.23,
    priceChange24hValue: -0.0056,
    volume24h: 450000000,
    volume24hQuote: 203445000,
    high24h: 0.4678,
    low24h: 0.4456,
    openPrice: 0.4577,
    lastPrice: 0.4521,
    bidPrice: 0.4519,
    askPrice: 0.4523,
    bidVolume: 2345678,
    askVolume: 1987654,
    trades24h: 345678,
    liquidity: 1200000000,
    fee: 0.001,
    isFavorite: false
  },
  {
    id: 'DOT-USDT',
    symbol: 'DOT/USDT',
    baseToken: 'DOT',
    quoteToken: 'USDT',
    price: 7.23,
    priceChange24h: 2.15,
    priceChange24hValue: 0.152,
    volume24h: 280000000,
    volume24hQuote: 2024400000,
    high24h: 7.45,
    low24h: 7.05,
    openPrice: 7.078,
    lastPrice: 7.23,
    bidPrice: 7.22,
    askPrice: 7.24,
    bidVolume: 345678,
    askVolume: 298765,
    trades24h: 234567,
    liquidity: 890000000,
    fee: 0.001,
    isFavorite: false
  }
];

// 生成订单簿数据
export function generateOrderBook(symbol: string, basePrice: number): OrderBook {
  const bids: OrderBookEntry[] = [];
  const asks: OrderBookEntry[] = [];

  // 生成买单
  let bidPrice = basePrice * 0.999;
  let bidTotal = 0;
  for (let i = 0; i < 15; i++) {
    const amount = Math.random() * 10000 + 1000;
    bidPrice = bidPrice * (0.999 - i * 0.0001);
    bidTotal += amount;
    bids.push({
      price: parseFloat(bidPrice.toFixed(4)),
      amount: parseFloat(amount.toFixed(2)),
      total: parseFloat(bidTotal.toFixed(2)),
      count: Math.floor(Math.random() * 50) + 1
    });
  }

  // 生成卖单
  let askPrice = basePrice * 1.001;
  let askTotal = 0;
  for (let i = 0; i < 15; i++) {
    const amount = Math.random() * 10000 + 1000;
    askPrice = askPrice * (1.001 + i * 0.0001);
    askTotal += amount;
    asks.push({
      price: parseFloat(askPrice.toFixed(4)),
      amount: parseFloat(amount.toFixed(2)),
      total: parseFloat(askTotal.toFixed(2)),
      count: Math.floor(Math.random() * 50) + 1
    });
  }

  return {
    symbol,
    timestamp: Date.now(),
    bids,
    asks
  };
}

// 生成K线数据
export function generateKlineData(symbol: string, basePrice: number, days: number = 30): KlineData[] {
  const data: KlineData[] = [];
  let currentPrice = basePrice * 0.85;
  const now = Date.now();

  for (let i = days; i >= 0; i--) {
    const timestamp = now - i * 24 * 60 * 60 * 1000;
    const volatility = 0.02;
    const change = (Math.random() - 0.5) * 2 * volatility;

    const open = currentPrice;
    const close = currentPrice * (1 + change);
    const high = Math.max(open, close) * (1 + Math.random() * 0.01);
    const low = Math.min(open, close) * (1 - Math.random() * 0.01);
    const volume = Math.random() * 1000000 + 500000;

    data.push({
      timestamp,
      open: parseFloat(open.toFixed(4)),
      high: parseFloat(high.toFixed(4)),
      low: parseFloat(low.toFixed(4)),
      close: parseFloat(close.toFixed(4)),
      volume: parseFloat(volume.toFixed(2))
    });

    currentPrice = close;
  }

  return data;
}

// 模拟交易历史
export const MOCK_TRADE_HISTORY: Trade[] = [
  {
    id: 'trade-001',
    symbol: 'AIT/USDT',
    type: 'buy',
    side: 'long',
    amount: 1000,
    price: 2.456,
    total: 2456,
    fee: 2.456,
    feeCurrency: 'AIT',
    timestamp: '2026-03-22T14:30:00Z',
    status: 'completed',
    txHash: '0xabc123def456',
    orderId: 'order-001'
  },
  {
    id: 'trade-002',
    symbol: 'BTC/USDT',
    type: 'sell',
    side: 'long',
    amount: 0.5,
    price: 68234.56,
    total: 34117.28,
    fee: 34.12,
    feeCurrency: 'USDT',
    timestamp: '2026-03-22T12:15:00Z',
    status: 'completed',
    txHash: '0xdef789ghi012',
    orderId: 'order-002'
  },
  {
    id: 'trade-003',
    symbol: 'ETH/USDT',
    type: 'buy',
    side: 'long',
    amount: 5,
    price: 3489.12,
    total: 17445.60,
    fee: 17.45,
    feeCurrency: 'USDT',
    timestamp: '2026-03-22T10:45:00Z',
    status: 'completed',
    txHash: '0xghi345jkl678',
    orderId: 'order-003'
  },
  {
    id: 'trade-004',
    symbol: 'AIT/USDT',
    type: 'sell',
    side: 'long',
    amount: 500,
    price: 2.678,
    total: 1339,
    fee: 1.339,
    feeCurrency: 'USDT',
    timestamp: '2026-03-21T18:20:00Z',
    status: 'completed',
    txHash: '0xjkl901mno234',
    orderId: 'order-004'
  },
  {
    id: 'trade-005',
    symbol: 'SOL/USDT',
    type: 'buy',
    side: 'long',
    amount: 100,
    price: 134.56,
    total: 13456,
    fee: 13.46,
    feeCurrency: 'USDT',
    timestamp: '2026-03-21T16:30:00Z',
    status: 'completed',
    txHash: '0xmno567pqr890',
    orderId: 'order-005'
  },
  {
    id: 'trade-006',
    symbol: 'APT/USDT',
    type: 'buy',
    side: 'long',
    amount: 500,
    price: 8.23,
    total: 4115,
    fee: 4.12,
    feeCurrency: 'USDT',
    timestamp: '2026-03-21T09:15:00Z',
    status: 'completed',
    txHash: '0xpqr123stu456',
    orderId: 'order-006'
  },
  {
    id: 'trade-007',
    symbol: 'BTC/USDT',
    type: 'buy',
    side: 'long',
    amount: 0.25,
    price: 67890.12,
    total: 16972.53,
    fee: 16.97,
    feeCurrency: 'USDT',
    timestamp: '2026-03-20T20:00:00Z',
    status: 'completed',
    txHash: '0xstu789vwx012',
    orderId: 'order-007'
  },
  {
    id: 'trade-008',
    symbol: 'ETH/USDT',
    type: 'sell',
    side: 'long',
    amount: 3,
    price: 3545.67,
    total: 10637.01,
    fee: 10.64,
    feeCurrency: 'USDT',
    timestamp: '2026-03-20T15:30:00Z',
    status: 'completed',
    txHash: '0xvwx345yza678',
    orderId: 'order-008'
  },
  {
    id: 'trade-009',
    symbol: 'AIT/USDT',
    type: 'buy',
    side: 'long',
    amount: 2000,
    price: 2.234,
    total: 4468,
    fee: 4.47,
    feeCurrency: 'AIT',
    timestamp: '2026-03-20T11:45:00Z',
    status: 'completed',
    txHash: '0xyza901bcd234',
    orderId: 'order-009'
  },
  {
    id: 'trade-010',
    symbol: 'SOL/USDT',
    type: 'sell',
    side: 'long',
    amount: 50,
    price: 138.90,
    total: 6945,
    fee: 6.95,
    feeCurrency: 'USDT',
    timestamp: '2026-03-19T19:20:00Z',
    status: 'completed',
    txHash: '0xbcd567efg890',
    orderId: 'order-010'
  }
];

// 模拟订单
export const MOCK_ORDERS: Order[] = [
  {
    id: 'order-011',
    symbol: 'AIT/USDT',
    type: 'limit',
    side: 'buy',
    status: 'open',
    price: 2.40,
    amount: 5000,
    filled: 0,
    remaining: 5000,
    total: 12000,
    createdAt: '2026-03-22T15:00:00Z',
    updatedAt: '2026-03-22T15:00:00Z'
  },
  {
    id: 'order-012',
    symbol: 'BTC/USDT',
    type: 'limit',
    side: 'sell',
    status: 'open',
    price: 70000,
    amount: 1,
    filled: 0.25,
    remaining: 0.75,
    total: 70000,
    avgFillPrice: 69950,
    createdAt: '2026-03-22T14:00:00Z',
    updatedAt: '2026-03-22T14:30:00Z'
  },
  {
    id: 'order-013',
    symbol: 'ETH/USDT',
    type: 'stop_limit',
    side: 'sell',
    status: 'open',
    price: 3400,
    amount: 10,
    filled: 0,
    remaining: 10,
    total: 34000,
    stopPrice: 3450,
    createdAt: '2026-03-22T13:00:00Z',
    updatedAt: '2026-03-22T13:00:00Z'
  },
  {
    id: 'order-014',
    symbol: 'SOL/USDT',
    type: 'market',
    side: 'buy',
    status: 'filled',
    price: 145.32,
    amount: 100,
    filled: 100,
    remaining: 0,
    total: 14532,
    avgFillPrice: 145.28,
    createdAt: '2026-03-22T12:00:00Z',
    updatedAt: '2026-03-22T12:00:05Z'
  },
  {
    id: 'order-015',
    symbol: 'APT/USDT',
    type: 'limit',
    side: 'buy',
    status: 'cancelled',
    price: 8.00,
    amount: 1000,
    filled: 0,
    remaining: 1000,
    total: 8000,
    createdAt: '2026-03-22T10:00:00Z',
    updatedAt: '2026-03-22T11:00:00Z'
  }
];

// 模拟持仓
export const MOCK_POSITIONS: Position[] = [
  {
    id: 'pos-001',
    symbol: 'AIT/USDT',
    side: 'long',
    size: 15000,
    entryPrice: 2.345,
    markPrice: 2.589,
    margin: 5000,
    leverage: 3,
    unrealizedPnl: 3660,
    unrealizedPnlPercent: 10.40,
    realizedPnl: 1200,
    fundingFee: -15.5,
    openTime: '2026-03-15T08:00:00Z'
  },
  {
    id: 'pos-002',
    symbol: 'BTC/USDT',
    side: 'long',
    size: 2,
    entryPrice: 65432.10,
    markPrice: 67543.21,
    margin: 45000,
    leverage: 2,
    unrealizedPnl: 4222.22,
    unrealizedPnlPercent: 3.23,
    realizedPnl: 0,
    fundingFee: -45.2,
    openTime: '2026-03-20T14:00:00Z'
  },
  {
    id: 'pos-003',
    symbol: 'ETH/USDT',
    side: 'long',
    size: 20,
    entryPrice: 3400.50,
    markPrice: 3521.45,
    margin: 20000,
    leverage: 2,
    unrealizedPnl: 2419,
    unrealizedPnlPercent: 3.56,
    realizedPnl: 500,
    fundingFee: -23.8,
    openTime: '2026-03-18T10:00:00Z'
  },
  {
    id: 'pos-004',
    symbol: 'SOL/USDT',
    side: 'long',
    size: 500,
    entryPrice: 128.50,
    markPrice: 145.32,
    margin: 10000,
    leverage: 5,
    unrealizedPnl: 8410,
    unrealizedPnlPercent: 13.09,
    realizedPnl: 1200,
    fundingFee: -89.5,
    openTime: '2026-03-10T09:00:00Z'
  }
];

// 用户余额
export const MOCK_USER_BALANCES = {
  USDT: 125000.50,
  AIT: 25000,
  BTC: 5.5,
  ETH: 45,
  APT: 15000,
  SOL: 2500,
  ADA: 100000,
  DOT: 25000
};

// 市场统计
export const MOCK_MARKET_STATS = {
  totalVolume24h: 125000000000,
  totalMarketCap: 2850000000000,
  btcDominance: 46.5,
  ethDominance: 14.8,
  fearGreedIndex: 65,
  fearGreedLabel: 'Greed',
  activeCryptocurrencies: 12500,
  markets: 85000
};

// API模拟函数
export const mockTokenMarketApi = {
  getTokens: async () => {
    await new Promise(resolve => setTimeout(resolve, 500));
    return { items: MOCK_TOKENS, total: MOCK_TOKENS.length };
  },
  getToken: async (id: string) => {
    await new Promise(resolve => setTimeout(resolve, 300));
    return MOCK_TOKENS.find(t => t.id === id);
  },
  getTradingPairs: async () => {
    await new Promise(resolve => setTimeout(resolve, 400));
    return { items: MOCK_TRADING_PAIRS, total: MOCK_TRADING_PAIRS.length };
  },
  getOrderBook: async (symbol: string) => {
    await new Promise(resolve => setTimeout(resolve, 200));
    const pair = MOCK_TRADING_PAIRS.find(p => p.symbol === symbol);
    return generateOrderBook(symbol, pair?.price || 100);
  },
  getKlineData: async (symbol: string, days: number = 30) => {
    await new Promise(resolve => setTimeout(resolve, 600));
    const pair = MOCK_TRADING_PAIRS.find(p => p.symbol === symbol);
    return generateKlineData(symbol, pair?.price || 100, days);
  },
  getTradeHistory: async () => {
    await new Promise(resolve => setTimeout(resolve, 400));
    return { items: MOCK_TRADE_HISTORY, total: MOCK_TRADE_HISTORY.length };
  },
  getOrders: async () => {
    await new Promise(resolve => setTimeout(resolve, 300));
    return { items: MOCK_ORDERS, total: MOCK_ORDERS.length };
  },
  getPositions: async () => {
    await new Promise(resolve => setTimeout(resolve, 300));
    return { items: MOCK_POSITIONS, total: MOCK_POSITIONS.length };
  },
  getUserBalances: async () => {
    await new Promise(resolve => setTimeout(resolve, 200));
    return MOCK_USER_BALANCES;
  },
  getMarketStats: async () => {
    await new Promise(resolve => setTimeout(resolve, 300));
    return MOCK_MARKET_STATS;
  }
};

export default {
  tokens: MOCK_TOKENS,
  tradingPairs: MOCK_TRADING_PAIRS,
  tradeHistory: MOCK_TRADE_HISTORY,
  orders: MOCK_ORDERS,
  positions: MOCK_POSITIONS,
  userBalances: MOCK_USER_BALANCES,
  marketStats: MOCK_MARKET_STATS,
  api: mockTokenMarketApi
};

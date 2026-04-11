import { useState, useEffect, useCallback } from 'react';

export interface MarketData {
  price: number;
  change: number;
  volume: number;
  high: number;
  low: number;
  marketCap: number;
  timestamp: number;
}

export interface OrderBookEntry {
  price: number;
  amount: number;
  total: number;
}

export interface OrderBook {
  bids: OrderBookEntry[];
  asks: OrderBookEntry[];
}

export interface Trade {
  price: number;
  amount: number;
  time: string;
  type: 'buy' | 'sell';
  id: string;
}

export interface TradingData {
  marketData: Record<string, MarketData>;
  orderBooks: Record<string, OrderBook>;
  recentTrades: Record<string, Trade[]>;
}

const initialData: TradingData = {
  marketData: {
    'AIZC/USDT': {
      price: 0.2599,
      change: 0.38,
      volume: 186000,
      high: 0.2750,
      low: 0.2450,
      marketCap: 12500000,
      timestamp: Date.now()
    },
    'PROJ/USDT': {
      price: 1.1741,
      change: 0.87,
      volume: 158000,
      high: 1.2100,
      low: 1.1200,
      marketCap: 8500000,
      timestamp: Date.now()
    },
    'EQUITY/USDT': {
      price: 5.7740,
      change: 0.49,
      volume: 109000,
      high: 6.2000,
      low: 5.1000,
      marketCap: 32000000,
      timestamp: Date.now()
    },
    'BTC/USDT': {
      price: 43250.50,
      change: -1.25,
      volume: 2500000,
      high: 44500.00,
      low: 42800.00,
      marketCap: 850000000000,
      timestamp: Date.now()
    },
    'ETH/USDT': {
      price: 2650.75,
      change: 2.15,
      volume: 1800000,
      high: 2700.00,
      low: 2580.00,
      marketCap: 320000000000,
      timestamp: Date.now()
    },
    'SOL/USDT': {
      price: 98.45,
      change: 3.67,
      volume: 850000,
      high: 102.00,
      low: 94.50,
      marketCap: 42000000000,
      timestamp: Date.now()
    },
    'ADA/USDT': {
      price: 0.4850,
      change: -0.85,
      volume: 320000,
      high: 0.4950,
      low: 0.4750,
      marketCap: 17000000000,
      timestamp: Date.now()
    },
    'DOT/USDT': {
      price: 6.85,
      change: 1.45,
      volume: 180000,
      high: 7.20,
      low: 6.50,
      marketCap: 8500000000,
      timestamp: Date.now()
    },
    'MATIC/USDT': {
      price: 0.85,
      change: -2.15,
      volume: 320000,
      high: 0.92,
      low: 0.82,
      marketCap: 8500000000,
      timestamp: Date.now()
    },
    'AVAX/USDT': {
      price: 28.50,
      change: 3.25,
      volume: 450000,
      high: 30.20,
      low: 27.80,
      marketCap: 12000000000,
      timestamp: Date.now()
    },
    'LINK/USDT': {
      price: 14.25,
      change: 1.85,
      volume: 280000,
      high: 14.80,
      low: 13.90,
      marketCap: 8500000000,
      timestamp: Date.now()
    },
    'UNI/USDT': {
      price: 6.45,
      change: -0.75,
      volume: 150000,
      high: 6.80,
      low: 6.20,
      marketCap: 4800000000,
      timestamp: Date.now()
    },
    'ATOM/USDT': {
      price: 8.95,
      change: 2.35,
      volume: 120000,
      high: 9.20,
      low: 8.70,
      marketCap: 3200000000,
      timestamp: Date.now()
    },
    'NEAR/USDT': {
      price: 2.15,
      change: -1.25,
      volume: 180000,
      high: 2.35,
      low: 2.05,
      marketCap: 2800000000,
      timestamp: Date.now()
    },
    'FTM/USDT': {
      price: 0.35,
      change: 4.15,
      volume: 95000,
      high: 0.38,
      low: 0.32,
      marketCap: 1200000000,
      timestamp: Date.now()
    },
    'AAVE/USDT': {
      price: 95.50,
      change: -1.25,
      volume: 180000,
      high: 98.20,
      low: 94.80,
      marketCap: 1400000000,
      timestamp: Date.now()
    },
    'SUSHI/USDT': {
      price: 1.25,
      change: 2.85,
      volume: 75000,
      high: 1.32,
      low: 1.18,
      marketCap: 240000000,
      timestamp: Date.now()
    },
    'CRV/USDT': {
      price: 0.65,
      change: -0.75,
      volume: 65000,
      high: 0.68,
      low: 0.62,
      marketCap: 680000000,
      timestamp: Date.now()
    },
    'COMP/USDT': {
      price: 45.80,
      change: 1.45,
      volume: 85000,
      high: 47.20,
      low: 44.50,
      marketCap: 320000000,
      timestamp: Date.now()
    },
    'MKR/USDT': {
      price: 1250.00,
      change: 0.85,
      volume: 45000,
      high: 1280.00,
      low: 1230.00,
      marketCap: 1200000000,
      timestamp: Date.now()
    },
    'SNX/USDT': {
      price: 2.85,
      change: -2.15,
      volume: 95000,
      high: 2.95,
      low: 2.75,
      marketCap: 900000000,
      timestamp: Date.now()
    },
    'YFI/USDT': {
      price: 8500.00,
      change: 3.25,
      volume: 25000,
      high: 8800.00,
      low: 8200.00,
      marketCap: 280000000,
      timestamp: Date.now()
    },
    '1INCH/USDT': {
      price: 0.45,
      change: 1.85,
      volume: 120000,
      high: 0.48,
      low: 0.42,
      marketCap: 680000000,
      timestamp: Date.now()
    },
    'BAL/USDT': {
      price: 3.25,
      change: -1.45,
      volume: 55000,
      high: 3.45,
      low: 3.15,
      marketCap: 180000000,
      timestamp: Date.now()
    },
    'LTC/USDT': {
      price: 68.50,
      change: 2.15,
      volume: 320000,
      high: 70.20,
      low: 66.80,
      marketCap: 5000000000,
      timestamp: Date.now()
    },
    'BCH/USDT': {
      price: 245.80,
      change: -0.85,
      volume: 180000,
      high: 250.00,
      low: 240.50,
      marketCap: 4800000000,
      timestamp: Date.now()
    },
    'XRP/USDT': {
      price: 0.52,
      change: 1.25,
      volume: 850000,
      high: 0.54,
      low: 0.50,
      marketCap: 28000000000,
      timestamp: Date.now()
    },
    'DOGE/USDT': {
      price: 0.085,
      change: 3.45,
      volume: 650000,
      high: 0.088,
      low: 0.082,
      marketCap: 12000000000,
      timestamp: Date.now()
    },
    'SHIB/USDT': {
      price: 0.0000085,
      change: -2.15,
      volume: 450000,
      high: 0.0000092,
      low: 0.0000080,
      marketCap: 5000000000,
      timestamp: Date.now()
    }
  },
  orderBooks: {
    'AIZC/USDT': {
      bids: [
        { price: 0.2598, amount: 1000, total: 259.8 },
        { price: 0.2597, amount: 2500, total: 649.25 },
        { price: 0.2596, amount: 1500, total: 389.4 },
        { price: 0.2595, amount: 3000, total: 778.5 },
        { price: 0.2594, amount: 2000, total: 518.8 },
        { price: 0.2593, amount: 1800, total: 466.74 },
        { price: 0.2592, amount: 2200, total: 570.24 },
      ],
      asks: [
        { price: 0.2600, amount: 1200, total: 312 },
        { price: 0.2601, amount: 1800, total: 468.18 },
        { price: 0.2602, amount: 2200, total: 572.44 },
        { price: 0.2603, amount: 1600, total: 416.48 },
        { price: 0.2604, amount: 2800, total: 729.12 },
        { price: 0.2605, amount: 1900, total: 494.95 },
        { price: 0.2606, amount: 2100, total: 547.26 },
      ]
    },
    'PROJ/USDT': {
      bids: [
        { price: 1.1740, amount: 500, total: 587 },
        { price: 1.1739, amount: 800, total: 939.12 },
        { price: 1.1738, amount: 1200, total: 1408.56 },
        { price: 1.1737, amount: 600, total: 704.22 },
        { price: 1.1736, amount: 900, total: 1056.24 },
        { price: 1.1735, amount: 750, total: 880.125 },
        { price: 1.1734, amount: 1100, total: 1290.74 },
      ],
      asks: [
        { price: 1.1742, amount: 700, total: 821.94 },
        { price: 1.1743, amount: 1000, total: 1174.3 },
        { price: 1.1744, amount: 800, total: 939.52 },
        { price: 1.1745, amount: 1200, total: 1409.4 },
        { price: 1.1746, amount: 600, total: 704.76 },
        { price: 1.1747, amount: 850, total: 998.495 },
        { price: 1.1748, amount: 950, total: 1116.06 },
      ]
    },
    'EQUITY/USDT': {
      bids: [
        { price: 5.7739, amount: 100, total: 577.39 },
        { price: 5.7738, amount: 150, total: 866.07 },
        { price: 5.7737, amount: 200, total: 1154.74 },
        { price: 5.7736, amount: 120, total: 692.832 },
        { price: 5.7735, amount: 180, total: 1039.23 },
        { price: 5.7734, amount: 130, total: 750.542 },
        { price: 5.7733, amount: 170, total: 981.461 },
      ],
      asks: [
        { price: 5.7741, amount: 80, total: 461.928 },
        { price: 5.7742, amount: 120, total: 692.904 },
        { price: 5.7743, amount: 100, total: 577.43 },
        { price: 5.7744, amount: 150, total: 866.16 },
        { price: 5.7745, amount: 90, total: 519.705 },
        { price: 5.7746, amount: 110, total: 635.206 },
        { price: 5.7747, amount: 140, total: 809.458 },
      ]
    },
    'BTC/USDT': {
      bids: [
        { price: 43250.00, amount: 0.5, total: 21625 },
        { price: 43249.50, amount: 0.8, total: 34599.6 },
        { price: 43249.00, amount: 1.2, total: 51898.8 },
        { price: 43248.50, amount: 0.6, total: 25949.1 },
        { price: 43248.00, amount: 0.9, total: 38923.2 },
        { price: 43247.50, amount: 0.7, total: 30273.25 },
        { price: 43247.00, amount: 1.1, total: 47671.7 },
      ],
      asks: [
        { price: 43251.00, amount: 0.7, total: 30275.7 },
        { price: 43251.50, amount: 1.0, total: 43251.5 },
        { price: 43252.00, amount: 0.8, total: 34601.6 },
        { price: 43252.50, amount: 1.2, total: 51903 },
        { price: 43253.00, amount: 0.6, total: 25951.8 },
        { price: 43253.50, amount: 0.9, total: 38928.15 },
        { price: 43254.00, amount: 1.1, total: 47679.4 },
      ]
    },
    'ETH/USDT': {
      bids: [
        { price: 2650.70, amount: 2.5, total: 6626.75 },
        { price: 2650.60, amount: 4.0, total: 10602.4 },
        { price: 2650.50, amount: 6.0, total: 15903 },
        { price: 2650.40, amount: 3.0, total: 7951.2 },
        { price: 2650.30, amount: 4.5, total: 11926.35 },
        { price: 2650.20, amount: 3.5, total: 9275.7 },
        { price: 2650.10, amount: 5.5, total: 14575.55 },
      ],
      asks: [
        { price: 2650.80, amount: 3.5, total: 9277.8 },
        { price: 2650.90, amount: 5.0, total: 13254.5 },
        { price: 2651.00, amount: 4.0, total: 10604 },
        { price: 2651.10, amount: 6.0, total: 15906.6 },
        { price: 2651.20, amount: 3.0, total: 7953.6 },
        { price: 2651.30, amount: 4.5, total: 11930.85 },
        { price: 2651.40, amount: 5.5, total: 14582.7 },
      ]
    },
    'SOL/USDT': {
      bids: [
        { price: 98.44, amount: 25, total: 2461 },
        { price: 98.43, amount: 40, total: 3937.2 },
        { price: 98.42, amount: 60, total: 5905.2 },
        { price: 98.41, amount: 30, total: 2952.3 },
        { price: 98.40, amount: 45, total: 4428 },
        { price: 98.39, amount: 35, total: 3443.65 },
        { price: 98.38, amount: 55, total: 5410.9 },
      ],
      asks: [
        { price: 98.46, amount: 35, total: 3446.1 },
        { price: 98.47, amount: 50, total: 4923.5 },
        { price: 98.48, amount: 40, total: 3939.2 },
        { price: 98.49, amount: 60, total: 5909.4 },
        { price: 98.50, amount: 30, total: 2955 },
        { price: 98.51, amount: 45, total: 4432.95 },
        { price: 98.52, amount: 55, total: 5418.6 },
      ]
    },
    'ADA/USDT': {
      bids: [
        { price: 0.4849, amount: 5000, total: 2424.5 },
        { price: 0.4848, amount: 8000, total: 3878.4 },
        { price: 0.4847, amount: 12000, total: 5816.4 },
        { price: 0.4846, amount: 6000, total: 2907.6 },
        { price: 0.4845, amount: 9000, total: 4360.5 },
        { price: 0.4844, amount: 7000, total: 3390.8 },
        { price: 0.4843, amount: 11000, total: 5327.3 },
      ],
      asks: [
        { price: 0.4851, amount: 7000, total: 3395.7 },
        { price: 0.4852, amount: 10000, total: 4852 },
        { price: 0.4853, amount: 8000, total: 3882.4 },
        { price: 0.4854, amount: 12000, total: 5824.8 },
        { price: 0.4855, amount: 6000, total: 2913 },
        { price: 0.4856, amount: 9000, total: 4370.4 },
        { price: 0.4857, amount: 11000, total: 5342.7 },
      ]
    },
    'DOT/USDT': {
      bids: [
        { price: 6.84, amount: 50, total: 342 },
        { price: 6.83, amount: 80, total: 546.4 },
        { price: 6.82, amount: 120, total: 818.4 },
        { price: 6.81, amount: 60, total: 408.6 },
        { price: 6.80, amount: 90, total: 612 },
        { price: 6.79, amount: 70, total: 475.3 },
        { price: 6.78, amount: 110, total: 745.8 },
      ],
      asks: [
        { price: 6.86, amount: 70, total: 480.2 },
        { price: 6.87, amount: 100, total: 687 },
        { price: 6.88, amount: 80, total: 550.4 },
        { price: 6.89, amount: 120, total: 826.8 },
        { price: 6.90, amount: 60, total: 414 },
        { price: 6.91, amount: 90, total: 621.9 },
        { price: 6.92, amount: 110, total: 761.2 },
      ]
    },
    'MATIC/USDT': {
      bids: [
        { price: 0.849, amount: 5000, total: 4245 },
        { price: 0.848, amount: 8000, total: 6784 },
        { price: 0.847, amount: 12000, total: 10164 },
        { price: 0.846, amount: 6000, total: 5076 },
        { price: 0.845, amount: 9000, total: 7605 },
        { price: 0.844, amount: 7000, total: 5908 },
        { price: 0.843, amount: 11000, total: 9273 },
      ],
      asks: [
        { price: 0.851, amount: 7000, total: 5957 },
        { price: 0.852, amount: 10000, total: 8520 },
        { price: 0.853, amount: 8000, total: 6824 },
        { price: 0.854, amount: 12000, total: 10248 },
        { price: 0.855, amount: 6000, total: 5130 },
        { price: 0.856, amount: 9000, total: 7704 },
        { price: 0.857, amount: 11000, total: 9427 },
      ]
    },
    'AVAX/USDT': {
      bids: [
        { price: 28.49, amount: 25, total: 712.25 },
        { price: 28.48, amount: 40, total: 1139.2 },
        { price: 28.47, amount: 60, total: 1708.2 },
        { price: 28.46, amount: 30, total: 853.8 },
        { price: 28.45, amount: 45, total: 1280.25 },
        { price: 28.44, amount: 35, total: 995.4 },
        { price: 28.43, amount: 55, total: 1563.65 },
      ],
      asks: [
        { price: 28.51, amount: 35, total: 997.85 },
        { price: 28.52, amount: 50, total: 1426 },
        { price: 28.53, amount: 40, total: 1141.2 },
        { price: 28.54, amount: 60, total: 1712.4 },
        { price: 28.55, amount: 30, total: 856.5 },
        { price: 28.56, amount: 45, total: 1285.2 },
        { price: 28.57, amount: 55, total: 1571.35 },
      ]
    },
    'LINK/USDT': {
      bids: [
        { price: 14.24, amount: 100, total: 1424 },
        { price: 14.23, amount: 150, total: 2134.5 },
        { price: 14.22, amount: 200, total: 2844 },
        { price: 14.21, amount: 120, total: 1705.2 },
        { price: 14.20, amount: 180, total: 2556 },
        { price: 14.19, amount: 130, total: 1844.7 },
        { price: 14.18, amount: 170, total: 2410.6 },
      ],
      asks: [
        { price: 14.26, amount: 80, total: 1140.8 },
        { price: 14.27, amount: 120, total: 1712.4 },
        { price: 14.28, amount: 100, total: 1428 },
        { price: 14.29, amount: 150, total: 2143.5 },
        { price: 14.30, amount: 90, total: 1287 },
        { price: 14.31, amount: 110, total: 1574.1 },
        { price: 14.32, amount: 160, total: 2291.2 },
      ]
    },
    'UNI/USDT': {
      bids: [
        { price: 6.44, amount: 200, total: 1288 },
        { price: 6.43, amount: 300, total: 1929 },
        { price: 6.42, amount: 400, total: 2568 },
        { price: 6.41, amount: 250, total: 1602.5 },
        { price: 6.40, amount: 350, total: 2240 },
        { price: 6.39, amount: 280, total: 1789.2 },
        { price: 6.38, amount: 320, total: 2041.6 },
      ],
      asks: [
        { price: 6.46, amount: 150, total: 969 },
        { price: 6.47, amount: 250, total: 1617.5 },
        { price: 6.48, amount: 200, total: 1296 },
        { price: 6.49, amount: 300, total: 1947 },
        { price: 6.50, amount: 180, total: 1170 },
        { price: 6.51, amount: 220, total: 1432.2 },
        { price: 6.52, amount: 270, total: 1760.4 },
      ]
    },
    'ATOM/USDT': {
      bids: [
        { price: 8.94, amount: 50, total: 447 },
        { price: 8.93, amount: 80, total: 714.4 },
        { price: 8.92, amount: 120, total: 1070.4 },
        { price: 8.91, amount: 60, total: 534.6 },
        { price: 8.90, amount: 90, total: 801 },
        { price: 8.89, amount: 70, total: 622.3 },
        { price: 8.88, amount: 110, total: 976.8 },
      ],
      asks: [
        { price: 8.96, amount: 70, total: 627.2 },
        { price: 8.97, amount: 100, total: 897 },
        { price: 8.98, amount: 80, total: 718.4 },
        { price: 8.99, amount: 120, total: 1078.8 },
        { price: 9.00, amount: 60, total: 540 },
        { price: 9.01, amount: 90, total: 810.9 },
        { price: 9.02, amount: 110, total: 992.2 },
      ]
    },
    'NEAR/USDT': {
      bids: [
        { price: 2.14, amount: 1000, total: 2140 },
        { price: 2.13, amount: 1500, total: 3195 },
        { price: 2.12, amount: 2000, total: 4240 },
        { price: 2.11, amount: 1200, total: 2532 },
        { price: 2.10, amount: 1800, total: 3780 },
        { price: 2.09, amount: 1400, total: 2926 },
        { price: 2.08, amount: 1900, total: 3952 },
      ],
      asks: [
        { price: 2.16, amount: 800, total: 1728 },
        { price: 2.17, amount: 1200, total: 2604 },
        { price: 2.18, amount: 1000, total: 2180 },
        { price: 2.19, amount: 1500, total: 3285 },
        { price: 2.20, amount: 900, total: 1980 },
        { price: 2.21, amount: 1100, total: 2431 },
        { price: 2.22, amount: 1600, total: 3552 },
      ]
    },
    'FTM/USDT': {
      bids: [
        { price: 0.349, amount: 10000, total: 3490 },
        { price: 0.348, amount: 15000, total: 5220 },
        { price: 0.347, amount: 20000, total: 6940 },
        { price: 0.346, amount: 12000, total: 4152 },
        { price: 0.345, amount: 18000, total: 6210 },
        { price: 0.344, amount: 14000, total: 4816 },
        { price: 0.343, amount: 19000, total: 6517 },
      ],
      asks: [
        { price: 0.351, amount: 8000, total: 2808 },
        { price: 0.352, amount: 12000, total: 4224 },
        { price: 0.353, amount: 10000, total: 3530 },
        { price: 0.354, amount: 15000, total: 5310 },
        { price: 0.355, amount: 9000, total: 3195 },
        { price: 0.356, amount: 11000, total: 3916 },
        { price: 0.357, amount: 16000, total: 5712 },
      ]
    },
    'AAVE/USDT': {
      bids: [
        { price: 95.49, amount: 5, total: 477.45 },
        { price: 95.48, amount: 8, total: 763.84 },
        { price: 95.47, amount: 12, total: 1145.64 },
        { price: 95.46, amount: 6, total: 572.76 },
        { price: 95.45, amount: 9, total: 859.05 },
        { price: 95.44, amount: 7, total: 668.08 },
        { price: 95.43, amount: 11, total: 1049.73 },
      ],
      asks: [
        { price: 95.51, amount: 7, total: 668.57 },
        { price: 95.52, amount: 10, total: 955.2 },
        { price: 95.53, amount: 8, total: 764.24 },
        { price: 95.54, amount: 12, total: 1146.48 },
        { price: 95.55, amount: 6, total: 573.3 },
        { price: 95.56, amount: 9, total: 860.04 },
        { price: 95.57, amount: 11, total: 1051.27 },
      ]
    },
    'SUSHI/USDT': {
      bids: [
        { price: 1.249, amount: 2000, total: 2498 },
        { price: 1.248, amount: 3000, total: 3744 },
        { price: 1.247, amount: 4000, total: 4988 },
        { price: 1.246, amount: 2500, total: 3115 },
        { price: 1.245, amount: 3500, total: 4357.5 },
        { price: 1.244, amount: 2800, total: 3483.2 },
        { price: 1.243, amount: 3200, total: 3977.6 },
      ],
      asks: [
        { price: 1.251, amount: 1500, total: 1876.5 },
        { price: 1.252, amount: 2500, total: 3130 },
        { price: 1.253, amount: 2000, total: 2506 },
        { price: 1.254, amount: 3000, total: 3762 },
        { price: 1.255, amount: 1800, total: 2259 },
        { price: 1.256, amount: 2200, total: 2763.2 },
        { price: 1.257, amount: 2700, total: 3393.9 },
      ]
    },
    'CRV/USDT': {
      bids: [
        { price: 0.649, amount: 5000, total: 3245 },
        { price: 0.648, amount: 8000, total: 5184 },
        { price: 0.647, amount: 12000, total: 7764 },
        { price: 0.646, amount: 6000, total: 3876 },
        { price: 0.645, amount: 9000, total: 5805 },
        { price: 0.644, amount: 7000, total: 4508 },
        { price: 0.643, amount: 11000, total: 7073 },
      ],
      asks: [
        { price: 0.651, amount: 7000, total: 4557 },
        { price: 0.652, amount: 10000, total: 6520 },
        { price: 0.653, amount: 8000, total: 5224 },
        { price: 0.654, amount: 12000, total: 7848 },
        { price: 0.655, amount: 6000, total: 3930 },
        { price: 0.656, amount: 9000, total: 5904 },
        { price: 0.657, amount: 11000, total: 7227 },
      ]
    },
    'COMP/USDT': {
      bids: [
        { price: 45.79, amount: 20, total: 915.8 },
        { price: 45.78, amount: 30, total: 1373.4 },
        { price: 45.77, amount: 40, total: 1830.8 },
        { price: 45.76, amount: 25, total: 1144 },
        { price: 45.75, amount: 35, total: 1601.25 },
        { price: 45.74, amount: 28, total: 1280.72 },
        { price: 45.73, amount: 38, total: 1737.74 },
      ],
      asks: [
        { price: 45.81, amount: 15, total: 687.15 },
        { price: 45.82, amount: 25, total: 1145.5 },
        { price: 45.83, amount: 20, total: 916.6 },
        { price: 45.84, amount: 30, total: 1375.2 },
        { price: 45.85, amount: 18, total: 825.3 },
        { price: 45.86, amount: 22, total: 1008.92 },
        { price: 45.87, amount: 32, total: 1467.84 },
      ]
    },
    'MKR/USDT': {
      bids: [
        { price: 1249.99, amount: 0.5, total: 624.995 },
        { price: 1249.98, amount: 0.8, total: 999.984 },
        { price: 1249.97, amount: 1.2, total: 1499.964 },
        { price: 1249.96, amount: 0.6, total: 749.976 },
        { price: 1249.95, amount: 0.9, total: 1124.955 },
        { price: 1249.94, amount: 0.7, total: 874.958 },
        { price: 1249.93, amount: 1.1, total: 1374.923 },
      ],
      asks: [
        { price: 1250.01, amount: 0.7, total: 875.007 },
        { price: 1250.02, amount: 1.0, total: 1250.02 },
        { price: 1250.03, amount: 0.8, total: 1000.024 },
        { price: 1250.04, amount: 1.2, total: 1500.048 },
        { price: 1250.05, amount: 0.6, total: 750.03 },
        { price: 1250.06, amount: 0.9, total: 1125.054 },
        { price: 1250.07, amount: 1.1, total: 1375.077 },
      ]
    },
    'SNX/USDT': {
      bids: [
        { price: 2.849, amount: 1000, total: 2849 },
        { price: 2.848, amount: 1500, total: 4272 },
        { price: 2.847, amount: 2000, total: 5694 },
        { price: 2.846, amount: 1200, total: 3415.2 },
        { price: 2.845, amount: 1800, total: 5121 },
        { price: 2.844, amount: 1400, total: 3981.6 },
        { price: 2.843, amount: 1900, total: 5401.7 },
      ],
      asks: [
        { price: 2.851, amount: 800, total: 2280.8 },
        { price: 2.852, amount: 1200, total: 3422.4 },
        { price: 2.853, amount: 1000, total: 2853 },
        { price: 2.854, amount: 1500, total: 4281 },
        { price: 2.855, amount: 900, total: 2569.5 },
        { price: 2.856, amount: 1100, total: 3141.6 },
        { price: 2.857, amount: 1600, total: 4571.2 },
      ]
    },
    'YFI/USDT': {
      bids: [
        { price: 8499.99, amount: 0.1, total: 849.999 },
        { price: 8499.98, amount: 0.15, total: 1274.997 },
        { price: 8499.97, amount: 0.2, total: 1699.994 },
        { price: 8499.96, amount: 0.12, total: 1019.9952 },
        { price: 8499.95, amount: 0.18, total: 1529.991 },
        { price: 8499.94, amount: 0.14, total: 1189.9916 },
        { price: 8499.93, amount: 0.19, total: 1614.9867 },
      ],
      asks: [
        { price: 8500.01, amount: 0.08, total: 680.0008 },
        { price: 8500.02, amount: 0.12, total: 1020.0024 },
        { price: 8500.03, amount: 0.1, total: 850.003 },
        { price: 8500.04, amount: 0.15, total: 1275.006 },
        { price: 8500.05, amount: 0.09, total: 765.0045 },
        { price: 8500.06, amount: 0.11, total: 935.0066 },
        { price: 8500.07, amount: 0.16, total: 1360.0112 },
      ]
    },
    '1INCH/USDT': {
      bids: [
        { price: 0.449, amount: 10000, total: 4490 },
        { price: 0.448, amount: 15000, total: 6720 },
        { price: 0.447, amount: 20000, total: 8940 },
        { price: 0.446, amount: 12000, total: 5352 },
        { price: 0.445, amount: 18000, total: 8010 },
      ],
      asks: [
        { price: 0.451, amount: 8000, total: 3608 },
        { price: 0.452, amount: 12000, total: 5424 },
        { price: 0.453, amount: 10000, total: 4530 },
        { price: 0.454, amount: 15000, total: 6810 },
        { price: 0.455, amount: 9000, total: 4095 },
      ]
    },
    'BAL/USDT': {
      bids: [
        { price: 3.249, amount: 500, total: 1624.5 },
        { price: 3.248, amount: 800, total: 2598.4 },
        { price: 3.247, amount: 1200, total: 3896.4 },
        { price: 3.246, amount: 600, total: 1947.6 },
        { price: 3.245, amount: 900, total: 2920.5 },
      ],
      asks: [
        { price: 3.251, amount: 700, total: 2275.7 },
        { price: 3.252, amount: 1000, total: 3252 },
        { price: 3.253, amount: 800, total: 2602.4 },
        { price: 3.254, amount: 1200, total: 3904.8 },
        { price: 3.255, amount: 600, total: 1953 },
      ]
    },
    'LTC/USDT': {
      bids: [
        { price: 68.49, amount: 10, total: 684.9 },
        { price: 68.48, amount: 15, total: 1027.2 },
        { price: 68.47, amount: 20, total: 1369.4 },
        { price: 68.46, amount: 12, total: 821.52 },
        { price: 68.45, amount: 18, total: 1232.1 },
      ],
      asks: [
        { price: 68.51, amount: 8, total: 548.08 },
        { price: 68.52, amount: 12, total: 822.24 },
        { price: 68.53, amount: 10, total: 685.3 },
        { price: 68.54, amount: 15, total: 1028.1 },
        { price: 68.55, amount: 9, total: 616.95 },
      ]
    },
    'BCH/USDT': {
      bids: [
        { price: 245.79, amount: 2, total: 491.58 },
        { price: 245.78, amount: 3, total: 737.34 },
        { price: 245.77, amount: 4, total: 983.08 },
        { price: 245.76, amount: 2.5, total: 614.4 },
        { price: 245.75, amount: 3.5, total: 861.125 },
      ],
      asks: [
        { price: 245.81, amount: 1.8, total: 442.458 },
        { price: 245.82, amount: 2.5, total: 614.55 },
        { price: 245.83, amount: 2, total: 491.66 },
        { price: 245.84, amount: 3, total: 737.52 },
        { price: 245.85, amount: 1.8, total: 442.53 },
      ]
    },
    'XRP/USDT': {
      bids: [
        { price: 0.5199, amount: 50000, total: 25995 },
        { price: 0.5198, amount: 80000, total: 41584 },
        { price: 0.5197, amount: 120000, total: 62364 },
        { price: 0.5196, amount: 60000, total: 31176 },
        { price: 0.5195, amount: 90000, total: 46755 },
      ],
      asks: [
        { price: 0.5201, amount: 70000, total: 36407 },
        { price: 0.5202, amount: 100000, total: 52020 },
        { price: 0.5203, amount: 80000, total: 41624 },
        { price: 0.5204, amount: 120000, total: 62448 },
        { price: 0.5205, amount: 60000, total: 31230 },
      ]
    },
    'DOGE/USDT': {
      bids: [
        { price: 0.0849, amount: 100000, total: 8490 },
        { price: 0.0848, amount: 150000, total: 12720 },
        { price: 0.0847, amount: 200000, total: 16940 },
        { price: 0.0846, amount: 120000, total: 10152 },
        { price: 0.0845, amount: 180000, total: 15210 },
      ],
      asks: [
        { price: 0.0851, amount: 80000, total: 6808 },
        { price: 0.0852, amount: 120000, total: 10224 },
        { price: 0.0853, amount: 100000, total: 8530 },
        { price: 0.0854, amount: 150000, total: 12810 },
        { price: 0.0855, amount: 90000, total: 7695 },
      ]
    },
    'SHIB/USDT': {
      bids: [
        { price: 0.00000849, amount: 10000000, total: 84.9 },
        { price: 0.00000848, amount: 15000000, total: 127.2 },
        { price: 0.00000847, amount: 20000000, total: 169.4 },
        { price: 0.00000846, amount: 12000000, total: 101.52 },
        { price: 0.00000845, amount: 18000000, total: 152.1 },
      ],
      asks: [
        { price: 0.00000851, amount: 8000000, total: 68.08 },
        { price: 0.00000852, amount: 12000000, total: 102.24 },
        { price: 0.00000853, amount: 10000000, total: 85.3 },
        { price: 0.00000854, amount: 15000000, total: 128.1 },
        { price: 0.00000855, amount: 9000000, total: 76.95 },
      ]
    }
  },
  recentTrades: {
    'AIZC/USDT': [
      { price: 0.2599, amount: 500, time: '14:32:15', type: 'buy', id: '1' },
      { price: 0.2598, amount: 1200, time: '14:31:42', type: 'sell', id: '2' },
      { price: 0.2600, amount: 800, time: '14:31:18', type: 'buy', id: '3' },
      { price: 0.2597, amount: 1500, time: '14:30:55', type: 'sell', id: '4' },
      { price: 0.2601, amount: 600, time: '14:30:33', type: 'buy', id: '5' },
      { price: 0.2596, amount: 900, time: '14:30:10', type: 'sell', id: '6' },
      { price: 0.2602, amount: 400, time: '14:29:45', type: 'buy', id: '7' },
    ],
    'PROJ/USDT': [
      { price: 1.1741, amount: 300, time: '14:32:10', type: 'buy', id: '8' },
      { price: 1.1740, amount: 500, time: '14:31:35', type: 'sell', id: '9' },
      { price: 1.1742, amount: 400, time: '14:31:12', type: 'buy', id: '10' },
      { price: 1.1739, amount: 600, time: '14:30:48', type: 'sell', id: '11' },
      { price: 1.1743, amount: 350, time: '14:30:25', type: 'buy', id: '12' },
    ],
    'EQUITY/USDT': [
      { price: 5.7740, amount: 50, time: '14:32:05', type: 'buy', id: '13' },
      { price: 5.7739, amount: 80, time: '14:31:28', type: 'sell', id: '14' },
      { price: 5.7741, amount: 60, time: '14:31:05', type: 'buy', id: '15' },
      { price: 5.7738, amount: 90, time: '14:30:42', type: 'sell', id: '16' },
      { price: 5.7742, amount: 45, time: '14:30:18', type: 'buy', id: '17' },
    ],
    'BTC/USDT': [
      { price: 43250.50, amount: 0.15, time: '14:32:00', type: 'buy', id: '18' },
      { price: 43250.00, amount: 0.25, time: '14:31:35', type: 'sell', id: '19' },
      { price: 43251.00, amount: 0.18, time: '14:31:12', type: 'buy', id: '20' },
      { price: 43249.50, amount: 0.30, time: '14:30:48', type: 'sell', id: '21' },
      { price: 43251.50, amount: 0.12, time: '14:30:25', type: 'buy', id: '22' },
    ],
    'ETH/USDT': [
      { price: 2650.75, amount: 1.5, time: '14:31:58', type: 'buy', id: '23' },
      { price: 2650.70, amount: 2.0, time: '14:31:32', type: 'sell', id: '24' },
      { price: 2650.80, amount: 1.8, time: '14:31:08', type: 'buy', id: '25' },
      { price: 2650.65, amount: 2.5, time: '14:30:45', type: 'sell', id: '26' },
      { price: 2650.85, amount: 1.2, time: '14:30:22', type: 'buy', id: '27' },
    ],
    'SOL/USDT': [
      { price: 98.45, amount: 12, time: '14:31:55', type: 'buy', id: '28' },
      { price: 98.44, amount: 18, time: '14:31:28', type: 'sell', id: '29' },
      { price: 98.46, amount: 15, time: '14:31:05', type: 'buy', id: '30' },
      { price: 98.43, amount: 22, time: '14:30:42', type: 'sell', id: '31' },
      { price: 98.47, amount: 10, time: '14:30:18', type: 'buy', id: '32' },
    ],
    'ADA/USDT': [
      { price: 0.4850, amount: 2500, time: '14:31:52', type: 'buy', id: '33' },
      { price: 0.4849, amount: 3500, time: '14:31:25', type: 'sell', id: '34' },
      { price: 0.4851, amount: 2800, time: '14:31:02', type: 'buy', id: '35' },
      { price: 0.4848, amount: 4000, time: '14:30:38', type: 'sell', id: '36' },
      { price: 0.4852, amount: 2000, time: '14:30:15', type: 'buy', id: '37' },
    ],
    'DOT/USDT': [
      { price: 6.85, amount: 25, time: '14:31:48', type: 'buy', id: '38' },
      { price: 6.84, amount: 35, time: '14:31:22', type: 'sell', id: '39' },
      { price: 6.86, amount: 30, time: '14:30:58', type: 'buy', id: '40' },
      { price: 6.83, amount: 40, time: '14:30:35', type: 'sell', id: '41' },
      { price: 6.87, amount: 20, time: '14:30:12', type: 'buy', id: '42' },
    ],
    'MATIC/USDT': [
      { price: 0.85, amount: 5000, time: '14:31:45', type: 'buy', id: '43' },
      { price: 0.849, amount: 8000, time: '14:31:20', type: 'sell', id: '44' },
      { price: 0.851, amount: 6000, time: '14:30:55', type: 'buy', id: '45' },
      { price: 0.848, amount: 10000, time: '14:30:30', type: 'sell', id: '46' },
      { price: 0.852, amount: 4000, time: '14:30:05', type: 'buy', id: '47' },
    ],
    'AVAX/USDT': [
      { price: 28.50, amount: 12, time: '14:31:42', type: 'buy', id: '48' },
      { price: 28.49, amount: 18, time: '14:31:18', type: 'sell', id: '49' },
      { price: 28.51, amount: 15, time: '14:30:52', type: 'buy', id: '50' },
      { price: 28.48, amount: 22, time: '14:30:28', type: 'sell', id: '51' },
      { price: 28.52, amount: 10, time: '14:30:03', type: 'buy', id: '52' },
    ],
    'LINK/USDT': [
      { price: 14.25, amount: 50, time: '14:31:40', type: 'buy', id: '53' },
      { price: 14.24, amount: 80, time: '14:31:15', type: 'sell', id: '54' },
      { price: 14.26, amount: 60, time: '14:30:50', type: 'buy', id: '55' },
      { price: 14.23, amount: 100, time: '14:30:25', type: 'sell', id: '56' },
      { price: 14.27, amount: 40, time: '14:30:00', type: 'buy', id: '57' },
    ],
    'UNI/USDT': [
      { price: 6.45, amount: 100, time: '14:31:38', type: 'buy', id: '58' },
      { price: 6.44, amount: 150, time: '14:31:12', type: 'sell', id: '59' },
      { price: 6.46, amount: 120, time: '14:30:47', type: 'buy', id: '60' },
      { price: 6.43, amount: 200, time: '14:30:22', type: 'sell', id: '61' },
      { price: 6.47, amount: 80, time: '14:29:58', type: 'buy', id: '62' },
    ],
    'ATOM/USDT': [
      { price: 8.95, amount: 25, time: '14:31:35', type: 'buy', id: '63' },
      { price: 8.94, amount: 40, time: '14:31:10', type: 'sell', id: '64' },
      { price: 8.96, amount: 30, time: '14:30:45', type: 'buy', id: '65' },
      { price: 8.93, amount: 50, time: '14:30:20', type: 'sell', id: '66' },
      { price: 8.97, amount: 20, time: '14:29:55', type: 'buy', id: '67' },
    ],
    'NEAR/USDT': [
      { price: 2.15, amount: 500, time: '14:31:33', type: 'buy', id: '68' },
      { price: 2.14, amount: 800, time: '14:31:08', type: 'sell', id: '69' },
      { price: 2.16, amount: 600, time: '14:30:43', type: 'buy', id: '70' },
      { price: 2.13, amount: 1000, time: '14:30:18', type: 'sell', id: '71' },
      { price: 2.17, amount: 400, time: '14:29:53', type: 'buy', id: '72' },
    ],
    'FTM/USDT': [
      { price: 0.35, amount: 5000, time: '14:31:30', type: 'buy', id: '73' },
      { price: 0.349, amount: 8000, time: '14:31:05', type: 'sell', id: '74' },
      { price: 0.351, amount: 6000, time: '14:30:40', type: 'buy', id: '75' },
      { price: 0.348, amount: 10000, time: '14:30:15', type: 'sell', id: '76' },
      { price: 0.352, amount: 4000, time: '14:29:50', type: 'buy', id: '77' },
    ],
    'AAVE/USDT': [
      { price: 95.50, amount: 2, time: '14:31:28', type: 'buy', id: '78' },
      { price: 95.49, amount: 3, time: '14:31:03', type: 'sell', id: '79' },
      { price: 95.51, amount: 2.5, time: '14:30:38', type: 'buy', id: '80' },
      { price: 95.48, amount: 4, time: '14:30:13', type: 'sell', id: '81' },
      { price: 95.52, amount: 1.8, time: '14:29:48', type: 'buy', id: '82' },
    ],
    'SUSHI/USDT': [
      { price: 1.25, amount: 1000, time: '14:31:25', type: 'buy', id: '83' },
      { price: 1.249, amount: 1500, time: '14:31:00', type: 'sell', id: '84' },
      { price: 1.251, amount: 1200, time: '14:30:35', type: 'buy', id: '85' },
      { price: 1.248, amount: 2000, time: '14:30:10', type: 'sell', id: '86' },
      { price: 1.252, amount: 800, time: '14:29:45', type: 'buy', id: '87' },
    ],
    'CRV/USDT': [
      { price: 0.65, amount: 2500, time: '14:31:22', type: 'buy', id: '88' },
      { price: 0.649, amount: 4000, time: '14:30:57', type: 'sell', id: '89' },
      { price: 0.651, amount: 3000, time: '14:30:32', type: 'buy', id: '90' },
      { price: 0.648, amount: 5000, time: '14:30:07', type: 'sell', id: '91' },
      { price: 0.652, amount: 2000, time: '14:29:42', type: 'buy', id: '92' },
    ],
    'COMP/USDT': [
      { price: 45.80, amount: 8, time: '14:31:20', type: 'buy', id: '93' },
      { price: 45.79, amount: 12, time: '14:30:55', type: 'sell', id: '94' },
      { price: 45.81, amount: 10, time: '14:30:30', type: 'buy', id: '95' },
      { price: 45.78, amount: 15, time: '14:30:05', type: 'sell', id: '96' },
      { price: 45.82, amount: 6, time: '14:29:40', type: 'buy', id: '97' },
    ],
    'MKR/USDT': [
      { price: 1250.00, amount: 0.3, time: '14:31:18', type: 'buy', id: '98' },
      { price: 1249.99, amount: 0.5, time: '14:30:53', type: 'sell', id: '99' },
      { price: 1250.01, amount: 0.4, time: '14:30:28', type: 'buy', id: '100' },
      { price: 1249.98, amount: 0.6, time: '14:30:03', type: 'sell', id: '101' },
      { price: 1250.02, amount: 0.25, time: '14:29:38', type: 'buy', id: '102' },
    ],
    'SNX/USDT': [
      { price: 2.85, amount: 400, time: '14:31:15', type: 'buy', id: '103' },
      { price: 2.849, amount: 600, time: '14:30:50', type: 'sell', id: '104' },
      { price: 2.851, amount: 500, time: '14:30:25', type: 'buy', id: '105' },
      { price: 2.848, amount: 800, time: '14:30:00', type: 'sell', id: '106' },
      { price: 2.852, amount: 300, time: '14:29:35', type: 'buy', id: '107' },
    ],
    'YFI/USDT': [
      { price: 8500.00, amount: 0.05, time: '14:31:12', type: 'buy', id: '108' },
      { price: 8499.99, amount: 0.08, time: '14:30:47', type: 'sell', id: '109' },
      { price: 8500.01, amount: 0.06, time: '14:30:22', type: 'buy', id: '110' },
      { price: 8499.98, amount: 0.1, time: '14:29:57', type: 'sell', id: '111' },
      { price: 8500.02, amount: 0.04, time: '14:29:32', type: 'buy', id: '112' },
    ],
    '1INCH/USDT': [
      { price: 0.45, amount: 5000, time: '14:31:10', type: 'buy', id: '113' },
      { price: 0.449, amount: 8000, time: '14:30:45', type: 'sell', id: '114' },
      { price: 0.451, amount: 6000, time: '14:30:20', type: 'buy', id: '115' },
      { price: 0.448, amount: 10000, time: '14:29:55', type: 'sell', id: '116' },
      { price: 0.452, amount: 4000, time: '14:29:30', type: 'buy', id: '117' },
    ],
    'BAL/USDT': [
      { price: 3.25, amount: 200, time: '14:31:08', type: 'buy', id: '118' },
      { price: 3.249, amount: 300, time: '14:30:43', type: 'sell', id: '119' },
      { price: 3.251, amount: 250, time: '14:30:18', type: 'buy', id: '120' },
      { price: 3.248, amount: 400, time: '14:29:53', type: 'sell', id: '121' },
      { price: 3.252, amount: 150, time: '14:29:28', type: 'buy', id: '122' },
    ],
    'LTC/USDT': [
      { price: 68.50, amount: 4, time: '14:31:05', type: 'buy', id: '123' },
      { price: 68.49, amount: 6, time: '14:30:40', type: 'sell', id: '124' },
      { price: 68.51, amount: 5, time: '14:30:15', type: 'buy', id: '125' },
      { price: 68.48, amount: 8, time: '14:29:50', type: 'sell', id: '126' },
      { price: 68.52, amount: 3, time: '14:29:25', type: 'buy', id: '127' },
    ],
    'BCH/USDT': [
      { price: 245.80, amount: 0.8, time: '14:31:03', type: 'buy', id: '128' },
      { price: 245.79, amount: 1.2, time: '14:30:38', type: 'sell', id: '129' },
      { price: 245.81, amount: 1.0, time: '14:30:13', type: 'buy', id: '130' },
      { price: 245.78, amount: 1.5, time: '14:29:48', type: 'sell', id: '131' },
      { price: 245.82, amount: 0.6, time: '14:29:23', type: 'buy', id: '132' },
    ],
    'XRP/USDT': [
      { price: 0.52, amount: 25000, time: '14:31:00', type: 'buy', id: '133' },
      { price: 0.5199, amount: 40000, time: '14:30:35', type: 'sell', id: '134' },
      { price: 0.5201, amount: 30000, time: '14:30:10', type: 'buy', id: '135' },
      { price: 0.5198, amount: 50000, time: '14:29:45', type: 'sell', id: '136' },
      { price: 0.5202, amount: 20000, time: '14:29:20', type: 'buy', id: '137' },
    ],
    'DOGE/USDT': [
      { price: 0.085, amount: 50000, time: '14:30:58', type: 'buy', id: '138' },
      { price: 0.0849, amount: 80000, time: '14:30:33', type: 'sell', id: '139' },
      { price: 0.0851, amount: 60000, time: '14:30:08', type: 'buy', id: '140' },
      { price: 0.0848, amount: 100000, time: '14:29:43', type: 'sell', id: '141' },
      { price: 0.0852, amount: 40000, time: '14:29:18', type: 'buy', id: '142' },
    ],
    'SHIB/USDT': [
      { price: 0.0000085, amount: 5000000, time: '14:30:55', type: 'buy', id: '143' },
      { price: 0.00000849, amount: 8000000, time: '14:30:30', type: 'sell', id: '144' },
      { price: 0.00000851, amount: 6000000, time: '14:30:05', type: 'buy', id: '145' },
      { price: 0.00000848, amount: 10000000, time: '14:29:40', type: 'sell', id: '146' },
      { price: 0.00000852, amount: 4000000, time: '14:29:15', type: 'buy', id: '147' },
    ]
  }
};

export function useTradingData() {
  const [data, setData] = useState<TradingData>(initialData);
  const [isConnected, setIsConnected] = useState(false);
  const [lastUpdate, setLastUpdate] = useState<number>(Date.now());

  // 模拟实时数据更新
  const updateMarketData = useCallback((pair: string) => {
    setData(prevData => {
      const current = prevData.marketData[pair];
      if (!current) return prevData;

      // 模拟价格波动
      const volatility = 0.02; // 2% 波动率
      const change = (Math.random() - 0.5) * volatility;
      const newPrice = Math.max(0.01, current.price * (1 + change));
      const priceChange = ((newPrice - current.price) / current.price) * 100;

      const updatedMarketData = {
        ...prevData.marketData,
        [pair]: {
          ...current,
          price: newPrice,
          change: priceChange,
          volume: current.volume + Math.random() * 1000,
          high: Math.max(current.high, newPrice),
          low: Math.min(current.low, newPrice),
          timestamp: Date.now()
        }
      };

      return {
        ...prevData,
        marketData: updatedMarketData
      };
    });
  }, []);

  // 模拟订单簿更新
  const updateOrderBook = useCallback((pair: string) => {
    setData(prevData => {
      const current = prevData.orderBooks[pair];
      if (!current) return prevData;

      // 模拟订单簿变化
      const updatedBids = current.bids.map(bid => ({
        ...bid,
        amount: Math.max(0, bid.amount + (Math.random() - 0.5) * 100),
        price: bid.price + (Math.random() - 0.5) * 0.001
      })).sort((a, b) => b.price - a.price);

      const updatedAsks = current.asks.map(ask => ({
        ...ask,
        amount: Math.max(0, ask.amount + (Math.random() - 0.5) * 100),
        price: ask.price + (Math.random() - 0.5) * 0.001
      })).sort((a, b) => a.price - b.price);

      return {
        ...prevData,
        orderBooks: {
          ...prevData.orderBooks,
          [pair]: {
            bids: updatedBids,
            asks: updatedAsks
          }
        }
      };
    });
  }, []);

  // 模拟新交易
  const addNewTrade = useCallback((pair: string) => {
    setData(prevData => {
      const current = prevData.marketData[pair];
      const currentTrades = prevData.recentTrades[pair] || [];
      
      if (!current) return prevData;

      const newTrade: Trade = {
        price: current.price,
        amount: Math.random() * 1000 + 100,
        time: new Date().toLocaleTimeString('en-US', { 
          hour12: false, 
          hour: '2-digit', 
          minute: '2-digit', 
          second: '2-digit' 
        }),
        type: Math.random() > 0.5 ? 'buy' : 'sell',
        id: Date.now().toString()
      };

      const updatedTrades = [newTrade, ...currentTrades].slice(0, 20); // 保留最近20条

      return {
        ...prevData,
        recentTrades: {
          ...prevData.recentTrades,
          [pair]: updatedTrades
        }
      };
    });
  }, []);

  // 启动实时数据更新
  useEffect(() => {
    setIsConnected(true);
    setLastUpdate(Date.now());

    const pairs = Object.keys(initialData.marketData);
    
    // 每2秒更新市场数据
    const marketInterval = setInterval(() => {
      pairs.forEach(pair => {
        updateMarketData(pair);
        updateOrderBook(pair);
        if (Math.random() > 0.7) { // 70% 概率产生新交易
          addNewTrade(pair);
        }
      });
      setLastUpdate(Date.now());
    }, 2000);

    return () => {
      clearInterval(marketInterval);
      setIsConnected(false);
    };
  }, [updateMarketData, updateOrderBook, addNewTrade]);

  // 提交订单
  const submitOrder = useCallback(async (order: {
    pair: string;
    type: 'market' | 'limit';
    side: 'buy' | 'sell';
    price?: number;
    amount: number;
  }) => {
    // 模拟订单提交
    console.log('Submitting order:', order);
    
    // 模拟订单处理延迟
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // 模拟订单成功，添加新交易
    addNewTrade(order.pair);
    
    return { success: true, orderId: Date.now().toString() };
  }, [addNewTrade]);

  return {
    data,
    isConnected,
    lastUpdate,
    submitOrder
  };
}

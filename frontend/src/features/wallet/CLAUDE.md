# Wallet Module - 钱包模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Wallet 模块负责用户的加密钱包管理：
- 💰 钱包地址
- 📜 交易历史
- 💸 转账/收款
- 🔐 密钥管理

## 目录结构

```
wallet/
├── WalletPage.tsx                # 钱包主页
├── TransactionList.tsx           # 交易列表
├── SendPage.tsx                 # 转账页面
├── ReceivePage.tsx               # 收款页面
├── SwapPage.tsx                 # 兑换页面
├── components/
│   ├── WalletCard.tsx            # 钱包卡片
│   ├── TransactionItem.tsx       # 交易项
│   └── AddressQRCode.tsx         # 地址二维码
├── hooks/
│   └── useWallet.ts            # 钱包状态
└── services/
    └── walletApi.ts            # 钱包 API
```

## 核心组件

### WalletCard - 钱包卡片

**功能**：
- 显示钱包地址
- 余额展示
- 复制地址
- 快捷操作按钮

### TransactionList - 交易列表

**功能**：
- 交易历史展示
- 状态筛选
- 分页加载

## 类型定义

```typescript
interface WalletInfo {
  address: string;
  publicKey: string;
  balance: string;
  tokens: TokenBalance[];
  ensName?: string;
}

interface Transaction {
  id: string;
  hash: string;
  type: 'send' | 'receive' | 'swap' | 'approve';
  amount: string;
  token: string;
  status: 'pending' | 'confirmed' | 'failed';
  timestamp: number;
  gas?: string;
  blockNumber?: number;
}

interface TokenBalance {
  symbol: string;
  balance: string;
  price?: string;
  change24h?: number;
}
```

## API 服务

```typescript
// /api/wallet
walletApi.getBalance(): Promise<WalletInfo>
walletApi.getTransactions(params?: PaginationParams): Promise<Transaction[]>
walletApi.sendTransaction(to: string, amount: string): Promise<Transaction>
walletApi.swap(fromToken: string, toToken: string, amount: string): Promise<SwapQuote>
```

## 状态管理

```typescript
interface WalletState {
  wallet: WalletInfo | null;
  transactions: Transaction[];
  isConnecting: boolean;
  error: string | null;
}
```

## 开发进度

| 组件 | 状态 |
|------|------|
| WalletPage | 🔄 |
| TransactionList | 🔄 |
| SendPage | 🔄 |
| ReceivePage | 🔄 |
| SwapPage | 🔄 |

## 依赖

| 依赖 | 说明 |
|------|------|
| wagmi | Web3 钱包连接 |
| @tanstack/react-query | 数据获取 |
| zustand | 状态管理 |

---

**最后更新**: 2026-03-29
**版本**: v1.0.0
**维护者**: GAAS Platform Frontend Team

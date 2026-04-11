# GAAS Platform SDK

TypeScript SDK for interacting with GAAS Platform smart contracts on Aptos blockchain.

## 安装

```bash
npm install @gaas-platform/sdk
# or
yarn add @gaas-platform/sdk
# or
pnpm add @gaas-platform/sdk
```

## 快速开始

```typescript
import { createGaasSDK, Network } from '@gaas-platform/sdk';

// 初始化 SDK
const sdk = createGaasSDK({
  network: Network.TESTNET,
  contractAddress: '0x...', // 你的合约地址
});

// 创建账户
const account = await sdk.wallet.createAccount();

// 查询 AIZC 余额
const balance = await sdk.token.getAIZCBalance(account.accountAddress.toString());
console.log('AIZC Balance:', sdk.token.formatAmount(balance));

// 转账 AIZC
const txHash = await sdk.token.transferAIZC(
  account,
  '0x123...', // 接收地址
  sdk.token.parseAmount('100') // 100 AIZC
);
console.log('Transaction:', txHash);
```

## 功能模块

### 钱包操作 (Wallet)

```typescript
// 创建新账户
const account = await sdk.wallet.createAccount();

// 从私钥导入账户
const account = await sdk.wallet.importAccount('0x...');

// 查询余额
const aptBalance = await sdk.wallet.getBalance(address);
const aizcBalance = await sdk.wallet.getTokenBalance(address, sdk.getAIZCTokenType());

// 转账
const txHash = await sdk.wallet.transferAPT(account, toAddress, amount);
```

### 代币操作 (Token)

```typescript
// 查询代币信息
const aizcInfo = await sdk.token.getAIZCInfo();
const aitInfo = await sdk.token.getAITInfo();

// 查询余额
const aizcBalance = await sdk.token.getAIZCBalance(address);
const aitBalance = await sdk.token.getAITBalance(address);

// 转账
const txHash = await sdk.token.transferAIZC(account, toAddress, amount);

// 铸造 (仅管理员)
const txHash = await sdk.token.mintAIZC(adminAccount, toAddress, amount);

// 销毁
const txHash = await sdk.token.burnAIZC(account, amount);

// 格式化金额
const formatted = sdk.token.formatAmount(BigInt('100000000')); // "1"
const parsed = sdk.token.parseAmount('1'); // BigInt('100000000')
```

### 代币锁定 (TokenLock)

```typescript
// 锁定代币
const txHash = await sdk.tokenLock.lock(
  account,
  sdk.token.parseAmount('1000'),
  sdk.getAIZCTokenType()
);

// 查询锁定信息
const lockInfo = await sdk.tokenLock.getLockInfo(address, lockId, sdk.getAIZCTokenType());

// 查询总锁定金额
const totalLocked = await sdk.tokenLock.getTotalLocked(address, sdk.getAIZCTokenType());

// 检查是否可以解锁
const canUnlock = await sdk.tokenLock.canUnlock(address, lockId, sdk.getAIZCTokenType());

// 解锁代币
const txHash = await sdk.tokenLock.unlock(account, lockId, sdk.getAIZCTokenType());

// 批量解锁
const txHash = await sdk.tokenLock.unlockAll(account, sdk.getAIZCTokenType());
```

## 工具函数

```typescript
import {
  formatAddress,
  formatTokenAmount,
  parseTokenAmount,
  formatTimestamp,
  isValidAddress,
  getExplorerTxUrl,
} from '@gaas-platform/sdk';

// 格式化地址
const short = formatAddress('0x1234...5678'); // "0x1234...5678"

// 格式化代币数量
const formatted = formatTokenAmount(BigInt('100000000'), 8, 4); // "1.0000"

// 解析代币数量
const parsed = parseTokenAmount('1.5', 8); // BigInt('150000000')

// 格式化时间
const time = formatTimestamp(1234567890, 'relative'); // "X天前"

// 验证地址
const valid = isValidAddress('0x123...'); // true/false

// 生成浏览器链接
const url = getExplorerTxUrl(txHash, 'testnet');
```

## 类型定义

SDK 提供完整的 TypeScript 类型定义：

```typescript
import type {
  Token,
  Transaction,
  WalletBalance,
  TokenLock,
  MarketOrder,
  LiquidityPool,
  Proposal,
} from '@gaas-platform/sdk';
```

## 配置选项

```typescript
interface GaasSDKConfig {
  network: Network; // MAINNET, TESTNET, DEVNET
  contractAddress: string; // 合约地址
  nodeUrl?: string; // 自定义节点 URL
  faucetUrl?: string; // 自定义 Faucet URL
}
```

## 错误处理

```typescript
import { ErrorCode } from '@gaas-platform/sdk';

try {
  await sdk.token.transferAIZC(account, toAddress, amount);
} catch (error) {
  if (error.code === ErrorCode.INSUFFICIENT_BALANCE) {
    console.error('余额不足');
  } else if (error.code === ErrorCode.TRANSACTION_FAILED) {
    console.error('交易失败');
  }
}
```

## 开发

```bash
# 安装依赖
npm install

# 开发模式
npm run dev

# 构建
npm run build

# 测试
npm run test

# 代码检查
npm run lint

# 格式化
npm run format
```

## 示例

查看 `examples/` 目录获取更多示例代码。

## 文档

完整文档请访问: https://docs.gaas-platform.com

## 许可证

MIT

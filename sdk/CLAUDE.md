# SDK - TypeScript SDK 封装

## 📋 模块职责

SDK 模块提供 TypeScript/JavaScript 封装，用于与 GAAS Platform 的 Aptos 智能合约交互。它简化了区块链操作，提供类型安全的 API，让前端开发者无需深入了解区块链细节即可集成 GAAS 功能。

**核心价值**:
1. 简化区块链交互（钱包、代币、交易）
2. 提供类型安全的 TypeScript API
3. 统一的错误处理和日志记录
4. 完整的文档和示例代码
5. 支持多网络（Mainnet, Testnet, Devnet）

## 目录结构

```
sdk/
├── aptos-sdk/              # Aptos SDK 封装
│   ├── wallet.ts          # 钱包操作
│   ├── token.ts           # 代币操作
│   ├── tokenLock.ts       # 代币锁定
│   ├── marketplace.ts     # 市场操作
│   ├── dex.ts             # DEX 操作
│   ├── launchpad.ts       # Launchpad 操作
│   ├── governance.ts      # 治理操作
│   └── index.ts           # 主入口
├── types/                  # TypeScript 类型定义
│   ├── token.ts           # 代币类型
│   ├── transaction.ts     # 交易类型
│   ├── market.ts          # 市场类型
│   ├── dex.ts             # DEX 类型
│   └── index.ts           # 类型导出
├── utils/                  # 工具函数
│   ├── format.ts          # 格式化工具
│   ├── validation.ts      # 验证工具
│   ├── conversion.ts      # 转换工具
│   └── index.ts           # 工具导出
├── package.json            # NPM 包配置
├── tsconfig.json           # TypeScript 配置
└── README.md               # 使用文档
```

## 核心功能

### 1. SDK 初始化

```typescript
// SDK 配置
interface GaasSDKConfig {
    network: Network;           // MAINNET, TESTNET, DEVNET
    contractAddress: string;    // 合约地址
    nodeUrl?: string;          // 自定义节点 URL
    faucetUrl?: string;        // 自定义 Faucet URL
}

// 网络枚举
enum Network {
    MAINNET = 'mainnet',
    TESTNET = 'testnet',
    DEVNET = 'devnet',
    PRIVATE = 'private',
}

// 创建 SDK 实例
export function createGaasSDK(config: GaasSDKConfig): GaasSDK {
    const aptosClient = new AptosClient(
        config.nodeUrl || getDefaultNodeUrl(config.network)
    );
    
    const faucetClient = config.faucetUrl 
        ? new FaucetClient(config.nodeUrl!, config.faucetUrl)
        : undefined;
    
    return new GaasSDK(aptosClient, faucetClient, config);
}

// SDK 主类
export class GaasSDK {
    public wallet: WalletService;
    public token: TokenService;
    public tokenLock: TokenLockService;
    public marketplace: MarketplaceService;
    public dex: DexService;
    public launchpad: LaunchpadService;
    public governance: GovernanceService;
    
    constructor(
        private aptosClient: AptosClient,
        private faucetClient: FaucetClient | undefined,
        private config: GaasSDKConfig
    ) {
        this.wallet = new WalletService(aptosClient, faucetClient);
        this.token = new TokenService(aptosClient, config.contractAddress);
        this.tokenLock = new TokenLockService(aptosClient, config.contractAddress);
        this.marketplace = new MarketplaceService(aptosClient, config.contractAddress);
        this.dex = new DexService(aptosClient, config.contractAddress);
        this.launchpad = new LaunchpadService(aptosClient, config.contractAddress);
        this.governance = new GovernanceService(aptosClient, config.contractAddress);
    }
    
    // 获取 AIZC 代币类型
    getAIZCTokenType(): string {
        return `${this.config.contractAddress}::aizc::AIZC`;
    }
    
    // 获取 AIT 代币类型
    getAITTokenType(): string {
        return `${this.config.contractAddress}::ait::AIT`;
    }
}
```

### 2. 钱包服务

```typescript
// 钱包服务
export class WalletService {
    constructor(
        private client: AptosClient,
        private faucet?: FaucetClient
    ) {}
    
    // 创建新账户
    async createAccount(): Promise<AptosAccount> {
        return new AptosAccount();
    }
    
    // 从私钥导入账户
    async importAccount(privateKey: string): Promise<AptosAccount> {
        const privateKeyBytes = HexString.ensure(privateKey).toUint8Array();
        return new AptosAccount(privateKeyBytes);
    }
    
    // 从助记词导入账户
    async importFromMnemonic(mnemonic: string, index: number = 0): Promise<AptosAccount> {
        const seed = mnemonicToSeed(mnemonic);
        const derivedKey = derivePath(`m/44'/637'/0'/0'/${index}'`, seed);
        return new AptosAccount(derivedKey.key);
    }
    
    // 查询 APT 余额
    async getBalance(address: string): Promise<bigint> {
        const resources = await this.client.getAccountResources(address);
        const coinResource = resources.find(
            r => r.type === '0x1::coin::CoinStore<0x1::aptos_coin::AptosCoin>'
        );
        
        if (!coinResource) {
            return BigInt(0);
        }
        
        return BigInt((coinResource.data as any).coin.value);
    }
    
    // 查询代币余额
    async getTokenBalance(address: string, tokenType: string): Promise<bigint> {
        const resources = await this.client.getAccountResources(address);
        const coinResource = resources.find(
            r => r.type === `0x1::coin::CoinStore<${tokenType}>`
        );
        
        if (!coinResource) {
            return BigInt(0);
        }
        
        return BigInt((coinResource.data as any).coin.value);
    }
    
    // 转账 APT
    async transferAPT(
        from: AptosAccount,
        to: string,
        amount: bigint
    ): Promise<string> {
        const payload: Types.TransactionPayload = {
            type: 'entry_function_payload',
            function: '0x1::coin::transfer',
            type_arguments: ['0x1::aptos_coin::AptosCoin'],
            arguments: [to, amount.toString()],
        };
        
        const txnRequest = await this.client.generateTransaction(
            from.address(),
            payload
        );
        
        const signedTxn = await this.client.signTransaction(from, txnRequest);
        const txnResult = await this.client.submitTransaction(signedTxn);
        await this.client.waitForTransaction(txnResult.hash);
        
        return txnResult.hash;
    }
    
    // 从 Faucet 获取测试币
    async fundAccount(address: string, amount: number = 100_000_000): Promise<void> {
        if (!this.faucet) {
            throw new Error('Faucet not available');
        }
        
        await this.faucet.fundAccount(address, amount);
    }
}
```

### 3. 代币服务

```typescript
// 代币服务
export class TokenService {
    constructor(
        private client: AptosClient,
        private contractAddress: string
    ) {}
    
    // 查询 AIZC 信息
    async getAIZCInfo(): Promise<TokenInfo> {
        return this.getTokenInfo(`${this.contractAddress}::aizc::AIZC`);
    }
    
    // 查询 AIT 信息
    async getAITInfo(): Promise<TokenInfo> {
        return this.getTokenInfo(`${this.contractAddress}::ait::AIT`);
    }
    
    // 查询代币信息
    async getTokenInfo(tokenType: string): Promise<TokenInfo> {
        const resource = await this.client.getAccountResource(
            this.contractAddress,
            `0x1::coin::CoinInfo<${tokenType}>`
        );
        
        const data = resource.data as any;
        return {
            name: data.name,
            symbol: data.symbol,
            decimals: data.decimals,
            supply: BigInt(data.supply.vec[0]?.integer?.vec[0]?.value || 0),
        };
    }
    
    // 查询 AIZC 余额
    async getAIZCBalance(address: string): Promise<bigint> {
        return this.getTokenBalance(
            address,
            `${this.contractAddress}::aizc::AIZC`
        );
    }
    
    // 查询 AIT 余额
    async getAITBalance(address: string): Promise<bigint> {
        return this.getTokenBalance(
            address,
            `${this.contractAddress}::ait::AIT`
        );
    }
    
    // 查询代币余额
    async getTokenBalance(address: string, tokenType: string): Promise<bigint> {
        try {
            const resource = await this.client.getAccountResource(
                address,
                `0x1::coin::CoinStore<${tokenType}>`
            );
            
            return BigInt((resource.data as any).coin.value);
        } catch (error) {
            return BigInt(0);
        }
    }
    
    // 转账 AIZC
    async transferAIZC(
        from: AptosAccount,
        to: string,
        amount: bigint
    ): Promise<string> {
        return this.transferToken(
            from,
            to,
            amount,
            `${this.contractAddress}::aizc::AIZC`
        );
    }
    
    // 转账 AIT
    async transferAIT(
        from: AptosAccount,
        to: string,
        amount: bigint
    ): Promise<string> {
        return this.transferToken(
            from,
            to,
            amount,
            `${this.contractAddress}::ait::AIT`
        );
    }
    
    // 转账代币
    async transferToken(
        from: AptosAccount,
        to: string,
        amount: bigint,
        tokenType: string
    ): Promise<string> {
        const payload: Types.TransactionPayload = {
            type: 'entry_function_payload',
            function: '0x1::coin::transfer',
            type_arguments: [tokenType],
            arguments: [to, amount.toString()],
        };
        
        const txnRequest = await this.client.generateTransaction(
            from.address(),
            payload
        );
        
        const signedTxn = await this.client.signTransaction(from, txnRequest);
        const txnResult = await this.client.submitTransaction(signedTxn);
        await this.client.waitForTransaction(txnResult.hash);
        
        return txnResult.hash;
    }
    
    // 铸造代币（仅管理员）
    async mintAIZC(
        admin: AptosAccount,
        to: string,
        amount: bigint
    ): Promise<string> {
        const payload: Types.TransactionPayload = {
            type: 'entry_function_payload',
            function: `${this.contractAddress}::aizc::mint`,
            type_arguments: [],
            arguments: [to, amount.toString()],
        };
        
        return this.submitTransaction(admin, payload);
    }
    
    // 销毁代币
    async burnAIZC(
        account: AptosAccount,
        amount: bigint
    ): Promise<string> {
        const payload: Types.TransactionPayload = {
            type: 'entry_function_payload',
            function: `${this.contractAddress}::aizc::burn`,
            type_arguments: [],
            arguments: [amount.toString()],
        };
        
        return this.submitTransaction(account, payload);
    }
    
    // 格式化金额
    formatAmount(amount: bigint, decimals: number = 8): string {
        return formatTokenAmount(amount, decimals);
    }
    
    // 解析金额
    parseAmount(amount: string, decimals: number = 8): bigint {
        return parseTokenAmount(amount, decimals);
    }
    
    // 提交交易
    private async submitTransaction(
        account: AptosAccount,
        payload: Types.TransactionPayload
    ): Promise<string> {
        const txnRequest = await this.client.generateTransaction(
            account.address(),
            payload
        );
        
        const signedTxn = await this.client.signTransaction(account, txnRequest);
        const txnResult = await this.client.submitTransaction(signedTxn);
        await this.client.waitForTransaction(txnResult.hash);
        
        return txnResult.hash;
    }
}
```

### 4. 代币锁定服务

```typescript
// 代币锁定服务
export class TokenLockService {
    constructor(
        private client: AptosClient,
        private contractAddress: string
    ) {}
    
    // 锁定代币
    async lock(
        account: AptosAccount,
        amount: bigint,
        tokenType: string,
        lockDuration: number = 30 * 24 * 60 * 60 // 30天
    ): Promise<string> {
        const payload: Types.TransactionPayload = {
            type: 'entry_function_payload',
            function: `${this.contractAddress}::token_lock::lock`,
            type_arguments: [tokenType],
            arguments: [amount.toString(), lockDuration.toString()],
        };
        
        return this.submitTransaction(account, payload);
    }
    
    // 查询锁定信息
    async getLockInfo(
        address: string,
        lockId: number,
        tokenType: string
    ): Promise<TokenLockInfo> {
        const resource = await this.client.getAccountResource(
            address,
            `${this.contractAddress}::token_lock::LockStore<${tokenType}>`
        );
        
        const locks = (resource.data as any).locks;
        const lock = locks.find((l: any) => l.id === lockId);
        
        if (!lock) {
            throw new Error('Lock not found');
        }
        
        return {
            id: lock.id,
            amount: BigInt(lock.amount),
            lockedAt: lock.locked_at,
            unlockAt: lock.unlock_at,
            unlocked: lock.unlocked,
        };
    }
    
    // 查询总锁定金额
    async getTotalLocked(address: string, tokenType: string): Promise<bigint> {
        try {
            const resource = await this.client.getAccountResource(
                address,
                `${this.contractAddress}::token_lock::LockStore<${tokenType}>`
            );
            
            const locks = (resource.data as any).locks;
            let total = BigInt(0);
            
            for (const lock of locks) {
                if (!lock.unlocked) {
                    total += BigInt(lock.amount);
                }
            }
            
            return total;
        } catch (error) {
            return BigInt(0);
        }
    }
    
    // 检查是否可以解锁
    async canUnlock(
        address: string,
        lockId: number,
        tokenType: string
    ): Promise<boolean> {
        const lockInfo = await this.getLockInfo(address, lockId, tokenType);
        const now = Math.floor(Date.now() / 1000);
        return !lockInfo.unlocked && now >= lockInfo.unlockAt;
    }
    
    // 解锁代币
    async unlock(
        account: AptosAccount,
        lockId: number,
        tokenType: string
    ): Promise<string> {
        const payload: Types.TransactionPayload = {
            type: 'entry_function_payload',
            function: `${this.contractAddress}::token_lock::unlock`,
            type_arguments: [tokenType],
            arguments: [lockId.toString()],
        };
        
        return this.submitTransaction(account, payload);
    }
    
    // 批量解锁所有可解锁的代币
    async unlockAll(
        account: AptosAccount,
        tokenType: string
    ): Promise<string> {
        const payload: Types.TransactionPayload = {
            type: 'entry_function_payload',
            function: `${this.contractAddress}::token_lock::unlock_all`,
            type_arguments: [tokenType],
            arguments: [],
        };
        
        return this.submitTransaction(account, payload);
    }
    
    // 提交交易
    private async submitTransaction(
        account: AptosAccount,
        payload: Types.TransactionPayload
    ): Promise<string> {
        const txnRequest = await this.client.generateTransaction(
            account.address(),
            payload
        );
        
        const signedTxn = await this.client.signTransaction(account, txnRequest);
        const txnResult = await this.client.submitTransaction(signedTxn);
        await this.client.waitForTransaction(txnResult.hash);
        
        return txnResult.hash;
    }
}
```

### 5. 工具函数

```typescript
// 格式化地址
export function formatAddress(address: string, length: number = 8): string {
    if (address.length <= length * 2) {
        return address;
    }
    return `${address.slice(0, length)}...${address.slice(-length)}`;
}

// 格式化代币数量
export function formatTokenAmount(
    amount: bigint,
    decimals: number,
    displayDecimals?: number
): string {
    const divisor = BigInt(10 ** decimals);
    const integerPart = amount / divisor;
    const fractionalPart = amount % divisor;
    
    let result = integerPart.toString();
    
    if (fractionalPart > 0) {
        const fractionalStr = fractionalPart.toString().padStart(decimals, '0');
        const trimmed = displayDecimals !== undefined
            ? fractionalStr.slice(0, displayDecimals)
            : fractionalStr.replace(/0+$/, '');
        
        if (trimmed) {
            result += '.' + trimmed;
        }
    }
    
    return result;
}

// 解析代币数量
export function parseTokenAmount(amount: string, decimals: number): bigint {
    const [integerPart, fractionalPart = ''] = amount.split('.');
    const paddedFractional = fractionalPart.padEnd(decimals, '0').slice(0, decimals);
    const combined = integerPart + paddedFractional;
    return BigInt(combined);
}

// 格式化时间戳
export function formatTimestamp(
    timestamp: number,
    format: 'relative' | 'absolute' = 'relative'
): string {
    const date = new Date(timestamp * 1000);
    
    if (format === 'absolute') {
        return date.toLocaleString();
    }
    
    const now = Date.now();
    const diff = now - date.getTime();
    const seconds = Math.floor(diff / 1000);
    const minutes = Math.floor(seconds / 60);
    const hours = Math.floor(minutes / 60);
    const days = Math.floor(hours / 24);
    
    if (days > 0) return `${days}天前`;
    if (hours > 0) return `${hours}小时前`;
    if (minutes > 0) return `${minutes}分钟前`;
    return `${seconds}秒前`;
}

// 验证地址
export function isValidAddress(address: string): boolean {
    return /^0x[a-fA-F0-9]{64}$/.test(address);
}

// 生成浏览器链接
export function getExplorerTxUrl(txHash: string, network: Network): string {
    const baseUrls = {
        [Network.MAINNET]: 'https://explorer.aptoslabs.com',
        [Network.TESTNET]: 'https://explorer.aptoslabs.com',
        [Network.DEVNET]: 'https://explorer.aptoslabs.com',
        [Network.PRIVATE]: 'http://localhost:8080',
    };
    
    return `${baseUrls[network]}/txn/${txHash}?network=${network}`;
}
```

## 类型定义

```typescript
// 代币信息
export interface TokenInfo {
    name: string;
    symbol: string;
    decimals: number;
    supply: bigint;
}

// 代币锁定信息
export interface TokenLockInfo {
    id: number;
    amount: bigint;
    lockedAt: number;
    unlockAt: number;
    unlocked: boolean;
}

// 钱包余额
export interface WalletBalance {
    apt: bigint;
    aizc: bigint;
    ait: bigint;
}

// 交易结果
export interface TransactionResult {
    hash: string;
    success: boolean;
    gasUsed: bigint;
    timestamp: number;
}

// 错误码
export enum ErrorCode {
    INSUFFICIENT_BALANCE = 'INSUFFICIENT_BALANCE',
    TRANSACTION_FAILED = 'TRANSACTION_FAILED',
    INVALID_ADDRESS = 'INVALID_ADDRESS',
    INVALID_AMOUNT = 'INVALID_AMOUNT',
    NETWORK_ERROR = 'NETWORK_ERROR',
    CONTRACT_ERROR = 'CONTRACT_ERROR',
}
```

## 使用示例

### 基础使用
```typescript
import { createGaasSDK, Network } from '@gaas-platform/sdk';

// 初始化 SDK
const sdk = createGaasSDK({
    network: Network.TESTNET,
    contractAddress: '0x...',
});

// 创建账户
const account = await sdk.wallet.createAccount();

// 查询余额
const balance = await sdk.token.getAIZCBalance(account.address().hex());
console.log('AIZC Balance:', sdk.token.formatAmount(balance));

// 转账
const txHash = await sdk.token.transferAIZC(
    account,
    '0x123...',
    sdk.token.parseAmount('100')
);
console.log('Transaction:', txHash);
```

### 代币锁定
```typescript
// 锁定 1000 AIZC
const lockTxHash = await sdk.tokenLock.lock(
    account,
    sdk.token.parseAmount('1000'),
    sdk.getAIZCTokenType()
);

// 查询锁定信息
const lockInfo = await sdk.tokenLock.getLockInfo(
    account.address().hex(),
    0,
    sdk.getAIZCTokenType()
);

// 30天后解锁
if (await sdk.tokenLock.canUnlock(account.address().hex(), 0, sdk.getAIZCTokenType())) {
    const unlockTxHash = await sdk.tokenLock.unlock(
        account,
        0,
        sdk.getAIZCTokenType()
    );
}
```

## 开发指南

### 构建和发布
```bash
# 安装依赖
npm install

# 开发模式
npm run dev

# 构建
npm run build

# 测试
npm run test

# 发布到 npm
npm publish
```

### 版本管理
遵循语义化版本（SemVer）：
- MAJOR: 不兼容的 API 变更
- MINOR: 向后兼容的功能新增
- PATCH: 向后兼容的问题修复

## 相关文档

- [Aptos 开发文档](https://aptos.dev)
- [智能合约文档](../contracts/CLAUDE.md)
- [前端集成指南](../frontend/CLAUDE.md)

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-01-24
**版本**: v1.0.0

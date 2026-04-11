---
name: web3-integration
description: GAAS Web3 钱包和区块链集成指南
trigger:
  - "Web3"
  - "钱包"
  - "区块链"
  - "Aptos"
  - "合约"
---

# Web3 集成 Skill

## 何时使用

集成区块链钱包、调用智能合约时使用本 Skill。

## 技术栈

- **EVM**: Wagmi 2.17 + Viem 2.37
- **Aptos**: @aptos-labs/ts-sdk 1.22 + @aptos-labs/wallet-adapter-react
- **钱包**: Petra, Martian, Pontem, Coinbase

## 钱包连接

### EVM 钱包 (Wagmi)

```typescript
// providers/Web3Provider.tsx
import { WagmiProvider, createConfig, http } from 'wagmi';
import { mainnet, sepolia } from 'wagmi/chains';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { injected, coinbaseWallet, walletConnect } from 'wagmi/connectors';

const config = createConfig({
  chains: [mainnet, sepolia],
  connectors: [
    injected(),
    coinbaseWallet({ appName: 'GAAS Platform' }),
    walletConnect({
      projectId: 'YOUR_PROJECT_ID',
      metadata: {
        name: 'GAAS Platform',
        description: 'AI Application Service Platform',
        url: 'https://gaas.ai',
        icons: ['https://gaas.ai/logo.png'],
      },
    }),
  ],
  transports: {
    [mainnet.id]: http(),
    [sepolia.id]: http(),
  },
});

const queryClient = new QueryClient();

export const Web3Provider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  return (
    <WagmiProvider config={config}>
      <QueryClientProvider client={queryClient}>
        {children}
      </QueryClientProvider>
    </WagmiProvider>
  );
};
```

### Aptos 钱包

```typescript
// providers/AptosProvider.tsx
import { AptosWalletAdapterProvider } from '@aptos-labs/wallet-adapter-react';
import { PetraWallet } from 'petra-plugin-wallet-adapter';
import { MartianWallet } from '@martianwallet/aptos-wallet-adapter';
import { PontemWallet } from '@pontem/wallet-adapter-plugin';

const wallets = [
  new PetraWallet(),
  new MartianWallet(),
  new PontemWallet(),
];

export const AptosProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  return (
    <AptosWalletAdapterProvider
      plugins={wallets}
      autoConnect={true}
      onError={(error) => {
        console.error('Wallet error:', error);
      }}
    >
      {children}
    </AptosWalletAdapterProvider>
  );
};
```

## 钱包连接组件

### EVM 钱包按钮

```typescript
// components/web3/ConnectWalletButton.tsx
import { useAccount, useConnect, useDisconnect } from 'wagmi';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

export const ConnectWalletButton: React.FC = () => {
  const { address, isConnected } = useAccount();
  const { connect, connectors } = useConnect();
  const { disconnect } = useDisconnect();

  if (isConnected) {
    return (
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button variant="outline">
            {address?.slice(0, 6)}...{address?.slice(-4)}
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent>
          <DropdownMenuItem onClick={() => disconnect()}>
            Disconnect
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    );
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button>Connect Wallet</Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        {connectors.map((connector) => (
          <DropdownMenuItem
            key={connector.uid}
            onClick={() => connect({ connector })}
          >
            {connector.name}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
};
```

### Aptos 钱包按钮

```typescript
// components/web3/AptosConnectButton.tsx
import { useWallet } from '@aptos-labs/wallet-adapter-react';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';

export const AptosConnectButton: React.FC = () => {
  const { connect, disconnect, account, connected, wallets } = useWallet();

  if (connected) {
    return (
      <Button variant="outline" onClick={() => disconnect()}>
        {account?.address?.slice(0, 6)}...{account?.address?.slice(-4)}
      </Button>
    );
  }

  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button>Connect Aptos Wallet</Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Connect Wallet</DialogTitle>
        </DialogHeader>
        <div className="grid gap-2">
          {wallets.map((wallet) => (
            <Button
              key={wallet.name}
              variant="outline"
              onClick={() => connect(wallet.name)}
              disabled={!wallet.readyState}
            >
              {wallet.name}
            </Button>
          ))}
        </div>
      </DialogContent>
    </Dialog>
  );
};
```

## 合约交互

### EVM 合约调用

```typescript
// hooks/useTokenContract.ts
import { useReadContract, useWriteContract, useWaitForTransactionReceipt } from 'wagmi';
import { parseUnits, formatUnits } from 'viem';

const TOKEN_ABI = [
  {
    inputs: [{ name: 'account', type: 'address' }],
    name: 'balanceOf',
    outputs: [{ name: '', type: 'uint256' }],
    stateMutability: 'view',
    type: 'function',
  },
  {
    inputs: [
      { name: 'to', type: 'address' },
      { name: 'amount', type: 'uint256' },
    ],
    name: 'transfer',
    outputs: [{ name: '', type: 'bool' }],
    stateMutability: 'nonpayable',
    type: 'function',
  },
] as const;

const TOKEN_ADDRESS = '0x...';

export const useTokenBalance = (address?: string) => {
  const { data, isLoading } = useReadContract({
    address: TOKEN_ADDRESS,
    abi: TOKEN_ABI,
    functionName: 'balanceOf',
    args: address ? [address as `0x${string}`] : undefined,
    query: {
      enabled: !!address,
    },
  });

  return {
    balance: data ? formatUnits(data, 18) : '0',
    isLoading,
  };
};

export const useTokenTransfer = () => {
  const { writeContract, data: hash, isPending } = useWriteContract();
  const { isLoading: isConfirming, isSuccess } = useWaitForTransactionReceipt({
    hash,
  });

  const transfer = (to: string, amount: string) => {
    writeContract({
      address: TOKEN_ADDRESS,
      abi: TOKEN_ABI,
      functionName: 'transfer',
      args: [to as `0x${string}`, parseUnits(amount, 18)],
    });
  };

  return {
    transfer,
    hash,
    isPending,
    isConfirming,
    isSuccess,
  };
};
```

### Aptos 合约调用

```typescript
// hooks/useAptosContract.ts
import { useWallet } from '@aptos-labs/wallet-adapter-react';
import { AptosClient } from 'aptos';

const NODE_URL = 'https://fullnode.mainnet.aptoslabs.com';
const MODULE_ADDRESS = '0x...';
const MODULE_NAME = 'token';

const client = new AptosClient(NODE_URL);

export const useAptosToken = () => {
  const { account, signAndSubmitTransaction } = useWallet();

  const getBalance = async (ownerAddress?: string) => {
    if (!ownerAddress && !account?.address) return '0';

    const address = ownerAddress || account?.address;
    try {
      const resource = await client.getAccountResource(
        address!,
        `${MODULE_ADDRESS}::${MODULE_NAME}::TokenStore`
      );
      return (resource.data as any).balance;
    } catch {
      return '0';
    }
  };

  const transfer = async (to: string, amount: string) => {
    if (!account) throw new Error('Wallet not connected');

    const payload = {
      type: 'entry_function_payload',
      function: `${MODULE_ADDRESS}::${MODULE_NAME}::transfer`,
      type_arguments: [],
      arguments: [to, amount],
    };

    const response = await signAndSubmitTransaction(payload);
    await client.waitForTransaction(response.hash);
    return response.hash;
  };

  return {
    getBalance,
    transfer,
    address: account?.address,
  };
};
```

## 交易状态管理

```typescript
// components/web3/TransactionStatus.tsx
import { useWaitForTransactionReceipt } from 'wagmi';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Loader2, CheckCircle, XCircle } from 'lucide-react';

interface TransactionStatusProps {
  hash?: string;
}

export const TransactionStatus: React.FC<TransactionStatusProps> = ({ hash }) => {
  const { isLoading, isSuccess, isError } = useWaitForTransactionReceipt({
    hash: hash as `0x${string}` | undefined,
  });

  if (!hash) return null;

  if (isLoading) {
    return (
      <Alert>
        <Loader2 className="h-4 w-4 animate-spin" />
        <AlertTitle>Transaction Pending</AlertTitle>
        <AlertDescription>Waiting for confirmation...</AlertDescription>
      </Alert>
    );
  }

  if (isSuccess) {
    return (
      <Alert className="border-green-500">
        <CheckCircle className="h-4 w-4 text-green-500" />
        <AlertTitle>Transaction Confirmed</AlertTitle>
        <AlertDescription>Your transaction has been confirmed.</AlertDescription>
      </Alert>
    );
  }

  if (isError) {
    return (
      <Alert variant="destructive">
        <XCircle className="h-4 w-4" />
        <AlertTitle>Transaction Failed</AlertTitle>
        <AlertDescription>Your transaction failed. Please try again.</AlertDescription>
      </Alert>
    );
  }

  return null;
};
```

## 最佳实践

1. **错误处理**
   - 用户拒绝连接
   - 网络错误
   - 合约调用失败
   - 余额不足

2. **用户体验**
   - 显示连接状态
   - 交易进度提示
   - 清晰的错误信息
   - 重试机制

3. **安全性**
   - 验证合约地址
   - 限制交易金额
   - 使用只读调用优先
   - 用户确认敏感操作

## 相关技能

- `/skill react-patterns` - React 设计模式
- `/skill console-development` - Console 开发

# 中国网络环境代理配置指南

## 概述

由于在中国访问国外区块链服务（如 MetaMask、Arbitrum、Ethereum RPC）可能需要代理，本配置提供了完整的解决方案。

## 配置内容

### 1. Vite 代理配置 (`vite.config.ts`)

已添加以下 RPC 代理端点：

| 代理路径 | 目标服务 | 说明 |
|---------|---------|------|
| `/rpc/arbitrum` | https://arb1.arbitrum.io/rpc | Arbitrum 主网 |
| `/rpc/arbitrum-sepolia` | https://sepolia-rollup.arbitrum.io/rpc | Arbitrum Sepolia 测试网 |
| `/rpc/ethereum` | https://ethereum-rpc.publicnode.com | Ethereum 主网 |
| `/rpc/polygon` | https://polygon-rpc.com | Polygon 主网 |
| `/rpc/base` | https://base-rpc.publicnode.com | Base 主网 |
| `/rpc/aptos` | https://fullnode.testnet.aptoslabs.com | Aptos 测试网 |

### 2. Wagmi 配置 (`src/lib/wagmi.ts`)

添加了 `VITE_NEEDS_PROXY` 环境变量支持：
- 设置为 `true` 时，使用 Vite 代理的 RPC 端点
- 未设置或 `false` 时，直接访问官方 RPC

### 3. 代理配置模块 (`src/config/proxy.ts`)

提供了代理相关的工具函数和配置。

### 4. 启动脚本 (`start-with-proxy.sh`)

自动检测网络环境并配置代理的启动脚本。

## 使用方法

### 方法 1：使用启动脚本（推荐）

```bash
./start-with-proxy.sh
```

脚本会自动：
1. 检测网络环境
2. 配置 HTTP_PROXY/HTTPS_PROXY 环境变量
3. 设置 NO_PROXY 排除内部地址
4. 启动开发服务器

### 方法 2：手动配置环境变量

在终端中设置：

```bash
# 设置代理
export HTTP_PROXY=http://10.54.0.2:20171
export HTTPS_PROXY=http://10.54.0.2:20171
export NO_PROXY="localhost,127.0.0.1,10.*,192.168.*,172.*,*.local,*.aizcspace.com,*.gaas-platform.com"

# 启用代理模式
export VITE_NEEDS_PROXY=true

# 启动开发服务器
npm run dev
```

### 方法 3：使用 npm config

```bash
# 设置 npm 代理
npm config set proxy http://10.54.0.2:20171
npm config set https-proxy http://10.54.0.2:20171

# 启动开发服务器
VITE_NEEDS_PROXY=true npm run dev
```

## 代理排除列表

以下地址不会通过代理访问：

- **本地地址**: `localhost`, `127.0.0.1`
- **私有 IP 段**: `10.*`, `192.168.*`, `172.16.*` - `172.31.*`
- **内部域名**:
  - `*.local`
  - `*.aizcspace.com`, `aizcspace.com`
  - `*.gaas-platform.com`, `gaas-platform.com`
  - `keycloak.aizcspace.com`
  - `api.aizcspace.com`
- **本地服务端口**: `:8051`, `:8080`, `:3003`, `:8009`

## 注意事项

### Arbitrum RPC 特殊说明

用户提到 `https://arb1.arbitrum.io/rpc` 需要通过代理访问，配置已支持：

1. 当 `VITE_NEEDS_PROXY=true` 时，wagmi 会使用 `/rpc/arbitrum` 代理端点
2. Vite 开发服务器会将 `/rpc/arbitrum` 转发到 `https://arb1.arbitrum.io/rpc`

### MetaMask 连接

MetaMask 钱包连接通常不需要代理，因为它使用浏览器扩展直接连接。但如果遇到连接问题，可以尝试：

1. 在 MetaMask 中手动添加 Arbitrum 网络，使用本地代理端点：
   - 网络名称: Arbitrum (Proxy)
   - RPC URL: http://localhost:3003/rpc/arbitrum
   - 链 ID: 42161
   - 货币符号: ETH
   - 区块浏览器: https://arbiscan.io

### 调试

如果遇到代理问题，可以在浏览器控制台查看：

```javascript
// 查看代理配置
console.log(__PROXY_CONFIG__);

// 检查是否需要代理
import { requiresProxy } from '@/config/proxy';
console.log(requiresProxy('https://arb1.arbitrum.io/rpc'));
```

## 故障排查

### 问题：无法连接到 Arbitrum RPC

**解决方案**:
1. 确保设置了 `VITE_NEEDS_PROXY=true`
2. 检查代理服务器是否可达：`curl -x http://10.54.0.2:20171 https://arb1.arbitrum.io/rpc`
3. 查看浏览器网络面板，确认请求是否通过代理

### 问题：内部服务被代理导致无法访问

**解决方案**:
1. 检查 `NO_PROXY` 环境变量是否包含内部域名
2. 确认内部服务域名格式是否正确

### 问题：启动脚本无法检测到代理需求

**解决方案**:
手动设置环境变量：
```bash
export VITE_NEEDS_PROXY=true
npm run dev
```

## 相关文件

- `vite.config.ts` - Vite 代理配置
- `src/lib/wagmi.ts` - Wagmi RPC 配置
- `src/config/proxy.ts` - 代理工具模块
- `start-with-proxy.sh` - 自动配置启动脚本

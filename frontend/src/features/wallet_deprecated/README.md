# 钱包模块 (Wallet Module)

## 概述

钱包模块是AI智创空间代币发射平台的核心组件，提供完整的数字资产管理、交易和代币发射功能。该模块专为Arbitrum生态设计，支持多种钱包连接方式和代币操作。

## 功能特性

### 🔗 钱包连接
- **多钱包支持**: MetaMask、WalletConnect、Coinbase Wallet
- **网络切换**: 支持Arbitrum One和Arbitrum Sepolia
- **安全认证**: 基于SIWE (Sign-In with Ethereum) 的身份验证
- **状态管理**: 持久化钱包连接状态

### 💰 资产管理
- **代币概览**: 实时显示ETH、AIZC、USDC等代币余额
- **投资组合**: 总价值、24小时变化、代币分布
- **价格追踪**: 实时价格更新和变化趋势
- **余额管理**: 支持多种代币的余额查询

### 📊 交易功能
- **发送代币**: 支持ETH和ERC-20代币转账
- **接收代币**: 二维码生成、地址分享
- **交易历史**: 完整的交易记录和状态跟踪
- **Gas优化**: 智能Gas价格建议和费用估算

### 🚀 代币发射平台
- **项目浏览**: 查看所有可用的代币发射项目
- **参与投资**: 支持白名单和公开销售
- **投资组合**: 跟踪个人投资历史和收益
- **质押功能**: 代币质押和奖励机制

## 组件结构

```
wallet/
├── WalletPage.tsx                 # 主钱包页面
├── components/
│   ├── PortfolioOverview.tsx     # 投资组合概览
│   ├── TokenList.tsx            # 代币列表管理
│   ├── TransactionHistory.tsx   # 交易历史
│   ├── SendTransaction.tsx      # 发送交易
│   ├── ReceiveModal.tsx         # 接收代币模态框
│   ├── NetworkSwitcher.tsx      # 网络切换器
│   ├── WalletConnectModal.tsx   # 钱包连接模态框
│   └── LaunchpadFeatures.tsx    # 发射平台功能
├── WalletRoute.tsx              # 路由组件
└── index.ts                     # 导出文件
```

## 技术栈

- **React 18**: 现代React特性，包括并发渲染
- **TypeScript**: 类型安全的开发体验
- **Wagmi v2**: 以太坊钱包集成
- **Viem**: 以太坊工具库
- **Tailwind CSS**: 实用优先的CSS框架
- **shadcn/ui**: 高质量UI组件库
- **Zustand**: 轻量级状态管理

## 网络支持

### Arbitrum One (主网)
- **链ID**: 42161
- **RPC**: https://arb1.arbitrum.io/rpc
- **区块浏览器**: https://arbiscan.io

### Arbitrum Sepolia (测试网)
- **链ID**: 421614
- **RPC**: https://sepolia-rollup.arbitrum.io/rpc
- **区块浏览器**: https://sepolia.arbiscan.io

## 代币支持

### 原生代币
- **ETH**: 以太坊原生代币
- **ARB**: Arbitrum治理代币

### ERC-20代币
- **AIZC**: 平台原生代币
- **USDC**: USD Coin稳定币
- **其他**: 支持任意ERC-20代币

## 安全特性

- **私钥安全**: 私钥永远不会离开用户钱包
- **交易确认**: 所有交易都需要用户确认
- **地址验证**: 严格的地址格式验证
- **Gas限制**: 智能Gas限制设置
- **错误处理**: 完善的错误处理和用户提示

## 使用指南

### 连接钱包
1. 点击"连接钱包"按钮
2. 选择您偏好的钱包类型
3. 在钱包中确认连接
4. 选择Arbitrum网络

### 发送代币
1. 进入"发送"标签页
2. 选择要发送的代币
3. 输入接收地址和数量
4. 确认交易详情
5. 在钱包中确认交易

### 参与代币发射
1. 进入"发射平台"标签页
2. 浏览可用项目
3. 查看项目详情和分配
4. 参与投资或设置提醒

## 开发说明

### 环境变量
```env
VITE_WC_PROJECT_ID=your_walletconnect_project_id
VITE_CHAIN_ID=421614
VITE_ARBITRUM_SEPOLIA_RPC=https://sepolia-rollup.arbitrum.io/rpc
```

### 依赖安装
```bash
npm install wagmi viem @tanstack/react-query
npm install lucide-react @radix-ui/react-*
```

### 运行开发服务器
```bash
npm run dev
```

## 未来规划

- [ ] 多链支持 (Polygon, BSC等)
- [ ] NFT管理功能
- [ ] DeFi协议集成
- [ ] 移动端优化
- [ ] 离线交易支持
- [ ] 高级交易功能 (限价单、止损等)

## 贡献指南

1. Fork项目仓库
2. 创建功能分支
3. 提交代码更改
4. 创建Pull Request
5. 等待代码审查

## 许可证

MIT License - 详见LICENSE文件

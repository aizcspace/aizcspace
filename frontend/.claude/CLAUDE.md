# GaaS Platform Web Frontend - Claude Code 项目配置

## 项目概述

GaaS Platform Web 前端是基于 React 19 + Vite 7 + TypeScript 5.8 的现代化 Web 应用，提供 AI 应用平台的完整用户界面，包括 DEX 交易、Launchpad、Marketplace、钱包管理等核心功能。

**核心特性**:
- 🔗 多链钱包集成 (Aptos, Ethereum)
- 💹 DEX 交易 (现货 + 永续合约)
- 🚀 Launchpad (代币发行)
- 🛒 Marketplace (人才市场 + 二手市场)
- 💼 钱包管理 (多钱包支持)
- 🏛️ DAO 治理 (提案 + 投票)
- 📊 实时数据可视化 (ECharts + Recharts)

## 技术栈

### 核心框架
- **框架**: React 19.1.1
- **构建工具**: Vite 7.1.2
- **语言**: TypeScript 5.8.3
- **路由**: React Router 7.9.1
- **状态管理**: Zustand 5.0 + Jotai 2.10

### UI 组件
- **样式**: Tailwind CSS 3.4.17
- **组件库**: Radix UI + shadcn/ui
- **图标**: Lucide React
- **表单**: React Hook Form 7.54 + Zod 3.24

### 区块链集成
- **Aptos**: @aptos-labs/ts-sdk 1.22
- **Ethereum**: Wagmi 2.17 + Viem 2.37
- **钱包**: Petra, Martian, Coinbase Wallet

### 数据可视化
- **图表**: ECharts 5.6, Recharts 3.6
- **工作流**: React Flow 11.11
- **3D**: Deck.gl 9.1

### 开发工具
- **测试**: Vitest 3.2.4 + Playwright 1.55
- **代码检查**: ESLint 9.33 + Prettier 3.6.2
- **类型检查**: TypeScript strict mode

## 项目架构

### 目录结构
```
frontend/
├── .claude/                    # Claude Code 配置
│   └── CLAUDE.md              # 项目配置文档
├── public/                     # 静态资源
│   ├── favicon.ico
│   └── robots.txt
├── src/                        # 源代码
│   ├── pages/                 # 页面组件
│   │   ├── auth/             # 认证页面
│   │   │   ├── LoginPage.tsx
│   │   │   └── RegisterPage.tsx
│   │   ├── dashboard/        # 仪表板
│   │   │   └── DashboardPage.tsx
│   │   ├── dex/              # DEX 交易
│   │   │   ├── SpotTradingPage.tsx
│   │   │   ├── PerpetualPage.tsx
│   │   │   └── LiquidityPage.tsx
│   │   ├── launchpad/        # Launchpad
│   │   │   ├── ProjectListPage.tsx
│   │   │   └── ProjectDetailPage.tsx
│   │   ├── marketplace/      # 市场
│   │   │   ├── TalentMarketPage.tsx
│   │   │   └── SecondHandMarketPage.tsx
│   │   ├── talent/           # 人才市场
│   │   │   ├── TalentMarketPage.tsx
│   │   │   ├── ProjectDetailPage.tsx
│   │   │   └── ContractPage.tsx
│   │   ├── forum/            # 论坛
│   │   │   ├── ForumHomePage.tsx
│   │   │   ├── TopicDetailPage.tsx
│   │   │   └── CreateTopicPage.tsx
│   │   ├── vphone/           # 虚拟手机
│   │   │   ├── VPhoneListPage.tsx
│   │   │   ├── VPhoneControlPage.tsx
│   │   │   └── TaskHistoryPage.tsx
│   │   ├── wallet/           # 钱包
│   │   │   ├── WalletPage.tsx
│   │   │   └── TransactionHistoryPage.tsx
│   │   ├── governance/       # 治理
│   │   │   ├── ProposalsPage.tsx
│   │   │   └── ProposalDetailPage.tsx
│   │   ├── profile/          # 个人资料
│   │   │   └── ProfilePage.tsx
│   │   └── settings/         # 设置
│   │       └── SettingsPage.tsx
│   ├── features/              # 功能模块 (Feature-based)
│   │   ├── dex/              # DEX 功能
│   │   │   ├── components/   # DEX 组件
│   │   │   ├── hooks/        # DEX Hooks
│   │   │   ├── services/     # DEX 服务
│   │   │   ├── stores/       # DEX 状态
│   │   │   └── types/        # DEX 类型
│   │   ├── talent/           # 人才市场功能
│   │   │   ├── components/   # 人才市场组件
│   │   │   ├── hooks/        # 人才市场 Hooks
│   │   │   ├── services/     # 人才市场服务
│   │   │   ├── stores/       # 人才市场状态
│   │   │   └── types/        # 人才市场类型
│   │   ├── forum/            # 论坛功能
│   │   │   ├── components/   # 论坛组件
│   │   │   ├── hooks/        # 论坛 Hooks
│   │   │   ├── services/     # 论坛服务
│   │   │   ├── stores/       # 论坛状态
│   │   │   └── types/        # 论坛类型
│   │   ├── vphone/           # 虚拟手机功能
│   │   │   ├── components/   # 虚拟手机组件
│   │   │   ├── hooks/        # 虚拟手机 Hooks
│   │   │   ├── services/     # 虚拟手机服务
│   │   │   ├── stores/       # 虚拟手机状态
│   │   │   └── types/        # 虚拟手机类型
│   │   ├── launchpad/        # Launchpad 功能
│   │   ├── marketplace/      # Marketplace 功能
│   │   ├── wallet/           # 钱包功能
│   │   └── governance/       # 治理功能
│   ├── components/            # 可复用组件
│   │   ├── ui/               # shadcn/ui 组件
│   │   │   ├── button.tsx
│   │   │   ├── dialog.tsx
│   │   │   ├── input.tsx
│   │   │   └── ...
│   │   ├── forms/            # 表单组件
│   │   │   ├── FormInput.tsx
│   │   │   ├── FormSelect.tsx
│   │   │   └── FormTextarea.tsx
│   │   └── layout/           # 布局组件
│   │       ├── Header.tsx
│   │       ├── Sidebar.tsx
│   │       ├── Footer.tsx
│   │       └── Layout.tsx
│   ├── hooks/                 # 自定义 Hooks
│   │   ├── useWallet.ts
│   │   ├── useAuth.ts
│   │   ├── useBalance.ts
│   │   └── useTransaction.ts
│   ├── stores/                # Zustand 状态管理
│   │   ├── authStore.ts
│   │   ├── walletStore.ts
│   │   ├── dexStore.ts
│   │   └── uiStore.ts
│   ├── services/              # API 服务层
│   │   ├── api/              # API 客户端
│   │   │   ├── client.ts
│   │   │   ├── auth.ts
│   │   │   ├── dex.ts
│   │   │   ├── launchpad.ts
│   │   │   └── marketplace.ts
│   │   └── blockchain/       # 区块链服务
│   │       ├── aptos.ts
│   │       └── ethereum.ts
│   ├── types/                 # TypeScript 类型定义
│   │   ├── api.ts
│   │   ├── blockchain.ts
│   │   ├── user.ts
│   │   └── index.ts
│   ├── lib/                   # 工具库
│   │   ├── utils.ts
│   │   ├── format.ts
│   │   └── validation.ts
│   ├── config/                # 配置文件
│   │   ├── constants.ts
│   │   ├── routes.ts
│   │   └── env.ts
│   ├── providers/             # Provider 组件
│   │   ├── WalletProvider.tsx
│   │   ├── ThemeProvider.tsx
│   │   └── QueryProvider.tsx
│   ├── context/               # React Context
│   │   ├── AuthContext.tsx
│   │   └── WalletContext.tsx
│   ├── assets/                # 静态资源
│   │   ├── images/
│   │   └── icons/
│   ├── styles/                # 全局样式
│   │   ├── globals.css
│   │   └── tailwind.css
│   ├── utils/                 # 工具函数
│   │   ├── format.ts
│   │   ├── validation.ts
│   │   └── helpers.ts
│   ├── App.tsx                # 根组件
│   ├── main.tsx               # 入口文件
│   └── vite-env.d.ts          # Vite 类型定义
├── .env.example               # 环境变量示例
├── .eslintrc.json             # ESLint 配置
├── .prettierrc                # Prettier 配置
├── index.html                 # HTML 模板
├── package.json               # 依赖配置
├── tsconfig.json              # TypeScript 配置
├── tsconfig.app.json          # 应用 TS 配置
├── tsconfig.node.json         # Node TS 配置
├── vite.config.ts             # Vite 配置
├── tailwind.config.js         # Tailwind 配置
├── postcss.config.js          # PostCSS 配置
└── README.md                  # 项目说明
```

## 核心功能模块

### 1. 认证模块 (pages/auth/)
- **LoginPage.tsx** - 登录页面 (钱包登录 + 邮箱登录)
- **RegisterPage.tsx** - 注册页面

### 2. Dashboard (pages/dashboard/)
- **DashboardPage.tsx** - 仪表板主页
  - 资产概览
  - 最近交易
  - 市场行情
  - 快速操作

### 3. DEX 模块 (pages/dex/)
- **SpotTradingPage.tsx** - 现货交易
  - 订单簿
  - K 线图
  - 交易表单
  - 交易历史
- **PerpetualPage.tsx** - 永续合约
  - 杠杆交易
  - 持仓管理
  - 清算价格
- **LiquidityPage.tsx** - 流动性管理
  - 添加流动性
  - 移除流动性
  - LP 代币管理

### 4. Launchpad 模块 (pages/launchpad/)
- **ProjectListPage.tsx** - 项目列表
  - 活跃项目
  - 即将开始
  - 已结束
- **ProjectDetailPage.tsx** - 项目详情
  - 项目信息
  - 代币销售
  - 释放计划

### 5. Marketplace 模块 (pages/marketplace/)
- **TalentMarketPage.tsx** - 人才市场
  - 项目列表
  - 发布项目
  - 接单
- **SecondHandMarketPage.tsx** - 二手市场
  - 商品列表
  - 发布商品
  - 购买

### 6. 人才市场模块 (pages/talent/)
- **TalentMarketPage.tsx** - 人才市场主页
  - 项目浏览与搜索
  - 人才档案展示
  - 智能匹配推荐
- **ProjectDetailPage.tsx** - 项目详情
  - 项目信息
  - 投标列表
  - 提交投标
- **TalentProfilePage.tsx** - 人才档案
  - 技能展示
  - 作品展示
  - 信誉评分
- **ContractPage.tsx** - 合同管理
  - 链上合同
  - 里程碑管理
  - 支付结算

### 7. 论坛模块 (pages/forum/)
- **ForumHomePage.tsx** - 论坛主页
  - 板块列表
  - 热门帖子
  - 最新帖子
- **CategoryPage.tsx** - 板块页面
  - 帖子列表
  - 分类筛选
- **TopicDetailPage.tsx** - 帖子详情
  - 帖子内容
  - 回复列表
  - 富文本编辑器
- **CreateTopicPage.tsx** - 发布帖子
  - Markdown 编辑
  - 图片上传
  - @提及功能

### 8. 虚拟手机模块 (pages/vphone/)
- **VPhoneListPage.tsx** - 虚拟手机列表
  - 实例管理
  - 创建/停止/删除
  - 状态监控
- **VPhoneControlPage.tsx** - 远程控制
  - 屏幕镜像 (WebRTC)
  - 触摸控制
  - 按键操作
- **TaskHistoryPage.tsx** - 任务历史
  - AI 自动化任务
  - 执行日志
  - 截图记录

### 9. 钱包模块 (pages/wallet/)
- **WalletPage.tsx** - 钱包管理
  - 余额显示
  - 转账
  - 收款
- **TransactionHistoryPage.tsx** - 交易历史

### 10. 治理模块 (pages/governance/)
- **ProposalsPage.tsx** - 提案列表
- **ProposalDetailPage.tsx** - 提案详情
  - 投票
  - 讨论

## 代码规范

### TypeScript 规范
- **命名约定**:
  - 组件: PascalCase (e.g., `WalletConnect.tsx`)
  - Hooks: camelCase with `use` prefix (e.g., `useWallet.ts`)
  - 工具函数: camelCase (e.g., `formatAmount.ts`)
  - 类型/接口: PascalCase (e.g., `User`, `Transaction`)
  - 常量: UPPER_SNAKE_CASE (e.g., `API_BASE_URL`)

- **类型定义**:
  ```typescript
  // 优先使用 interface
  interface User {
    id: string;
    address: string;
    username?: string;
  }

  // 复杂类型使用 type
  type TransactionStatus = 'pending' | 'success' | 'failed';
  ```

- **组件 Props**:
  ```typescript
  interface ButtonProps {
    label: string;
    onClick: () => void;
    variant?: 'primary' | 'secondary';
    disabled?: boolean;
  }

  export const Button: React.FC<ButtonProps> = ({ label, onClick, variant = 'primary', disabled = false }) => {
    // ...
  };
  ```

### React 规范
- **函数组件**: 仅使用函数组件 + Hooks
- **性能优化**:
  - 使用 `React.memo` 包裹纯组件
  - 使用 `useMemo` / `useCallback` 优化计算和回调
  - 避免在 render 中创建新对象/数组

- **代码分割**:
  ```typescript
  // 路由懒加载
  const DashboardPage = lazy(() => import('./pages/dashboard/DashboardPage'));
  const DEXPage = lazy(() => import('./pages/dex/SpotTradingPage'));

  // 使用 Suspense
  <Suspense fallback={<Loading />}>
    <DashboardPage />
  </Suspense>
  ```

### 状态管理规范
- **局部状态**: 使用 `useState` / `useReducer`
- **跨组件状态**: 使用 Zustand stores
- **表单状态**: 使用 React Hook Form + Zod

```typescript
// Zustand store 示例
import { create } from 'zustand';

interface WalletState {
  address: string | null;
  balance: string;
  connected: boolean;
  connect: (address: string) => void;
  disconnect: () => void;
}

export const useWalletStore = create<WalletState>((set) => ({
  address: null,
  balance: '0',
  connected: false,

  connect: (address) => set({ address, connected: true }),
  disconnect: () => set({ address: null, connected: false }),
}));
```

### API 服务规范
```typescript
// services/api/client.ts
import axios from 'axios';

const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
  timeout: 10000,
});

// 请求拦截器
apiClient.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// 响应拦截器
apiClient.interceptors.response.use(
  (response) => response.data,
  (error) => {
    // 统一错误处理
    return Promise.reject(error);
  }
);

export default apiClient;
```

## 环境变量配置

### 必需环境变量
```bash
# API 网关
VITE_API_URL=https://api.gaas-platform.com/v1

# Aptos 配置
VITE_APTOS_NETWORK=mainnet
VITE_APTOS_NODE_URL=https://fullnode.mainnet.aptoslabs.com

# 智能合约地址
VITE_AIZC_CONTRACT_ADDRESS=0x...
VITE_AIT_CONTRACT_ADDRESS=0x...
VITE_DEX_CONTRACT_ADDRESS=0x...
```

### 可选环境变量
```bash
# 功能开关
VITE_ENABLE_ANALYTICS=true
VITE_ENABLE_DEBUG=false

# 第三方服务
VITE_SENTRY_DSN=https://...
VITE_GOOGLE_ANALYTICS_ID=G-...
```

## 开发工作流

### 1. 安装依赖
```bash
npm install
```

### 2. 启动开发服务器
```bash
npm run dev
```

### 3. 构建生产版本
```bash
npm run build
```

### 4. 预览生产构建
```bash
npm run preview
```

### 5. 运行测试
```bash
# 单元测试
npm run test

# E2E 测试
npm run test:e2e

# 测试覆盖率
npm run test:coverage
```

### 6. 代码检查
```bash
# ESLint 检查
npm run lint

# 自动修复
npm run lint:fix

# Prettier 格式化
npm run format

# TypeScript 类型检查
npm run type-check
```

## 路由配置

```typescript
// config/routes.ts
export const routes = {
  home: '/',
  auth: {
    login: '/auth/login',
    register: '/auth/register',
  },
  dashboard: '/dashboard',
  dex: {
    spot: '/dex/spot',
    perpetual: '/dex/perpetual',
    liquidity: '/dex/liquidity',
  },
  launchpad: {
    list: '/launchpad',
    detail: '/launchpad/:id',
  },
  marketplace: {
    talent: '/marketplace/talent',
    secondHand: '/marketplace/second-hand',
  },
  wallet: {
    overview: '/wallet',
    history: '/wallet/history',
  },
  governance: {
    proposals: '/governance/proposals',
    detail: '/governance/proposals/:id',
  },
  profile: '/profile',
  settings: '/settings',
};
```

## 性能优化

### 1. 代码分割
```typescript
// vite.config.ts
export default defineConfig({
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          'vendor': ['react', 'react-dom', 'react-router-dom'],
          'charts': ['echarts', 'recharts'],
          'blockchain': ['@aptos-labs/ts-sdk', 'wagmi', 'viem'],
          'ui': ['@radix-ui/react-dialog', '@radix-ui/react-dropdown-menu'],
        },
      },
    },
  },
});
```

### 2. 图片优化
- 使用 WebP 格式
- 实施懒加载
- 使用响应式图片

### 3. 缓存策略
- API 响应缓存 (React Query)
- 静态资源缓存 (Service Worker)

## 测试策略

### 单元测试
```typescript
// components/Button.test.tsx
import { render, screen, fireEvent } from '@testing-library/react';
import { Button } from './Button';

describe('Button', () => {
  it('should render correctly', () => {
    render(<Button label="Click me" onClick={() => {}} />);
    expect(screen.getByText('Click me')).toBeInTheDocument();
  });

  it('should call onClick when clicked', () => {
    const handleClick = vi.fn();
    render(<Button label="Click me" onClick={handleClick} />);

    fireEvent.click(screen.getByText('Click me'));
    expect(handleClick).toHaveBeenCalledTimes(1);
  });
});
```

### E2E 测试
```typescript
// e2e/login.spec.ts
import { test, expect } from '@playwright/test';

test('user can login with wallet', async ({ page }) => {
  await page.goto('/auth/login');

  await page.click('button:has-text("Connect Wallet")');
  await page.click('button:has-text("Petra Wallet")');

  await expect(page).toHaveURL('/dashboard');
});
```

## 部署流程

### 1. 构建
```bash
npm run build
```

### 2. Docker 部署
```dockerfile
FROM node:18-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/nginx.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

### 3. Kubernetes 部署
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gaas-frontend
spec:
  replicas: 3
  selector:
    matchLabels:
      app: gaas-frontend
  template:
    metadata:
      labels:
        app: gaas-frontend
    spec:
      containers:
      - name: frontend
        image: gaas-frontend:latest
        ports:
        - containerPort: 80
```

## 故障排查

### 常见问题

#### 1. 依赖安装失败
```bash
# 清除缓存
npm cache clean --force
rm -rf node_modules package-lock.json
npm install
```

#### 2. 开发服务器启动失败
- 检查端口 5173 是否被占用
- 检查环境变量是否配置正确

#### 3. 构建失败
- 运行 `npm run type-check` 查看类型错误
- 检查依赖版本是否兼容

#### 4. 钱包连接失败
- 检查钱包插件是否安装
- 检查网络配置是否正确

## 相关资源

### 官方文档
- [React 文档](https://react.dev)
- [Vite 文档](https://vitejs.dev)
- [TypeScript 文档](https://www.typescriptlang.org)
- [Tailwind CSS 文档](https://tailwindcss.com)
- [Aptos 开发文档](https://aptos.dev)

### 内部文档
- [GaaS Platform 主文档](../../.claude/CLAUDE.md)
- [API 接口文档](../../docs/api/)
- [智能合约文档](../../contracts/README.md)

---

**最后更新**: 2026-03-20
**维护者**: GaaS Platform Frontend Team
**项目版本**: v1.1.0
**技术栈版本**: React 19 + Vite 7 + TypeScript 5.8

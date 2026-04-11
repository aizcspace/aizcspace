# GAAS Platform Frontend-Mobile - Project Memory

## 项目概述

GAAS Platform Frontend-Mobile 是一个基于 Aptos 区块链的移动端 AI 入口应用，集成了加密钱包和 ChatGPT 风格的 AI 对话功能。作为 GAAS 生态系统的移动端统一入口，为用户提供安全的资产管理和智能的 AI 交互体验。

**核心定位**:
- 💰 **Aptos 钱包**: 支持 APT、AIZC、AIT 等多种代币
- 🤖 **AI 对话助手**: ChatGPT 风格的智能对话界面
- 🌐 **GAAS 生态入口**: 连接所有 GAAS 平台服务
- 💎 **免费增值模式**: 基础功能免费，高级功能付费

**核心特性**:
- 🔐 安全的 Aptos 钱包（助记词、私钥管理）
- 💬 流畅的 AI 对话体验（支持流式响应）
- 💰 多代币支持（APT、AIZC、AIT）
- 🔗 GAAS 项目集成（AI 模型市场、工作流等）
- 📊 实时资产监控和交易历史
- 🎨 现代化 UI/UX 设计

## 技术栈

### 移动端核心
- **框架**: React Native 0.73+ with Expo SDK 50+
- **语言**: TypeScript 5.3+
- **导航**: React Navigation 6.x
- **状态管理**: Zustand + React Query
- **UI 组件**: React Native Paper + Custom Components
- **样式**: StyleSheet + Styled Components

### 区块链集成
- **Aptos SDK**: @aptos-labs/ts-sdk 1.22+
- **钱包管理**: @aptos-labs/wallet-adapter-react
- **加密**: expo-crypto, expo-secure-store
- **助记词**: bip39, @scure/bip32, @scure/bip44

### AI/LLM 集成
- **API 客户端**: Axios + Fetch API
- **流式响应**: Server-Sent Events (SSE)
- **LiteLLM 集成**: 通过 GAAS Gateway
- **对话管理**: 本地存储 + 云端同步

### 数据存储
- **本地存储**: AsyncStorage (非敏感数据)
- **安全存储**: expo-secure-store (私钥、助记词)
- **缓存**: React Query Cache
- **数据库**: SQLite (可选，用于对话历史)

### 开发工具
- **构建工具**: Expo CLI
- **测试**: Jest + React Native Testing Library
- **代码检查**: ESLint + Prettier
- **类型检查**: TypeScript strict mode
- **调试**: React Native Debugger, Flipper

## 项目架构

### 目录结构
```
frontend-mobile/
├── src/
│   ├── app/                    # 应用入口和路由
│   │   ├── (tabs)/            # 底部导航标签页
│   │   │   ├── index.tsx      # 首页（AI 对话）
│   │   │   ├── wallet.tsx     # 钱包页面
│   │   │   ├── discover.tsx   # 发现页面（GAAS 项目）
│   │   │   └── profile.tsx    # 个人中心
│   │   ├── auth/              # 认证相关页面
│   │   │   ├── welcome.tsx    # 欢迎页
│   │   │   ├── create-wallet.tsx  # 创建钱包
│   │   │   ├── import-wallet.tsx  # 导入钱包
│   │   │   └── backup.tsx     # 备份助记词
│   │   ├── chat/              # AI 对话相关
│   │   │   ├── [id].tsx       # 对话详情
│   │   │   └── new.tsx        # 新建对话
│   │   ├── wallet/            # 钱包功能
│   │   │   ├── send.tsx       # 转账
│   │   │   ├── receive.tsx    # 收款
│   │   │   ├── history.tsx    # 交易历史
│   │   │   └── token-detail.tsx  # 代币详情
│   │   └── _layout.tsx        # 根布局
│   ├── components/            # 可复用组件
│   │   ├── wallet/            # 钱包组件
│   │   │   ├── TokenCard.tsx
│   │   │   ├── TransactionItem.tsx
│   │   │   └── WalletHeader.tsx
│   │   ├── chat/              # 对话组件
│   │   │   ├── MessageBubble.tsx
│   │   │   ├── ChatInput.tsx
│   │   │   └── TypingIndicator.tsx
│   │   ├── common/            # 通用组件
│   │   │   ├── Button.tsx
│   │   │   ├── Card.tsx
│   │   │   ├── Input.tsx
│   │   │   └── Loading.tsx
│   │   └── ui/                # UI 基础组件
│   ├── services/              # API 服务层
│   │   ├── wallet/            # 钱包服务
│   │   │   ├── aptosService.ts
│   │   │   ├── walletService.ts
│   │   │   └── tokenService.ts
│   │   ├── ai/                # AI 服务
│   │   │   ├── chatService.ts
│   │   │   ├── litellmService.ts
│   │   │   └── streamService.ts
│   │   ├── gaas/              # GAAS 集成
│   │   │   ├── gatewayService.ts
│   │   │   ├── marketService.ts
│   │   │   └── workflowService.ts
│   │   └── api/               # API 客户端
│   │       ├── client.ts
│   │       └── interceptors.ts
│   ├── stores/                # 状态管理
│   │   ├── walletStore.ts     # 钱包状态
│   │   ├── chatStore.ts       # 对话状态
│   │   ├── userStore.ts       # 用户状态
│   │   └── settingsStore.ts   # 设置状态
│   ├── hooks/                 # 自定义 Hooks
│   │   ├── useWallet.ts
│   │   ├── useChat.ts
│   │   ├── useTokenBalance.ts
│   │   └── useTransaction.ts
│   ├── utils/                 # 工具函数
│   │   ├── crypto.ts          # 加密工具
│   │   ├── format.ts          # 格式化工具
│   │   ├── validation.ts      # 验证工具
│   │   └── storage.ts         # 存储工具
│   ├── types/                 # TypeScript 类型
│   │   ├── wallet.ts
│   │   ├── chat.ts
│   │   ├── token.ts
│   │   └── api.ts
│   ├── config/                # 配置文件
│   │   ├── aptos.ts           # Aptos 配置
│   │   ├── api.ts             # API 配置
│   │   └── constants.ts       # 常量定义
│   ├── theme/                 # 主题配置
│   │   ├── colors.ts
│   │   ├── typography.ts
│   │   └── spacing.ts
│   └── assets/                # 静态资源
│       ├── images/
│       ├── icons/
│       └── fonts/
├── app.json                   # Expo 配置
├── package.json               # 依赖配置
├── tsconfig.json              # TypeScript 配置
├── babel.config.js            # Babel 配置
├── metro.config.js            # Metro 配置
├── .env.example               # 环境变量示例
├── .eslintrc.js               # ESLint 配置
├── .prettierrc                # Prettier 配置
└── README.md                  # 项目说明
```

## 核心功能模块

### 1. 钱包管理模块

#### 钱包创建与导入
- **创建新钱包**: 生成助记词（12/24 词）
- **导入钱包**: 支持助记词、私钥导入
- **多账户管理**: 支持多个钱包账户切换
- **安全存储**: 使用 expo-secure-store 加密存储

#### 代币管理
- **APT (Aptos Coin)**: 原生代币
- **AIZC (AI Zone Coin)**: GAAS 平台治理代币
- **AIT (AI Token)**: AI 服务消费代币
- **自定义代币**: 支持添加其他 Aptos 代币

#### 交易功能
- **转账**: 支持 APT、AIZC、AIT 转账
- **收款**: 生成收款地址和二维码
- **交易历史**: 查看所有交易记录
- **Gas 费估算**: 实时估算交易费用

### 2. AI 对话模块

#### 对话功能
- **ChatGPT 风格界面**: 现代化对话 UI
- **流式响应**: 实时显示 AI 回复
- **多轮对话**: 支持上下文连续对话
- **对话历史**: 本地存储对话记录
- **对话管理**: 新建、删除、重命名对话

#### AI 能力
- **通用对话**: 日常问答、知识查询
- **代码生成**: 编程辅助和代码解释
- **文本处理**: 翻译、总结、改写
- **GAAS 集成**: 调用 GAAS 平台 AI 服务

#### 付费功能
- **免费额度**: 每日免费对话次数
- **付费模式**: 使用 AIT 代币支付
- **高级模型**: GPT-4、Claude 等高级模型
- **专业功能**: 图像生成、语音识别等

### 3. GAAS 生态集成

#### 项目入口
- **AI 模型市场**: 浏览和购买 AI 模型
- **API 市场**: 访问各类 API 服务
- **技能市场**: 使用预定义的 AI 技能
- **工作流编排**: 创建和运行 AI 工作流

#### 服务集成
- **统一认证**: 使用钱包地址作为身份
- **支付集成**: 使用 AIZC/AIT 支付服务
- **数据同步**: 云端同步用户数据
- **通知推送**: 接收服务通知

### 4. 用户中心

#### 个人信息
- **钱包地址**: 显示当前钱包地址
- **资产总览**: 查看所有代币资产
- **使用统计**: AI 对话次数、消费记录
- **会员等级**: 根据持有 AIZC 数量

#### 设置功能
- **安全设置**: 密码、生物识别
- **网络设置**: 主网/测试网切换
- **语言设置**: 多语言支持
- **主题设置**: 深色/浅色模式

## 代币经济系统

### APT (Aptos Coin)
- **用途**: Aptos 网络原生代币
- **功能**: 支付 Gas 费、网络治理
- **获取**: 交易所购买、转账接收

### AIZC (AI Zone Coin)
- **用途**: GAAS 平台治理代币
- **功能**:
  - 平台治理投票
  - 享受服务折扣
  - 质押获得收益
  - 会员等级权益
- **获取**:
  - 交易所购买
  - 平台活动奖励
  - 推荐奖励

### AIT (AI Token)
- **用途**: AI 服务消费代币
- **功能**:
  - 支付 AI 对话费用
  - 购买 AI 模型和 API
  - 使用高级 AI 功能
- **获取**:
  - 使用 APT/AIZC 兑换
  - 充值购买
  - 任务奖励

### 收费模式

#### 免费功能
- 基础 AI 对话（每日限额）
- 钱包基础功能
- GAAS 项目浏览
- 社区功能

#### 付费功能
- **按次付费**:
  - GPT-3.5: 0.1 AIT/次
  - GPT-4: 1 AIT/次
  - Claude: 0.5 AIT/次
- **订阅模式**:
  - 月度会员: 100 AIT/月（无限对话）
  - 年度会员: 1000 AIT/年（额外折扣）
- **高级功能**:
  - 图像生成: 5 AIT/张
  - 语音识别: 0.5 AIT/分钟
  - 专业模型: 按使用量计费

## API 集成

### GAAS Gateway API
```typescript
// API 基础配置
const GAAS_GATEWAY_URL = process.env.EXPO_PUBLIC_GATEWAY_URL;

// 认证
POST /api/auth/wallet-login
POST /api/auth/refresh-token

// 用户
GET /api/users/profile
PUT /api/users/profile
GET /api/users/balance

// AI 对话
POST /api/ai/chat/completions
POST /api/ai/chat/stream
GET /api/ai/chat/history
DELETE /api/ai/chat/:id

// 代币
GET /api/tokens/balance
POST /api/tokens/transfer
GET /api/tokens/history

// GAAS 服务
GET /api/gaas/models
GET /api/gaas/apis
GET /api/gaas/workflows
```

### LiteLLM API
```typescript
// 对话完成
POST /chat/completions
{
  "model": "gpt-3.5-turbo",
  "messages": [...],
  "stream": true
}

// 模型列表
GET /models

// 使用统计
GET /usage
```

### Aptos RPC API
```typescript
// 账户信息
GET /v1/accounts/{address}
GET /v1/accounts/{address}/resources

// 交易
POST /v1/transactions
GET /v1/transactions/by_hash/{hash}

// 代币余额
GET /v1/accounts/{address}/resource/{resource_type}
```

## 开发规范

### TypeScript 规范
- **严格模式**: 启用 TypeScript strict mode
- **类型定义**: 所有函数和组件必须有类型注解
- **接口优先**: 使用 interface 定义对象类型
- **避免 any**: 使用 unknown 或具体类型
- **命名约定**:
  - 组件: PascalCase (e.g., `WalletCard.tsx`)
  - Hooks: camelCase with `use` prefix (e.g., `useWallet.ts`)
  - 工具函数: camelCase (e.g., `formatAddress.ts`)
  - 类型: PascalCase (e.g., `WalletAccount`, `ChatMessage`)
  - 常量: UPPER_SNAKE_CASE (e.g., `API_BASE_URL`)

### React Native 规范
- **函数组件**: 仅使用函数组件 + Hooks
- **性能优化**:
  - 使用 React.memo 包裹纯组件
  - 使用 useMemo/useCallback 优化性能
  - 避免在 render 中创建新对象
  - 使用 FlatList 渲染长列表
- **样式规范**:
  - 使用 StyleSheet.create 定义样式
  - 避免内联样式
  - 使用主题系统统一颜色和字体
- **平台适配**:
  - 使用 Platform.select 处理平台差异
  - 测试 iOS 和 Android 两个平台

### 安全规范
- **私钥管理**:
  - 永远不要在代码中硬编码私钥
  - 使用 expo-secure-store 存储敏感信息
  - 实现生物识别认证
- **助记词安全**:
  - 生成后立即提示用户备份
  - 不在日志中输出助记词
  - 导入后立即清除输入框
- **网络安全**:
  - 所有 API 调用使用 HTTPS
  - 实施证书固定（Certificate Pinning）
  - 验证服务器响应
- **数据安全**:
  - 敏感数据加密存储
  - 实施数据脱敏
  - 定期清理缓存

### 代码质量
- **ESLint**: 遵循 Airbnb React Native 规范
- **Prettier**: 统一代码格式
- **测试覆盖率**: > 70%
- **代码审查**: 所有 PR 必须经过审查

## 测试策略

### 单元测试
```typescript
// 使用 Jest + React Native Testing Library
describe('WalletService', () => {
  it('should create wallet with mnemonic', async () => {
    const wallet = await WalletService.createWallet();
    expect(wallet.mnemonic).toHaveLength(12);
    expect(wallet.address).toMatch(/^0x[a-fA-F0-9]{64}$/);
  });

  it('should import wallet from mnemonic', async () => {
    const mnemonic = 'test mnemonic phrase...';
    const wallet = await WalletService.importWallet(mnemonic);
    expect(wallet.address).toBeDefined();
  });
});
```

### 集成测试
```typescript
// 测试 API 集成
describe('ChatService', () => {
  it('should send message and receive response', async () => {
    const response = await ChatService.sendMessage('Hello');
    expect(response.content).toBeDefined();
    expect(response.role).toBe('assistant');
  });
});
```

### E2E 测试
```typescript
// 使用 Detox 进行 E2E 测试
describe('Wallet Flow', () => {
  it('should create new wallet', async () => {
    await element(by.id('create-wallet-btn')).tap();
    await element(by.id('confirm-btn')).tap();
    await expect(element(by.id('wallet-address'))).toBeVisible();
  });
});
```

## 部署流程

### 开发环境
```bash
# 安装依赖
npm install

# 启动开发服务器
npx expo start

# iOS 模拟器
npx expo start --ios

# Android 模拟器
npx expo start --android

# 物理设备
# 扫描二维码使用 Expo Go 应用
```

### 构建配置

#### iOS 构建
```bash
# 使用 EAS Build
eas build --platform ios --profile production

# 本地构建
npx expo run:ios --configuration Release
```

#### Android 构建
```bash
# 使用 EAS Build
eas build --platform android --profile production

# 本地构建
npx expo run:android --variant release
```

### 发布流程

#### App Store (iOS)
1. 配置 app.json 中的 iOS 设置
2. 准备应用图标和启动画面
3. 使用 EAS Submit 提交
4. 等待 Apple 审核

#### Google Play (Android)
1. 配置 app.json 中的 Android 设置
2. 生成签名密钥
3. 使用 EAS Submit 提交
4. 发布到 Google Play

### 环境变量
```bash
# .env.production
EXPO_PUBLIC_GATEWAY_URL=https://api.aizcspace.com
EXPO_PUBLIC_APTOS_NETWORK=mainnet
EXPO_PUBLIC_APTOS_NODE_URL=https://fullnode.mainnet.aptoslabs.com
EXPO_PUBLIC_LITELLM_URL=https://litellm.aizcspace.com
```

## 性能优化

### 应用性能
- **启动优化**:
  - 延迟加载非关键模块
  - 优化启动画面
  - 减少初始化时间
- **渲染优化**:
  - 使用 FlatList 虚拟滚动
  - 实施图片懒加载
  - 避免过度渲染
- **内存优化**:
  - 及时清理监听器
  - 控制缓存大小
  - 优化图片资源

### 网络优化
- **请求优化**:
  - 实施请求缓存
  - 批量请求合并
  - 使用 HTTP/2
- **数据优化**:
  - 压缩请求和响应
  - 分页加载数据
  - 增量更新

### 包体积优化
- **代码分割**: 按需加载模块
- **资源优化**: 压缩图片和字体
- **依赖优化**: 移除未使用的依赖

## 监控与分析

### 错误监控
- **Sentry**: 捕获和追踪错误
- **Crashlytics**: 崩溃报告
- **日志系统**: 结构化日志记录

### 性能监控
- **React Native Performance**: 性能指标
- **Network Monitor**: 网络请求监控
- **Memory Profiler**: 内存使用分析

### 用户分析
- **Firebase Analytics**: 用户行为分析
- **Mixpanel**: 事件追踪
- **自定义埋点**: 关键操作追踪

## 常用命令

### 开发命令
```bash
# 启动开发服务器
npm start
npm run ios
npm run android

# 测试
npm test
npm run test:watch
npm run test:coverage

# 代码检查
npm run lint
npm run lint:fix
npm run type-check

# 构建
npm run build:ios
npm run build:android
```

### EAS 命令
```bash
# 登录 Expo
eas login

# 配置项目
eas build:configure

# 构建应用
eas build --platform ios
eas build --platform android
eas build --platform all

# 提交应用
eas submit --platform ios
eas submit --platform android

# 更新 OTA
eas update --branch production
```

## 故障排查

### 常见问题

#### 1. Metro Bundler 错误
```bash
# 清除缓存
npx expo start --clear

# 重置 Metro
rm -rf node_modules
npm install
```

#### 2. iOS 构建失败
```bash
# 清除 iOS 构建缓存
cd ios && pod deintegrate
pod install
cd ..
```

#### 3. Android 构建失败
```bash
# 清除 Android 构建缓存
cd android
./gradlew clean
cd ..
```

#### 4. 钱包连接问题
- 检查 Aptos 网络配置
- 验证节点 URL 可访问
- 检查私钥格式

#### 5. AI 对话失败
- 检查 Gateway URL 配置
- 验证 API Token
- 检查网络连接

## 最佳实践

### 钱包开发
- 实施多重安全验证
- 提供清晰的交易确认界面
- 实时显示 Gas 费估算
- 支持交易取消和加速

### AI 对话
- 实施流式响应提升体验
- 提供对话上下文管理
- 实施智能重试机制
- 优化长文本显示

### 用户体验
- 提供清晰的加载状态
- 实施友好的错误提示
- 支持离线功能
- 优化动画和过渡效果

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**项目版本**: Mobile v1.0
**技术栈版本**: React Native 0.73 + Expo SDK 50 + TypeScript 5.3

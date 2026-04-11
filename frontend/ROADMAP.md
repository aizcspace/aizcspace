# GAAS Platform 前端开发路线图

## 🎯 当前阶段：Phase 1 - 核心功能完善

### 任务清单

#### 1. 图表库集成
**目标**: 替换 Dashboard 中的模拟图表，使用真实图表库

- [ ] 安装 ECharts 或 Recharts
- [ ] 创建通用图表组件 (`src/components/charts/`)
  - LineChart - 运行趋势
  - BarChart - 用量统计
  - PieChart - 分布统计
- [ ] 更新 DashboardPage 集成真实图表

#### 2. API Market 功能完善
**目标**: 完成 API 市场的核心功能

- [ ] **MarketHome**
  - [ ] 产品详情页 (点击卡片进入)
  - [ ] 购买流程弹窗 (选择套餐 -> 确认 -> 支付)
  - [ ] 真实数据集成 (替换 mock 数据)
  
- [ ] **MyOrders**
  - [ ] 订单详情页
  - [ ] 支付状态轮询
  - [ ] 取消/退款功能
  
- [ ] **MyKeys**
  - [ ] 创建新密钥功能
  - [ ] 密钥权限配置
  - [ ] 密钥轮换功能
  
- [ ] **BillingUsage**
  - [ ] 用量统计图表
  - [ ] 计费明细表
  - [ ] 导出报表

#### 3. 公共组件库提取
**目标**: 统一 UI 组件，减少重复代码

- [ ] 创建 `src/components/ui/` 目录
- [ ] 提取通用组件:
  - [ ] Button - 各种变体 (primary, secondary, ghost, danger)
  - [ ] Card - 卡片容器
  - [ ] Modal - 弹窗组件
  - [ ] Table - 数据表格
  - [ ] Form - 表单组件 (Input, Select, Checkbox, etc.)
  - [ ] Loading - 加载状态
  - [ ] Empty - 空状态
  - [ ] Error - 错误状态

#### 4. Projects 功能完善
**目标**: 完成项目管理功能

- [ ] 创建项目表单
- [ ] 项目详情页
- [ ] 任务管理
- [ ] 成员管理
- [ ] 文件上传

#### 5. 数据层优化
**目标**: 统一 API 调用和数据管理

- [ ] 创建 `src/hooks/` 目录
  - [ ] useApi - API 请求 hook
  - [ ] useAuth - 认证状态
  - [ ] useProject - 当前项目上下文
- [ ] 完善 `src/services/` 下的 API 服务
- [ ] 添加请求拦截器 (token, error handling)

#### 6. 工作台功能
**目标**: 为各工作台添加基础功能

- [ ] DevWorkbench - 代码编辑器集成
- [ ] QuantWorkbench - 策略编辑器
- [ ] VideoWorkbench - 视频生成界面
- [ ] FinancialWorkbench - 金融数据展示
- [ ] EcommerceWorkbench - 电商工具

---

## 📁 文件结构建议

```
src/
├── components/
│   ├── ui/              # 通用UI组件
│   │   ├── Button.tsx
│   │   ├── Card.tsx
│   │   ├── Modal.tsx
│   │   ├── Table.tsx
│   │   ├── Form/
│   │   │   ├── Input.tsx
│   │   │   ├── Select.tsx
│   │   │   └── TextArea.tsx
│   │   ├── Loading.tsx
│   │   ├── Empty.tsx
│   │   └── Error.tsx
│   ├── charts/          # 图表组件
│   │   ├── LineChart.tsx
│   │   ├── BarChart.tsx
│   │   └── PieChart.tsx
│   └── common/          # 业务通用组件
├── hooks/               # 自定义Hooks
│   ├── useApi.ts
│   ├── useAuth.ts
│   └── useProject.ts
├── services/            # API服务
│   ├── api.ts           # 基础API配置
│   ├── auth.ts
│   ├── projects.ts
│   ├── apiMarket.ts
│   └── dashboard.ts
├── stores/              # 状态管理
│   ├── authStore.ts
│   └── projectStore.ts
├── utils/               # 工具函数
│   ├── format.ts
│   ├── date.ts
│   └── validate.ts
└── types/               # 类型定义
    ├── api.ts
    ├── project.ts
    └── common.ts
```

---

## 🔧 技术规范

### 代码风格
- 使用 TypeScript 严格模式
- 组件使用函数式组件 + Hooks
- Props 使用 interface 定义
- 事件处理函数以 `handle` 开头

### 样式规范
- 使用 Tailwind CSS 工具类
- 颜色使用 Tailwind 调色板
- 响应式断点: sm(640), md(768), lg(1024), xl(1280)
- 间距使用 4 的倍数

### 命名规范
- 组件: PascalCase (e.g., `ApiMarketPage.tsx`)
- 工具函数: camelCase (e.g., `formatDate.ts`)
- 常量: UPPER_SNAKE_CASE
- 类型: PascalCase + 后缀 (e.g., `ApiProduct`, `ProjectFilters`)

---

## 🚀 执行建议

### 优先级排序
1. **P0** - 公共组件库提取 (影响所有页面)
2. **P0** - Dashboard 图表集成 (用户首页)
3. **P1** - API Market 购买流程 (核心功能)
4. **P1** - Projects 创建/编辑功能
5. **P2** - 工作台功能
6. **P2** - 性能优化

### 开发流程
1. 先提取公共组件，替换现有代码
2. 完善 Dashboard 真实数据
3. 完成 API Market 核心功能
4. 逐个完善其他模块

---

## 📊 完成度追踪

| 模块 | 完成度 | 状态 |
|------|--------|------|
| Dashboard | 60% | 🟡 进行中 |
| API Market | 50% | 🟡 进行中 |
| Projects | 40% | 🟡 进行中 |
| Workbenches | 20% | 🔴 待开始 |
| Community | 10% | 🔴 待开始 |
| Wallet/Token | 10% | 🔴 待开始 |
| Settings | 30% | 🟡 进行中 |

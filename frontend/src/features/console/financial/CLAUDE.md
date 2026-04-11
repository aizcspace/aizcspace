# Financial Workbench - 金融工作台

> 版本: v1.0 | 更新: 2026-03-31 | 状态: ✅ 已完成

## 模块概述

金融工作台是 GAAS 平台的量化交易和 AI 交易代理管理模块，提供：
- 📈 量化策略管理（趋势、网格、套利、期权、自定义）
- 🔬 策略回测分析
- 🤖 AI 交易代理配置与监控
- 📊 实时交易监控与报表

## 目录结构

```
financial/
├── CLAUDE.md                   # 模块文档
├── routes.tsx                  # 路由配置
├── pages/
│   └── FinancialWorkbenchPage.tsx  # 主页面
├── components/
│   ├── StrategyManager.tsx     # 策略管理组件
│   ├── BacktestPanel.tsx       # 回测面板组件
│   └── AgentManager.tsx        # AI 代理管理组件
└── hooks/
    └── useFinancial.ts         # 金融相关 Hooks
```

## 功能模块

### 1. 量化策略管理 (StrategyManager)

**功能特性**:
- 策略列表展示（卡片布局）
- 创建/编辑策略（支持多种策略类型）
- 策略模板选择
- 策略状态切换（激活/暂停）
- 策略删除

**策略类型**:
- `trend` - 趋势跟踪策略
- `grid` - 网格交易策略
- `arbitrage` - 套利策略
- `options` - 期权策略
- `custom` - 自定义策略

**策略配置**:
- 交易对（symbols）
- 时间周期（timeframe）
- 初始资金（initialCapital）
- 仓位大小（positionSize）
- 技术指标（indicators）
- 风控参数（stopLoss, takeProfit, trailingStop, maxDrawdown）

### 2. 回测分析 (BacktestPanel)

**功能特性**:
- 回测任务列表
- 创建回测任务
- 回测进度监控
- 详细结果展示
- 权益曲线图表
- 绩效指标分析

**绩效指标**:
- 总收益率（totalReturn）
- 年化收益率（annualizedReturn）
- 夏普比率（sharpeRatio）
- 最大回撤（maxDrawdown）
- 胜率（winRate）
- 盈亏比（profitFactor）
- 交易次数统计

### 3. AI 交易代理 (AgentManager)

**功能特性**:
- 代理列表展示
- 创建/编辑代理
- 启动/停止/暂停控制
- 实时盈亏监控
- 持仓详情查看
- 风控参数配置

**代理类型**:
- `scalping` - 高频短线交易
- `swing` - 波段交易
- `position` - 趋势持仓
- `arbitrage` - 套利交易
- `market_making` - 做市策略

**AI 配置**:
- AI 模型选择
- 置信度阈值
- 自动交易开关

### 4. 实时监控 (FinancialWorkbenchPage)

**功能特性**:
- 市场行情展示
- 投资组合概览
- 盈亏趋势图表
- 运行状态监控
- 最近活动记录

## 页面布局

```
FinancialWorkbenchPage
├── 页面标题
├── 市场行情（4个交易对卡片）
└── Tabs
    ├── 概览
    │   ├── 投资组合概览（4个统计卡片）
    │   ├── 盈亏趋势图 + 快速操作 + 运行状态
    │   └── 最近活动
    ├── 量化策略 → StrategyManager
    ├── 回测分析 → BacktestPanel
    ├── AI 代理 → AgentManager
    └── 数据报表（开发中）
```

## API 服务

所有 API 服务定义在 `frontend/src/services/financial.ts`:

### 策略 API
- `listStrategies()` - 获取策略列表
- `getStrategy(id)` - 获取策略详情
- `createStrategy(data)` - 创建策略
- `updateStrategy(id, data)` - 更新策略
- `deleteStrategy(id)` - 删除策略
- `toggleStrategy(id, status)` - 切换策略状态

### 回测 API
- `listBacktests()` - 获取回测列表
- `getBacktest(id)` - 获取回测详情
- `createBacktest(data)` - 创建回测
- `deleteBacktest(id)` - 删除回测

### 代理 API
- `listAgents()` - 获取代理列表
- `getAgent(id)` - 获取代理详情
- `createAgent(data)` - 创建代理
- `updateAgent(id, data)` - 更新代理
- `deleteAgent(id)` - 删除代理
- `startAgent(id)` - 启动代理
- `stopAgent(id)` - 停止代理
- `pauseAgent(id)` - 暂停代理
- `getAgentPositions(id)` - 获取代理持仓
- `closePosition(agentId, positionId)` - 平仓

### 市场数据 API
- `getMarketData(symbols)` - 获取市场数据
- `getPortfolioSummary()` - 获取投资组合概览
- `getTradeHistory(params)` - 获取交易历史

## Hooks

所有 Hooks 定义在 `hooks/useFinancial.ts`，使用 TanStack Query:

### 策略 Hooks
- `useStrategies()` - 获取策略列表
- `useStrategy(id)` - 获取策略详情
- `useCreateStrategy()` - 创建策略
- `useUpdateStrategy()` - 更新策略
- `useDeleteStrategy()` - 删除策略
- `useToggleStrategy()` - 切换策略状态
- `useStrategyTemplates()` - 获取策略模板
- `useApplyTemplate()` - 应用模板

### 回测 Hooks
- `useBacktests()` - 获取回测列表
- `useBacktest(id)` - 获取回测详情（自动轮询）
- `useCreateBacktest()` - 创建回测
- `useDeleteBacktest()` - 删除回测

### 代理 Hooks
- `useAgents()` - 获取代理列表
- `useAgent(id)` - 获取代理详情（自动轮询）
- `useCreateAgent()` - 创建代理
- `useUpdateAgent()` - 更新代理
- `useDeleteAgent()` - 删除代理
- `useStartAgent()` - 启动代理
- `useStopAgent()` - 停止代理
- `usePauseAgent()` - 暂停代理
- `useAgentPositions(id)` - 获取持仓（自动轮询）
- `useClosePosition()` - 平仓

### 市场数据 Hooks
- `useMarketData(symbols)` - 获取市场数据（自动刷新）
- `usePortfolioSummary()` - 获取投资组合概览
- `useTradeHistory(params)` - 获取交易历史

## 路由配置

```typescript
// routes.tsx
export const financialRoutes: RouteObject[] = [
  {
    path: 'financial',
    element: <FinancialWorkbenchPage />,
  },
];
```

在主路由中引入:
```typescript
import { financialRoutes } from './features/console/financial/routes';

{
  path: '/console',
  children: [
    ...financialRoutes,
    // ...其他路由
  ]
}
```

## 依赖组件

### shadcn/ui 组件
- Card, CardContent, CardHeader, CardTitle
- Button
- Badge
- Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger
- Form, FormControl, FormField, FormItem, FormLabel, FormMessage
- Input
- Select, SelectContent, SelectItem, SelectTrigger, SelectValue
- Tabs, TabsContent, TabsList, TabsTrigger
- Switch

### 第三方库
- `recharts` - 图表库（权益曲线、盈亏趋势）
- `lucide-react` - 图标库
- `@tanstack/react-query` - 数据获取
- `react-hook-form` + `zod` - 表单处理

## 开发规范

### 组件结构
```typescript
// 组件使用函数式组件 + TypeScript
interface ComponentProps {
  // Props 定义
}

export function ComponentName({ prop1, prop2 }: ComponentProps) {
  // 组件实现
}
```

### 状态管理
- 使用 TanStack Query 管理服务端状态
- 使用 React useState 管理局部 UI 状态
- 避免使用全局状态管理金融数据

### 性能优化
- 使用 `React.memo` 优化列表渲染
- 使用 `useMemo` 缓存计算结果
- 图表组件使用 `ResponsiveContainer` 自适应

### 错误处理
- API 错误使用 toast 提示
- 表单验证使用 zod schema
- 加载状态使用骨架屏

## 后续优化方向

1. **数据报表**
   - 策略表现对比图表
   - 月度收益统计
   - 交易历史分析

2. **高级功能**
   - 策略参数优化（遗传算法）
   - 多策略组合回测
   - 实时交易信号推送

3. **用户体验**
   - 拖拽排序策略
   - 批量操作
   - 导出报表

**最后更新**: 2026-03-31

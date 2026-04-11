# 代币经济页面 (Token Economy Page)

## 概述
代币经济页面是一个完整的加密货币交易界面，包含交易市场、订单簿、价格图表、钱包余额、持仓管理和交易功能。

## 文件结构
```
token-economy/
├── components/           # 组件目录
│   ├── TradingMarket.tsx        # 交易市场组件
│   ├── OrderBook.tsx           # 订单簿组件
│   ├── WalletBalance.tsx       # 钱包余额组件
│   ├── PriceChartSection.tsx   # 价格图表区域组件
│   ├── PositionsHistory.tsx    # 持仓和历史组件
│   ├── TradingForm.tsx         # 交易表单组件
│   └── index.ts               # 组件导出文件
├── hooks/               # 自定义Hook目录
│   └── useTokenEconomyData.ts  # 数据管理Hook
├── types/               # 类型定义目录
│   └── index.ts                # 类型定义文件
├── TokenEconomyPage.tsx # 主页面组件
└── README.md           # 说明文档
```

## 组件说明

### 1. TradingMarket (交易市场)
- **功能**: 显示所有可用的交易对，包括价格、涨跌幅、24小时高低价和成交量
- **特性**: 
  - 支持交易对选择
  - 实时价格更新
  - 响应式设计
  - 视觉化涨跌指示

### 2. OrderBook (订单簿)
- **功能**: 显示买卖盘订单信息
- **特性**:
  - 买盘和卖盘分离显示
  - 实时订单更新
  - 价格、数量、总计三列布局
  - 颜色区分买卖盘

### 3. WalletBalance (钱包余额)
- **功能**: 显示用户钱包中各种代币的余额
- **特性**:
  - 总价值计算
  - 多币种支持
  - 货币图标显示
  - 连接状态指示

### 4. PriceChartSection (价格图表区域)
- **功能**: 显示选中交易对的价格图表和基本信息
- **特性**:
  - 实时价格图表
  - 24小时统计信息
  - 价格变化指示
  - 可配置图表参数

### 5. PositionsHistory (持仓和历史)
- **功能**: 显示用户的持仓情况和交易历史
- **特性**:
  - 持仓管理
  - 交易历史记录
  - 盈亏计算
  - 分页显示

### 6. TradingForm (交易表单)
- **功能**: 提供买入/卖出交易界面
- **特性**:
  - 市价/限价订单
  - 杠杆交易
  - 实时价格计算
  - 表单验证

## 数据管理

### useTokenEconomyData Hook
- **功能**: 统一管理页面数据和状态
- **包含**:
  - 钱包余额数据
  - 市场数据
  - 订单簿数据
  - 持仓和历史数据
  - 价格历史数据
  - 交易处理逻辑

## 类型定义

### 主要类型
- `WalletBalance`: 钱包余额类型
- `TradingPair`: 交易对类型
- `MarketData`: 市场数据类型
- `OrderBook`: 订单簿类型
- `Position`: 持仓类型
- `TradeHistory`: 交易历史类型
- `TradeFormData`: 交易表单数据类型
- `PriceDataPoint`: 价格数据点类型

## 使用方式

```tsx
import { TokenEconomyPage } from '../features/console/token-economy/TokenEconomyPage';

// 在路由中使用
<Route path="/token-economy" element={<TokenEconomyPage />} />
```

## 特性

### 响应式设计
- 支持不同屏幕尺寸
- 自适应布局
- 移动端友好

### 实时更新
- 价格实时更新
- 订单簿实时刷新
- 持仓状态同步

### 用户体验
- 流畅的动画效果
- 直观的视觉反馈
- 便捷的操作流程

### 国际化支持
- 中英文切换
- 多语言文本
- 本地化格式

## 开发说明

### 添加新功能
1. 在 `types/index.ts` 中定义相关类型
2. 在 `components/` 中创建新组件
3. 在 `useTokenEconomyData.ts` 中添加数据处理逻辑
4. 在主页面中集成新组件

### 样式定制
- 使用 Tailwind CSS 类名
- 支持渐变背景
- 响应式断点
- 主题色彩系统

### 性能优化
- 组件懒加载
- 数据缓存
- 防抖处理
- 虚拟滚动

## 注意事项

1. **数据安全**: 确保敏感数据的安全处理
2. **错误处理**: 完善的错误边界和用户提示
3. **性能监控**: 关注组件渲染性能
4. **可访问性**: 支持键盘导航和屏幕阅读器
5. **测试覆盖**: 确保关键功能的测试覆盖

## 未来规划

- [ ] 添加更多图表类型
- [ ] 支持更多订单类型
- [ ] 集成实时通知
- [ ] 添加交易策略
- [ ] 支持多账户管理


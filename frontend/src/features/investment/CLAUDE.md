# Investment Module - 投资模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Investment 模块负责投资组合管理：
- 📈 投资组合展示
- 💰 收益统计
- 📊 资产配置

## 类型

```typescript
interface Investment {
  id: string;
  portfolio: Portfolio;
  pnl: number;
  pnlPercent: number;
}
```

**最后更新**: 2026-03-29

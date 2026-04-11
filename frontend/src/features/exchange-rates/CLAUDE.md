# Exchange Rates Module - 汇率模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Exchange Rates 模块负责汇率管理：
- 💱 实时汇率
- 📊 历史走势
- ⚙️ 汇率配置

## 类型

```typescript
interface ExchangeRate {
  from: string;
  to: string;
  rate: number;
  updatedAt: number;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0

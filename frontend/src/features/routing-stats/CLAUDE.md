# Routing Stats Module - 路由统计模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Routing Stats 模块负责 LLM 路由统计：
- 📊 路由分析
- 🔄 模型分布
- 💰 成本统计

## 类型

```typescript
interface RoutingStats {
  model: string;
  requests: number;
  latency: number;
  cost: number;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0

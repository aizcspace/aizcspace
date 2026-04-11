# Billing Module - 计费模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Billing 模块负责 GAAS Platform 的计费和充值功能，包括：
- 💰 用户充值
- 💳 支付集成
- 📊 消费记录
- 💎 AIZC 代币管理

---

## 目录结构

```
billing/
├── api/                  # API 服务
├── AizcDepositWithdraw.tsx  # 充值/提现页面
├── AizcWallet.tsx          # AIZC 钱包页面
├── BillingPage.tsx          # 计费主页
├── EnhancedBillingPage.tsx   # 增强版计费页面
├── index.tsx               # 模块入口
├── mockData.ts            # 模拟数据
└── RechargePage.tsx        # 充值页面
```

---

## 组件说明

### BillingPage - 计费主页

**功能**：
- 余额显示
- 充值入口
- 消费概览
- 套餐选择

### RechargePage - 充值页面

**功能**：
- 支付方式选择
- 金额输入
- 支付流程
- 订单确认

### AizcDepositWithdraw - 充值/提现

**功能**：
- AIZC 代币充值
- 提现申请
- 交易记录

### AizcWallet - AIZC 钱包

**功能**：
- 钱包余额
- 交易历史
- 资产概览

---

## API 服务

```typescript
// /api/billing
- GET  /balance          # 获取余额
- POST /recharge        # 充值
- POST /withdraw        # 提现
- GET  /transactions    # 交易记录
- GET  /packages        # 可用套餐
```

---

## 类型定义

```typescript
interface BillingPackage {
  id: string;
  name: string;
  amount: number;      // AIZC 数量
  price: number;        // 人民币价格
  bonus?: number;       // 赠送数量
}

interface Transaction {
  id: string;
  type: 'recharge' | 'consume' | 'bonus' | 'withdraw';
  amount: number;
  balance: number;
  status: 'pending' | 'completed' | 'failed';
  createdAt: number;
}

interface WalletBalance {
  aizcBalance: number;
  withdrawableBalance: number;
  frozenBalance: number;
}
```

---

## 状态管理

```typescript
// 使用 Zustand
interface BillingState {
  balance: WalletBalance | null;
  transactions: Transaction[];
  packages: BillingPackage[];
  isLoading: boolean;
}
```

---

## 依赖

| 依赖 | 说明 |
|------|------|
| @/lib/api | HTTP 请求封装 |
| @/stores/billing | 计费状态管理 |
| @/components/ui | UI 组件库 |

---

## 开发进度

| 组件 | 状态 |
|------|------|
| BillingPage | 🔄 开发中 |
| RechargePage | 🔄 开发中 |
| AizcDepositWithdraw | 🔄 开发中 |
| AizcWallet | 🔄 开发中 |

---

## 相关文档

- [Backend Billing 模块](../../backend/internal/billing/CLAUDE.md)
- [支付网关集成](../payment/README.md)

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Frontend Team
**版本**: v1.0.0

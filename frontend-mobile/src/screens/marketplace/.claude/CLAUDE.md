# 移动端二手交易页面

## 模块概述

移动端二手交易市场，使用 AIZC/AIT 代币支付，智能合约担保交易。

**核心页面**:
- 商品列表
- 发布商品
- 交易管理

## 页面组件

### 1. 发布商品
```typescript
interface PublishItemScreen {
    onPublish: (item: ItemData) => void;
    onUploadImages: () => void;
}
```

### 2. 交易管理
```typescript
interface TransactionScreen {
    transaction: Transaction;
    onConfirmReceipt: () => void;
}
```

## 担保交易流程

```
买家下单 → 代币锁定在智能合约
         ↓
卖家发货 → 买家确认收货
         ↓
智能合约释放代币给卖家
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0

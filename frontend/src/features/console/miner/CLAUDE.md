# Miner Module - 矿工/算力模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Miner 模块负责 GAAS Platform 的算力/挖矿相关功能：
- ⛏️ 算力市场
- 💻 设备管理
- 📊 收益统计
- 🔧 设备配置

## 目录结构

```
miner/
├── pages/
│   ├── MinerMarketPage.tsx    # 算力市场
│   ├── MinerDashboard.tsx      # 仪表盘
│   └── MinerDevicesPage.tsx    # 设备管理
├── hooks/
│   └── useMiner.ts
└── components/
    ├── DeviceCard.tsx
    └── EarningsChart.tsx
```

## 核心功能

### MinerDashboard - 矿工仪表盘

- 算力概览
- 今日收益
- 设备状态

### MinerMarket - 算力市场

- 算力套餐购买
- 矿机租赁
- 收益计算器

## 类型

```typescript
interface MinerDevice {
  id: string;
  name: string;
  type: 'cloud' | 'physical';
  hashRate: string;
  earnings: string;
  status: 'active' | 'paused' | 'maintenance';
}

interface MiningPackage {
  id: string;
  name: string;
  hashRate: string;
  price: number;
  duration: number;  // 天
  returns: number;  // 预期收益
}
```

## API

```typescript
// /api/miner
GET  /devices           # 设备列表
POST /devices/add        # 添加设备
GET  /earnings          # 收益统计
GET  /packages           # 算力套餐
POST /packages/:id/buy   # 购买套餐
```

**最后更新**: 2026-03-29
**版本**: v1.0.0

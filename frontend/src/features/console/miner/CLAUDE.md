# Miner Module - 矿工/POD管理模块

> 版本: v2.0 | 更新: 2026-04-13 | 状态: ✅ 已完成POD管理重新设计

## 模块概述

Miner 模块是 GAAS Platform 的矿工中心，采用POD管理模式：
- 🚀 **入口检查** - 订阅制访问控制
- 📦 **POD管理** - K8S POD生命周期管理
- 🌐 **流量计费** - 住宅IP代理流量计费
- 💰 **资源计费** - CPU/内存按小时计费
- 📊 **日志查看** - POD实时日志

## 重新设计说明

矿工中心已从VM管理（模型部署）重新设计为POD管理：
- 用户必须先订阅套餐才能创建POD
- 流量作为套餐档次区分
- POD按CPU/内存资源计费
- 去除模型部署功能
- 日志查看改为POD日志

## 目录结构

```
miner/
├── types/                          # 类型定义
│   ├── pod.ts                     # POD相关类型
│   ├── traffic.ts                 # 流量计费类型
│   └── entry.ts                   # 入口检查类型
├── api/                           # API服务
│   ├── podApi.ts                  # POD管理API
│   ├── entryApi.ts                # 入口检查API
│   ├── trafficApi.ts              # 流量管理API
│   └── minerV2Api.ts              # 矿工v2 API
├── hooks/                         # React Query Hooks
│   ├── usePod.ts                  # POD管理Hooks
│   ├── useEntry.ts                # 入口检查Hooks
│   └── useTraffic.ts              # 流量管理Hooks
├── pages/                         # 页面组件
│   ├── MinerOnboardingPage.tsx    # 矿工注册引导
│   ├── MinerSubscribePage.tsx     # 套餐订阅
│   ├── MinerCreatePodPage.tsx     # 创建POD
│   ├── MinerPodsPage.tsx          # POD管理
│   ├── MinerAccountsPage.tsx      # 账号管理
│   ├── MinerEarningsV2Page.tsx    # 收益管理
│   ├── MinerVMsPage.tsx           # VM管理(废弃)
│   ├── MinerProxiesPage.tsx       # 代理管理
│   ├── MinerSubscriptionPage.tsx  # 订阅管理
│   └── MinerGatewayPage.tsx       # 网关统计
├── components/                    # 组件
│   └── MinerEntryGuard.tsx        # 入口守卫
├── routes.tsx                     # 路由配置
└── index.tsx                      # 模块导出
```

## 页面路由

### POD管理新路由
- `/console/miner/onboarding` - 矿工注册引导
- `/console/miner/subscription-required` - 套餐订阅
- `/console/miner/create-pod` - 创建POD
- `/console/miner/pods` - POD管理

### 原有路由
- `/console/miner-accounts` - 账号管理
- `/console/miner-earnings` - 收益管理
- `/console/miner-vms` - VM管理(废弃，返回410)
- `/console/miner-proxies` - 代理管理
- `/console/miner-subscription` - 订阅管理
- `/console/miner-gateway` - 网关统计

## 使用流程

### 新用户流程

1. **访问矿工中心** `/console/miner`
2. **入口守卫检查** - 自动重定向
3. **注册矿工** `/console/miner/onboarding`
   - 选择模式：K8S Pod / ARM边缘服务器
4. **订阅套餐** `/console/miner/subscription-required`
   - 选择流量套餐：基础版/专业版/企业版/无限版
5. **创建POD** `/console/miner/create-pod`
   - 配置CPU/内存资源
   - 启用代理
   - 查看费用预估
6. **管理POD** `/console/miner/pods`
   - 启动/停止/删除POD
   - 查看日志
   - 查看费用

## 核心类型

### POD类型
```typescript
interface MinerPod {
  id: string;
  miner_id: string;
  user_id: string;
  name: string;
  status: 'pending' | 'running' | 'stopped' | 'error' | 'terminating' | 'terminated';
  
  // 资源配置
  cpu_request: string;
  cpu_limit: string;
  memory_request: string;
  memory_limit: string;
  storage_gb: number;
  
  // 计费
  cpu_cost_per_hour: number;
  memory_cost_per_hour: number;
  total_cost_per_hour: number;
  total_runtime_minutes: number;
  current_month_cost: number;
}
```

### 流量套餐
```typescript
interface TrafficPlan {
  id: string;
  name: string;
  monthly_fee: number;
  included_traffic_gb: number;
  overage_price_per_gb: number;
  max_concurrent_ips: number;
  max_bandwidth_mbps: number;
}
```

## 计费模型

### POD资源计费
```
每小时费用 = CPU费用 + 内存费用
CPU: ¥0.50/核/小时
内存: ¥0.20/GB/小时

示例：
- 2核4GB POD: 2×0.50 + 4×0.20 = ¥1.80/小时
- 4核8GB POD: 4×0.50 + 8×0.20 = ¥3.60/小时
```

### 流量套餐
| 套餐 | 月费 | 流量 | 超额单价 | 并发IP |
|------|------|------|----------|--------|
| 基础版 | ¥10 | 10GB | ¥1/GB | 1 |
| 专业版 | ¥50 | 100GB | ¥0.5/GB | 3 |
| 企业版 | ¥200 | 500GB | ¥0.4/GB | 10 |
| 无限版 | ¥500 | 2000GB | ¥0.3/GB | 50 |

## Hooks使用示例

### 获取POD列表
```typescript
const { data: podData } = usePodByMiner(minerId);
const pod = podData;
```

### 创建POD
```typescript
const createPod = useCreatePod();
await createPod.mutateAsync({
  minerId,
  data: {
    name: 'my-pod',
    subscription_id: 'sub-xxx',
    traffic_plan_id: 'plan-pro',
    cpu_limit: '2000m',
    memory_limit: '2Gi',
  },
});
```

### 入口检查
```typescript
const { entryStatus, canAccessMinerCenter } = useEntryGuard();

if (entryStatus?.required_action === 'subscribe') {
  navigate('/console/miner/subscription-required');
}
```

### 流量管理
```typescript
const { data: quota } = useTrafficQuota(minerId);
const { data: plans } = useTrafficPlans();
const subscribe = useSubscribePlan();
```

## 入口守卫

使用 `MinerEntryGuard` 组件保护矿工中心路由：

```typescript
<Route path="miner" element={<MinerEntryGuard />}>
  <Route index element={<MinerDashboard />} />
  {/* 其他受保护的路由 */}
</Route>
```

入口守卫会根据用户状态自动重定向：
- 无矿工身份 → `/console/miner/onboarding`
- 未订阅 → `/console/miner/subscription-required`
- 无POD → `/console/miner/create-pod`
- POD未运行 → `/console/miner/pods`
- 全部完成 → 允许访问矿工中心

## API列表

### POD管理
```
POST   /api/v2/miner/:miner_id/pods              # 创建POD
GET    /api/v2/miner/:miner_id/pods              # 列出POD
GET    /api/v2/miner/pods/:pod_id                # 获取POD
GET    /api/v2/miner/pods/:pod_id/status         # 获取状态
GET    /api/v2/miner/pods/:pod_id/cost           # 获取费用
POST   /api/v2/miner/pods/:pod_id/start          # 启动POD
POST   /api/v2/miner/pods/:pod_id/stop           # 停止POD
DELETE /api/v2/miner/pods/:pod_id                # 删除POD
GET    /api/v2/miner/pods/:pod_id/logs           # 获取日志
```

### 入口检查
```
GET    /api/v2/miner/entry-status          # 获取入口状态
POST   /api/v2/miner/check-entry           # 检查入口权限
POST   /api/v2/miner/onboarding            # 注册矿工
POST   /api/v2/miner/subscribe             # 订阅套餐
```

### 流量管理
```
GET    /api/v2/miner/:miner_id/traffic/quota    # 获取流量额度
GET    /api/v2/miner/:miner_id/traffic/usage    # 获取使用历史
GET    /api/v2/miner/:miner_id/traffic/bills    # 获取账单
GET    /api/v2/miner/traffic/plans              # 获取套餐列表
```

## 实现文件清单

| 文件 | 说明 |
|------|------|
| `types/pod.ts` | POD类型定义 |
| `types/traffic.ts` | 流量类型定义 |
| `types/entry.ts` | 入口检查类型定义 |
| `api/podApi.ts` | POD管理API |
| `api/entryApi.ts` | 入口检查API |
| `api/trafficApi.ts` | 流量管理API |
| `hooks/usePod.ts` | POD管理Hooks |
| `hooks/useEntry.ts` | 入口检查Hooks |
| `hooks/useTraffic.ts` | 流量管理Hooks |
| `pages/MinerOnboardingPage.tsx` | 注册引导页 |
| `pages/MinerSubscribePage.tsx` | 套餐订阅页 |
| `pages/MinerCreatePodPage.tsx` | 创建POD页 |
| `pages/MinerPodsPage.tsx` | POD管理页 |
| `components/MinerEntryGuard.tsx` | 入口守卫组件 |
| `routes.tsx` | 路由配置(更新) |
| `index.tsx` | 模块导出(更新) |

## 相关文档

- [POD实现详情](./POD_IMPLEMENTATION.md)
- [后端API设计](../../../../../backend/docs/MINER_POD_REDESIGN.md)
- [数据库迁移](../../../../../backend/migrations/20260413_miner_pod_redesign.sql)

---
**最后更新**: 2026-04-13
**版本**: v2.0.0
**状态**: ✅ 已完成

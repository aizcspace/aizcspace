# GAAS Platform - 缺失模块清单

## 需要创建的模块

根据架构设计，以下模块需要创建配置文件和实现：

### 1. 后端边缘主机管理模块 ⚠️ 高优先级

**位置**: `backend/internal/edge-host/`

**功能**:
- 边缘主机注册和绑定
- 边缘主机状态监控
- 多用户权限管理
- API 上报和聚合
- 健康检查和心跳

**需要创建**:
- `backend/internal/edge-host/.claude/CLAUDE.md`
- `backend/internal/edge-host/registration/` - 注册服务
- `backend/internal/edge-host/monitor/` - 监控服务
- `backend/internal/edge-host/api_aggregator/` - API 聚合

### 2. HTTP 402 计费中间件 ⚠️ 高优先级

**位置**: `backend/internal/http402/`

**功能**:
- HTTP 402 请求拦截
- Aptos 链上支付验证
- 支付凭证缓存
- 自动结算

**需要创建**:
- `backend/internal/http402/.claude/CLAUDE.md`
- `backend/internal/http402/middleware/` - 中间件
- `backend/internal/http402/verifier/` - 支付验证
- `backend/internal/http402/settlement/` - 结算服务

### 3. 联邦学习聚合服务 ⚠️ 高优先级

**位置**: `backend/internal/federated/`

**功能**:
- 全局模型管理
- 梯度聚合
- 贡献度计算
- AIZC 奖励分配

**需要创建**:
- `backend/internal/federated/.claude/CLAUDE.md`
- `backend/internal/federated/aggregator/` - 梯度聚合
- `backend/internal/federated/contribution/` - 贡献度计算
- `backend/internal/federated/reward/` - 奖励分配

### 4. 前端边缘主机管理界面 🟡 中优先级

**位置**: `frontend/src/features/console/edge-host/`

**功能**:
- 边缘主机列表
- 边缘主机绑定
- API 管理
- 收益统计

**需要创建**:
- `frontend/src/features/console/edge-host/.claude/CLAUDE.md`
- `frontend/src/features/console/edge-host/pages/` - 页面
- `frontend/src/features/console/edge-host/components/` - 组件

### 5. 移动端边缘主机管理 🟡 中优先级

**位置**: `frontend-mobile/src/screens/edge-host/`

**功能**:
- 边缘主机扫码绑定
- 声纹注册
- API 销售管理
- 数据贡献统计

**需要创建**:
- `frontend-mobile/src/screens/edge-host/.claude/CLAUDE.md`

### 6. 智能合约 - 联邦学习奖励 🟡 中优先级

**位置**: `contracts/sources/federated/`

**功能**:
- AIZC 奖励分配
- 贡献度记录
- 奖励池管理

**需要创建**:
- `contracts/sources/federated/FederatedReward.move`
- `contracts/sources/federated/ContributionTracker.move`

### 7. 智能合约 - HTTP 402 支付 🟡 中优先级

**位置**: `contracts/sources/payment/`

**功能**:
- AIT 支付验证
- 自动分账
- 支付记录

**需要创建**:
- `contracts/sources/payment/HTTP402Payment.move`
- `contracts/sources/payment/AutoSettlement.move`

## 配置文件标准化

### 需要统一的配置文件位置

**当前问题**:
- 根目录有两个 CLAUDE.md（根目录 + .claude/）
- 不清楚哪个是权威配置

**建议**:
1. **删除根目录的 CLAUDE.md**
2. **统一使用 `.claude/CLAUDE.md` 作为权威配置**
3. **所有子模块都使用 `.claude/CLAUDE.md` 模式**

### 标准化后的结构

```
gaas-platform/
├── .claude/
│   ├── CLAUDE.md                    # 主配置（权威）✅
│   ├── ARCHITECTURE_OVERVIEW.md     # 架构总览 ✅
│   ├── TOKEN_USAGE.md               # 代币使用 ✅
│   └── MISSING_MODULES.md           # 本文件 ✅
├── backend/
│   ├── .claude/CLAUDE.md            # 后端总配置 ⚠️ 需要创建
│   └── internal/
│       ├── edge-host/.claude/CLAUDE.md      ⚠️ 需要创建
│       ├── http402/.claude/CLAUDE.md        ⚠️ 需要创建
│       ├── federated/.claude/CLAUDE.md      ⚠️ 需要创建
│       ├── miner/.claude/CLAUDE.md          ✅ 已存在
│       └── token/.claude/CLAUDE.md          ✅ 已存在
├── frontend/
│   ├── .claude/CLAUDE.md            # 前端总配置 ⚠️ 需要创建
│   └── src/features/console/
│       └── edge-host/.claude/CLAUDE.md      ⚠️ 需要创建
├── frontend-mobile/
│   ├── .claude/CLAUDE.md            # 移动端总配置 ⚠️ 需要创建
│   └── src/screens/
│       └── edge-host/.claude/CLAUDE.md      ⚠️ 需要创建
├── edge-host/
│   └── .claude/CLAUDE.md            # 边缘主机配置 ✅ 已存在
├── contracts/
│   ├── .claude/CLAUDE.md            # 合约总配置 ⚠️ 需要创建
│   └── sources/
│       ├── federated/CLAUDE.md      ⚠️ 需要创建
│       └── payment/CLAUDE.md        ⚠️ 需要创建
└── references/
    └── CLAUDE.md                    # 参考项目说明 ✅ 已存在
```

## 优先级说明

### ⚠️ 高优先级（立即创建）
1. `backend/internal/edge-host/` - 边缘主机管理
2. `backend/internal/http402/` - HTTP 402 计费
3. `backend/internal/federated/` - 联邦学习聚合

### 🟡 中优先级（近期创建）
4. `frontend/src/features/console/edge-host/` - 前端管理界面
5. `frontend-mobile/src/screens/edge-host/` - 移动端管理
6. `contracts/sources/federated/` - 联邦学习合约
7. `contracts/sources/payment/` - HTTP 402 支付合约

### 🟢 低优先级（后续创建）
8. 各模块的详细子模块配置
9. 测试和文档配置

## 下一步行动

1. **立即行动**: 创建高优先级模块的目录结构和 CLAUDE.md 配置
2. **统一配置**: 删除根目录 CLAUDE.md，统一使用 `.claude/CLAUDE.md`
3. **补充文档**: 为每个新模块创建详细的配置文档
4. **更新主配置**: 在主配置中添加新模块的说明和关联

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-02-12
**版本**: v1.0.0

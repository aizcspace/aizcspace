---
name: 项目上下文与决策
description: 项目背景、约束条件和关键决策记录
type: project
---

# 项目上下文

## 项目背景

### 为什么要做 GAAS Platform?
**Why**: 解决 AI 服务获取成本高、去中心化程度低的问题
**How to apply**:
- 通过矿工中心降低 AI TOKEN 成本
- 建立去中心化的 AI 服务市场
- 实现 AI 代理自动交易

### 目标用户
- **AI 开发者**: 需要低成本 AI API
- **矿工**: 有算力资源想变现
- **投资者**: 想参与 AI 金融市场
- **企业**: 需要 AI 工作流自动化

## 技术约束

### 必须支持
- **多链**: Aptos (主链)、Ethereum、Telegram
- **多钱包**: Petra、Martian、Pontem 等
- **多模型**: OpenAI、Claude、Gemini、本地模型
- **多语言**: 12 种语言国际化

### 性能约束
- **并发**: 支持高并发 API 调用
- **延迟**: API P95 < 200ms
- **可用性**: 99.9% 可用性目标
- **扩展性**: 支持水平扩展

## 关键决策记录

### 2026-03-25: Phase 1 MVP 技术选型
**决策**: 使用 Keycloak + JWT 实现统一认证
**Why**:
- 支持多域认证
- 成熟的 OAuth2/OIDC 实现
- 易于集成钱包登录

### 2026-03-24: AI Gateway 选型
**决策**: 集成 Bifrost 替代 LiteLLM
**Why**:
- 50x 性能提升
- 语义缓存支持
- MCP 网关能力

### 2026-03-23: 架构重构
**决策**: 采用 DDD + Clean Architecture
**Why**:
- 业务逻辑清晰分离
- 便于单元测试
- 支持团队协作

### 2026-03-22: 前端状态管理
**决策**: TanStack Query + Zustand 混合方案
**Why**:
- TanStack Query 处理服务端状态
- Zustand 处理客户端状态
- 减少样板代码

## 当前挑战

### 技术挑战
1. **Bifrost 集成**: 本地模型网络访问问题
2. **前端 API**: 593 个 TS/TSX 文件需要梳理
3. **钱包兼容性**: 多钱包适配复杂度

### 业务挑战
1. **矿工激励**: 设计合理的收益分配机制
2. **代币经济**: AIZC/AIT 双代币模型实现
3. **合规性**: 去中心化金融的合规问题

## 里程碑计划

### Phase 1 (已完成) 2026-03-25
- ✅ 统一认证系统
- ✅ API Gateway 集成
- ✅ AI 模型市场

### Phase 2 (进行中) 预计 2026-04-08
- 🔄 Projects API
- 🔄 Workflow API
- 🔄 Knowledge API
- ⏳ 前后端集成

### Phase 3 (计划中) 预计 2026-04-22
- ⏳ 矿工中心
- ⏳ 知识库 RAG
- ⏳ 钱包支付

### Phase 4 (规划中) 预计 2026-05
- ⏳ 金融工作台
- ⏳ DEX 交易
- ⏳ 联邦学习广告

## 依赖关系

### 外部依赖
- **Keycloak**: 认证服务 (端口 7082)
- **Bifrost**: AI Gateway (端口 8080)
- **DeerFlow**: Agent 平台 (端口 2026)
- **PostgreSQL**: 主数据库
- **Redis**: 缓存
- **NATS**: 消息队列

### 内部依赖
```
auth → api-gateway → service-layer → repository → database
  ↓
frontend → api-client → backend-api
```

## 风险评估

### 高风险
- **认证系统延迟**: 影响所有后续开发
- **Bifrost 集成问题**: 本地模型网络访问

### 中风险
- **前端 API 复杂度**: 593 个文件需要梳理
- **钱包集成兼容性**: 多钱包适配

### 低风险
- **Workflow 引擎**: 已完成测试
- **Marketplace**: 已完成测试

## 成功指标

### 技术指标
- 测试覆盖率 > 80%
- API P95 < 200ms
- 前端 LCP < 2.5s

### 业务指标
- 日活跃用户 (DAU)
- API 调用量
- 矿工注册数
- 交易量

---

**最后更新**: 2026-03-26
**下次审查**: 2026-04-01

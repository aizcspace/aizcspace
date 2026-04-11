# 前后端 API 集成文档

> 版本: v1.0 | 更新: 2026-03-31 | 状态: 🔄 进行中

## 概览

| 项目 | 数量 | 状态 |
|------|------|------|
| 前端 API 服务文件 | 55 个 | ✅ |
| 前端 API 导出 | 60 个 | ✅ |
| 前端 API 调用 | 483 处 | ✅ |
| 后端 Handler 文件 | 47 个 | ✅ |
| 后端路由定义 | 1254 处 | ✅ |

## 模块对照表

### 核心模块

| 前端模块 | 后端模块 | 状态 | 说明 |
|----------|----------|------|------|
| `services/auth.ts` | `internal/auth` | ✅ | 认证模块 |
| `services/user.ts` | `internal/user` | ✅ | 用户模块 |
| `services/wallet.ts` | `internal/wallet` | ✅ | 钱包模块 |
| `services/billing.ts` | `internal/billing` | ✅ | 计费模块 |

### 工作台模块

| 前端模块 | 后端模块 | 状态 | 说明 |
|----------|----------|------|------|
| `services/financial.ts` | `internal/financial` | ✅ | 金融工作台 |
| `features/console/video` | `internal/video` | ✅ | 视频工作台 |
| `features/console/ecommerce` | `internal/ecommerce` | ✅ | 电商工作台 |
| `features/console/dev-workbench` | `internal/workspace` | ⚠️ | 开发工作台 |

### 市场模块

| 前端模块 | 后端模块 | 状态 | 说明 |
|----------|----------|------|------|
| `services/ai-models.ts` | `internal/modelmarket` | ⚠️ | AI 模型市场 |
| `services/api-market.ts` | `internal/marketplace` | ⚠️ | API 市场 |
| `services/skill-market.ts` | `internal/agent` | ⚠️ | 技能市场 |
| `services/talent-market.ts` | `internal/talent` | ✅ | 人才市场 |
| `services/mcp-market.ts` | `internal/mcp` | ❓ | MCP 市场 |
| `services/agent-market.ts` | `internal/agent_marketplace` | ✅ | Agent 市场 |

### 区块链模块

| 前端模块 | 后端模块 | 状态 | 说明 |
|----------|----------|------|------|
| `services/dex.ts` | `internal/dex` | ✅ | DEX 交易 |
| `services/launchpad.ts` | `internal/launchpad` | ✅ | Launchpad |
| `services/token-economy.ts` | `internal/token` | ✅ | 代币经济 |
| `services/investment.ts` | `internal/investment` | ✅ | 投资管理 |
| `services/miner.ts` | `internal/miner` | ✅ | 矿工中心 |

### 系统模块

| 前端模块 | 后端模块 | 状态 | 说明 |
|----------|----------|------|------|
| `services/workflows.ts` | `internal/workflow` | ✅ | 工作流 |
| `services/knowledge.ts` | `internal/knowledge` | ✅ | 知识库 |
| `services/rag.ts` | `internal/rag` | ✅ | RAG |
| `services/flowengine.ts` | `internal/flowengine` | ✅ | 流程引擎 |

## API 端点检查清单

### 金融工作台 (financial)

| API | 前端 | 后端 | 状态 |
|-----|------|------|------|
| `GET /v2/financial/strategies` | ✅ | ✅ | 策略列表 |
| `POST /v2/financial/strategies` | ✅ | ✅ | 创建策略 |
| `GET /v2/financial/strategies/:id` | ✅ | ✅ | 策略详情 |
| `PUT /v2/financial/strategies/:id` | ✅ | ✅ | 更新策略 |
| `DELETE /v2/financial/strategies/:id` | ✅ | ✅ | 删除策略 |
| `GET /v2/financial/backtests` | ✅ | ✅ | 回测列表 |
| `POST /v2/financial/backtests` | ✅ | ✅ | 创建回测 |
| `GET /v2/financial/agents` | ✅ | ✅ | 代理列表 |
| `POST /v2/financial/agents` | ✅ | ✅ | 创建代理 |
| `POST /v2/financial/agents/:id/start` | ✅ | ✅ | 启动代理 |
| `POST /v2/financial/agents/:id/stop` | ✅ | ✅ | 停止代理 |

### 视频工作台 (video)

| API | 前端 | 后端 | 状态 |
|-----|------|------|------|
| `GET /video/projects` | ✅ | ✅ | 项目列表 |
| `POST /video/projects` | ✅ | ✅ | 创建项目 |
| `GET /video/upload/tasks` | ✅ | ❓ | 上传任务 |
| `POST /video/transcode` | ✅ | ❓ | 转码任务 |
| `POST /ai/video/text-to-video` | ✅ | ❓ | 文生视频 |
| `POST /ai/video/image-to-video` | ✅ | ❓ | 图生视频 |

### 电商工作台 (ecommerce)

| API | 前端 | 后端 | 状态 |
|-----|------|------|------|
| `GET /ecommerce/products` | ✅ | ✅ | 商品列表 |
| `POST /ecommerce/products` | ✅ | ✅ | 创建商品 |
| `GET /ecommerce/orders` | ✅ | ✅ | 订单列表 |
| `GET /ecommerce/analytics` | ✅ | ✅ | 数据分析 |

## 待完善 API

### 高优先级

1. **AI 模型市场**
   - 前端: `services/ai-models.ts` 使用 Bifrost
   - 后端: `internal/modelmarket` 需要确认对接方式

2. **视频处理**
   - 上传/转码/AI生成 API 需要后端确认

3. **MCP 市场**
   - 需要确认后端模块位置

### 中优先级

4. **开发工作台**
   - 前端与后端 `internal/workspace` 对接确认

5. **技能市场**
   - 与 `internal/agent` 的关系确认

## 建议

1. **统一 API 前缀**
   - 建议使用 `/api/v2/` 作为统一前缀
   - 当前部分使用 `/v2/`, 部分使用 `/api/`

2. **错误处理标准化**
   - 统一错误码格式
   - 统一错误消息语言（中英文）

3. **文档生成**
   - 使用 Swagger/OpenAPI 生成文档
   - 前后端共享类型定义

**最后更新**: 2026-03-31

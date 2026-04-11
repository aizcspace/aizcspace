# GAAS Platform 项目记忆

> 项目级长期记忆，用于保持开发上下文和关键决策

---

## 记忆索引

- [项目概览与架构](MEMORY.md) - 核心项目信息
- [用户档案](user_profile.md) - 角色、偏好、目标
- [开发规范](feedback_rules.md) - 代码规范、协作风格
- [项目上下文](project_context.md) - 背景、决策、里程碑
- [参考项目索引](references.md) - 33个参考项目代码搜索

---

## 快速导航

| 主题 | 文件 | 说明 |
|------|------|------|
| **API 端点** | [MEMORY.md](MEMORY.md) | 认证、项目、工作流 API |
| **模块依赖** | [MEMORY.md](MEMORY.md) | 前后端模块关系 |
| **开发规范** | [feedback_rules.md](feedback_rules.md) | Git、命名、架构规范 |
| **里程碑** | [project_context.md](project_context.md) | Phase 计划和时间线 |
| **技术选型** | [project_context.md](project_context.md) | 决策记录和原因 |
| **Agent 角色** | [MEMORY.md](MEMORY.md) | 快捷键和职责 |
| **参考项目** | [MEMORY.md#参考项目索引](#参考项目索引) | 33个参考项目代码搜索 |

---

## 项目概览

| 属性 | 值 |
|------|-----|
| **项目名称** | GAAS Platform (General AI Application Service) |
| **项目定位** | 去中心化 AI 生态平台 |
| **当前阶段** | Phase 2 API 实现 |
| **代码规模** | 179 Go文件 + 593 TS/TSX文件 + 7 Move合约 |
| **技术栈** | Go + React 19 + TypeScript + Move |

---

## 三大核心愿景

### 1. AI TOKEN 套利平台
用户通过矿工中心以市场最低价获取 AI TOKEN，矿工获得收入 + 平台抽成

### 2. 多工作台生态闭环
```
边缘ARM设备 → OpenClaw → 联邦学习 → 云平台 → 精准广告 → 用户收益
      ↓                                              ↓
   开发工作台 ← 金融工作台 ← 视频/电商/营销工作台 ← 广告收益
```

### 3. 去中心化 AI 金融
AI代理 7×24小时自动交易，用户无需盯盘

---

## 架构决策记录

### 2026-03-25 Phase 1 MVP 完成
- ✅ Keycloak 认证系统部署 (端口7082)
- ✅ JWT 中间件实现
- ✅ Bifrost AI Gateway 集成
- ✅ TanStack Query 前端 API 客户端
- ✅ AI 模型市场端到端
- ✅ Aptos 钱包连接

### 2026-03-24 代码索引优化
- ✅ 89万+符号索引完成
- ✅ 多模型路由配置 (13个模型)
- ✅ 25个插件启用
- ✅ 18个 Agent 角色配置

### 2026-03-23 架构重构
- ✅ DDD 分层架构 (Domain/Repository/Service/API)
- ✅ 41个后端模块划分
- ✅ 49个前端控制台子功能

---

## 模块依赖关系

### 后端模块依赖
```
auth (认证)
  ↓
api-gateway (Bifrost集成)
  ↓
service-layer
  ├── marketplace (统一市场)
  ├── workflow (工作流引擎)
  ├── miner (矿工中心)
  ├── billing (计费系统)
  └── token (代币经济)
```

### 前端模块依赖
```
App.tsx
  ↓
providers/
  ├── QueryProvider (TanStack Query)
  ├── WalletProvider (Aptos)
  └── AuthProvider (Keycloak)
  ↓
features/
  ├── console/ (33个子功能)
  ├── marketplace/
  ├── workflows/
  └── wallet/
```

---

## API 端点速查

### 认证 API
```
POST   /api/v1/auth/login              # 邮箱登录
POST   /api/v1/auth/register          # 用户注册
POST   /api/v1/auth/refresh           # 刷新 Token
POST   /api/v1/auth/logout            # 登出
GET    /api/v1/auth/me                # 当前用户信息
POST   /api/v1/auth/wallet/login     # 钱包登录
```

### 项目 API (Phase 2 开发中)
```
GET    /api/v1/projects                # 项目列表
POST   /api/v1/projects                # 创建项目
GET    /api/v1/projects/:id            # 项目详情
PUT    /api/v1/projects/:id            # 更新项目
DELETE /api/v1/projects/:id            # 删除项目
```

### 工作流 API
```
GET    /api/v1/workflows               # 工作流列表
POST   /api/v1/workflows               # 创建工作流
GET    /api/v1/workflows/:id           # 工作流详情
PUT    /api/v1/workflows/:id           # 更新工作流
DELETE /api/v1/workflows/:id           # 删除工作流
POST   /api/v1/workflows/:id/run       # 执行工作流
```

---

## 开发规范

### Git 提交规范
```
feat(scope): 描述新功能
fix(scope): 描述Bug修复
docs(scope): 文档更新
refactor(scope): 重构代码
perf(scope): 性能优化
test(scope): 测试相关
```

**Scope 选项**: `backend`, `frontend`, `contracts`, `sdk`, `edge-host`, `aizc`, `miner`, `dex`, `talent`, `forum`, `vphone`

### 文件大小限制
- 组件文件: < 300 行
- 工具函数: < 50 行
- 复杂逻辑拆分为多个小函数

### 命名规范
- **组件**: PascalCase (e.g., `UserProfile.tsx`)
- **Hooks**: camelCase with `use` prefix (e.g., `useAuth.ts`)
- **工具函数**: camelCase (e.g., `formatDate.ts`)
- **类型/接口**: PascalCase (e.g., `User`, `ApiResponse`)
- **常量**: UPPER_SNAKE_CASE (e.g., `API_BASE_URL`)

---

## 常见问题解决方案

### 1. 依赖安装失败
```bash
npm cache clean --force
rm -rf node_modules package-lock.json
npm install
```

### 2. 端口占用
```bash
lsof -i :3003
kill -9 <PID>
```

### 3. TypeScript 错误
```bash
npm run type-check
```

### 4. 代码索引更新
```bash
make index-update
```

---

## 关键文件位置

| 类型 | 路径 | 说明 |
|------|------|------|
| **后端入口** | `backend/cmd/server/main.go` | 主服务器 |
| **前端入口** | `frontend/src/App.tsx` | React应用 |
| **合约入口** | `contracts/sources/` | Move合约 |
| **API文档** | `docs/plans/` | Phase计划 |
| **配置** | `.claude/CLAUDE.md` | 项目配置 |
| **代码索引** | `.claude/index/tags` | ctags索引 |

---

## 参考项目索引

### 核心参考项目 (直接集成)

| 项目 | 语言 | 用途 | 搜索命令 |
|------|------|------|----------|
| **bifrost** | Go | AI Gateway | `make ref-search SYMBOL=<name> REF=bifrost` |
| **deer-flow** | Python | AI Agent平台 | `make ref-search SYMBOL=<name> REF=deer-flow` |

### 架构参考项目

| 项目 | 语言 | 用途 | 搜索命令 |
|------|------|------|----------|
| **hatchet** | Go | 工作流引擎 | `make ref-search SYMBOL=<name> REF=hatchet` |
| **n8n** | TypeScript | 工作流自动化 | `make ref-search SYMBOL=<name> REF=n8n` |
| **vertex** | Go/Rust | DEX协议 | `make ref-search SYMBOL=<name> REF=vertex` |
| **r2r** | Python | RAG引擎 | `make ref-search SYMBOL=<name> REF=r2r` |
| **dify** | Python | LLM应用平台 | `make ref-search SYMBOL=<name> REF=dify` |
| **harvester** | Go | K8S虚拟化 | `make ref-search SYMBOL=<name> REF=harvester` |

### 常用搜索示例

```bash
# 搜索 Bifrost 的 CreateChatCompletion 实现
make ref-search SYMBOL=CreateChatCompletion REF=bifrost

# 搜索 Hatchet 的 Workflow 定义
make ref-search SYMBOL=Workflow REF=hatchet

# 搜索 Vertex 的 OrderBook
make ref-search SYMBOL=OrderBook REF=vertex

# 搜索所有参考项目中的 Dispatch 函数
make ref-search SYMBOL=Dispatch

# 列出所有参考项目
make ref-list

# 显示参考项目统计
make ref-stats

# 更新参考项目索引
make ref-update
```

### 参考项目完整列表

运行 `make ref-list` 查看所有 33 个参考项目及其用途。

---

## 开源组件集成

| 组件 | 用途 | 部署方式 | 集成状态 |
|------|------|----------|----------|
| **Bifrost** | AI Gateway | 独立服务 (端口8080) | ✅ 已集成 |
| **DeerFlow** | AI Agent平台 | 独立服务 (端口2026) | ⏳ 待集成 |
| **Hatchet** | 工作流引擎 | 架构参考 | 📖 参考 |
| **R2R** | RAG引擎 | 架构参考 | 📖 参考 |
| **Vertex** | DEX协议 | 架构参考 | 📖 参考 |

---

## 性能基准

| 指标 | 目标 | 当前状态 |
|------|------|----------|
| API响应 P95 | < 200ms | ✅ 达标 |
| API响应 P99 | < 500ms | ✅ 达标 |
| 前端 LCP | < 2.5s | 🟡 优化中 |
| 前端 TTI | < 5s | 🟡 优化中 |
| 代码索引 | < 100ms | ✅ 20,457符号 |
| 测试覆盖率 | > 80% | ✅ Marketplace 81.5%, Workflow 78.5% |

---

## 待办事项 (记忆上下文)

### Phase 2 当前任务
- [ ] Projects API 完整实现
- [ ] Workflow API 完善
- [ ] Knowledge API 实现
- [ ] 前端与 API 集成
- [ ] 工作流编排前端连接

### P1 优先级
- [ ] 知识库 RAG 实现
- [ ] 矿工中心功能完善
- [ ] 钱包支付集成

### P2 优先级
- [ ] 金融工作台
- [ ] DEX 交易
- [ ] 联邦学习广告

---

## Agent 角色速查

| 快捷键 | Agent | 用途 |
|--------|-------|------|
| `/be` | gaas-backend | 后端开发 |
| `/fe` | gaas-frontend | 前端开发 |
| `/sc` | gaas-contracts | 合约开发 |
| `/sec` | gaas-security | 安全审计 |
| `/perf` | gaas-performance | 性能优化 |
| `/research` | gaas-research | 技术研究 |

---

## 相关记忆链接

- **全局记忆**: `~/.claude/memory/MEMORY.md`
- **用户档案**: [user_profile.md](user_profile.md)
- **开发规范**: [feedback_rules.md](feedback_rules.md)
- **项目上下文**: [project_context.md](project_context.md)
- **参考项目**: [references.md](references.md)
- **会话记忆**: 自动保存在会话中
- **任务记忆**: `/home/anzhe/.claude/projects/-home-anzhe-gaas-platform/`

---

**最后更新**: 2026-03-26
**维护者**: Claude Code
**版本**: v1.0

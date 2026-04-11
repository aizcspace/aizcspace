# GAAS Platform Claude Code 配置

本目录包含 GAAS Platform 的共享 Claude Code 配置，用于多 Agent 协作开发。

## 🚀 快速开始

```bash
# 使用专业 Agent 进行开发
@gaas-backend      # 后端开发专家 (Go + 微服务)
@gaas-frontend     # 前端开发专家 (React 19 + Web3)
@gaas-contracts    # 合约开发专家 (Move + Aptos)

# 调用技能
/skill go-api-design     # Go API 设计最佳实践
/skill react-patterns    # React 设计模式
/skill move-contracts    # Move 合约开发
/skill console-dev       # Console 控制台开发
```

---

## 🤖 Agent 系统

### 可用 Agent

| Agent | 描述 | 模型 | 工作目录 | 用途 |
|-------|------|------|----------|------|
| **@gaas-backend** | 后端开发专家 | deepseek-v3.2 | `backend/` | Go + 微服务 + 区块链集成 |
| **@gaas-frontend** | 前端开发专家 | glm-4.7 | `frontend/src/` | React 19 + Web3 + Console |
| **@gaas-contracts** | 合约开发专家 | devstral-2 | `contracts/` | Move + Aptos |
| **@gaas-backend-core** | 后端核心专家 | deepseek-v3.2 | `backend/internal/core/` | API网关、认证、配置 |
| **@gaas-backend-ai** | AI基础设施专家 | kimi-k2.5 | `backend/internal/ai/` | AIZC、RAG、模型市场 |
| **@gaas-backend-market** | 市场服务专家 | deepseek-v3.2 | `backend/internal/market/` | 矿工中心、人才市场 |
| **@gaas-backend-infra** | 基础设施专家 | deepseek-v3.2 | `backend/internal/infra/` | 计费、代币、存储 |

### 使用方式

```bash
# 直接调用 Agent
@gaas-backend "帮我设计用户认证 API"

# 在对话中使用
请使用 gaas-frontend 的风格实现这个功能

# Agent 协作模式
@gaas-backend "设计 API 接口" && @gaas-frontend "实现对应前端页面"
```

---

## 🎯 技能系统

### 技能分类

| 技能 | 路径 | 描述 |
|------|------|------|
| **go-api-design** | `skills/backend/go-api-design/` | Go API 设计最佳实践 |
| **react-patterns** | `skills/frontend/react-patterns/` | React 设计模式 |
| **move-contracts** | `skills/blockchain/move-contracts/` | Move 合约开发 |
| **console-dev** | `skills/frontend/console-dev/` | Console 控制台开发 |

### 调用技能

```bash
# 调用技能
/skill go-api-design

# 带参数调用
/skill go-api-design "设计用户模块 API"
```

---

## 📋 规则系统

### 代码规范

| 规则文件 | 描述 |
|----------|------|
| `.claude/rules/go.md` | Go 代码规范 |
| `.claude/rules/typescript.md` | TypeScript 代码规范 |
| `.claude/rules/move.md` | Move 合约规范 |

### 自动应用

- **`.go` 文件** → 自动应用 Go 规范
- **`.ts/.tsx` 文件** → 自动应用 TypeScript 规范
- **`.move` 文件** → 自动应用 Move 规范

---

## 🛠️ 开发工作流

### 标准流程

1. **设计阶段**
   ```bash
   @gaas-backend "帮我设计 XXX 模块的 API"
   /skill go-api-design
   ```

2. **实现阶段**
   ```bash
   @gaas-frontend "实现 XXX 页面"
   /skill react-patterns
   ```

3. **审查阶段**
   ```bash
   请按照代码规范审查这段代码
   ```

4. **测试阶段**
   ```bash
   为这个功能编写单元测试
   /skill testing-patterns
   ```

---

## 📁 目录结构

```
.claude/
├── agents/              # Agent 定义
│   ├── gaas-backend.md
│   ├── gaas-frontend.md
│   └── gaas-contracts.md
├── skills/              # 技能库
│   ├── backend/
│   ├── frontend/
│   └── blockchain/
├── rules/               # 规则定义
│   ├── go.md
│   ├── typescript.md
│   └── move.md
└── README.md            # 本文件
```

---

## 🔧 技术栈

### 前端
- **框架**: React 19.1.1 + TypeScript 5.8.3
- **构建**: Vite 7.1.2
- **状态**: Zustand 5.0.3 + TanStack Query 5.74.0
- **UI**: shadcn/ui + Tailwind CSS 3.4.17
- **Web3**: Wagmi 2.17 + Viem 2.37

### 后端
- **语言**: Go 1.24
- **框架**: Gin 1.11
- **数据库**: PostgreSQL 15 + Redis 7
- **消息队列**: NATS 1.49

### 区块链
- **主链**: Aptos
- **语言**: Move
- **SDK**: @aptos-labs/ts-sdk 1.22

---

## 📝 注意事项

1. **模型路由**: 系统会根据文件类型自动选择模型
   - `.go`, `.proto` → DeepSeek V3.2
   - `.tsx`, `.ts` → GLM-4.7
   - `.move` → Devstral-2

2. **上下文长度**: 大文件(>1000行)会自动路由到 Qwen 3.5-122B

3. **默认模型**: Devstral-2 (专业编程模型)

---

## 📚 相关文档

- [项目架构](../CLAUDE.md) - 顶层架构设计
- [参考项目分析](../references/CLAUDE.md) - 开源项目参考
- [Go 代码规范](rules/go.md) - Go 开发规范
- [TypeScript 代码规范](rules/typescript.md) - 前端开发规范
- [Move 代码规范](rules/move.md) - 合约开发规范

---

**最后更新**: 2026-04-07
**版本**: v2.0.0
**维护者**: GAAS Platform Team

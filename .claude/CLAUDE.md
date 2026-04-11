# GAAS Platform - Claude Code 配置

## 🚀 快速开始

```bash
# 使用专业 Agent
@gaas-backend   # 后端开发专家
@gaas-frontend  # 前端开发专家
@gaas-contracts # 合约开发专家
@gaas-devops    # DevOps专家（镜像构建、K8S部署）
@gaas-testing   # 测试专家（MCP浏览器自动化测试）

# 调用技能
/skill go-api-design        # Go API 设计
/skill react-patterns       # React 模式
/skill console-dev          # Console 开发
/skill docker-build-push    # 容器镜像构建和推送工作流
/skill mcp-browser-testing  # MCP浏览器自动化测试
```

---

## 📁 目录结构

```
.claude/
├── agents/              # Agent 定义
│   ├── gaas-backend.md  # 后端专家
│   ├── gaas-frontend.md # 前端专家
│   ├── gaas-contracts.md # 合约专家
│   ├── gaas-devops.md   # DevOps专家 ⭐ 新增
│   └── gaas-testing.md  # 测试专家 ⭐ 新增
├── skills/              # 技能库
│   ├── common/          # 通用技能
│   ├── frontend/        # 前端技能
│   ├── backend/         # 后端技能
│   ├── blockchain/      # 区块链技能
│   ├── devops/          # DevOps技能 ⭐ 新增
│   └── testing/         # 测试技能 ⭐ 新增
├── rules/               # 规则定义
│   ├── go.md           # Go 代码规范
│   ├── typescript.md   # TypeScript 规范
│   └── move.md         # Move 合约规范
├── commands/            # 快捷命令
└── contexts/            # 上下文模板
```

---

## 🤖 Agent 系统

### 可用 Agent

| Agent | 描述 | 模型 | 用途 |
|-------|------|------|------|
| **后端 Agents** ||||
| `@gaas-backend` | 后端开发专家(通用) | deepseek-v3.2 | Go + 微服务 + 区块链 |
| `@gaas-backend-core` | 后端核心专家 | deepseek-v3.2 | API网关、认证、配置、领域模型 |
| `@gaas-backend-ai` | AI后端专家 | kimi-k2.5 | AIZC、RAG、强化学习、Agent编排 |
| `@gaas-backend-market` | 市场服务专家 | deepseek-v3.2 | 矿工中心、人才市场、技能市场、投资 |
| `@gaas-backend-infra` | 基础设施专家 | deepseek-v3.2 | 计费系统、代币经济、存储服务、协议 |
| `@gaas-backend-special` | 特殊服务专家 | kimi-k2.5 | DEX、Harvester虚拟化、虚拟手机 |
| **前端 Agents** ||||
| `@gaas-frontend` | 前端开发专家(通用) | glm-4.7 | React 19 + Web3 + Console |
| `@gaas-frontend-core` | 前端核心专家 | glm-4.7 | 基础组件、工具函数、状态管理、路由 |
| `@gaas-frontend-console` | 控制台专家 | glm-4.7 | 33个控制台子功能开发与实现 |
| `@gaas-frontend-market` | 前端市场专家 | glm-4.7 | 矿工中心、DEX交易、钱包集成 |
| **合约与安全** ||||
| `@gaas-contracts` | 合约开发专家 | devstral-2 | Move + Aptos智能合约 |
| `@gaas-security` | 安全审计专家 | devstral-2 | 智能合约审计、安全漏洞检测 |
| **专项 Agents** ||||
| `@gaas-devops` | DevOps专家 | kimi-k2.5 | Docker + K8S + CI/CD |
| `@gaas-testing` | 测试专家 | kimi-k2.5 | MCP浏览器自动化测试、功能验证 |

### 工作流技能

#### 1. 容器镜像构建和推送 (`docker-build-push`)

**使用场景:**
- 本地 Go 静态构建
- 打包 Docker 镜像
- 推送到 `registry.aizcspace.com/gaas`
- 更新 K8S 镜像地址

**调用方式:**
```bash
# 完整部署流程
@gaas-devops 构建并推送镜像到 registry.aizcspace.com/gaas

# 分步执行
@gaas-devops 本地Go静态构建
@gaas-devops 构建Docker镜像
@gaas-devops 推送镜像到仓库
@gaas-devops 更新K8S镜像地址
@gaas-devops 验证部署状态

# 一键部署
/skill docker-build-push
```

**关键配置:**
```bash
# 镜像仓库
REGISTRY=registry.aizcspace.com
REPO=gaas
IMAGE_NAME=gaas-backend

# K8S配置
NAMESPACE=gaas
DEPLOYMENT=gaas-backend
```

#### 2. MCP浏览器自动化测试 (`mcp-browser-testing`)

**使用场景:**
- 自动登录后台 (`huhuimike1985@gmail.com`)
- 检查所有控制台页面 (33个页面)
- 验证功能完整性
- 生成测试报告和截图

**调用方式:**
```bash
# 完整测试
@gaas-testing 测试所有控制台页面功能

# 特定模块测试
@gaas-testing 测试市场模块 (ai-model-market, api-market, skill-market)
@gaas-testing 测试工作台模块 (dev-workbench, video-workbench, quant-workbench)
@gaas-testing 测试区块链模块 (wallet, miner, billing)

# 使用技能
/skill mcp-browser-testing
```

**测试覆盖范围:**
- ✅ 市场类: AI模型市场、API市场、技能市场、人才市场、MCP市场
- ✅ 工作台类: 开发、视频、量化工作台、AIZC工作空间
- ✅ 区块链类: 钱包、跨链桥、代币经济、投资、矿工中心
- ✅ 系统管理: 计费、监控、组织管理、个人设置、API密钥
- ✅ 核心功能: 工作流、知识库、集成、项目、工作空间

**MCP服务器配置:**
```json
{
  "mcpServers": {
    "gaas-testing": {
      "command": "node",
      "args": ["mcp-server/gaas-testing/index.js"],
      "env": {
        "GAAS_BASE_URL": "https://console.aizcspace.com",
        "TEST_USER_EMAIL": "huhuimike1985@gmail.com",
        "TEST_USER_PASSWORD": "49483041aA!a"
      }
    }
  }
}
```

### 使用方式

```bash
# 直接调用
@gaas-backend 帮我设计用户认证 API
@gaas-devops 帮我构建并推送镜像

# 在对话中使用
请使用 gaas-frontend 的风格实现这个功能
```

---

## 🎯 技能系统

### 技能分类

**通用技能 (common/)**
- `coding-standards` - 代码规范
- `testing-patterns` - 测试模式
- `security-guidelines` - 安全指南

**前端技能 (frontend/)**
- `react-patterns` - React 设计模式
- `console-development` - Console 开发规范
- `web3-integration` - Web3 集成指南
- `ui-components` - UI 组件最佳实践

**后端技能 (backend/)**
- `go-api-design` - Go API 设计
- `database-patterns` - 数据库访问模式
- `microservices` - 微服务架构
- `blockchain-integration` - 区块链集成

**区块链技能 (blockchain/)**
- `move-basics` - Move 语言基础
- `dex-development` - DEX 合约开发
- `token-economics` - 代币经济学设计

**基础设施技能 (infra/)** ⭐ 新增
- `infrastructure-integration` - 基础设施对接集成
  - Harvester虚拟化管理 (192.168.15.99)
  - vPhone虚拟手机服务 (192.168.15.136)
  - 电商自动化对接
  - 用户后端部署页集成

**DevOps 技能 (devops/)** ⭐ 新增
- `docker-build-push` - 容器镜像构建和推送工作流
  - 本地Go静态构建
  - 推送到 `registry.aizcspace.com/gaas`
  - 自动更新K8S镜像

**测试技能 (testing/)**
- `mcp-browser-testing` - MCP浏览器自动化测试 (用户后台)
  - 自动登录 (huhuimike1985@gmail.com)
  - 检查33个控制台页面
  - 功能完整性验证
  - 生成测试报告
- `mcp-admin-testing` - 管理员后台测试 ⭐ 新增
  - 管理员登录 (admin@aizcspace.com)
  - 开发模式检查前端代码
  - 23个管理后台页面测试
  - DOM/样式/控制台错误分析
  - 响应式布局测试

### 技能格式

技能文件使用 Markdown + YAML Frontmatter：

```markdown
---
name: skill-name
description: 技能描述
trigger:
  - "关键词1"
  - "关键词2"
---

# 技能标题

## 何时使用
描述使用场景...

## 核心规范
详细规范内容...

## 示例
代码示例...
```

---

## 📋 规则系统

### 规则类型

1. **代码风格规则** - 命名、格式、结构
2. **架构规则** - 模块组织、依赖关系
3. **安全规则** - 安全最佳实践
4. **性能规则** - 性能优化指南

### 规则文件位置

- `.claude/rules/go.md` - Go 代码规范
- `.claude/rules/typescript.md` - TypeScript 规范
- `.claude/rules/move.md` - Move 合约规范

---

## 🛠️ 开发工作流

### 标准流程

1. **设计阶段**
   ```bash
   @gaas-backend 帮我设计 XXX 模块的 API
   /skill go-api-design
   ```

2. **实现阶段**
   ```bash
   @gaas-frontend 实现 XXX 页面
   /skill react-patterns
   ```

3. **DevOps 阶段** ⭐ 新增
   ```bash
   @gaas-devops 构建并推送镜像到 registry.aizcspace.com/gaas
   /skill docker-build-push
   
   @gaas-devops 更新 K8S 镜像
   kubectl set image deployment/gaas-backend gaas-backend=registry.aizcspace.com/gaas/gaas-backend:latest
   ```

4. **测试阶段** ⭐ 新增
   ```bash
   @gaas-testing 测试控制台所有页面
   /skill mcp-browser-testing
   
   # 测试特定功能
   @gaas-testing 测试矿工中心功能
   @gaas-testing 测试工作流创建
   ```

5. **审查阶段**
   ```bash
   请按照代码规范审查这段代码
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

## 📚 相关文档

### Agent 定义
- `.claude/agents/gaas-backend.md` - 后端开发专家(通用)
- `.claude/agents/gaas-backend-core.md` - 后端核心专家
- `.claude/agents/gaas-backend-ai.md` - AI后端专家
- `.claude/agents/gaas-backend-market.md` - 市场服务专家
- `.claude/agents/gaas-backend-infra.md` - 基础设施专家 ⭐ 含Harvester/vPhone配置
- `.claude/agents/gaas-backend-special.md` - 特殊服务专家
- `.claude/agents/gaas-frontend.md` - 前端开发专家(通用)
- `.claude/agents/gaas-frontend-core.md` - 前端核心专家
- `.claude/agents/gaas-frontend-console.md` - 控制台专家
- `.claude/agents/gaas-frontend-market.md` - 前端市场专家
- `.claude/agents/gaas-contracts.md` - 合约开发专家
- `.claude/agents/gaas-security.md` - 安全审计专家
- `.claude/agents/gaas-devops.md` - DevOps专家
- `.claude/agents/gaas-testing.md` - 测试专家 ⭐ 新增

### 技能文档
- `.claude/skills/backend/go-api-design.md` - Go API 设计
- `.claude/skills/frontend/react-patterns.md` - React 模式
- `.claude/skills/devops/docker-build-push.md` - 镜像构建和推送
- `.claude/skills/testing/mcp-browser-testing.md` - MCP浏览器测试(用户)
- `.claude/skills/testing/mcp-admin-testing.md` - MCP浏览器测试(管理员)
- `.claude/skills/infra/infrastructure-integration.md` - 基础设施对接 ⭐ 新增

### MCP 服务器
- `mcp-server/gaas-testing/index.js` - GAAS 测试 MCP 服务器 ⭐ 新增
- `mcp-server/gaas-testing/admin-index.js` - 管理员后台测试 MCP 服务器 ⭐ 新增

### 项目文档
- [项目架构](../CLAUDE.md) - 顶层架构设计
- [参考项目分析](../references/CLAUDE.md) - 开源项目参考
- [优化报告](../docs/GAAS_OPTIMIZATION_REPORT.md) - 优化建议

---

**最后更新**: 2026-04-07
**版本**: v2.4.0
**维护者**: GAAS Platform Team

### 更新日志

#### v2.4.0 (2026-04-07)
- ⭐ 新增基础设施对接技能 (`infrastructure-integration`)
- ⭐ 配置Harvester服务器 (192.168.15.99) 对接信息
- ⭐ 配置vPhone虚拟手机 (192.168.15.136) 对接信息
- ⭐ 更新gaas-backend-infra Agent含基础设施配置
- ⭐ 支持电商功能对接vPhone
- ⭐ 支持用户部署页对接Harvester

#### v2.3.0 (2026-04-07)
- ⭐ 新增管理员后台测试技能 (`mcp-admin-testing`)
- ⭐ 新增管理员后台 MCP 服务器 (`admin-index.js`)
- ⭐ 支持使用开发模式检查前端代码
- ⭐ 支持 admin@aizcspace.com 账号登录测试

#### v2.2.0 (2026-04-07)
- ⭐ 新增 gaas-testing.md Agent定义文件
- ⭐ 更新Agent表格，包含所有14个细分Agents
- ⭐ 更新Agent定义列表，添加后端/前端细分专家

#### v2.1.0 (2026-04-07)
- ⭐ 新增 DevOps Agent (`@gaas-devops`)
- ⭐ 新增测试 Agent (`@gaas-testing`)
- ⭐ 新增容器镜像构建和推送工作流技能
- ⭐ 新增 MCP 浏览器自动化测试技能
- ⭐ 新增 GAAS 测试 MCP 服务器

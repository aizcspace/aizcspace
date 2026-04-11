# GAAS Platform - 项目文档

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Stripe API Documentation**: `../references/stripe-docs/`
  - 核心文件: `docs/api/` - API 文档结构
  - 核心文件: `docs/guides/` - 开发指南
  - 用途: API 文档组织、交互式示例

- **Kubernetes Documentation**: `../references/kubernetes-docs/`
  - 核心文件: `content/en/docs/` - 文档结构
  - 核心文件: `content/en/docs/concepts/` - 概念文档
  - 用途: 技术文档架构、多版本管理

- **GitBook**: `../references/gitbook/`
  - 核心文件: `docs/` - 文档组织
  - 核心文件: `SUMMARY.md` - 目录结构
  - 用途: 文档导航、搜索功能

### 辅助参考
- **Docusaurus**: `../references/docusaurus/`
  - 核心文件: `website/` - 文档网站
  - 用途: 文档网站生成、版本控制

## 架构对比

**Stripe API Documentation 架构**:
```
Stripe Docs:
├── API Reference (API 参考)
│   ├── Core Resources (核心资源)
│   │   ├── Customers (客户)
│   │   ├── Charges (收费)
│   │   ├── PaymentIntents (支付意图)
│   │   └── Subscriptions (订阅)
│   ├── Authentication (认证)
│   ├── Errors (错误)
│   ├── Pagination (分页)
│   └── Webhooks (Webhook)
├── Guides (指南)
│   ├── Quick Start (快速开始)
│   ├── Payment Methods (支付方式)
│   ├── Testing (测试)
│   └── Best Practices (最佳实践)
├── Code Examples (代码示例)
│   ├── cURL
│   ├── Python
│   ├── Node.js
│   └── Ruby
└── Interactive API Explorer (交互式 API 浏览器)
    ├── Try API (尝试 API)
    ├── Request Builder (请求构建器)
    └── Response Viewer (响应查看器)
```

**Kubernetes Documentation 架构**:
```
Kubernetes Docs:
├── Concepts (概念)
│   ├── Overview (概述)
│   ├── Cluster Architecture (集群架构)
│   ├── Containers (容器)
│   ├── Workloads (工作负载)
│   └── Services (服务)
├── Tasks (任务)
│   ├── Install Tools (安装工具)
│   ├── Configure Pods (配置 Pod)
│   ├── Manage Resources (管理资源)
│   └── Monitor (监控)
├── Tutorials (教程)
│   ├── Hello Minikube (Hello Minikube)
│   ├── Deploy Application (部署应用)
│   └── Stateful Application (有状态应用)
├── Reference (参考)
│   ├── API Reference (API 参考)
│   ├── kubectl CLI (kubectl CLI)
│   ├── Component Tools (组件工具)
│   └── Glossary (术语表)
└── Contribute (贡献)
    ├── Documentation Style (文档风格)
    ├── Content Guide (内容指南)
    └── Localization (本地化)
```

**GitBook 架构**:
```
GitBook:
├── SUMMARY.md (目录)
│   ├── Introduction (介绍)
│   ├── Getting Started (快速开始)
│   ├── User Guide (用户指南)
│   ├── API Reference (API 参考)
│   └── FAQ (常见问题)
├── Content Organization (内容组织)
│   ├── Chapters (章节)
│   ├── Pages (页面)
│   ├── Sections (小节)
│   └── Links (链接)
├── Features (功能)
│   ├── Search (搜索)
│   ├── Navigation (导航)
│   ├── Code Blocks (代码块)
│   └── Diagrams (图表)
└── Customization (自定义)
    ├── Themes (主题)
    ├── Plugins (插件)
    └── Configuration (配置)
```

**GAAS Documentation 适配**:
```
GAAS Docs:
├── Getting Started - 参考 Stripe + K8s
│   ├── Introduction (介绍)
│   │   ├── What is GAAS (什么是 GAAS)
│   │   ├── Key Features (核心功能)
│   │   └── Architecture Overview (架构概述)
│   ├── Quick Start (快速开始)
│   │   ├── Installation (安装)
│   │   ├── First Workspace (第一个工作空间)
│   │   ├── Deploy Model (部署模型)
│   │   └── First Workflow (第一个工作流)
│   └── Core Concepts (核心概念)
│       ├── Workspaces (工作空间)
│       ├── CLI Routing (CLI 路由)
│       ├── Token Economy (代币经济)
│       └── Miner Network (矿工网络)
├── API Reference - 参考 Stripe
│   ├── Authentication (认证)
│   │   ├── OAuth2 Flow (OAuth2 流程)
│   │   ├── JWT Tokens (JWT 令牌)
│   │   └── Wallet Login (钱包登录)
│   ├── Core Resources (核心资源)
│   │   ├── Workspaces API (工作空间 API)
│   │   ├── Workflows API (工作流 API)
│   │   ├── Models API (模型 API)
│   │   ├── Miners API (矿工 API)
│   │   └── Tokens API (代币 API)
│   ├── Advanced Features (高级功能)
│   │   ├── CLI Proxy API (CLI 代理 API)
│   │   ├── RAG API (RAG API)
│   │   ├── MCP API (MCP API)
│   │   └── Marketplace API (市场 API)
│   ├── Webhooks (Webhook)
│   ├── Errors (错误)
│   └── Rate Limits (限流)
├── User Guides - 参考 K8s Tasks
│   ├── Workspace Management (工作空间管理)
│   │   ├── Create Workspace (创建工作空间)
│   │   ├── Configure CLI (配置 CLI)
│   │   ├── Manage Members (管理成员)
│   │   └── Workspace Settings (工作空间设置)
│   ├── Miner Operations (矿工操作)
│   │   ├── Register Miner (注册矿工)
│   │   ├── Deploy Models (部署模型)
│   │   ├── Monitor Performance (监控性能)
│   │   └── Earnings Management (收益管理)
│   ├── Workflow Development (工作流开发)
│   │   ├── Create Workflow (创建工作流)
│   │   ├── Add Nodes (添加节点)
│   │   ├── Configure Triggers (配置触发器)
│   │   └── Test & Debug (测试和调试)
│   ├── Token Management (代币管理)
│   │   ├── Buy AIZC/AIT (购买 AIZC/AIT)
│   │   ├── Stake Tokens (质押代币)
│   │   ├── Transfer Tokens (转账代币)
│   │   └── Withdraw to Chain (提现到链上)
│   └── Marketplace (市场)
│       ├── Browse Resources (浏览资源)
│       ├── Purchase Items (购买项目)
│       ├── Publish Resources (发布资源)
│       └── Manage Reviews (管理评价)
├── Developer Guides - 参考 Stripe Guides
│   ├── Architecture (架构)
│   │   ├── System Architecture (系统架构)
│   │   ├── Backend Architecture (后端架构)
│   │   ├── Frontend Architecture (前端架构)
│   │   └── Data Flow (数据流)
│   ├── Development (开发)
│   │   ├── Setup Environment (环境搭建)
│   │   ├── Code Structure (代码结构)
│   │   ├── Coding Standards (编码规范)
│   │   └── Testing (测试)
│   ├── Deployment (部署)
│   │   ├── Local Deployment (本地部署)
│   │   ├── Kubernetes Deployment (K8s 部署)
│   │   ├── Helm Charts (Helm Charts)
│   │   └── CI/CD Pipeline (CI/CD 流程)
│   ├── Integration (集成)
│   │   ├── CLI Integration (CLI 集成)
│   │   ├── RAG Integration (RAG 集成)
│   │   ├── MCP Integration (MCP 集成)
│   │   └── Blockchain Integration (区块链集成)
│   └── Best Practices (最佳实践)
│       ├── Security (安全)
│       ├── Performance (性能)
│       ├── Scalability (可扩展性)
│       └── Monitoring (监控)
├── Tutorials - 参考 K8s Tutorials
│   ├── Beginner (初级)
│   │   ├── Your First Workspace (第一个工作空间)
│   │   ├── Deploy Your First Model (部署第一个模型)
│   │   └── Create Simple Workflow (创建简单工作流)
│   ├── Intermediate (中级)
│   │   ├── Multi-CLI Configuration (多 CLI 配置)
│   │   ├── RAG Knowledge Base (RAG 知识库)
│   │   └── Token Staking (代币质押)
│   └── Advanced (高级)
│       ├── Custom Miner Setup (自定义矿工设置)
│       ├── Complex Workflows (复杂工作流)
│       └── Marketplace Publishing (市场发布)
├── Reference - 参考 K8s Reference
│   ├── CLI Reference (CLI 参考)
│   │   ├── gaas-cli Commands (gaas-cli 命令)
│   │   ├── Configuration Files (配置文件)
│   │   └── Environment Variables (环境变量)
│   ├── SDK Reference (SDK 参考)
│   │   ├── Go SDK
│   │   ├── Python SDK
│   │   ├── TypeScript SDK
│   │   └── REST API
│   ├── Configuration Reference (配置参考)
│   │   ├── Backend Config (后端配置)
│   │   ├── Frontend Config (前端配置)
│   │   └── Helm Values (Helm 值)
│   └── Glossary (术语表)
└── Community - 参考 K8s Contribute
    ├── Contributing (贡献)
    │   ├── Code Contribution (代码贡献)
    │   ├── Documentation (文档贡献)
    │   └── Translation (翻译)
    ├── Support (支持)
    │   ├── FAQ (常见问题)
    │   ├── Troubleshooting (故障排查)
    │   └── Contact Us (联系我们)
    └── Resources (资源)
        ├── Blog (博客)
        ├── Videos (视频)
        └── Community Forum (社区论坛)
```

## 文档结构

## 代码示例

参考 `stripe-docs/docs/api/customers.md:1-100`:
```markdown
<!-- API 文档示例（参考 Stripe API Documentation） -->
<!-- docs/api/workspaces.md -->

# Workspaces API

工作空间是 GAAS 平台的核心资源，每个用户可以创建多个工作空间来组织不同的项目。

## The Workspace Object

工作空间对象包含以下属性：

**Attributes**

- **id** _string_
  工作空间的唯一标识符

- **name** _string_
  工作空间名称

- **description** _string_
  工作空间描述（可选）

- **owner_id** _string_
  工作空间所有者的用户 ID

- **settings** _object_
  工作空间设置
  - **default_model** _string_ - 默认模型
  - **rag_enabled** _boolean_ - 是否启用 RAG
  - **mcp_enabled** _boolean_ - 是否启用 MCP

- **created_at** _timestamp_
  创建时间

- **updated_at** _timestamp_
  更新时间

**Example Object**

```json
{
  "id": "ws_1234567890",
  "name": "My Workspace",
  "description": "Development workspace",
  "owner_id": "user_1234567890",
  "settings": {
    "default_model": "gpt-4",
    "rag_enabled": true,
    "mcp_enabled": false
  },
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

## Create a Workspace

创建一个新的工作空间。

**POST** `/api/v1/workspaces`

**Parameters**

- **name** _string_ **required**
  工作空间名称

- **description** _string_ _optional_
  工作空间描述

- **settings** _object_ _optional_
  工作空间设置

**Returns**

返回创建的工作空间对象。

**Example Request**

```bash
curl https://api.gaas.ai/api/v1/workspaces \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Workspace",
    "description": "Development workspace",
    "settings": {
      "default_model": "gpt-4",
      "rag_enabled": true
    }
  }'
```

**Example Response**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": "ws_1234567890",
    "name": "My Workspace",
    "description": "Development workspace",
    "owner_id": "user_1234567890",
    "settings": {
      "default_model": "gpt-4",
      "rag_enabled": true,
      "mcp_enabled": false
    },
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

## List All Workspaces

获取当前用户的所有工作空间列表。

**GET** `/api/v1/workspaces`

**Parameters**

- **page** _integer_ _optional_
  页码，默认为 1

- **page_size** _integer_ _optional_
  每页数量，默认为 20

**Returns**

返回工作空间对象数组。

**Example Request**

```bash
curl https://api.gaas.ai/api/v1/workspaces?page=1&page_size=20 \
  -H "Authorization: Bearer YOUR_API_KEY"
```
```

参考 `kubernetes-docs/content/en/docs/tasks/configure-pod-container/configure-pod.md:1-150`:
```markdown
<!-- 任务指南示例（参考 Kubernetes Documentation） -->
<!-- docs/guides/workspace-management/create-workspace.md -->

# 创建工作空间

本指南将引导你创建第一个 GAAS 工作空间。

## 前置条件

在开始之前，请确保：

- 已注册 GAAS 账户
- 已登录到 GAAS 平台
- 了解工作空间的基本概念

## 步骤

### 1. 导航到工作空间页面

登录后，点击左侧导航栏的"工作空间"菜单。

### 2. 点击创建按钮

在工作空间列表页面，点击右上角的"创建工作空间"按钮。

### 3. 填写基本信息

在创建表单中填写以下信息：

- **名称**（必填）：为你的工作空间起一个有意义的名称
- **描述**（可选）：简要描述工作空间的用途
- **模板**（可选）：选择一个预设模板快速开始

**示例**：
```yaml
name: "AI Development"
description: "用于 AI 模型开发和测试的工作空间"
template: "development"
```

### 4. 配置 CLI 提供商

工作空间创建后，你需要配置至少一个 CLI 提供商：

1. 进入工作空间设置页面
2. 点击"CLI 配置"标签
3. 点击"添加 CLI 提供商"
4. 选择提供商类型（Claude、OpenAI、Gemini 等）
5. 上传认证文件或输入 API Key
6. 设置优先级和权重

**示例配置**：
```yaml
provider: claude
name: "Claude Sonnet"
priority: 1
weight: 100
auth_file: ~/.claude/auth.json
models:
  - claude-sonnet-4.5
  - claude-opus-4.5
enabled: true
```

### 5. 启用可选功能

根据需要启用以下功能：

- **RAG**：启用知识库检索增强生成
- **MCP**：启用模型上下文协议
- **Skills**：启用自定义技能

### 6. 邀请团队成员（可选）

如果你需要与团队协作：

1. 进入"成员"标签
2. 点击"邀请成员"
3. 输入成员邮箱
4. 选择角色（Owner、Admin、Member、Guest）
5. 发送邀请

## 验证

创建完成后，你应该能够：

- 在工作空间列表中看到新创建的工作空间
- 切换到新工作空间
- 查看工作空间设置
- 使用配置的 CLI 提供商

## 下一步

- [配置 CLI 路由](./configure-cli-routing.md)
- [创建第一个工作流](../workflow-development/create-workflow.md)
- [部署 AI 模型](../miner-operations/deploy-models.md)

## 故障排查

### 问题：无法创建工作空间

**可能原因**：
- 工作空间数量已达到限制
- 名称已被使用
- 权限不足

**解决方案**：
- 检查账户配额
- 使用不同的名称
- 联系管理员

### 问题：CLI 配置失败

**可能原因**：
- 认证文件格式错误
- API Key 无效
- 网络连接问题

**解决方案**：
- 验证认证文件格式
- 检查 API Key 有效性
- 测试网络连接
```

## 核心创新

**相比传统技术文档的扩展**:
1. **交互式 API 浏览器**: 类似 Stripe，支持在线测试 API
2. **多语言代码示例**: 提供 cURL、Python、Go、TypeScript 等多种语言示例
3. **实时搜索**: 全文搜索，支持模糊匹配和智能推荐
4. **版本管理**: 支持多版本文档，自动切换
5. **社区贡献**: 支持用户贡献文档和翻译
6. **AI 辅助**: AI 自动生成文档摘要和示例
7. **视频教程**: 集成视频教程和演示
8. **反馈系统**: 每个页面都有反馈按钮，收集用户意见

## 文档结构

```
docs/
├── api/                # API 文档
│   ├── overview.md    # API 概述
│   ├── authentication.md # 认证说明
│   ├── workspace.md   # 工作空间 API
│   ├── workflow.md    # 工作流 API
│   ├── cliproxy.md    # CLI Proxy API
│   ├── rag.md         # RAG API
│   └── mcp.md         # MCP API
├── architecture/       # 架构文档
│   ├── overview.md    # 架构概述
│   ├── backend.md     # 后端架构
│   ├── frontend.md    # 前端架构
│   └── data-flow.md   # 数据流
└── guides/             # 开发指南
    ├── getting-started.md  # 快速开始
    ├── development.md      # 开发指南
    ├── deployment.md       # 部署指南
    └── contributing.md     # 贡献指南
```

## 文档规范

### Markdown 格式
- 使用标准 Markdown 语法
- 代码块指定语言
- 使用相对链接

### API 文档模板 - 参考 Stripe
```markdown
# API 名称

## 概述
简要描述 API 的用途。

## 端点

### 获取列表
`GET /api/v1/resources`

**请求参数**
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | int | 否 | 页码 |
| pageSize | int | 否 | 每页数量 |

**响应示例**
\`\`\`json
{
  "code": 0,
  "message": "success",
  "data": []
}
\`\`\`
```

### 任务指南模板 - 参考 Kubernetes
```markdown
# 任务标题

## 前置条件
列出完成任务所需的前置条件。

## 步骤
详细的步骤说明。

## 验证
如何验证任务完成。

## 下一步
相关的后续任务链接。

## 故障排查
常见问题和解决方案。
```

## 开发要点

1. **文档即代码**
   - 文档与代码同步更新
   - 使用版本控制
   - 自动化测试文档中的代码示例

2. **用户体验**
   - 清晰的导航结构
   - 强大的搜索功能
   - 响应式设计

3. **国际化**
   - 支持多语言
   - 自动翻译
   - 本地化示例

**响应示例**
\`\`\`json
{
  "code": 0,
  "message": "success",
  "data": []
}
\`\`\`

### 创建资源
`POST /api/v1/resources`

**请求体**
\`\`\`json
{
  "name": "string",
  "description": "string"
}
\`\`\`
```

## 开发要点

1. **文档同步**
   - 代码变更时更新文档
   - API 文档自动生成
   - 版本对应

2. **可读性**
   - 清晰的结构
   - 丰富的示例
   - 图表辅助

3. **维护**
   - 定期审查
   - 用户反馈
   - 持续改进

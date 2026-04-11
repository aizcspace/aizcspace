# @gaas/gep-evolution-mcp

GAAS Platform GEP Evolution MCP Server — 让 Claude Desktop / Cursor 等 AI 客户端通过 MCP 协议调用 Agent 自进化功能。

> 参考来源: `references/gep-mcp-server/` (EvoMap 原版，本地文件存储)  
> 适配改造: 本地文件存储 → GAAS Platform Backend REST API

---

## 功能特性

- **8 个 MCP 工具**: 完整覆盖 GEP 进化生命周期
- **友好的文本输出**: 工具返回格式化 Markdown，而非原始 JSON
- **环境变量支持**: 可配置 API 地址、Token、默认 Agent ID
- **30 秒超时**: 所有 API 调用带超时保护
- **错误友好提示**: API 不可达时给出清晰的排查建议

---

## 安装

```bash
cd /path/to/gaas-platform/mcp-server/gep-evolution
npm install
```

---

## 配置

### 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `GAAS_API_URL` | `http://localhost:8051` | GAAS 后端 API 地址 |
| `GAAS_API_TOKEN` | `''` | JWT Token（Bearer 认证） |
| `DEFAULT_AGENT_ID` | `''` | 默认 Agent ID，设置后工具调用可省略 agentId 参数 |

### 本地测试启动

```bash
GAAS_API_URL=http://localhost:8051 \
GAAS_API_TOKEN=your-jwt-token \
DEFAULT_AGENT_ID=your-agent-uuid \
npm start
```

---

## Claude Desktop 配置

编辑配置文件：

- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`
- **Linux**: `~/.config/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "gaas-gep": {
      "command": "node",
      "args": ["/path/to/gaas-platform/mcp-server/gep-evolution/index.js"],
      "env": {
        "GAAS_API_URL": "http://localhost:8051",
        "GAAS_API_TOKEN": "your-jwt-token-here",
        "DEFAULT_AGENT_ID": "your-agent-uuid"
      }
    }
  }
}
```

---

## Cursor 配置

在 Cursor 设置 → MCP → 添加服务器：

```json
{
  "mcpServers": {
    "gaas-gep": {
      "command": "node",
      "args": ["/path/to/gaas-platform/mcp-server/gep-evolution/index.js"],
      "env": {
        "GAAS_API_URL": "http://10.54.1.46:8051",
        "GAAS_API_TOKEN": "your-jwt-token",
        "DEFAULT_AGENT_ID": "your-agent-uuid"
      }
    }
  }
}
```

---

## 工具列表

| 工具 | 描述 | 对应后端端点 |
|------|------|--------------|
| `gep_status` | 获取 Agent 进化状态（次数、成功率、基因数、策略） | `GET /api/v1/agents/{agentId}/evolution/status` |
| `gep_evolve` | 触发进化周期，返回 GEP Prompt 和执行计划 | `POST /api/v1/agents/{agentId}/evolution/evolve` |
| `gep_recall` | 从记忆图检索相关历史经验 | `GET /api/v1/agents/{agentId}/evolution/memory?query=...` |
| `gep_record_outcome` | 记录进化结果，更新成功率和 RL 奖励 | `POST /api/v1/agents/{agentId}/evolution/events/{eventId}/outcome` |
| `gep_list_genes` | 列出基因库，支持按类别过滤 | `GET /api/v1/agents/{agentId}/evolution/genes` |
| `gep_install_gene` | 安装新基因到 Agent 基因库 | `POST /api/v1/agents/{agentId}/evolution/genes` |
| `gep_solidify` | 固化成功经验为 Capsule 并发布到 Hub | `POST /api/v1/agents/{agentId}/evolution/solidify` |
| `gep_set_strategy` | 设置进化策略模式（balanced/innovate/harden/repair-only） | `PUT /api/v1/agents/{agentId}/evolution/strategy` |

**注意**: 所有工具都支持可选的 `agentId` 参数。若设置了 `DEFAULT_AGENT_ID` 环境变量，可省略该参数。

---

## 使用示例

### 1. 查看进化状态

**自然语言 Prompt**:  
> "查看当前 Agent 的进化状态"

**实际调用**:  
```json
{
  "name": "gep_status",
  "arguments": {}
}
```

**预期输出**:
```markdown
## Agent 进化状态

- 进化总次数: 42
- 成功率: 78.5%
- 活跃基因数: 12
- 当前策略: balanced
- 运行中: 否

### 最近事件

- [success] 修复 API 超时处理逻辑
- [failed] 优化数据库查询索引
```

---

### 2. 触发进化（修复错误）

**自然语言 Prompt**:  
> "帮我触发一次 Agent 进化，重点修复最近的错误"

**实际调用**:  
```json
{
  "name": "gep_evolve",
  "arguments": {
    "context": "最近 API 调用频繁超时，错误日志显示 connection reset by peer",
    "intent": "repair"
  }
}
```

**预期输出**:
```markdown
## GEP 进化计划

### 进化提示词（请按以下步骤执行）

1. 分析错误日志中的超时模式
2. 检查当前 HTTP 客户端配置
3. 添加重试机制和指数退避
4. 验证修复后的稳定性

### 选中基因: retry-strategy (repair)

**策略步骤:**
1. 识别可重试的错误类型
2. 实现指数退避算法
3. 设置最大重试次数
4. 添加熔断保护

### 检测到的信号
- log_error
- api_timeout

> 事件 ID: `evt_1234567890` — 执行完毕后请调用 `gep_record_outcome` 提交结果。
```

---

### 3. 检索历史经验

**自然语言 Prompt**:  
> "之前有没有处理过类似的 API 超时问题？"

**实际调用**:  
```json
{
  "name": "gep_recall",
  "arguments": {
    "query": "API timeout connection reset",
    "limit": 5
  }
}
```

---

### 4. 记录进化结果

**自然语言 Prompt**:  
> "刚才的修复成功了，帮我记录结果"

**实际调用**:  
```json
{
  "name": "gep_record_outcome",
  "arguments": {
    "eventId": "evt_1234567890",
    "status": "success",
    "summary": "成功添加重试机制，API 超时率从 15% 降至 2%",
    "metrics": {
      "timeout_rate_before": 0.15,
      "timeout_rate_after": 0.02,
      "avg_latency_ms": 120
    }
  }
}
```

**预期输出**:
```markdown
## 进化结果已记录

- 状态: success
- 更新后成功率: 82.3%
- RL 奖励值: 0.85
```

---

### 5. 列出基因库

**自然语言 Prompt**:  
> "列出所有修复类的基因"

**实际调用**:  
```json
{
  "name": "gep_list_genes",
  "arguments": {
    "category": "repair"
  }
}
```

---

### 6. 安装新基因

**自然语言 Prompt**:  
> "安装一个专门处理 API 超时问题的基因"

**实际调用**:  
```json
{
  "name": "gep_install_gene",
  "arguments": {
    "gene": {
      "name": "api-timeout-handler",
      "category": "repair",
      "signalsMatch": ["api_timeout", "connection_reset", "ECONNREFUSED"],
      "strategy": [
        "分析超时发生的上下文和频率",
        "检查当前 HTTP 客户端超时配置",
        "实现指数退避重试机制",
        "添加熔断器防止级联故障",
        "记录修复后的成功率"
      ],
      "constraints": {
        "max_files": 3,
        "forbidden_paths": ["vendor/", "node_modules/"]
      }
    }
  }
}
```

---

### 7. 固化成功经验

**自然语言 Prompt**:  
> "把刚才成功的修复固化为 Capsule"

**实际调用**:  
```json
{
  "name": "gep_solidify",
  "arguments": {
    "eventId": "evt_1234567890"
  }
}
```

**预期输出**:
```markdown
## 经验固化成功

- Capsule ID: `capsule_abc123`
- 摘要: API 超时修复 - 指数退避重试机制
- 发布时间: 2026-04-03T12:34:56Z
```

---

### 8. 设置进化策略

**自然语言 Prompt**:  
> "切换到创新优先的进化策略"

**实际调用**:  
```json
{
  "name": "gep_set_strategy",
  "arguments": {
    "strategy": "innovate"
  }
}
```

---

## 典型使用流程

```
1. gep_recall(query)              # 先查有无历史经验
2. gep_evolve(context, intent)    # 触发进化，获取执行计划
3. [AI 客户端按 GEP Prompt 执行]   # 实际修改代码/配置
4. gep_record_outcome(...)        # 记录结果，提供反馈
5. gep_solidify(eventId)          # (可选) 成功后固化为 Capsule
```

---

## MCP 资源

| URI | 说明 |
|-----|------|
| `gaas-gep://spec` | GEP 协议规范文档（核心概念、信号类型、进化流程） |
| `gaas-gep://endpoints` | 后端 API 端点列表和认证说明 |

---

## 与原版差异

| 特性 | 原版 (EvoMap) | GAAS 适配版 |
|------|--------------|------------|
| 数据存储 | 本地 JSON/JSONL 文件 | GAAS 后端 PostgreSQL + Redis |
| 进化逻辑 | 内置于 MCP Server | 后端 `internal/evolution/` 服务 |
| 社区搜索 | EvoMap Hub | GAAS Hub 技能市场 |
| 固化发布 | gep_export (.gepx) | gep_solidify (→ GAAS Hub Capsule) |
| 认证 | 无 | Bearer Token |
| 多租户 | 单用户 | 按 agentId 隔离 |
| 输出格式 | 原始 JSON | 格式化 Markdown |

---

## 开发调试

```bash
# 查看 MCP 日志
npm start 2>&1 | head -20

# 使用 MCP Inspector 调试
npx @modelcontextprotocol/inspector node index.js
```

---

## 许可证

MIT — GAAS Platform Team

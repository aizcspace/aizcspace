# Workspace 模块 - Claude 配置

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **CLIProxyAPI**: `../../references/CLIProxyAPI/`
  - 核心文件: `CLIProxyAPI/internal/proxy/proxy.go` - 代理服务实现
  - 核心文件: `CLIProxyAPI/cmd/server/main.go` - 服务器入口
  - 用途: 云端工作区代理，用户选择云部署时自动创建 Pod

- **OpenHands-Cloud**: `../../references/OpenHands-Cloud/`
  - 核心文件: `OpenHands-Cloud/runtime-api/` - 运行时 API
  - 核心文件: `OpenHands-Cloud/charts/` - Helm Charts
  - 用途: 多用户协作工作区，共享 PVC 方式并行编辑

详细集成说明请参考:
- `cliproxy/CLAUDE.md` - CLIProxyAPI 集成
- `collaboration/CLAUDE.md` - OpenHands-Cloud 集成

## 模块职责

工作空间模块是 GAAS 平台的核心业务模块，负责：
1. 多租户工作空间管理
2. CLI 路由配置和调度
3. RAG 知识库集成
4. MCP Server 管理
5. Skill 技能配置和执行
6. **云端代理服务** (参考 CLIProxyAPI)
7. **多用户协作** (参考 OpenHands-Cloud)

## 目录结构

```
workspace/
├── manager/            # 工作空间管理
│   ├── workspace.go   # 工作空间 CRUD
│   ├── member.go      # 成员管理
│   ├── settings.go    # 配置管理
│   └── quota.go       # 空间配额
├── router/             # CLI 路由
│   ├── router.go      # 路由引擎
│   ├── strategy.go    # 路由策略
│   ├── balancer.go    # 负载均衡
│   └── fallback.go    # 降级策略
├── rag/                # RAG 集成
│   ├── manager.go     # RAG 管理器
│   ├── indexer.go     # 文档索引
│   ├── retriever.go   # 检索器
│   ├── embedder.go    # 向量嵌入
│   └── chunker.go     # 文档分块
├── mcp/                # MCP Server 管理
│   ├── server.go      # MCP 服务器
│   ├── registry.go    # 服务注册
│   ├── protocol.go    # MCP 协议
│   └── tools.go       # 工具管理
└── skill/              # Skill 配置
    ├── manager.go     # 技能管理
    ├── executor.go    # 技能执行
    ├── registry.go    # 技能注册
    └── template.go    # 技能模板
```

## 核心概念

### 工作空间 (Workspace)
```go
type Workspace struct {
    ID          string
    Name        string
    OwnerID     string
    Settings    WorkspaceSettings
    CLIConfigs  []CLIConfig      // 多个 CLI 配置
    RAGConfig   *RAGConfig       // RAG 配置
    MCPServers  []MCPServer      // MCP 服务器列表
    Skills      []Skill          // 技能列表
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

### CLI 路由配置
```go
type CLIConfig struct {
    ID          string
    Provider    string           // claude, openai, gemini 等
    Priority    int              // 优先级
    Weight      int              // 权重 (负载均衡)
    AuthID      string           // 关联的认证配置
    Models      []string         // 可用模型
    RateLimit   *RateLimit       // 限流配置
    Enabled     bool
}
```

### RAG 配置
```go
type RAGConfig struct {
    Enabled       bool
    EmbedModel    string         // 嵌入模型
    ChunkSize     int            // 分块大小
    ChunkOverlap  int            // 分块重叠
    TopK          int            // 检索数量
    ScoreThreshold float64       // 相似度阈值
    Collections   []Collection   // 知识库集合
}
```

## 路由策略

1. **优先级路由** - 按优先级顺序尝试
2. **轮询路由** - 轮流使用各 CLI
3. **加权路由** - 按权重分配请求
4. **最少连接** - 选择负载最低的 CLI
5. **延迟优先** - 选择响应最快的 CLI

## MCP 协议支持

- 工具调用 (Tool Use)
- 资源访问 (Resources)
- 提示模板 (Prompts)
- 采样请求 (Sampling)

## 开发要点

1. **多租户隔离**
   - 数据完全隔离
   - 资源配额限制
   - 权限精细控制

2. **RAG 性能**
   - 异步索引
   - 增量更新
   - 缓存优化

3. **MCP 兼容性**
   - 遵循 MCP 规范
   - 支持自定义工具
   - 错误处理完善

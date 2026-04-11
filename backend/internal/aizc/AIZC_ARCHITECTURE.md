# AIZC 双模块架构说明

## 📁 目录结构

GAAS Platform 使用 **双模块架构** 来运行 AIZC:

```
/home/anzhe/
├── aizc/                                    # 🐍 Python AIZC Coder (6128+ 文件)
│   ├── aizc/                               # 主Python包
│   │   ├── core/                          # 核心功能 (31个子目录)
│   │   │   ├── agent/                    # Agent系统
│   │   │   ├── execution/                # 执行引擎
│   │   │   ├── planning/                 # 规划模块
│   │   │   ├── memory/                   # 内存管理
│   │   │   ├── session/                  # 会话管理
│   │   │   ├── plugin/                   # 插件系统
│   │   │   ├── platform/                 # 平台集成
│   │   │   ├── security/                 # 安全模块
│   │   │   └── tools/                    # 工具集
│   │   ├── clients/                      # 客户端实现
│   │   ├── tui/                          # Terminal UI
│   │   ├── integrations/                 # 集成 (Claude CLI等)
│   │   └── ...
│   ├── skills/                            # 技能系统
│   ├── workflows/                         # 工作流
│   ├── agents/                            # Agent配置
│   ├── mcp/                               # MCP协议
│   ├── api/                               # API接口
│   ├── aizc_tools/                        # 工具包
│   ├── training/                          # 模型训练
│   ├── tests/                             # 测试套件
│   ├── requirements.txt                   # Python依赖
│   └── config.yaml                        # 配置文件
│
└── gaas-platform/
    └── backend/
        └── internal/
            └── aizc/                        # 🔧 Go AIZC Pod管理模块
                ├── api/                    # HTTP接口层
                ├── client/                 # AIZC Pod客户端
                ├── model/                  # GORM模型
                ├── pod/                    # Pod生命周期管理
                ├── repository/             # 数据访问层
                ├── types/                  # 类型定义
                └── module.go               # 模块入口
```

## 🔄 模块关系

```
┌─────────────────────────────────────────────────────────────────┐
│                        GAAS Platform                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────────────────┐     ┌─────────────────────────┐   │
│  │   Go AIZC Module        │     │   Python AIZC Coder     │   │
│  │   (K8S Pod管理)         │────▶│   (AI工作空间)          │   │
│  │   /backend/internal/aizc│     │   /home/anzhe/aizc      │   │
│  └─────────────────────────┘     └─────────────────────────┘   │
│            │                              │                     │
│            │                              │                     │
│            ▼                              ▼                     │
│     ┌──────────────┐              ┌──────────────┐             │
│     │   K8S        │              │   LiteLLM    │             │
│     │   Cluster    │              │   R2R RAG    │             │
│     │              │              │   Hatchet    │             │
│     └──────────────┘              └──────────────┘             │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## 📋 职责分工

### Go AIZC 模块 (`/home/anzhe/gaas-platform/backend/internal/aizc`)

**定位**: K8S Pod 生命周期管理

**职责**:
- ✅ 创建/删除用户 AIZC Pod
- ✅ Pod 自动扩缩容
- ✅ 健康检查和监控
- ✅ 与 AIZC Python Pod 通信
- ❌ **不直接处理 AI 任务** (由 Python 处理)

**技术栈**:
- Go 1.24
- Kubernetes Client-Go
- Gin HTTP框架
- GORM

### Python AIZC Coder (`/home/anzhe/aizc`)

**定位**: AI 工作空间运行时

**职责**:
- ✅ AI 模型训练和推理
- ✅ Agent 系统和编排
- ✅ RAG 知识库集成
- ✅ CLI 路由 (Claude/Gemini/OpenAI)
- ✅ 多租户 RL 推理服务
- ❌ **不负责 Pod 管理** (由 Go 模块管理)

**技术栈**:
- Python 3.10+
- LiteLLM
- R2R (RAG)
- Hatchet (工作流)
- Weaviate (向量数据库)

## 🚀 工作流程

```
用户请求
    │
    ▼
┌─────────────────┐
│  API Gateway    │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ Go AIZC Module  │
│ - 检查用户 Pod  │
│ - 创建/启动 Pod │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ AIZC Python Pod │
│ (运行在K8S中)   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ AI任务处理      │
│ - 模型推理      │
│ - RAG检索       │
│ - Agent执行     │
└─────────────────┘
```

## 🐳 Pod 运行环境

AIZC Python Coder 运行在 K8S Pod 中:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: aizc-{user_id}
  namespace: gaas-workspaces
spec:
  containers:
    - name: aizc-runtime
      image: gaas/aizc-runtime:latest  # 基于 /home/anzhe/aizc 构建
      resources:
        requests:
          memory: "2Gi"
          cpu: "1"
        limits:
          memory: "8Gi"
          cpu: "4"
      env:
        - name: USER_ID
          value: "{user_id}"
        - name: LITELLM_URL
          value: "http://litellm-service:4000"
        - name: R2R_URL
          value: "http://r2r-service:7272"
```

## 📝 配置说明

### Python AIZC 配置 (`/home/anzhe/aizc/config.yaml`)

```yaml
services:
  litellm:
    base_url: "http://10.54.1.24:4000/v1"
    api_key: "sk-1234"

  r2r:
    base_url: "http://10.54.1.43:7272"
    username: "admin@example.com"
    password: "change_me_immediately"

  hatchet:
    api_url: "http://10.54.1.21:8080/api/v1/stable"
    tenant_id: "bb214807-246e-43a5-a25d-41761d1cff9e"
```

### Go AIZC 配置

```yaml
aizc:
  namespace: "gaas-workspaces"
  pod_image: "gaas/aizc-runtime:latest"
  resources:
    requests:
      cpu: "1"
      memory: "2Gi"
    limits:
      cpu: "4"
      memory: "8Gi"
```

## 🔧 开发指南

### 修改 Python AIZC Coder

```bash
# 进入 Python AIZC 目录
cd /home/anzhe/aizc

# 修改代码
vim aizc/core/agent/coordinator.py

# 测试
python -m aizc test

# 构建 Docker 镜像 (需要时)
docker build -t gaas/aizc-runtime:latest .
```

### 修改 Go AIZC 模块

```bash
# 进入 GAAS Platform
cd /home/anzhe/gaas-platform/backend

# 修改代码
vim internal/aizc/pod/manager.go

# 编译
go build ./internal/aizc/...

# 测试
go test ./internal/aizc/...
```

## 📚 相关文档

- [Python AIZC README](/home/anzhe/aizc/README.md)
- [Go AIZC 模块文档](/home/anzhe/gaas-platform/backend/internal/aizc/CLAUDE.md)
- [Workspace 模块](../workspace/CLAUDE.md)
- [RL 模块](../rl/CLAUDE.md)
- [RAG 模块](../rag/CLAUDE.md)

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Team

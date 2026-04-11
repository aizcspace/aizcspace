# GAAS Platform 组件打包完成清单

## 已完成打包的组件

### 1. 核心后端服务 (6个)
| 组件 | Dockerfile | K8S Deployment | Helm Template | 说明 |
|------|------------|----------------|---------------|------|
| Gateway | ✅ | ✅ | ✅ | API 网关，统一入口 |
| User Service | ✅ | ✅ | ✅ | 用户认证、KYC、空投 |
| Token Service | ✅ | ✅ | ✅ | AIZC/AIT 代币管理 |
| Miner Service | ✅ | ✅ | ✅ | 矿工中心（GPU/CLIPROXY/边缘） |
| Marketplace Service | ✅ | ✅ | ✅ | 统一市场（AI模型/API/MCP/技能/人才） |
| Workflow Service | ✅ | ✅ | ✅ | 工作流引擎 |

### 2. AI 基础设施 (2个)
| 组件 | Dockerfile | K8S Deployment | Helm Template | 说明 |
|------|------------|----------------|---------------|------|
| Bifrost AI Gateway | ✅ | ✅ | ✅ | 多模型统一接入、语义缓存、MCP 网关 (端口 8080) |
| DeerFlow AI Agent | ✅ | ✅ | ✅ | AI Agent 平台，19个内置技能 (端口 2026) |

### 3. 前端与边缘 (2个)
| 组件 | Dockerfile | K8S Deployment | Helm Template | 说明 |
|------|------------|----------------|---------------|------|
| Frontend Web | ✅ | ✅ | ✅ | React 19 + Vite 前端应用 (Nginx) |
| FRPC Edge | ✅ | ✅ | ✅ | 边缘节点内网穿透客户端 |

### 4. 基础设施服务
通过 Helm Chart 依赖管理：
- PostgreSQL (Bitnami Chart)
- Redis (Bitnami Chart)
- NATS (NATS Chart)
- MinIO
- Elasticsearch

## 文件位置

```
deploy/
├── docker/                          # Dockerfile 配置
│   ├── gateway/Dockerfile
│   ├── user-svc/Dockerfile
│   ├── token-svc/Dockerfile
│   ├── miner-svc/Dockerfile
│   ├── marketplace-svc/Dockerfile
│   ├── workflow-svc/Dockerfile
│   ├── bifrost/Dockerfile           # AI Gateway
│   ├── deerflow/Dockerfile          # AI Agent
│   ├── frontend/Dockerfile          # Web前端
│   │   ├── nginx.conf
│   │   └── default.conf
│   └── frpc/Dockerfile              # 边缘节点
│       └── entrypoint.sh
├── helm/gaas-platform/              # Helm Chart
│   ├── Chart.yaml
│   ├── values.yaml                  # 包含所有组件配置
│   └── templates/
│       ├── _helpers.tpl
│       ├── gateway.yaml
│       ├── user-svc.yaml
│       ├── token-svc.yaml
│       ├── miner-svc.yaml
│       ├── marketplace-svc.yaml
│       ├── workflow-svc.yaml
│       ├── bifrost.yaml             # AI Gateway
│       ├── deerflow.yaml            # AI Agent
│       ├── frontend.yaml            # Web前端
│       └── frpc.yaml                # 边缘节点
├── build.sh                         # 核心服务构建脚本
├── build-all.sh                     # 完整构建脚本（新增）
├── deploy.sh                        # 部署脚本
└── README.md                        # 完整部署文档
```

## 快速使用

### 构建所有镜像
```bash
cd /home/anzhe/gaas-platform
export REGISTRY=your-registry.com/gaas
export VERSION=v1.0.0
./deploy/build-all.sh
```

### 部署完整平台
```bash
helm install gaas-platform deploy/helm/gaas-platform \
  --namespace gaas \
  --create-namespace \
  --set global.imageRegistry=your-registry.com
```

### 仅部署核心服务（不含AI组件）
```bash
helm install gaas-platform deploy/helm/gaas-platform \
  --namespace gaas \
  --create-namespace \
  --set bifrost.enabled=false \
  --set deerflow.enabled=false
```

### 仅部署AI基础设施
```bash
helm install gaas-ai deploy/helm/gaas-platform \
  --namespace gaas \
  --set gateway.enabled=false \
  --set bifrost.enabled=true \
  --set deerflow.enabled=true
```

### 部署边缘节点
```bash
helm upgrade --install gaas-edge deploy/helm/gaas-platform \
  --namespace gaas \
  --set frpc.enabled=true \
  --set frpc.server.addr=your-frps-server.com \
  --set frpc.server.token=your-token
```

## 组件说明

### Bifrost AI Gateway
- **用途**: 多 LLM 提供商统一接入、语义缓存、MCP 网关
- **端口**: 8080
- **特性**:
  - 支持 15+ LLM 提供商（OpenAI、Anthropic、Google 等）
  - 语义缓存（50x LiteLLM 性能）
  - MCP (Model Context Protocol) 网关
  - 虚拟密钥管理

### DeerFlow AI Agent
- **用途**: AI Agent 编排平台
- **端口**: 2026
- **特性**:
  - 19个内置技能（研究/PPT/图像/视频生成等）
  - 子代理并行执行
  - 长期记忆系统
  - 沙箱执行环境

### Frontend Web
- **用途**: React 19 + Vite 前端应用
- **端口**: 8080 (Nginx)
- **特性**:
  - 多链钱包集成
  - DEX 交易界面
  - AI 模型市场
  - 工作流编排器

### FRPC Edge
- **用途**: 边缘节点内网穿透
- **类型**: DaemonSet（每个节点运行）
- **特性**:
  - 自动连接 FRPS 服务器
  - SSH 代理
  - K8s API 代理
  - Metrics 代理

## 服务间依赖关系

```
┌─────────────────────────────────────────────────────────────────┐
│                        GAAS Platform 架构                        │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Frontend (React)                                               │
│       │                                                         │
│       ▼                                                         │
│  Gateway ───────────┬──────────────────────┐                   │
│       │             │                      │                   │
│       ▼             ▼                      ▼                   │
│  User Service  Token Service  Miner Service                    │
│       │             │                      │                   │
│       ▼             ▼                      ▼                   │
│  Marketplace Service  Workflow Service                          │
│       │                      │                                  │
│       ▼                      ▼                                  │
│  Bifrost (AI Gateway)  DeerFlow (AI Agent)                     │
│       │                      │                                  │
│       └──────────────────────┘                                  │
│              │                                                  │
│              ▼                                                  │
│  PostgreSQL  Redis  NATS  MinIO  Elasticsearch                 │
│                                                                 │
│  FRPC (Edge Nodes) ───────────────────────────────► FRPS       │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## 配置文件

所有组件配置集中在 `deploy/helm/gaas-platform/values.yaml`：

- `gateway.*` - API 网关配置
- `userSvc.*` - 用户服务配置
- `tokenSvc.*` - 代币服务配置
- `minerSvc.*` - 矿工服务配置
- `marketplaceSvc.*` - 市场服务配置
- `workflowSvc.*` - 工作流服务配置
- `bifrost.*` - AI Gateway 配置（新增）
- `deerflow.*` - AI Agent 配置（新增）
- `frontend.*` - 前端配置（新增）
- `frpc.*` - 边缘节点配置（新增）

## 注意事项

1. **镜像仓库**: 需要将 `your-registry.com` 替换为实际的镜像仓库地址
2. **API 密钥**: Bifrost 和 DeerFlow 的 API 密钥需要通过 Kubernetes Secret 配置
3. **FRPC 服务器**: 部署 FRPC 前需要先部署 FRPS 服务器
4. **资源限制**: AI 组件（Bifrost、DeerFlow）需要更多内存资源

## 下一步

如需进一步配置：
1. 配置 Ingress 和 TLS 证书
2. 配置监控（Prometheus/Grafana）
3. 配置日志收集（Fluentd/Elasticsearch）
4. 配置自动扩缩容（HPA）
5. 配置 NetworkPolicy 网络隔离

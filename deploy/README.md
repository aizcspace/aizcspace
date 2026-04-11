# GAAS Platform 完整部署指南

## 组件清单

已创建的打包组件：

### 核心后端服务
| 服务 | 端口 | 说明 |
|------|------|------|
| Gateway | 8080/9090 | API 网关，统一入口 |
| User Service | 8080 | 用户认证、KYC、空投 |
| Token Service | 8080 | AIZC/AIT 代币管理 |
| Miner Service | 8080/8081 | 矿工中心（GPU/CLIPROXY/边缘） |
| Marketplace Service | 8080 | 统一市场（AI模型/API/MCP/技能/人才） |
| Workflow Service | 8080 | 工作流引擎 |

### AI 基础设施
| 服务 | 端口 | 说明 |
|------|------|------|
| Bifrost AI Gateway | 8080 | 多模型统一接入、语义缓存、MCP 网关 |
| DeerFlow AI Agent | 2026 | AI Agent 平台，19个内置技能 |

### 前端与边缘
| 服务 | 端口 | 说明 |
|------|------|------|
| Frontend Web | 8080 | React 19 + Vite 前端应用 |
| FRPC (Edge) | - | 边缘节点内网穿透客户端 |

### 基础设施
| 服务 | 端口 | 说明 |
|------|------|------|
| PostgreSQL | 5432 | 主数据库 |
| Redis | 6379 | 缓存 |
| NATS | 4222 | 消息队列 |
| MinIO | 9000 | 对象存储 |
| Elasticsearch | 9200 | 搜索引擎 |

## 目录结构

```
deploy/
├── docker/
│   ├── gateway/Dockerfile
│   ├── user-svc/Dockerfile
│   ├── token-svc/Dockerfile
│   ├── miner-svc/Dockerfile
│   ├── marketplace-svc/Dockerfile
│   ├── workflow-svc/Dockerfile
│   ├── bifrost/Dockerfile          # AI Gateway
│   ├── deerflow/Dockerfile          # AI Agent平台
│   ├── frontend/Dockerfile          # Web前端
│   │   ├── nginx.conf
│   │   └── default.conf
│   └── frpc/Dockerfile              # 边缘节点FRPC
│       └── entrypoint.sh
├── helm/gaas-platform/
│   ├── Chart.yaml
│   ├── values.yaml
│   └── templates/
│       ├── _helpers.tpl
│       ├── gateway.yaml
│       ├── user-svc.yaml
│       ├── token-svc.yaml
│       ├── miner-svc.yaml
│       ├── marketplace-svc.yaml
│       ├── workflow-svc.yaml
│       ├── bifrost.yaml             # AI Gateway
│       ├── deerflow.yaml            # AI Agent平台
│       ├── frontend.yaml            # Web前端
│       └── frpc.yaml                # 边缘节点
├── build.sh                         # 构建脚本
└── deploy.sh                        # 部署脚本
```

## 快速开始

### 1. 构建所有镜像

```bash
cd /home/anzhe/gaas-platform

# 设置镜像仓库
export REGISTRY=your-registry.com/gaas
export VERSION=v1.0.0

# 构建所有服务
./deploy/build.sh

# 单独构建特定服务
docker build -t $REGISTRY/bifrost:$VERSION -f deploy/docker/bifrost/Dockerfile .
docker build -t $REGISTRY/deerflow:$VERSION -f deploy/docker/deerflow/Dockerfile .
docker build -t $REGISTRY/frontend:$VERSION -f deploy/docker/frontend/Dockerfile .
docker build -t $REGISTRY/frpc:$VERSION -f deploy/docker/frpc/Dockerfile .
```

### 2. 部署到 Kubernetes

```bash
# 添加依赖仓库
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo add nats https://nats-io.github.io/k8s/helm/charts/
helm repo update

# 安装 GAAS Platform（完整版）
helm install gaas-platform deploy/helm/gaas-platform \
  --namespace gaas \
  --create-namespace \
  --set global.imageRegistry=your-registry.com \
  --set global.database.password=your-db-password \
  --set global.redis.password=your-redis-password

# 安装基础服务（不含AI组件）
helm install gaas-platform deploy/helm/gaas-platform \
  --namespace gaas \
  --create-namespace \
  --set bifrost.enabled=false \
  --set deerflow.enabled=false

# 仅安装AI基础设施
helm install gaas-ai deploy/helm/gaas-platform \
  --namespace gaas \
  --set gateway.enabled=false \
  --set userSvc.enabled=false \
  --set tokenSvc.enabled=false \
  --set minerSvc.enabled=false \
  --set marketplaceSvc.enabled=false \
  --set workflowSvc.enabled=false \
  --set bifrost.enabled=true \
  --set deerflow.enabled=true
```

### 3. 边缘节点部署

```bash
# 在边缘节点上部署 FRPC
helm upgrade --install gaas-edge deploy/helm/gaas-platform \
  --namespace gaas \
  --set gateway.enabled=false \
  --set userSvc.enabled=false \
  --set tokenSvc.enabled=false \
  --set minerSvc.enabled=false \
  --set marketplaceSvc.enabled=false \
  --set workflowSvc.enabled=false \
  --set bifrost.enabled=false \
  --set deerflow.enabled=false \
  --set frontend.enabled=false \
  --set frpc.enabled=true \
  --set frpc.server.addr=your-frps-server.com \
  --set frpc.server.token=your-frps-token
```

## 配置说明

### Bifrost AI Gateway

配置 LLM 提供商和 MCP 服务器：

```yaml
bifrost:
  providers:
    - name: openai
      type: openai
      baseUrl: https://api.openai.com/v1
      models:
        - gpt-4
        - gpt-3.5-turbo
    - name: anthropic
      type: anthropic
      baseUrl: https://api.anthropic.com
      models:
        - claude-3-opus
        - claude-3-sonnet
  mcp:
    enabled: true
    servers:
      - name: filesystem
        url: http://mcp-filesystem:8080
```

API 密钥通过 Secret 配置：

```bash
kubectl create secret generic gaas-platform-ai-credentials \
  --namespace gaas \
  --from-literal=openai-api-key=sk-... \
  --from-literal=anthropic-api-key=sk-ant-...
```

### DeerFlow AI Agent

配置数据库和 AI 提供商：

```yaml
deerflow:
  replicaCount: 2
  resources:
    requests:
      memory: 1Gi
      cpu: 500m
    limits:
      memory: 2Gi
      cpu: 1000m
```

### Frontend Web

配置域名和 TLS：

```yaml
frontend:
  ingress:
    enabled: true
    hosts:
      - host: gaas-platform.io
        paths:
          - path: /
            pathType: Prefix
    tls:
      - secretName: gaas-frontend-tls
        hosts:
          - gaas-platform.io
```

## 访问服务

部署完成后，可以通过以下方式访问：

```bash
# 查看所有服务
kubectl get svc -n gaas

# 端口转发访问（本地调试）
kubectl port-forward svc/gaas-platform-gateway 8080:8080 -n gaas
kubectl port-forward svc/gaas-platform-bifrost 8081:8080 -n gaas
kubectl port-forward svc/gaas-platform-deerflow 2026:2026 -n gaas
kubectl port-forward svc/gaas-platform-frontend 3000:8080 -n gaas

# 查看日志
kubectl logs -f deployment/gaas-platform-bifrost -n gaas
kubectl logs -f deployment/gaas-platform-deerflow -n gaas
kubectl logs -f deployment/gaas-platform-frontend -n gaas
```

## 监控与日志

```bash
# 查看所有 Pod 状态
kubectl get pods -n gaas

# 查看事件
kubectl get events -n gaas --sort-by='.lastTimestamp'

# 查看资源使用
kubectl top pods -n gaas

# 查看 HPA 状态
kubectl get hpa -n gaas
```

## 升级与回滚

```bash
# 升级
helm upgrade gaas-platform deploy/helm/gaas-platform \
  --namespace gaas \
  --set frontend.image.tag=v1.1.0

# 回滚
helm rollback gaas-platform 1 -n gaas

# 查看历史
helm history gaas-platform -n gaas
```

## 卸载

```bash
helm uninstall gaas-platform -n gaas
kubectl delete namespace gaas
```

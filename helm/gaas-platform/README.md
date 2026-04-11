# GAAS Platform Helm Chart

GAAS Platform 的 Helm Chart，用于在 Kubernetes 集群中部署完整的 AI 服务平台。

## 架构组件

- **Backend API** - Go 1.23+ 后端服务
- **Frontend** - React 19 前端应用
- **PostgreSQL** - 主数据库
- **Redis** - 缓存和会话
- **NATS** - 消息队列
- **MinIO** - 对象存储
- **LiteLLM** - AI 模型路由
- **Aptos Node** - 区块链节点（可选）

## 快速开始

### 前置条件

- Kubernetes 1.28+
- Helm 3.12+
- kubectl 配置正确
- 至少 16GB 可用内存
- 100GB 可用存储

### 安装

```bash
# 添加 Helm 仓库（如果有）
helm repo add gaas https://charts.gaas.ai
helm repo update

# 安装 GAAS Platform
helm install gaas gaas/gaas-platform \
  --namespace gaas \
  --create-namespace \
  --values values.yaml

# 或从本地安装
helm install gaas ./helm/gaas-platform \
  --namespace gaas \
  --create-namespace \
  --values values.yaml
```

### 升级

```bash
helm upgrade gaas gaas/gaas-platform \
  --namespace gaas \
  --values values.yaml
```

### 卸载

```bash
helm uninstall gaas --namespace gaas
```

## 配置说明

### 全局配置

```yaml
global:
  # 域名配置
  domain: gaas.ai

  # 镜像仓库
  imageRegistry: harbor.gaas.ai
  imagePullSecrets:
    - name: harbor-secret

  # 存储类
  storageClass: fast-ssd

  # 时区
  timezone: UTC
```

### Backend 配置

```yaml
backend:
  enabled: true
  replicaCount: 3

  image:
    repository: harbor.gaas.ai/gaas/backend
    tag: "latest"
    pullPolicy: IfNotPresent

  resources:
    requests:
      cpu: 500m
      memory: 1Gi
    limits:
      cpu: 2000m
      memory: 4Gi

  autoscaling:
    enabled: true
    minReplicas: 3
    maxReplicas: 10
    targetCPUUtilizationPercentage: 70

  env:
    - name: GO_ENV
      value: "production"
    - name: LOG_LEVEL
      value: "info"
```

### Frontend 配置

```yaml
frontend:
  enabled: true
  replicaCount: 2

  image:
    repository: harbor.gaas.ai/gaas/frontend
    tag: "latest"

  resources:
    requests:
      cpu: 100m
      memory: 256Mi
    limits:
      cpu: 500m
      memory: 512Mi
```

### PostgreSQL 配置

```yaml
postgresql:
  enabled: true
  auth:
    username: gaas
    password: changeme
    database: gaas

  primary:
    persistence:
      enabled: true
      size: 100Gi
      storageClass: fast-ssd

    resources:
      requests:
        cpu: 1000m
        memory: 2Gi
      limits:
        cpu: 4000m
        memory: 8Gi
```

### Redis 配置

```yaml
redis:
  enabled: true
  architecture: standalone

  master:
    persistence:
      enabled: true
      size: 10Gi

    resources:
      requests:
        cpu: 100m
        memory: 256Mi
      limits:
        cpu: 500m
        memory: 1Gi
```

### MinIO 配置

```yaml
minio:
  enabled: true
  mode: standalone

  rootUser: admin
  rootPassword: changeme

  persistence:
    enabled: true
    size: 500Gi
    storageClass: standard

  resources:
    requests:
      cpu: 500m
      memory: 1Gi
```

### NATS 配置

```yaml
nats:
  enabled: true

  nats:
    jetstream:
      enabled: true
      memStorage:
        enabled: true
        size: 10Gi
      fileStorage:
        enabled: true
        size: 50Gi

  resources:
    requests:
      cpu: 500m
      memory: 1Gi
```

### LiteLLM 配置

```yaml
litellm:
  enabled: true
  replicaCount: 2

  image:
    repository: ghcr.io/berriai/litellm
    tag: "latest"

  config:
    models:
      - model_name: gpt-4
        litellm_params:
          model: openai/gpt-4
          api_key: ${OPENAI_API_KEY}

      - model_name: claude-3-opus
        litellm_params:
          model: anthropic/claude-3-opus-20240229
          api_key: ${ANTHROPIC_API_KEY}
```

## 高级配置

### Ingress 配置

```yaml
ingress:
  enabled: true
  className: nginx

  annotations:
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/ssl-redirect: "true"

  hosts:
    - host: api.gaas.ai
      paths:
        - path: /
          pathType: Prefix
          service: backend

    - host: app.gaas.ai
      paths:
        - path: /
          pathType: Prefix
          service: frontend

  tls:
    - secretName: gaas-tls
      hosts:
        - api.gaas.ai
        - app.gaas.ai
```

### 监控配置

```yaml
monitoring:
  enabled: true

  prometheus:
    enabled: true
    retention: 30d
    storageSize: 100Gi

  grafana:
    enabled: true
    adminPassword: changeme

    dashboards:
      - gaas-overview
      - gaas-backend
      - gaas-miner
```

### 备份配置

```yaml
backup:
  enabled: true

  schedule: "0 2 * * *"  # 每天凌晨2点

  postgresql:
    enabled: true
    retention: 30  # 保留30天

  minio:
    enabled: true
    retention: 30
```

## 部署架构

```
┌─────────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                        │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │                  Ingress Controller                   │  │
│  │  • api.gaas.ai → Backend Service                     │  │
│  │  • app.gaas.ai → Frontend Service                    │  │
│  │  • *.models.gaas.ai → Miner Models                   │  │
│  └──────────────────────────────────────────────────────┘  │
│                           ↓                                  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              Application Layer                        │  │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────┐     │  │
│  │  │  Backend   │  │  Frontend  │  │  LiteLLM   │     │  │
│  │  │  (Go)      │  │  (React)   │  │            │     │  │
│  │  │  3 Pods    │  │  2 Pods    │  │  2 Pods    │     │  │
│  │  └────────────┘  └────────────┘  └────────────┘     │  │
│  └──────────────────────────────────────────────────────┘  │
│                           ↓                                  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              Data Layer                               │  │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────┐     │  │
│  │  │ PostgreSQL │  │   Redis    │  │   MinIO    │     │  │
│  │  │            │  │            │  │            │     │  │
│  │  │  Primary   │  │  Master    │  │  Standalone│     │  │
│  │  └────────────┘  └────────────┘  └────────────┘     │  │
│  └──────────────────────────────────────────────────────┘  │
│                           ↓                                  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              Message Queue                            │  │
│  │  ┌────────────────────────────────────────────────┐  │  │
│  │  │  NATS JetStream                                 │  │  │
│  │  │  • Workflow Events                              │  │  │
│  │  │  • Model Requests                               │  │  │
│  │  │  • System Events                                │  │  │
│  │  └────────────────────────────────────────────────┘  │  │
│  └──────────────────────────────────────────────────────┘  │
│                           ↓                                  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              Miner Nodes (Dynamic)                    │  │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────┐     │  │
│  │  │  Model-1   │  │  Model-2   │  │  Model-N   │     │  │
│  │  │  (GPU)     │  │  (GPU)     │  │  (GPU)     │     │  │
│  │  └────────────┘  └────────────┘  └────────────┘     │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 故障排查

### 查看 Pod 状态

```bash
kubectl get pods -n gaas
```

### 查看日志

```bash
# Backend 日志
kubectl logs -n gaas -l app=backend -f

# Frontend 日志
kubectl logs -n gaas -l app=frontend -f
```

### 进入 Pod

```bash
kubectl exec -it -n gaas <pod-name> -- /bin/sh
```

### 查看事件

```bash
kubectl get events -n gaas --sort-by='.lastTimestamp'
```

## 性能调优

### 资源配置建议

| 组件 | CPU (Request/Limit) | Memory (Request/Limit) | 副本数 |
|------|---------------------|------------------------|--------|
| Backend | 500m/2000m | 1Gi/4Gi | 3-10 |
| Frontend | 100m/500m | 256Mi/512Mi | 2-5 |
| PostgreSQL | 1000m/4000m | 2Gi/8Gi | 1 |
| Redis | 100m/500m | 256Mi/1Gi | 1 |
| MinIO | 500m/2000m | 1Gi/4Gi | 1 |
| NATS | 500m/2000m | 1Gi/4Gi | 1 |
| LiteLLM | 500m/2000m | 1Gi/4Gi | 2-5 |

### HPA 配置

```yaml
autoscaling:
  enabled: true
  minReplicas: 3
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
```

## 安全配置

### 网络策略

```yaml
networkPolicy:
  enabled: true

  ingress:
    - from:
      - namespaceSelector:
          matchLabels:
            name: ingress-nginx
      ports:
      - protocol: TCP
        port: 8080
```

### Pod 安全策略

```yaml
podSecurityContext:
  runAsNonRoot: true
  runAsUser: 1000
  fsGroup: 1000

securityContext:
  allowPrivilegeEscalation: false
  capabilities:
    drop:
    - ALL
  readOnlyRootFilesystem: true
```

## 维护

### 数据库迁移

```bash
# 运行迁移
kubectl exec -it -n gaas <backend-pod> -- /app/migrate up

# 回滚迁移
kubectl exec -it -n gaas <backend-pod> -- /app/migrate down
```

### 备份恢复

```bash
# 备份 PostgreSQL
kubectl exec -it -n gaas <postgresql-pod> -- \
  pg_dump -U gaas gaas > backup.sql

# 恢复 PostgreSQL
kubectl exec -i -n gaas <postgresql-pod> -- \
  psql -U gaas gaas < backup.sql
```

## 许可证

Copyright © 2024 GAAS Platform

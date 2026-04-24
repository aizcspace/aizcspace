# GAAS Platform 新微服务部署指南

## 概述

已成功创建4个新微服务的部署配置：

1. **hub-svc** - Hub集中管理服务（技能、记忆、MCP、工作流）
2. **federated-svc** - 联邦学习服务
3. **c2m-svc** - C2M供需撮合服务
4. **ad-svc** - 广告引擎服务

## 创建的文件

### 1. 服务入口文件 (main.go)

- `/home/anzhe/gaas-platform/backend/cmd/hub-svc/main.go`
- `/home/anzhe/gaas-platform/backend/cmd/federated-svc/main.go`
- `/home/anzhe/gaas-platform/backend/cmd/c2m-svc/main.go`
- `/home/anzhe/gaas-platform/backend/cmd/ad-svc/main.go`

### 2. Kubernetes 部署文件

- `/home/anzhe/gaas-platform/deploy/k8s/hub-svc/deployment.yaml`
- `/home/anzhe/gaas-platform/deploy/k8s/federated-svc/deployment.yaml`
- `/home/anzhe/gaas-platform/deploy/k8s/c2m-svc/deployment.yaml`
- `/home/anzhe/gaas-platform/deploy/k8s/ad-svc/deployment.yaml`

### 3. Helm Chart 模板

- `/home/anzhe/gaas-platform/helm/gaas-platform/templates/hub-svc/deployment.yaml`
- `/home/anzhe/gaas-platform/helm/gaas-platform/templates/federated-svc/deployment.yaml`
- `/home/anzhe/gaas-platform/helm/gaas-platform/templates/c2m-svc/deployment.yaml`
- `/home/anzhe/gaas-platform/helm/gaas-platform/templates/ad-svc/deployment.yaml`

### 4. Gateway 路由更新

- `/home/anzhe/gaas-platform/backend/cmd/gateway/main.go` - 已添加4个新服务的路由

### 5. Helm values.yaml 更新

- `/home/anzhe/gaas-platform/helm/gaas-platform/values.yaml` - 已添加4个新服务的配置

## 部署步骤

### 1. 构建 Docker 镜像

```bash
cd /home/anzhe/gaas-platform

# 构建 hub-svc 镜像
docker build -f deploy/docker/Dockerfile.hub-svc -t registry.aizcspace.com/gaas/hub-svc:latest .
docker push registry.aizcspace.com/gaas/hub-svc:latest

# 构建 federated-svc 镜像
docker build -f deploy/docker/Dockerfile.federated-svc -t registry.aizcspace.com/gaas/federated-svc:latest .
docker push registry.aizcspace.com/gaas/federated-svc:latest

# 构建 c2m-svc 镜像
docker build -f deploy/docker/Dockerfile.c2m-svc -t registry.aizcspace.com/gaas/c2m-svc:latest .
docker push registry.aizcspace.com/gaas/c2m-svc:latest

# 构建 ad-svc 镜像
docker build -f deploy/docker/Dockerfile.ad-svc -t registry.aizcspace.com/gaas/ad-svc:latest .
docker push registry.aizcspace.com/gaas/ad-svc:latest
```

### 2. 使用 Helm 部署

```bash
cd /home/anzhe/gaas-platform/helm/gaas-platform

# 部署到 gaas-platform 命名空间
helm upgrade --install gaas-platform . \
  --namespace gaas-platform \
  --set hub.enabled=true \
  --set federated.enabled=true \
  --set c2m.enabled=true \
  --set ad.enabled=true
```

### 3. 使用原生 K8s YAML 部署

```bash
cd /home/anzhe/gaas-platform/deploy/k8s

# 部署所有新服务
kubectl apply -f hub-svc/deployment.yaml
kubectl apply -f federated-svc/deployment.yaml
kubectl apply -f c2m-svc/deployment.yaml
kubectl apply -f ad-svc/deployment.yaml
```

### 4. 验证部署

```bash
# 查看 Pod 状态
kubectl get pods -n gaas-platform -l "app.kubernetes.io/component in (hub-svc,federated-svc,c2m-svc,ad-svc)"

# 查看服务
kubectl get svc -n gaas-platform | grep -E "(hub|federated|c2m|ad)"

# 查看日志
kubectl logs -n gaas-platform -l app.kubernetes.io/component=hub-svc
kubectl logs -n gaas-platform -l app.kubernetes.io/component=federated-svc
kubectl logs -n gaas-platform -l app.kubernetes.io/component=c2m-svc
kubectl logs -n gaas-platform -l app.kubernetes.io/component=ad-svc
```

## API 路由

部署完成后，以下 API 路径将可用：

### Hub 服务
- `GET/POST /api/v1/hub/*` → hub-svc
- `GET/POST /api/v1/skills/*` → hub-svc
- `GET/POST /api/v1/memories/*` → hub-svc
- `GET/POST /api/v1/mcp-servers/*` → hub-svc

### 联邦学习服务
- `GET/POST /api/v1/federated/*` → federated-svc
- `GET/POST /api/v1/fl/*` → federated-svc
- `GET/POST /api/v1/fl-tasks/*` → federated-svc
- `GET/POST /api/v1/fl-clients/*` → federated-svc
- `GET/POST /api/v1/fl-models/*` → federated-svc

### C2M 服务
- `GET/POST /api/v1/c2m/*` → c2m-svc
- `GET/POST /api/v1/demands/*` → c2m-svc
- `GET/POST /api/v1/offers/*` → c2m-svc
- `GET/POST /api/v1/matches/*` → c2m-svc
- `GET/POST /api/v1/c2m-orders/*` → c2m-svc

### 广告引擎服务
- `GET/POST /api/v1/ad/*` → ad-svc
- `GET/POST /api/v1/ads/*` → ad-svc
- `GET/POST /api/v1/campaigns/*` → ad-svc
- `GET/POST /api/v1/rtb/*` → ad-svc
- `GET/POST /api/v1/ad-rewards/*` → ad-svc
- `GET/POST /api/v1/ad-targeting/*` → ad-svc

## 环境变量配置

确保以下环境变量已配置：

```bash
# 数据库
DATABASE_URL=postgresql://gaas:password@postgresql:5432/gaas
DB_HOST=postgresql
DB_PORT=5432
DB_USER=gaas
DB_PASSWORD=password
DB_NAME=gaas

# Redis
REDIS_URL=redis://redis:6379

# JWT
JWT_SECRET=your-jwt-secret

# 区块链 (C2M)
APTOS_NODE_URL=https://fullnode.mainnet.aptoslabs.com/v1
C2M_CONTRACT_ADDRESS=0x...

# 服务间调用 (Ad)
FEDERATED_SERVICE_URL=http://gaas-federated-svc:8080
HUB_SERVICE_URL=http://gaas-hub-svc:8080
C2M_SERVICE_URL=http://gaas-c2m-svc:8080

# 广告奖励配置
AD_REWARD_RATE_CPM=0.01
AD_REWARD_RATE_CPC=0.05
AD_REWARD_RATE_CPA=0.50
AD_USER_SHARE_PERCENTAGE=70
```

## 下一步

1. 创建 Dockerfile 用于构建镜像
2. 实现各服务的具体业务逻辑
3. 配置 CI/CD 流水线自动部署
4. 添加监控和告警

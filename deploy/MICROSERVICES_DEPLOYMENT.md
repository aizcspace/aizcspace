# GAAS Platform 微服务部署指南

## 概述

本项目已拆分为微服务架构，包含以下独立服务：

### 后端微服务

| 服务名 | 描述 | 端口 | 镜像 |
|--------|------|------|------|
| gateway | API 网关，路由和负载均衡 | 8080 | gaas/gateway:v1.0.0 |
| user-svc | 用户服务，认证和授权 | 8080 | gaas/user-svc:v1.0.0 |
| token-svc | 代币服务，AIZC/AIT 经济 | 8080 | gaas/token-svc:v1.0.0 |
| miner-svc | 矿工服务，AI TOKEN 套利 | 8080/8081 | gaas/miner-svc:v1.0.0 |
| marketplace-svc | 市场服务，资源交易 | 8080 | gaas/marketplace-svc:v1.0.0 |
| workflow-svc | 工作流服务，编排引擎 | 8080 | gaas/workflow-svc:v1.0.0 |

### 前端服务

| 服务名 | 描述 | 端口 | 镜像 |
|--------|------|------|------|
| frontend | Web 前端 | 8080 | gaas/frontend:v1.0.0 |

## 目录结构

```
deploy/
├── docker/                          # Dockerfile 目录
│   ├── gateway/Dockerfile
│   ├── user-svc/Dockerfile
│   ├── token-svc/Dockerfile
│   ├── miner-svc/Dockerfile
│   ├── marketplace-svc/Dockerfile
│   ├── workflow-svc/Dockerfile
│   └── frontend/Dockerfile
├── k8s/                             # Kubernetes 配置
│   ├── gateway/deployment.yaml
│   ├── user-svc/deployment.yaml
│   ├── token-svc/deployment.yaml
│   ├── miner-svc/deployment.yaml
│   ├── marketplace-svc/deployment.yaml
│   └── workflow-svc/deployment.yaml
├── build-microservices.sh           # 构建脚本
├── push-existing-images.sh          # 推送脚本
└── update-k8s-images.sh             # K8s 配置更新脚本
```

## 后端入口文件

微服务入口文件位于 `backend/cmd/` 目录：

```
backend/cmd/
├── gateway/main.go        # API 网关服务
├── user-svc/main.go       # 用户服务
├── token-svc/main.go      # 代币服务
├── miner-svc/main.go      # 矿工服务
├── marketplace-svc/main.go # 市场服务
└── workflow-svc/main.go   # 工作流服务
```

## 镜像仓库配置

### 本地仓库地址
- **Registry**: `https://registry.aizcspace.com`
- **命名空间**: `gaas`

### Docker 配置

在推送镜像前，需要在 Docker daemon 配置中添加 insecure-registries：

**Linux:**
编辑 `/etc/docker/daemon.json`:
```json
{
  "insecure-registries": ["https://registry.aizcspace.com"]
}
```

然后重启 Docker:
```bash
sudo systemctl restart docker
```

**Windows/Mac:**
在 Docker Desktop 设置中，找到 Docker Engine 配置，添加：
```json
{
  "insecure-registries": ["https://registry.aizcspace.com"]
}
```

## 构建和推送镜像

### 方法 1: 使用现有镜像（推荐）

如果已经有构建好的镜像，直接标记并推送：

```bash
./deploy/push-existing-images.sh
```

### 方法 2: 重新构建所有微服务

```bash
./deploy/build-microservices.sh
```

### 手动标记和推送

```bash
# 标记镜像
docker tag gaas-registry/platform/backend:v1.0.0 https://registry.aizcspace.com/gaas/gateway:v1.0.0
docker tag gaas-registry/platform/backend:v1.0.0 https://registry.aizcspace.com/gaas/user-svc:v1.0.0
docker tag gaas-registry/platform/backend:v1.0.0 https://registry.aizcspace.com/gaas/token-svc:v1.0.0
docker tag gaas-registry/platform/backend:v1.0.0 https://registry.aizcspace.com/gaas/miner-svc:v1.0.0
docker tag gaas-registry/platform/backend:v1.0.0 https://registry.aizcspace.com/gaas/marketplace-svc:v1.0.0
docker tag gaas-registry/platform/backend:v1.0.0 https://registry.aizcspace.com/gaas/workflow-svc:v1.0.0
docker tag gaas-registry/platform/frontend:v1.0.0 https://registry.aizcspace.com/gaas/frontend:v1.0.0

# 推送镜像
docker push https://registry.aizcspace.com/gaas/gateway:v1.0.0
docker push https://registry.aizcspace.com/gaas/user-svc:v1.0.0
docker push https://registry.aizcspace.com/gaas/token-svc:v1.0.0
docker push https://registry.aizcspace.com/gaas/miner-svc:v1.0.0
docker push https://registry.aizcspace.com/gaas/marketplace-svc:v1.0.0
docker push https://registry.aizcspace.com/gaas/workflow-svc:v1.0.0
docker push https://registry.aizcspace.com/gaas/frontend:v1.0.0
```

## Kubernetes 部署

### 更新 K8s 配置

运行脚本自动更新所有 deployment 文件：

```bash
./deploy/update-k8s-images.sh
```

### 部署到 Kubernetes

```bash
# 创建命名空间
kubectl create namespace gaas

# 部署所有服务
kubectl apply -f deploy/k8s/gateway/deployment.yaml
kubectl apply -f deploy/k8s/user-svc/deployment.yaml
kubectl apply -f deploy/k8s/token-svc/deployment.yaml
kubectl apply -f deploy/k8s/miner-svc/deployment.yaml
kubectl apply -f deploy/k8s/marketplace-svc/deployment.yaml
kubectl apply -f deploy/k8s/workflow-svc/deployment.yaml
```

### 验证部署

```bash
# 查看所有 Pod
kubectl get pods -n gaas

# 查看服务
kubectl get svc -n gaas

# 查看部署
kubectl get deployment -n gaas
```

## 服务间通信

在 Kubernetes 中，服务通过 Service DNS 名称通信：

```
gaas-gateway:8080
gaas-user-svc:8080
gaas-token-svc:8080
gaas-miner-svc:8080
gaas-marketplace-svc:8080
gaas-workflow-svc:8080
```

## 环境变量配置

每个服务需要以下环境变量：

### 通用配置
- `PORT`: 服务端口 (默认 8080)
- `LOG_LEVEL`: 日志级别 (info/debug)
- `DATABASE_URL`: PostgreSQL 连接字符串
- `REDIS_URL`: Redis 连接字符串

### 用户服务 (user-svc)
- `KEYCLOAK_URL`: Keycloak 地址
- `KEYCLOAK_REALM`: Keycloak Realm
- `KEYCLOAK_CLIENT_ID`: Keycloak Client ID
- `KEYCLOAK_CLIENT_SECRET`: Keycloak Client Secret
- `JWT_SECRET`: JWT 密钥

### 矿工服务 (miner-svc)
- `KUBECONFIG`: Kubernetes 配置文件路径
- `K8S_NAMESPACE`: 矿工命名空间
- `FRPS_SERVER`: FRP 服务器地址
- `FRPS_TOKEN`: FRP 令牌

### 市场服务 (marketplace-svc)
- `PLATFORM_WALLET_ADDRESS`: 平台钱包地址
- `APTOS_NODE_URL`: Aptos 节点 URL
- `AIZC_MODULE_ADDRESS`: AIZC 合约地址

## 健康检查

每个服务都提供以下健康检查端点：

- `GET /health` - 健康状态
- `GET /health/live` - 存活探针
- `GET /health/ready` - 就绪探针

## 监控和日志

### 查看日志
```bash
kubectl logs -f deployment/gaas-gateway -n gaas
kubectl logs -f deployment/gaas-user-svc -n gaas
kubectl logs -f deployment/gaas-miner-svc -n gaas
```

### Prometheus 监控
每个服务都暴露了 Prometheus 指标：
- 端口: 8080
- 路径: `/metrics`

## 故障排查

### 镜像拉取失败
1. 确认 Docker daemon 配置了 insecure-registries
2. 确认镜像已推送到仓库: `curl -sk https://registry.aizcspace.com/v2/gaas/gateway/tags/list`
3. 确认 K8s 节点可以访问仓库

### 服务启动失败
1. 检查环境变量配置
2. 检查数据库连接
3. 查看 Pod 日志: `kubectl logs <pod-name> -n gaas`

### 服务间通信失败
1. 确认 Service 已创建: `kubectl get svc -n gaas`
2. 确认 DNS 解析正常
3. 检查 NetworkPolicy 配置

## 扩展和升级

### 水平扩展
```bash
kubectl scale deployment gaas-gateway --replicas=5 -n gaas
```

### 滚动更新
```bash
kubectl set image deployment/gaas-gateway gateway=https://registry.aizcspace.com/gaas/gateway:v1.1.0 -n gaas
```

## 注意事项

1. 当前微服务使用同一个 backend 二进制文件，通过不同的入口文件启动
2. 每个服务独立运行，有自己的数据库连接和配置
3. 服务间通过 HTTP API 通信
4. 所有服务共享同一个代码库，但独立部署和扩展

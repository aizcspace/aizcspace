---
name: docker-build-push
name_zh: 容器镜像构建和推送
description: GAAS Platform 容器镜像构建和推送工作流。本地Go静态构建、打包Docker镜像、推送到 registry.aizcspace.com/gaas 仓库、更新K8S镜像地址的完整流程。
trigger:
  - "构建镜像"
  - "推送镜像"
  - "发布部署"
  - "docker build"
  - "k8s 更新镜像"
  - "部署到生产"
type: workflow
category: devops
steps:
  - build-go
  - build-docker
  - push-image
  - update-k8s
  - verify-deployment
---

# 容器镜像构建和推送工作流

## 概述

本工作流完成从 Go 代码到 K8S 部署的完整 CI/CD 流程：
1. **Go 静态构建** - 本地编译静态二进制文件
2. **Docker 打包** - 构建最小化镜像
3. **推送镜像** - 推送到私有仓库
4. **更新 K8S** - 修改 deployment 镜像地址
5. **验证部署** - 检查 Pod 状态

## 前置要求

- Docker 已安装并登录到 `registry.aizcspace.com`
- kubectl 已配置并连接到 K8S 集群
- 对 `registry.aizcspace.com/gaas` 仓库有写权限

## 完整工作流

### 步骤 1: Go 静态构建

```bash
#!/bin/bash
# build.sh - Go 静态构建脚本

set -e

APP_NAME=${APP_NAME:-"gaas-backend"}
VERSION=${VERSION:-$(git describe --tags --always --dirty)}
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

echo "🚀 开始构建 ${APP_NAME}:${VERSION}"

# 清理旧构建
rm -rf ./bin
mkdir -p ./bin

# 静态构建 Go 二进制文件
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags "-s -w \
        -X main.Version=${VERSION} \
        -X main.BuildTime=${BUILD_TIME} \
        -extldflags '-static'" \
    -o ./bin/${APP_NAME} \
    ./cmd/server/main.go

echo "✅ Go 静态构建完成: ./bin/${APP_NAME}"
ls -lh ./bin/${APP_NAME}
```

**关键参数说明：**
- `CGO_ENABLED=0` - 禁用 CGO，生成纯静态二进制文件
- `-s -w` - 移除符号表和调试信息，减小体积
- `-extldflags '-static'` - 静态链接所有依赖

### 步骤 2: Docker 镜像构建

```dockerfile
# Dockerfile.multi-stage
# 多阶段构建，生成最小化镜像

# 阶段1: 构建阶段（可选，如果本地已构建可跳过）
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/server/main.go

# 阶段2: 运行阶段 - 最小化镜像
FROM gcr.io/distroless/static:nonroot

# 从构建阶段复制二进制文件（或从本地 bin 目录）
COPY --from=builder /app/server /server
# 或者如果本地已构建：
# COPY ./bin/gaas-backend /server

# 非 root 用户运行
USER nonroot:nonroot

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/server", "health"] || exit 1

ENTRYPOINT ["/server"]
```

```bash
#!/bin/bash
# docker-build.sh

REGISTRY="registry.aizcspace.com"
REPO="gaas"
IMAGE_NAME=${IMAGE_NAME:-"gaas-backend"}
VERSION=${VERSION:-$(git describe --tags --always --dirty)}
FULL_IMAGE="${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"
LATEST_IMAGE="${REGISTRY}/${REPO}/${IMAGE_NAME}:latest"

echo "🐳 构建 Docker 镜像..."
echo "   镜像: ${FULL_IMAGE}"

# 构建镜像
docker build \
    -f Dockerfile.multi-stage \
    -t ${FULL_IMAGE} \
    -t ${LATEST_IMAGE} \
    --build-arg VERSION=${VERSION} \
    .

echo "✅ Docker 镜像构建完成"
docker images | grep ${IMAGE_NAME}
```

### 步骤 3: 推送镜像到仓库

```bash
#!/bin/bash
# push-image.sh

REGISTRY="registry.aizcspace.com"
REPO="gaas"
IMAGE_NAME=${IMAGE_NAME:-"gaas-backend"}
VERSION=${VERSION:-$(git describe --tags --always --dirty)}
FULL_IMAGE="${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"
LATEST_IMAGE="${REGISTRY}/${REPO}/${IMAGE_NAME}:latest"

echo "📤 推送镜像到 ${REGISTRY}..."

# 检查是否已登录
if ! docker info | grep -q "Username"; then
    echo "❌ 未登录到 Docker Registry"
    echo "请先执行: docker login ${REGISTRY}"
    exit 1
fi

# 推送镜像
echo "   推送: ${FULL_IMAGE}"
docker push ${FULL_IMAGE}

echo "   推送: ${LATEST_IMAGE}"
docker push ${LATEST_IMAGE}

echo "✅ 镜像推送完成"
```

### 步骤 4: 更新 K8S 镜像地址

```bash
#!/bin/bash
# update-k8s.sh

NAMESPACE=${NAMESPACE:-"gaas"}
DEPLOYMENT_NAME=${DEPLOYMENT_NAME:-"gaas-backend"}
REGISTRY="registry.aizcspace.com"
REPO="gaas"
IMAGE_NAME=${IMAGE_NAME:-"gaas-backend"}
VERSION=${VERSION:-$(git describe --tags --always --dirty)}
FULL_IMAGE="${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"

echo "☸️  更新 K8S Deployment..."
echo "   Namespace: ${NAMESPACE}"
echo "   Deployment: ${DEPLOYMENT_NAME}"
echo "   新镜像: ${FULL_IMAGE}"

# 设置镜像
kubectl set image deployment/${DEPLOYMENT_NAME} \
    ${DEPLOYMENT_NAME}=${FULL_IMAGE} \
    -n ${NAMESPACE}

# 记录变更
kubectl annotate deployment/${DEPLOYMENT_NAME} \
    -n ${NAMESPACE} \
    kubernetes.io/change-cause="Update to ${VERSION}" \
    --overwrite

echo "✅ K8S 镜像地址更新完成"
```

**对应的 K8S Deployment 配置示例：**

```yaml
# k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gaas-backend
  namespace: gaas
  labels:
    app: gaas-backend
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: gaas-backend
  template:
    metadata:
      labels:
        app: gaas-backend
    spec:
      imagePullSecrets:
        - name: regcred  # Docker registry 凭证
      containers:
        - name: gaas-backend
          image: registry.aizcspace.com/gaas/gaas-backend:latest
          imagePullPolicy: Always
          ports:
            - containerPort: 8080
              name: http
          resources:
            requests:
              memory: "256Mi"
              cpu: "250m"
            limits:
              memory: "512Mi"
              cpu: "500m"
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 30
          readinessProbe:
            httpGet:
              path: /ready
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 10
```

### 步骤 5: 验证部署

```bash
#!/bin/bash
# verify-deployment.sh

NAMESPACE=${NAMESPACE:-"gaas"}
DEPLOYMENT_NAME=${DEPLOYMENT_NAME:-"gaas-backend"}
TIMEOUT=${TIMEOUT:-300}

echo "🔍 验证部署状态..."

# 等待滚动更新完成
echo "   等待滚动更新完成 (timeout: ${TIMEOUT}s)..."
kubectl rollout status deployment/${DEPLOYMENT_NAME} \
    -n ${NAMESPACE} \
    --timeout=${TIMEOUT}s

if [ $? -ne 0 ]; then
    echo "❌ 部署失败或超时"
    echo "   Pod 状态:"
    kubectl get pods -n ${NAMESPACE} -l app=${DEPLOYMENT_NAME}
    echo ""
    echo "   Pod 事件:"
    kubectl describe pods -n ${NAMESPACE} -l app=${DEPLOYMENT_NAME} | grep -A 10 Events
    exit 1
fi

echo ""
echo "✅ 部署验证成功！"
echo ""
echo "📊 当前 Pod 状态:"
kubectl get pods -n ${NAMESPACE} -l app=${DEPLOYMENT_NAME}

echo ""
echo "📝 Deployment 信息:"
kubectl get deployment ${DEPLOYMENT_NAME} -n ${NAMESPACE}
```

## 一键执行脚本

```bash
#!/bin/bash
# deploy.sh - 完整部署工作流

set -e

# 配置
APP_NAME="gaas-backend"
NAMESPACE="gaas"
DEPLOYMENT_NAME="gaas-backend"
REGISTRY="registry.aizcspace.com"
REPO="gaas"

# 获取版本号
if [ -z "$VERSION" ]; then
    VERSION=$(git describe --tags --always --dirty)
fi

echo "=========================================="
echo "🚀 GAAS Platform 部署工作流"
echo "=========================================="
echo "   应用: ${APP_NAME}"
echo "   版本: ${VERSION}"
echo "   仓库: ${REGISTRY}/${REPO}"
echo "   K8S命名空间: ${NAMESPACE}"
echo "=========================================="
echo ""

# 步骤1: Go 静态构建
echo "📦 步骤 1/5: Go 静态构建..."
./scripts/build.sh

# 步骤2: Docker 构建
echo ""
echo "🐳 步骤 2/5: Docker 镜像构建..."
./scripts/docker-build.sh

# 步骤3: 推送镜像
echo ""
echo "📤 步骤 3/5: 推送镜像..."
./scripts/push-image.sh

# 步骤4: 更新 K8S
echo ""
echo "☸️  步骤 4/5: 更新 K8S 镜像..."
./scripts/update-k8s.sh

# 步骤5: 验证部署
echo ""
echo "🔍 步骤 5/5: 验证部署..."
./scripts/verify-deployment.sh

echo ""
echo "=========================================="
echo "✅ 部署完成！"
echo "=========================================="
echo "   镜像: ${REGISTRY}/${REPO}/${APP_NAME}:${VERSION}"
echo "   部署: ${NAMESPACE}/${DEPLOYMENT_NAME}"
echo "=========================================="
```

## 快捷命令

在 CLAUDE 中可以直接使用：

```bash
# 执行完整部署流程
/skill docker-build-push

# 或逐步执行
@gaas-devops 帮我构建并推送镜像
@gaas-devops 更新 K8S 镜像地址
@gaas-devops 验证部署状态
```

## 故障排查

### 1. 镜像推送失败
```bash
# 检查登录状态
docker info | grep Registry

# 重新登录
docker login registry.aizcspace.com
```

### 2. K8S 镜像拉取失败
```bash
# 检查 imagePullSecret
kubectl get secret regcred -n gaas -o yaml

# 查看 Pod 事件
kubectl describe pod <pod-name> -n gaas
```

### 3. 滚动更新卡住
```bash
# 查看滚动更新状态
kubectl rollout status deployment/gaas-backend -n gaas

# 回滚到上一个版本
kubectl rollout undo deployment/gaas-backend -n gaas
```

## 最佳实践

1. **版本标签** - 始终使用具体的版本号，避免使用 `:latest`
2. **健康检查** - 配置 liveness 和 readiness 探针
3. **零停机部署** - 使用 RollingUpdate 策略
4. **资源限制** - 设置合理的 resources requests/limits
5. **多环境配置** - 使用 Kustomize 管理不同环境配置

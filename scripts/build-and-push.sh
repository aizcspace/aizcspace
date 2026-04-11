#!/bin/bash
# build-and-push.sh - GAAS Platform 镜像构建和推送脚本
# 推送到 registry.aizcspace.com/gaas

set -e

# 配置
REGISTRY="registry.aizcspace.com"
REPO="gaas"
IMAGE_NAME=${1:-"gaas-backend"}
VERSION=${2:-$(git describe --tags --always --dirty 2>/dev/null || echo "latest")}
NAMESPACE=${NAMESPACE:-"gaas"}
DEPLOYMENT=${DEPLOYMENT:-"gaas-backend"}

echo "=========================================="
echo "🚀 GAAS Platform 部署工作流"
echo "=========================================="
echo "   应用: ${IMAGE_NAME}"
echo "   版本: ${VERSION}"
echo "   仓库: ${REGISTRY}/${REPO}"
echo "   K8S命名空间: ${NAMESPACE}"
echo "=========================================="
echo ""

# 检查 Docker 登录状态
if ! docker info | grep -q "Username"; then
    echo "❌ 未登录到 Docker Registry"
    echo "请先执行: docker login ${REGISTRY}"
    exit 1
fi

# 步骤1: Go 静态构建
echo "📦 步骤1: Go 静态构建..."
echo "   CGO_ENABLED=0 GOOS=linux go build..."

if [ ! -f "./cmd/server/main.go" ]; then
    echo "❌ 未找到 ./cmd/server/main.go"
    echo "请确保在项目根目录执行此脚本"
    exit 1
fi

mkdir -p ./bin
CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-s -w -extldflags '-static'" \
    -o ./bin/${IMAGE_NAME} \
    ./cmd/server/main.go

echo "✅ Go 静态构建完成"
ls -lh ./bin/${IMAGE_NAME}

# 步骤2: Docker 构建
echo ""
echo "🐳 步骤2: Docker 镜像构建..."

if [ ! -f "Dockerfile" ]; then
    echo "⚠️  未找到 Dockerfile，使用默认配置创建..."
    cat > Dockerfile << 'EOF'
FROM gcr.io/distroless/static:nonroot
COPY ./bin/gaas-backend /server
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/server"]
EOF
fi

docker build \
    -t ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION} \
    -t ${REGISTRY}/${REPO}/${IMAGE_NAME}:latest \
    .

echo "✅ Docker 镜像构建完成"
docker images | grep "${REPO}/${IMAGE_NAME}" | head -5

# 步骤3: 推送镜像
echo ""
echo "📤 步骤3: 推送镜像到 ${REGISTRY}..."

echo "   推送: ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"
docker push ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}

echo "   推送: ${REGISTRY}/${REPO}/${IMAGE_NAME}:latest"
docker push ${REGISTRY}/${REPO}/${IMAGE_NAME}:latest

echo "✅ 镜像推送完成"

# 步骤4: 更新 K8S (可选)
echo ""
echo "☸️  步骤4: 更新 K8S Deployment..."

if command -v kubectl &> /dev/null; then
    echo "   更新 Deployment: ${DEPLOYMENT}"
    echo "   命名空间: ${NAMESPACE}"
    echo "   新镜像: ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"

    kubectl set image deployment/${DEPLOYMENT} \
        ${DEPLOYMENT}=${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION} \
        -n ${NAMESPACE}

    kubectl annotate deployment/${DEPLOYMENT} \
        -n ${NAMESPACE} \
        kubernetes.io/change-cause="Update to ${VERSION}" \
        --overwrite

    echo ""
    echo "   等待滚动更新完成..."
    kubectl rollout status deployment/${DEPLOYMENT} -n ${NAMESPACE} --timeout=300s

    echo "✅ K8S 更新完成"
    echo ""
    echo "📊 当前 Pod 状态:"
    kubectl get pods -n ${NAMESPACE} -l app=${DEPLOYMENT}
else
    echo "⚠️  kubectl 未安装，跳过 K8S 更新"
    echo "   手动更新命令:"
    echo "   kubectl set image deployment/${DEPLOYMENT} ${DEPLOYMENT}=${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION} -n ${NAMESPACE}"
fi

echo ""
echo "=========================================="
echo "🎉 部署完成！"
echo "=========================================="
echo "   镜像: ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"
echo "   部署: ${NAMESPACE}/${DEPLOYMENT}"
echo "=========================================="

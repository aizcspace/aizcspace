#!/bin/bash
# GAAS Platform 微服务构建和推送脚本
# 构建所有微服务镜像并推送到 10.54.0.2:5000

set -e

# 配置
LOCAL_REGISTRY="https://registry.aizcspace.com"
VERSION=${VERSION:-"v1.0.0"}
BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)

echo "========================================"
echo "GAAS Platform 微服务镜像构建"
echo "========================================"
echo "目标仓库: $LOCAL_REGISTRY"
echo "版本: $VERSION"
echo "构建时间: $BUILD_DATE"
echo "========================================"

# 微服务列表
MICROSERVICES=(
    "gateway"
    "user-svc"
    "token-svc"
    "miner-svc"
    "marketplace-svc"
    "workflow-svc"
)

# 前端服务
FRONTEND_SERVICES=(
    "frontend"
)

# 构建函数
build_and_push() {
    local service=$1
    local dockerfile=$2

    echo ""
    echo "----------------------------------------"
    echo "构建服务: $service"
    echo "----------------------------------------"

    # 构建镜像
    echo "正在构建..."
    docker build \
        -t "$LOCAL_REGISTRY/gaas/$service:$VERSION" \
        -t "$LOCAL_REGISTRY/gaas/$service:latest" \
        -f "$dockerfile" \
        --build-arg VERSION="$VERSION" \
        --build-arg BUILD_DATE="$BUILD_DATE" \
        .

    # 推送镜像
    echo "推送到 $LOCAL_REGISTRY/gaas/$service:$VERSION..."
    docker push "$LOCAL_REGISTRY/gaas/$service:$VERSION"
    docker push "$LOCAL_REGISTRY/gaas/$service:latest"

    echo "✓ $service 构建并推送完成"
}

# 检查仓库连通性
echo ""
echo "检查仓库连通性..."
if ! curl -s "http://$LOCAL_REGISTRY/v2/" > /dev/null 2>&1; then
    echo "⚠️  警告: 无法通过 HTTP 连接到仓库"
    echo "请确保 Docker daemon 配置了 insecure-registries: [\"$LOCAL_REGISTRY\"]"
fi

# 构建微服务
echo ""
echo "========================================"
echo "构建后端微服务..."
echo "========================================"

for service in "${MICROSERVICES[@]}"; do
    build_and_push "$service" "deploy/docker/$service/Dockerfile"
done

# 构建前端
echo ""
echo "========================================"
echo "构建前端服务..."
echo "========================================"

for service in "${FRONTEND_SERVICES[@]}"; do
    build_and_push "$service" "deploy/docker/$service/Dockerfile"
done

echo ""
echo "========================================"
echo "所有服务构建完成！"
echo "========================================"
echo ""
echo "镜像列表:"
echo ""
echo "后端微服务:"
for service in "${MICROSERVICES[@]}"; do
    echo "  - $LOCAL_REGISTRY/gaas/$service:$VERSION"
done
echo ""
echo "前端服务:"
for service in "${FRONTEND_SERVICES[@]}"; do
    echo "  - $LOCAL_REGISTRY/gaas/$service:$VERSION"
done
echo ""

# 验证推送结果
echo "验证推送结果..."
echo ""
curl -s "http://$LOCAL_REGISTRY/v2/gaas/gateway/tags/list" | head -c 200 || echo "验证失败"

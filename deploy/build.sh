#!/bin/bash
# GAAS Platform 构建脚本

set -e

# 配置
REGISTRY=${REGISTRY:-"gaas-registry/platform"}
VERSION=${VERSION:-"v1.0.0"}
BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)

echo "========================================"
echo "GAAS Platform 镜像构建"
echo "========================================"
echo "Registry: $REGISTRY"
echo "Version: $VERSION"
echo "Build Date: $BUILD_DATE"
echo "========================================"

# 服务列表
SERVICES=(
    "gateway"
    "user-svc"
    "token-svc"
    "miner-svc"
    "marketplace-svc"
    "workflow-svc"
)

# 构建函数
build_service() {
    local service=$1
    echo ""
    echo "----------------------------------------"
    echo "Building $service..."
    echo "----------------------------------------"

    docker build \
        -t $REGISTRY/$service:$VERSION \
        -f deploy/docker/$service/Dockerfile \
        --build-arg VERSION=$VERSION \
        --build-arg BUILD_DATE=$BUILD_DATE \
        .

    echo "Pushing $REGISTRY/$service:$VERSION..."
    docker push $REGISTRY/$service:$VERSION

    # 同时标记为 latest
    docker tag $REGISTRY/$service:$VERSION $REGISTRY/$service:latest
    docker push $REGISTRY/$service:latest

    echo "✓ $service 构建完成"
}

# 并行构建
for service in "${SERVICES[@]}"; do
    build_service $service &
done

# 等待所有构建完成
wait

echo ""
echo "========================================"
echo "所有服务构建完成！"
echo "========================================"
echo ""
echo "镜像列表:"
for service in "${SERVICES[@]}"; do
    echo "  - $REGISTRY/$service:$VERSION"
done

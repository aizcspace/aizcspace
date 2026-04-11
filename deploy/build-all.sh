#!/bin/bash
# GAAS Platform 完整构建脚本
# 构建所有服务镜像

set -e

# 配置
REGISTRY=${REGISTRY:-"gaas-registry/platform"}
VERSION=${VERSION:-"v1.0.0"}
BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)

echo "========================================"
echo "GAAS Platform 完整镜像构建"
echo "========================================"
echo "Registry: $REGISTRY"
echo "Version: $VERSION"
echo "Build Date: $BUILD_DATE"
echo "========================================"

# 核心后端服务
CORE_SERVICES=(
    "gateway"
    "user-svc"
    "token-svc"
    "miner-svc"
    "marketplace-svc"
    "workflow-svc"
)

# AI 基础设施
AI_SERVICES=(
    "bifrost"
    "deerflow"
)

# 前端与边缘
FRONTEND_SERVICES=(
    "frontend"
    "frpc"
)

# 构建函数
build_image() {
    local service=$1
    local dockerfile=$2

    echo ""
    echo "----------------------------------------"
    echo "Building $service..."
    echo "----------------------------------------"

    docker build \
        -t $REGISTRY/$service:$VERSION \
        -f $dockerfile \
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

# 并行构建核心服务
echo ""
echo "========================================"
echo "构建核心后端服务..."
echo "========================================"

for service in "${CORE_SERVICES[@]}"; do
    build_image $service "deploy/docker/$service/Dockerfile" &
done

# 等待核心服务构建完成
wait

# 构建 AI 服务
echo ""
echo "========================================"
echo "构建 AI 基础设施..."
echo "========================================"

for service in "${AI_SERVICES[@]}"; do
    build_image $service "deploy/docker/$service/Dockerfile" &
done

# 等待 AI 服务构建完成
wait

# 构建前端与边缘服务
echo ""
echo "========================================"
echo "构建前端与边缘组件..."
echo "========================================"

for service in "${FRONTEND_SERVICES[@]}"; do
    build_image $service "deploy/docker/$service/Dockerfile" &
done

# 等待所有构建完成
wait

echo ""
echo "========================================"
echo "所有服务构建完成！"
echo "========================================"
echo ""
echo "镜像列表:"
echo ""
echo "核心后端服务:"
for service in "${CORE_SERVICES[@]}"; do
    echo "  - $REGISTRY/$service:$VERSION"
done
echo ""
echo "AI 基础设施:"
for service in "${AI_SERVICES[@]}"; do
    echo "  - $REGISTRY/$service:$VERSION"
done
echo ""
echo "前端与边缘:"
for service in "${FRONTEND_SERVICES[@]}"; do
    echo "  - $REGISTRY/$service:$VERSION"
done
echo ""

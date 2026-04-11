#!/bin/bash
# 推送已存在的镜像到本地仓库 10.54.0.2:5000

set -e

LOCAL_REGISTRY="https://registry.aizcspace.com"
VERSION="v1.0.0"

echo "========================================"
echo "推送现有镜像到本地仓库"
echo "========================================"
echo "目标仓库: $LOCAL_REGISTRY"
echo "========================================"

# 定义镜像映射
# 格式: "源镜像 目标服务名"
IMAGE_MAPPINGS=(
    "gaas-registry/platform/frontend:v1.0.0 frontend"
    "gaas-registry/platform/backend:v1.0.0 backend"
    "gaas-registry/platform/backend:v1.0.0 gateway"
    "gaas-registry/platform/backend:v1.0.0 user-svc"
    "gaas-registry/platform/backend:v1.0.0 token-svc"
    "gaas-registry/platform/backend:v1.0.0 miner-svc"
    "gaas-registry/platform/backend:v1.0.0 marketplace-svc"
    "gaas-registry/platform/backend:v1.0.0 workflow-svc"
)

echo ""
echo "开始标记和推送镜像..."
echo ""

for mapping in "${IMAGE_MAPPINGS[@]}"; do
    read -r source_image service_name <<< "$mapping"

    echo "----------------------------------------"
    echo "服务: $service_name"
    echo "源镜像: $source_image"

    # 检查源镜像是否存在
    if ! docker images "$source_image" --format "{{.Repository}}:{{.Tag}}" | grep -q "$source_image"; then
        echo "⚠️  源镜像不存在，尝试使用替代镜像..."
        # 尝试其他可能的镜像名
        if docker images "gaas-backend:latest" --format "{{.Repository}}" | grep -q "gaas-backend"; then
            source_image="gaas-backend:latest"
        elif docker images "gaas-platform-backend:latest" --format "{{.Repository}}" | grep -q "gaas-platform-backend"; then
            source_image="gaas-platform-backend:latest"
        else
            echo "❌ 未找到可用的替代镜像，跳过"
            continue
        fi
        echo "使用替代镜像: $source_image"
    fi

    # 标记镜像
    target_image="$LOCAL_REGISTRY/gaas/$service_name:$VERSION"
    target_latest="$LOCAL_REGISTRY/gaas/$service_name:latest"

    echo "标记: $source_image -> $target_image"
    docker tag "$source_image" "$target_image"
    docker tag "$source_image" "$target_latest"

    # 推送镜像
    echo "推送 $target_image..."
    if docker push "$target_image" 2>/dev/null; then
        echo "✓ 推送成功"
    else
        echo "⚠️  推送失败 (可能是仓库未配置 insecure-registries)"
    fi

    echo "推送 $target_latest..."
    if docker push "$target_latest" 2>/dev/null; then
        echo "✓ 推送成功"
    else
        echo "⚠️  推送失败"
    fi

done

echo ""
echo "========================================"
echo "镜像推送完成！"
echo "========================================"
echo ""
echo "已推送的镜像:"
docker images "$LOCAL_REGISTRY/gaas/*" --format "table {{.Repository}}\t{{.Tag}}\t{{.Size}}" 2>/dev/null || echo "无法列出镜像"

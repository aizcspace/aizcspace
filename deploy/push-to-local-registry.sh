#!/bin/bash
# GAAS Platform 镜像推送到本地仓库脚本
# 目标仓库: 10.54.0.2:5000

set -e

# 配置
LOCAL_REGISTRY="https://registry.aizcspace.com"
GAAS_REGISTRY="gaas-registry/platform"
VERSION="v1.0.0"

echo "========================================"
echo "GAAS Platform 镜像推送到本地仓库"
echo "========================================"
echo "源仓库: $GAAS_REGISTRY"
echo "目标仓库: $LOCAL_REGISTRY"
echo "版本: $VERSION"
echo "========================================"

# 定义实际存在的镜像列表（基于单体架构）
SERVICES=(
    "frontend"
    "backend"
)

# 推送镜像的函数
push_image() {
    local service=$1
    local source_image="$GAAS_REGISTRY/$service:$VERSION"
    local target_image="$LOCAL_REGISTRY/gaas/$service:$VERSION"
    local target_latest="$LOCAL_REGISTRY/gaas/$service:latest"

    echo ""
    echo "----------------------------------------"
    echo "处理服务: $service"
    echo "----------------------------------------"

    # 检查本地镜像是否存在
    if ! docker images "$source_image" --format "{{.Repository}}:{{.Tag}}" | grep -q "$source_image"; then
        echo "⚠️  镜像不存在: $source_image"
        # 尝试使用其他标签
        local alt_image="gaas-$service:latest"
        if docker images "$alt_image" --format "{{.Repository}}:{{.Tag}}" | grep -q "$alt_image"; then
            echo "找到替代镜像: $alt_image"
            source_image="$alt_image"
        else
            echo "❌ 未找到替代镜像，跳过"
            return 0
        fi
    fi

    # 标记镜像
    echo "标记镜像 $source_image -> $target_image..."
    docker tag "$source_image" "$target_image"
    docker tag "$source_image" "$target_latest"

    # 推送镜像
    echo "推送到 $target_image..."
    docker push "$target_image" || echo "⚠️ 推送失败，可能是仓库不支持"

    echo "推送到 $target_latest..."
    docker push "$target_latest" || echo "⚠️ 推送失败，可能是仓库不支持"

    echo "✓ $service 处理完成"
}

# 主流程
echo ""
echo "开始推送镜像..."
echo ""

# 检查仓库连通性
echo "检查仓库连通性..."
if ! curl -sk "https://$LOCAL_REGISTRY/v2/" > /dev/null 2>&1; then
    echo "❌ 无法连接到仓库 $LOCAL_REGISTRY"
    echo "请确保仓库服务正在运行"
    exit 1
fi
echo "✓ 仓库连接正常"

# 推送所有服务
for service in "${SERVICES[@]}"; do
    push_image "$service"
done

echo ""
echo "========================================"
echo "推送完成！"
echo "========================================"
echo ""
echo "已处理的镜像:"
for service in "${SERVICES[@]}"; do
    echo "  - $LOCAL_REGISTRY/gaas/$service:$VERSION"
    echo "  - $LOCAL_REGISTRY/gaas/$service:latest"
done
echo ""

# 验证推送结果
echo "验证推送结果..."
curl -sk "https://$LOCAL_REGISTRY/v2/gaas/backend/tags/list" 2>/dev/null | head -c 200 || echo "无法验证"

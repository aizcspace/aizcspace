#!/bin/bash
# 更新 K8s 部署配置使用本地仓库镜像
# 目标仓库: 10.54.0.2:5000
# 注意: 当前使用单体架构，所有服务使用同一个 backend 镜像

set -e

LOCAL_REGISTRY="https://registry.aizcspace.com"
GAAS_REGISTRY="gaas-registry/platform"
K8S_DIR="deploy/k8s"

echo "========================================"
echo "更新 K8s 部署配置"
echo "========================================"
echo "镜像仓库: $LOCAL_REGISTRY"
echo "注意: 使用单体 backend 镜像"
echo "========================================"

# 更新单个 deployment 文件的函数
update_deployment() {
    local file=$1
    local service=$2

    if [ ! -f "$file" ]; then
        echo "⚠️  文件不存在: $file"
        return 0
    fi

    echo ""
    echo "更新: $file"

    # 使用 sed 替换镜像地址
    # 从 gaas-registry/platform/xxx:version 替换为 10.54.0.2:5000/gaas/backend:version
    sed -i "s|image: $GAAS_REGISTRY/$service:v1.0.0|image: $LOCAL_REGISTRY/gaas/backend:v1.0.0|g" "$file"
    sed -i "s|image: $GAAS_REGISTRY/$service:latest|image: $LOCAL_REGISTRY/gaas/backend:latest|g" "$file"

    # 同时更新 imagePullPolicy
    sed -i 's|imagePullPolicy: Always|imagePullPolicy: IfNotPresent|g' "$file"

    echo "✓ 已更新 $file"
}

# 更新所有 deployment 文件
echo ""
echo "开始更新 deployment 文件..."

# Gateway - 使用 backend 镜像
update_deployment "$K8S_DIR/gateway/deployment.yaml" "gateway"

# User Service - 使用 backend 镜像
update_deployment "$K8S_DIR/user-svc/deployment.yaml" "user-svc"

# Token Service - 使用 backend 镜像
update_deployment "$K8S_DIR/token-svc/deployment.yaml" "token-svc"

# Miner Service - 使用 backend 镜像
update_deployment "$K8S_DIR/miner-svc/deployment.yaml" "miner-svc"

# Marketplace Service - 使用 backend 镜像
update_deployment "$K8S_DIR/marketplace-svc/deployment.yaml" "marketplace-svc"

# Workflow Service - 使用 backend 镜像
update_deployment "$K8S_DIR/workflow-svc/deployment.yaml" "workflow-svc"

# Base deployment (backend/frontend)
if [ -f "$K8S_DIR/base/deployment.yaml" ]; then
    echo ""
    echo "更新: $K8S_DIR/base/deployment.yaml"
    sed -i "s|image: gaas-platform/|image: $LOCAL_REGISTRY/gaas/|g" "$K8S_DIR/base/deployment.yaml"
    sed -i "s|image: $GAAS_REGISTRY/|image: $LOCAL_REGISTRY/gaas/|g" "$K8S_DIR/base/deployment.yaml"
    sed -i 's|imagePullPolicy: Always|imagePullPolicy: IfNotPresent|g' "$K8S_DIR/base/deployment.yaml"
    echo "✓ 已更新 base/deployment.yaml"
fi

echo ""
echo "========================================"
echo "更新完成！"
echo "========================================"
echo ""
echo "所有 K8s 部署配置已更新为使用本地仓库镜像:"
echo "  - $LOCAL_REGISTRY/gaas/backend:v1.0.0 (所有后端服务)"
echo ""
echo "imagePullPolicy 已更新为 IfNotPresent"
echo ""

# 显示更新后的镜像引用
echo "验证更新结果..."
echo ""
grep -r "image: $LOCAL_REGISTRY" $K8S_DIR --include="*.yaml" 2>/dev/null || echo "未找到更新的镜像引用"

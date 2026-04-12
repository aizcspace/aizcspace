#!/bin/bash
# K8S 镜像标签更新脚本
# 用法: ./update-k8s-images.sh <image-tag>

set -e

TAG="${1:-latest}"
REGISTRY="registry.aizcspace.com"
NAMESPACE="gaas"

echo "========================================"
echo "更新 K8S 镜像标签"
echo "========================================"
echo "新镜像标签: $TAG"
echo ""

# 更新 Gateway
echo "更新 Gateway..."
kubectl set image deployment/gaas-gateway gateway=$REGISTRY/$NAMESPACE/gaas-gateway:$TAG -n gaas-platform

# 更新 Token Service
echo "更新 Token Service..."
kubectl set image deployment/gaas-token-svc token-svc=$REGISTRY/$NAMESPACE/token-svc:$TAG -n gaas-platform

# 更新 Marketplace Service
echo "更新 Marketplace Service..."
kubectl set image deployment/gaas-marketplace-svc marketplace-svc=$REGISTRY/$NAMESPACE/marketplace-svc:$TAG -n gaas-platform

# 更新 Frontend (如果存在)
if kubectl get deployment gaas-frontend -n gaas-platform > /dev/null 2>&1; then
    echo "更新 Frontend..."
    kubectl set image deployment/gaas-frontend frontend=$REGISTRY/$NAMESPACE/gaas-platform-frontend:$TAG -n gaas-platform
fi

echo ""
echo "等待滚动更新完成..."
kubectl rollout status deployment/gaas-gateway -n gaas-platform --timeout=300s
kubectl rollout status deployment/gaas-token-svc -n gaas-platform --timeout=300s
kubectl rollout status deployment/gaas-marketplace-svc -n gaas-platform --timeout=300s

if kubectl get deployment gaas-frontend -n gaas-platform > /dev/null 2>&1; then
    kubectl rollout status deployment/gaas-frontend -n gaas-platform --timeout=300s
fi

echo ""
echo "========================================"
echo "K8S 镜像更新完成!"
echo "========================================"

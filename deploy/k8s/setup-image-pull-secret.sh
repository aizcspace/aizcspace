#!/bin/bash
# Setup Image Pull Secret for Private Registry
# 配置私有镜像仓库的拉取密钥

set -e

NAMESPACE="gaas-platform"
SECRET_NAME="gaas-registry-secret"
REGISTRY_URL="registry.aizcspace.com"

echo "======================================"
echo "Setup Image Pull Secret"
echo "======================================"
echo ""
echo "Namespace: $NAMESPACE"
echo "Registry: $REGISTRY_URL"
echo ""

# 检查参数
if [ -z "$1" ] || [ -z "$2" ]; then
    echo "用法: $0 <用户名> <密码>"
    echo "示例: $0 admin password123"
    echo ""
    echo "或者设置环境变量:"
    echo "  export REGISTRY_USER=admin"
    echo "  export REGISTRY_PASS=password123"
    echo "  $0"
    exit 1
fi

REGISTRY_USER="${1:-$REGISTRY_USER}"
REGISTRY_PASS="${2:-$REGISTRY_PASS}"

if [ -z "$REGISTRY_USER" ] || [ -z "$REGISTRY_PASS" ]; then
    echo "错误: 需要提供registry用户名和密码"
    exit 1
fi

echo "创建docker-registry secret..."
kubectl create secret docker-registry $SECRET_NAME \
    --docker-server=$REGISTRY_URL \
    --docker-username=$REGISTRY_USER \
    --docker-password=$REGISTRY_PASS \
    --docker-email=admin@aizcspace.com \
    -n $NAMESPACE \
    --dry-run=client -o yaml | kubectl apply -f -

echo "✓ Secret created: $SECRET_NAME"
echo ""

# 更新service accounts使用imagePullSecret
echo "更新Service Accounts..."

for sa in gaas-project-svc gaas-workspace-svc gaas-billing-svc gaas-admin-svc; do
    if kubectl get serviceaccount $sa -n $NAMESPACE > /dev/null 2>&1; then
        echo "  更新: $sa"
        kubectl patch serviceaccount $sa -n $NAMESPACE -p "{\"imagePullSecrets\": [{\"name\": \"$SECRET_NAME\"}]}"
    fi
done

echo ""
echo "======================================"
echo "Setup Complete!"
echo "======================================"
echo ""
echo "重新部署Pod以应用新的imagePullSecret:"
echo "  kubectl rollout restart deployment gaas-project-svc -n $NAMESPACE"
echo "  kubectl rollout restart deployment gaas-workspace-svc -n $NAMESPACE"
echo "  kubectl rollout restart deployment gaas-billing-svc -n $NAMESPACE"
echo "  kubectl rollout restart deployment gaas-admin-svc -n $NAMESPACE"
echo ""

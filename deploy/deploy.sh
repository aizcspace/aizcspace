#!/bin/bash
# GAAS Platform 部署脚本

set -e

NAMESPACE=${NAMESPACE:-"gaas"}
RELEASE_NAME=${RELEASE_NAME:-"gaas-platform"}
VALUES_FILE=${VALUES_FILE:-"deploy/helm/gaas-platform/values.yaml"}

echo "========================================"
echo "GAAS Platform 部署"
echo "========================================"
echo "Namespace: $NAMESPACE"
echo "Release: $RELEASE_NAME"
echo "Values: $VALUES_FILE"
echo "========================================"

# 检查 helm
if ! command -v helm &> /dev/null; then
    echo "错误: Helm 未安装"
    exit 1
fi

# 检查 kubectl
if ! command -v kubectl &> /dev/null; then
    echo "错误: kubectl 未安装"
    exit 1
fi

# 创建命名空间
echo ""
echo "创建命名空间..."
kubectl create namespace $NAMESPACE --dry-run=client -o yaml | kubectl apply -f -

# 添加 Helm 仓库
echo ""
echo "添加 Helm 仓库..."
helm repo add bitnami https://charts.bitnami.com/bitnami 2>/dev/null || true
helm repo add nats https://nats-io.github.io/k8s/helm/charts/ 2>/dev/null || true
helm repo update

# 安装/升级 Chart
echo ""
echo "部署 GAAS Platform..."
if helm list -n $NAMESPACE | grep -q $RELEASE_NAME; then
    echo "升级现有部署..."
    helm upgrade $RELEASE_NAME deploy/helm/gaas-platform \
        --namespace $NAMESPACE \
        --values $VALUES_FILE \
        --wait \
        --timeout 10m
else
    echo "新部署..."
    helm install $RELEASE_NAME deploy/helm/gaas-platform \
        --namespace $NAMESPACE \
        --values $VALUES_FILE \
        --wait \
        --timeout 10m
fi

# 等待就绪
echo ""
echo "等待服务就绪..."
kubectl wait --for=condition=ready pod -l app.kubernetes.io/name=gaas-platform -n $NAMESPACE --timeout=300s

# 显示状态
echo ""
echo "========================================"
echo "部署完成！"
echo "========================================"
echo ""
echo "服务状态:"
kubectl get pods -n $NAMESPACE

echo ""
echo "服务地址:"
echo "  Gateway: http://$(kubectl get svc $RELEASE_NAME-gateway -n $NAMESPACE -o jsonpath='{.spec.clusterIP}'):8080"
echo ""
echo "Ingress 地址:"
kubectl get ingress -n $NAMESPACE

echo ""
echo "查看日志:"
echo "  kubectl logs -f deployment/$RELEASE_NAME-gateway -n $NAMESPACE"

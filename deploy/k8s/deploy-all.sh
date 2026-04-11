#!/bin/bash
# GAAS Platform Microservices Deployment Script
# 部署所有微服务到 Kubernetes

set -e

NAMESPACE="gaas-platform"
REGISTRY="registry.aizcspace.com/gaas"

echo "======================================"
echo "GAAS Platform Microservices Deployment"
echo "======================================"
echo ""

# 检查 kubectl
if ! command -v kubectl &> /dev/null; then
    echo "Error: kubectl not found"
    exit 1
fi

# 检查 namespace
if ! kubectl get namespace $NAMESPACE &> /dev/null; then
    echo "Creating namespace: $NAMESPACE"
    kubectl create namespace $NAMESPACE
fi

echo "Namespace: $NAMESPACE"
echo "Registry: $REGISTRY"
echo ""

# 部署服务配置ConfigMap
echo "----------------------------------------"
echo "部署: Services ConfigMap"
echo "----------------------------------------"
kubectl apply -f services-configmap.yaml -n $NAMESPACE
echo "✓ Services ConfigMap deployed"
echo ""

# 部署NetworkPolicy
echo "----------------------------------------"
echo "部署: Network Policies"
echo "----------------------------------------"
kubectl apply -f network-policies.yaml -n $NAMESPACE
echo "✓ Network Policies deployed"
echo ""

# 微服务列表
SERVICES=(
    "project-svc"
    "workspace-svc"
    "billing-svc"
    "admin-svc"
)

echo "部署微服务..."
echo ""

for service in "${SERVICES[@]}"; do
    echo "----------------------------------------"
    echo "部署: $service"
    echo "----------------------------------------"

    if [ -f "${service}/deployment.yaml" ]; then
        kubectl apply -f "${service}/deployment.yaml" -n $NAMESPACE
        echo "✓ $service deployed"
    else
        echo "✗ Deployment file not found for $service"
    fi
    echo ""
done

echo "======================================"
echo "部署完成!"
echo "======================================"
echo ""
echo "检查状态:"
echo "  kubectl get pods -n $NAMESPACE"
echo "  kubectl get svc -n $NAMESPACE"
echo "  kubectl get hpa -n $NAMESPACE"
echo ""
echo "查看日志:"
echo "  kubectl logs -n $NAMESPACE -l app=gaas-project-svc"
echo "  kubectl logs -n $NAMESPACE -l app=gaas-workspace-svc"
echo "  kubectl logs -n $NAMESPACE -l app=gaas-billing-svc"
echo "  kubectl logs -n $NAMESPACE -l app=gaas-admin-svc"
echo ""
echo "服务间连接配置:"
echo "  kubectl get configmap gaas-services-config -n $NAMESPACE -o yaml"
echo ""

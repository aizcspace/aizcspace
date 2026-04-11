#!/bin/bash
# VPhone 微服务部署脚本
# 用法: ./deploy.sh [environment]
# 环境: prod (默认), staging

set -e

ENVIRONMENT=${1:-prod}
NAMESPACE="gaas"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "========================================"
echo "VPhone Service Deployment"
echo "Environment: $ENVIRONMENT"
echo "Namespace: $NAMESPACE"
echo "========================================"

# 检查 kubectl
echo "[1/6] 检查 kubectl 连接..."
if ! kubectl cluster-info &> /dev/null; then
    echo "错误: 无法连接到 Kubernetes 集群"
    exit 1
fi
echo "✓ kubectl 连接正常"

# 检查命名空间
echo "[2/6] 检查命名空间..."
if ! kubectl get namespace $NAMESPACE &> /dev/null; then
    echo "创建命名空间: $NAMESPACE"
    kubectl create namespace $NAMESPACE
fi
echo "✓ 命名空间检查完成"

# 应用部署配置
echo "[3/6] 应用 VPhone Service 部署配置..."
kubectl apply -f $SCRIPT_DIR/deployment.yaml
echo "✓ VPhone Service 部署完成"

# 应用证书配置
echo "[4/6] 应用 SSL 证书配置..."
if [ "$ENVIRONMENT" = "staging" ]; then
    echo "使用 Staging 证书..."
    # 可以在这里应用 staging 证书配置
else
    echo "使用 Production 证书..."
fi
kubectl apply -f $SCRIPT_DIR/certificate.yaml
echo "✓ SSL 证书配置完成"

# 应用 Ingress 配置
echo "[5/6] 应用 Ingress 配置..."
kubectl apply -f $SCRIPT_DIR/ingress.yaml
echo "✓ Ingress 配置完成"

# 可选：部署 VPhone Agent
echo "[6/6] 部署 VPhone Agent..."
read -p "是否部署 VPhone Agent 到边缘节点? (y/N): " deploy_agent
if [[ $deploy_agent =~ ^[Yy]$ ]]; then
    kubectl apply -f $SCRIPT_DIR/agent-daemonset.yaml
    echo "✓ VPhone Agent 部署完成"
else
    echo "跳过 VPhone Agent 部署"
fi

echo ""
echo "========================================"
echo "VPhone 服务部署完成!"
echo ""
echo "服务地址:"
echo "  - HTTP API:  http://gaas-vphone-svc:8080"
echo "  - gRPC:      http://gaas-vphone-svc:9090"
echo "  - 公网访问:  https://vphone.aizcspace.com"
echo ""
echo "检查部署状态:"
echo "  kubectl get pods -n $NAMESPACE -l app=gaas-vphone-svc"
echo "  kubectl get svc -n $NAMESPACE gaas-vphone-svc"
echo "  kubectl get ingressroute -n $NAMESPACE"
echo "  kubectl get certificate -n $NAMESPACE"
echo ""
echo "查看日志:"
echo "  kubectl logs -n $NAMESPACE -l app=gaas-vphone-svc -f"
echo "========================================"

# 等待部署完成
echo ""
echo "等待 VPhone Service 就绪..."
kubectl rollout status deployment/gaas-vphone-svc -n $NAMESPACE --timeout=300s

echo ""
echo "✓ 部署成功完成!"

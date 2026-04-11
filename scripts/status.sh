#!/bin/bash
# status.sh - 查看系统状态脚本

NAMESPACE=${NAMESPACE:-"gaas"}

echo "📊 GAAS Platform 系统状态"
echo "=========================================="
echo "   命名空间: ${NAMESPACE}"
echo "=========================================="
echo ""

# Pod状态
echo "🟢 Pod 状态:"
kubectl get pods -n ${NAMESPACE}

echo ""
echo "📦 Deployment 状态:"
kubectl get deployments -n ${NAMESPACE}

echo ""
echo "🔧 Service 状态:"
kubectl get services -n ${NAMESPACE}

echo ""
echo "🌐 Ingress 状态:"
kubectl get ingress -n ${NAMESPACE}

echo ""
echo "💾 PVC 状态:"
kubectl get pvc -n ${NAMESPACE}

echo ""
echo "🔑 Secret 状态:"
kubectl get secrets -n ${NAMESPACE} | head -10

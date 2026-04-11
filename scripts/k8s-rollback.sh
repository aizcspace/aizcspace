#!/bin/bash
# k8s-rollback.sh - K8S快速回滚脚本

set -e

NAMESPACE=${NAMESPACE:-"gaas"}
DEPLOYMENT=${DEPLOYMENT:-"gaas-backend"}
TO_REVISION=${1:-"0"}  # 0表示上一个版本

echo "☸️  K8S 回滚操作"
echo "=========================================="
echo "   命名空间: ${NAMESPACE}"
echo "   Deployment: ${DEPLOYMENT}"
echo "   目标版本: ${TO_REVISION}"
echo "=========================================="
echo ""

# 查看当前状态
echo "📊 当前 Deployment 状态:"
kubectl rollout history deployment/${DEPLOYMENT} -n ${NAMESPACE}

echo ""
echo "⚠️  确认回滚? (y/n)"
read -r confirm

if [ "$confirm" != "y" ]; then
    echo "❌ 操作已取消"
    exit 0
fi

# 执行回滚
if [ "$TO_REVISION" = "0" ]; then
    echo ""
    echo "⏮️  回滚到上一个版本..."
    kubectl rollout undo deployment/${DEPLOYMENT} -n ${NAMESPACE}
else
    echo ""
    echo "⏮️  回滚到版本 ${TO_REVISION}..."
    kubectl rollout undo deployment/${DEPLOYMENT} -n ${NAMESPACE} --to-revision=${TO_REVISION}
fi

# 等待回滚完成
echo ""
echo "⏳ 等待回滚完成..."
kubectl rollout status deployment/${DEPLOYMENT} -n ${NAMESPACE}

echo ""
echo "✅ 回滚完成!"
echo ""
echo "📊 当前 Pod 状态:"
kubectl get pods -n ${NAMESPACE} -l app=${DEPLOYMENT}

#!/bin/bash
# logs.sh - 查看日志脚本

NAMESPACE=${NAMESPACE:-"gaas"}
DEPLOYMENT=${DEPLOYMENT:-"gaas-backend"}
FOLLOW=${1:-"false"}

echo "📜 查看日志"
echo "=========================================="
echo "   命名空间: ${NAMESPACE}"
echo "   Deployment: ${DEPLOYMENT}"
echo "=========================================="
echo ""

if [ "$FOLLOW" = "-f" ] || [ "$FOLLOW" = "--follow" ]; then
    echo "👀 实时跟踪日志 (按 Ctrl+C 退出)..."
    kubectl logs -f deployment/${DEPLOYMENT} -n ${NAMESPACE}
else
    echo "📄 最近100行日志:"
    kubectl logs deployment/${DEPLOYMENT} -n ${NAMESPACE} --tail=100
fi

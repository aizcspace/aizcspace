#!/bin/bash
# 修复 GAAS Platform 数据库连接问题

set -e

echo "=== 1. 修复 pgvector-secret 的数据库连接 ==="
# 获取当前 secret 并修改 hostname 为完整域名
kubectl get secret pgvector-secret -n gaas-platform -o json | \
  jq '.data."database-url" = (@base64 "postgresql://gaas:change-me-in-production@pgvector.gaas-platform.svc.cluster.local:5432/gaas_evolution?sslmode=require")' | \
  kubectl apply -f -

echo "=== 2. 验证 Secret 更新 ==="
kubectl get secret pgvector-secret -n gaas-platform -o jsonpath='{.data."database-url"}' | base64 -d

echo ""
echo "=== 3. 重新启动受影响的服务 ==="
# 重启高重启计数的服务以重新连接数据库
for deploy in billing-svc project-svc workspace-svc; do
  echo "重启 $deploy ..."
  kubectl rollout restart deployment/gaas-$deploy -n gaas-platform || true
done

echo ""
echo "=== 4. 等待并检查状态 ==="
sleep 10
kubectl get pods -n gaas-platform -l app=gaas-billing-svc
kubectl get pods -n gaas-platform -l app=gaas-project-svc
kubectl get pods -n gaas-platform -l app=gaas-workspace-svc

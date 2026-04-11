#!/bin/bash
# Update all backend services in K8S with gRPC support

set -e

NAMESPACE="gaas-platform"
VERSION="1.1.0-grpc"

echo "========================================="
echo "Updating GAAS Backend Services in K8S"
echo "Version: $VERSION"
echo "Namespace: $NAMESPACE"
echo "========================================="

# Update admin-svc
echo "Updating admin-svc..."
kubectl set image deployment/gaas-admin-svc admin-svc=registry.aizcspace.com/gaas/admin-svc:$VERSION -n $NAMESPACE
kubectl rollout status deployment/gaas-admin-svc -n $NAMESPACE --timeout=300s

# Update billing-svc
echo "Updating billing-svc..."
kubectl set image deployment/gaas-billing-svc billing-svc=registry.aizcspace.com/gaas/billing-svc:$VERSION -n $NAMESPACE
kubectl rollout status deployment/gaas-billing-svc -n $NAMESPACE --timeout=300s

# Update marketplace-svc
echo "Updating marketplace-svc..."
kubectl set image deployment/gaas-marketplace-svc marketplace-svc=registry.aizcspace.com/gaas/marketplace-svc:$VERSION -n $NAMESPACE
kubectl rollout status deployment/gaas-marketplace-svc -n $NAMESPACE --timeout=300s

# Update miner-svc
echo "Updating miner-svc..."
kubectl set image deployment/gaas-miner-svc miner-svc=registry.aizcspace.com/gaas/miner-svc:$VERSION -n $NAMESPACE
kubectl rollout status deployment/gaas-miner-svc -n $NAMESPACE --timeout=300s

# Update project-svc
echo "Updating project-svc..."
kubectl set image deployment/gaas-project-svc project-svc=registry.aizcspace.com/gaas/project-svc:$VERSION -n $NAMESPACE
kubectl rollout status deployment/gaas-project-svc -n $NAMESPACE --timeout=300s

# Update token-svc
echo "Updating token-svc..."
kubectl set image deployment/gaas-token-svc token-svc=registry.aizcspace.com/gaas/token-svc:$VERSION -n $NAMESPACE
kubectl rollout status deployment/gaas-token-svc -n $NAMESPACE --timeout=300s

# Update user-svc
echo "Updating user-svc..."
kubectl set image deployment/gaas-user-svc user-svc=registry.aizcspace.com/gaas/gaas-user-svc:$VERSION -n $NAMESPACE
kubectl rollout status deployment/gaas-user-svc -n $NAMESPACE --timeout=300s

# Update workflow-svc
echo "Updating workflow-svc..."
kubectl set image deployment/gaas-workflow-svc workflow-svc=registry.aizcspace.com/gaas/workflow-svc:$VERSION -n $NAMESPACE
kubectl rollout status deployment/gaas-workflow-svc -n $NAMESPACE --timeout=300s

# Update workspace-svc
echo "Updating workspace-svc..."
kubectl set image deployment/gaas-workspace-svc workspace-svc=registry.aizcspace.com/gaas/workspace-svc:$VERSION -n $NAMESPACE
kubectl rollout status deployment/gaas-workspace-svc -n $NAMESPACE --timeout=300s

# Update knowledge-svc (check if deployment exists)
if kubectl get deployment knowledge-svc -n $NAMESPACE &> /dev/null; then
  echo "Updating knowledge-svc..."
  kubectl set image deployment/knowledge-svc knowledge-svc=registry.aizcspace.com/gaas/knowledge-svc:$VERSION -n $NAMESPACE
  kubectl rollout status deployment/knowledge-svc -n $NAMESPACE --timeout=300s
else
  echo "knowledge-svc deployment not found, skipping..."
fi

echo ""
echo "========================================="
echo "All services updated successfully!"
echo "Version: $VERSION"
echo "========================================="

echo ""
echo "Current pod status:"
kubectl get pods -n $NAMESPACE -l 'app in (gaas-admin-svc, gaas-billing-svc, gaas-marketplace-svc, gaas-miner-svc, gaas-project-svc, gaas-token-svc, gaas-user-svc, gaas-workflow-svc, gaas-workspace-svc)'

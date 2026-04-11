#!/bin/bash
# Deploy all services to K8S

set -e

NAMESPACE="gaas-platform"
VERSION="1.1.0-grpc"
REGISTRY="registry.aizcspace.com/gaas"

echo "========================================="
echo "Deploying GAAS Services to K8S"
echo "Version: $VERSION"
echo "Namespace: $NAMESPACE"
echo "========================================="

# Function to update deployment
update_deployment() {
  local deployment_name=$1
  local container_name=$2
  local image_name=$3

  echo ""
  echo "Updating $deployment_name..."
  kubectl set image deployment/$deployment_name $container_name=$REGISTRY/$image_name:$VERSION -n $NAMESPACE

  echo "Waiting for rollout..."
  kubectl rollout status deployment/$deployment_name -n $NAMESPACE --timeout=300s

  echo "$deployment_name updated successfully!"
}

# Update admin-svc
update_deployment "gaas-admin-svc" "admin-svc" "admin-svc"

# Update billing-svc
update_deployment "gaas-billing-svc" "billing-svc" "billing-svc"

# Update marketplace-svc
update_deployment "gaas-marketplace-svc" "marketplace-svc" "marketplace-svc"

# Update miner-svc
update_deployment "gaas-miner-svc" "miner-svc" "miner-svc"

# Update project-svc
update_deployment "gaas-project-svc" "project-svc" "project-svc"

# Update token-svc
update_deployment "gaas-token-svc" "token-svc" "token-svc"

# Update user-svc
update_deployment "gaas-user-svc" "user-svc" "gaas-user-svc"

# Update workflow-svc
update_deployment "gaas-workflow-svc" "workflow-svc" "workflow-svc"

# Update workspace-svc
update_deployment "gaas-workspace-svc" "workspace-svc" "workspace-svc"

# Update knowledge-svc (if exists)
if kubectl get deployment knowledge-svc -n $NAMESPACE &> /dev/null; then
  update_deployment "knowledge-svc" "knowledge-svc" "knowledge-svc"
else
  echo "knowledge-svc deployment not found, skipping..."
fi

echo ""
echo "========================================="
echo "All services deployed successfully!"
echo "Version: $VERSION"
echo "========================================="

echo ""
echo "Current pod status:"
kubectl get pods -n $NAMESPACE -l 'app in (gaas-admin-svc, gaas-billing-svc, gaas-marketplace-svc, gaas-miner-svc, gaas-project-svc, gaas-token-svc, gaas-user-svc, gaas-workflow-svc, gaas-workspace-svc, knowledge-svc)'

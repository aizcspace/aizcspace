#!/bin/bash
# Build and push all backend service images with gRPC support

set -e

REGISTRY="registry.aizcspace.com/gaas"
VERSION="1.1.0-grpc"

echo "========================================="
echo "Building GAAS Backend Services with gRPC"
echo "Version: $VERSION"
echo "Registry: $REGISTRY"
echo "========================================="

# Services to build
SERVICES=(
  "admin-svc:cmd/admin-svc"
  "billing-svc:cmd/billing-svc"
  "marketplace-svc:."
  "miner-svc:."
  "project-svc:cmd/project-svc"
  "token-svc:cmd/token-svc"
  "user-svc:cmd/user-svc"
  "workflow-svc:cmd/workflow-svc"
  "workspace-svc:cmd/workspace-svc"
  "knowledge-svc:cmd/knowledge-svc"
)

# Build function
build_service() {
  local service_name=$1
  local dockerfile_path=$2
  local context_path=$3

  echo ""
  echo "========================================="
  echo "Building $service_name..."
  echo "========================================="

  docker build \
    -f "$dockerfile_path" \
    -t "$REGISTRY/$service_name:$VERSION" \
    -t "$REGISTRY/$service_name:latest" \
    "$context_path"

  echo "Pushing $service_name..."
  docker push "$REGISTRY/$service_name:$VERSION"
  docker push "$REGISTRY/$service_name:latest"

  echo "$service_name built and pushed successfully!"
}

# Build admin-svc
echo "Building admin-svc..."
docker build -f cmd/admin-svc/Dockerfile -t $REGISTRY/admin-svc:$VERSION -t $REGISTRY/admin-svc:latest .
docker push $REGISTRY/admin-svc:$VERSION
docker push $REGISTRY/admin-svc:latest

# Build billing-svc
echo "Building billing-svc..."
docker build -f cmd/billing-svc/Dockerfile -t $REGISTRY/billing-svc:$VERSION -t $REGISTRY/billing-svc:latest .
docker push $REGISTRY/billing-svc:$VERSION
docker push $REGISTRY/billing-svc:latest

# Build marketplace-svc
echo "Building marketplace-svc..."
docker build -f Dockerfile.marketplace -t $REGISTRY/marketplace-svc:$VERSION -t $REGISTRY/marketplace-svc:latest .
docker push $REGISTRY/marketplace-svc:$VERSION
docker push $REGISTRY/marketplace-svc:latest

# Build miner-svc
echo "Building miner-svc..."
docker build -f Dockerfile.miner -t $REGISTRY/miner-svc:$VERSION -t $REGISTRY/miner-svc:latest .
docker push $REGISTRY/miner-svc:$VERSION
docker push $REGISTRY/miner-svc:latest

# Build project-svc
echo "Building project-svc..."
docker build -f cmd/project-svc/Dockerfile -t $REGISTRY/project-svc:$VERSION -t $REGISTRY/project-svc:latest .
docker push $REGISTRY/project-svc:$VERSION
docker push $REGISTRY/project-svc:latest

# Build token-svc
echo "Building token-svc..."
docker build -f Dockerfile.token -t $REGISTRY/token-svc:$VERSION -t $REGISTRY/token-svc:latest .
docker push $REGISTRY/token-svc:$VERSION
docker push $REGISTRY/token-svc:latest

# Build user-svc
echo "Building user-svc..."
docker build -f Dockerfile.user-svc -t $REGISTRY/gaas-user-svc:$VERSION -t $REGISTRY/gaas-user-svc:latest .
docker push $REGISTRY/gaas-user-svc:$VERSION
docker push $REGISTRY/gaas-user-svc:latest

# Build workflow-svc
echo "Building workflow-svc..."
docker build -f Dockerfile.workflow -t $REGISTRY/workflow-svc:$VERSION -t $REGISTRY/workflow-svc:latest .
docker push $REGISTRY/workflow-svc:$VERSION
docker push $REGISTRY/workflow-svc:latest

# Build workspace-svc
echo "Building workspace-svc..."
docker build -f cmd/workspace-svc/Dockerfile -t $REGISTRY/workspace-svc:$VERSION -t $REGISTRY/workspace-svc:latest .
docker push $REGISTRY/workspace-svc:$VERSION
docker push $REGISTRY/workspace-svc:latest

# Build knowledge-svc
echo "Building knowledge-svc..."
docker build -f cmd/knowledge-svc/Dockerfile -t $REGISTRY/knowledge-svc:$VERSION -t $REGISTRY/knowledge-svc:latest .
docker push $REGISTRY/knowledge-svc:$VERSION
docker push $REGISTRY/knowledge-svc:latest

echo ""
echo "========================================="
echo "All services built and pushed successfully!"
echo "Version: $VERSION"
echo "========================================="

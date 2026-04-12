#!/bin/bash
# Static build Go services and push to registry

set -e

REGISTRY="registry.aizcspace.com/gaas"
VERSION="1.1.0-grpc"
BUILD_DIR="./build/bin"

echo "========================================="
echo "Static Build GAAS Backend Services"
echo "Version: $VERSION"
echo "Registry: $REGISTRY"
echo "========================================="

# Create build directory
mkdir -p $BUILD_DIR

# Function to build Go binary statically
build_binary() {
  local service_name=$1
  local main_path=$2
  local output_name=$3

  echo ""
  echo "Building $service_name binary (static)..."
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s -extldflags '-static'" \
    -o "$BUILD_DIR/$output_name" \
    "$main_path"

  echo "Binary built: $BUILD_DIR/$output_name"
  ls -lh "$BUILD_DIR/$output_name"
}

# Build all services
echo ""
echo "========================================="
echo "Step 1: Building Go Binaries (Static)"
echo "========================================="

# admin-svc
build_binary "admin-svc" "./cmd/admin-svc/main.go" "admin-svc"

# billing-svc
build_binary "billing-svc" "./cmd/billing-svc/main.go" "billing-svc"

# marketplace-svc
build_binary "marketplace-svc" "./cmd/marketplace-svc/main.go" "marketplace-server"

# miner-svc
build_binary "miner-svc" "./cmd/miner-svc/main.go" "miner-server"

# project-svc
build_binary "project-svc" "./cmd/project-svc/main.go" "project-svc"

# token-svc
build_binary "token-svc" "./cmd/token-svc/main.go" "token-server"

# user-svc
build_binary "user-svc" "./cmd/user-svc/main.go" "user-svc"

# workflow-svc
build_binary "workflow-svc" "./cmd/workflow-svc/main.go" "workflow-svc"

# workspace-svc
build_binary "workspace-svc" "./cmd/workspace-svc/main.go" "workspace-svc"

# knowledge-svc
build_binary "knowledge-svc" "./cmd/knowledge-svc/main.go" "knowledge-svc"

echo ""
echo "========================================="
echo "Step 2: Building Docker Images"
echo "========================================="

# Function to build Docker image with pre-built binary
build_docker_image() {
  local service_name=$1
  local binary_name=$2
  local dockerfile_path=$3

  echo ""
  echo "Building Docker image for $service_name..."

  # Copy binary to Dockerfile location if needed
  if [ "$dockerfile_path" != "." ]; then
    cp "$BUILD_DIR/$binary_name" "$(dirname $dockerfile_path)/$binary_name"
  fi

  docker build \
    -f "$dockerfile_path" \
    -t "$REGISTRY/$service_name:$VERSION" \
    -t "$REGISTRY/$service_name:latest" \
    "$(dirname $dockerfile_path)"

  echo "Pushing $service_name..."
  docker push "$REGISTRY/$service_name:$VERSION"
  docker push "$REGISTRY/$service_name:latest"

  echo "$service_name built and pushed successfully!"
}

# Build admin-svc (multi-stage Dockerfile)
echo "Building admin-svc Docker image..."
docker build -f cmd/admin-svc/Dockerfile -t $REGISTRY/admin-svc:$VERSION -t $REGISTRY/admin-svc:latest .
docker push $REGISTRY/admin-svc:$VERSION
docker push $REGISTRY/admin-svc:latest

# Build billing-svc (multi-stage Dockerfile)
echo "Building billing-svc Docker image..."
docker build -f cmd/billing-svc/Dockerfile -t $REGISTRY/billing-svc:$VERSION -t $REGISTRY/billing-svc:latest .
docker push $REGISTRY/billing-svc:$VERSION
docker push $REGISTRY/billing-svc:latest

# Build marketplace-svc (copy binary)
echo "Building marketplace-svc Docker image..."
cp "$BUILD_DIR/marketplace-server" ./
docker build -f Dockerfile.marketplace -t $REGISTRY/marketplace-svc:$VERSION -t $REGISTRY/marketplace-svc:latest .
docker push $REGISTRY/marketplace-svc:$VERSION
docker push $REGISTRY/marketplace-svc:latest
rm -f marketplace-server

# Build miner-svc (copy binary)
echo "Building miner-svc Docker image..."
cp "$BUILD_DIR/miner-server" ./
docker build -f Dockerfile.miner -t $REGISTRY/miner-svc:$VERSION -t $REGISTRY/miner-svc:latest .
docker push $REGISTRY/miner-svc:$VERSION
docker push $REGISTRY/miner-svc:latest
rm -f miner-server

# Build project-svc (multi-stage Dockerfile)
echo "Building project-svc Docker image..."
docker build -f cmd/project-svc/Dockerfile -t $REGISTRY/project-svc:$VERSION -t $REGISTRY/project-svc:latest .
docker push $REGISTRY/project-svc:$VERSION
docker push $REGISTRY/project-svc:latest

# Build token-svc (copy binary)
echo "Building token-svc Docker image..."
cp "$BUILD_DIR/token-server" ./
docker build -f Dockerfile.token -t $REGISTRY/token-svc:$VERSION -t $REGISTRY/token-svc:latest .
docker push $REGISTRY/token-svc:$VERSION
docker push $REGISTRY/token-svc:latest
rm -f token-server

# Build user-svc (copy binary)
echo "Building user-svc Docker image..."
cp "$BUILD_DIR/user-svc" ./
docker build -f Dockerfile.user-svc -t $REGISTRY/gaas-user-svc:$VERSION -t $REGISTRY/gaas-user-svc:latest .
docker push $REGISTRY/gaas-user-svc:$VERSION
docker push $REGISTRY/gaas-user-svc:latest
rm -f user-svc

# Build workflow-svc (copy binary)
echo "Building workflow-svc Docker image..."
cp "$BUILD_DIR/workflow-svc" ./workflow-server
docker build -f Dockerfile.workflow -t $REGISTRY/workflow-svc:$VERSION -t $REGISTRY/workflow-svc:latest .
docker push $REGISTRY/workflow-svc:$VERSION
docker push $REGISTRY/workflow-svc:latest
rm -f workflow-server

# Build workspace-svc (multi-stage Dockerfile)
echo "Building workspace-svc Docker image..."
docker build -f cmd/workspace-svc/Dockerfile -t $REGISTRY/workspace-svc:$VERSION -t $REGISTRY/workspace-svc:latest .
docker push $REGISTRY/workspace-svc:$VERSION
docker push $REGISTRY/workspace-svc:latest

# Build knowledge-svc (multi-stage Dockerfile)
echo "Building knowledge-svc Docker image..."
docker build -f cmd/knowledge-svc/Dockerfile -t $REGISTRY/knowledge-svc:$VERSION -t $REGISTRY/knowledge-svc:latest .
docker push $REGISTRY/knowledge-svc:$VERSION
docker push $REGISTRY/knowledge-svc:latest

echo ""
echo "========================================="
echo "All services built and pushed!"
echo "Version: $VERSION"
echo "========================================="

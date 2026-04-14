#!/bin/bash
# Build all backend service binaries

set -e

PROJECT_ROOT="/home/anzhe/gaas-platform"
cd "$PROJECT_ROOT"

echo "Building Go binaries for all services..."

# Create bin directory
mkdir -p backend/bin

# Service list: directory name -> binary name
SERVICES=(
  "admin-svc:admin-svc"
  "aizc-svc:aizc-svc"
  "billing-svc:billing-svc"
  "ingestion-worker:ingestion-worker"
  "knowledge-svc:knowledge-svc"
  "marketplace-svc:marketplace-svc"
  "miner-svc:miner-svc"
  "project-svc:project-svc"
  "server:server"
  "token-svc:token-svc"
  "user-svc:user-svc"
  "vphone-agent:vphone-agent"
  "vphone-svc:vphone-svc"
  "workspace-svc:workspace-svc"
  "workflow-svc:workflow-svc"
  "gateway:gateway"
)

# Build each service
for service_info in "${SERVICES[@]}"; do
  IFS=':' read -r dir binary <<< "$service_info"
  echo "Building $dir -> backend/bin/$binary"

  cd "$PROJECT_ROOT/backend"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" \
    -o "bin/$binary" \
    "./cmd/$dir"
  cd "$PROJECT_ROOT"
done

echo ""
echo "All binaries built successfully!"
ls -lah backend/bin/

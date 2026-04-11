#!/bin/bash
# VPhone 服务静态构建脚本

set -e

echo "Building VPhone Service (static)..."

# 确保 bin 目录存在
mkdir -p bin

# 静态构建 VPhone Service
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -extldflags '-static'" \
    -a -installsuffix cgo \
    -o bin/vphone-svc-static \
    cmd/vphone-svc/main.go

echo "VPhone Service build complete: bin/vphone-svc-static"
echo "Size: $(du -h bin/vphone-svc-static | cut -f1)"

echo ""
echo "Building VPhone Agent (static)..."

# 静态构建 VPhone Agent
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -extldflags '-static'" \
    -a -installsuffix cgo \
    -o bin/vphone-agent-static \
    cmd/vphone-agent/main.go

echo "VPhone Agent build complete: bin/vphone-agent-static"
echo "Size: $(du -h bin/vphone-agent-static | cut -f1)"

echo ""
echo "Building Docker images..."

# 构建 VPhone Service 镜像
docker build -f Dockerfile.vphone-svc-static -t registry.aizcspace.com/gaas/vphone-svc:latest .
docker push registry.aizcspace.com/gaas/vphone-svc:latest

# 构建 VPhone Agent 镜像
docker build -f Dockerfile.vphone-agent-static -t registry.aizcspace.com/gaas/vphone-agent:latest .
docker push registry.aizcspace.com/gaas/vphone-agent:latest

echo ""
echo "Build and push complete!"
echo "Images:"
echo "  - registry.aizcspace.com/gaas/vphone-svc:latest"
echo "  - registry.aizcspace.com/gaas/vphone-agent:latest"

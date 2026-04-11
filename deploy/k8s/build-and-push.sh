#!/bin/bash
# Build and Push Microservices Images
# 构建并推送微服务镜像到registry

set -e

REGISTRY="registry.aizcspace.com/gaas"
BACKEND_DIR="/home/anzhe/gaas-platform/backend"

echo "======================================"
echo "Build and Push Microservices Images"
echo "======================================"
echo ""
echo "Registry: $REGISTRY"
echo "Backend Dir: $BACKEND_DIR"
echo ""

# 检查docker
if ! command -v docker &> /dev/null; then
    echo "Error: docker not found"
    exit 1
fi

# 服务列表
SERVICES=(
    "project-svc"
    "workspace-svc"
    "billing-svc"
    "admin-svc"
)

cd "$BACKEND_DIR"

for service in "${SERVICES[@]}"; do
    echo "----------------------------------------"
    echo "Building: $service"
    echo "----------------------------------------"

    DOCKERFILE="cmd/${service}/Dockerfile"
    IMAGE="${REGISTRY}/${service}:latest"

    if [ -f "$DOCKERFILE" ]; then
        echo "Building image: $IMAGE"
        docker build -f "$DOCKERFILE" -t "$IMAGE" .

        echo "Pushing image: $IMAGE"
        docker push "$IMAGE"

        echo "✓ $service built and pushed"
    else
        echo "✗ Dockerfile not found: $DOCKERFILE"
    fi
    echo ""
done

echo "======================================"
echo "Build Complete!"
echo "======================================"
echo ""
echo "更新K8S部署:"
echo "  kubectl rollout restart deployment gaas-project-svc -n gaas-platform"
echo "  kubectl rollout restart deployment gaas-workspace-svc -n gaas-platform"
echo "  kubectl rollout restart deployment gaas-billing-svc -n gaas-platform"
echo "  kubectl rollout restart deployment gaas-admin-svc -n gaas-platform"
echo ""

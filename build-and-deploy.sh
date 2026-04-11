#!/bin/bash
# GAAS Platform Build and Deploy Script
# Usage: ./build-and-deploy.sh [backend|frontend|all]

set -e

# Configuration
REGISTRY="https://registry.aizcspace.com"
NAMESPACE="gaas-platform"
BACKEND_IMAGE="$REGISTRY/gaas/gateway:latest"
FRONTEND_IMAGE="$REGISTRY/gaas/frontend:latest"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Build Backend
build_backend() {
    log_info "Building Backend..."
    cd /home/anzhe/gaas-platform/backend

    # Build Go binary
    log_info "Compiling Go binary..."
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o server cmd/server/main.go

    # Build Docker image
    log_info "Building Docker image: $BACKEND_IMAGE"
    docker build -t $BACKEND_IMAGE -f Dockerfile .

    # Push to registry
    log_info "Pushing image to registry..."
    docker push $BACKEND_IMAGE

    log_info "Backend build complete!"
}

# Build Frontend
build_frontend() {
    log_info "Building Frontend..."
    cd /home/anzhe/gaas-platform/frontend

    # Install dependencies
    log_info "Installing npm dependencies..."
    npm install

    # Build application
    log_info "Building React application..."
    npm run build

    # Build Docker image
    log_info "Building Docker image: $FRONTEND_IMAGE"
    docker build -t $FRONTEND_IMAGE -f Dockerfile .

    # Push to registry
    log_info "Pushing image to registry..."
    docker push $FRONTEND_IMAGE

    log_info "Frontend build complete!"
}

# Deploy to K8S
deploy_k8s() {
    log_info "Deploying to Kubernetes..."

    # Create namespace if not exists
    kubectl create namespace $NAMESPACE --dry-run=client -o yaml | kubectl apply -f -

    # Deploy pgvector
    log_info "Deploying pgvector..."
    kubectl apply -f /home/anzhe/gaas-platform/k8s/pgvector/configmap.yaml -n $NAMESPACE
    kubectl apply -f /home/anzhe/gaas-platform/k8s/pgvector/statefulset.yaml -n $NAMESPACE

    # Deploy NATS
    log_info "Deploying NATS..."
    kubectl apply -f /home/anzhe/gaas-platform/deploy/k8s/nats/deployment.yaml -n $NAMESPACE

    # Deploy backend
    log_info "Deploying Backend..."
    kubectl apply -f /home/anzhe/gaas-platform/deploy/k8s/gateway/deployment.yaml -n $NAMESPACE

    # Deploy frontend
    log_info "Deploying Frontend..."
    kubectl apply -f /home/anzhe/gaas-platform/deploy/k8s/frontend/deployment.yaml -n $NAMESPACE
    kubectl apply -f /home/anzhe/gaas-platform/deploy/k8s/frontend/service.yaml -n $NAMESPACE
    kubectl apply -f /home/anzhe/gaas-platform/deploy/k8s/frontend/nginx-configmap.yaml -n $NAMESPACE

    # Wait for deployments
    log_info "Waiting for deployments to be ready..."
    kubectl rollout status deployment/gaas-gateway -n $NAMESPACE --timeout=300s
    kubectl rollout status deployment/gaas-frontend -n $NAMESPACE --timeout=300s

    log_info "Deployment complete!"
}

# Main
main() {
    case "${1:-all}" in
        backend)
            build_backend
            ;;
        frontend)
            build_frontend
            ;;
        all)
            build_backend
            build_frontend
            deploy_k8s
            ;;
        deploy)
            deploy_k8s
            ;;
        *)
            echo "Usage: $0 [backend|frontend|all|deploy]"
            exit 1
            ;;
    esac
}

main "$@"

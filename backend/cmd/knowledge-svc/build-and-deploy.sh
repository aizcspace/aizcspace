#!/bin/bash
set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
VERSION="${VERSION:-v1.2.2}"
REGISTRY="${REGISTRY:-registry.aizcspace.com}"
REPO="${REPO:-gaas}"
IMAGE_NAME="knowledge-svc"
FULL_IMAGE_NAME="${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"
NAMESPACE="knowledge-svc"

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN} Building knowledge-svc ${VERSION}${NC}"
echo -e "${GREEN}========================================${NC}"

# Navigate to backend root
cd "$(dirname "$0")/../.."

# Step 1: Build Docker image
echo -e "\n${YELLOW}Step 1: Building Docker image...${NC}"
docker build -f cmd/knowledge-svc/Dockerfile -t "${FULL_IMAGE_NAME}" .

if [ $? -ne 0 ]; then
    echo -e "${RED}Build failed!${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Image built successfully${NC}"

# Step 2: Push to registry
echo -e "\n${YELLOW}Step 2: Pushing to registry...${NC}"
docker push "${FULL_IMAGE_NAME}"

if [ $? -ne 0 ]; then
    echo -e "${RED}Push failed!${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Image pushed to ${FULL_IMAGE_NAME}${NC}"

# Step 3: Update secrets (interactive)
echo -e "\n${YELLOW}Step 3: Checking secrets...${NC}"

# Check if secrets need to be set
if ! kubectl get secret knowledge-svc-secrets -n ${NAMESPACE} >/devdev/null 2>&1; then
    echo -e "${YELLOW}Please enter the following secrets:${NC}"

    read -sp "Database password: " DB_PASSWORD
    echo
    read -sp "OpenAI API Key: " OPENAI_KEY
    echo
    read -sp "JWT Secret: " JWT_SECRET
    echo

    # Create secret
    kubectl create secret generic knowledge-svc-secrets \
        -n ${NAMESPACE} \
        --from-literal=DATABASE_PASSWORD="${DB_PASSWORD}" \
        --from-literal=OPENAI_API_KEY="${OPENAI_KEY}" \
        --from-literal=JWT_SECRET="${JWT_SECRET}"

    echo -e "${GREEN}✓ Secrets created${NC}"
else
    echo -e "${GREEN}✓ Secrets already exist${NC}"
fi

# Step 4: Deploy to Kubernetes
echo -e "\n${YELLOW}Step 4: Deploying to Kubernetes...${NC}"

# Update image tag in deployment
kubectl set image deployment/knowledge-svc \
    knowledge-svc="${FULL_IMAGE_NAME}" \
    -n ${NAMESPACE}

# Apply all manifests
kubectl apply -k deploy/k8s/knowledge-svc/

echo -e "${GREEN}✓ Deployment applied${NC}"

# Step 5: Wait for rollout
echo -e "\n${YELLOW}Step 5: Waiting for rollout...${NC}"
kubectl rollout status deployment/knowledge-svc -n ${NAMESPACE} --timeout=300s

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Rollout successful${NC}"
else
    echo -e "${RED}✗ Rollout failed${NC}"
    exit 1
fi

# Step 6: Verify deployment
echo -e "\n${YELLOW}Step 6: Verifying deployment...${NC}"

# Check pods
PODS=$(kubectl get pods -n ${NAMESPACE} -l app=knowledge-svc -o name)
if [ -n "$PODS" ]; then
    echo -e "${GREEN}✓ Pods are running:${NC}"
    kubectl get pods -n ${NAMESPACE} -l app=knowledge-svc
else
    echo -e "${RED}✗ No pods found${NC}"
    exit 1
fi

# Check service
if kubectl get svc knowledge-svc -n ${NAMESPACE} >/dev/null 2>&1; then
    echo -e "${GREEN}✓ Service is created${NC}"
    kubectl get svc knowledge-svc -n ${NAMESPACE}
else
    echo -e "${RED}✗ Service not found${NC}"
    exit 1
fi

echo -e "\n${GREEN}========================================${NC}"
echo -e "${GREEN} Deployment completed successfully!${NC}"
echo -e "${GREEN}========================================${NC}"
echo -e "Image: ${FULL_IMAGE_NAME}"
echo -e "Namespace: ${NAMESPACE}"
echo -e "Service: knowledge-svc.${NAMESPACE}.svc.cluster.local:8085"
echo -e "\n${YELLOW}To test the service:${NC}"
echo -e "  kubectl port-forward svc/knowledge-svc 8085:8085 -n ${NAMESPACE}"
echo -e "  curl http://localhost:8085/health"

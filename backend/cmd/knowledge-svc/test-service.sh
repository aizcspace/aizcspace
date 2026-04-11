#!/bin/bash
set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
NAMESPACE="${NAMESPACE:-knowledge-svc}"
SERVICE_URL="${SERVICE_URL:-http://knowledge-svc.${NAMESPACE}.svc.cluster.local:8085}"
AUTH_TOKEN="${AUTH_TOKEN:-}"

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN} Testing knowledge-svc${NC}"
echo -e "${GREEN}========================================${NC}"
echo -e "Service URL: ${SERVICE_URL}"
echo -e "Namespace: ${NAMESPACE}"
echo ""

# Check if we're running inside K8S or need port-forward
if ! kubectl get svc knowledge-svc -n ${NAMESPACE} >/dev/null 2>&1; then
    echo -e "${YELLOW}Warning: Service not found in K8S cluster${NC}"
    echo -e "Make sure to run: kubectl port-forward svc/knowledge-svc 8085:8085 -n ${NAMESPACE}"
    echo -e "Then set: export SERVICE_URL=http://localhost:8085"
    echo ""
fi

# Test 1: Health Check
echo -e "${BLUE}Test 1: Health Check${NC}"
if curl -s -f "${SERVICE_URL}/health" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Health check passed${NC}"
    curl -s "${SERVICE_URL}/health" | jq . 2>/dev/null || curl -s "${SERVICE_URL}/health"
else
    echo -e "${RED}✗ Health check failed${NC}"
fi
echo ""

# Test 2: Readiness Check
echo -e "${BLUE}Test 2: Readiness Check${NC}"
if curl -s -f "${SERVICE_URL}/ready" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Readiness check passed${NC}"
    curl -s "${SERVICE_URL}/ready" | jq . 2>/dev/null || curl -s "${SERVICE_URL}/ready"
else
    echo -e "${RED}✗ Readiness check failed${NC}"
fi
echo ""

# Test 3: Create Knowledge Base (v1 API)
echo -e "${BLUE}Test 3: Create Knowledge Base (v1 API)${NC}"
KB_RESPONSE=$(curl -s -X POST "${SERVICE_URL}/v1/knowledge/bases" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer ${AUTH_TOKEN}" \
    -d '{
        "name": "Test Knowledge Base",
        "description": "A test knowledge base for verification"
    }' 2>/dev/null || echo '{"error": "Request failed"}')

echo "Response: ${KB_RESPONSE}" | jq . 2>/dev/null || echo "Response: ${KB_RESPONSE}"

# Extract KB ID if successful
KB_ID=$(echo "${KB_RESPONSE}" | jq -r '.id // .data.id // empty' 2>/dev/null)
if [ -n "${KB_ID}" ] && [ "${KB_ID}" != "null" ]; then
    echo -e "${GREEN}✓ Knowledge base created: ${KB_ID}${NC}"
else
    echo -e "${YELLOW}! Could not create knowledge base (may require auth)${NC}"
fi
echo ""

# Test 4: List Knowledge Bases (v1 API)
echo -e "${BLUE}Test 4: List Knowledge Bases (v1 API)${NC}"
LIST_RESPONSE=$(curl -s "${SERVICE_URL}/v1/knowledge/bases?page=1&limit=10" \
    -H "Authorization: Bearer ${AUTH_TOKEN}" 2>/dev/null || echo '{"error": "Request failed"}')
echo "Response: ${LIST_RESPONSE}" | jq . 2>/dev/null || echo "Response: ${LIST_RESPONSE}"
echo ""

# Test 5: List Namespaces (v2 API)
echo -e "${BLUE}Test 5: List Namespaces (v2 API)${NC}"
NAMESPACES_RESPONSE=$(curl -s "${SERVICE_URL}/v2/knowledge/namespaces" \
    -H "Authorization: Bearer ${AUTH_TOKEN}" 2>/dev/null || echo '{"error": "Request failed"}')
echo "Response: ${NAMESPACES_RESPONSE}" | jq . 2>/dev/null || echo "Response: ${NAMESPACES_RESPONSE}"
echo ""

# Test 6: Search (v1 API) - if KB was created
echo -e "${BLUE}Test 6: Search (v1 API)${NC}"
SEARCH_RESPONSE=$(curl -s -X POST "${SERVICE_URL}/v1/knowledge/search" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer ${AUTH_TOKEN}" \
    -d '{
        "knowledge_base_id": "'${KB_ID}'",
        "query": "test query",
        "top_k": 5
    }' 2>/dev/null || echo '{"error": "Request failed"}')
echo "Response: ${SEARCH_RESPONSE}" | jq . 2>/dev/null || echo "Response: ${SEARCH_RESPONSE}"
echo ""

# Test 7: Metrics endpoint
echo -e "${BLUE}Test 7: Metrics endpoint${NC}"
if curl -s -f "${SERVICE_URL}/metrics" > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Metrics endpoint is accessible${NC}"
    curl -s "${SERVICE_URL}/metrics" | head -20
else
    echo -e "${YELLOW}! Metrics endpoint not accessible (may require internal access)${NC}"
fi
echo ""

# Summary
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN} Test Summary${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "To run full integration tests with authentication:"
echo "  export AUTH_TOKEN=your-jwt-token"
echo "  ./test-service.sh"
echo ""
echo "To port-forward for local testing:"
echo "  kubectl port-forward svc/knowledge-svc 8085:8085 -n ${NAMESPACE}"
echo "  export SERVICE_URL=http://localhost:8085"

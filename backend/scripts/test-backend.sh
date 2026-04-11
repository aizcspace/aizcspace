#!/bin/bash
# GAAS Platform Backend Service Test Script
# 全面测试所有后端服务API

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 服务地址
GATEWAY_URL=${GATEWAY_URL:-"http://localhost:8051"}
USER_SVC_URL=${USER_SERVICE_URL:-"http://localhost:8081"}
MARKETPLACE_SVC_URL=${MARKETPLACE_SERVICE_URL:-"http://localhost:8082"}
MINER_SVC_URL=${MINER_SERVICE_URL:-"http://localhost:8083"}
WORKFLOW_SVC_URL=${WORKFLOW_SERVICE_URL:-"http://localhost:8084"}
TOKEN_SVC_URL=${TOKEN_SERVICE_URL:-"http://localhost:8085"}

# 测试结果统计
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0
SKIPPED_TESTS=0

# 日志文件
LOG_FILE="/tmp/gaas_backend_test_$(date +%Y%m%d_%H%M%S).log"
echo "GAAS Platform Backend Test Log - $(date)" > "$LOG_FILE"
echo "===============================================" >> "$LOG_FILE"

# 测试函数
test_endpoint() {
    local name="$1"
    local url="$2"
    local expected_code="${3:-200}"
    local method="${4:-GET}"
    local data="${5:-}"

    TOTAL_TESTS=$((TOTAL_TESTS + 1))

    echo -n "Testing $name... "
    echo -e "\n--- Test: $name ---" >> "$LOG_FILE"
    echo "URL: $method $url" >> "$LOG_FILE"

    local http_code
    local response

    if [ -n "$data" ]; then
        response=$(curl -s -w "\n%{http_code}" -X "$method" \
            -H "Content-Type: application/json" \
            -d "$data" \
            "$url" 2>&1)
    else
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$url" 2>&1)
    fi

    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')

    echo "Response Code: $http_code" >> "$LOG_FILE"
    echo "Response Body: $body" >> "$LOG_FILE"

    if [ "$http_code" = "$expected_code" ]; then
        echo -e "${GREEN}✓ PASS${NC}"
        PASSED_TESTS=$((PASSED_TESTS + 1))
        return 0
    else
        echo -e "${RED}✗ FAIL${NC} (expected $expected_code, got $http_code)"
        echo "Error: Expected $expected_code but got $http_code" >> "$LOG_FILE"
        FAILED_TESTS=$((FAILED_TESTS + 1))
        return 1
    fi
}

# 跳过测试
skip_test() {
    local name="$1"
    local reason="$2"
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    SKIPPED_TESTS=$((SKIPPED_TESTS + 1))
    echo -e "${YELLOW}⊘ SKIP${NC} $name - $reason"
    echo "Skipped: $name - $reason" >> "$LOG_FILE"
}

echo -e "${BLUE}==============================================="
echo "GAAS Platform Backend Service Test Suite"
echo "===============================================${NC}"
echo ""
echo "Gateway URL: $GATEWAY_URL"
echo "Test Log: $LOG_FILE"
echo ""

# ==================== 1. Gateway Health Tests ====================
echo -e "\n${BLUE}[1/6] Gateway Health Tests${NC}"
echo "================================"

test_endpoint "Gateway Health" "$GATEWAY_URL/health"
test_endpoint "Gateway Live Check" "$GATEWAY_URL/health/live"
test_endpoint "Gateway Ready Check" "$GATEWAY_URL/health/ready"
test_endpoint "Gateway Metrics" "$GATEWAY_URL/metrics"

# ==================== 2. API v1 Tests ====================
echo -e "\n${BLUE}[2/6] API v1 Tests${NC}"
echo "================================"

# Auth endpoints (may return 401/403 without token, that's ok)
test_endpoint "Auth Login (OPTIONS)" "$GATEWAY_URL/api/v1/auth/login" "404" "OPTIONS"

# Marketplace endpoints
test_endpoint "Marketplace Resources" "$GATEWAY_URL/api/v1/marketplace/resources" "200" "GET"
test_endpoint "Marketplace Categories" "$GATEWAY_URL/api/v1/marketplace/categories" "200" "GET"
test_endpoint "AI Models List" "$GATEWAY_URL/api/v1/marketplace/ai-models" "200" "GET"

# ==================== 3. API v2 Tests ====================
echo -e "\n${BLUE}[3/6] API v2 Tests${NC}"
echo "================================"

# Oracle prices (our fix)
test_endpoint "Oracle Prices" "$GATEWAY_URL/v2/oracle/prices" "200" "GET"

# AI Models stats (our fix)
test_endpoint "AI Model Stats Summary" "$GATEWAY_URL/v2/ai-models/stats/summary" "200" "GET"

# User endpoints
test_endpoint "User v2 Endpoint" "$GATEWAY_URL/v2/user/header" "200" "GET"

# ==================== 4. Model API Tests ====================
echo -e "\n${BLUE}[4/6] Model API Tests${NC}"
echo "================================"

test_endpoint "Models List" "$GATEWAY_URL/api/v1/models" "200" "GET"

# ==================== 5. Auth Flow Tests ====================
echo -e "\n${BLUE}[5/6] Auth Flow Tests${NC}"
echo "================================"

# Test CORS preflight
test_endpoint "CORS Preflight (OPTIONS)" "$GATEWAY_URL/api/v1/auth/login" "204" "OPTIONS" || \
    test_endpoint "CORS Preflight (alt)" "$GATEWAY_URL/api/v1/auth/login" "404" "OPTIONS"

# ==================== 6. Error Handling Tests ====================
echo -e "\n${BLUE}[6/6] Error Handling Tests${NC}"
echo "================================"

# Test 404 handling
test_endpoint "404 Not Found" "$GATEWAY_URL/api/v1/nonexistent" "404" "GET" || true

# Test invalid method
test_endpoint "Invalid Method" "$GATEWAY_URL/health" "405" "POST" || true

# ==================== Summary ====================
echo -e "\n${BLUE}==============================================="
echo "Test Summary"
echo "===============================================${NC}"
echo ""
echo "Total Tests:  $TOTAL_TESTS"
echo -e "Passed:       ${GREEN}$PASSED_TESTS${NC}"
echo -e "Failed:       ${RED}$FAILED_TESTS${NC}"
echo -e "Skipped:      ${YELLOW}$SKIPPED_TESTS${NC}"
echo ""
echo "Detailed log: $LOG_FILE"
echo ""

if [ $FAILED_TESTS -eq 0 ]; then
    echo -e "${GREEN}✓ All tests passed!${NC}"
    exit 0
else
    echo -e "${RED}✗ Some tests failed. Please check the log file.${NC}"
    exit 1
fi

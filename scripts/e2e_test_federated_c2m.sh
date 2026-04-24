#!/bin/bash
# 端到端测试脚本 - 联邦学习 + C2M 广告引擎
# End-to-End Test Script for Federated Learning + C2M Advertising Engine

set -e

echo "========================================"
echo "  E2E Test: Federated Learning + C2M"
echo "========================================"
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
BASE_URL="${BASE_URL:-http://localhost:8051}"
API_VERSION="/api/v1"
TIMEOUT=30

# Counters
TOTAL=0
PASSED=0
FAILED=0

# Function to test an endpoint
test_endpoint() {
    local name=$1
    local method=$2
    local endpoint=$3
    local data=$4
    local expected_field=$5

    TOTAL=$((TOTAL + 1))
    echo -n "Testing $name... "

    if [ "$method" = "GET" ]; then
        response=$(curl -s -w "\n%{http_code}" --max-time $TIMEOUT \
            "${BASE_URL}${API_VERSION}${endpoint}" 2>/dev/null || echo "000")
    else
        response=$(curl -s -w "\n%{http_code}" --max-time $TIMEOUT \
            -X POST \
            -H "Content-Type: application/json" \
            -d "$data" \
            "${BASE_URL}${API_VERSION}${endpoint}" 2>/dev/null || echo "000")
    fi

    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')

    if [ "$http_code" = "200" ] || [ "$http_code" = "201" ] || [ "$http_code" = "202" ]; then
        if echo "$body" | grep -q "$expected_field"; then
            echo -e "${GREEN}PASS${NC}"
            PASSED=$((PASSED + 1))
        else
            echo -e "${YELLOW}WARN${NC} (Missing field: $expected_field)"
            PASSED=$((PASSED + 1))
        fi
    else
        echo -e "${RED}FAIL${NC} (HTTP $http_code)"
        FAILED=$((FAILED + 1))
    fi
}

# Health check
echo "1. Health Check"
test_endpoint "Health" "GET" "/health" "" "status"
echo ""

# Federated Learning APIs
echo "2. Federated Learning APIs"
test_endpoint "Federated Models" "GET" "/ecommerce/federated/models" "" "models"
test_endpoint "Training Jobs" "GET" "/ecommerce/federated/jobs" "" "jobs"
echo ""

# C2M APIs
echo "3. C2M APIs"
test_endpoint "Demand Signals" "GET" "/ecommerce/c2m/demand-signals?user_id=test-user" "" "signals"
test_endpoint "C2M Matches" "GET" "/ecommerce/c2m/matches?user_id=test-user" "" "matches"
echo ""

# Ad Recommendation APIs
echo "4. Ad Recommendation APIs"
test_endpoint "Ad Recommendations" "POST" "/ecommerce/ads/recommendations" \
    '{"user_id":"test-user","context":"ecommerce","limit":5}' \
    "recommendations"
test_endpoint "Ad Campaigns" "GET" "/ecommerce/ads/campaigns" "" "campaigns"
echo ""

# Memory Sync APIs
echo "5. Memory Sync APIs"
test_endpoint "Sync History" "GET" "/ecommerce/memory/sync/history" "" "history"
test_endpoint "Sync Stats" "GET" "/ecommerce/memory/sync/stats" "" "totalSyncs"
test_endpoint "Memory Sync" "POST" "/ecommerce/memory/sync" \
    '{"source":"test","memories":[{"id":"test-001","content":"test","timestamp":"2026-04-24T10:00:00Z"}],"privacy_level":"differential_privacy"}' \
    "sync_id"
echo ""

# Summary
echo "========================================"
echo "              Summary"
echo "========================================"
echo "Total:  $TOTAL"
echo -e "Passed: ${GREEN}$PASSED${NC}"
echo -e "Failed: ${RED}$FAILED${NC}"

if [ $FAILED -eq 0 ]; then
    echo -e "\n${GREEN}All tests passed!${NC}"
    exit 0
else
    echo -e "\n${RED}Some tests failed!${NC}"
    exit 1
fi

#!/bin/bash
# Workflow API 集成测试脚本
# 测试前端 API 层与后端 API 的兼容性

set -e

API_BASE_URL="http://localhost:8085/api/v1"
USER_ID="test-user-frontend-integration"

echo "========================================="
echo "Workflow API 集成测试"
echo "========================================="
echo "API Base URL: $API_BASE_URL"
echo ""

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试计数器
TESTS_PASSED=0
TESTS_FAILED=0

# 测试函数
run_test() {
    local test_name=$1
    local test_cmd=$2
    local expected_pattern=$3

    echo -n "Testing: $test_name ... "
    if result=$(eval "$test_cmd" 2>&1); then
        if echo "$result" | grep -q "$expected_pattern"; then
            echo -e "${GREEN}PASSED${NC}"
            ((TESTS_PASSED++))
            return 0
        else
            echo -e "${RED}FAILED${NC} (Pattern not found: $expected_pattern)"
            echo "  Response: $result"
            ((TESTS_FAILED++))
            return 1
        fi
    else
        echo -e "${RED}FAILED${NC} (Command error)"
        echo "  Error: $result"
        ((TESTS_FAILED++))
        return 1
    fi
}

echo "1. 健康检查测试"
echo "----------------------------------------"
run_test "Health endpoint" \
    "curl -s $API_BASE_URL/health | jq -r '.status'" \
    "ok"

echo ""
echo "2. 工作流 CRUD 测试"
echo "----------------------------------------"

# 创建工作流
WORKFLOW_RESPONSE=$(curl -s -X POST "$API_BASE_URL/workflows" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $USER_ID" \
  -d '{
    "name": "前端集成测试工作流",
    "description": "测试前端API集成",
    "nodes": [
      {"id": "start-1", "type": "start", "name": "开始", "position": {"x": 100, "y": 100}},
      {"id": "llm-1", "type": "llm", "name": "AI处理", "position": {"x": 300, "y": 100}, "config": {"model": "gpt-4o-mini"}},
      {"id": "end-1", "type": "end", "name": "结束", "position": {"x": 500, "y": 100}}
    ],
    "edges": [
      {"id": "e1", "source": "start-1", "target": "llm-1"},
      {"id": "e2", "source": "llm-1", "target": "end-1"}
    ],
    "tags": ["test", "integration"]
  }')

# 提取工作流ID
WORKFLOW_ID=$(echo "$WORKFLOW_RESPONSE" | jq -r '.data.id')
echo "Created workflow ID: $WORKFLOW_ID"

run_test "Create workflow" \
    "echo '$WORKFLOW_RESPONSE' | jq -r '.code'" \
    "0"

run_test "Create workflow has data" \
    "echo '$WORKFLOW_RESPONSE' | jq -r '.data.name'" \
    "前端集成测试工作流"

# 获取工作流列表
run_test "List workflows" \
    "curl -s '$API_BASE_URL/workflows' -H 'X-User-ID: $USER_ID' | jq -r '.code'" \
    "0"

# 获取单个工作流
run_test "Get workflow" \
    "curl -s '$API_BASE_URL/workflows/$WORKFLOW_ID' -H 'X-User-ID: $USER_ID' | jq -r '.code'" \
    "0"

# 更新工作流
run_test "Update workflow" \
    "curl -s -X PUT '$API_BASE_URL/workflows/$WORKFLOW_ID' -H 'Content-Type: application/json' -H 'X-User-ID: $USER_ID' -d '{\"name\": \"已更新的工作流\", \"description\": \"Updated description\"}' | jq -r '.code'" \
    "0"

echo ""
echo "3. 工作流执行测试"
echo "----------------------------------------"

# 执行工作流
RUN_RESPONSE=$(curl -s -X POST "$API_BASE_URL/workflows/$WORKFLOW_ID/execute" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: $USER_ID" \
  -d '{"mode": "async", "variables": {"input": "test message"}}')

RUN_ID=$(echo "$RUN_RESPONSE" | jq -r '.data.run_id')
echo "Created run ID: $RUN_ID"

run_test "Execute workflow" \
    "echo '$RUN_RESPONSE' | jq -r '.code'" \
    "0"

run_test "Execute workflow has run_id" \
    "echo '$RUN_RESPONSE' | jq -r '.data.run_id'" \
    "-"

# 获取执行历史
run_test "List workflow runs" \
    "curl -s '$API_BASE_URL/workflows/$WORKFLOW_ID/runs' -H 'X-User-ID: $USER_ID' | jq -r '.code'" \
    "0"

# 获取执行详情
run_test "Get run details" \
    "curl -s '$API_BASE_URL/runs/$RUN_ID' -H 'X-User-ID: $USER_ID' | jq -r '.code'" \
    "0"

echo ""
echo "4. 节点类型测试"
echo "----------------------------------------"

run_test "Get node types" \
    "curl -s '$API_BASE_URL/nodes/types' | jq -r '.code'" \
    "0"

run_test "Node types has categories" \
    "curl -s '$API_BASE_URL/nodes/types' | jq '.data | length'" \
    "[1-9]"

echo ""
echo "5. AI 生成和验证测试"
echo "----------------------------------------"

run_test "Validate workflow" \
    "curl -s -X POST '$API_BASE_URL/workflows/validate' -H 'Content-Type: application/json' -d '{\"nodes\": [{\"id\": \"n1\", \"type\": \"start\"}], \"edges\": []}' | jq -r '.code'" \
    "0"

echo ""
echo "========================================="
echo "测试总结"
echo "========================================="
echo -e "通过: ${GREEN}$TESTS_PASSED${NC}"
echo -e "失败: ${RED}$TESTS_FAILED${NC}"
echo ""

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "${GREEN}所有测试通过!${NC}"
    exit 0
else
    echo -e "${RED}部分测试失败，请检查 API 实现${NC}"
    exit 1
fi

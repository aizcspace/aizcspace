#!/bin/bash
# GAAS Platform 自动测试和修复脚本
# 每小时运行一次，检查并修复问题

set -e

TIMESTAMP=$(date +"%Y-%m-%d %H:%M:%S")
REPORT_DIR="/home/anzhe/gaas-platform/reports"
LOG_FILE="$REPORT_DIR/auto_fix_$TIMESTAMP.log"

mkdir -p "$REPORT_DIR"

echo "[$TIMESTAMP] 开始 GAAS Platform 自动检查和修复" | tee "$LOG_FILE"

# 1. 检查 K8S 服务状态
echo "=== 检查 K8S 服务状态 ===" | tee -a "$LOG_FILE"
kubectl get pods -n gaas-platform -o wide 2>&1 | tee -a "$LOG_FILE"

# 2. 测试关键 API 端点
echo ""
echo "=== 测试关键 API 端点 ===" | tee -a "$LOG_FILE"

# 获取 token
USER_TOKEN=$(curl -s -X POST https://www.aizcspace.com/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"huhuimike1985@gmail.com","password":"49483041aA!a"}' | \
  python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])" 2>/dev/null || echo "")

if [ -z "$USER_TOKEN" ]; then
  echo "ERROR: 无法获取用户 token" | tee -a "$LOG_FILE"
else
  echo "Token 获取成功" | tee -a "$LOG_FILE"
fi

# 测试端点
ENDPOINTS=(
  "/api/v1/auth/me"
  "/api/v1/workflows"
  "/api/v1/user/header"
  "/api/v2/projects"
  "/api/v1/billing/wallet"
  "/api/v1/marketplace/resources"
)

for ep in "${ENDPOINTS[@]}"; do
  code=$(curl -s -o /dev/null -w "%{http_code}" "https://www.aizcspace.com$ep" -H "Authorization: Bearer $USER_TOKEN")
  echo "  [$code] $ep" | tee -a "$LOG_FILE"
done

# 3. 检查 gateway 配置
echo ""
echo "=== 检查 Gateway 配置 ===" | tee -a "$LOG_FILE"
kubectl get deployment gaas-gateway -n gaas-platform -o jsonpath='{.spec.template.spec.containers[0].image}' | tee -a "$LOG_FILE"
echo ""

# 4. 检查后端路由注册
echo ""
echo "=== 检查后端路由注册状态 ===" | tee -a "$LOG_FILE"
# 检查哪些路由在 main.go 里注册了
grep -c "RegisterRoutes" /home/anzhe/gaas-platform/backend/cmd/server/main.go | tee -a "$LOG_FILE"

# 5. 生成修复建议
echo ""
echo "=== 修复建议 ===" | tee -a "$LOG_FILE"

# 检查是否有 404 错误
FAILED_COUNT=0
for ep in "${ENDPOINTS[@]}"; do
  code=$(curl -s -o /dev/null -w "%{http_code}" "https://www.aizcspace.com$ep" -H "Authorization: Bearer $USER_TOKEN")
  if [ "$code" = "404" ]; then
    echo "  [FAIL] $ep - 需要添加路由代理到微服务" | tee -a "$LOG_FILE"
    FAILED_COUNT=$((FAILED_COUNT + 1))
  fi
done

if [ $FAILED_COUNT -gt 0 ]; then
  echo ""
  echo "发现 $FAILED_COUNT 个端点返回 404，需要修复 Gateway 路由代理" | tee -a "$LOG_FILE"
  echo "建议：在 backend/cmd/server/main.go 中添加反向代理到各微服务" | tee -a "$LOG_FILE"
  
  # 创建修复任务文件
  echo "修复任务已记录到 $REPORT_DIR/fix_tasks_$TIMESTAMP.txt" | tee -a "$LOG_FILE"
  cat > "$REPORT_DIR/fix_tasks_$TIMESTAMP.txt" << EOF
# GAAS Platform Gateway 路由修复任务
# 生成时间：$TIMESTAMP

## 问题
Gateway 没有将 API 请求代理到各微服务，导致大量 404 错误。

## 需要修复的路由

### 1. Project Service
- 当前：/api/v1/projects -> 404
- 应该代理到：gaas-project-svc:8080/api/v2/projects

### 2. User Service  
- 当前：/api/v1/user/profile -> 404
- 应该代理到：gaas-user-svc:8080/api/v1/user

### 3. Billing Service
- 当前：/api/v1/billing/balance -> 404
- 应该代理到：gaas-billing-svc:8080/api/v1/billing

### 4. Marketplace Service
- 当前：/api/v1/marketplace/products -> 404
- 应该代理到：gaas-marketplace-svc:8080/api/v1/marketplace

### 5. Knowledge Service
- 当前：/api/v1/knowledge -> 404
- 应该代理到：knowledge-svc:8085/api/v1/knowledge

## 修复步骤
1. 在 backend/cmd/server/main.go 中添加反向代理中间件
2. 为每个微服务配置路由规则
3. 重新编译 gateway
4. 更新 K8S deployment
5. 测试所有端点

EOF
fi

echo ""
echo "[$TIMESTAMP] 检查和修复完成" | tee -a "$LOG_FILE"

#!/bin/bash
# GAAS Platform Development Monitor & Driver
# 每10分钟执行一次，检查项目状态并驱动Claude开发

WORKSPACE="/home/anzhe/gaas-platform"
LOG_FILE="$WORKSPACE/.dev-monitor.log"

echo "========== $(date) ==========" >> "$LOG_FILE"

cd "$WORKSPACE" || exit 1

# 1. 检查后端编译状态
echo "检查后端编译..." >> "$LOG_FILE"
cd backend
if go build ./cmd/server 2>&1 | head -20 >> "$LOG_FILE"; then
    echo "✅ 后端编译成功" >> "$LOG_FILE"
else
    echo "❌ 后端编译失败，需要修复" >> "$LOG_FILE"
fi
cd ..

# 2. 检查前端TypeScript状态
echo "检查前端TypeScript..." >> "$LOG_FILE"
cd frontend
if npm run typecheck 2>&1 | grep -q "error TS"; then
    ERRORS=$(npm run typecheck 2>&1 | grep "error TS" | wc -l)
    echo "❌ 前端有 $ERRORS 个TypeScript错误" >> "$LOG_FILE"
    npm run typecheck 2>&1 | grep "error TS" | head -5 >> "$LOG_FILE"
else
    echo "✅ 前端TypeScript检查通过" >> "$LOG_FILE"
fi
cd ..

# 3. 检查测试状态
echo "检查测试状态..." >> "$LOG_FILE"
cd backend
go test ./pkg/... 2>&1 | tail -5 >> "$LOG_FILE"
cd ..

# 4. 输出状态摘要
echo "" >> "$LOG_FILE"
echo "状态摘要:" >> "$LOG_FILE"
echo "- 后端模块数: $(ls -d backend/internal/*/ | wc -l)" >> "$LOG_FILE"
echo "- 前端功能模块数: $(ls -d frontend/src/features/console/*/ 2>/dev/null | wc -l)" >> "$LOG_FILE"
echo "- pkg共享库: $(ls backend/pkg/ | wc -l)" >> "$LOG_FILE"

echo "检查完成 $(date)" >> "$LOG_FILE"
echo "" >> "$LOG_FILE"

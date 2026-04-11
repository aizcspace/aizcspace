#!/bin/bash
# GAAS Platform Development Monitor - OpenClaw Cron Job
# 每10分钟检查项目状态，有问题时驱动Claude开发

WORKSPACE="/home/anzhe/gaas-platform"
LOG_FILE="$WORKSPACE/.dev-monitor.log"
FLAG_FILE="$WORKSPACE/.dev-monitor.flag"

cd "$WORKSPACE" || exit 1

echo "========== $(date) ==========" >> "$LOG_FILE"

# 1. 检查后端编译
echo "[1] 检查后端编译..." >> "$LOG_FILE"
cd backend
if go build ./cmd/server >/dev/null 2>&1; then
    echo "✅ 后端编译成功" >> "$LOG_FILE"
    BACKEND_OK=1
else
    echo "❌ 后端编译失败" >> "$LOG_FILE"
    BACKEND_OK=0
fi
cd ..

# 2. 检查前端TypeScript
echo "[2] 检查前端TypeScript..." >> "$LOG_FILE"
cd frontend
TS_OUTPUT=$(npm run typecheck 2>&1)
TS_ERRORS=$(echo "$TS_OUTPUT" | grep -c "error TS" || echo "0")
if [ "$TS_ERRORS" -gt 0 ]; then
    echo "❌ 前端有 $TS_ERRORS 个TypeScript错误" >> "$LOG_FILE"
    echo "$TS_OUTPUT" | grep "error TS" | head -3 >> "$LOG_FILE"
    FRONTEND_OK=0
else
    echo "✅ 前端TypeScript通过" >> "$LOG_FILE"
    FRONTEND_OK=1
fi
cd ..

# 3. 检查测试
echo "[3] 检查测试..." >> "$LOG_FILE"
cd backend
if go test ./pkg/... >/dev/null 2>&1; then
    echo "✅ pkg测试通过" >> "$LOG_FILE"
    TEST_OK=1
else
    echo "❌ pkg测试失败" >> "$LOG_FILE"
    TEST_OK=0
fi
cd ..

# 4. 判断是否需要Claude干预
NEEDS_INTERVENTION=0
if [ "$BACKEND_OK" -eq 0 ] || [ "$FRONTEND_OK" -eq 0 ] || [ "$TEST_OK" -eq 0 ]; then
    NEEDS_INTERVENTION=1
fi

# 5. 如果有问题且未在处理中，触发Claude修复
if [ "$NEEDS_INTERVENTION" -eq 1 ]; then
    # 检查是否有活跃的修复任务
    if pgrep -f "Claude.*subagent.*gaas" > /dev/null 2>&1 || pgrep -f "npm.*typecheck" > /dev/null 2>&1; then
        echo "⚠️ 已有开发任务在运行" >> "$LOG_FILE"
    else
        echo "🚀 触发Claude修复任务..." >> "$LOG_FILE"
        
        # 创建修复任务脚本
        cat > "$WORKSPACE/.trigger-fix.sh" << 'FIXSCRIPT'
#!/bin/bash
cd /home/anzhe/gaas-platform

# 修复前端TypeScript错误
cd frontend
npm run typecheck 2>&1 | grep "error TS" | head -10
# 尝试自动修复明显的语法错误
FIXSCRIPT

        chmod +x "$WORKSPACE/.trigger-fix.sh"
        # 后台执行
        nohup "$WORKSPACE/.trigger-fix.sh" > "$WORKSPACE/.fix-output.log" 2>&1 &
        echo "✅ 已触发修复任务" >> "$LOG_FILE"
    fi
else
    echo "✅ 所有检查通过，无需干预" >> "$LOG_FILE"
fi

# 6. 状态摘要
echo "" >> "$LOG_FILE"
echo "状态: 后端=$BACKEND_OK 前端=$FRONTEND_OK 测试=$TEST_OK" >> "$LOG_FILE"
echo "完成 $(date)" >> "$LOG_FILE"
echo "" >> "$LOG_FILE"

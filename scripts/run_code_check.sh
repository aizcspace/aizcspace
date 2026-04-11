#!/bin/bash
# GAAS Platform - 定时代码检查脚本
# 由 cron 定时触发执行

set -e

PROJECT_ROOT="/home/anzhe/gaas-platform"
REPORTS_DIR="$PROJECT_ROOT/reports"
LOG_FILE="$PROJECT_ROOT/.code-check.log"
TIMESTAMP=$(date '+%Y-%m-%d %H:%M:%S')
DATE=$(date '+%Y%m%d')

# 确保报告目录存在
mkdir -p "$REPORTS_DIR"

# 日志函数
log() {
    echo "[$TIMESTAMP] $1" | tee -a "$LOG_FILE"
}

log "========================================"
log "开始 GAAS Platform 代码检查"
log "========================================"

# 1. 运行 Python 代码检查器
log "运行代码实现检查..."
cd "$PROJECT_ROOT"
python3 "$PROJECT_ROOT/scripts/code_checker.py" >> "$LOG_FILE" 2>&1 || {
    log "❌ 代码检查器执行失败"
    exit 1
}

# 2. 检查后端编译
log "检查后端编译状态..."
cd "$PROJECT_ROOT/backend"
if go build ./cmd/server > /dev/null 2>&1; then
    log "✅ 后端编译成功"
    BACKEND_BUILD="success"
else
    log "❌ 后端编译失败"
    BACKEND_BUILD="failed"
fi

# 3. 检查前端编译
log "检查前端编译状态..."
cd "$PROJECT_ROOT/frontend"
if npm run build > /dev/null 2>&1; then
    log "✅ 前端编译成功"
    FRONTEND_BUILD="success"
else
    log "❌ 前端编译失败"
    FRONTEND_BUILD="failed"
fi

# 4. 统计代码行数
log "统计代码行数..."
BACKEND_LINES=$(find "$PROJECT_ROOT/backend" -name "*.go" | xargs wc -l 2>/dev/null | tail -1 | awk '{print $1}')
FRONTEND_LINES=$(find "$PROJECT_ROOT/frontend/src" -name "*.tsx" -o -name "*.ts" | xargs wc -l 2>/dev/null | tail -1 | awk '{print $1}')
log "后端代码行数: $BACKEND_LINES"
log "前端代码行数: $FRONTEND_LINES"

# 5. 检查测试覆盖率
log "检查测试状态..."
cd "$PROJECT_ROOT/backend"
TEST_OUTPUT=$(go test ./... 2>&1) || true
TEST_PASS=$(echo "$TEST_OUTPUT" | grep -c "PASS" || echo "0")
TEST_FAIL=$(echo "$TEST_OUTPUT" | grep -c "FAIL" || echo "0")
log "测试通过: $TEST_PASS, 测试失败: $TEST_FAIL"

# 6. 生成每日摘要报告
SUMMARY_FILE="$REPORTS_DIR/summary_$DATE.md"
cat > "$SUMMARY_FILE" << EOF
# GAAS Platform - 每日代码检查摘要

**检查日期**: $(date '+%Y-%m-%d %H:%M:%S')

## 构建状态

| 项目 | 状态 |
|------|------|
| 后端编译 | $([ "$BACKEND_BUILD" = "success" ] && echo "✅ 成功" || echo "❌ 失败") |
| 前端编译 | $([ "$FRONTEND_BUILD" = "success" ] && echo "✅ 成功" || echo "❌ 失败") |

## 代码统计

| 项目 | 代码行数 |
|------|----------|
| 后端 (Go) | $BACKEND_LINES |
| 前端 (TS/TSX) | $FRONTEND_LINES |

## 测试状态

- 通过: $TEST_PASS
- 失败: $TEST_FAIL

## 详细报告

- [JSON 报告](./code_check_${DATE}_*.json)
- [Markdown 报告](./code_check_${DATE}_*.md)

---
*自动生成于 $(date)*
EOF

log "摘要报告已保存: $SUMMARY_FILE"

# 7. 如果发现问题，触发修复流程
if [ "$BACKEND_BUILD" = "failed" ] || [ "$FRONTEND_BUILD" = "failed" ] || [ "$TEST_FAIL" -gt 0 ]; then
    log "⚠️ 发现问题，触发修复流程..."
    
    # 创建修复请求文件
    FIX_REQUEST="$PROJECT_ROOT/.fix-request.json"
    cat > "$FIX_REQUEST" << EOF
{
    "timestamp": "$TIMESTAMP",
    "issues": [
        $( [ "$BACKEND_BUILD" = "failed" ] && echo '{"type": "backend_build", "severity": "high"},' )
        $( [ "$FRONTEND_BUILD" = "failed" ] && echo '{"type": "frontend_build", "severity": "high"},' )
        $( [ "$TEST_FAIL" -gt 0 ] && echo '{"type": "test_failure", "severity": "medium", "count": $TEST_FAIL}' )
    ],
    "reports": {
        "summary": "$SUMMARY_FILE",
        "log": "$LOG_FILE"
    }
}
EOF
    log "修复请求已创建: $FIX_REQUEST"
fi

log "========================================"
log "代码检查完成"
log "========================================"

exit 0

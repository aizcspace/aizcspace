#!/bin/bash
# GAAS Platform Auto-Commit Script
# 每10分钟自动提交代码到仓库

WORKSPACE="/home/anzhe/gaas-platform"
LOG_FILE="$WORKSPACE/.auto-commit.log"

cd "$WORKSPACE" || exit 1

echo "========== $(date) ==========" >> "$LOG_FILE"

# 检查是否有变更
if git diff --quiet && git diff --cached --quiet; then
    echo "$(date): 没有变更，跳过提交" >> "$LOG_FILE"
    exit 0
fi

# 添加所有变更
git add -A

# 生成提交信息
COMMIT_MSG="auto: $(date '+%Y-%m-%d %H:%M') 自动提交

变更:
$(git diff --cached --stat | tail -n 1)"

# 提交
git commit -m "$COMMIT_MSG" >> "$LOG_FILE" 2>&1

# 推送到远程
if git push origin $(git branch --show-current) >> "$LOG_FILE" 2>&1; then
    echo "✅ $(date): 提交成功" >> "$LOG_FILE"
else
    echo "❌ $(date): 推送失败" >> "$LOG_FILE"
fi

echo "" >> "$LOG_FILE"

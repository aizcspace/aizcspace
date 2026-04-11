#!/bin/bash

# GAAS-PLATFORM CLAUDE.md 清理验证脚本（更新版）
# 策略：验证传统支付已删除，OAuth 已保留
# 作者：AI Innovation Hub Team
# 日期：2026-01-25

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 项目根目录
PROJECT_ROOT="/www/dk_project/dk_app/ai-innovation-hub/frontend-v2/gaas-platform"

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}GAAS-PLATFORM CLAUDE.md 清理验证${NC}"
echo -e "${BLUE}策略：OAuth 保留 + 传统支付删除${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# 需要删除的关键词（不应该出现）
FORBIDDEN_KEYWORDS=(
    "Stripe"
    "PayPal"
    "Alipay|支付宝"
    "Wechat.*[Pp]ay|微信支付"
    "Credit.*[Cc]ard|信用卡"
    "Bank.*[Tt]ransfer|银行转账"
    "Payment.*[Gg]ateway|支付网关"
    "Fiat.*[Cc]urrency|法币"
    "Visa|MasterCard"
    "Wise|Adyen|Square"
)

# 应该保留的关键词（必须出现）
REQUIRED_KEYWORDS=(
    "OAuth|OAuth2"
    "Google.*[Ll]ogin|GitHub.*[Ll]ogin"
    "Aptos.*[Ww]allet|钱包登录"
    "Petra|Martian|Pontem"
    "JWT.*[Tt]oken"
    "AIZC|AIT|USDT"
    "加密货币|Cryptocurrency"
    "链上|On-chain"
)

total_issues=0
total_files=0

echo -e "${YELLOW}[1/3] 检查禁止关键词（传统支付）...${NC}"
echo ""

for keyword in "${FORBIDDEN_KEYWORDS[@]}"; do
    echo -e "${BLUE}检查: $keyword${NC}"

    matches=$(grep -r -n -E "$keyword" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null || true)

    if [ -n "$matches" ]; then
        echo -e "${RED}✗ 发现残留内容：${NC}"
        echo "$matches" | while IFS= read -r line; do
            echo "    $line"
            ((total_issues++)) || true
        done
        echo ""
    else
        echo -e "${GREEN}✓ 已清理${NC}"
    fi
done

echo ""
echo -e "${YELLOW}[2/3] 检查必需关键词（OAuth + 加密货币）...${NC}"
echo ""

for keyword in "${REQUIRED_KEYWORDS[@]}"; do
    echo -e "${BLUE}检查: $keyword${NC}"

    matches=$(grep -r -l -E "$keyword" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null || true)

    if [ -n "$matches" ]; then
        count=$(echo "$matches" | wc -l)
        echo -e "${GREEN}✓ 找到 $count 个文件包含此内容${NC}"
    else
        echo -e "${YELLOW}⚠ 未找到相关内容（可能需要添加）${NC}"
    fi
done

echo ""
echo -e "${YELLOW}[3/3] 生成验证报告...${NC}"

REPORT_FILE="$PROJECT_ROOT/verification-report-$(date +%Y%m%d-%H%M%S).txt"

cat > "$REPORT_FILE" << EOF
GAAS-PLATFORM CLAUDE.md 清理验证报告
生成时间: $(date)
验证策略: OAuth 保留 + 传统支付删除

========================================
验证结果摘要
========================================

总问题数: $total_issues

========================================
详细检查结果
========================================

EOF

# 详细检查每个高优先级文件
HIGH_PRIORITY_FILES=(
    "backend/internal/billing/CLAUDE.md"
    "CLAUDE.md"
    ".claude/CLAUDE.md"
    "frontend/src/features/auth/CLAUDE.md"
    "backend/internal/auth/CLAUDE.md"
    "frontend-mobile/CLAUDE.md"
)

for file in "${HIGH_PRIORITY_FILES[@]}"; do
    full_path="$PROJECT_ROOT/$file"
    if [ -f "$full_path" ]; then
        echo "文件: $file" >> "$REPORT_FILE"
        echo "----------------------------------------" >> "$REPORT_FILE"

        # 检查禁止关键词
        echo "传统支付检查（应该为空）:" >> "$REPORT_FILE"
        found_forbidden=false
        for keyword in "${FORBIDDEN_KEYWORDS[@]}"; do
            matches=$(grep -n -E "$keyword" "$full_path" 2>/dev/null || true)
            if [ -n "$matches" ]; then
                echo "  ✗ $keyword:" >> "$REPORT_FILE"
                echo "$matches" | head -3 >> "$REPORT_FILE"
                found_forbidden=true
            fi
        done

        if [ "$found_forbidden" = false ]; then
            echo "  ✓ 未发现传统支付关键词" >> "$REPORT_FILE"
        fi

        # 检查必需关键词
        echo "" >> "$REPORT_FILE"
        echo "OAuth 和加密货币检查:" >> "$REPORT_FILE"
        for keyword in "${REQUIRED_KEYWORDS[@]}"; do
            matches=$(grep -c -E "$keyword" "$full_path" 2>/dev/null || echo "0")
            if [ "$matches" -gt 0 ]; then
                echo "  ✓ $keyword: $matches 处" >> "$REPORT_FILE"
            else
                echo "  ⚠ $keyword: 未找到" >> "$REPORT_FILE"
            fi
        done

        echo "" >> "$REPORT_FILE"
        echo "" >> "$REPORT_FILE"
    fi
done

# 统计信息
echo "========================================" >> "$REPORT_FILE"
echo "统计信息" >> "$REPORT_FILE"
echo "========================================" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

total_claude_files=$(find "$PROJECT_ROOT" -name "CLAUDE.md" -type f | wc -l)
echo "CLAUDE.md 文件总数: $total_claude_files" >> "$REPORT_FILE"

# 传统支付残留
payment_count=0
for keyword in "${FORBIDDEN_KEYWORDS[@]}"; do
    count=$(grep -r -c -E "$keyword" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null | awk -F: '{sum+=$2} END {print sum}')
    payment_count=$((payment_count + count))
done
echo "传统支付内容残留: ${payment_count} 处" >> "$REPORT_FILE"

# OAuth 内容
oauth_count=$(grep -r -c -E "OAuth|Google.*login|GitHub.*login" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null | awk -F: '{sum+=$2} END {print sum}')
echo "OAuth 登录内容: ${oauth_count:-0} 处" >> "$REPORT_FILE"

# 钱包内容
wallet_count=$(grep -r -c -E "Aptos.*Wallet|Petra|Martian" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null | awk -F: '{sum+=$2} END {print sum}')
echo "钱包登录内容: ${wallet_count:-0} 处" >> "$REPORT_FILE"

# 加密货币内容
crypto_count=$(grep -r -c -E "AIZC|AIT|USDT|加密货币" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null | awk -F: '{sum+=$2} END {print sum}')
echo "加密货币支付内容: ${crypto_count:-0} 处" >> "$REPORT_FILE"

echo ""
echo -e "${GREEN}✓ 验证报告已生成: $REPORT_FILE${NC}"
echo ""

# 显示结果摘要
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}验证结果摘要${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

if [ "$payment_count" -eq 0 ]; then
    echo -e "${GREEN}✓ 传统支付内容已清理完成！${NC}"
else
    echo -e "${RED}✗ 发现 $payment_count 处传统支付内容残留${NC}"
    echo -e "${YELLOW}请查看报告了解详情: $REPORT_FILE${NC}"
fi

echo ""
echo -e "${BLUE}统计信息：${NC}"
echo "  - CLAUDE.md 文件总数: $total_claude_files"
echo "  - 传统支付残留: ${payment_count} 处"
echo "  - OAuth 登录内容: ${oauth_count:-0} 处"
echo "  - 钱包登录内容: ${wallet_count:-0} 处"
echo "  - 加密货币内容: ${crypto_count:-0} 处"
echo ""

if [ "${payment_count}" -eq 0 ] && [ "${oauth_count:-0}" -gt 0 ] && [ "${crypto_count:-0}" -gt 0 ]; then
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}✓ 清理验证通过！${NC}"
    echo -e "${GREEN}✓ OAuth 登录已保留${NC}"
    echo -e "${GREEN}✓ 传统支付已删除${NC}"
    echo -e "${GREEN}✓ 加密货币支付已保留${NC}"
    echo -e "${GREEN}========================================${NC}"
    exit 0
else
    echo -e "${YELLOW}========================================${NC}"
    if [ "${payment_count}" -gt 0 ]; then
        echo -e "${YELLOW}⚠ 仍有传统支付内容需要清理${NC}"
    fi
    if [ "${oauth_count:-0}" -eq 0 ]; then
        echo -e "${YELLOW}⚠ OAuth 登录内容可能被误删${NC}"
    fi
    if [ "${crypto_count:-0}" -eq 0 ]; then
        echo -e "${YELLOW}⚠ 加密货币支付内容缺失${NC}"
    fi
    echo -e "${YELLOW}========================================${NC}"
    exit 1
fi

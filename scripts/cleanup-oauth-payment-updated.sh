#!/bin/bash

# GAAS-PLATFORM CLAUDE.md 清理脚本（更新版）
# 策略：保留第三方登录 + 仅删除传统支付方式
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
BACKUP_DIR="${PROJECT_ROOT}/backup-claude-docs-$(date +%Y%m%d-%H%M%S)"

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}GAAS-PLATFORM CLAUDE.md 清理工具${NC}"
echo -e "${BLUE}策略：保留第三方登录 + 删除传统支付${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# 步骤 1：创建备份
echo -e "${YELLOW}[1/5] 创建备份...${NC}"
mkdir -p "$BACKUP_DIR"
find "$PROJECT_ROOT" -name "CLAUDE.md" -type f | while read -r file; do
    relative_path="${file#$PROJECT_ROOT/}"
    backup_file="$BACKUP_DIR/$relative_path"
    mkdir -p "$(dirname "$backup_file")"
    cp "$file" "$backup_file"
    echo "  ✓ 备份: $relative_path"
done
echo -e "${GREEN}✓ 备份完成: $BACKUP_DIR${NC}"
echo ""

# 步骤 2：搜索需要清理的关键词
echo -e "${YELLOW}[2/5] 扫描需要清理的内容...${NC}"

# 支付相关关键词（需要删除）
PAYMENT_KEYWORDS=(
    "Stripe"
    "PayPal"
    "Wise"
    "Adyen"
    "Square"
    "Alipay"
    "支付宝"
    "Wechat.*[Pp]ay"
    "微信支付"
    "Credit.*[Cc]ard"
    "信用卡"
    "Bank.*[Tt]ransfer"
    "银行转账"
    "Visa"
    "MasterCard"
    "Payment.*[Gg]ateway"
    "支付网关"
    "Fiat.*[Cc]urrency"
    "法币"
    "Currency.*[Cc]onversion"
    "货币转换"
)

# OAuth 相关关键词（需要保留）
OAUTH_KEYWORDS=(
    "OAuth"
    "Google.*[Ll]ogin"
    "GitHub.*[Ll]ogin"
    "Microsoft.*[Ll]ogin"
    "Keycloak"
    "NextAuth"
)

echo -e "${RED}  扫描传统支付相关内容（将被删除）...${NC}"
for keyword in "${PAYMENT_KEYWORDS[@]}"; do
    count=$(grep -r -E "$keyword" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null | wc -l)
    if [ "$count" -gt 0 ]; then
        echo "    - $keyword: $count 处"
    fi
done

echo ""
echo -e "${GREEN}  扫描 OAuth 相关内容（将被保留）...${NC}"
for keyword in "${OAUTH_KEYWORDS[@]}"; do
    count=$(grep -r -E "$keyword" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null | wc -l)
    if [ "$count" -gt 0 ]; then
        echo "    - $keyword: $count 处"
    fi
done
echo ""

# 步骤 3：列出需要处理的文件
echo -e "${YELLOW}[3/5] 需要处理的文件清单：${NC}"

HIGH_PRIORITY_FILES=(
    "backend/internal/billing/CLAUDE.md"
    "CLAUDE.md"
    ".claude/CLAUDE.md"
)

KEEP_FILES=(
    "frontend/src/features/auth/CLAUDE.md"
    "backend/internal/auth/CLAUDE.md"
    "frontend/CLAUDE.md"
    "frontend-mobile/CLAUDE.md"
)

echo -e "${RED}  需要清理支付内容的文件：${NC}"
for file in "${HIGH_PRIORITY_FILES[@]}"; do
    full_path="$PROJECT_ROOT/$file"
    if [ -f "$full_path" ]; then
        echo "    ✓ $file"
    else
        echo "    ✗ $file (不存在)"
    fi
done

echo ""
echo -e "${GREEN}  保留 OAuth 内容的文件：${NC}"
for file in "${KEEP_FILES[@]}"; do
    full_path="$PROJECT_ROOT/$file"
    if [ -f "$full_path" ]; then
        echo "    ✓ $file"
    else
        echo "    ✗ $file (不存在)"
    fi
done
echo ""

# 步骤 4：确认执行
echo -e "${YELLOW}========================================${NC}"
echo -e "${YELLOW}清理策略说明：${NC}"
echo -e "${GREEN}✅ 保留：所有第三方登录（OAuth）${NC}"
echo -e "${GREEN}✅ 保留：钱包登录${NC}"
echo -e "${GREEN}✅ 保留：加密货币支付${NC}"
echo -e "${RED}❌ 删除：所有传统支付方式${NC}"
echo -e "${RED}❌ 删除：法币相关内容${NC}"
echo -e "${YELLOW}========================================${NC}"
echo ""
echo -e "${RED}警告：此操作将修改 CLAUDE.md 文件内容${NC}"
echo -e "${YELLOW}备份已保存到: $BACKUP_DIR${NC}"
echo ""
read -p "是否继续执行清理？(yes/no): " confirm

if [ "$confirm" != "yes" ]; then
    echo -e "${YELLOW}操作已取消${NC}"
    exit 0
fi
echo ""

# 步骤 5：生成清理报告
echo -e "${YELLOW}[4/5] 生成详细清理报告...${NC}"

REPORT_FILE="$PROJECT_ROOT/cleanup-report-$(date +%Y%m%d-%H%M%S).txt"

cat > "$REPORT_FILE" << EOF
GAAS-PLATFORM CLAUDE.md 清理报告
生成时间: $(date)
备份目录: $BACKUP_DIR
清理策略: 保留第三方登录 + 删除传统支付

========================================
需要手动清理的文件和内容
========================================

EOF

# 为每个高优先级文件生成报告
for file in "${HIGH_PRIORITY_FILES[@]}"; do
    full_path="$PROJECT_ROOT/$file"
    if [ -f "$full_path" ]; then
        echo "文件: $file" >> "$REPORT_FILE"
        echo "----------------------------------------" >> "$REPORT_FILE"

        # 搜索支付关键词
        echo "传统支付相关内容（需要删除）:" >> "$REPORT_FILE"
        for keyword in "${PAYMENT_KEYWORDS[@]}"; do
            grep -n -E "$keyword" "$full_path" 2>/dev/null | head -5 >> "$REPORT_FILE" || true
        done

        echo "" >> "$REPORT_FILE"
        echo "" >> "$REPORT_FILE"
    fi
done

# 为保留文件生成报告
echo "========================================" >> "$REPORT_FILE"
echo "保留 OAuth 内容的文件" >> "$REPORT_FILE"
echo "========================================" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

for file in "${KEEP_FILES[@]}"; do
    full_path="$PROJECT_ROOT/$file"
    if [ -f "$full_path" ]; then
        echo "文件: $file" >> "$REPORT_FILE"
        echo "----------------------------------------" >> "$REPORT_FILE"

        # 搜索 OAuth 关键词
        echo "OAuth 相关内容（保留）:" >> "$REPORT_FILE"
        for keyword in "${OAUTH_KEYWORDS[@]}"; do
            count=$(grep -c -E "$keyword" "$full_path" 2>/dev/null || echo "0")
            if [ "$count" -gt 0 ]; then
                echo "  ✓ $keyword: $count 处" >> "$REPORT_FILE"
            fi
        done

        echo "" >> "$REPORT_FILE"
        echo "" >> "$REPORT_FILE"
    fi
done

echo -e "${GREEN}✓ 报告已生成: $REPORT_FILE${NC}"
echo ""

# 步骤 6：提供手动清理指导
echo -e "${YELLOW}[5/5] 手动清理指导${NC}"
echo ""
echo -e "${BLUE}需要手动清理以下文件中的传统支付内容：${NC}"
echo ""

cat << 'EOF'
1. backend/internal/billing/CLAUDE.md
   删除章节：
   - Stripe 参考项目和架构
   - 国内/国际支付方式
   - 支付处理代码（Stripe）
   - 海外支付系统集成
   - 多币种支付转换

   保留章节：
   - 加密货币支付（AIZC、AIT、USDT）
   - 链上金库入金
   - 区块链交易记录

2. CLAUDE.md（主文档）
   删除章节：
   - 支付系统 - 国内/国际/法币支付
   - 支付系统技术栈
   - 支付相关 API

   保留章节：
   - 认证系统 - 传统第三方登录 ✅
   - OAuth 第三方登录流程图 ✅
   - OAuth 登录 API ✅
   - 加密货币支付
   - 代币经济系统

3. .claude/CLAUDE.md（项目配置）
   删除章节：
   - 传统支付相关配置

   保留章节：
   - 所有认证相关内容（OAuth + 钱包）✅

保留内容（不要删除）：
✅ 所有 OAuth/SSO 第三方登录
✅ Google/GitHub/Microsoft 登录
✅ Keycloak/NextAuth 相关
✅ Aptos 钱包登录
✅ JWT Token 认证
✅ API Key 认证
✅ 加密货币支付（AIZC、AIT、USDT）
✅ 链上金库入金
✅ 代币经济系统
EOF

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}清理准备完成！${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${BLUE}下一步操作：${NC}"
echo "1. 查看清理报告: cat $REPORT_FILE"
echo "2. 查看详细清单: cat $PROJECT_ROOT/cleanup-claude-docs-updated.md"
echo "3. 手动编辑文件，删除传统支付相关章节"
echo "4. 验证清理结果: ./scripts/verify-cleanup-updated.sh"
echo ""
echo -e "${YELLOW}如需恢复，请使用备份: $BACKUP_DIR${NC}"
echo ""

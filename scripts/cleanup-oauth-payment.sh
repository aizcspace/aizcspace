#!/bin/bash

# GAAS-PLATFORM CLAUDE.md 清理脚本
# 用途：移除所有 OAuth 第三方登录和传统支付方式相关内容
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

# OAuth 相关关键词
OAUTH_KEYWORDS=(
    "OAuth"
    "OAuth2"
    "OIDC"
    "Google.*[Ll]ogin"
    "GitHub.*[Ll]ogin"
    "Microsoft.*[Ll]ogin"
    "Keycloak"
    "NextAuth"
    "Social.*[Ll]ogin"
    "Third-party.*[Ll]ogin"
    "第三方登录"
    "账户绑定"
)

# 支付相关关键词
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
)

echo "  扫描 OAuth 相关内容..."
for keyword in "${OAUTH_KEYWORDS[@]}"; do
    count=$(grep -r -E "$keyword" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null | wc -l)
    if [ "$count" -gt 0 ]; then
        echo "    - $keyword: $count 处"
    fi
done

echo "  扫描支付相关内容..."
for keyword in "${PAYMENT_KEYWORDS[@]}"; do
    count=$(grep -r -E "$keyword" --include="CLAUDE.md" "$PROJECT_ROOT" 2>/dev/null | wc -l)
    if [ "$count" -gt 0 ]; then
        echo "    - $keyword: $count 处"
    fi
done
echo ""

# 步骤 3：列出需要处理的文件
echo -e "${YELLOW}[3/5] 需要处理的文件清单：${NC}"

HIGH_PRIORITY_FILES=(
    "frontend/src/features/auth/CLAUDE.md"
    "backend/internal/auth/CLAUDE.md"
    "backend/internal/billing/CLAUDE.md"
)

MEDIUM_PRIORITY_FILES=(
    "CLAUDE.md"
    ".claude/CLAUDE.md"
    "frontend/CLAUDE.md"
)

echo -e "${RED}  高优先级文件：${NC}"
for file in "${HIGH_PRIORITY_FILES[@]}"; do
    full_path="$PROJECT_ROOT/$file"
    if [ -f "$full_path" ]; then
        echo "    ✓ $file"
    else
        echo "    ✗ $file (不存在)"
    fi
done

echo -e "${YELLOW}  中优先级文件：${NC}"
for file in "${MEDIUM_PRIORITY_FILES[@]}"; do
    full_path="$PROJECT_ROOT/$file"
    if [ -f "$full_path" ]; then
        echo "    ✓ $file"
    else
        echo "    ✗ $file (不存在)"
    fi
done
echo ""

# 步骤 4：确认执行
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

        # 搜索 OAuth 关键词
        echo "OAuth 相关内容:" >> "$REPORT_FILE"
        for keyword in "${OAUTH_KEYWORDS[@]}"; do
            grep -n -E "$keyword" "$full_path" 2>/dev/null | head -5 >> "$REPORT_FILE" || true
        done

        # 搜索支付关键词
        echo "" >> "$REPORT_FILE"
        echo "支付相关内容:" >> "$REPORT_FILE"
        for keyword in "${PAYMENT_KEYWORDS[@]}"; do
            grep -n -E "$keyword" "$full_path" 2>/dev/null | head -5 >> "$REPORT_FILE" || true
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
echo -e "${BLUE}由于 CLAUDE.md 文件内容复杂，建议手动清理以下文件：${NC}"
echo ""

cat << 'EOF'
1. frontend/src/features/auth/CLAUDE.md
   删除章节：
   - NextAuth.js 参考项目
   - OAuth2 Proxy 架构
   - Traditional Auth - OAuth Login
   - OAuth 登录代码示例
   - OAuthButtons 组件

2. backend/internal/auth/CLAUDE.md
   删除章节：
   - Keycloak 参考项目
   - OAuth2 Proxy 参考
   - OAuth2/OIDC 架构
   - OAuth2 认证流程代码
   - OAuth2 规范

3. backend/internal/billing/CLAUDE.md
   删除章节：
   - Stripe 参考项目和架构
   - 国内/国际支付方式
   - 支付处理代码（Stripe）
   - 海外支付系统集成
   - 多币种支付转换

4. CLAUDE.md（主文档）
   删除章节：
   - 认证系统 - 传统第三方登录
   - 支付系统 - 国内/国际/法币支付
   - OAuth 第三方登录流程图
   - OAuth 登录 API
   - 支付相关 API

保留内容：
✓ Aptos 钱包登录
✓ JWT Token 认证
✓ API Key 认证
✓ 加密货币支付（AIZC、AIT、USDT）
✓ 链上金库入金
✓ 代币经济系统
EOF

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}清理准备完成！${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${BLUE}下一步操作：${NC}"
echo "1. 查看清理报告: cat $REPORT_FILE"
echo "2. 查看详细清单: cat $PROJECT_ROOT/cleanup-claude-docs.md"
echo "3. 手动编辑文件，删除相关章节"
echo "4. 验证清理结果: ./scripts/verify-cleanup.sh"
echo ""
echo -e "${YELLOW}如需恢复，请使用备份: $BACKUP_DIR${NC}"
echo ""

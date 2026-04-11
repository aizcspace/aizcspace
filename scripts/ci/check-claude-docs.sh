#!/bin/bash
#
# GAAS Platform CLAUDE.md 文档完整性检查脚本
# 用于CI/CD流程，确保所有模块都有对应的文档
#

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 计数器
ERRORS=0
WARNINGS=0

# 检查函数
check_directory() {
    local dir=$1
    local name=$2
    local missing=0
    local total=0

    echo "🔍 检查 $name 文档..."

    for subdir in "$dir"/*/; do
        if [ -d "$subdir" ]; then
            total=$((total + 1))
            if [ ! -f "$subdir/CLAUDE.md" ]; then
                echo -e "${RED}❌ 缺少文档: $subdir${NC}"
                missing=$((missing + 1))
                ERRORS=$((ERRORS + 1))
            fi
        fi
    done

    if [ $missing -eq 0 ]; then
        echo -e "${GREEN}✅ $name 文档完整 ($total 个模块)${NC}"
    else
        echo -e "${YELLOW}⚠️ $name: $missing/$total 个模块缺少文档${NC}"
    fi
}

# 检查特定文件是否存在且非空
check_file_not_empty() {
    local file=$1
    if [ ! -f "$file" ]; then
        echo -e "${RED}❌ 文件不存在: $file${NC}"
        ERRORS=$((ERRORS + 1))
        return 1
    fi

    if [ ! -s "$file" ]; then
        echo -e "${RED}❌ 文件为空: $file${NC}"
        ERRORS=$((ERRORS + 1))
        return 1
    fi

    return 0
}

# 检查文档内容完整性
check_doc_content() {
    local file=$1
    local missing_sections=""

    # 检查关键章节
    if ! grep -q "## 模块概述\|## 页面概述\|## 目录概述\|## 项目概述" "$file" 2>/dev/null; then
        missing_sections="$missing_sections 模块概述"
    fi

    if ! grep -q "## 目录结构\|## 核心功能\|## 技术栈" "$file" 2>/dev/null; then
        missing_sections="$missing_sections 目录结构/核心功能"
    fi

    if [ -n "$missing_sections" ]; then
        echo -e "${YELLOW}⚠️ $file 缺少章节:$missing_sections${NC}"
        WARNINGS=$((WARNINGS + 1))
    fi
}

echo "=========================================="
echo "GAAS Platform 文档完整性检查"
echo "=========================================="
echo ""

# 检查根目录文档
echo "📋 检查根目录文档..."
check_file_not_empty "CLAUDE.md"
check_file_not_empty ".claude/CLAUDE.md"
check_file_not_empty "docs/CLAUDE.md"

echo ""

# 检查后端模块
check_directory "backend/internal" "后端模块"

# 检查后端子模块的 .claude/CLAUDE.md
echo ""
echo "📋 检查后端子模块文档 (.claude/CLAUDE.md)..."
CLAUDE_COUNT=0
for subdir in backend/internal/*/*/.claude/; do
    if [ -d "$subdir" ]; then
        CLAUDE_COUNT=$((CLAUDE_COUNT + 1))
    fi
done
echo "   发现 $CLAUDE_COUNT 个子模块 .claude 目录"

echo ""

# 检查前端模块
check_directory "frontend/src/features" "前端Features"

# 检查Console子模块的 .claude/CLAUDE.md
echo ""
echo "📋 检查 Console 子模块文档 (.claude/CLAUDE.md)..."
CONSOLE_CLAUDE_COUNT=0
for subdir in frontend/src/features/console/*/.claude/; do
    if [ -d "$subdir" ]; then
        CONSOLE_CLAUDE_COUNT=$((CONSOLE_CLAUDE_COUNT + 1))
    fi
done
echo "   发现 $CONSOLE_CLAUDE_COUNT 个 Console 子模块 .claude 目录"

echo ""

# 检查Console子功能
check_directory "frontend/src/features/console" "Console子功能"

echo ""

# 检查关键文档内容
echo "📋 检查文档内容完整性..."
for doc in backend/internal/*/CLAUDE.md; do
    if [ -f "$doc" ]; then
        check_doc_content "$doc"
    fi
done

# 检查子模块 .claude/CLAUDE.md 内容
echo ""
echo "📋 检查子模块 .claude/CLAUDE.md 内容..."
CLAUDE_DOCS=0
SHORT_CLAUDE=0
for doc in backend/internal/*/*/.claude/CLAUDE.md; do
    if [ -f "$doc" ]; then
        CLAUDE_DOCS=$((CLAUDE_DOCS + 1))
        lines=$(wc -l < "$doc")
        if [ "$lines" -lt 30 ]; then
            echo -e "${YELLOW}⚠️ $doc 内容过短 ($lines 行)${NC}"
            SHORT_CLAUDE=$((SHORT_CLAUDE + 1))
        fi
    fi
done
echo "   检查 $CLAUDE_DOCS 个子模块 .claude/CLAUDE.md 文件"
if [ $SHORT_CLAUDE -gt 0 ]; then
    echo -e "   ${YELLOW}发现 $SHORT_CLAUDE 个内容过短的文件${NC}"
fi

echo ""

# 检查技术栈版本一致性
echo "📋 检查技术栈版本一致性..."
REACT_VERSION=$(grep -o '"react": "[^"]*"' frontend/package.json | head -1 | sed 's/.*: "\^\?\([^"]*\)".*/\1/')
GO_VERSION=$(grep -o "^go [0-9.]*" backend/go.mod | sed 's/go //')

echo "   React版本: $REACT_VERSION"
echo "   Go版本: $GO_VERSION"

# 检查文档中的版本是否一致
if ! grep -q "React.*$REACT_VERSION" docs/*.md 2>/dev/null; then
    echo -e "${YELLOW}⚠️ 文档中的React版本可能与package.json不一致${NC}"
    WARNINGS=$((WARNINGS + 1))
fi

echo ""

# 输出结果
echo "=========================================="
echo "检查结果"
echo "=========================================="
if [ $ERRORS -eq 0 ] && [ $WARNINGS -eq 0 ]; then
    echo -e "${GREEN}✅ 所有检查通过！${NC}"
    exit 0
elif [ $ERRORS -eq 0 ]; then
    echo -e "${YELLOW}⚠️ 检查完成，有 $WARNINGS 个警告${NC}"
    exit 0
else
    echo -e "${RED}❌ 检查失败，有 $ERRORS 个错误，$WARNINGS 个警告${NC}"
    exit 1
fi

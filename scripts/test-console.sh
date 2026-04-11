#!/bin/bash
#
# GAAS Platform 控制台自动化测试脚本
#

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# 配置
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

echo -e "${BLUE}GAAS Platform 控制台测试脚本${NC}"
echo ""
echo "使用方法:"
echo "  在Claude Code中执行: @gaas-testing 测试所有控制台页面"
echo "  或快捷命令: /test-console"
echo ""
echo "配置文件: $PROJECT_DIR/.claude/settings.json"
echo "MCP服务器: $PROJECT_DIR/mcp-server/gaas-testing/index.js"
echo ""
echo -e "${GREEN}测试页面: 31个控制台页面${NC}"
echo "  - 市场类: 6个"
echo "  - 工作台类: 4个"
echo "  - 区块链类: 7个"
echo "  - 系统管理类: 5个"
echo "  - 协作与社区类: 3个"
echo "  - 核心功能类: 3个"
echo "  - 其他: 3个"

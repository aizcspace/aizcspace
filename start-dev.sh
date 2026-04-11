#!/bin/bash
# start-dev.sh - 开发环境启动脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}"
echo "╔══════════════════════════════════════════════════════════════╗"
echo "║                GAAS Platform 开发环境启动                    ║"
echo "╚══════════════════════════════════════════════════════════════╝"
echo -e "${NC}"

# 检查依赖
check_dependency() {
    if ! command -v $1 &> /dev/null; then
        echo -e "${RED}❌ 缺少依赖: $1${NC}"
        return 1
    fi
    echo -e "${GREEN}✅ $1 已安装${NC}"
    return 0
}

echo ""
echo "📋 检查依赖..."
echo "----------------------------------------"

check_dependency node || exit 1
check_dependency npm || exit 1
check_dependency go || exit 1
check_dependency docker || exit 1
check_dependency kubectl || exit 1

echo ""
echo "📦 检查项目配置..."
echo "----------------------------------------"

# 检查 .claude 配置
if [ ! -d ".claude" ]; then
    echo -e "${YELLOW}⚠️  .claude 目录不存在${NC}"
else
    echo -e "${GREEN}✅ .claude 配置已存在${NC}"
fi

# 检查 MCP 服务器
if [ ! -d "mcp-server/gaas-testing" ]; then
    echo -e "${YELLOW}⚠️  MCP 服务器未安装${NC}"
else
    echo -e "${GREEN}✅ MCP 服务器已配置${NC}"

    # 检查依赖
    if [ ! -d "mcp-server/gaas-testing/node_modules" ]; then
        echo -e "${YELLOW}📦 安装 MCP 服务器依赖...${NC}"
        cd mcp-server/gaas-testing && npm install && cd ../..
    fi
fi

echo ""
echo "🚀 启动选项"
echo "----------------------------------------"
echo "1) 启动后端服务"
echo "2) 启动前端开发服务器"
echo "3) 运行控制台测试"
echo "4) 运行管理员后台测试"
echo "5) 构建并推送镜像"
echo "6) 查看K8S状态"
echo "7) 完整开发环境"
echo "q) 退出"
echo ""

read -p "请选择操作 [1-7/q]: " choice

case $choice in
    1)
        echo -e "${BLUE}🚀 启动后端服务...${NC}"
        cd backend && go run cmd/server/main.go
        ;;
    2)
        echo -e "${BLUE}🚀 启动前端开发服务器...${NC}"
        cd frontend && npm run dev
        ;;
    3)
        echo -e "${BLUE}🧪 运行控制台测试...${NC}"
        ./scripts/test-console.sh
        ;;
    4)
        echo -e "${BLUE}🧪 运行管理员后台测试...${NC}"
        ./scripts/test-admin.sh
        ;;
    5)
        echo -e "${BLUE}🐳 构建并推送镜像...${NC}"
        ./scripts/build-and-push.sh
        ;;
    6)
        echo -e "${BLUE}☸️  查看K8S状态...${NC}"
        ./scripts/status.sh
        ;;
    7)
        echo -e "${BLUE}🚀 启动完整开发环境...${NC}"

        # 启动后端
        echo -e "${YELLOW}启动后端服务...${NC}"
        cd backend && go run cmd/server/main.go &
        BACKEND_PID=$!

        # 启动前端
        echo -e "${YELLOW}启动前端开发服务器...${NC}"
        cd frontend && npm run dev &
        FRONTEND_PID=$!

        echo ""
        echo -e "${GREEN}✅ 开发环境已启动!${NC}"
        echo "后端 PID: $BACKEND_PID"
        echo "前端 PID: $FRONTEND_PID"
        echo ""
        echo "按 Ctrl+C 停止所有服务"

        wait
        ;;
    q|Q)
        echo -e "${GREEN}👋 再见!${NC}"
        exit 0
        ;;
    *)
        echo -e "${RED}❌ 无效选项${NC}"
        exit 1
        ;;
esac

#!/bin/bash
# GAAS Platform Frontend 启动脚本
# 自动配置代理环境（适用于中国网络环境）

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}============================================${NC}"
echo -e "${BLUE}  GAAS Platform Frontend 启动脚本${NC}"
echo -e "${BLUE}============================================${NC}"

# 检测是否在中国网络环境（通过检查是否可以访问 Google）
check_network() {
    echo -e "${YELLOW}检测网络环境...${NC}"
    if curl -s --max-time 3 https://www.google.com > /dev/null 2>&1; then
        echo -e "${GREEN}✓ 可以直接访问国外网络${NC}"
        return 0
    else
        echo -e "${YELLOW}⚠ 检测到需要代理才能访问国外网络${NC}"
        return 1
    fi
}

# 配置代理
setup_proxy() {
    echo -e "${YELLOW}配置代理...${NC}"

    # 代理服务器地址
    PROXY_URL="http://10.54.0.2:20171"

    # 设置环境变量
    export HTTP_PROXY="$PROXY_URL"
    export HTTPS_PROXY="$PROXY_URL"
    export http_proxy="$PROXY_URL"
    export https_proxy="$PROXY_URL"

    # 不代理的地址列表
    export NO_PROXY="localhost,127.0.0.1,10.*,192.168.*,172.16.*,172.17.*,172.18.*,172.19.*,172.20.*,172.21.*,172.22.*,172.23.*,172.24.*,172.25.*,172.26.*,172.27.*,172.28.*,172.29.*,172.30.*,172.31.*,*.local,*.aizcspace.com,*.gaas-platform.com,aizcspace.com,gaas-platform.com,keycloak.aizcspace.com,api.aizcspace.com"
    export no_proxy="$NO_PROXY"

    echo -e "${GREEN}✓ 代理已配置: $PROXY_URL${NC}"
    echo -e "${GREEN}✓ 已排除内部域名和 IP${NC}"
}

# 检查 Node.js 版本
check_node_version() {
    if ! command -v node &> /dev/null; then
        echo -e "${RED}错误: 未找到 Node.js，请先安装${NC}"
        exit 1
    fi

    NODE_VERSION=$(node -v | cut -d'v' -f2)
    REQUIRED_VERSION="18.0.0"

    if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$NODE_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
        echo -e "${RED}错误: Node.js 版本过低，需要 >= 18.0.0，当前: $NODE_VERSION${NC}"
        exit 1
    fi

    echo -e "${GREEN}✓ Node.js 版本: $NODE_VERSION${NC}"
}

# 安装依赖
install_dependencies() {
    if [ ! -d "node_modules" ]; then
        echo -e "${YELLOW}安装依赖...${NC}"
        npm install
    else
        echo -e "${GREEN}✓ 依赖已安装${NC}"
    fi
}

# 创建 .env 文件（如果不存在）
create_env_file() {
    if [ ! -f ".env" ]; then
        echo -e "${YELLOW}创建 .env 文件...${NC}"
        cat > .env << 'EOF'
# GAAS Platform Frontend 环境变量
VITE_GATEWAY_URL=http://localhost:8051
VITE_KEYCLOAK_URL=http://localhost:8080
VITE_KEYCLOAK_REALM=gaas-platform
VITE_KEYCLOAK_CLIENT_ID=gaas-frontend

# 区块链配置
VITE_APTOS_NETWORK=testnet
VITE_APTOS_NODE_URL=https://fullnode.testnet.aptoslabs.com
VITE_ARBITRUM_RPC_URL=https://arb1.arbitrum.io/rpc

# 应用配置
VITE_APP_NAME=GAAS Platform
VITE_APP_VERSION=1.0.0
VITE_APP_ENV=development
VITE_ENABLE_DEBUG=true
EOF
        echo -e "${GREEN}✓ .env 文件已创建${NC}"
    fi
}

# 主函数
main() {
    # 检查网络环境
    if ! check_network; then
        setup_proxy
    fi

    # 检查 Node.js
    check_node_version

    # 安装依赖
    install_dependencies

    # 创建 .env 文件
    create_env_file

    # 启动开发服务器
    echo -e "${BLUE}============================================${NC}"
    echo -e "${GREEN}启动开发服务器...${NC}"
    echo -e "${BLUE}============================================${NC}"
    echo ""
    echo -e "${GREEN}应用将在 http://localhost:3003 启动${NC}"
    echo -e "${YELLOW}按 Ctrl+C 停止服务器${NC}"
    echo ""

    npm run dev
}

# 运行主函数
main

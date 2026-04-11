#!/bin/bash
# test-infrastructure.sh - 测试基础设施连接

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}"
echo "╔══════════════════════════════════════════════════════════════╗"
echo "║          GAAS Platform 基础设施连接测试                      ║"
echo "╚══════════════════════════════════════════════════════════════╝"
echo -e "${NC}"

# 加载环境变量
if [ -f ".env" ]; then
    source .env
fi

# 默认值
HARVESTER_HOST=${HARVESTER_HOST:-"192.168.15.99"}
HARVESTER_USERNAME=${HARVESTER_USERNAME:-"admin"}
HARVESTER_PASSWORD=${HARVESTER_PASSWORD:-"49483041aA!a"}

VPHONE_HOST=${VPHONE_HOST:-"192.168.15.136"}
VPHONE_API_PORT=${VPHONE_API_PORT:-8080}

# 测试 Harvester
_test_harvester() {
    echo ""
    echo "📡 测试 Harvester 连接..."
    echo "   地址: https://${HARVESTER_HOST}"
    echo "   账号: ${HARVESTER_USERNAME}"
    echo ""

    # 检查网络连通性
    if ping -c 1 -W 3 ${HARVESTER_HOST} > /dev/null 2>&1; then
        echo -e "   ${GREEN}✅ 网络连通性正常${NC}"
    else
        echo -e "   ${RED}❌ 无法连接到 Harvester 服务器${NC}"
        return 1
    fi

    # 检查 API 端口
    if curl -k -s --max-time 5 https://${HARVESTER_HOST}/v1 > /dev/null 2>&1; then
        echo -e "   ${GREEN}✅ Harvester API 可访问${NC}"
    else
        echo -e "   ${YELLOW}⚠️  Harvester API 可能需要认证${NC}"
    fi

    # 测试认证
    echo "   测试认证..."
    AUTH_RESPONSE=$(curl -k -s --max-time 10 -X POST \
        "https://${HARVESTER_HOST}/v3-public/localProviders/local?action=login" \
        -H "Content-Type: application/json" \
        -d "{\"username\":\"${HARVESTER_USERNAME}\",\"password\":\"${HARVESTER_PASSWORD}\",\"responseType\":\"token\"}" 2>&1)

    if echo "$AUTH_RESPONSE" | grep -q "token"; then
        echo -e "   ${GREEN}✅ 认证成功${NC}"
        TOKEN=$(echo "$AUTH_RESPONSE" | grep -o '"token":"[^"]*' | cut -d'"' -f4)
        echo "   Token: ${TOKEN:0:20}..."

        # 测试获取虚拟机列表
        echo "   测试获取虚拟机列表..."
        VM_LIST=$(curl -k -s --max-time 10 \
            "https://${HARVESTER_HOST}/v1/harvester/kubevirt.io.virtualmachines" \
            -H "Authorization: Bearer ${TOKEN}" 2>&1)

        if echo "$VM_LIST" | grep -q "data"; then
            VM_COUNT=$(echo "$VM_LIST" | grep -o '"id":' | wc -l)
            echo -e "   ${GREEN}✅ 获取虚拟机列表成功 (找到 ${VM_COUNT} 个虚拟机)${NC}"
        fi
    else
        echo -e "   ${RED}❌ 认证失败${NC}"
        echo "   响应: ${AUTH_RESPONSE:0:200}"
    fi
}

# 测试 vPhone
test_vphone() {
    echo ""
    echo "📱 测试 vPhone 连接..."
    echo "   地址: ${VPHONE_HOST}"
    echo "   API端口: ${VPHONE_API_PORT}"
    echo ""

    # 检查网络连通性
    if ping -c 1 -W 3 ${VPHONE_HOST} > /dev/null 2>&1; then
        echo -e "   ${GREEN}✅ 网络连通性正常${NC}"
    else
        echo -e "   ${RED}❌ 无法连接到 vPhone 服务器${NC}"
        return 1
    fi

    # 检查 API 健康状态
    if curl -s --max-time 5 "http://${VPHONE_HOST}:${VPHONE_API_PORT}/api/v1/health" > /dev/null 2>&1; then
        echo -e "   ${GREEN}✅ vPhone API 健康检查通过${NC}"
    else
        echo -e "   ${YELLOW}⚠️  vPhone API 健康检查失败${NC}"
    fi

    # 检查 ADB 端口
    if nc -z -w 3 ${VPHONE_HOST} 5037 2>/dev/null; then
        echo -e "   ${GREEN}✅ ADB 端口可连接 (5037)${NC}"
    else
        echo -e "   ${YELLOW}⚠️  ADB 端口无法连接 (5037)${NC}"
    fi

    # 检查 WebSocket 端口
    if nc -z -w 3 ${VPHONE_HOST} 8081 2>/dev/null; then
        echo -e "   ${GREEN}✅ WebSocket 端口可连接 (8081)${NC}"
    else
        echo -e "   ${YELLOW}⚠️  WebSocket 端口无法连接 (8081)${NC}"
    fi
}

# 主函数
main() {
    echo ""
    echo "配置信息:"
    echo "   Harvester: ${HARVESTER_HOST}"
    echo "   vPhone: ${VPHONE_HOST}"
    echo ""

    # 检查依赖
    if ! command -v curl &> /dev/null; then
        echo -e "${RED}❌ 需要安装 curl${NC}"
        exit 1
    fi

    if ! command -v ping &> /dev/null; then
        echo -e "${RED}❌ 需要安装 ping${NC}"
        exit 1
    fi

    # 运行测试
    test_harvester
    test_vphone

    echo ""
    echo -e "${BLUE}========================================${NC}"
    echo -e "${GREEN}测试完成!${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    echo "如果需要查看详细配置，请查看:"
    echo "   - .env.example (配置模板)"
    echo "   - .claude/skills/infra/infrastructure-integration.md (技能文档)"
    echo ""
}

# 运行主函数
main

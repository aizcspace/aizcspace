#!/bin/bash
# Bifrost AI Gateway 部署脚本
# GAAS Platform 集成版

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
BIFROST_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DATA_DIR="$BIFROST_DIR/data"
LOGS_DIR="$BIFROST_DIR/logs"
CONFIG_DIR="$BIFROST_DIR/config"

# 端口配置 (GAAS 7000段)
BIFROST_API_PORT=7080
BIFROST_UI_PORT=7081
BIFROST_METRICS_PORT=7090

print_banner() {
    echo -e "${BLUE}"
    echo "╔══════════════════════════════════════════════════════════════╗"
    echo "║                  Bifrost AI Gateway                          ║"
    echo "║              GAAS Platform Deployment                        ║"
    echo "╚══════════════════════════════════════════════════════════════╝"
    echo -e "${NC}"
}

print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查依赖
check_dependencies() {
    print_status "检查依赖..."

    if ! command -v docker &> /dev/null; then
        print_error "Docker 未安装，请先安装 Docker"
        exit 1
    fi

    if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
        print_error "Docker Compose 未安装，请先安装 Docker Compose"
        exit 1
    fi

    print_success "依赖检查通过"
}

# 创建目录
setup_directories() {
    print_status "创建数据目录..."
    mkdir -p "$DATA_DIR" "$LOGS_DIR"
    chmod 755 "$DATA_DIR" "$LOGS_DIR"
    print_success "目录创建完成"
}

# 检查端口
check_ports() {
    print_status "检查端口占用..."

    local ports=($BIFROST_API_PORT $BIFROST_UI_PORT $BIFROST_METRICS_PORT)
    for port in "${ports[@]}"; do
        if netstat -tuln 2>/dev/null | grep -q ":$port " || ss -tuln 2>/dev/null | grep -q ":$port "; then
            print_warning "端口 $port 已被占用"
            read -p "是否停止占用该端口的服务? (y/n) " -n 1 -r
            echo
            if [[ $REPLY =~ ^[Yy]$ ]]; then
                sudo fuser -k "${port}/tcp" 2>/dev/null || true
                print_success "端口 $port 已释放"
            else
                print_error "请手动释放端口 $port 后重试"
                exit 1
            fi
        fi
    done

    print_success "端口检查通过"
}

# 加载环境变量
load_env() {
    if [ -f "$BIFROST_DIR/.env" ]; then
        print_status "加载环境变量..."
        source "$BIFROST_DIR/.env"
        print_success "环境变量加载完成"
    else
        print_warning "未找到 .env 文件，使用默认配置"
        print_status "建议创建 .env 文件并配置 API 密钥"
    fi
}

# 启动服务
start() {
    print_banner
    check_dependencies
    setup_directories
    check_ports
    load_env

    print_status "启动 Bifrost AI Gateway..."
    cd "$BIFROST_DIR"

    # 使用 docker compose (新命令) 或 docker-compose (旧命令)
    if docker compose version &> /dev/null; then
        docker compose up -d
    else
        docker-compose up -d
    fi

    print_success "Bifrost 服务已启动"
    echo ""
    echo -e "${GREEN}服务地址:${NC}"
    echo -e "  API 端点:   http://localhost:$BIFROST_API_PORT"
    echo -e "  Web UI:     http://localhost:$BIFROST_UI_PORT"
    echo -e "  Metrics:    http://localhost:$BIFROST_METRICS_PORT/metrics"
    echo -e "  Health:     http://localhost:$BIFROST_API_PORT/health"
    echo ""
    echo -e "${YELLOW}等待服务启动...${NC}"

    # 等待服务就绪
    local retries=30
    while [ $retries -gt 0 ]; do
        if curl -s "http://localhost:$BIFROST_API_PORT/health" > /dev/null 2>&1; then
            print_success "Bifrost 服务已就绪!"
            show_status
            return 0
        fi
        sleep 2
        retries=$((retries - 1))
        echo -n "."
    done

    print_error "服务启动超时，请检查日志: $LOGS_DIR/bifrost.log"
    return 1
}

# 停止服务
stop() {
    print_status "停止 Bifrost AI Gateway..."
    cd "$BIFROST_DIR"

    if docker compose version &> /dev/null; then
        docker compose down
    else
        docker-compose down
    fi

    print_success "Bifrost 服务已停止"
}

# 重启服务
restart() {
    stop
    sleep 2
    start
}

# 查看状态
show_status() {
    print_status "服务状态..."
    cd "$BIFROST_DIR"

    if docker compose version &> /dev/null; then
        docker compose ps
    else
        docker-compose ps
    fi

    echo ""
    print_status "健康检查..."
    if curl -s "http://localhost:$BIFROST_API_PORT/health" 2>/dev/null | python3 -m json.tool 2>/dev/null || curl -s "http://localhost:$BIFROST_API_PORT/health"; then
        echo ""
        print_success "健康检查通过"
    else
        print_error "健康检查失败"
    fi
}

# 查看日志
logs() {
    cd "$BIFROST_DIR"
    if docker compose version &> /dev/null; then
        docker compose logs -f
    else
        docker-compose logs -f
    fi
}

# 测试 API
test_api() {
    print_status "测试 Bifrost API..."

    local test_models=("openai/gpt-4o-mini" "anthropic/claude-3-haiku-20240307" "google/gemini-2.0-flash")

    echo ""
    echo "可用的路由别名:"
    curl -s "http://localhost:$BIFROST_API_PORT/v1/models" 2>/dev/null | python3 -m json.tool 2>/dev/null || print_warning "无法获取模型列表"

    echo ""
    echo "测试请求 (使用 smart 路由)..."
    curl -X POST "http://localhost:$BIFROST_API_PORT/v1/chat/completions" \
        -H "Content-Type: application/json" \
        -d '{
            "model": "smart",
            "messages": [
                {"role": "user", "content": "Hello, Bifrost! What is GAAS Platform?"}
            ],
            "max_tokens": 100
        }' 2>/dev/null | python3 -m json.tool 2>/dev/null || print_error "API 测试失败"
}

# 更新配置
update_config() {
    print_status "重新加载配置..."
    cd "$BIFROST_DIR"

    if docker compose version &> /dev/null; then
        docker compose restart bifrost
    else
        docker-compose restart bifrost
    fi

    print_success "配置已重新加载"
}

# 创建 .env 模板
create_env_template() {
    local env_file="$BIFROST_DIR/.env"
    if [ -f "$env_file" ]; then
        print_warning ".env 文件已存在"
        return
    fi

    cat > "$env_file" << 'EOF'
# Bifrost AI Gateway - 环境变量配置
# GAAS Platform 集成版

# OpenAI
OPENAI_API_KEY=sk-your-openai-key-here

# Anthropic
ANTHROPIC_API_KEY=sk-ant-your-anthropic-key-here

# Google Gemini
GOOGLE_API_KEY=your-google-api-key-here

# Cohere
COHERE_API_KEY=your-cohere-api-key-here

# Mistral
MISTRAL_API_KEY=your-mistral-api-key-here

# Groq
GROQ_API_KEY=gsk-your-groq-key-here

# DeepSeek
DEEPSEEK_API_KEY=sk-your-deepseek-key-here

# Moonshot
MOONSHOT_API_KEY=sk-your-moonshot-key-here

# OpenRouter
OPENROUTER_API_KEY=sk-or-your-openrouter-key-here

# Azure OpenAI (可选)
# AZURE_OPENAI_ENDPOINT=https://your-resource.openai.azure.com
# AZURE_OPENAI_KEY=your-azure-key

# AWS Bedrock (可选)
# AWS_REGION=us-east-1
# AWS_ACCESS_KEY_ID=your-access-key
# AWS_SECRET_ACCESS_KEY=your-secret-key

# GAAS 平台集成
GAAS_API_KEY=your-gaas-api-key
GAAS_JWT_SECRET=your-jwt-secret
WEBHOOK_SECRET=gaas-webhook-secret

# 虚拟密钥加密
VIRTUAL_KEY_ENCRYPTION_KEY=your-encryption-key-change-in-production
EOF

    chmod 600 "$env_file"
    print_success "已创建 .env 模板文件: $env_file"
    print_status "请编辑该文件，填入您的 API 密钥"
}

# 清理数据
cleanup() {
    print_warning "这将删除所有 Bifrost 数据!"
    read -p "确定要继续吗? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        stop
        rm -rf "$DATA_DIR" "$LOGS_DIR"
        print_success "数据已清理"
    fi
}

# 使用说明
usage() {
    echo "Bifrost AI Gateway 部署脚本"
    echo ""
    echo "用法: $0 [命令]"
    echo ""
    echo "命令:"
    echo "  start       启动 Bifrost 服务"
    echo "  stop        停止 Bifrost 服务"
    echo "  restart     重启 Bifrost 服务"
    echo "  status      查看服务状态"
    echo "  logs        查看服务日志"
    echo "  test        测试 API"
    echo "  update      重新加载配置"
    echo "  init        创建 .env 模板文件"
    echo "  cleanup     清理所有数据"
    echo "  help        显示帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 init     # 创建配置文件"
    echo "  $0 start    # 启动服务"
    echo "  $0 test     # 测试 API"
}

# 主函数
main() {
    case "${1:-help}" in
        start)
            start
            ;;
        stop)
            stop
            ;;
        restart)
            restart
            ;;
        status)
            show_status
            ;;
        logs)
            logs
            ;;
        test)
            test_api
            ;;
        update)
            update_config
            ;;
        init)
            create_env_template
            ;;
        cleanup)
            cleanup
            ;;
        help|--help|-h)
            usage
            ;;
        *)
            print_error "未知命令: $1"
            usage
            exit 1
            ;;
    esac
}

main "$@"

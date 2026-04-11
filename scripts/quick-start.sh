#!/bin/bash

# GAAS Platform - 快速启动脚本
# 启动必要的服务进行开发测试

set -e

echo "========================================="
echo "GAAS Platform - 快速启动"
echo "========================================="

PROJECT_ROOT="/home/anzhe/gaas-platform"

# 1. 检查必要的服务
check_services() {
    echo "[1/4] 检查必要服务..."

    # 检查 PostgreSQL
    if pg_isready -h localhost -p 5432 > /dev/null 2>&1; then
        echo "  ✓ PostgreSQL 运行中"
    else
        echo "  ✗ PostgreSQL 未运行，尝试启动..."
        sudo service postgresql start 2>/dev/null || echo "    请手动启动 PostgreSQL"
    fi

    # 检查 Redis
    if redis-cli ping > /dev/null 2>&1; then
        echo "  ✓ Redis 运行中"
    else
        echo "  ✗ Redis 未运行，尝试启动..."
        redis-server --daemonize yes 2>/dev/null || echo "    请手动启动 Redis"
    fi

    # 检查 LiteLLM
    if curl -s http://192.168.15.239:4000/health > /dev/null 2>&1; then
        echo "  ✓ LiteLLM Gateway 运行中"
    else
        echo "  ⚠ LiteLLM Gateway 可能未运行 (192.168.15.239:4000)"
    fi
}

# 2. 启动后端服务
start_backend() {
    echo ""
    echo "[2/4] 启动后端服务..."
    cd "$PROJECT_ROOT/backend"

    # 检查是否已在运行
    if curl -s http://localhost:8080/health > /dev/null 2>&1; then
        echo "  ✓ 后端服务已在运行 (端口 8080)"
    else
        echo "  启动后端服务..."
        nohup go run cmd/server/main.go > /tmp/gaas-backend.log 2>&1 &
        sleep 3

        if curl -s http://localhost:8080/health > /dev/null 2>&1; then
            echo "  ✓ 后端服务启动成功"
        else
            echo "  ✗ 后端服务启动失败，查看日志: /tmp/gaas-backend.log"
        fi
    fi
}

# 3. 启动前端服务
start_frontend() {
    echo ""
    echo "[3/4] 启动前端服务..."
    cd "$PROJECT_ROOT/frontend"

    # 检查是否已在运行
    if curl -s http://localhost:3003 > /dev/null 2>&1; then
        echo "  ✓ 前端服务已在运行 (端口 3003)"
    else
        echo "  启动前端服务..."
        nohup npm run dev > /tmp/gaas-frontend.log 2>&1 &
        sleep 5

        if curl -s http://localhost:3003 > /dev/null 2>&1; then
            echo "  ✓ 前端服务启动成功"
        else
            echo "  ⚠ 前端服务可能启动中，查看日志: /tmp/gaas-frontend.log"
        fi
    fi
}

# 4. 运行测试
run_tests() {
    echo ""
    echo "[4/4] 运行测试..."

    cd "$PROJECT_ROOT/backend"
    echo "  运行后端单元测试..."
    go test ./internal/gateway/deerflow/... -v 2>&1 | head -30 || echo "  测试完成"
}

# 显示状态
show_status() {
    echo ""
    echo "========================================="
    echo "服务状态"
    echo "========================================="

    echo ""
    echo "后端 API:"
    echo "  - 健康检查: http://localhost:8080/health"
    echo "  - API 文档: http://localhost:8080/swagger"

    echo ""
    echo "前端应用:"
    echo "  - 开发服务器: http://localhost:3003"

    echo ""
    echo "日志文件:"
    echo "  - 后端: /tmp/gaas-backend.log"
    echo "  - 前端: /tmp/gaas-frontend.log"
}

# 主函数
main() {
    check_services
    start_backend
    start_frontend
    run_tests
    show_status
}

main "$@"

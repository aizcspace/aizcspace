#!/bin/bash

# GAAS Platform - 持续开发脚本
# 用于 --dangerously-skip-permissions 模式下的自动化开发

set -e

PROJECT_ROOT="/home/anzhe/gaas-platform"
FRONTEND_ROOT="$PROJECT_ROOT/frontend"
BACKEND_ROOT="$PROJECT_ROOT/backend"

echo "========================================="
echo "GAAS Platform - 持续开发模式"
echo "========================================="

# 检查项目结构
check_structure() {
    echo "[1/5] 检查项目结构..."

    if [ ! -d "$PROJECT_ROOT" ]; then
        echo "错误: 项目根目录不存在: $PROJECT_ROOT"
        exit 1
    fi

    echo "  ✓ 项目根目录: $PROJECT_ROOT"

    if [ -d "$BACKEND_ROOT" ]; then
        echo "  ✓ 后端目录: $BACKEND_ROOT"
        echo "    - 模块数: $(find $BACKEND_ROOT/internal -maxdepth 1 -type d | wc -l)"
    else
        echo "  ✗ 后端目录不存在"
    fi

    if [ -d "$FRONTEND_ROOT" ]; then
        echo "  ✓ 前端目录: $FRONTEND_ROOT"
    else
        echo "  ✗ 前端目录不存在"
    fi
}

# 检查依赖服务
check_services() {
    echo ""
    echo "[2/5] 检查依赖服务..."

    # 检查 PostgreSQL
    if pg_isready -h localhost -p 5432 > /dev/null 2>&1; then
        echo "  ✓ PostgreSQL 运行中 (端口 5432)"
    else
        echo "  ✗ PostgreSQL 未运行"
    fi

    # 检查 Redis
    if redis-cli ping > /dev/null 2>&1; then
        echo "  ✓ Redis 运行中 (端口 6379)"
    else
        echo "  ✗ Redis 未运行"
    fi

    # 检查 LiteLLM
    if curl -s http://localhost:4000/health > /dev/null 2>&1; then
        echo "  ✓ LiteLLM Gateway 运行中 (端口 4000)"
    else
        echo "  ✗ LiteLLM Gateway 未运行"
    fi
}

# 运行测试
run_tests() {
    echo ""
    echo "[3/5] 运行测试..."

    # 后端测试
    if [ -d "$BACKEND_ROOT" ]; then
        echo "  - 运行后端测试..."
        cd "$BACKEND_ROOT"
        go test ./... -v 2>&1 | head -50 || echo "    测试完成 (可能有错误)"
    fi

    # 前端测试
    if [ -d "$FRONTEND_ROOT" ]; then
        echo "  - 运行前端测试..."
        cd "$FRONTEND_ROOT"
        npm run test 2>&1 | head -50 || echo "    测试完成 (可能有错误)"
    fi
}

# 代码质量检查
run_lint() {
    echo ""
    echo "[4/5] 代码质量检查..."

    # 后端 lint
    if [ -d "$BACKEND_ROOT" ]; then
        echo "  - 检查 Go 代码..."
        cd "$BACKEND_ROOT"
        if command -v golangci-lint &> /dev/null; then
            golangci-lint run 2>&1 | head -30 || echo "    Lint 完成"
        else
            echo "    golangci-lint 未安装，跳过"
        fi
    fi

    # 前端 lint
    if [ -d "$FRONTEND_ROOT" ]; then
        echo "  - 检查前端代码..."
        cd "$FRONTEND_ROOT"
        npm run lint 2>&1 | head -30 || echo "    Lint 完成"
    fi
}

# 构建项目
build_project() {
    echo ""
    echo "[5/5] 构建项目..."

    # 构建后端
    if [ -d "$BACKEND_ROOT" ]; then
        echo "  - 构建后端..."
        cd "$BACKEND_ROOT"
        go build -o bin/server ./cmd/server/main.go 2>&1 || echo "    构建完成 (可能有错误)"
    fi

    # 构建前端
    if [ -d "$FRONTEND_ROOT" ]; then
        echo "  - 构建前端..."
        cd "$FRONTEND_ROOT"
        npm run build 2>&1 | tail -20 || echo "    构建完成 (可能有错误)"
    fi
}

# 显示开发状态
show_status() {
    echo ""
    echo "========================================="
    echo "开发状态汇总"
    echo "========================================="

    # Git 状态
    cd "$PROJECT_ROOT"
    echo "Git 分支: $(git branch --show-current 2>/dev/null || echo 'N/A')"
    echo "未提交更改: $(git status --short 2>/dev/null | wc -l) 个文件"

    # 代码统计
    if [ -d "$BACKEND_ROOT" ]; then
        echo ""
        echo "后端代码统计:"
        find "$BACKEND_ROOT" -name "*.go" -type f 2>/dev/null | wc -l | xargs echo "  Go 文件数:"
    fi

    if [ -d "$FRONTEND_ROOT" ]; then
        echo ""
        echo "前端代码统计:"
        find "$FRONTEND_ROOT/src" -name "*.ts" -o -name "*.tsx" 2>/dev/null | wc -l | xargs echo "  TS/TSX 文件数:"
    fi
}

# 主函数
main() {
    case "${1:-all}" in
        check)
            check_structure
            check_services
            ;;
        test)
            run_tests
            ;;
        lint)
            run_lint
            ;;
        build)
            build_project
            ;;
        status)
            show_status
            ;;
        all)
            check_structure
            check_services
            run_tests
            run_lint
            build_project
            show_status
            ;;
        *)
            echo "用法: $0 [check|test|lint|build|status|all]"
            exit 1
            ;;
    esac
}

main "$@"

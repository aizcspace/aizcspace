#!/bin/bash
# GAAS Platform 完整构建和发布脚本
# 功能: 构建所有后端微服务(16个) + 前端, 推送到 registry.aizcspace.com, 更新 Helm, 部署到 K8S

set -e

# ============ 配置 ============
REGISTRY="registry.aizcspace.com/gaas"
VERSION="${VERSION:-$(date -u +%Y%m%d-%H%M%S)}"
BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
NAMESPACE="gaas-platform"
HELM_CHART="helm/gaas-platform"

# ============ 颜色输出 ============
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[ERROR]${NC} $1"; }

# ============ 打印配置 ============
echo "=========================================="
echo " GAAS Platform 完整构建发布流程"
echo "=========================================="
echo "镜像仓库: $REGISTRY"
echo "版本号: $VERSION"
echo "构建时间: $BUILD_DATE"
echo "K8S 命名空间: $NAMESPACE"
echo "=========================================="
echo ""

# ============ 检查 Docker 登录 ============
log_info "检查 Docker 仓库登录状态..."
if ! docker info > /dev/null 2>&1; then
    log_error "Docker daemon 未运行"
    exit 1
fi

# 尝试 ping 仓库
if ! curl -s "https://${REGISTRY%%/*}/v2/" > /dev/null 2>&1; then
    log_warn "无法连接到仓库 $REGISTRY"
    log_info "请确保已登录: docker login $REGISTRY"
    exit 1
fi

log_info "Docker 仓库连接正常"

# ============ 服务构建配置 ============
# 格式: 服务名:dockerfile路径:构建上下文路径
declare -A SERVICES=(
    # 后端微服务 (使用 backend/cmd 下的 Dockerfile)
    ["admin-svc"]="backend/cmd/admin-svc/Dockerfile:backend"
    ["aizc-svc"]="backend/cmd/aizc-svc/Dockerfile:backend"
    ["billing-svc"]="backend/cmd/billing-svc/Dockerfile:backend"
    ["gateway"]="backend/cmd/gateway/Dockerfile:backend"
    ["ingestion-worker"]="backend/cmd/ingestion-worker/Dockerfile:backend"
    ["knowledge-svc"]="backend/cmd/knowledge-svc/Dockerfile:backend"
    ["marketplace-svc"]="deploy/docker/marketplace-svc/Dockerfile:."
    ["miner-svc"]="deploy/docker/miner-svc/Dockerfile:."
    ["project-svc"]="backend/cmd/project-svc/Dockerfile:backend"
    ["token-svc"]="deploy/docker/token-svc/Dockerfile:."
    ["user-svc"]="deploy/docker/user-svc/Dockerfile:."
    ["vphone-agent"]="backend/Dockerfile.vphone-agent:backend"
    ["vphone-svc"]="backend/Dockerfile.vphone-svc:backend"
    ["workflow-svc"]="deploy/docker/workflow-svc/Dockerfile:."
    ["workspace-svc"]="backend/cmd/workspace-svc/Dockerfile:backend"
    ["server"]="backend/cmd/server/Dockerfile:backend"  # 主服务
)

# 前端服务
FRONTEND_SERVICES=("frontend")

# ============ 构建函数 ============
build_service() {
    local service=$1
    local dockerfile=$2
    local context=$3

    echo ""
    echo "=========================================="
    echo "构建服务: $service"
    echo "=========================================="

    # 检查 Dockerfile 是否存在
    if [ ! -f "$dockerfile" ]; then
        log_error "Dockerfile 不存在: $dockerfile"
        return 1
    fi

    # 检查构建上下文
    if [ ! -d "$context" ]; then
        log_error "构建上下文不存在: $context"
        return 1
    fi

    # 构建镜像
    log_info "正在构建 $service ..."
    echo "  Dockerfile: $dockerfile"
    echo "  上下文: $context"

    if ! docker build \
        -t "$REGISTRY/$service:$VERSION" \
        -t "$REGISTRY/$service:latest" \
        -f "$dockerfile" \
        --build-arg VERSION="$VERSION" \
        --build-arg BUILD_DATE="$BUILD_DATE" \
        "$context"; then
        log_error "构建失败: $service"
        return 1
    fi

    # 推送镜像
    log_info "推送 $service 到仓库..."
    docker push "$REGISTRY/$service:$VERSION"
    docker push "$REGISTRY/$service:latest"

    log_info "✓ $service 构建并推送完成"
    return 0
}

# ============ 批量构建 ============
log_info "开始构建后端微服务 (共 ${#SERVICES[@]} 个)..."
failed_services=()

for service in "${!SERVICES[@]}"; do
    IFS=':' read -r dockerfile context <<< "${SERVICES[$service]}"
    if ! build_service "$service" "$dockerfile" "$context"; then
        failed_services+=("$service")
    fi
done

# 构建前端
log_info "开始构建前端服务..."
for service in "${FRONTEND_SERVICES[@]}"; do
    if ! build_service "$service" "frontend/Dockerfile" "."; then
        failed_services+=("$service")
    fi
done

# ============ 构建报告 ============
echo ""
echo "=========================================="
echo "构建完成！"
echo "=========================================="
echo "版本: $VERSION"
echo "镜像仓库: $REGISTRY"
echo ""

if [ ${#failed_services[@]} -eq 0 ]; then
    echo -e "${GREEN}✓ 所有服务构建成功${NC}"
else
    echo -e "${RED}✗ 失败的构建 (${#failed_services[@]}):${NC}"
    for svc in "${failed_services[@]}"; do
        echo "  - $svc"
    done
    log_warn "部分服务构建失败，请检查后重新构建"
fi

echo ""
echo "镜像列表:"
echo "后端微服务:"
for service in "${!SERVICES[@]}"; do
    echo "  $REGISTRY/$service:$VERSION"
    echo "  $REGISTRY/$service:latest"
done
echo ""
echo "前端服务:"
for service in "${FRONTEND_SERVICES[@]}"; do
    echo "  $REGISTRY/$service:$VERSION"
    echo "  $REGISTRY/$service:latest"
done

# ============ 更新 Helm values ============
if [ ${#failed_services[@]} -eq 0 ]; then
    echo ""
    read -p "是否更新 Helm values 配置? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        log_info "更新 Helm values 配置..."
        # 生成新的 values 文件
        cp "$HELM_CHART/values.yaml" "$HELM_CHART/values.yaml.backup.$VERSION"

        # 更新镜像版本
        sed -i.bak "s/^\(\s*\)tag:.*/\1tag: \"$VERSION\"/g" "$HELM_CHART/values.yaml" 2>/dev/null || true
        sed -i.bak "s/^\(\s*\).*image:.*/\1image: $REGISTRY\/\1tag: \"$VERSION\"/g" "$HELM_CHART/values.yaml" 2>/dev/null || true

        # 更全局 imageRegistry
        sed -i.bak "s/^\(\s*\)imageRegistry:.*/\1imageRegistry: $REGISTRY/g" "$HELM_CHART/values.yaml" 2>/dev/null || true

        log_info "Helm values 已更新 (备份保存在 values.yaml.bak)"
    fi

    # ============ 部署到 K8S ============
    echo ""
    read -p "是否部署到 K8S 命名空间 $NAMESPACE? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        log_info "开始部署..."

        # 确保命名空间存在
        kubectl create namespace "$NAMESPACE" --dry-run=client -o yaml | kubectl apply -f -

        # Helm upgrade
        log_info "执行 Helm upgrade..."
        helm upgrade --install gaas-platform "$HELM_CHART" \
            --namespace "$NAMESPACE" \
            --create-namespace \
            --wait \
            --timeout 5m \
            --set global.imageRegistry="$REGISTRY" \
            --set global.version="$VERSION"

        log_info "部署完成！"

        # ============ 验证 ============
        echo ""
        read -p "是否验证部署? (y/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            log_info "等待 Pod 就绪..."
            sleep 10

            echo ""
            echo "=== Pod 状态 ==="
            kubectl get pods -n "$NAMESPACE" -o wide

            echo ""
            echo "=== Deployment 状态 ==="
            kubectl get deploy -n "$NAMESPACE"

            echo ""
            echo "=== 事件 (最近30条) ==="
            kubectl get events -n "$NAMESPACE" --sort-by='.lastTimestamp' | tail -30

            echo ""
            echo "=== 检查重启次数 ==="
            kubectl get pods -n "$NAMESPACE" --sort-by='.status.restartCount' | grep -E '(Restarts|^gaas)'

            # 检查关键服务日志
            echo ""
            echo "=== 关键服务日志 (最近50行) ==="
            for pod in $(kubectl get pods -n "$NAMESPACE" -l app.kubernetes.io/name=billing-svc -o jsonpath='{.items[0].metadata.name}' 2>/dev/null); do
                echo "--- billing-svc ($pod) ---"
                kubectl logs -n "$NAMESPACE" "$pod" --tail=50 || echo "无法获取日志"
            done
        fi
    fi
fi

log_info "脚本执行完毕！"

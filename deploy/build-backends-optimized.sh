#!/bin/bash
set -e

# 配置
REGISTRY="registry.aizcspace.com"
NAMESPACE="gaas"
VERSION=${VERSION:-$(date +%Y%m%d-%H%M%S)}
BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)

echo "=========================================="
echo "GAAS Platform 后端服务构建和推送"
echo "=========================================="
echo "镜像仓库: $REGISTRY"
echo "命名空间: $NAMESPACE"
echo "版本: $VERSION"
echo "构建时间: $BUILD_DATE"
echo "=========================================="

# 所有后端服务列表 (与 backend/cmd 目录对应)
ALL_BACKEND_SERVICES=(
    "gateway"
    "user-svc"
    "token-svc"
    "miner-svc"
    "marketplace-svc"
    "workflow-svc"
    "admin-svc"
    "billing-svc"
    "project-svc"
    "vphone-svc"
    "workspace-svc"
    "knowledge-svc"
    "ingestion-worker"
)

# 确保仓库可访问
echo "检查仓库连通性..."
if ! curl -s "http://$REGISTRY/v2/" > /dev/null 2>&1; then
    echo "警告: 无法连接到仓库 $REGISTRY"
    echo "请确保 Docker daemon 已配置 insecure-registries"
fi

# 启用 BuildKit
export DOCKER_BUILDKIT=1

# 并行构建函数（后台+等待）
build_and_push() {
    local service=$1
    local dockerfile="deploy/docker/$service/Dockerfile"
    local image_tag="$REGISTRY/$NAMESPACE/$service:$VERSION"
    local latest_tag="$REGISTRY/$NAMESPACE/$service:latest"

    echo ""
    echo "------------------------------------------"
    echo "构建: $service"
    echo "------------------------------------------"

    # Step 1: Build
    echo "[$service] 开始构建..."
    if ! docker build \
        -t "$image_tag" \
        -t "$latest_tag" \
        -f "$dockerfile" \
        --build-arg VERSION="$VERSION" \
        --build-arg BUILD_DATE="$BUILD_DATE" \
        --progress=plain \
        . 2>&1 | tee "/tmp/build-$service.log"; then
        echo "[$service] 构建失败"
        cat "/tmp/build-$service.log"
        return 1
    fi

    echo "[$service] 构建成功，开始推送..."

    # Step 2: Push versioned and latest
    for tag in "$image_tag" "$latest_tag"; do
        if ! docker push "$tag" 2>&1 | tee -a "/tmp/build-$service.log"; then
            echo "[$service] 推送失败: $tag"
            return 1
        fi
    done

    echo "[$service] ✅ 构建并推送完成"
    return 0
}

# 导出 BuildKit 并确保缓存复用
export DOCKER_BUILDKIT=1

# 启动所有构建任务（限制并发数，比如4个并行）
MAX_CONCURRENT=4
pids=()

for service in "${ALL_BACKEND_SERVICES[@]}"; do
    if [[ ! -f "deploy/docker/$service/Dockerfile" ]]; then
        echo "⚠️  $service Dockerfile 不存在，跳过"
        continue
    fi

    build_and_push "$service" &
    pids+=($!)
    echo "Started $service (PID ${pids[-1]})"

    # 控制并发数
    while [ ${#pids[@]} -ge $MAX_CONCURRENT ]; do
        # 等待任意一个完成
        wait -n 2>/dev/null || true
        # 清理已完成的 PIDs
        new_pids=()
        for pid in "${pids[@]}"; do
            if kill -0 "$pid" 2>/dev/null; then
                new_pids+=($pid)
            fi
        done
        pids=("${new_pids[@]}")
    done
done

# 等待所有剩余任务完成
echo ""
echo "等待所有构建任务完成..."
wait

echo ""
echo "=========================================="
echo "构建完成！"
echo "=========================================="
echo "镜像列表:"
for service in "${ALL_BACKEND_SERVICES[@]}"; do
    if [[ -f "deploy/docker/$service/Dockerfile" ]]; then
        echo "  - $REGISTRY/$NAMESPACE/$service:$VERSION"
    fi
done

# 验证推送
echo ""
echo "验证推送结果（示例）:"
curl -s "http://$REGISTRY/v2/$NAMESPACE/gateway/tags/list" | head -c 500 || echo "验证失败"

#!/bin/bash
# build-frontend-push.sh - GAAS Platform 前端镜像构建和推送脚本
# 推送到 registry.aizcspace.com/gaas

set -e

# 配置
REGISTRY="registry.aizcspace.com"
REPO="gaas"
IMAGE_NAME="gaas-frontend"
# 使用package.json中的版本号
VERSION=${1:-$(cat /home/anzhe/gaas-platform/frontend/package.json | grep '"version"' | head -1 | cut -d'"' -f4)}
NAMESPACE="gaas-platform"
DEPLOYMENT="gaas-frontend"
FRONTEND_DIR="/home/anzhe/gaas-platform/frontend"

echo "=========================================="
echo "🚀 GAAS Platform 前端部署工作流"
echo "=========================================="
echo "   应用: ${IMAGE_NAME}"
echo "   版本: ${VERSION}"
echo "   仓库: ${REGISTRY}/${REPO}"
echo "   K8S命名空间: ${NAMESPACE}"
echo "=========================================="
echo ""

# 检查 Docker 登录状态
if ! docker info 2>/dev/null | grep -q "Registry"; then
    echo "⚠️ 警告: 未检测到Docker登录状态"
    echo "如果需要推送镜像，请先执行: docker login ${REGISTRY}"
fi

# 步骤1: 构建前端静态文件
echo "📦 步骤1: 构建前端静态文件..."
cd ${FRONTEND_DIR}

echo "   安装依赖..."
npm install --silent

echo "   构建生产版本..."
npm run build

echo "✅ 前端构建完成"
ls -lh ${FRONTEND_DIR}/dist

# 步骤2: Docker 构建
echo ""
echo "🐳 步骤2: Docker 镜像构建..."
cd ${FRONTEND_DIR}

# 确保Dockerfile存在
if [ ! -f "Dockerfile" ]; then
    echo "❌ 未找到 Dockerfile"
    exit 1
fi

docker build \
    -t ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION} \
    -t ${REGISTRY}/${REPO}/${IMAGE_NAME}:latest \
    .

echo "✅ Docker 镜像构建完成"
docker images | grep "${REPO}/${IMAGE_NAME}" | head -5

# 步骤3: 推送镜像
echo ""
echo "📤 步骤3: 推送镜像到 ${REGISTRY}..."

# 检查是否需要推送
read -p "是否推送镜像到仓库? (y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "   推送: ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"
    docker push ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}

    echo "   推送: ${REGISTRY}/${REPO}/${IMAGE_NAME}:latest"
    docker push ${REGISTRY}/${REPO}/${IMAGE_NAME}:latest

    echo "✅ 镜像推送完成"

    # 步骤4: 更新 K8S
    echo ""
    echo "☸️  步骤4: 更新 K8S Deployment..."

    if command -v kubectl &> /dev/null; then
        echo "   更新 Deployment: ${DEPLOYMENT}"
        echo "   命名空间: ${NAMESPACE}"
        echo "   新镜像: ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"

        kubectl set image deployment/${DEPLOYMENT} \
            frontend=${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION} \
            -n ${NAMESPACE}

        kubectl annotate deployment/${DEPLOYMENT} \
            -n ${NAMESPACE} \
            kubernetes.io/change-cause="Update frontend to ${VERSION}" \
            --overwrite

        echo ""
        echo "   等待滚动更新完成..."
        kubectl rollout status deployment/${DEPLOYMENT} -n ${NAMESPACE} --timeout=300s

        echo "✅ K8S 更新完成"
        echo ""
        echo "📊 当前 Pod 状态:"
        kubectl get pods -n ${NAMESPACE} -l app=${DEPLOYMENT}
    else
        echo "⚠️  kubectl 未安装，跳过 K8S 更新"
        echo "   手动更新命令:"
        echo "   kubectl set image deployment/${DEPLOYMENT} frontend=${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION} -n ${NAMESPACE}"
    fi
else
    echo "⏭️  跳过镜像推送"
fi

echo ""
echo "=========================================="
echo "🎉 前端构建完成！"
echo "=========================================="
echo "   镜像: ${REGISTRY}/${REPO}/${IMAGE_NAME}:${VERSION}"
echo "   本地镜像已构建，可手动推送"
echo "=========================================="

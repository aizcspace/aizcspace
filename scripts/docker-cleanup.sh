#!/bin/bash
# docker-cleanup.sh - 清理Docker镜像和容器

set -e

echo "🧹 Docker 清理脚本"
echo "=========================================="
echo ""

# 停止所有停止的容器
echo "🛑 停止所有停止的容器..."
docker container prune -f

# 删除 dangling 镜像
echo "🗑️  删除 dangling 镜像..."
docker image prune -f

# 删除未使用的卷
echo "🗑️  删除未使用的卷..."
docker volume prune -f

# 删除未使用的网络
echo "🗑️  删除未使用的网络..."
docker network prune -f

# 显示清理后的状态
echo ""
echo "📊 清理后状态:"
echo "容器:"
docker ps -a | wc -l
echo "镜像:"
docker images | wc -l
echo "卷:"
docker volume ls | wc -l
echo ""
echo "✅ 清理完成!"

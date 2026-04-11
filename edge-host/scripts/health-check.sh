#!/bin/bash

# GAAS Edge Host 健康检查脚本

set -e

echo "🔍 检查 GAAS Edge Host 服务状态..."
echo ""

# 检查 CLIProxyAPI
echo "📡 CLIProxyAPI:"
if curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo "  ✓ Running (Port 8080)"
else
    echo "  ✗ Not Running"
fi

# 检查 OpenClaw
echo "🤖 OpenClaw:"
if curl -s http://localhost:8081/health > /dev/null 2>&1; then
    echo "  ✓ Running (Port 8081)"
else
    echo "  ✗ Not Running"
fi

# 检查 Vector DB
echo "🗄️  Vector DB:"
if curl -s http://localhost:8082/v1/.well-known/ready > /dev/null 2>&1; then
    echo "  ✓ Running (Port 8082)"
else
    echo "  ✗ Not Running"
fi

# 检查 FRPC
echo "🔗 FRPC:"
if docker-compose logs frpc 2>&1 | grep -q "connected"; then
    echo "  ✓ Connected to frps.gaas.ai"
else
    echo "  ✗ Not Connected"
fi

echo ""
echo "✅ 健康检查完成"

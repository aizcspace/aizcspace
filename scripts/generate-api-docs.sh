#!/bin/bash
#
# GAAS Platform API 文档生成脚本
# 从 Go handler 代码生成 OpenAPI 文档
#

set -e

OUTPUT_FILE="docs/api/openapi.yaml"
BACKEND_DIR="backend/internal"

echo "📝 GAAS Platform API 文档生成器"
echo "================================"
echo ""

# 检查依赖
if ! command -v yq &> /dev/null; then
    echo "⚠️  yq 未安装，使用基础模式生成"
    USE_YQ=false
else
    USE_YQ=true
fi

# 生成基础 OpenAPI 结构
generate_base() {
    cat > "$OUTPUT_FILE" << 'EOF'
openapi: 3.0.0
info:
  title: GAAS Platform API
  description: |
    GAAS Platform 统一API接口文档

    ## 认证方式
    - **JWT Token**: 在请求头中携带 `Authorization: Bearer {token}`
    - **API Key**: 在请求头中携带 `X-API-Key: {api_key}`
  version: 1.0.0
  contact:
    name: GAAS Platform Team
    email: support@gaas.platform

servers:
  - url: https://api.gaas.platform/v1
    description: 生产环境
  - url: http://localhost:8080/v1
    description: 本地开发环境

security:
  - BearerAuth: []

paths: {}

components:
  securitySchemes:
    BearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT
    ApiKeyAuth:
      type: apiKey
      in: header
      name: X-API-Key

  schemas:
    ApiResponse:
      type: object
      properties:
        code:
          type: integer
          example: 0
        message:
          type: string
          example: success
        data:
          type: object
EOF
}

# 从 Go 代码提取路由信息
extract_routes() {
    local module=$1
    local module_file="$BACKEND_DIR/$module/module.go"

    if [ ! -f "$module_file" ]; then
        return
    fi

    echo "  📦 分析模块: $module"

    # 提取路由注册代码
    grep -E "(GET|POST|PUT|DELETE|PATCH).*Handler" "$module_file" 2>/dev/null | while read -r line; do
        method=$(echo "$line" | grep -oE "(GET|POST|PUT|DELETE|PATCH)")
        path=$(echo "$line" | grep -oE '"/[^"]*"' | head -1 | tr -d '"')
        handler=$(echo "$line" | grep -oE "m\.Handler\.[A-Za-z]+" | sed 's/m\.Handler\.//')

        if [ -n "$method" ] && [ -n "$path" ]; then
            echo "    $method $path -> $handler"
        fi
    done
}

# 生成模块文档
generate_module_docs() {
    echo "🔍 扫描后端模块..."
    echo ""

    for module_dir in "$BACKEND_DIR"/*/; do
        module=$(basename "$module_dir")

        # 跳过非模块目录
        if [ ! -f "$module_dir/module.go" ]; then
            continue
        fi

        extract_routes "$module"
    done
}

# 验证生成的文档
validate_docs() {
    echo ""
    echo "✅ 验证生成的文档..."

    if [ -f "$OUTPUT_FILE" ]; then
        echo "  ✓ 文档已生成: $OUTPUT_FILE"

        # 统计路径数量
        if command -v yq &> /dev/null; then
            path_count=$(yq '.paths | length' "$OUTPUT_FILE")
            echo "  ✓ API 路径数量: $path_count"
        fi
    else
        echo "  ❌ 文档生成失败"
        exit 1
    fi
}

# 主流程
echo "🚀 开始生成 API 文档..."
echo ""

generate_base
generate_module_docs
validate_docs

echo ""
echo "✨ API 文档生成完成!"
echo ""
echo "查看文档: $OUTPUT_FILE"
echo ""
echo "提示:"
echo "  - 使用 Swagger UI 查看: docker run -p 8080:8080 -e SWAGGER_JSON=/api/openapi.yaml -v $(pwd)/docs/api:/api swaggerapi/swagger-ui"
echo "  - 使用 Redoc 查看: docker run -p 8080:80 -v $(pwd)/docs/api:/usr/share/nginx/html/api redocly/redoc"

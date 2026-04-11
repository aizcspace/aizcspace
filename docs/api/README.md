# GAAS Platform API Documentation

GAAS Platform 完整的 OpenAPI 3.0 规范文档。

## 目录结构

```
docs/api/
├── openapi.yaml          # 主规范文件（包含所有API端点）
├── README.md            # 本文档
├── paths/               # API路径定义
│   ├── auth.yaml       # 认证相关
│   ├── users.yaml      # 用户管理
│   ├── workspaces.yaml # 工作空间
│   ├── workflows.yaml  # 工作流
│   ├── miners.yaml     # 矿工中心
│   ├── dex.yaml        # DEX交易
│   ├── tokens.yaml     # 代币经济
│   ├── billing.yaml    # 计费系统
│   ├── marketplace.yaml # AI市场
│   ├── knowledge.yaml  # 知识库
│   └── webhooks.yaml   # Webhook管理
├── schemas/            # 数据模型定义
│   ├── User.yaml       # 用户模型
│   ├── Workspace.yaml  # 工作空间模型
│   ├── Workflow.yaml   # 工作流模型
│   ├── Miner.yaml      # 矿工模型
│   ├── Order.yaml      # 订单模型
│   ├── Token.yaml      # 代币模型
│   └── common.yaml     # 通用模型
└── examples/           # 示例代码
    ├── curl.md         # cURL示例
    ├── python.md       # Python示例
    ├── javascript.md   # JavaScript/TypeScript示例
    └── go.md           # Go示例
```

## 认证方式

API支持以下认证方式：

### 1. JWT Token 认证（推荐）
```
Authorization: Bearer {jwt_token}
```

### 2. API Key 认证
```
X-API-Key: {your_api_key}
```

### 3. 钱包签名认证（Web3）
```
X-Wallet-Address: {wallet_address}
X-Wallet-Signature: {signature}
X-Wallet-Message: {message}
```

## API端点概览

| 模块 | 端点前缀 | 描述 |
|------|----------|------|
| Authentication | `/auth/*` | 用户认证、登录、注册 |
| Users | `/users/*` | 用户管理 |
| Workspaces | `/workspaces/*` | 工作空间管理（AIZC） |
| Workflows | `/workflows/*` | 工作流编排 |
| Miners | `/miners/*` | 矿工中心 |
| DEX | `/dex/*` | 去中心化交易 |
| Tokens | `/tokens/*` | 代币经济系统 |
| Billing | `/billing/*` | 计费与订阅 |
| Marketplace | `/marketplace/*` | AI市场 |
| Knowledge | `/knowledge/*` | 知识库（RAG） |
| Webhooks | `/webhooks/*` | Webhook管理 |

## 错误码

| 错误码 | HTTP状态码 | 说明 |
|--------|------------|------|
| 0 | 200 | 成功 |
| 400 | 400 | 请求参数错误 |
| 401 | 401 | 未授权/Token过期 |
| 403 | 403 | 禁止访问/权限不足 |
| 404 | 404 | 资源不存在 |
| 409 | 409 | 资源冲突 |
| 429 | 429 | 请求过于频繁 |
| 500 | 500 | 服务器内部错误 |
| 502 | 502 | 网关错误 |
| 503 | 503 | 服务不可用 |

## 分页

列表接口使用游标分页：

```
GET /api/v1/users?cursor=xxx&limit=20
```

响应包含分页信息：

```json
{
  "data": [...],
  "pagination": {
    "has_more": true,
    "next_cursor": "xxx",
    "total": 100
  }
}
```

## 限流

- 普通 API: 1000 请求/分钟
- 矿工 API: 5000 请求/分钟
- DEX API: 10000 请求/分钟

超过限流限制会返回 429 错误码。

## SDK

官方提供以下SDK：

- [Go SDK](https://github.com/gaas-platform/go-sdk)
- [Python SDK](https://github.com/gaas-platform/python-sdk)
- [TypeScript SDK](https://github.com/gaas-platform/ts-sdk)

## 示例代码

查看 `examples/` 目录获取各语言的完整示例代码：

- [cURL 示例](./examples/curl.md)
- [Python 示例](./examples/python.md)
- [JavaScript/TypeScript 示例](./examples/javascript.md)
- [Go 示例](./examples/go.md)

## 环境

- 生产环境: `https://api.gaas.platform/v1`
- 预发布环境: `https://api-staging.gaas.platform/v1`
- 本地开发: `http://localhost:8080/v1`

## 验证OpenAPI规范

使用Swagger CLI验证规范文件：

```bash
# 安装Swagger CLI
npm install -g @apidevtools/swagger-cli

# 验证主规范文件
swagger-cli validate openapi.yaml

# 合并所有文件
swagger-cli bundle openapi.yaml -o openapi-bundled.yaml
```

## 生成客户端代码

使用OpenAPI Generator生成客户端代码：

```bash
# 安装OpenAPI Generator
npm install -g @openapitools/openapi-generator-cli

# 生成Go客户端
openapi-generator-cli generate -i openapi.yaml -g go -o ./go-client

# 生成Python客户端
openapi-generator-cli generate -i openapi.yaml -g python -o ./python-client

# 生成TypeScript客户端
openapi-generator-cli generate -i openapi.yaml -g typescript-axios -o ./ts-client
```

## 参考

- [OpenAPI 3.0 Specification](https://swagger.io/specification/)
- [Stripe API Documentation](https://stripe.com/docs/api) - 参考了API文档结构
- [GitHub REST API](https://docs.github.com/en/rest) - 参考了错误处理

## 贡献

如果您发现API文档中的问题或有改进建议，请提交Issue或Pull Request。

## 许可证

MIT License

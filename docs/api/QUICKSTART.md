# GAAS Platform API 快速开始

## 1. 获取 API Key

1. 登录 GAAS Platform 控制台: https://console.gaas.platform
2. 进入 Settings > API Keys
3. 点击 "Create New API Key"
4. 保存生成的 API Key

## 2. 第一个 API 调用

### cURL

```bash
curl -X GET https://api.gaas.platform/v1/users/me \\
  -H "Authorization: Bearer YOUR_API_KEY"
```

### Python

```python
import requests

api_key = "YOUR_API_KEY"
headers = {"Authorization": f"Bearer {api_key}"}

response = requests.get(
    "https://api.gaas.platform/v1/users/me",
    headers=headers
)

print(response.json())
```

### JavaScript

```javascript
const axios = require('axios');

const client = axios.create({
  baseURL: 'https://api.gaas.platform/v1',
  headers: { 'Authorization': 'Bearer YOUR_API_KEY' }
});

client.get('/users/me')
  .then(response => console.log(response.data))
  .catch(error => console.error(error));
```

### Go

```go
package main

import (
    "fmt"
    "net/http"
    "io"
)

func main() {
    req, _ := http.NewRequest("GET", "https://api.gaas.platform/v1/users/me", nil)
    req.Header.Set("Authorization", "Bearer YOUR_API_KEY")
    
    client := &http.Client{}
    resp, _ := client.Do(req)
    defer resp.Body.Close()
    
    body, _ := io.ReadAll(resp.Body)
    fmt.Println(string(body))
}
```

## 3. 常见操作

### 创建工作空间

```bash
curl -X POST https://api.gaas.platform/v1/workspaces \\
  -H "Authorization: Bearer YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "My Workspace",
    "description": "My first workspace",
    "settings": {
      "default_model": "claude-sonnet-4.5",
      "rag_enabled": true
    }
  }'
```

### 创建工作流

```bash
WORKSPACE_ID="ws_xxx"

curl -X POST https://api.gaas.platform/v1/workflows \\
  -H "Authorization: Bearer YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d "{
    \"name\": \"Hello Workflow\",
    \"workspace_id\": \"$WORKSPACE_ID\",
    \"nodes\": [
      {
        \"id\": \"start\",
        \"type\": \"trigger\",
        \"position\": {\"x\": 100, \"y\": 100},
        \"data\": {\"label\": \"Start\"}
      },
      {
        \"id\": \"llm\",
        \"type\": \"llm\",
        \"position\": {\"x\": 300, \"y\": 100},
        \"data\": {
          \"model\": \"claude-sonnet-4.5\",
          \"prompt\": \"Say hello!\"
        }
      }
    ],
    \"edges\": [
      {\"source\": \"start\", \"target\": \"llm\"}
    ]
  }"
```

### 执行工作流

```bash
WORKFLOW_ID="wf_xxx"

curl -X POST "https://api.gaas.platform/v1/workflows/$WORKFLOW_ID/execute" \\
  -H "Authorization: Bearer YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "inputs": {},
    "sync": true
  }'
```

### 查询代币余额

```bash
curl -X GET https://api.gaas.platform/v1/tokens/AIZC/balance \\
  -H "Authorization: Bearer YOUR_API_KEY"
```

## 4. 错误处理

所有 API 响应都包含 `code` 字段：

- `code: 0` - 成功
- `code: 400` - 请求参数错误
- `code: 401` - 未授权，Token 过期
- `code: 403` - 权限不足
- `code: 404` - 资源不存在
- `code: 429` - 请求过于频繁
- `code: 500` - 服务器错误

## 5. 分页处理

列表接口返回分页信息：

```json
{
  "data": [...],
  "pagination": {
    "has_more": true,
    "next_cursor": "abc123",
    "total": 100
  }
}
```

获取下一页：

```bash
curl -X GET "https://api.gaas.platform/v1/workspaces?cursor=abc123&limit=20" \\
  -H "Authorization: Bearer YOUR_API_KEY"
```

## 6. Webhook

订阅事件通知：

```bash
curl -X POST https://api.gaas.platform/v1/webhooks \\
  -H "Authorization: Bearer YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "url": "https://your-app.com/webhooks/gaas",
    "events": ["workflow.executed", "order.filled"],
    "secret": "your_webhook_secret"
  }'
```

## 7. 更多资源

- [完整 API 参考](./openapi.yaml)
- [cURL 示例](./examples/curl.md)
- [Python 示例](./examples/python.md)
- [JavaScript 示例](./examples/javascript.md)
- [Go 示例](./examples/go.md)

## 8. 获取帮助

- 文档: https://docs.gaas.platform
- 支持: support@gaas.platform
- GitHub: https://github.com/gaas-platform

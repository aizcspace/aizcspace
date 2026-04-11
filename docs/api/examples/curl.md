# cURL 示例代码

## 认证

### 用户登录
```bash
curl -X POST https://api.gaas.platform/v1/auth/login \\
  -H "Content-Type: application/json" \\
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }'
```

### 钱包登录 - 获取Nonce
```bash
curl -X GET "https://api.gaas.platform/v1/auth/wallet/nonce?wallet_address=0x1234567890abcdef" \\
  -H "Content-Type: application/json"
```

### 钱包登录 - 验证签名
```bash
curl -X POST https://api.gaas.platform/v1/auth/wallet/verify \\
  -H "Content-Type: application/json" \\
  -d '{
    "wallet_address": "0x1234567890abcdef",
    "signature": "0xabcdef1234567890...",
    "message": "Sign this message to login: nonce_123456",
    "chain": "aptos"
  }'
```

## 用户管理

### 获取当前用户信息
```bash
curl -X GET https://api.gaas.platform/v1/users/me \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 更新用户信息
```bash
curl -X PATCH https://api.gaas.platform/v1/users/me \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{
    "username": "newusername",
    "bio": "AI enthusiast and developer"
  }'
```

### 获取用户列表
```bash
curl -X GET "https://api.gaas.platform/v1/users?limit=20&cursor=abc123" \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## 工作空间

### 创建工作空间
```bash
curl -X POST https://api.gaas.platform/v1/workspaces \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "AI Development",
    "description": "Development workspace for AI projects",
    "settings": {
      "default_model": "claude-sonnet-4.5",
      "rag_enabled": true,
      "mcp_enabled": true
    }
  }'
```

### 获取工作空间列表
```bash
curl -X GET "https://api.gaas.platform/v1/workspaces?limit=20" \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 更新工作空间
```bash
curl -X PATCH https://api.gaas.platform/v1/workspaces/ws_9xY4mN2kP8qL6vB3 \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "Updated Workspace Name",
    "settings": {
      "default_model": "gpt-4"
    }
  }'
```

### 删除工作空间
```bash
curl -X DELETE https://api.gaas.platform/v1/workspaces/ws_9xY4mN2kP8qL6vB3 \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## 工作流

### 创建工作流
```bash
curl -X POST https://api.gaas.platform/v1/workflows \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "Data Processing Pipeline",
    "description": "Process and analyze data",
    "workspace_id": "ws_9xY4mN2kP8qL6vB3",
    "nodes": [
      {
        "id": "node_1",
        "type": "trigger",
        "position": {"x": 100, "y": 100},
        "data": {"label": "Start"}
      },
      {
        "id": "node_2",
        "type": "llm",
        "position": {"x": 300, "y": 100},
        "data": {
          "model": "claude-sonnet-4.5",
          "prompt": "Analyze: {{input.data}}"
        }
      }
    ],
    "edges": [
      {"source": "node_1", "target": "node_2"}
    ]
  }'
```

### 执行工作流
```bash
curl -X POST https://api.gaas.platform/v1/workflows/wf_abc123/execute \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{
    "inputs": {
      "data": "Sample data to process"
    },
    "sync": false
  }'
```

## 矿工中心

### 注册矿工
```bash
curl -X POST https://api.gaas.platform/v1/miners \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "GPU Miner Node 01",
    "hardware": {
      "cpu": "AMD EPYC 7742",
      "memory": "512GB DDR4",
      "gpu": "8x NVIDIA A100 80GB",
      "storage": "10TB NVMe SSD",
      "network": "10Gbps"
    }
  }'
```

### 获取矿工收益
```bash
curl -X GET "https://api.gaas.platform/v1/miners/mnr_abc123/earnings?period=day" \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## DEX 交易

### 获取交易对列表
```bash
curl -X GET https://api.gaas.platform/v1/dex/pairs \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 创建订单
```bash
curl -X POST https://api.gaas.platform/v1/dex/orders \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "X-Wallet-Signature: YOUR_WALLET_SIGNATURE" \\
  -H "Content-Type: application/json" \\
  -d '{
    "pair_id": "pair_aizc_ait",
    "side": "buy",
    "type": "limit",
    "price": "2.50",
    "amount": "100",
    "time_in_force": "GTC"
  }'
```

### 代币兑换
```bash
curl -X POST https://api.gaas.platform/v1/dex/swap \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "X-Wallet-Signature: YOUR_WALLET_SIGNATURE" \\
  -H "Content-Type: application/json" \\
  -d '{
    "from_token": "AIZC",
    "to_token": "AIT",
    "amount_in": "100",
    "min_amount_out": "245",
    "slippage_tolerance": 0.5
  }'
```

## 代币

### 获取代币余额
```bash
curl -X GET https://api.gaas.platform/v1/tokens/AIZC/balance \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 转账代币
```bash
curl -X POST https://api.gaas.platform/v1/tokens/AIZC/transfer \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "X-Wallet-Signature: YOUR_WALLET_SIGNATURE" \\
  -H "Content-Type: application/json" \\
  -d '{
    "to_address": "0x1234567890abcdef",
    "amount": "100.50",
    "memo": "Payment for services"
  }'
```

### 质押代币
```bash
curl -X POST https://api.gaas.platform/v1/tokens/AIZC/stake \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "X-Wallet-Signature: YOUR_WALLET_SIGNATURE" \\
  -H "Content-Type: application/json" \\
  -d '{
    "amount": "1000",
    "duration_days": 30,
    "auto_compound": true
  }'
```

## 计费

### 获取订阅信息
```bash
curl -X GET https://api.gaas.platform/v1/billing/subscription \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 创建订阅
```bash
curl -X POST https://api.gaas.platform/v1/billing/subscription \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{
    "plan_id": "plan_pro",
    "payment_method_id": "pm_123456"
  }'
```

## 知识库

### 查询知识库
```bash
curl -X POST https://api.gaas.platform/v1/knowledge/bases/kb_abc123/query \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{
    "query": "What are the main features?",
    "top_k": 5,
    "filters": {
      "tags": ["features"]
    }
  }'
```

### 上传文档
```bash
curl -X POST https://api.gaas.platform/v1/knowledge/bases/kb_abc123/documents \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -F "file=@document.pdf" \\
  -F 'metadata={"title": "Product Doc", "tags": ["product"]}'
```

## Webhook

### 创建Webhook
```bash
curl -X POST https://api.gaas.platform/v1/webhooks \\
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \\
  -H "Content-Type: application/json" \\
  -d '{
    "url": "https://example.com/webhooks/gaas",
    "events": ["workflow.executed", "order.filled"],
    "secret": "whsec_1234567890abcdef"
  }'
```

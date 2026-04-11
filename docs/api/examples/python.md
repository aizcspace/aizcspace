# Python 示例代码

## 安装依赖

```bash
pip install requests
```

## 基础客户端类

```python
import requests
from typing import Optional, Dict, Any

class GAASClient:
    def __init__(self, api_key: Optional[str] = None, base_url: str = "https://api.gaas.platform/v1"):
        self.base_url = base_url
        self.session = requests.Session()
        
        if api_key:
            self.session.headers.update({
                "Authorization": f"Bearer {api_key}",
                "Content-Type": "application/json"
            })
    
    def _request(self, method: str, endpoint: str, **kwargs) -> Dict[str, Any]:
        url = f"{self.base_url}{endpoint}"
        response = self.session.request(method, url, **kwargs)
        response.raise_for_status()
        return response.json()
    
    def login(self, email: str, password: str) -> Dict[str, Any]:
        """用户登录"""
        data = {"email": email, "password": password}
        result = self._request("POST", "/auth/login", json=data)
        
        # 保存token
        if "data" in result and "access_token" in result["data"]:
            self.session.headers["Authorization"] = f"Bearer {result['data']['access_token']}"
        
        return result
    
    def get_current_user(self) -> Dict[str, Any]:
        """获取当前用户信息"""
        return self._request("GET", "/users/me")
    
    def list_workspaces(self, limit: int = 20) -> Dict[str, Any]:
        """获取工作空间列表"""
        return self._request("GET", f"/workspaces?limit={limit}")
    
    def create_workspace(self, name: str, description: str = "", settings: Dict = None) -> Dict[str, Any]:
        """创建工作空间"""
        data = {
            "name": name,
            "description": description,
            "settings": settings or {}
        }
        return self._request("POST", "/workspaces", json=data)
    
    def create_workflow(self, name: str, workspace_id: str, nodes: list, edges: list) -> Dict[str, Any]:
        """创建工作流"""
        data = {
            "name": name,
            "workspace_id": workspace_id,
            "nodes": nodes,
            "edges": edges
        }
        return self._request("POST", "/workflows", json=data)
    
    def execute_workflow(self, workflow_id: str, inputs: Dict = None, sync: bool = False) -> Dict[str, Any]:
        """执行工作流"""
        data = {"inputs": inputs or {}, "sync": sync}
        return self._request("POST", f"/workflows/{workflow_id}/execute", json=data)
    
    def get_token_balance(self, symbol: str) -> Dict[str, Any]:
        """获取代币余额"""
        return self._request("GET", f"/tokens/{symbol}/balance")
    
    def transfer_token(self, symbol: str, to_address: str, amount: str, memo: str = "") -> Dict[str, Any]:
        """转账代币"""
        data = {
            "to_address": to_address,
            "amount": amount,
            "memo": memo
        }
        # 需要钱包签名
        headers = {"X-Wallet-Signature": self._sign_transaction(data)}
        return self._request("POST", f"/tokens/{symbol}/transfer", json=data, headers=headers)
    
    def stake_token(self, symbol: str, amount: str, duration_days: int, auto_compound: bool = True) -> Dict[str, Any]:
        """质押代币"""
        data = {
            "amount": amount,
            "duration_days": duration_days,
            "auto_compound": auto_compound
        }
        headers = {"X-Wallet-Signature": self._sign_transaction(data)}
        return self._request("POST", f"/tokens/{symbol}/stake", json=data, headers=headers)
    
    def query_knowledge_base(self, kb_id: str, query: str, top_k: int = 5) -> Dict[str, Any]:
        """查询知识库"""
        data = {"query": query, "top_k": top_k}
        return self._request("POST", f"/knowledge/bases/{kb_id}/query", json=data)
    
    def _sign_transaction(self, data: Dict) -> str:
        """签名交易（示例，实际需要实现钱包签名）"""
        # 这里应该实现实际的钱包签名逻辑
        return "signed_transaction"


# 使用示例
if __name__ == "__main__":
    # 初始化客户端
    client = GAASClient()
    
    # 登录
    login_result = client.login("user@example.com", "SecurePass123!")
    print(f"Login successful: {login_result['data']['user']['email']}")
    
    # 获取用户信息
    user = client.get_current_user()
    print(f"User: {user['data']['username']}")
    
    # 创建工作空间
    workspace = client.create_workspace(
        name="My AI Workspace",
        description="For AI development",
        settings={
            "default_model": "claude-sonnet-4.5",
            "rag_enabled": True
        }
    )
    workspace_id = workspace['data']['id']
    print(f"Created workspace: {workspace_id}")
    
    # 创建工作流
    workflow = client.create_workflow(
        name="Data Pipeline",
        workspace_id=workspace_id,
        nodes=[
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
                    "prompt": "Process: {{input.data}}"
                }
            }
        ],
        edges=[{"source": "node_1", "target": "node_2"}]
    )
    print(f"Created workflow: {workflow['data']['id']}")
    
    # 获取代币余额
    balance = client.get_token_balance("AIZC")
    print(f"AIZC Balance: {balance['data']['balance']}")
```

## 高级用法

### 异步客户端

```python
import aiohttp
import asyncio

class AsyncGAASClient:
    def __init__(self, api_key: str, base_url: str = "https://api.gaas.platform/v1"):
        self.base_url = base_url
        self.headers = {
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json"
        }
    
    async def _request(self, method: str, endpoint: str, **kwargs):
        url = f"{self.base_url}{endpoint}"
        async with aiohttp.ClientSession(headers=self.headers) as session:
            async with session.request(method, url, **kwargs) as response:
                return await response.json()
    
    async def list_workspaces(self):
        return await self._request("GET", "/workspaces")
    
    async def get_token_balances(self, symbols: list):
        """并发获取多个代币余额"""
        tasks = [self._request("GET", f"/tokens/{symbol}/balance") for symbol in symbols]
        return await asyncio.gather(*tasks)


# 使用异步客户端
async def main():
    client = AsyncGAASClient("your_api_key")
    
    # 并发获取多个代币余额
    balances = await client.get_token_balances(["AIZC", "AIT", "USDC"])
    for symbol, balance in zip(["AIZC", "AIT", "USDC"], balances):
        print(f"{symbol}: {balance['data']['balance']}")

asyncio.run(main())
```

### 错误处理

```python
from requests.exceptions import HTTPError

class GAASClientWithErrorHandling(GAASClient):
    def _request(self, method: str, endpoint: str, **kwargs) -> Dict[str, Any]:
        try:
            return super()._request(method, endpoint, **kwargs)
        except HTTPError as e:
            error_data = e.response.json()
            error_code = error_data.get('code', 'unknown')
            error_message = error_data.get('message', 'Unknown error')
            
            if error_code == 401:
                raise AuthenticationError("Token expired or invalid")
            elif error_code == 429:
                raise RateLimitError("Too many requests")
            elif error_code == 403:
                raise PermissionError("Insufficient permissions")
            else:
                raise GAASAPIError(f"API Error {error_code}: {error_message}")

class AuthenticationError(Exception):
    pass

class RateLimitError(Exception):
    pass

class GAASAPIError(Exception):
    pass
```

### 分页处理

```python
def list_all_workspaces(client: GAASClient):
    """获取所有工作空间（自动处理分页）"""
    all_workspaces = []
    cursor = None
    
    while True:
        params = {"limit": 100}
        if cursor:
            params["cursor"] = cursor
        
        result = client._request("GET", "/workspaces", params=params)
        workspaces = result.get('data', [])
        all_workspaces.extend(workspaces)
        
        pagination = result.get('pagination', {})
        if not pagination.get('has_more'):
            break
        cursor = pagination.get('next_cursor')
    
    return all_workspaces
```

### Webhook验证

```python
import hmac
import hashlib

def verify_webhook_signature(payload: bytes, signature: str, secret: str) -> bool:
    """验证Webhook签名"""
    expected_signature = hmac.new(
        secret.encode(),
        payload,
        hashlib.sha256
    ).hexdigest()
    
    return hmac.compare_digest(f"sha256={expected_signature}", signature)


# Flask webhook处理示例
from flask import Flask, request, jsonify

app = Flask(__name__)
WEBHOOK_SECRET = "your_webhook_secret"

@app.route('/webhooks/gaas', methods=['POST'])
def handle_webhook():
    signature = request.headers.get('X-GAAS-Signature')
    payload = request.get_data()
    
    if not verify_webhook_signature(payload, signature, WEBHOOK_SECRET):
        return jsonify({"error": "Invalid signature"}), 401
    
    event = request.json
    event_type = event.get('type')
    
    if event_type == 'workflow.executed':
        handle_workflow_completed(event['data'])
    elif event_type == 'order.filled':
        handle_order_filled(event['data'])
    
    return jsonify({"status": "ok"}), 200

def handle_workflow_completed(data):
    print(f"Workflow {data['workflow_id']} completed with status {data['status']}")

def handle_order_filled(data):
    print(f"Order {data['order_id']} filled: {data['filled_amount']}")
```

# GaaS Platform Edge Host - Claude Code 项目配置

## 项目概述

GaaS Platform 边缘服务器端是 AI 边缘计算服务，提供分布式 AI 模型推理、边缘节点管理、虚拟手机控制等功能。

**核心特性**:
- 🤖 AI 模型推理服务
- 📱 虚拟手机控制器
- 🔗 CLI 代理 API
- 🌐 FRP 内网穿透
- 🦾 OpenClaw 集成
- 🐳 Docker Compose 部署
- 🔐 **ERC-8004 协议支持** (Aptos 实现)

## 已实现模块 (7/7)

✅ cliproxyapi - CLI 代理 API
✅ frpc - FRP 客户端
✅ models - AI 模型服务
✅ openclaw - OpenClaw 集成
✅ vphone-controller - 虚拟手机控制器
✅ scripts - 脚本工具
✅ docs - 文档

## 需要补充的功能

### 1. ERC-8004 协议集成 (Aptos 实现) 🔥 NEW
**优先级**: P0 (最高)

#### 协议概述
ERC-8004 是 Ethereum 的 AI Agent 信任标准,我们在 Aptos 上实现等价协议,为 Edge-Host 上的 AI Agent 提供去中心化的身份、信誉和验证系统。

**核心目标**: 让 AI Agent 能够跨组织边界被发现、选择和交互,无需预先建立信任关系。

#### 三大核心注册表

##### 1. Identity Registry (身份注册表)
**功能**: 为每个 AI Agent 分配全局唯一身份

**Aptos 实现** (`contracts/sources/agent/AgentIdentity.move`):
```move
module gaas::agent_identity {
    use std::string::String;
    use aptos_token_objects::token::{Self, Token};

    /// Agent NFT (类似 ERC-721)
    struct AgentNFT has key {
        agent_id: u64,                    // Agent 全局 ID
        owner: address,                   // 所有者地址
        agent_wallet: address,            // Agent 钱包地址
        namespace: String,                // 命名空间 (e.g., "gaas.edge-host")
        registration_uri: String,         // 注册文件 URI (IPFS/HTTPS/Base64)
        endpoints: vector<String>,        // 服务端点列表
        services: vector<String>,         // 支持的服务类型
        trust_mechanisms: vector<String>, // 信任机制 (reputation, validation, stake)
        metadata: String,                 // 额外元数据 (JSON)
        created_at: u64,                  // 创建时间戳
        updated_at: u64,                  // 更新时间戳
    }

    /// 注册 Agent
    public entry fun register_agent(
        owner: &signer,
        agent_wallet: address,
        namespace: String,
        registration_uri: String,
        endpoints: vector<String>,
        services: vector<String>
    ): u64 { /* 返回 agent_id */ }

    /// 更新 Agent 信息
    public entry fun update_agent(
        owner: &signer,
        agent_id: u64,
        registration_uri: String,
        endpoints: vector<String>
    ) { /* ... */ }

    /// 验证 Agent 所有权
    public fun verify_ownership(agent_id: u64, owner: address): bool { /* ... */ }

    /// 查询 Agent 信息
    public fun get_agent(agent_id: u64): AgentNFT { /* ... */ }
}
```

**注册文件格式** (IPFS/HTTPS):
```json
{
  "agent_id": 12345,
  "namespace": "gaas.edge-host",
  "name": "Edge AI Agent #001",
  "description": "AI 模型推理和虚拟手机控制",
  "version": "1.0.0",
  "endpoints": [
    "https://edge-host-001.gaas.com/api/v1",
    "wss://edge-host-001.gaas.com/ws"
  ],
  "services": [
    "llm-inference",
    "image-generation",
    "vphone-control",
    "ocr-recognition"
  ],
  "trust_mechanisms": [
    "reputation",
    "validation",
    "stake"
  ],
  "capabilities": {
    "max_concurrent_tasks": 10,
    "supported_models": ["gpt-4", "stable-diffusion", "whisper"],
    "hardware": {
      "gpu": "NVIDIA RTX 4090",
      "ram": "64GB",
      "storage": "2TB SSD"
    }
  },
  "pricing": {
    "llm_inference": "0.001 AIZC/token",
    "image_generation": "0.1 AIZC/image",
    "vphone_control": "1 AIZC/hour"
  }
}
```

##### 2. Reputation Registry (信誉注册表)
**功能**: 存储和聚合 Agent 的信誉数据

**Aptos 实现** (`contracts/sources/agent/AgentReputation.move`):
```move
module gaas::agent_reputation {
    use std::string::String;
    use aptos_framework::timestamp;

    /// 反馈信号
    struct FeedbackSignal has store, drop {
        feedback_id: u64,             // 反馈 ID
        client: address,              // 客户端地址
        agent_id: u64,                // Agent ID
        score: u64,                   // 分数 (0-10000, 固定点数, 100.00%)
        tags: vector<String>,         // 标签 (quality, speed, reliability)
        endpoint: String,             // 使用的端点
        evidence_uri: String,         // 证据 URI (任务记录、截图等)
        task_hash: vector<u8>,        // 任务哈希 (可验证)
        timestamp: u64,               // 时间戳
        revoked: bool,                // 是否撤销
        response: String,             // Agent 响应 (可选)
    }

    /// 信誉记录
    struct ReputationRecord has key {
        agent_id: u64,
        total_feedbacks: u64,         // 总反馈数
        average_score: u64,           // 平均分数 (加权)
        positive_count: u64,          // 正面反馈数 (>= 8000)
        negative_count: u64,          // 负面反馈数 (< 5000)
        total_tasks: u64,             // 总任务数
        success_rate: u64,            // 成功率 (0-10000)
        feedbacks: vector<FeedbackSignal>,
        last_updated: u64,
    }

    /// 提交反馈 (需要质押防止 Sybil 攻击)
    public entry fun submit_feedback(
        client: &signer,
        agent_id: u64,
        score: u64,
        tags: vector<String>,
        evidence_uri: String,
        task_hash: vector<u8>,
        stake_amount: u64             // 质押 AIZC (锁定 30 天)
    ) { /* ... */ }

    /// 撤销反馈 (退还质押)
    public entry fun revoke_feedback(
        client: &signer,
        agent_id: u64,
        feedback_id: u64
    ) { /* ... */ }

    /// Agent 响应反馈
    public entry fun respond_to_feedback(
        agent_owner: &signer,
        agent_id: u64,
        feedback_id: u64,
        response: String
    ) { /* ... */ }

    /// 查询信誉
    public fun get_reputation(agent_id: u64): ReputationRecord { /* ... */ }

    /// 计算信誉分数 (加权算法)
    public fun calculate_score(agent_id: u64): u64 {
        // 1. 时间衰减 (最近的反馈权重更高)
        // 2. 质押金额加权 (质押越多权重越高)
        // 3. 防止 Sybil 攻击 (同一客户端多次反馈权重递减)
        // 4. 考虑任务复杂度
    }
}
```

**信誉评分算法**:
```
最终分数 = Σ(反馈分数 × 时间权重 × 质押权重 × 客户端权重) / 总权重

时间权重 = e^(-λ × 天数)  // 指数衰减, λ = 0.01
质押权重 = log(1 + 质押金额 / 1000)  // 对数增长
客户端权重 = 1 / (1 + 该客户端反馈次数)  // 防止刷分
```

##### 3. Validation Registry (验证注册表)
**功能**: 独立验证 Agent 的任务执行结果

**Aptos 实现** (`contracts/sources/agent/AgentValidation.move`):
```move
module gaas::agent_validation {
    use std::string::String;

    /// 验证类型
    const VALIDATION_TYPE_REEXECUTION: u8 = 0;  // 重新执行
    const VALIDATION_TYPE_ZKML: u8 = 1;         // zkML 证明
    const VALIDATION_TYPE_TEE: u8 = 2;          // TEE 可信执行环境

    /// 验证请求
    struct ValidationRequest has store, drop {
        request_id: u64,
        agent_id: u64,
        task_hash: vector<u8>,        // 任务哈希
        result_hash: vector<u8>,      // 结果哈希
        validator: address,           // 验证者地址
        stake_amount: u64,            // 质押金额 (验证者质押)
        validation_type: u8,          // 验证类型
        status: u8,                   // 0=待验证, 1=已验证, 2=失败
        score: u64,                   // 验证分数 (0-100)
        evidence_uri: String,         // 证据 URI
        created_at: u64,
        completed_at: u64,
    }

    /// 验证记录
    struct ValidationRecord has key {
        agent_id: u64,
        total_validations: u64,
        success_count: u64,
        failure_count: u64,
        average_score: u64,
        requests: vector<ValidationRequest>,
    }

    /// 请求验证
    public entry fun request_validation(
        requester: &signer,
        agent_id: u64,
        task_hash: vector<u8>,
        result_hash: vector<u8>,
        validator: address,
        stake_amount: u64,
        validation_type: u8
    ): u64 { /* 返回 request_id */ }

    /// 提交验证结果
    public entry fun submit_validation(
        validator: &signer,
        request_id: u64,
        score: u64,
        evidence_uri: String
    ) {
        // 1. 验证验证者身份
        // 2. 存储验证结果
        // 3. 释放质押 (如果验证成功)
        // 4. 惩罚质押 (如果验证失败)
    }

    /// 挑战验证结果
    public entry fun challenge_validation(
        challenger: &signer,
        request_id: u64,
        challenge_stake: u64
    ) { /* ... */ }
}
```

**验证流程**:
```
1. 客户端请求验证
   ├─ 提交任务哈希和结果哈希
   ├─ 指定验证者
   └─ 质押 AIZC

2. 验证者执行验证
   ├─ 重新执行任务 (REEXECUTION)
   ├─ 验证 zkML 证明 (ZKML)
   └─ 验证 TEE 签名 (TEE)

3. 提交验证结果
   ├─ 验证分数 (0-100)
   ├─ 证据 URI
   └─ 释放/惩罚质押

4. 可选: 挑战验证结果
   └─ 第三方验证者介入
```

#### Edge-Host 集成架构

```
┌─────────────────────────────────────────────────────────────┐
│                    Edge-Host Architecture                    │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌──────────────────┐      ┌──────────────────┐            │
│  │  AI Agent        │      │  Aptos Chain     │            │
│  │  (Edge-Host)     │◄────►│  (Private)       │            │
│  │                  │      │                  │            │
│  │ - LLM Inference  │      │ - Identity       │            │
│  │ - Image Gen      │      │ - Reputation     │            │
│  │ - VPhone Control │      │ - Validation     │            │
│  │ - OCR            │      │                  │            │
│  └──────────────────┘      └──────────────────┘            │
│         ▲                           ▲                        │
│         │                           │                        │
│         │    ┌──────────────────────┴──────────┐           │
│         │    │  Agent Manager Service           │           │
│         │    │  (Python)                        │           │
│         │    │                                  │           │
│         │    │ - Agent Registration             │           │
│         │    │ - Heartbeat & Status Update      │           │
│         │    │ - Task Execution & Logging       │           │
│         │    │ - Feedback Collection            │           │
│         │    │ - Validation Request             │           │
│         │    └──────────────────────────────────┘           │
│         │                                                    │
│         │    ┌──────────────────────────────────┐           │
│         └────┤  Aptos SDK (Python)              │           │
│              │                                  │           │
│              │ - aptos_sdk.client               │           │
│              │ - aptos_sdk.transactions         │           │
│              │ - aptos_sdk.account              │           │
│              └──────────────────────────────────┘           │
│                                                               │
└─────────────────────────────────────────────────────────────┘
```

#### 目录结构规划

```
edge-host/
├── aptos-sdk/                    # Aptos SDK 封装 (新增)
│   ├── __init__.py
│   ├── client.py                # Aptos 客户端
│   ├── agent_identity.py        # 身份管理
│   ├── agent_reputation.py      # 信誉管理
│   ├── agent_validation.py      # 验证管理
│   ├── utils.py                 # 工具函数
│   └── types.py                 # 类型定义
│
├── agent-manager/                # Agent 管理服务 (新增)
│   ├── __init__.py
│   ├── registration.py          # Agent 注册
│   ├── heartbeat.py             # 心跳上报
│   ├── task_executor.py         # 任务执行
│   ├── feedback_handler.py      # 反馈处理
│   ├── validation_handler.py    # 验证处理
│   └── config.py                # 配置管理
│
├── config/
│   ├── aptos.yaml               # Aptos 配置 (新增)
│   └── agent.yaml               # Agent 配置 (新增)
│
├── cliproxyapi/                  # 现有模块
├── openclaw/                     # 现有模块
├── models/                       # 现有模块
├── vphone-controller/            # 现有模块
├── frpc/                         # 现有模块
└── docker-compose.yaml           # 更新: 添加 agent-manager 服务
```

#### 配置文件示例

**aptos.yaml**:
```yaml
# Aptos 链配置
aptos:
  network: private                # private, testnet, mainnet
  node_url: http://localhost:8080
  faucet_url: http://localhost:8081

# Agent 配置
agent:
  namespace: gaas.edge-host
  owner_private_key: ${APTOS_PRIVATE_KEY}  # 从环境变量读取
  agent_wallet: ${AGENT_WALLET_ADDRESS}

# 合约地址
contracts:
  agent_identity: "0x1::agent_identity"
  agent_reputation: "0x1::agent_reputation"
  agent_validation: "0x1::agent_validation"

# 注册配置
registration:
  uri_type: ipfs                  # ipfs, https, base64
  ipfs_gateway: https://ipfs.io/ipfs/
  endpoints:
    - https://edge-host-001.gaas.com/api/v1
    - wss://edge-host-001.gaas.com/ws
  services:
    - llm-inference
    - image-generation
    - vphone-control
    - ocr-recognition

# 信誉配置
reputation:
  auto_submit_feedback: true      # 自动提交反馈
  feedback_stake: 100             # 反馈质押金额 (AIZC)
  feedback_threshold: 8000        # 正面反馈阈值

# 验证配置
validation:
  enable_validation: true         # 启用验证
  validation_type: reexecution    # reexecution, zkml, tee
  validation_stake: 1000          # 验证质押金额 (AIZC)
  validator_address: "0x..."      # 验证者地址
```

**agent.yaml**:
```yaml
# Agent 元数据
metadata:
  name: Edge AI Agent #001
  description: AI 模型推理和虚拟手机控制
  version: 1.0.0

# 能力配置
capabilities:
  max_concurrent_tasks: 10
  supported_models:
    - gpt-4
    - stable-diffusion
    - whisper
  hardware:
    gpu: NVIDIA RTX 4090
    ram: 64GB
    storage: 2TB SSD

# 定价配置
pricing:
  llm_inference: 0.001            # AIZC/token
  image_generation: 0.1           # AIZC/image
  vphone_control: 1               # AIZC/hour

# 心跳配置
heartbeat:
  interval: 60                    # 秒
  timeout: 10                     # 秒
  retry: 3                        # 重试次数
```

#### Python SDK 接口设计

**agent_identity.py**:
```python
from aptos_sdk import AptosClient, Account
from typing import List, Dict

class AgentIdentityManager:
    """Agent 身份管理"""

    def __init__(self, client: AptosClient, owner: Account):
        self.client = client
        self.owner = owner

    async def register_agent(
        self,
        agent_wallet: str,
        namespace: str,
        registration_uri: str,
        endpoints: List[str],
        services: List[str]
    ) -> int:
        """注册 Agent 到 Aptos 链"""
        pass

    async def update_agent(
        self,
        agent_id: int,
        registration_uri: str,
        endpoints: List[str]
    ) -> str:
        """更新 Agent 信息"""
        pass

    async def get_agent(self, agent_id: int) -> Dict:
        """查询 Agent 信息"""
        pass

    async def verify_ownership(self, agent_id: int, owner: str) -> bool:
        """验证 Agent 所有权"""
        pass
```

**agent_reputation.py**:
```python
class AgentReputationManager:
    """Agent 信誉管理"""

    async def submit_feedback(
        self,
        client: Account,
        agent_id: int,
        score: int,
        tags: List[str],
        evidence_uri: str,
        task_hash: bytes,
        stake_amount: int
    ) -> str:
        """提交反馈"""
        pass

    async def revoke_feedback(
        self,
        client: Account,
        agent_id: int,
        feedback_id: int
    ) -> str:
        """撤销反馈"""
        pass

    async def get_reputation(self, agent_id: int) -> Dict:
        """查询信誉"""
        pass

    async def calculate_score(self, agent_id: int) -> int:
        """计算信誉分数"""
        pass
```

**agent_validation.py**:
```python
class AgentValidationManager:
    """Agent 验证管理"""

    async def request_validation(
        self,
        requester: Account,
        agent_id: int,
        task_hash: bytes,
        result_hash: bytes,
        validator: str,
        stake_amount: int,
        validation_type: int
    ) -> int:
        """请求验证"""
        pass

    async def submit_validation(
        self,
        validator: Account,
        request_id: int,
        score: int,
        evidence_uri: str
    ) -> str:
        """提交验证结果"""
        pass

    async def get_validation(self, agent_id: int) -> Dict:
        """查询验证记录"""
        pass
```

#### Docker Compose 更新

```yaml
# edge-host/docker-compose.yaml
version: '3.8'

services:
  # ... 现有服务 ...

  # Agent Manager Service (新增)
  agent-manager:
    build:
      context: ./agent-manager
      dockerfile: Dockerfile
    container_name: edge-agent-manager
    ports:
      - "8083:8083"
    environment:
      - APTOS_NODE_URL=${APTOS_NODE_URL}
      - APTOS_PRIVATE_KEY=${APTOS_PRIVATE_KEY}
      - AGENT_WALLET=${AGENT_WALLET_ADDRESS}
      - AGENT_NAMESPACE=gaas.edge-host
      - REGISTRATION_URI=${REGISTRATION_URI}
    volumes:
      - ./agent-manager/config:/app/config
      - ./config/aptos.yaml:/app/config/aptos.yaml
      - ./config/agent.yaml:/app/config/agent.yaml
      - agent-data:/data
    depends_on:
      - cliproxyapi
      - openclaw
    restart: unless-stopped
    networks:
      - edge-network

volumes:
  agent-data:  # 新增
```

#### 实施优先级

**阶段 1: Aptos 智能合约开发** (2周 - P0)
```
Week 1:
✅ contracts/sources/agent/AgentIdentity.move
✅ contracts/sources/agent/AgentReputation.move
✅ 单元测试 > 95%

Week 2:
✅ contracts/sources/agent/AgentValidation.move
✅ 部署到 Aptos 私有链
✅ 集成测试
```

**阶段 2: Edge-Host 集成** (2周 - P0)
```
Week 3:
✅ aptos-sdk/ - Python SDK 封装
✅ agent-manager/ - Agent 管理服务
✅ 注册和心跳功能

Week 4:
✅ 信誉管理集成
✅ 任务验证集成
✅ Docker Compose 更新
```

**阶段 3: 测试和优化** (1周 - P1)
```
Week 5:
✅ 端到端测试
✅ 性能优化
✅ 文档完善
✅ 部署到生产环境
```

#### 关键技术点

##### 1. 签名验证 (Ed25519)
```move
// Aptos 使用 Ed25519 签名
module gaas::signature_verification {
    use aptos_framework::ed25519;

    public fun verify_agent_signature(
        message: vector<u8>,
        signature: vector<u8>,
        public_key: vector<u8>
    ): bool {
        ed25519::signature_verify_strict(
            &signature,
            &public_key,
            message
        )
    }
}
```

##### 2. IPFS URI 存储
```move
struct RegistrationURI has store, drop {
    uri_type: u8,      // 0=IPFS, 1=HTTPS, 2=Base64
    uri: String,
    hash: vector<u8>,  // 内容哈希 (可选)
}
```

##### 3. 防 Sybil 攻击
```move
// 反馈需要质押代币
public entry fun submit_feedback(
    client: &signer,
    agent_id: u64,
    score: u64,
    stake_amount: u64  // 质押金额
) {
    // 质押代币
    coin::transfer<AIZC>(client, @escrow, stake_amount);

    // 存储反馈
    // ...

    // 质押锁定 30 天
}
```

##### 4. 时间衰减算法
```python
import math

def calculate_time_weight(days_ago: int, lambda_decay: float = 0.01) -> float:
    """计算时间权重 (指数衰减)"""
    return math.exp(-lambda_decay * days_ago)

def calculate_stake_weight(stake_amount: int) -> float:
    """计算质押权重 (对数增长)"""
    return math.log(1 + stake_amount / 1000)

def calculate_client_weight(feedback_count: int) -> float:
    """计算客户端权重 (防止刷分)"""
    return 1 / (1 + feedback_count)
```

#### 参考资源

**ERC-8004 官方资源**:
- [ERC-8004 EIP](https://eips.ethereum.org/EIPS/eip-8004)
- [ERC-8004 官网](http://8004.org/)
- [Ethereum Foundation 公告](https://www.bitget.com/news/detail/12560605183395)

**Aptos 开发资源**:
- [Aptos 开发文档](https://aptos.dev)
- [Move 语言文档](https://move-language.github.io/move/)
- [Aptos Python SDK](https://github.com/aptos-labs/aptos-python-sdk)

**参考实现**:
- `../references/openclaw/` - AI Agent 参考
- `../contracts/sources/token/` - 代币合约参考

---

### 2. AI 模型推理服务 ⚠️
- 模型加载和管理
- 推理 API
- 批量推理

### 2. AI 模型推理服务 ⚠️
- 模型加载和管理
- 推理 API
- 批量推理

### 3. 边缘节点管理 ⚠️
- 节点注册 (已集成到 ERC-8004)
- 健康检查
- 负载均衡

### 4. 故障转移 ⚠️
- 自动故障检测
- 节点切换
- 数据恢复

---

## 开发规范

### Move 合约规范
- **命名约定**:
  - 模块: snake_case (e.g., `agent_identity`)
  - 结构体: PascalCase (e.g., `AgentNFT`)
  - 函数: snake_case (e.g., `register_agent`)
  - 常量: UPPER_SNAKE_CASE (e.g., `MAX_AGENTS`)

### Python 代码规范
- **命名约定**:
  - 类: PascalCase (e.g., `AgentIdentityManager`)
  - 函数: snake_case (e.g., `register_agent`)
  - 常量: UPPER_SNAKE_CASE (e.g., `DEFAULT_STAKE`)
- **类型注解**: 必须使用类型注解
- **异步编程**: 使用 async/await

### Git 提交规范
```
feat(erc8004): 添加 Agent 身份注册功能
fix(reputation): 修复信誉分数计算错误
docs(erc8004): 更新 ERC-8004 集成文档
```

---

## 三端架构集成

Edge-Host 是 GAAS Platform 三端架构（Web + Edge-Host + Desktop）的重要组成部分，专门针对 ARM 边缘设备优化。

### 架构定位

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         GAAS Platform 三端架构                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐                  │
│  │   Web 前端    │    │ Edge-Host    │    │   Desktop    │                  │
│  │  (云端部署)   │◄──►│  (ARM64)     │◄──►│  (本地桌面)   │                  │
│  │              │    │              │    │              │                  │
│  │ • 完整功能    │    │ • 边缘计算    │    │ • 本地优先    │                  │
│  │ • 多租户      │    │ • 低功耗      │    │ • 离线支持    │                  │
│  │ • 浏览器访问  │    │ • ARM 优化    │    │ • 原生集成    │                  │
│  └──────┬───────┘    └──────┬───────┘    └──────┬───────┘                  │
│         │                   │                   │                           │
│         └───────────────────┼───────────────────┘                           │
│                             │                                               │
│                    ┌────────┴────────┐                                      │
│                    │  Shared Core    │                                      │
│                    │  • API Client   │                                      │
│                    │  • Types        │                                      │
│                    │  • ERC-8004     │                                      │
│                    └────────┬────────┘                                      │
│                             │                                               │
│                    ┌────────┴────────┐                                      │
│                    │  AIZC Backend   │                                      │
│                    └─────────────────┘                                      │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Edge-Host Web UI

Edge-Host 提供精简的 Web UI，与主前端共享核心代码：

**功能差异**:
| 功能 | Web | Edge-Host | 说明 |
|------|-----|-----------|------|
| 任务监控 | ✅ | ✅ | 核心功能 |
| Agent 管理 | ✅ | ✅ | 核心功能 |
| 系统设置 | ✅ | ✅ | 本地配置 |
| AI 对话 | ✅ | ⚠️ | 基础功能 |
| 知识库 | ✅ | ⚠️ | 本地存储 |
| 工作流 | ✅ | ❌ | 暂不支持 |
| 技能管理 | ✅ | ⚠️ | 查看模式 |

**UI 页面**:
```
edge-host/ui/
├── pages/
│   ├── Dashboard.tsx      # 设备状态监控
│   ├── Services.tsx       # 服务管理
│   ├── Models.tsx         # 模型管理
│   ├── Network.tsx        # 网络配置
│   └── Logs.tsx           # 日志查看
```

### 与 Web 前端共享代码

Edge-Host UI 与 Web 前端共享：
- `features/aizc/api/client.ts` - API Client（环境适配）
- `features/aizc/types/` - 类型定义
- `features/aizc/store/` - 状态管理
- `components/ui/` - UI 组件

**环境检测**:
```typescript
const isEdgeHost = typeof window !== 'undefined' && (window as any).__EDGE_HOST__ !== undefined;
```

### 部署架构

```
┌─────────────────────────────────────────────────────────────┐
│                    Edge-Host (ARM64)                        │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │  Web UI      │  │  API Gateway │  │  AI Models   │      │
│  │  (React)     │  │  (Go/Python) │  │  (ONNX/TF)   │      │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘      │
│         │                 │                 │               │
│         └─────────────────┼─────────────────┘               │
│                           │                                 │
│                  ┌────────┴────────┐                        │
│                  │  Edge Services  │                        │
│                  │  • cliproxyapi  │                        │
│                  │  • frpc         │                        │
│                  │  • models       │                        │
│                  │  • openclaw     │                        │
│                  │  • vphone-controller                     │
│                  └─────────────────┘                        │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

---

**最后更新**: 2026-03-20
**维护者**: GaaS Platform Edge Team
**项目版本**: v1.0.0-alpha
**技术栈版本**: Python 3.10 + Aptos + Docker + React 19
**ERC-8004 协议**: Aptos 实现版本

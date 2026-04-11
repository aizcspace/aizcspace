# GAAS Agent Platform - Agent管理平台

> 版本: v1.0 | 更新: 2026-03-28

---

## 🎯 平台概述

**定位**: 基于DeerFlow的多Agent管理平台

**核心能力**:
1. 客服Agent
2. 审核Agent
3. 运维Agent
4. 财务Agent
5. 调度Agent

---

## 🏗️ 平台架构

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    GAAS Agent Platform                              │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌───────────────────────────────────────────────────────────────┐  │
│  │                   Agent Runtime (DeerFlow)                │  │
│  │                                                      │  │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐  │  │
│  │  │  客服   │ │  审核   │ │  运维   │ │  财务   │  │  │
│  │  │ Agent   │ │  Agent   │ │  Agent   │ │  Agent   │  │  │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘  │  │
│  │       │       │       │       │       │               │  │
│  │       └───────┴───────┴───┴───┴───┴───────┘  │  │
│  │                      │                             │  │
│  │                      ↓                             │  │
│  │              ┌────────────────┐                    │  │
│  │              │   Skill Store  │                    │  │
│  │              │   技能市场     │                    │  │
│  │              └────────────────┘                    │  │
│  └──────────────────────────────────────────────────┘  │
│                           │                              │
│                           ↓                              │
│  ┌────────────────────────────────────────────────┐  │
│  │           Platform API Gateway                    │  │
│  │   REST/gRPC / WebSocket                     │  │
│  └────────────────────────────────────────────────┘  │
│                           │                              │
│                           ↓                              │
│  ┌────────────────────────────────────────────────┐  │
│  │              Backend Services                    │  │
│  │   User / Wallet / Marketplace / Miner / Billing │  │
│  └────────────────────────────────────────────────┘  │
│                           │                              │
│                           ↓                              │
│  ┌────────────────────────────────────────────────┐  │
│  │            Aptos Chain / External APIs             │  │
│  └────────────────────────────────────────────────┘  │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

---

## 📁 Agent Platform 目录结构

```
agent_platform/
├── agents/                     # Agent定义
│   ├── customer_service/        # 客服Agent
│   │   ├── agent.py
│   │   ├── skills/
│   │   ├── prompts.py
│   │   └── handlers/
│   ├── auditor/                # 审核Agent
│   │   ├── ad_auditor.py
│   │   ├── kyc_auditor.py
│   │   └── content_auditor.py
│   ├── ops/                   # 运维Agent
│   │   ├── alarm_handler.py
│   │   ├── auto_scale.py
│   │   └── health_checker.py
│   ├── finance/               # 财务Agent
│   │   ├── settlement.py
│   │   ├── refund_handler.py
│   │   └── dispute_resolver.py
│   ├── dispatcher/             # 调度Agent
│   │   ├── router.py
│   │   └── load_balancer.py
│   └── skills/                # 通用技能
│       ├── classification/
│       ├── nlp/
│       └── tools/
│
├── runtime/                    # 运行时
│   ├── engine.py
│   ├── session.py
│   ├── memory.py
│   └── middleware/
│
├── api/                       # API层
│   ├── grpc/
│   └── websocket/
│
├── skill_store/                 # 技能市场
│   ├── registry.py
│   └── uploader.py
│
└── platform/                   # 平台集成
    ├── user_client.py
    ├── wallet_client.py
    └── blockchain_client.py
```

---

## 🤖 Agent类型定义

### 1. 客服Agent

```
┌─────────────────────────────────────────────────────────────────┐
│ CustomerServiceAgent - 客服Agent                                │
├─────────────────────────────────────────────────────────────┤
│                                                                 │
│ 职责:                                                           │
│ ├── 常见问题解答                                                 │
│ ├── 账户状态查询                                                 │
│ ├── 工单分类和优先级                                             │
│ ├── KYC进度查询                                                 │
│ └── 转人工条件                                                 │
│                                                                 │
│ 技能:                                                          │
│ ├── FAQ知识库                                                  │
│ ├── 知识检索 (RAG)                                          │
│ └── 转接人工流程                                               │
│                                                                 │
│ 触发条件:                                                     │
│ ├── 用户发起咨询                                              │
│ └── AI置信度 < 80%                                           │
│                                                                 │
└───────────────────────────────────────────────────────────────
```

### 2. 审核Agent

```
┌─────────────────────────────────────────────────────────────────┐
│ AuditorAgent - 审核Agent                                       │
├─────────────────────────────────────────────────────────────┤
│                                                                 │
│ 职责:                                                          │
│ ├── 广告内容审核 (nsfw/违规词/合规)                            │
│ ├── KYC材料审核                                              │
│ ├── 交易风控审核                                              │
│ └── 退款争议审核                                              │
│                                                                 │
│ 子类型:                                                        │
│ ├── AdAuditor - 广告审核                                       │
│ ├── KYC Auditor - KYC审核                                    │
│ └── Dispute Agent - 争议处理                                   │
│                                                                 │
│ 触发:                                                          │
│ ├── 新广告提交                                                │
│ ├── KYC申请                                                  │
│ └── 争议申诉                                                  │
│                                                                 │
└───────────────────────────────────────────────────────────────
```

### 3. 运维Agent

```
┌─────────────────────────────────────────────────────────────┐
│ OpsAgent - 运维Agent                                  │
├─────────────────────────────────────────────────────────┤
│                                                   │
│ 职责:                                           │
│ ├── 系统监控告警                               │
│ ├── 自动扩容 (HPA)                          │
│ ├── 健康检查                                │
│ └── 定时任务                                │
│                                                   │
│ 触发:                                        │
│ ├── CPU > 70%                              │
│ ├── 内存 > 80%                             │
│ └── 定时任务 (每日/每周/每月)               │
└──────────────────────────────────────────
```

### 4. 财务Agent

```
┌─────────────────────────────────────────────┐
│ FinanceAgent - 财务Agent                  │
├─────────────────────────────────────────┤
│                                        │
│ 职责:                               │
│ ├── 账单生成                     │
│ ├── 退款处理                     │
│ └── 结算处理                     │
│                                    │
│ 触发:                            │
│ ├── 月末结算                   │
│ ├── 用户退款申请                │
│ └── 提现申请                   │
└─────────────────────────────────
```

### 5. 调度Agent

```
┌─────────────────────────────────────────────┐
│ DispatcherAgent - 调度Agent              │
├─────────────────────────────────────────┤
│                                         │
│ 职责:                                │
│ ├── 请求路由                        │
│ ├── 负载均衡                        │
│ └── 模型选择                        │
│                                         │
│ 算法:                               │
│ ├── 最低延迟路由                    │
│ ├── 最低成本路由                   │
│ └── 权重轮询                       │
└─────────────────────────────────┘
```

---

## 📡 API接口

### Agent Runtime

```protobuf
service AgentRuntime {
    // 会话管理
    rpc CreateSession(CreateSessionRequest) returns (Session);
    rpc SendMessage(stream Message) returns (stream Message);
    rpc GetSession(Session) returns (SessionState);
    rpc TerminateSession(TerminateRequest) returns (Empty);
}

service AgentRegistry {
    // Agent注册
    rpc RegisterAgent(AgentConfig) returns (AgentID);
    rpc ListAgents(AgentType) returns (AgentList);
    rpc GetAgent(AgentID) returns (Agent);
}

service SkillStore {
    // 技能市场
    rpc PublishSkill(Skill) returns (SkillID);
    rpc SearchSkill(Query) returns (SkillList);
    rpc InstallSkill(SkillID) returns (Empty);
}
```

### gRPC定义

```protobuf
syntax = "proto3";

package gaas.agent.v1;

message Agent {
    string id = 1;
    AgentType type = 2;
    string name = 3;
    string version = 4;
    AgentStatus status = 5;
}

enum AgentType {
    AGENT_TYPE_UNSPECIFIED = 0;
    AGENT_TYPE_CUSTOMER_SERVICE = 1;
    AGENT_TYPE_AUDITOR = 2;
    AGENT_TYPE_OPS = 3;
    AGENT_TYPE_FINANCE = 4;
    AGENT_TYPE_DISPATCHER = 5;
}

message Session {
    string id = 1;
    string agent_type = 2;
    map<string, string> context = 3;
}

message Message {
    string content = 1;
    string role = 2;
    map<string, string> metadata = 3;
}
```

---

## 🔄 Agent协作流程

### 协作流程

```
┌─────────────────────────────────────────────────────────┐
│           Agent协作示例: 退款处理                        │
├─────────────────────────────────────────────────┤
│                                                 │
│  1. FinanceAgent收到退款请求                    │
│           ↓                                     │
│  2. FinanceAgent查询交易记录                    │
│           ↓                                     │
│  3. OpsAgent执行健康检查                       │
│           ↓                                     │
│  4. Auditor审核内容                           │
│           ↓                                     │
│  5. CustomerService通知用户                    │
│           ↓                                     │
│  6. 人工介入 (必要时)                          │
│                                                 │
└─────────────────────────────────────────────────┘
```

---

## 🛠️ 开发Agent模板

```python
# agent.py - Agent开发模板
from deerflow.agents import BaseAgent
from pydantic import BaseModel

class AgentConfig(BaseModel):
    name: str
    instructions: list[str]
    skills: list[str]
    tools: list[str]

class MyAgent(BaseAgent):
    async def run(self, session: Session) -> Response:
        # 1. 理解用户意图
        intent = await self.llm.analyze(session.message)
        
        # 2. 选择技能
        skill = await self.skill_router.route(intent)
        
        # 3. 执行技能
        result = await skill.execute(session)
        
        # 4. 返回结果
        return Response(content=result)

# skills/ad_handler.py - 广告审核技能
class AdAuditorSkill(BaseSkill):
    async def execute(self, session: Session) -> AuditResult:
        ad = session.context.get("ad_content")
        
        # NSFW检测
        nsfw_score = await self.nsfw_detector.check(ad)
        if nsfw_score > 0.8:
            return AuditResult(reject=True, reason="nsfw_content")
        
        # 违规词检测
        violations = await self.violation_checker.check(ad)
        if violations:
            return AuditResult(reject=True, reason=violations)
        
        return AuditResult(approve=True)
```

---

## ✅ 开发任务

### Phase 1: Agent Runtime

- [ ] DeerFlow集成
- [ ] Session管理
- [ ] 消息队列

### Phase 2: 核心Agent

- [ ] CustomerServiceAgent
- [ ] AuditorAgent
- [ ] OpsAgent
- [ ] FinanceAgent

### Phase 3: 调度Agent

- [ ] DispatcherAgent
- [ ] 负载均衡
- [ ] 模型选择

### Phase 4: 技能市场

- [ ] Skill注册
- [ ] Skill商店
- [ ] 技能市场API

---

## 📄 相关文档

- [DeerFlow Reference](references/deer-flow/) - DeerFlow源码
- [gateway](../gateway/CLAUDE.md) - API网关
- [rag](../rag/CLAUDE.md) - RAG知识库
- [DeerFlow skills](references/deer-flow/backend/packages/harness/deerflow/skills/) - 技能系统

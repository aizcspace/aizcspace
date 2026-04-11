# AIZC Coder 与 GAAS Platform 集成架构设计

## 📊 现状分析

### 当前架构问题

```
/home/anzhe/
├── aizc/                                    # 🐍 Python AIZC Coder (26803行代码, 6128文件)
│   ├── 独立项目，有自己的Git历史
│   ├── 与GAAS Platform分离部署
│   └── 通过Docker运行在K8S中
│
└── gaas-platform/
    └── backend/internal/aizc/              # 🔧 Go Pod管理模块
        └── 仅管理Pod生命周期
```

**问题**:
1. ❌ 两个项目分离，代码不共享
2. ❌ AIZC Coder文档不完善，难以维护
3. ❌ 与GAAS深度集成困难
4. ❌ 参考项目(KiloCode/OpenClaw)的优势未吸收

---

## 🎯 集成目标

参考 **KiloCode** 和 **OpenClaw** 的架构，将 AIZC Coder 重构为 GAAS Platform 的核心组件:

| 参考项目 | 核心特性 | AIZC应吸收 |
|---------|---------|-----------|
| **KiloCode** | VS Code插件 + CLI + 500+模型 + MCP市场 + Agent多模式 | IDE集成、MCP市场、Agent模式 |
| **OpenClaw** | 多通道(WhatsApp/Discord等) + 插件系统 + 个人AI助手 | 多通道集成、插件架构、个人助手 |
| **DeerFlow** | 19个内置技能 + 子代理并行 + 长期记忆 + 沙箱 | 技能系统、子代理、记忆系统 |

---

## 🏗️ 新架构设计

```
gaas-platform/
├── aizc/                                    # 🆕 AIZC Coder 集成目录
│   ├── CLAUDE.md                           # 统一文档入口
│   ├── README.md                           # 项目说明
│   ├── docker/                             # Docker构建
│   │   ├── Dockerfile
│   │   └── docker-compose.yml
│   │
│   ├── core/                               # 🔧 核心框架 (Python)
│   │   ├── __init__.py
│   │   ├── agent/                          # Agent系统 (参考KiloCode)
│   │   │   ├── __init__.py
│   │   │   ├── modes/                      # Agent模式
│   │   │   │   ├── architect.py           # 架构师模式
│   │   │   │   ├── coder.py               # 编码模式
│   │   │   │   ├── debugger.py            # 调试模式
│   │   │   │   └── orchestrator.py        # 编排模式
│   │   │   ├── coordinator.py             # Agent协调器
│   │   │   └── executor.py                # 任务执行器
│   │   │
│   │   ├── skills/                         # 技能系统 (参考DeerFlow)
│   │   │   ├── __init__.py
│   │   │   ├── base.py                     # 技能基类
│   │   │   ├── registry.py                 # 技能注册表
│   │   │   └── builtin/                    # 内置技能
│   │   │       ├── code_generation.py      # 代码生成
│   │   │       ├── code_review.py          # 代码审查
│   │   │       ├── deep_research.py        # 深度研究
│   │   │       ├── doc_generation.py       # 文档生成
│   │   │       ├── image_generation.py     # 图像生成
│   │   │       ├── knowledge_base.py       # 知识库
│   │   │       └── workflow_execution.py   # 工作流执行
│   │   │
│   │   ├── mcp/                            # MCP协议 (参考KiloCode)
│   │   │   ├── __init__.py
│   │   │   ├── client.py                   # MCP客户端
│   │   │   ├── marketplace.py              # MCP市场
│   │   │   ├── server.py                   # MCP服务器
│   │   │   └── tools.py                    # MCP工具
│   │   │
│   │   ├── memory/                         # 记忆系统 (参考DeerFlow)
│   │   │   ├── __init__.py
│   │   │   ├── short_term.py               # 短期记忆
│   │   │   ├── long_term.py                # 长期记忆
│   │   │   ├── vector_store.py             # 向量存储
│   │   │   └── extractor.py                # 记忆提取器
│   │   │
│   │   ├── channels/                       # 多通道 (参考OpenClaw)
│   │   │   ├── __init__.py
│   │   │   ├── base.py                     # 通道基类
│   │   │   ├── telegram.py                 # Telegram
│   │   │   ├── discord.py                  # Discord
│   │   │   ├── slack.py                    # Slack
│   │   │   └── web.py                      # WebSocket
│   │   │
│   │   ├── sandbox/                        # 沙箱执行 (参考DeerFlow)
│   │   │   ├── __init__.py
│   │   │   ├── docker.py                   # Docker沙箱
│   │   │   └── security.py                 # 安全策略
│   │   │
│   │   ├── providers/                      # 提供商适配
│   │   │   ├── __init__.py
│   │   │   ├── litellm.py                  # LiteLLM集成
│   │   │   ├── r2r.py                      # R2R RAG
│   │   │   └── hatchet.py                  # Hatchet工作流
│   │   │
│   │   └── api/                            # REST API
│   │       ├── __init__.py
│   │       ├── server.py                   # FastAPI服务器
│   │       ├── routers/
│   │       └── middleware/
│   │
│   ├── plugins/                            # 🔌 插件系统 (参考OpenClaw)
│   │   ├── __init__.py
│   │   ├── base.py                         # 插件基类
│   │   ├── manager.py                      # 插件管理器
│   │   └── marketplace.py                  # 插件市场
│   │
│   ├── integrations/                       # 🔗 集成 (现有)
│   │   ├── claude_cli.py                   # Claude CLI
│   │   ├── gemini_cli.py                   # Gemini CLI
│   │   ├── openai_cli.py                   # OpenAI CLI
│   │   └── opencoder_cli.py                # OpenCoder CLI
│   │
│   ├── tui/                                # 💻 终端UI (现有)
│   │   ├── __init__.py
│   │   ├── components/
│   │   └── views/
│   │
│   ├── web/                                # 🌐 Web界面 (React)
│   │   ├── src/
│   │   │   ├── components/
│   │   │   ├── pages/
│   │   │   └── hooks/
│   │   ├── package.json
│   │   └── vite.config.ts
│   │
│   ├── cli/                                # ⌨️ 命令行
│   │   ├── __init__.py
│   │   ├── main.py                         # 入口
│   │   └── commands/                       # 子命令
│   │
│   ├── tests/                              # 🧪 测试
│   │   ├── unit/
│   │   ├── integration/
│   │   └── e2e/
│   │
│   ├── config/                             # ⚙️ 配置
│   │   ├── default.yaml                    # 默认配置
│   │   └── schema.json                     # 配置模式
│   │
│   ├── requirements.txt                    # Python依赖
│   ├── pyproject.toml                      # Python项目配置
│   └── setup.py                            # 安装脚本
│
├── backend/internal/aizc/                  # 🔧 Go Pod管理 (现有)
│   └── (保持现状)
│
└── frontend/src/features/aizc/             # 🎨 前端界面
    ├── components/
    ├── pages/
    └── hooks/
```

---

## 📋 核心功能重构

### 1. Agent多模式 (参考KiloCode)

```python
# aizc/core/agent/modes/architect.py
class ArchitectMode(AgentMode):
    """架构师模式 - 专注系统设计"""

    name = "architect"
    description = "专注于系统架构设计和技术选型"

    system_prompt = """你是架构师Agent，专注于:
    1. 系统架构设计
    2. 技术选型分析
    3. 设计模式应用
    4. 性能优化建议
    """

    allowed_tools = [
        "research",           # 技术研究
        "create_architecture_diagram",  # 生成架构图
        "compare_technologies",         # 技术对比
        "design_review",                # 设计评审
    ]

# aizc/core/agent/modes/coder.py
class CoderMode(AgentMode):
    """编码模式 - 专注代码实现"""

    name = "coder"
    description = "专注于代码编写和实现"

    system_prompt = """你是编码Agent，专注于:
    1. 代码编写
    2. 代码重构
    3. 单元测试
    4. 代码审查
    """

    allowed_tools = [
        "code_generate",
        "code_refactor",
        "test_generate",
        "lint_check",
    ]
```

### 2. 技能系统 (参考DeerFlow)

```python
# aizc/core/skills/base.py
class Skill:
    """技能基类"""

    name: str
    description: str
    entry_point: str
    tools: List[str]
    parameters: Dict[str, Any]

    async def execute(self, context: Context, **kwargs) -> Result:
        """执行技能"""
        raise NotImplementedError

# aizc/core/skills/builtin/deep_research.py
class DeepResearchSkill(Skill):
    """深度研究技能"""

    name = "deep_research"
    description = "进行深度研究，收集和分析信息"
    entry_point = "skills.research:deep_research"
    tools = ["web_search", "web_fetch", "summarize", "cite"]

    async def execute(self, context: Context, topic: str, depth: int = 3) -> Result:
        # 1. 搜索相关资源
        sources = await self.tools.web_search(topic, limit=depth * 5)

        # 2. 获取详细内容
        contents = await asyncio.gather(*[
            self.tools.web_fetch(source.url) for source in sources
        ])

        # 3. 分析总结
        summary = await self.tools.summarize(contents, topic)

        # 4. 生成引用
        citations = self.tools.cite(sources)

        return Result(
            content=summary,
            citations=citations,
            sources=sources,
        )
```

### 3. MCP市场 (参考KiloCode)

```python
# aizc/core/mcp/marketplace.py
class MCPMarketplace:
    """MCP服务器市场"""

    async def search_servers(self, query: str) -> List[MCPServer]:
        """搜索MCP服务器"""
        return await self.registry.search(query)

    async def install_server(self, server_id: str) -> bool:
        """安装MCP服务器"""
        server = await self.registry.get(server_id)
        return await self.installer.install(server)

    async def get_tools(self, server_id: str) -> List[MCPTool]:
        """获取服务器的工具列表"""
        client = await self.get_client(server_id)
        return await client.list_tools()

# 使用示例
marketplace = MCPMarketplace()
servers = await marketplace.search_servers("database")
# 安装 PostgreSQL MCP
await marketplace.install_server("postgres-mcp")
# 获取工具
tools = await marketplace.get_tools("postgres-mcp")
```

### 4. 多通道集成 (参考OpenClaw)

```python
# aizc/core/channels/base.py
class Channel(ABC):
    """消息通道基类"""

    name: str

    @abstractmethod
    async def send_message(self, user_id: str, message: str) -> bool:
        pass

    @abstractmethod
    async def receive_message(self) -> Message:
        pass

# aizc/core/channels/telegram.py
class TelegramChannel(Channel):
    """Telegram通道"""

    name = "telegram"

    async def send_message(self, user_id: str, message: str) -> bool:
        await self.bot.send_message(user_id, message)
        return True

    async def handle_update(self, update: Update):
        """处理Telegram消息"""
        message = Message(
            channel="telegram",
            user_id=update.effective_user.id,
            text=update.message.text,
        )
        await self.router.route(message)
```

### 5. 记忆系统 (参考DeerFlow)

```python
# aizc/core/memory/long_term.py
class LongTermMemory:
    """长期记忆系统"""

    def __init__(self, vector_store: VectorStore):
        self.vector_store = vector_store
        self.extractor = MemoryExtractor()

    async def store(self, user_id: str, conversation: Conversation):
        """存储对话记忆"""
        # 提取关键信息
        memories = await self.extractor.extract(conversation)

        # 存储到向量数据库
        for memory in memories:
            await self.vector_store.upsert(
                collection=f"user_{user_id}",
                documents=[memory.content],
                metadatas=[{"type": memory.type, "timestamp": memory.timestamp}],
            )

    async def retrieve(self, user_id: str, query: str, limit: int = 5) -> List[Memory]:
        """检索相关记忆"""
        results = await self.vector_store.search(
            collection=f"user_{user_id}",
            query=query,
            limit=limit,
        )
        return [Memory.from_doc(doc) for doc in results]
```

---

## 🔌 GAAS集成点

### 1. 统一认证 (Keycloak)

```python
# aizc/core/auth/keycloak.py
class KeycloakAuth:
    """GAAS Keycloak认证集成"""

    async def validate_token(self, token: str) -> UserInfo:
        """验证JWT Token"""
        return await self.keycloak.introspect(token)

    async def get_user_permissions(self, user_id: str) -> List[str]:
        """获取用户权限"""
        return await self.keycloak.get_permissions(user_id)
```

### 2. AIZC代币计费

```python
# aizc/core/billing/token.py
class AIZCBilling:
    """AIZC代币计费系统"""

    async def charge(self, user_id: str, operation: str, tokens: int):
        """扣除代币"""
        cost = self.calculate_cost(operation, tokens)
        await self.contract.transfer(user_id, PLATFORM_WALLET, cost)

    async def get_balance(self, user_id: str) -> float:
        """查询余额"""
        return await self.contract.balance_of(user_id)
```

### 3. 技能市场 (Marketplace)

```python
# aizc/core/skills/marketplace.py
class SkillMarketplace:
    """技能市场 - 对接GAAS统一市场"""

    async def publish_skill(self, skill: Skill, price: float):
        """发布技能到市场"""
        return await self.gaas_market.publish(
            type="skill",
            name=skill.name,
            content=skill,
            price=price,
            currency="AIZC",
        )

    async def purchase_skill(self, user_id: str, skill_id: str):
        """购买技能"""
        return await self.gaas_market.purchase(user_id, skill_id)
```

---

## 🐳 部署架构

```yaml
# docker-compose.yml
version: '3.8'

services:
  aizc-core:
    build: ./aizc
    environment:
      - GAAS_API_URL=http://gaas-api:8080
      - KEYCLOAK_URL=http://keycloak:8080
      - LITELLM_URL=http://litellm:4000
      - R2R_URL=http://r2r:7272
      - VECTOR_DB_URL=http://weaviate:8080
    volumes:
      - ./aizc/config:/app/config
      - aizc-data:/app/data
    networks:
      - gaas-network

  aizc-web:
    build: ./aizc/web
    ports:
      - "3000:3000"
    environment:
      - VITE_AIZC_API_URL=http://aizc-core:8000
    networks:
      - gaas-network

  weaviate:
    image: semitechnologies/weaviate:latest
    ports:
      - "8080:8080"
    volumes:
      - weaviate-data:/var/lib/weaviate
    networks:
      - gaas-network

volumes:
  aizc-data:
  weaviate-data:

networks:
  gaas-network:
    external: true
```

---

## 📚 文档结构

```
aizc/
├── README.md                               # 项目总览
├── CLAUDE.md                               # 架构设计文档
├── docs/
│   ├── architecture/
│   │   ├── overview.md                    # 架构概览
│   │   ├── agent-modes.md                 # Agent模式
│   │   ├── skills-system.md               # 技能系统
│   │   ├── mcp-protocol.md                # MCP协议
│   │   ├── memory-system.md               # 记忆系统
│   │   └── channels.md                    # 多通道
│   │
│   ├── api/
│   │   ├── openapi.yaml                   # OpenAPI规范
│   │   └── authentication.md              # 认证文档
│   │
│   ├── deployment/
│   │   ├── docker.md                      # Docker部署
│   │   ├── kubernetes.md                  # K8S部署
│   │   └── configuration.md               # 配置说明
│   │
│   ├── integration/
│   │   ├── gaas-platform.md               # GAAS集成
│   │   ├── litellm.md                     # LiteLLM集成
│   │   ├── r2r.md                         # R2R集成
│   │   └── hatchet.md                     # Hatchet集成
│   │
│   └── development/
│       ├── setup.md                       # 开发环境
│       ├── testing.md                     # 测试指南
│       └── contributing.md                # 贡献指南
│
└── examples/
    ├── skills/                             # 技能示例
    ├── plugins/                            # 插件示例
    └── workflows/                          # 工作流示例
```

---

## 🗺️ 重构路线图

### 阶段1: 基础重构 (2周)

- [ ] 创建新目录结构
- [ ] 迁移现有代码到 `aizc/core/`
- [ ] 重构配置系统
- [ ] 建立CI/CD流程

### 阶段2: Agent系统 (2周)

- [ ] 实现Agent模式基类
- [ ] 移植Architect/Coder/Debugger模式
- [ ] 实现Agent协调器
- [ ] 集成到TUI和Web界面

### 阶段3: 技能系统 (2周)

- [ ] 设计技能基类
- [ ] 实现技能注册表
- [ ] 移植5个核心技能
- [ ] 技能市场集成

### 阶段4: MCP市场 (1周)

- [ ] MCP客户端实现
- [ ] MCP市场UI
- [ ] 工具调用集成

### 阶段5: 记忆系统 (1周)

- [ ] 向量存储集成
- [ ] 记忆提取器
- [ ] 上下文管理

### 阶段6: GAAS集成 (2周)

- [ ] Keycloak认证
- [ ] AIZC代币计费
- [ ] 技能市场对接
- [ ] 前端界面开发

---

## 📈 预期收益

1. **代码统一**: AIZC成为GAAS核心组件，不再分离
2. **架构先进**: 吸收KiloCode/OpenClaw/DeerFlow最佳实践
3. **功能强大**: Agent多模式、技能市场、MCP、记忆系统
4. **生态丰富**: 多通道集成、插件系统
5. **商业价值**: 技能市场创造新收入来源

---

**版本**: v1.0
**创建**: 2026-03-29
**作者**: GAAS Platform Team

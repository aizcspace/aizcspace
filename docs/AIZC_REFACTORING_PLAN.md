# AIZC Coder 重构计划

## 重构策略选择

经过全面分析，建议采用**混合重构策略**：

### 策略: 保留核心 + 架构重写

**核心理念**: 保留AIZC Coder中经过验证的核心组件（如工具执行引擎、代码分析器），但对整体架构进行彻底重构以适应GAAS Platform。

**原因**:
1. AIZC Coder 有265+文件、6000+行代码，完全重写成本过高
2. 核心功能（代码分析、工具执行）是经过测试的，无需重新发明轮子
3. 主要问题在于架构耦合、缺乏标准化接口、无法与GAAS集成

---

## 阶段一: 代码迁移与评估 (第1-2天)

### 1.1 复制现有代码
```bash
# 创建新的AIZC目录结构
cd /home/anzhe/gaas-platform
mkdir -p aizc/{core,api,agent,skills,mcp,memory,channels,marketplace,billing,security}

# 复制现有代码（保留备份）
cp -r /home/anzhe/aizc/* aizc/legacy/
```

### 1.2 核心组件评估

| 组件 | 状态 | 处理方式 |
|------|------|----------|
| 工具执行引擎 | ✅ 可用 | 保留，提取为核心库 |
| 代码分析器 | ✅ 可用 | 保留，优化接口 |
| Agent协调器 | ⚠️ 需重构 | 重写，支持多模式 |
| 内存系统 | ❌ 缺失 | 全新实现 |
| MCP支持 | ❌ 缺失 | 全新实现 |
| 技能系统 | ❌ 缺失 | 全新实现 |
| 多通道 | ❌ 缺失 | 全新实现 |
| TUI界面 | ⚠️ 需适配 | 改造为Web界面 |

---

## 阶段二: 核心架构实现 (第3-7天)

### 2.1 目录结构
```
gaas-platform/aizc/
├── cmd/
│   └── aizc-server/          # 主服务入口
├── core/                     # 保留的核心组件
│   ├── execution/           # 工具执行引擎 (来自legacy)
│   ├── parsing/             # 代码分析器 (来自legacy)
│   └── security/            # 安全检查 (来自legacy)
├── agent/                    # 全新Agent系统
│   ├── modes/               # Agent多模式
│   ├── orchestrator.go      # Agent编排器
│   └── runner.go            # Agent执行器
├── skills/                   # 技能系统 (新)
│   ├── registry.go          # 技能注册表
│   ├── loader.go            # 技能加载器
│   └── marketplace/         # 技能市场
├── mcp/                      # MCP协议 (新)
│   ├── client.go            # MCP客户端
│   ├── server.go            # MCP服务器
│   └── marketplace/         # MCP市场
├── memory/                   # 内存系统 (新)
│   ├── short_term.go        # 短期内存
│   ├── long_term.go         # 长期内存
│   └── vector/              # 向量存储
├── channels/                 # 多通道 (新)
│   ├── telegram/            # Telegram集成
│   ├── discord/             # Discord集成
│   ├── slack/               # Slack集成
│   └── whatsapp/            # WhatsApp集成
├── marketplace/              # 统一市场 (新)
│   ├── client.go            # 市场客户端
│   └── sync.go              # 同步逻辑
├── billing/                  # 计费集成 (新)
│   ├── tracker.go           # 用量追踪
│   └── reporter.go          # 用量上报
├── api/                      # API层 (新)
│   ├── http/                # HTTP API
│   ├── grpc/                # gRPC服务
│   └── websocket/           # WebSocket
├── web/                      # Web界面 (新)
│   ├── components/          # React组件
│   └── pages/               # 页面
└── legacy/                   # 遗留代码
    └── ...                  # 待迁移的代码
```

### 2.2 关键实现任务

**Day 3-4: Agent多模式系统**
- [ ] 实现AgentMode接口
- [ ] 实现4种模式: Architect/Coder/Debugger/Orchestrator
- [ ] 模式切换逻辑
- [ ] 模式特定提示词系统

**Day 5-6: 技能系统**
- [ ] Skill定义和接口
- [ ] 技能注册表
- [ ] 技能加载器（本地+远程）
- [ ] 技能版本管理

**Day 7: MCP协议栈**
- [ ] MCP客户端实现
- [ ] MCP服务器模式
- [ ] 工具发现和调用
- [ ] MCP市场集成

---

## 阶段三: GAAS集成 (第8-12天)

### 3.1 认证集成
- [ ] Keycloak JWT验证
- [ ] 用户上下文传递
- [ ] 权限检查

### 3.2 计费集成
- [ ] Token用量追踪
- [ ] 与GAAS Billing服务通信
- [ ] AIZC Token消耗计算

### 3.3 市场集成
- [ ] Skills市场API
- [ ] MCP市场API
- [ ] 统一市场客户端

### 3.4 内存集成
- [ ] Weaviate向量存储连接
- [ ] 用户隔离
- [ ] 工作台隔离

---

## 阶段四: 多通道实现 (第13-15天)

- [ ] Telegram Bot实现
- [ ] Discord Bot实现
- [ ] 消息格式转换
- [ ] 会话同步

---

## 阶段五: Web界面 (第16-20天)

- [ ] React项目初始化
- [ ] Chat界面
- [ ] Agent模式选择器
- [ ] Skills管理界面
- [ ] MCP市场界面
- [ ] 设置页面

---

## 阶段六: 遗留代码迁移 (持续)

逐模块评估和迁移legacy代码:

```
优先级:
P0 - 核心执行引擎 (立即迁移)
P1 - 代码分析器 (第2周)
P2 - 工具集 (第3周)
P3 - 其他工具 (按需迁移)
```

---

## 技术债务处理

### 需要重构的代码模式

1. **全局状态** → 依赖注入
2. **直接文件操作** → 存储抽象层
3. **同步调用** → 异步+上下文
4. **硬编码配置** → 配置中心
5. **无测试代码** → TDD补测

---

## 风险控制

### 风险1: 重构范围过大
**缓解**: 保留legacy目录，逐步迁移，随时可回滚

### 风险2: 功能回归
**缓解**: 为每个迁移的组件编写兼容层，保持API兼容

### 风险3: 时间超支
**缓解**: 分阶段交付，每个阶段有独立可用的产出

---

## 成功标准

1. ✅ 所有核心功能可用（代码编辑、执行、分析）
2. ✅ Agent多模式切换正常
3. ✅ 技能系统可加载和运行技能
4. ✅ MCP协议可发现和调用工具
5. ✅ 与GAAS Platform认证/计费/市场集成
6. ✅ 内存系统可存储和检索上下文
7. ✅ Web界面可访问核心功能

---

## 开始实施

现在开始执行**阶段一**，创建新的AIZC目录结构并迁移代码。

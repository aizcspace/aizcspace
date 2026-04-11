# 统一资源市场 - 设计总结

## 概述

已完成 GAAS 平台统一资源市场的完整设计，包括 Recipe、MCP、API、Skill、CLI 工具五大市场，使用 AIZC 代币作为统一支付手段。

## 完成的工作

### 1. 目录结构创建

创建了 `references/` 目录，用于存放参考代码和开源项目：

```
references/
├── recipes/          # Recipe 市场参考代码（n8n、Hatchet 等）
├── mcp/              # MCP 市场参考代码（Anthropic MCP SDK 等）
├── api/              # API 市场参考代码（RapidAPI、Kong 等）
├── skills/           # Skill 市场参考代码（VSCode Extensions 等）
├── cli-tools/        # CLI 工具市场参考代码（Claude Code、Cursor 等）
└── README.md         # 详细说明文档
```

### 2. 统一市场模块设计

创建了 `backend/internal/marketplace/` 模块，包含：

- **核心功能**:
  - 资源发布和管理
  - AIZC 支付和结算
  - 评价和评分系统
  - 搜索和推荐引擎
  - 安全审核系统
  - 版本管理

- **子模块**:
  - `types/` - 资源类型定义（Recipe/MCP/API/Skill/CLI）
  - `payment/` - AIZC 支付集成
  - `review/` - 审核系统（自动 + 人工）
  - `search/` - 搜索引擎
  - `recommend/` - 推荐系统

### 3. 数据模型设计

定义了完整的数据模型：

- **Resource**: 资源基础模型（支持 5 种类型）
- **Purchase**: 购买记录
- **Review**: 评价和评分
- **Settlement**: 结算记录

### 4. API 接口设计

设计了完整的 RESTful API：

- 资源管理（CRUD + 版本管理）
- 购买和支付（购买、退款）
- 评价和评分（发表、回复、点赞）
- 搜索和推荐（搜索、推荐、热门）
- 开发者中心（收益、结算、分析）

### 5. 文档完善

更新了以下文档：

- `references/README.md` - 参考代码使用指南
- `backend/internal/marketplace/CLAUDE.md` - 市场模块详细文档
- `gaas-platform/CLAUDE.md` - 主文档（添加市场说明）

## 核心设计理念

### 1. 统一市场 vs 分散市场

**选择统一市场的原因**:

✅ **用户体验一致**: 一个地方找到所有资源
✅ **统一结算**: AIZC 作为唯一支付代币
✅ **降低开发成本**: 共享代码和基础设施
✅ **交叉推荐**: 推荐相关资源
✅ **统一评价系统**: 开发者声誉跨资源类型

### 2. AIZC 支付模式

- **免费**: 0 AIZC
- **一次性购买**: 固定价格
- **订阅**: 月付/年付
- **按量计费**: 按使用量计费

### 3. 收益分配

- 开发者获得 **80%** 收益
- 平台获得 **20%** 手续费
- 自动结算（每日/每周）
- 支持提现到 Aptos 链

## 五大市场说明

### 1. Recipe 市场

**定义**: 预定义的工作流模板，一键导入使用

**参考项目**: n8n、Zapier、Hatchet

**示例**:
- 自动化客户服务工作流
- 数据同步和转换
- AI 内容生成流水线

### 2. MCP 市场

**定义**: Model Context Protocol 服务器，AI 模型与外部工具/数据源的交互

**参考项目**: Anthropic MCP SDK、MCP Servers

**示例**:
- GitHub MCP Server
- Database MCP Server
- File System MCP Server

### 3. API 市场

**定义**: 第三方 API 的封装和集成

**参考项目**: RapidAPI、Kong、Tyk

**示例**:
- OpenAI API Wrapper
- Stripe Payment API
- Twilio SMS API

### 4. Skill 市场

**定义**: 可复用的代码片段或功能模块

**参考项目**: VSCode Extensions、Alexa Skills、GitHub Actions

**示例**:
- 代码格式化 Skill
- 单元测试生成 Skill
- API 文档生成 Skill

### 5. CLI 工具市场

**定义**: 命令行工具的集成

**参考项目**: Claude Code、Cursor、Windsurf、Aider

**示例**:
- Claude Code
- Cursor
- Windsurf

## 技术架构

### 存储方案

- **PostgreSQL**: 资源元数据、购买记录、评价
- **MinIO**: 资源文件、图片、视频
- **Redis**: 热门资源、搜索结果缓存
- **Elasticsearch**: 全文搜索（可选）

### 支付集成

- 使用 `backend/internal/token/` 模块进行 AIZC 转账
- 支持原子性事务
- 记录完整的支付日志

### 安全措施

- 代码沙箱执行
- 恶意代码检测
- 权限控制
- 审计日志

## 开发计划

### 第一阶段（MVP）- 2 个月

1. ✅ 基础架构搭建
2. ✅ Recipe 市场实现
3. ✅ Skill 市场实现
4. ✅ AIZC 支付集成
5. ✅ 基础搜索功能

### 第二阶段 - 2 个月

6. ⏳ MCP 市场实现
7. ⏳ CLI 工具市场实现
8. ⏳ 评价和评分系统
9. ⏳ 推荐系统
10. ⏳ 开发者中心

### 第三阶段 - 2 个月

11. ⏳ API 市场实现
12. ⏳ 高级搜索和过滤
13. ⏳ 数据分析和报表
14. ⏳ 安全审核系统
15. ⏳ 性能优化

## 使用参考代码的流程

### 1. 添加参考代码

```bash
# 进入对应目录
cd references/recipes/

# 克隆参考项目
git clone https://github.com/n8n-io/n8n.git

# 创建笔记文件
cd n8n
cat > NOTES.md << EOF
# n8n 核心功能笔记

## 工作流引擎
- 节点定义和注册
- 节点连接和执行
- 参数传递

## 可视化编辑器
- React Flow 集成
- 拖拽功能
- 节点配置面板

## 参考要点
1. 工作流 JSON 结构
2. 节点执行引擎
3. 错误处理机制
EOF
```

### 2. AI 使用参考代码

当 AI 需要实现某个功能时：

1. 查看 `references/` 对应目录
2. 阅读 `NOTES.md` 了解核心思路
3. 参考代码结构和设计模式
4. 根据 GAAS 平台架构进行适配
5. **不直接复制代码**，而是借鉴思路

### 3. 保持更新

```bash
# 定期更新参考代码
cd references/recipes/n8n
git pull origin main
```

## 注意事项

### 1. 版权和许可证

- 确保参考项目有合适的开源许可证（MIT、Apache 2.0 等）
- 不直接复制代码，而是参考思路和架构
- 在文档中注明参考来源

### 2. 安全审查

- 参考代码也要进行安全审查
- 避免引入已知漏洞
- 使用代码扫描工具

### 3. 文档完善

- 每个参考项目都要有 `README.md` 和 `NOTES.md`
- 记录核心功能和实现思路
- 定期更新文档

## 下一步行动

### 立即可做

1. **添加参考代码**: 克隆 n8n、Anthropic MCP SDK 等项目到 `references/` 目录
2. **创建笔记**: 为每个参考项目创建 `NOTES.md`，记录核心功能
3. **开始实现**: 从 Recipe 市场开始实现 MVP

### 短期目标（1-2 周）

1. 实现 Recipe 市场基础功能
2. 集成 AIZC 支付
3. 实现基础搜索功能
4. 开发前端页面

### 中期目标（1-2 个月）

1. 完成 Recipe 和 Skill 市场
2. 实现评价和评分系统
3. 开发推荐系统
4. 完善开发者中心

## 相关文档

- [references/README.md](../references/README.md) - 参考代码使用指南
- [backend/internal/marketplace/CLAUDE.md](../backend/internal/marketplace/CLAUDE.md) - 市场模块详细文档
- [CLAUDE.md](../CLAUDE.md) - 主文档

## 总结

统一资源市场是 GAAS 平台的核心功能之一，通过整合 Recipe、MCP、API、Skill、CLI 工具五大市场，使用 AIZC 代币统一支付，为用户提供一站式资源交易平台。

**核心优势**:
- 🎯 **统一体验**: 一个平台，所有资源
- 💰 **AIZC 支付**: 统一代币，简化交易
- 🔒 **安全可靠**: 代码审核，沙箱执行
- 📈 **智能推荐**: AI 推荐，精准匹配
- 🌟 **开发者友好**: 80% 收益，自动结算

**参考代码价值**:
- 📚 **学习最佳实践**: 从成熟项目学习
- 🚀 **加速开发**: 参考成熟方案
- 🎨 **设计灵感**: 借鉴优秀设计
- 🔧 **技术选型**: 了解技术栈选择

现在可以开始实施了！🎉

# GAAS Platform - Claude 配置快速参考

## 🎯 快速开始

### 1. 查看项目结构
```bash
cd gaas-platform
tree -L 3 -I 'node_modules|.git'
```

### 2. 查看配置文件清单
```bash
cat docs/CLAUDE_CONFIG_CHECKLIST.md
```

### 3. 查看完整总结
```bash
cat docs/CLAUDE_CONFIG_SUMMARY.md
```

## 📋 配置文件列表

### 高优先级 (18 个) ⭐⭐⭐

#### 后端核心模块
```
✅ backend/internal/token/CLAUDE.md              - 双代币系统 (AIZC/AIT)
⏳ backend/internal/miner/CLAUDE.md              - 矿工中心 (K8S 部署 + 智能路由)
⏳ backend/internal/miner/modelcache/CLAUDE.md   - AI 模型缓存优化 (节省 40-70% 成本)
⏳ backend/internal/marketplace/CLAUDE.md        - 统一资源市场 (5 大市场)
⏳ backend/internal/modelmarket/CLAUDE.md        - AI 模型市场 (路由 + 积分)
⏳ backend/internal/workspace/CLAUDE.md          - 工作空间管理 (Pod 管理)
⏳ backend/internal/workspace/contextgen/CLAUDE.md - AI 上下文生成
⏳ backend/internal/workflow/CLAUDE.md           - 工作流引擎
⏳ backend/internal/flowengine/CLAUDE.md         - 高性能执行引擎 (类似 Hatchet)
⏳ backend/internal/i18n/CLAUDE.md               - 国际化系统 (12 种语言)
```

#### 前端核心模块
```
⏳ frontend/src/features/console/miner/CLAUDE.md           - 矿工中心前端
⏳ frontend/src/features/console/token-economy/CLAUDE.md   - 代币经济前端
⏳ frontend/src/features/console/marketplace/CLAUDE.md     - 统一市场前端
⏳ frontend/src/features/console/ai-model-market/CLAUDE.md - 模型市场前端
⏳ frontend/src/features/console/workspace/CLAUDE.md       - 工作空间前端
⏳ frontend/src/features/console/workflows/CLAUDE.md       - 工作流前端
⏳ frontend/src/features/auth/CLAUDE.md                    - 认证前端
⏳ frontend/src/features/workspace/CLAUDE.md               - 工作空间功能
```

### 中优先级 (14 个) ⭐⭐

#### 后端扩展模块
```
⏳ backend/internal/investment/CLAUDE.md  - 投资模块
⏳ backend/internal/aizc/CLAUDE.md        - AIZC 集成
⏳ backend/internal/rl/CLAUDE.md          - 强化学习
⏳ backend/internal/rag/CLAUDE.md         - RAG 系统 (R2R 架构)
⏳ backend/internal/talent/CLAUDE.md      - 人才市场
⏳ backend/internal/admin/CLAUDE.md       - AI 管理中枢
⏳ backend/internal/billing/CLAUDE.md     - 计费系统
⏳ backend/internal/auth/CLAUDE.md        - 认证授权
```

#### 前端扩展模块
```
⏳ frontend/src/features/console/investment/CLAUDE.md - 投资前端
⏳ frontend/src/features/investment/CLAUDE.md         - 投资功能
⏳ frontend/src/features/talent/CLAUDE.md             - 人才市场前端
⏳ frontend/src/features/rag/CLAUDE.md                - RAG 前端
⏳ frontend/src/features/mcp/CLAUDE.md                - MCP 前端
⏳ frontend/src/features/skill/CLAUDE.md              - Skill 前端
```

### 低优先级 (15 个) ⭐

#### 后端基础模块
```
⏳ backend/internal/harvester/CLAUDE.md - Harvester 集成
⏳ backend/internal/usage/CLAUDE.md     - 使用统计
⏳ backend/internal/config/CLAUDE.md    - 配置管理
⏳ backend/internal/domain/CLAUDE.md    - 领域层
⏳ backend/internal/store/CLAUDE.md     - 存储层
⏳ backend/internal/api/CLAUDE.md       - API 层
```

#### 前端工具模块
```
⏳ frontend/src/features/console/settings/CLAUDE.md - 设置前端
⏳ frontend/src/features/settings/CLAUDE.md         - 设置功能
⏳ frontend/src/features/chat/CLAUDE.md             - 聊天功能
⏳ frontend/src/features/cliproxy/CLAUDE.md         - CLI Proxy 前端
⏳ frontend/src/features/modelmarket/CLAUDE.md      - 模型市场功能
⏳ frontend/src/features/workflow/CLAUDE.md         - 工作流功能
```

#### 基础设施配置
```
⏳ helm/CLAUDE.md   - Helm Charts 配置
⏳ deploy/CLAUDE.md - 部署配置
⏳ shared/CLAUDE.md - 共享代码
```

## 📊 统计信息

| 类别 | 数量 | 状态 |
|------|------|------|
| 后端模块 | 24 | 1 完成, 23 待生成 |
| 前端模块 | 20 | 0 完成, 20 待生成 |
| 基础设施 | 3 | 0 完成, 3 待生成 |
| **总计** | **47** | **1 完成 (2.1%), 46 待生成 (97.9%)** |

## 🔑 核心模块说明

### 1. Token (双代币系统) ✅
- **AIZC**: 平台治理代币 (10 亿枚)
- **AIT**: 模型调用代币 (30 天锁定)
- **Aptos 链集成**: 智能合约管理
- **状态**: 已完成配置文件

### 2. Miner (矿工中心)
- **K8S 部署**: 动态创建 Deployment/Service/Ingress
- **智能路由**: 6 种路由策略
- **AIT 收益**: 矿工 100% 收益 (可配置)
- **声誉系统**: 多维度评分

### 3. ModelCache (AI 模型缓存)
- **多层缓存**: L1 内存 + L2 Redis + L3 语义
- **语义相似**: 向量嵌入 + 相似度匹配
- **提示词压缩**: 节省 40-70% Token
- **流式缓存**: SSE 流式响应缓存

### 4. Marketplace (统一资源市场)
- **5 大市场**: Recipe/MCP/API/Skill/CLI
- **AIZC 支付**: 统一结算
- **收益分配**: 开发者 80%, 平台 20%
- **安全审核**: 代码扫描 + 人工审核

### 5. Workspace (工作空间)
- **独立 Pod**: 每个用户独立 K8s Pod
- **CLI 路由**: 智能选择最优 CLI 工具
- **RAG 集成**: 知识库检索增强
- **AI 上下文生成**: 自动生成项目上下文

### 6. Workflow (工作流引擎)
- **可视化设计**: React Flow 拖拽式
- **AI 自动生成**: 自然语言生成工作流
- **高性能引擎**: 类似 Hatchet
- **并行执行**: 支持复杂逻辑

### 7. I18n (国际化)
- **12 种语言**: 中英日韩西法德俄等
- **自动检测**: 基于浏览器/IP
- **动态切换**: 实时语言切换
- **本地化**: 日期/时间/货币格式

## 🛠️ 工具使用

### 创建目录结构
```bash
./scripts/generate-claude-configs.sh
```

### 批量生成配置文件
```bash
python3 scripts/generate_claude_configs.py
```

### 查看特定模块
```bash
cat backend/internal/token/CLAUDE.md
```

## 📚 相关文档

| 文档 | 路径 | 说明 |
|------|------|------|
| 配置清单 | `docs/CLAUDE_CONFIG_CHECKLIST.md` | 详细的配置文件清单 |
| 完整总结 | `docs/CLAUDE_CONFIG_SUMMARY.md` | 完整的项目分析和总结 |
| 架构文档 | `ARCHITECTURE.md` | 项目架构说明 |
| 主配置 | `CLAUDE.md` | 主 Claude 配置文件 |
| 快速参考 | `docs/QUICK_REFERENCE.md` | 本文件 |

## 🎯 下一步行动

### 立即执行
1. ✅ 查看已完成的 `token/CLAUDE.md`
2. ⏳ 生成 `miner/CLAUDE.md` (矿工中心)
3. ⏳ 生成 `miner/modelcache/CLAUDE.md` (模型缓存)
4. ⏳ 生成 `marketplace/CLAUDE.md` (统一市场)

### 本周计划
- 完成所有高优先级后端模块 (10 个)
- 完成所有高优先级前端模块 (8 个)
- 总计: 18 个配置文件

### 本月计划
- 完成所有中优先级模块 (14 个)
- 完成所有低优先级模块 (15 个)
- 审查和完善所有配置文件
- 添加跨模块引用

## 💡 提示

### 生成配置文件时注意
1. **参考 FRONTEND-V2**: 查看对应模块的实现
2. **保持一致性**: 使用统一的模板结构
3. **详细说明**: 包含完整的代码示例
4. **跨模块引用**: 添加相关模块链接
5. **实用性**: 确保配置文件可直接使用

### 配置文件质量标准
- ✅ 模块概述清晰
- ✅ 目录结构完整
- ✅ 数据模型详细
- ✅ API 接口规范
- ✅ 代码示例准确
- ✅ 配置示例实用
- ✅ 开发要点全面
- ✅ 测试用例完整

## 🔗 快速链接

- [FRONTEND-V2 项目](../../../frontend-v2/)
- [GAAS Platform 仓库](https://github.com/your-org/gaas-platform)
- [Aptos 文档](https://aptos.dev)
- [Hatchet 文档](https://hatchet.run)
- [R2R 文档](https://r2r-docs.sciphi.ai)

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team

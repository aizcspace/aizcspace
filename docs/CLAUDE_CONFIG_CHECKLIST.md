# GAAS Platform - Claude 配置文件生成清单

## 项目概述

基于 FRONTEND-V2 项目的全面分析，为 GAAS-PLATFORM 创建完整的 Claude 配置文件结构。

## 配置文件统计

- **后端模块**: 24 个
- **前端模块**: 20 个
- **基础设施**: 3 个
- **总计**: 47 个配置文件

## 生成优先级

### 🔥 高优先级 (核心模块)

#### 后端核心模块 (10 个)
1. ✅ `backend/internal/token/CLAUDE.md` - 双代币系统
2. ⏳ `backend/internal/miner/CLAUDE.md` - 矿工中心
3. ⏳ `backend/internal/miner/modelcache/CLAUDE.md` - AI 模型缓存优化
4. ⏳ `backend/internal/marketplace/CLAUDE.md` - 统一资源市场
5. ⏳ `backend/internal/modelmarket/CLAUDE.md` - AI 模型市场
6. ⏳ `backend/internal/workspace/CLAUDE.md` - 工作空间管理
7. ⏳ `backend/internal/workspace/contextgen/CLAUDE.md` - AI 上下文生成
8. ⏳ `backend/internal/workflow/CLAUDE.md` - 工作流引擎
9. ⏳ `backend/internal/flowengine/CLAUDE.md` - 高性能执行引擎
10. ⏳ `backend/internal/i18n/CLAUDE.md` - 国际化系统

#### 前端核心模块 (8 个)
11. ⏳ `frontend/src/features/console/miner/CLAUDE.md` - 矿工中心前端
12. ⏳ `frontend/src/features/console/token-economy/CLAUDE.md` - 代币经济前端
13. ⏳ `frontend/src/features/console/marketplace/CLAUDE.md` - 统一市场前端
14. ⏳ `frontend/src/features/console/ai-model-market/CLAUDE.md` - 模型市场前端
15. ⏳ `frontend/src/features/console/workspace/CLAUDE.md` - 工作空间前端
16. ⏳ `frontend/src/features/console/workflows/CLAUDE.md` - 工作流前端
17. ⏳ `frontend/src/features/auth/CLAUDE.md` - 认证前端
18. ⏳ `frontend/src/features/workspace/CLAUDE.md` - 工作空间功能

### 🟡 中优先级 (扩展模块)

#### 后端扩展模块 (8 个)
19. ⏳ `backend/internal/investment/CLAUDE.md` - 投资模块
20. ⏳ `backend/internal/aizc/CLAUDE.md` - AIZC 集成
21. ⏳ `backend/internal/rl/CLAUDE.md` - 强化学习
22. ⏳ `backend/internal/rag/CLAUDE.md` - RAG 系统
23. ⏳ `backend/internal/talent/CLAUDE.md` - 人才市场
24. ⏳ `backend/internal/admin/CLAUDE.md` - AI 管理中枢
25. ⏳ `backend/internal/billing/CLAUDE.md` - 计费系统
26. ⏳ `backend/internal/auth/CLAUDE.md` - 认证授权

#### 前端扩展模块 (6 个)
27. ⏳ `frontend/src/features/console/investment/CLAUDE.md` - 投资前端
28. ⏳ `frontend/src/features/investment/CLAUDE.md` - 投资功能
29. ⏳ `frontend/src/features/talent/CLAUDE.md` - 人才市场前端
30. ⏳ `frontend/src/features/rag/CLAUDE.md` - RAG 前端
31. ⏳ `frontend/src/features/mcp/CLAUDE.md` - MCP 前端
32. ⏳ `frontend/src/features/skill/CLAUDE.md` - Skill 前端

### 🟢 低优先级 (基础设施和工具)

#### 后端基础模块 (6 个)
33. ⏳ `backend/internal/harvester/CLAUDE.md` - Harvester 集成
34. ⏳ `backend/internal/usage/CLAUDE.md` - 使用统计
35. ⏳ `backend/internal/config/CLAUDE.md` - 配置管理
36. ⏳ `backend/internal/domain/CLAUDE.md` - 领域层
37. ⏳ `backend/internal/store/CLAUDE.md` - 存储层
38. ⏳ `backend/internal/api/CLAUDE.md` - API 层

#### 前端工具模块 (6 个)
39. ⏳ `frontend/src/features/console/settings/CLAUDE.md` - 设置前端
40. ⏳ `frontend/src/features/settings/CLAUDE.md` - 设置功能
41. ⏳ `frontend/src/features/chat/CLAUDE.md` - 聊天功能
42. ⏳ `frontend/src/features/cliproxy/CLAUDE.md` - CLI Proxy 前端
43. ⏳ `frontend/src/features/modelmarket/CLAUDE.md` - 模型市场功能
44. ⏳ `frontend/src/features/workflow/CLAUDE.md` - 工作流功能

#### 基础设施配置 (3 个)
45. ⏳ `helm/CLAUDE.md` - Helm Charts 配置
46. ⏳ `deploy/CLAUDE.md` - 部署配置
47. ⏳ `shared/CLAUDE.md` - 共享代码

## 配置文件模板结构

每个 CLAUDE.md 文件应包含以下部分：

### 1. 模块概述
- 模块名称和简介
- 核心职责
- 在系统中的位置

### 2. 目录结构
- 文件组织
- 子模块说明

### 3. 核心功能
- 主要功能列表
- 功能实现说明

### 4. 数据模型
- 数据结构定义
- 数据库表结构（后端）
- TypeScript 接口（前端）

### 5. API 接口
- RESTful API 定义
- 请求/响应示例
- 错误处理

### 6. 核心实现
- 关键代码示例
- 算法说明
- 最佳实践

### 7. 配置示例
- 配置文件格式
- 环境变量
- 默认值

### 8. 开发要点
- 注意事项
- 常见问题
- 性能优化
- 安全考虑

### 9. 测试用例
- 单元测试示例
- 集成测试示例

### 10. 依赖项
- 外部依赖
- 内部依赖

### 11. 相关文档
- 参考链接
- 相关模块

## 生成进度

- ✅ 已完成: 1/47 (2.1%)
- ⏳ 进行中: 0/47 (0%)
- ⏸️ 待开始: 46/47 (97.9%)

## 下一步行动

1. 按优先级顺序生成配置文件
2. 每个配置文件包含完整的模块说明
3. 确保配置文件之间的一致性
4. 添加跨模块引用和依赖关系

## 参考资料

- FRONTEND-V2 项目分析报告
- GAAS Platform 架构文档
- 各模块现有代码
- 开源项目最佳实践

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team

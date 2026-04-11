# GAAS Platform CLAUDE.md 文档优化方案

## 现状分析

### 已创建的文档 (230个)

| 类别 | 数量 | 质量评估 |
|------|------|---------|
| 后端模块 | ~30 | 详细但缺少验收标准 |
| 合约模块 | ~12 | 设计完整 |
| 前端模块 | ~50 | 有index.tsx |
| 分散CLAUDE | ~130 | 大部分是模板 |

### 主要问题

1. **缺少优先级**: 230个文档没有明确开发顺序
2. **缺少验收标准**: 大部分文档只有设计没有测试标准
3. **依赖关系不清晰**: 模块间依赖混乱
4. **文档与代码脱节**: 部分文档已过时
5. **缺少快速参考**: 新人上手困难

---

## 优化方案

### 第一步：创建 Master CLAUDE.md

创建项目根目录的超级主文档：

```markdown
# GAAS Platform - 超级主控

## 项目愿景
## 核心架构
## 模块地图 (可视化依赖图)
## 开发路线图
## 快速开始
## 模块索引 (链接到所有CLAUDE.md)
```

### 第二步：按阶段重组CLAUDE.md

```
Phase-1-FOUNDATION/
├── Token.md          ← 合并token相关
├── Escrow.md         ← 新建
├── Marketplace.md    ← 合并marketplace相关
└── README.md         ← 阶段总览

Phase-2-DEFINANCE/
├── DEX.md
├── Launchpad.md
├── Governance.md
└── README.md

Phase-3-AI/
├── Miner-v2.md
├── RAG.md
└── README.md

Phase-4-FRONTEND/
├── Console.md
├── Workbench.md
└── README.md
```

### 第三步：统一CLAUDE.md模板

```markdown
# {模块名}

## 1. 一句话定位
## 2. 依赖/被依赖
## 3. 核心API (3-5个)
## 4. 数据流图
## 5. 开发任务 (带checkbox)
## 6. 验收标准
## 7. 测试用例
## 8. 相关文档
```

---

## 实施计划

### Week 1: 根文档 + Token
- [x] 创建 `MASTER_CLAUDE.md`
- [ ] 重写 `backend/internal/token/CLAUDE.md`
- [ ] 添加 `contracts/sources/token/CLAUDE.md`
- [ ] 创建验收标准

### Week 2: 核心合约
- [ ] 重写 `Marketplace.md`
- [ ] 新建 `Escrow.md`
- [ ] 新建 `DEX.md`
- [ ] 更新依赖图

### Week 3: 后端模块
- [ ] 重组 `backend/CLAUDE.md`
- [ ] 为核心模块添加验收标准
- [ ] 创建模块索引

### Week 4: 前端 + 文档同步
- [ ] 前端模块重组
- [ ] 代码与文档同步检查
- [ ] 创建快速参考

---

## 具体优化清单

### 高优先级 (必须优化)

1. **backend/CLAUDE.md** - 添加开发路线图
2. **backend/internal/token/CLAUDE.md** - 添加验收标准
3. **backend/internal/marketplace/CLAUDE.md** - 补充API文档
4. **backend/internal/miner/v2/CLAUDE.md** - 补充架构细节
5. **contracts/sources/*/CLAUDE.md** - 统一格式

### 中优先级 (建议优化)

6. **frontend/src/features/*/CLAUDE.md** - 统一格式
7. **docs/CLAUDE.md** - 文档索引
8. **ARCHITECTURE.md** - 更新最新架构

### 低优先级 (有空再做)

9. 分散的 `.claude/CLAUDE.md` - 整理到父目录
10. 过时的备份文件 - 清理或归档

---

## 新CLAUDE.md模板

```markdown
# {模块名}

> 一句话描述模块功能

## 定位
- **层级**: (gateway/service/repository)
- **依赖**: moduleA, moduleB
- **被依赖**: moduleC, moduleD

## 快速API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/xxx | 创建xxx |
| GET | /api/v1/xxx/:id | 获取xxx |

## 核心流程

```
用户请求 → [验证] → [业务逻辑] → [存储] → 返回
```

## 开发任务

- [ ] 任务1
- [ ] 任务2
- [ ] 任务3

## 验收标准

```bash
# 必须通过的测试
go test ./internal/{module}/... -cover 80%
```

## 相关文档
- [相关CLAUDE.md](../other/CLAUDE.md)
- [API文档](../docs/api.md)
```

---

## 执行检查清单

### 创建Master文档
- [ ] 项目愿景和目标
- [ ] 核心架构图 (ASCII)
- [ ] 模块依赖矩阵
- [ ] 开发路线图
- [ ] 快速开始指南

### 优化现有文档
- [ ] Token模块 (验收标准)
- [ ] Marketplace模块 (API文档)
- [ ] miner/v2模块 (架构细节)
- [ ] DEX模块 (新建)
- [ ] Escrow模块 (新建)

### 清理文档
- [ ] 删除过时备份
- [ ] 合并重复文档
- [ ] 统一格式
- [ ] 更新索引
```

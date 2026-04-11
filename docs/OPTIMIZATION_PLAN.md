# GAAS Platform 文档优化执行计划

## 1. 现状分析

### 1.1 文档统计

| 类型 | 数量 | 说明 |
|------|------|------|
| 主 CLAUDE.md | ~350 | 模块根目录的文档 |
| .claude/CLAUDE.md | ~102 | 重复/冗余文档 |
| 子目录 CLAUDE.md | ~50 | 需要合并到主文档 |

### 1.2 主要问题

1. **重复文档**: 102 个 `.claude/CLAUDE.md` 与主文档重复
2. **内容不一致**: 同一模块的不同文档描述冲突
3. **格式不统一**: 各文档结构、标记、风格差异大
4. **维护困难**: 多处修改，容易遗漏

## 2. 优化目标

### 2.1 短期目标 (1-2 天)

- [ ] 删除所有 `.claude/CLAUDE.md` 重复文档
- [ ] 合并子目录文档到主文档
- [ ] 确保每个模块只有一个 CLAUDE.md

### 2.2 中期目标 (3-5 天)

- [ ] 统一所有文档格式 (使用标准模板)
- [ ] 更新根级 CLAUDE.md 架构图
- [ ] 建立模块间链接关系

### 2.3 长期目标 (1-2 周)

- [ ] 完善所有模块文档内容
- [ ] 添加架构图和流程图
- [ ] 建立自动化文档检查

## 3. 执行步骤

### 阶段 1: 清理重复文档 (今天完成)

#### 步骤 1.1: 备份重复文档

```bash
cd /home/anzhe/gaas-platform

# 创建备份目录
mkdir -p .doc-backup/$(date +%Y%m%d)

# 备份所有 .claude/CLAUDE.md
find . -path "*/.claude/CLAUDE.md" -type f -exec cp --parents {} .doc-backup/$(date +%Y%m%d)/ \;

echo "备份完成"
```

#### 步骤 1.2: 安全删除重复文档

```bash
# 删除所有 .claude/CLAUDE.md
find . -path "*/.claude/CLAUDE.md" -type f -delete

# 删除空的 .claude 目录
find . -type d -name ".claude" -empty -delete

echo "重复文档清理完成"
```

#### 步骤 1.3: 合并子目录文档

需要合并的模块:

| 模块 | 主文档 | 子文档 | 操作 |
|------|--------|--------|------|
| vphone | vphone/CLAUDE.md | vphone/api/.claude/CLAUDE.md | 合并 |
| vphone | vphone/CLAUDE.md | vphone/service/.claude/CLAUDE.md | 合并 |
| dex | dex/CLAUDE.md | dex/matching/.claude/CLAUDE.md | 合并 |
| dex | dex/CLAUDE.md | dex/orderbook/.claude/CLAUDE.md | 合并 |
| launchpad | launchpad/CLAUDE.md | launchpad/sale/.claude/CLAUDE.md | 合并 |

### 阶段 2: 统一文档格式 (明天完成)

#### 步骤 2.1: 更新根级 CLAUDE.md

使用标准模板更新 `/home/anzhe/gaas-platform/CLAUDE.md`。

#### 步骤 2.2: 更新后端根文档

使用标准模板更新 `/home/anzhe/gaas-platform/backend/CLAUDE.md`。

#### 步骤 2.3: 更新核心模块文档

优先更新以下核心模块:

1. AIZC 模块
2. RL 模块
3. RAG 模块
4. Workspace 模块
5. FlowEngine 模块
6. Miner 模块
7. DEX 模块
8. Marketplace 模块

### 阶段 3: 完善内容 (本周完成)

#### 步骤 3.1: 添加架构图

为每个模块添加 Mermaid 架构图:

```markdown
```mermaid
graph TD
    A[上游模块] --> B[本模块]
    B --> C[下游模块]
```
```

#### 步骤 3.2: 完善 API 文档

补充缺失的 API 接口定义。

#### 步骤 3.3: 添加数据模型

补充 GORM 模型定义。

## 4. 关键模块文档优化

### 4.1 AIZC 模块 (最高优先级)

**当前问题**:
- 两个文档内容冲突
- 缺少 handler 层说明
- 缺少 GORM 模型

**优化内容**:
1. 合并两个文档
2. 添加 handler 层设计
3. 添加模型定义
4. 明确与 RL/Workspace 的边界

### 4.2 RL 模块

**当前问题**:
- 文档过长 (665 行)
- 代码示例过多
- 缺少简洁的架构说明

**优化内容**:
1. 精简代码示例
2. 添加架构图
3. 明确接口定义

### 4.3 RAG 模块

**当前问题**:
- 两个文档版本不同 (v1.0 vs v2.0)
- 内容冲突

**优化内容**:
1. 合并为统一版本
2. 更新为 v2.0 内容
3. 删除旧版本

## 5. 自动化脚本

### 5.1 文档检查脚本

```bash
#!/bin/bash
# scripts/check-docs.sh

echo "=== GAAS Platform 文档检查 ==="

# 1. 检查重复文档
echo -e "\n1. 检查 .claude/CLAUDE.md 重复文档..."
DUPLICATES=$(find . -path "*/.claude/CLAUDE.md" -type f 2>/dev/null | wc -l)
if [ $DUPLICATES -gt 0 ]; then
    echo "❌ 发现 $DUPLICATES 个重复文档"
    find . -path "*/.claude/CLAUDE.md" -type f 2>/dev/null
else
    echo "✅ 没有发现重复文档"
fi

# 2. 检查空文档
echo -e "\n2. 检查空文档..."
EMPTY_DOCS=$(find . -name "CLAUDE.md" -size -200c -type f 2>/dev/null)
if [ -n "$EMPTY_DOCS" ]; then
    echo "⚠️  发现空文档:"
    echo "$EMPTY_DOCS"
else
    echo "✅ 没有发现空文档"
fi

# 3. 检查缺少文档的模块
echo -e "\n3. 检查缺少文档的模块..."
for dir in backend/internal/*/; do
    if [ -d "$dir" ] && [ ! -f "$dir/CLAUDE.md" ]; then
        echo "⚠️  缺少文档: $dir"
    fi
done

# 4. 统计文档数量
echo -e "\n4. 文档统计..."
echo "主文档数量: $(find . -name "CLAUDE.md" -not -path "*/.claude/*" -not -path "*/references/*" -type f 2>/dev/null | wc -l)"

echo -e "\n=== 检查完成 ==="
```

### 5.2 文档生成脚本

```bash
#!/bin/bash
# scripts/generate-module-doc.sh

MODULE_NAME=$1
MODULE_PATH=$2

if [ -z "$MODULE_NAME" ] || [ -z "$MODULE_PATH" ]; then
    echo "用法: $0 <模块名> <模块路径>"
    echo "示例: $0 aizc backend/internal/aizc"
    exit 1
fi

DOC_PATH="$MODULE_PATH/CLAUDE.md"

if [ -f "$DOC_PATH" ]; then
    echo "文档已存在: $DOC_PATH"
    read -p "是否覆盖? (y/n) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 0
    fi
fi

cat > "$DOC_PATH" << EOF
# $MODULE_NAME - <一句话描述>

## 📋 模块概述

**定位**: <模块定位>

**核心业务**:
1. <核心业务1>
2. <核心业务2>
3. <核心业务3>

## 🏗️ 架构设计

### 依赖关系
\`\`\`
[上游模块] → [$MODULE_NAME] → [下游模块]
\`\`\`

### 目录结构
\`\`\`
$MODULE_NAME/
├── api/              # HTTP接口层
├── service/          # 业务逻辑层
├── repository/       # 数据访问层
├── model/            # 领域模型层
└── types/            # 类型定义
\`\`\`

## 🔌 接口定义

### HTTP API
| 方法 | 路径 | 描述 | 状态 |
|------|------|------|------|
| GET | /api/v1/xxx | 描述 | ⏳ |

## 📊 数据模型

### 核心实体
\`\`\`go
type Entity struct {
    ID        string    \`gorm:"primaryKey"\`
    CreatedAt time.Time
    UpdatedAt time.Time
}
\`\`\`

## 🚀 部署信息

- **端口**: <端口>
- **副本数**: 1
- **资源**: CPU 1核, 内存 2GB

## 📚 参考项目

- [references/<project>/](../../../references/<project>/) - <描述>

## 🔗 相关文档

- [后端架构](../../CLAUDE.md)

---

**版本**: v0.1.0
**更新**: $(date +%Y-%m-%d)
**维护者**: GAAS Platform Team
EOF

echo "文档已生成: $DOC_PATH"
```

## 6. 执行时间表

| 时间 | 任务 | 负责人 |
|------|------|--------|
| 今天 | 备份并删除重复文档 | Claude |
| 今天 | 合并子目录文档 | Claude |
| 明天 | 更新根级文档 | Claude |
| 明天 | 更新核心模块文档 | Claude |
| 本周 | 完善所有模块内容 | Claude |
| 下周 | 建立自动化检查 | Claude |

## 7. 检查点

### 检查点 1: 重复文档清理完成

- [ ] 所有 `.claude/CLAUDE.md` 已删除
- [ ] 备份已创建
- [ ] 模块主文档保留

### 检查点 2: 核心模块文档更新完成

- [ ] AIZC 文档更新
- [ ] RL 文档更新
- [ ] RAG 文档更新
- [ ] Workspace 文档更新
- [ ] FlowEngine 文档更新

### 检查点 3: 所有文档标准化完成

- [ ] 所有文档使用标准模板
- [ ] 所有文档格式统一
- [ ] 所有链接可点击
- [ ] 自动化检查通过

---

**计划版本**: v1.0
**创建日期**: 2026-03-29
**执行人**: Claude

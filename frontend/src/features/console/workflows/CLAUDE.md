# Workflows Module - 工作流模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Workflows 模块负责 GAAS Platform 的工作流编排：
- 🔄 可视化工作流编辑器
- 📝 工作流模板
- ▶️ 执行监控
- 📊 运行历史

## 目录结构

```
workflows/
├── WorkflowsHomePage.tsx       # 工作流主页
├── WorkflowEditor.tsx            # 工作流编辑器
├── WorkflowRunPage.tsx           # 运行详情
├── components/
│   ├── WorkflowCanvas.tsx       # 画布组件
│   ├── NodePalette.tsx          # 节点面板
│   ├── PropertiesPanel.tsx       # 属性面板
│   └── SchemaForm.tsx           # Schema 表单
├── hooks/
│   └── useWorkflow.ts
└── services/
    └── workflowApi.ts
```

## 核心组件

### WorkflowCanvas - 画布

**功能**：
- 节点拖拽
- 连线绘制
- 缩放平移
- 选中高亮

### NodePalette - 节点面板

**功能**：
- 节点分类
- 搜索过滤
- 拖拽添加

### SchemaForm - Schema 配置表单

**功能**：
- JSON Schema 渲染
- 表单验证
- 动态字段

## 类型定义

```typescript
interface Workflow {
  id: string;
  name: string;
  description: string;
  graph: WorkflowGraph;
  status: 'draft' | 'published';
  version: number;
  createdAt: number;
  updatedAt: number;
}

interface WorkflowGraph {
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
}

interface WorkflowNode {
  id: string;
  type: string;  // 'start' | 'llm' | 'tool' | 'condition' | 'end'
  position: { x: number; y: number };
  data: Record<string, any>;
  config: NodeConfig;
}

interface WorkflowEdge {
  id: string;
  source: string;
  target: string;
  label?: string;
}
```

## API

```typescript
// /api/workflows
GET    /workflows             # 工作流列表
POST   /workflows             # 创建工作流
GET    /workflows/:id         # 工作流详情
PUT    /workflows/:id         # 更新工作流
POST   /workflows/:id/run      # 运行工作流
GET    /workflows/:id/runs     # 运行历史
```

## 节点类型

| 类型 | 说明 | 配置 |
|------|------|------|
| start | 开始节点 | - |
| llm | LLM 调用 | model, prompt |
| tool | 工具调用 | toolName, params |
| condition | 条件分支 | conditions |
| loop | 循环 | loopCount |
| end | 结束节点 | output |

**最后更新**: 2026-03-29
**版本**: v1.0.0

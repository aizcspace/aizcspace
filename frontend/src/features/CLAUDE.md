# Features Module - 功能模块目录

> 版本: v1.0 | 更新: 2026-03-29 | 状态: ✅

## 模块概述

Features 目录包含所有业务功能模块：
- 🎯 控制台功能 (console/)
- 🛒 电商功能 (ecommerce/)
- 💬 社区功能 (community/)
- 🌐 聊天功能 (chat/)
- 💰 钱包功能 (wallet/)

## 目录结构

```
features/
├── console/      # 主控制台
├── community/    # 社区模块
├── chat/         # 聊天模块
├── wallet/       # 钱包模块
├── marketplace/  # 市场模块
├── billing/      # 计费模块
├── admin/        # 管理模块
├── dex/          # DEX 模块
├── launchpad/    # 发射台模块
├── governance/   # 治理模块
├── workflow/     # 工作流模块
├── rag/          # RAG 模块
├── video/        # 视频模块
├── mcp/          # MCP 模块
├── ai-models/    # AI 模型
├── ai-agents/    # AI Agent
├── auth/         # 认证
├── settings/     # 设置
├── notifications/ # 通知
├── (50+ 垂直行业模块)
```

## 模块命名规范

- 目录名使用 kebab-case
- 每个子目录包含 CLAUDE.md
- Props 接口使用 camelCase
- 类型使用 snake_case（与后端一致）

## 开发规范

1. 每个功能模块独立
2. 使用 Zustand 管理状态
3. API 服务统一在 services/
4. 组件使用 shadcn/ui

## Multica 借鉴: Console Skills 页面与 Query Keys 模式

> 参考 [Multica](../../../../references/multica/) 的 `packages/views/skills/` 和 `packages/core/issues/queries.ts`

### 1. 文件浏览器式 Skills 编辑器

Console 的 Skill 市场/编辑器应参考 Multica 的 Skills 页面，采用 **Resizable 文件浏览器 + Monaco 编辑器** 布局：

```
┌─────────────────────────────────────────────────┐
│ Skills 编辑器                                    │
├────────────────┬────────────────────────────────┤
│ 📁 skill-name  │  ┌────────────────────────────┐│
│    SKILL.md    │  │  Monaco Editor             ││
│    utils.py    │  │  (Markdown / Code)         ││
│    tests/      │  └────────────────────────────┘│
│    assets/     │                                │
├────────────────┴────────────────────────────────┤
│ [保存] [导入] [导出] [发布到市场]                │
└─────────────────────────────────────────────────┘
```

**规范**:
- 每个 Skill 是一个目录，包含 `SKILL.md` + 附属文件
- 左侧文件树支持右键新建/重命名/删除
- 编辑器基于 Monaco 或 CodeMirror，支持 YAML frontmatter 高亮
- 支持从外部 URL (`clawhub.ai` / `skills.sh`) 导入

```typescript
// features/console/skills/components/skills-editor.tsx
import { ResizablePanelGroup, ResizablePanel, ResizableHandle } from '@/components/ui/resizable';

export function SkillsEditor({ skillPath }: { skillPath: string }) {
  const { files, selectedFile, setSelectedFile } = useSkillFiles(skillPath);

  return (
    <ResizablePanelGroup direction="horizontal">
      <ResizablePanel defaultSize={25}>
        <SkillFileTree files={files} onSelect={setSelectedFile} />
      </ResizablePanel>
      <ResizableHandle />
      <ResizablePanel defaultSize={75}>
        <MonacoEditor path={selectedFile.path} content={selectedFile.content} />
      </ResizablePanel>
    </ResizablePanelGroup>
  );
}
```

### 2. Query Keys 工厂模式

参考 Multica 的 `issueKeys` / `workspaceKeys` 工厂，所有 console 模块必须定义统一的 Query Keys：

```typescript
// features/console/skills/queries/skillKeys.ts
export const skillKeys = {
  all: ['skills'] as const,
  lists: (wsId: string) => [...skillKeys.all, 'list', wsId] as const,
  detail: (wsId: string, id: string) => [...skillKeys.all, 'detail', wsId, id] as const,
  content: (wsId: string, id: string, path: string) =>
    [...skillKeys.all, 'content', wsId, id, path] as const,
};

// 配合 queryOptions 使用
export const skillListOptions = (wsId: string) => ({
  queryKey: skillKeys.lists(wsId),
  queryFn: () => api.skills.list(wsId),
  staleTime: 5 * 60 * 1000,
});
```

**Hard Rules**:
- **任何服务端数据必须进 TanStack Query Cache**，禁止复制到 Zustand
- **Workspace-scoped queries 必须 key on `wsId`**
- **WebSocket 事件仅用于 invalidateQueries**，绝不直接写入 store
- **Optimistic Updates 默认启用**

### 3. 参考关联

| Multica 参考文件 | GAAS 应用位置 | 说明 |
|------------------|---------------|------|
| `packages/views/skills/components/skills-page.tsx` | `features/console/skills/components/skills-editor.tsx` | 文件浏览器式编辑器 |
| `packages/core/issues/queries.ts` | `features/console/skills/queries/skillKeys.ts` | Query Keys 工厂 |
| `packages/core/platform/core-provider.tsx` | `features/console/providers/console-provider.tsx` | 平台桥接 |

**最后更新**: 2026-04-13

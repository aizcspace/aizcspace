# Video Workbench - 视频工作台模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: ✅ 已完成

## 模块概述

Video Workbench 是 GAAS Platform 的视频处理工作台模块，提供完整的视频项目管理、AI生成、素材管理和渲染功能。

### 核心功能

- 🎬 **视频项目管理** - 创建、编辑、删除视频项目
- 🤖 **AI视频生成** - 文生视频、图生视频、风格迁移
- 📁 **素材库管理** - 上传、管理、搜索素材资源
- 🎞️ **渲染队列** - 分布式渲染任务管理
- 🎬 **场景编辑器** - 场景管理和资产关联

## 目录结构

```
video/
├── VideoWorkbenchPage.tsx      # 视频工作台主页面
├── VideoPage.tsx               # 视频列表页
├── VideoDetail.tsx             # 视频详情页
├── VideoUpload.tsx             # 视频上传页
├── components/
│   ├── ProjectCard.tsx         # 项目卡片组件
│   ├── AssetLibrary.tsx        # 素材库组件
│   ├── AIGenerationPanel.tsx   # AI生成面板
│   ├── RenderQueue.tsx         # 渲染队列组件
│   └── SceneEditor.tsx         # 场景编辑器
├── hooks/
│   ├── useVideoProjects.ts     # 项目管理Hook
│   ├── useAIGeneration.ts      # AI生成Hook
│   ├── useAssets.ts            # 素材管理Hook
│   ├── useScenes.ts            # 场景管理Hook
│   └── useRenderTasks.ts       # 渲染任务Hook
├── services/
│   └── videoApi.ts             # API服务
├── types/
│   └── index.ts                # 类型定义
└── index.ts                    # 模块导出
```

## 技术栈

- **React 19** - UI框架
- **TypeScript 5.8** - 类型系统
- **TanStack Query** - 服务端状态管理
- **Zustand** - 客户端状态管理
- **Tailwind CSS** - 样式系统
- **shadcn/ui** - UI组件库
- **Framer Motion** - 动画效果

## 页面路由

| 路由 | 组件 | 描述 |
|------|------|------|
| `/video/workbench` | `VideoWorkbenchPage` | 视频工作台主页面 |
| `/video` | `VideoPage` | 视频项目列表 |
| `/video/:id` | `VideoDetail` | 视频项目详情 |
| `/video/upload` | `VideoUpload` | 上传视频文件 |

## 组件说明

### ProjectCard
视频项目卡片组件，展示项目信息和操作按钮。

```tsx
<ProjectCard
  project={project}
  onEdit={(p) => handleEdit(p)}
  onDelete={(p) => handleDelete(p)}
  onDuplicate={(p) => handleDuplicate(p)}
  onStartRender={(p) => handleStartRender(p)}
  onCancelRender={(p) => handleCancelRender(p)}
  isLoading={false}
/>
```

### AssetLibrary
素材库组件，支持按类型筛选、搜索、上传等功能。

```tsx
<AssetLibrary
  assets={assets}
  selectedAssets={selectedIds}
  onSelect={(asset) => handleSelect(asset)}
  onUpload={(files) => handleUpload(files)}
  onSearch={(query) => handleSearch(query)}
  allowMultiSelect={true}
/>
```

### AIGenerationPanel
AI视频生成面板，支持文生视频、图生视频、风格迁移。

```tsx
<AIGenerationPanel
  onGenerationStart={(id) => console.log('Started:', id)}
  onGenerationComplete={(gen) => console.log('Completed:', gen)}
/>
```

### RenderQueue
渲染队列组件，展示渲染任务状态和统计信息。

```tsx
<RenderQueue
  tasks={tasks}
  stats={stats}
  onCancelTask={(id) => handleCancel(id)}
/>
```

### SceneEditor
场景编辑器组件，用于管理和编辑视频场景。

```tsx
<SceneEditor
  scenes={scenes}
  assets={assets}
  projectDuration={60}
  onScenesChange={(scenes) => handleScenesChange(scenes)}
  selectedSceneId={selectedId}
/>
```

## Hooks说明

### useVideoProjects
项目管理Hook，提供项目CRUD和渲染控制。

```tsx
const { projects, isLoading } = useVideoProjects({ filters, page, pageSize });
const { mutate: createProject } = useCreateVideoProject();
const { mutate: deleteProject } = useDeleteVideoProject();
```

### useAIGeneration
AI生成Hook，管理文生视频、图生视频、风格迁移。

```tsx
const { mutate: textToVideo } = useTextToVideo();
const { mutate: imageToVideo } = useImageToVideo();
const { mutate: styleTransfer } = useStyleTransfer();
const { state, updateField, estimateCost } = useAIGenerationForm();
```

### useAssets
素材管理Hook，提供素材上传、删除、更新功能。

```tsx
const { assets } = useAssets({ filters });
const { mutate: uploadAsset } = useUploadAsset();
const { mutate: deleteAsset } = useDeleteAsset();
```

### useScenes
场景管理Hook，提供场景CRUD和排序功能。

```tsx
const { data: scenes } = useScenes(projectId);
const { mutate: createScene } = useCreateScene();
const { mutate: updateScene } = useUpdateScene();
```

### useRenderTasks
渲染任务Hook，提供任务查询和取消功能。

```tsx
const { tasks, stats } = useRenderTasks();
const { mutate: cancelTask } = useCancelRenderTask();
const { progress, status } = useRenderProgress(taskId);
```

## API端点

### 项目管理
- `GET /api/v1/video/projects` - 获取项目列表
- `POST /api/v1/video/projects` - 创建项目
- `GET /api/v1/video/projects/:id` - 获取项目详情
- `PUT /api/v1/video/projects/:id` - 更新项目
- `DELETE /api/v1/video/projects/:id` - 删除项目
- `POST /api/v1/video/projects/:id/duplicate` - 复制项目
- `POST /api/v1/video/projects/:id/render` - 开始渲染
- `POST /api/v1/video/projects/:id/cancel` - 取消渲染

### 素材管理
- `GET /api/v1/video/assets` - 获取素材列表
- `POST /api/v1/video/assets` - 上传素材
- `GET /api/v1/video/assets/:id` - 获取素材详情
- `PUT /api/v1/video/assets/:id` - 更新素材
- `DELETE /api/v1/video/assets/:id` - 删除素材

### AI生成
- `POST /api/v1/video/ai/text-to-video` - 文生视频
- `POST /api/v1/video/ai/image-to-video` - 图生视频
- `POST /api/v1/video/ai/style-transfer` - 风格迁移
- `POST /api/v1/video/ai/estimate-cost` - 估算成本

### 渲染任务
- `GET /api/v1/video/tasks` - 获取任务列表
- `POST /api/v1/video/tasks/:id/cancel` - 取消任务
- `GET /api/v1/video/tasks/queue/stats` - 队列统计

### 场景管理
- `GET /api/v1/video/scenes/project/:id` - 获取场景列表
- `POST /api/v1/video/scenes` - 创建场景
- `PUT /api/v1/video/scenes/:id` - 更新场景
- `DELETE /api/v1/video/scenes/:id` - 删除场景

## 类型定义

### 项目类型
```typescript
interface VideoProject {
  id: string;
  name: string;
  description?: string;
  status: 'draft' | 'queued' | 'rendering' | 'completed' | 'failed' | 'cancelled';
  type: 'text_to_video' | 'image_to_video' | 'video_to_video' | 'style_transfer';
  config?: VideoProjectConfig;
  outputUrl?: string;
  duration?: number;
  resolution?: string;
  createdAt: string;
  updatedAt: string;
}
```

### AI生成类型
```typescript
interface AIGenerationRequest {
  id: string;
  type: 'text_to_video' | 'image_to_video' | 'style_transfer';
  prompt?: string;
  params: AIGenerationParams;
  status: 'pending' | 'processing' | 'completed' | 'failed';
  resultUrl?: string;
  cost?: number;
}
```

## 使用示例

### 创建项目并生成视频
```tsx
import { useCreateVideoProject, useTextToVideo } from '@/features/video';

function CreateVideoExample() {
  const createProject = useCreateVideoProject();
  const textToVideo = useTextToVideo();

  const handleCreate = async () => {
    // 1. 创建项目
    const project = await createProject.mutateAsync({
      name: '我的AI视频',
      type: 'text_to_video',
      description: '使用AI生成的视频',
    });

    // 2. 生成视频
    const generation = await textToVideo.mutateAsync({
      prompt: '一座未来城市在夜晚的景象...',
      duration: 10,
      resolution: '1080p',
    });

    console.log('Project:', project.id);
    console.log('Generation:', generation.id);
  };

  return <Button onClick={handleCreate}>创建视频</Button>;
}
```

### 管理素材库
```tsx
import { AssetLibrary, useAssets } from '@/features/video';

function AssetManager() {
  const { assets, isLoading } = useAssets({ pageSize: 20 });

  return (
    <AssetLibrary
      assets={assets}
      isLoading={isLoading}
      onUpload={(files) => console.log('Upload:', files)}
    />
  );
}
```

## 性能优化

1. **数据缓存** - 使用TanStack Query自动缓存API响应
2. **分页加载** - 项目列表和素材库支持分页
3. **懒加载** - 组件按需加载，减少初始加载时间
4. **图片优化** - 使用缩略图和懒加载

## 错误处理

所有API调用都包含错误处理：

```tsx
const { mutate, error, isError } = useCreateVideoProject();

if (isError) {
  return <Alert variant="destructive">{error.message}</Alert>;
}
```

## 未来增强

- [ ] WebSocket实时进度推送
- [ ] 视频预览播放器
- [ ] 批量操作功能
- [ ] 模板市场
- [ ] 协作编辑

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Team
**版本**: v1.0.0

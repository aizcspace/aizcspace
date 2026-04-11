# Video Workbench - 视频工作台

> 版本: v1.0 | 更新: 2026-03-31 | 状态: ✅ 已完成

## 模块概述

视频工作台是 GAAS 平台的 AI 驱动的视频创作和编辑模块，提供：
- 🎬 视频项目管理
- 🤖 AI 视频生成（文生视频、图生视频）
- ✂️ 视频编辑与剪辑
- 🎨 风格迁移与特效
- 📤 渲染队列与发布
- 📚 素材库管理

## 目录结构

```
video/
├── CLAUDE.md                   # 模块文档
├── DEVELOPMENT.md              # 开发文档
├── VideoWorkbenchPage.tsx      # 主工作台页面
├── VideoPage.tsx               # 页面入口
├── routes.tsx                  # 路由配置
├── index.tsx                   # 模块导出
├── services/
│   └── videoApi.ts             # API 服务
├── pages/
│   ├── VideoProjectList.tsx    # 项目列表
│   ├── VideoProjectDetail.tsx  # 项目详情
│   ├── VideoProjectCreate.tsx  # 创建项目
│   ├── TextToVideo.tsx         # 文生视频
│   ├── ImageToVideo.tsx        # 图生视频
│   ├── VideoStyleTransfer.tsx  # 风格迁移
│   ├── AssetLibrary.tsx        # 素材库
│   └── RenderQueue.tsx         # 渲染队列
├── components/                 # 组件目录
├── hooks/                      # 自定义 Hooks
├── store/                      # 状态管理
├── types/                      # TypeScript 类型
└── utils/                      # 工具函数
```

## 功能模块

### 1. 视频项目管理

**页面**:
- `VideoProjectList` - 项目列表展示
- `VideoProjectDetail` - 项目详情与编辑
- `VideoProjectCreate` - 创建新项目

**功能**:
- 项目 CRUD 操作
- 项目状态管理（编辑中、渲染中、已完成、已发布）
- 项目统计（播放量、点赞数、观看时长）

### 2. AI 视频生成

**页面**:
- `TextToVideo` - 文生视频
- `ImageToVideo` - 图生视频
- `VideoStyleTransfer` - 视频风格迁移

**功能**:
- 文本描述生成视频
- 图片转换为视频
- 艺术风格迁移
- 提示词优化

### 3. 视频编辑

**功能**:
- 视频剪辑（剪切、合并、分割）
- 添加特效
- 生成缩略图
- 添加水印
- 转码处理

### 4. 素材库

**页面**:
- `AssetLibrary` - 素材管理

**功能**:
- 上传/下载素材
- 素材分类管理
- 搜索与筛选
- 预览功能

### 5. 渲染队列

**页面**:
- `RenderQueue` - 渲染任务管理

**功能**:
- 渲染任务列表
- 进度监控
- 优先级管理
- 批量操作

## API 服务

所有 API 服务定义在 `services/videoApi.ts`:

### 项目 API
- `videoProjectApi.list()` - 获取项目列表
- `videoProjectApi.get(id)` - 获取项目详情
- `videoProjectApi.create(data)` - 创建项目
- `videoProjectApi.update(id, data)` - 更新项目
- `videoProjectApi.delete(id)` - 删除项目
- `videoProjectApi.getStats(id)` - 获取项目统计

### 上传 API
- `videoUploadApi.initUpload(file, metadata)` - 初始化上传
- `videoUploadApi.uploadChunk(uploadId, chunkIndex, chunk, onProgress)` - 上传分片
- `videoUploadApi.completeUpload(uploadId)` - 完成上传
- `videoUploadApi.cancelUpload(uploadId)` - 取消上传
- `videoUploadApi.getUploadTasks()` - 获取上传任务
- `videoUploadApi.resumeUpload(uploadId)` - 恢复上传

### 处理 API
- `videoProcessApi.createTranscode(videoId, config)` - 创建转码任务
- `videoProcessApi.getTranscodeStatus(jobId)` - 获取转码状态
- `videoProcessApi.generateThumbnail(videoId, timestamp, size)` - 生成缩略图
- `videoProcessApi.addWatermark(videoId, config)` - 添加水印

### AI 视频 API
- `aiVideoApi.textToVideo(request)` - 文生视频
- `aiVideoApi.imageToVideo(request)` - 图生视频
- `aiVideoApi.styleTransfer(videoId, style, strength)` - 风格迁移
- `aiVideoApi.getJobStatus(jobId)` - 获取任务状态
- `aiVideoApi.optimizePrompt(prompt)` - 优化提示词

### 编辑 API
- `videoEditApi.getProject(id)` - 获取编辑项目
- `videoEditApi.saveProject(project)` - 保存项目
- `videoEditApi.exportVideo(projectId, config)` - 导出视频
- `videoEditApi.trimVideo(videoId, startTime, endTime)` - 剪辑视频
- `videoEditApi.mergeVideos(videoIds)` - 合并视频
- `videoEditApi.splitVideo(videoId, splitPoints)` - 分割视频
- `videoEditApi.addEffect(videoId, effect)` - 添加特效

### 分析 API
- `videoAnalysisApi.analyze(videoId, options)` - 视频分析
- `videoAnalysisApi.generateTags(videoId)` - 生成标签
- `videoAnalysisApi.extractKeyframes(videoId, count)` - 提取关键帧

### 发布 API
- `videoPublishApi.publish(videoId, config)` - 发布视频
- `videoPublishApi.getStatus(publishId)` - 获取发布状态
- `videoPublishApi.getShareUrl(videoId)` - 获取分享链接

### Agent API
- `videoAgentApi.list()` - 获取 AI Agent 列表
- `videoAgentApi.sendMessage(agentId, message, projectId)` - 发送消息
- `videoAgentApi.generateScript(prompt, duration)` - 生成脚本

### 工作流 API
- `videoWorkflowApi.list()` - 获取工作流列表
- `videoWorkflowApi.create(name, description)` - 创建工作流
- `videoWorkflowApi.run(id, params)` - 运行工作流

### 知识库 API
- `videoKnowledgeApi.upload(file)` - 上传文件
- `videoKnowledgeApi.list()` - 获取文件列表
- `videoKnowledgeApi.search(query)` - 搜索知识库

## 路由配置

```typescript
// routes.tsx
export const videoRoutes: RouteObject[] = [
  {
    path: 'video',
    element: <VideoWorkbenchPage />,
    children: [
      { path: 'projects', element: <VideoProjectList /> },
      { path: 'projects/new', element: <VideoProjectCreate /> },
      { path: 'projects/:id', element: <VideoProjectDetail /> },
      { path: 'ai/text-to-video', element: <TextToVideo /> },
      { path: 'ai/image-to-video', element: <ImageToVideo /> },
      { path: 'ai/style-transfer', element: <VideoStyleTransfer /> },
      { path: 'assets', element: <AssetLibrary /> },
      { path: 'render-queue', element: <RenderQueue /> },
    ],
  },
];
```

## 主页面结构

```
VideoWorkbenchPage
├── 左侧边栏
│   ├── AI Agents 列表
│   ├── 工作流列表
│   └── 知识库文件
├── 中间区域
│   ├── 聊天界面
│   ├── 代码编辑器
│   └── 浏览器预览
└── 右侧边栏
    ├── 团队成员
    ├── 资源列表
    └── 数据统计
```

## 依赖组件

### shadcn/ui 组件
- Button, Input, Avatar, Badge
- Card, Dialog, DropdownMenu
- Switch, Tabs

### 第三方库
- `framer-motion` - 动画效果
- `lucide-react` - 图标库
- `@tanstack/react-query` - 数据获取

## 开发规范

### 组件结构
```typescript
// 使用函数式组件 + TypeScript
interface ComponentProps {
  // Props 定义
}

export function ComponentName({ prop1, prop2 }: ComponentProps) {
  // 组件实现
}
```

### 状态管理
- 使用 Zustand 管理全局状态
- 使用 React Query 管理服务端状态
- 使用 useState 管理局部 UI 状态

### 性能优化
- 使用 React.memo 优化列表渲染
- 使用 useMemo 缓存计算结果
- 视频使用懒加载

**最后更新**: 2026-03-31

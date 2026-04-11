# Dev Workbench - 开发工作台

## 概述

GAAS Platform 增强型开发工作台，提供完整的云端 IDE 体验，集成代码编辑、终端、Git、CI/CD、容器管理和 AI 代码助手。

## 功能特性

### 1. 代码编辑器 (Code Editor)
- **Monaco Editor**: VS Code 同款编辑器核心
- **多语言支持**: TypeScript, JavaScript, Python, Go, Rust 等
- **智能功能**:
  - 语法高亮
  - 代码折叠
  - 自动补全
  - 错误提示
  - 主题切换 (深色/浅色)
- **文件管理**:
  - 树形文件浏览器
  - 标签页管理
  - 文件搜索
  - 修改状态指示

### 2. 终端集成 (Terminal)
- **WebSocket 终端**: 实时命令执行
- **多会话支持**: 可同时打开多个终端
- **命令历史**: 自动保存命令历史
- **xterm.js**: 高性能终端渲染

### 3. Git 集成
- **分支管理**: 查看、切换、创建分支
- **提交历史**: 可视化提交记录
- **代码对比**: Diff 查看器
- **暂存区**: Stage/Unstage 文件
- **快捷操作**: Commit, Push, Pull

### 4. CI/CD 集成
- **流水线管理**: 查看、运行、取消流水线
- **构建状态**: 实时监控构建进度
- **部署管理**: 多环境部署 (Dev/Staging/Prod)
- **日志查看**: 实时构建日志

### 5. 容器管理
- **Docker 集成**: 容器生命周期管理
- **K8s 集群**: Kubernetes 集群监控
- **Pod 管理**: 查看 Pod 状态和日志
- **资源监控**: CPU/内存使用率

### 6. AI 代码助手
- **代码补全**: AI 驱动的智能补全
- **代码审查**: 自动检测问题和建议
- **Bug 修复**: 智能 Bug 定位和修复建议
- **文档生成**: 自动生成代码文档
- **聊天交互**: 自然语言代码查询

### 7. 项目管理
- **项目模板**: React, Vue, Python, Go 等模板
- **依赖管理**: 查看和管理项目依赖
- **环境变量**: 安全的环境变量管理
- **最近项目**: 快速访问最近打开的项目

## 技术栈

```
React 19 + TypeScript
├── Monaco Editor - 代码编辑
├── xterm.js - 终端
├── Zustand - 状态管理
├── Tailwind CSS - 样式
├── shadcn/ui - UI 组件
└── Lucide Icons - 图标
```

## 目录结构

```
dev-workbench/
├── DevWorkbenchPage.tsx    # 主页面
├── types.ts                # TypeScript 类型定义
├── stores/
│   └── devWorkbenchStore.ts # Zustand 状态管理
├── components/
│   ├── editor/
│   │   ├── CodeEditor.tsx  # Monaco 编辑器
│   │   ├── FileExplorer.tsx # 文件浏览器
│   │   ├── TabBar.tsx      # 标签页栏
│   │   └── editor.css      # 编辑器样式
│   ├── terminal/
│   │   ├── XTermTerminal.tsx # xterm.js 终端
│   │   └── TerminalPanel.tsx # 终端面板
│   ├── git/
│   │   └── GitPanel.tsx    # Git 面板
│   ├── cicd/
│   │   └── CICDPanel.tsx   # CI/CD 面板
│   ├── container/
│   │   └── ContainerPanel.tsx # 容器面板
│   ├── ai/
│   │   └── AICodeAssistant.tsx # AI 助手
│   └── project/
│       └── ProjectPanel.tsx # 项目面板
└── __tests__/
    └── DevWorkbench.test.tsx # 单元测试
```

## 使用方法

### 启动开发服务器

```bash
cd frontend
npm install  # 安装依赖
npm run dev  # 启动开发服务器
```

### 访问工作台

打开浏览器访问: `http://localhost:3003/console/dev-workbench`

### 基本操作

1. **打开文件**: 点击左侧文件浏览器中的文件
2. **新建终端**: 点击底部 Terminal 按钮或使用快捷键
3. **Git 操作**: 点击 Git 面板进行 commit/push/pull
4. **运行流水线**: 在 CI/CD 面板点击 Run
5. **AI 助手**: 点击右侧 AI Assistant 面板

## 快捷键

| 快捷键 | 功能 |
|--------|------|
| `Ctrl/Cmd + S` | 保存文件 |
| `Ctrl/Cmd + P` | 快速打开文件 |
| `Ctrl/Cmd + `` | 切换终端 |
| `Ctrl/Cmd + B` | 切换侧边栏 |

## API 接口

### 文件操作
- `GET /api/projects/:id/files` - 获取项目文件列表
- `GET /api/files/:path` - 读取文件内容
- `PUT /api/files/:path` - 保存文件

### 终端操作
- `WebSocket /ws/terminal/:id` - 终端 WebSocket 连接

### Git 操作
- `GET /api/projects/:id/git/status` - 获取 Git 状态
- `POST /api/projects/:id/git/commit` - 提交代码
- `POST /api/projects/:id/git/push` - 推送代码

### CI/CD 操作
- `GET /api/projects/:id/pipelines` - 获取流水线列表
- `POST /api/pipelines/:id/run` - 运行流水线
- `GET /api/pipelines/:id/logs` - 获取构建日志

## 开发计划

- [x] 基础架构搭建
- [x] Monaco Editor 集成
- [x] 文件浏览器
- [x] 终端集成
- [x] Git 面板
- [x] CI/CD 面板
- [x] 容器面板
- [x] AI 助手面板
- [x] 项目面板
- [ ] WebSocket 后端实现
- [ ] AI 服务集成
- [ ] 实时协作功能
- [ ] 性能优化

## 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

## 许可证

MIT License

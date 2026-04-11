# GAAS Platform Frontend

GAAS Platform 的前端应用，基于 React 19 + Vite 7 + TypeScript 5.8 开发。

## 项目结构

```
frontend/
├── src/
│   ├── features/          # 功能模块 (Feature-based)
│   │   └── console/       # 控制台功能
│   │       ├── ConsoleLayout.tsx    # 主布局框架
│   │       ├── dashboard/           # 仪表板
│   │       │   └── DashboardPage.tsx
│   │       └── index.ts
│   ├── pages/             # 页面组件
│   ├── components/        # 通用组件
│   ├── hooks/             # 自定义 Hooks
│   ├── stores/            # 状态管理
│   ├── services/          # API 服务
│   ├── styles/            # 样式文件
│   │   └── globals.css
│   ├── main.tsx           # 应用入口
│   └── ...
├── index.html
├── package.json
├── vite.config.ts
├── tsconfig.json
├── tailwind.config.js
└── README.md
```

## 已迁移功能

### 核心框架
- ✅ ConsoleLayout - 主布局框架（侧边栏导航、顶部栏、响应式设计）
- ✅ DashboardPage - 仪表板页面（KPI 卡片、运行趋势、最近项目、活动）
- ✅ 路由配置 - React Router 7 配置

### 导航结构
控制台包含以下导航分类：

1. **概览** - 仪表板
2. **市场** - AI模型市场、API市场、MCP市场、SKILL市场、人才市场
3. **工作台** - 开发工作台、量化工作台、视频工作台、金融工作台
4. **工具** - 工作流、知识与数据、外部集成、部署
5. **区块链** - 代币市场、钱包、代币经济、跨链桥
6. **社区** - 社区论坛、组织
7. **设置** - 费用/账单、个人设置、系统设置

## 技术栈

- **框架**: React 19.1.1
- **构建工具**: Vite 7.1.2
- **语言**: TypeScript 5.8.3
- **路由**: React Router 7.9.1
- **状态管理**: Zustand 5.0
- **数据请求**: TanStack Query 5.74
- **样式**: Tailwind CSS 3.4.17
- **图标**: Lucide React

## 开发环境启动

```bash
# 安装依赖
npm install

# 启动开发服务器（端口 3003）
npm run dev

# 构建生产版本
npm run build

# 预览生产构建
npm run preview

# 类型检查
npm run typecheck

# 代码检查
npm run lint

# 代码格式化
npm run format
```

## 环境变量

创建 `.env` 文件：

```bash
VITE_GATEWAY_URL=http://localhost:8051
```

## 下一步计划

根据迁移分析，接下来需要迁移的功能：

1. **高优先级**
   - API 市场
   - 项目管理（含创建向导）
   - 论坛系统

2. **中优先级**
   - 量化工作台
   - 视频工作台
   - 社区功能

3. **低优先级**
   - 跨链桥
   - API Keys 管理

## 参考文档

- [前端迁移分析](../FRONTEND_MIGRATION_ANALYSIS.md)
- [项目系统设计](../PROJECT_SYSTEM_DESIGN.md)
- [主架构文档](../../.claude/CLAUDE.md)

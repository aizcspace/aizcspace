# GAAS Platform 工作流配置指南

## 概述

本配置为 GAAS Platform 项目添加了以下核心工作流：

1. **容器镜像构建和推送工作流** - 本地Go静态构建 → Docker打包 → 推送到 registry.aizcspace.com/gaas → 更新K8S镜像
2. **MCP浏览器自动化测试** - 自动登录后台 → 检查33个控制台页面 → 功能完整性验证 → 生成测试报告
3. **管理员后台测试** - 使用admin账号登录 → 开发模式检查前端 → 修复和设计管理后台 ⭐ 新增

---

## 快速开始

### 1. 镜像构建和推送

```bash
# 方式1: 使用 Agent
@gaas-devops 构建并推送镜像到 registry.aizcspace.com/gaas

# 方式2: 使用技能
/skill docker-build-push

# 方式3: 直接执行脚本
./scripts/build-and-push.sh gaas-backend v1.0.0
```

### 2. 浏览器自动化测试

```bash
# 方式1: 使用 Agent
@gaas-testing 测试所有控制台页面功能

# 方式2: 使用技能
/skill mcp-browser-testing

# 方式3: 直接运行测试脚本
cd mcp-server/gaas-testing && npm install && node index.js
```

---

## 详细配置

### 一、镜像构建和推送工作流

#### 文件结构
```
.claude/
├── agents/
│   └── gaas-devops.md              # DevOps Agent 定义
├── skills/
│   └── devops/
│       └── docker-build-push.md    # 镜像构建技能
└── WORKFLOW_SETUP.md               # 本文件

scripts/
└── build-and-push.sh               # 一键构建脚本
```

#### 配置参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `REGISTRY` | `registry.aizcspace.com` | 镜像仓库地址 |
| `REPO` | `gaas` | 仓库名称 |
| `IMAGE_NAME` | `gaas-backend` | 镜像名称 |
| `VERSION` | git describe | 版本标签 |
| `NAMESPACE` | `gaas` | K8S命名空间 |
| `DEPLOYMENT` | `gaas-backend` | K8S Deployment名称 |

#### 使用示例

```bash
# 完整流程
./scripts/build-and-push.sh

# 指定镜像名称和版本
./scripts/build-and-push.sh my-app v1.2.3

# 只构建不推送
./scripts/build.sh

# 只推送
./scripts/push-image.sh

# 只更新K8S
./scripts/update-k8s.sh
```

#### 环境变量
```bash
export REGISTRY=registry.aizcspace.com
export REPO=gaas
export NAMESPACE=gaas
export DEPLOYMENT=gaas-backend
```

---

### 二、MCP浏览器自动化测试

#### 文件结构
```
.claude/
├── agents/
│   └── gaas-testing.md             # 测试 Agent 定义
├── skills/
│   └── testing/
│       └── mcp-browser-testing.md  # 浏览器测试技能
└── WORKFLOW_SETUP.md               # 本文件

mcp-server/
└── gaas-testing/
    ├── index.js                    # MCP服务器主文件
    └── package.json                # 依赖配置
```

#### MCP 服务器配置

在 Claude Desktop 或 Claude Code 中配置 MCP：

**macOS:**
```bash
# 编辑配置文件
vim ~/Library/Application\ Support/Claude/claude_desktop_config.json
```

**Claude Code:**
```bash
# 编辑项目配置
vim .claude/settings.json
```

**配置内容:**
```json
{
  "mcpServers": {
    "gaas-testing": {
      "command": "node",
      "args": ["mcp-server/gaas-testing/index.js"],
      "env": {
        "GAAS_BASE_URL": "https://console.aizcspace.com",
        "TEST_USER_EMAIL": "huhuimike1985@gmail.com",
        "TEST_USER_PASSWORD": "49483041aA!a",
        "HEADLESS": "false"
      }
    }
  }
}
```

#### 安装依赖

```bash
cd mcp-server/gaas-testing
npm install
```

#### 测试覆盖范围

**市场类 (5个)**
- AI模型市场 (`/console/ai-model-market`)
- API市场 (`/console/api-market`)
- 技能市场 (`/console/skill-market`)
- 人才市场 (`/console/talent-market`)
- MCP市场 (`/console/mcp-market`)

**工作台类 (4个)**
- 开发工作台 (`/console/dev-workbench`)
- 视频工作台 (`/console/video-workbench`)
- 量化工作台 (`/console/quant-workbench`)
- AIZC工作空间 (`/console/aizc`)

**区块链类 (5个)**
- 多链钱包 (`/console/wallet`)
- 跨链桥接 (`/console/bridge`)
- 代币经济 (`/console/token-economy`)
- 投资管理 (`/console/investment`)
- 矿工中心 (`/console/miner`)

**系统管理类 (8个)**
- 计费系统 (`/console/billing`)
- 系统监控 (`/console/monitoring`)
- 组织管理 (`/console/organizations`)
- 组织设置 (`/console/organization`)
- 个人设置 (`/console/personal`)
- API密钥管理 (`/console/api-keys`)
- 用户API密钥 (`/console/user-api-keys`)
- 路由统计 (`/console/routing-stats`)

**协作与社区类 (3个)**
- 社区功能 (`/console/community`)
- 论坛 (`/console/forum`)
- 通知中心 (`/console/notifications`)

**核心功能 (5个)**
- 工作流管理 (`/console/workflows`)
- 知识库 (`/console/knowledge`)
- 第三方集成 (`/console/integrations`)
- 项目管理 (`/console/projects`)
- 工作空间 (`/console/workspace`)

#### 功能测试项

1. **工作流功能**
   - 创建工作流按钮存在
   - 节点拖拽正常
   - 保存/发布功能

2. **知识库功能**
   - 文件上传可用
   - 文档列表显示
   - 搜索功能正常

3. **钱包功能**
   - 连接钱包按钮
   - 余额显示
   - 交易记录

4. **矿工中心**
   - 算力统计
   - 收益显示
   - 设备管理

---

## Agent 使用指南

### @gaas-devops

**职责:** 容器化、CI/CD、K8S部署、镜像管理

**使用场景:**
```bash
# 构建镜像
@gaas-devops 帮我构建 gaas-backend 镜像

# 推送镜像
@gaas-devops 推送镜像到 registry.aizcspace.com/gaas

# 更新K8S
@gaas-devops 更新 K8S deployment 镜像

# 完整部署
@gaas-devops 执行完整部署流程

# 查看Pod状态
@gaas-devops 查看 gaas 命名空间的 Pod 状态

# 回滚
@gaas-devops 回滚到上一个版本
```

### @gaas-testing 管理员后台测试

**职责:** 管理员后台自动化测试、前端代码检查、界面设计验证

**使用场景:**
```bash
# 管理员后台完整测试
@gaas-testing 测试管理员后台所有页面

# 开发模式检查前端
@gaas-testing 使用开发模式检查 admin 后台前端代码

# 特定页面测试
@gaas-testing 测试用户管理页面
@gaas-testing 测试计费管理页面
@gaas-testing 测试矿工管理页面

# 响应式测试
@gaas-testing 测试管理员后台响应式布局

# 截图分析
@gaas-testing 截图当前管理页面用于设计参考
```

---

## 快捷命令

在 `.claude/settings.json` 中添加：

```json
{
  "shortcuts": {
    "/deploy": "@gaas-devops 构建并推送镜像到 registry.aizcspace.com/gaas",
    "/test-console": "@gaas-testing 测试所有控制台页面功能",
    "/test-admin": "@gaas-testing 测试管理员后台并检查前端代码",
    "/build-push": "./scripts/build-and-push.sh",
    "/k8s-status": "kubectl get pods -n gaas"
  }
}
```

---

## 三、管理员后台测试工作流

### 文件结构
```
.claude/
├── skills/
│   └── testing/
│       └── mcp-admin-testing.md    # 管理员后台测试技能
└── WORKFLOW_SETUP.md               # 本文件

mcp-server/
└── gaas-testing/
    ├── admin-index.js              # 管理员后台测试 MCP 服务器 ⭐ 新增
    └── package.json                # 依赖配置
```

### 配置参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `GAAS_BASE_URL` | `https://www.aizcspace.com` | 管理后台地址 |
| `ADMIN_EMAIL` | `admin@aizcspace.com` | 管理员账号 |
| `ADMIN_PASSWORD` | `49483041aA!a` | 管理员密码 |
| `HEADLESS` | `false` | 是否无头模式 |
| `DEVTOOLS` | `true` | 是否打开开发者工具 |

### MCP 服务器配置

```json
{
  "mcpServers": {
    "gaas-admin-testing": {
      "command": "node",
      "args": ["mcp-server/gaas-testing/admin-index.js"],
      "env": {
        "GAAS_BASE_URL": "https://www.aizcspace.com",
        "ADMIN_EMAIL": "admin@aizcspace.com",
        "ADMIN_PASSWORD": "49483041aA!a",
        "HEADLESS": "false",
        "DEVTOOLS": "true"
      }
    }
  }
}
```

### 测试覆盖范围

**管理后台页面 (23个)**

1. **管理后台首页** (`/admin`)
2. **管理仪表盘** (`/admin/dashboard`)
3. **用户管理** (`/admin/users`)
4. **用户列表** (`/admin/users/list`)
5. **角色权限** (`/admin/users/roles`)
6. **组织管理** (`/admin/organizations`)
7. **计费管理** (`/admin/billing`)
8. **交易记录** (`/admin/billing/transactions`)
9. **套餐管理** (`/admin/billing/plans`)
10. **市场管理** (`/admin/marketplace`)
11. **AI模型管理** (`/admin/marketplace/models`)
12. **技能管理** (`/admin/marketplace/skills`)
13. **API管理** (`/admin/marketplace/apis`)
14. **矿工管理** (`/admin/miner`)
15. **节点管理** (`/admin/miner/nodes`)
16. **收益管理** (`/admin/miner/rewards`)
17. **系统设置** (`/admin/system`)
18. **系统配置** (`/admin/system/config`)
19. **系统日志** (`/admin/system/logs`)
20. **监控告警** (`/admin/monitoring`)
21. **安全审计** (`/admin/security`)
22. **内容管理** (`/admin/content`)
23. **操作审计** (`/admin/audit`)

### 功能特性

1. **开发模式检查**
   - 自动打开 Chrome DevTools
   - 监听控制台错误
   - 监听网络请求错误
   - 分析 DOM 结构
   - 检查 CSS 样式

2. **页面分析**
   - 页面加载时间
   - 元素数量统计
   - 内容长度分析
   - 关键组件检查

3. **响应式测试**
   - Desktop (1920x1080)
   - Laptop (1366x768)
   - Tablet (768x1024)
   - Mobile (375x667)

4. **错误捕获**
   - JavaScript 控制台错误
   - 网络请求失败
   - 页面加载错误
   - 权限错误

### 使用示例

```bash
# 完整测试流程
@gaas-testing 测试管理员后台并检查前端代码

# 结果输出示例:
📄 测试管理页面: 管理后台首页 (/admin)
   ✅ 管理后台首页: passed (1250ms)
   
📄 测试管理页面: 用户管理 (/admin/users)
   ✅ 用户管理: passed (890ms)
   
📊 页面分析结果:
   标题: GAAS 管理后台
   内容长度: 15432 字符
   侧边栏: ✅
   头部: ✅
   主内容区: ✅
   按钮: 12 个
   链接: 45 个
   输入框: 8 个
   表格: 2 个

📱 测试响应式布局...
   测试 Desktop (1920x1080)
      ✅ 布局正常
   测试 Laptop (1366x768)
      ✅ 布局正常
   测试 Tablet (768x1024)
      ✅ 布局正常
   测试 Mobile (375x667)
      ⚠️  表格需要横向滚动

📈 测试结果摘要:
   总页面数: 23
   ✅ 通过: 22
   ❌ 失败: 1
   💥 错误: 0
   通过率: 95.65%
   控制台错误: 3 个
   网络错误: 0 个
```

### 开发模式使用

当 DEVTOOLS=true 时，浏览器会自动打开开发者工具，你可以：

1. **查看 Elements 面板**
   - 检查 DOM 结构
   - 查看 CSS 样式
   - 修改样式实时预览

2. **查看 Console 面板**
   - 查看 JavaScript 错误
   - 查看日志输出
   - 执行调试命令

3. **查看 Network 面板**
   - 检查 API 请求
   - 查看响应数据
   - 分析加载性能

4. **使用 Inspector**
   - 右键检查元素
   - 查看计算样式
   - 查看事件监听器

---

## 故障排查

### 镜像推送失败

```bash
# 检查登录状态
docker info | grep Registry

# 重新登录
docker login registry.aizcspace.com

# 检查镜像标签
docker images | grep gaas
```

### K8S 更新失败

```bash
# 检查kubectl配置
kubectl config current-context

# 查看Pod事件
kubectl describe pod <pod-name> -n gaas

# 查看Deployment状态
kubectl rollout status deployment/gaas-backend -n gaas

# 回滚
kubectl rollout undo deployment/gaas-backend -n gaas
```

### MCP 测试失败

```bash
# 检查MCP服务器
npx @modelcontextprotocol/server-puppeteer --help

# 安装依赖
cd mcp-server/gaas-testing && npm install

# 测试登录
curl -X POST https://console.aizcspace.com/api/auth/login

# 检查网络
ping console.aizcspace.com
```

### 管理员后台测试失败

```bash
# 检查管理员账号
curl -X POST https://www.aizcspace.com/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@aizcspace.com","password":"49483041aA!a"}'

# 检查Puppeteer安装
cd mcp-server/gaas-testing && npm list puppeteer

# 重新安装依赖
rm -rf node_modules && npm install

# 检查Chrome
cd node_modules/puppeteer && npm run install
```

---

## 更新日志

### v2.2.0 (2026-04-07)

- ⭐ 新增管理员后台测试工作流
- ⭐ 新增 `mcp-admin-testing` 技能
- ⭐ 新增管理员后台 MCP 服务器 (`admin-index.js`)
- ⭐ 支持开发模式检查前端代码
- ⭐ 支持 admin@aizcspace.com 账号登录测试
- ⭐ 支持响应式布局测试
- ⭐ 支持控制台错误捕获

### v2.1.0 (2026-04-07)

- ⭐ 新增 DevOps Agent (`@gaas-devops`)
- ⭐ 新增测试 Agent (`@gaas-testing`)
- ⭐ 新增容器镜像构建和推送工作流技能
- ⭐ 新增 MCP 浏览器自动化测试技能
- ⭐ 新增 GAAS 测试 MCP 服务器
- ⭐ 新增一键构建脚本 `scripts/build-and-push.sh`

---

## 相关文档

- [主配置](CLAUDE.md) - 项目主配置
- [DevOps Agent](agents/gaas-devops.md) - DevOps Agent 详细定义
- [测试 Agent](agents/gaas-testing.md) - 测试 Agent 详细定义
- [镜像构建技能](skills/devops/docker-build-push.md) - 镜像构建技能文档
- [浏览器测试技能](skills/testing/mcp-browser-testing.md) - 浏览器测试技能文档
- [管理员后台测试技能](skills/testing/mcp-admin-testing.md) - 管理员后台测试技能文档 ⭐ 新增

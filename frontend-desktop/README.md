# GAAS Miner Desktop

基于 Tauri 的 GAAS 平台桌面矿工客户端。

## 功能特性

- 🖥️ 跨平台支持（Windows、macOS、Linux）
- 💰 实时收益监控
- 🚀 一键模型部署
- 📊 系统资源监控
- 🌐 内置 AI API 代理服务
- 🔔 系统托盘集成
- ⚡ 开机自动启动

## 技术栈

### 前端
- React 19.1 + TypeScript 5.8
- Vite 7.1
- Tailwind CSS + shadcn/ui
- Zustand

### 后端
- Tauri 2.0
- Rust 1.75+
- Tokio + Axum
- SQLite

## 快速开始

### 安装依赖

```bash
# 安装前端依赖
npm install

# 安装 Rust（如果未安装）
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh
```

### 开发模式

```bash
npm run tauri dev
```

### 构建应用

```bash
npm run tauri build
```

构建产物位置：
- macOS: `src-tauri/target/release/bundle/dmg/`
- Windows: `src-tauri/target/release/bundle/msi/`
- Linux: `src-tauri/target/release/bundle/deb/`

## 项目结构

```
frontend-desktop/
├── src/                    # React 前端
│   ├── components/        # UI 组件
│   ├── services/          # API 服务
│   └── main.tsx          # 入口文件
├── src-tauri/             # Rust 后端
│   ├── src/
│   │   ├── commands/     # Tauri 命令
│   │   ├── modules/      # 功能模块
│   │   └── main.rs       # 应用入口
│   └── Cargo.toml        # Rust 依赖
└── package.json          # Node.js 依赖
```

## 开发指南

详见 [CLAUDE.md](./CLAUDE.md)

## 许可证

MIT

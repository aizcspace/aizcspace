# GaaS Platform Desktop - Claude Code 项目配置

## 项目概述

GaaS Platform 桌面端是基于 Tauri 2.0 + React 19 的跨平台桌面应用，提供原生桌面体验，支持 Windows、macOS 和 Linux 平台。

**核心特性**:
- 🖥️ 原生桌面体验 (Tauri 2.0)
- 🔗 复用 Web 前端代码 (React 组件)
- 💾 本地数据存储 (SQLite)
- 🔔 系统通知
- ⌨️ 全局快捷键
- 🔄 自动更新
- 📁 文件系统访问
- 🎯 系统托盘集成

## 技术栈

### 前端技术
- **框架**: React 19.1.1
- **构建工具**: Vite 7.1.2
- **语言**: TypeScript 5.8.3
- **状态管理**: Zustand 5.0
- **样式**: Tailwind CSS 3.4.17

### 桌面框架
- **Tauri**: 2.0
- **Rust**: 1.75+
- **WebView**: 系统原生 WebView

### 原生功能
- **文件系统**: Tauri FS API
- **系统托盘**: Tauri Tray API
- **通知**: Tauri Notification API
- **快捷键**: Tauri Global Shortcut API
- **自动更新**: Tauri Updater API

## 项目架构

### 目录结构
```
frontend-desktop/
├── .claude/                    # Claude Code 配置
│   └── CLAUDE.md              # 项目配置文档
├── src/                        # React 前端代码
│   ├── pages/                 # 页面组件 (复用 Web 前端)
│   ├── components/            # 组件 (复用 Web 前端)
│   ├── hooks/                 # Hooks
│   ├── stores/                # Zustand 状态
│   ├── services/              # 服务层
│   ├── types/                 # 类型定义
│   ├── lib/                   # 工具库
│   ├── config/                # 配置
│   ├── providers/             # Providers
│   ├── context/               # Context
│   ├── assets/                # 静态资源
│   ├── styles/                # 样式
│   ├── utils/                 # 工具函数
│   ├── App.tsx                # 根组件
│   └── main.tsx               # 入口文件
├── src-tauri/                  # Tauri Rust 代码
│   ├── src/                   # Rust 源码
│   │   ├── main.rs           # 主入口
│   │   ├── commands.rs       # Tauri 命令
│   │   ├── menu.rs           # 菜单配置
│   │   ├── tray.rs           # 系统托盘
│   │   ├── shortcuts.rs      # 快捷键
│   │   ├── storage.rs        # 本地存储
│   │   └── updater.rs        # 自动更新
│   ├── icons/                 # 应用图标
│   ├── Cargo.toml             # Rust 依赖
│   └── tauri.conf.json        # Tauri 配置
├── public/                     # 静态资源
├── package.json               # 依赖配置
├── tsconfig.json              # TypeScript 配置
├── vite.config.ts             # Vite 配置
├── tailwind.config.js         # Tailwind 配置
└── README.md                  # 项目说明
```

## Tauri 原生功能

### 1. 文件系统访问
```typescript
// services/filesystem.ts
import { readTextFile, writeTextFile, BaseDirectory } from '@tauri-apps/api/fs';

// 读取文件
export const readFile = async (path: string): Promise<string> => {
  return await readTextFile(path, { dir: BaseDirectory.App });
};

// 写入文件
export const writeFile = async (path: string, content: string): Promise<void> => {
  await writeTextFile(path, content, { dir: BaseDirectory.App });
};
```

### 2. 系统托盘
```rust
// src-tauri/src/tray.rs
use tauri::{CustomMenuItem, SystemTray, SystemTrayMenu, SystemTrayEvent};

pub fn create_tray() -> SystemTray {
    let quit = CustomMenuItem::new("quit".to_string(), "退出");
    let show = CustomMenuItem::new("show".to_string(), "显示");
    let tray_menu = SystemTrayMenu::new()
        .add_item(show)
        .add_item(quit);

    SystemTray::new().with_menu(tray_menu)
}

pub fn handle_tray_event(app: &tauri::AppHandle, event: SystemTrayEvent) {
    match event {
        SystemTrayEvent::LeftClick { .. } => {
            let window = app.get_window("main").unwrap();
            window.show().unwrap();
        }
        SystemTrayEvent::MenuItemClick { id, .. } => {
            match id.as_str() {
                "quit" => {
                    std::process::exit(0);
                }
                "show" => {
                    let window = app.get_window("main").unwrap();
                    window.show().unwrap();
                }
                _ => {}
            }
        }
        _ => {}
    }
}
```

### 3. 系统通知
```typescript
// services/notification.ts
import { sendNotification } from '@tauri-apps/api/notification';

export const showNotification = async (title: string, body: string) => {
  await sendNotification({
    title,
    body,
    icon: 'icons/icon.png',
  });
};
```

### 4. 全局快捷键
```rust
// src-tauri/src/shortcuts.rs
use tauri::GlobalShortcutManager;

pub fn register_shortcuts(app: &tauri::App) {
    let mut shortcuts = app.global_shortcut_manager();

    // Ctrl+Shift+D - 显示/隐藏窗口
    shortcuts
        .register("Ctrl+Shift+D", move || {
            let window = app.get_window("main").unwrap();
            if window.is_visible().unwrap() {
                window.hide().unwrap();
            } else {
                window.show().unwrap();
            }
        })
        .unwrap();
}
```

### 5. 自动更新
```rust
// src-tauri/src/updater.rs
use tauri::updater::UpdateResponse;

pub async fn check_for_updates(app: &tauri::AppHandle) -> Result<UpdateResponse, String> {
    let update_response = app.updater().check().await;

    match update_response {
        Ok(update) => {
            if update.is_update_available() {
                // 下载并安装更新
                update.download_and_install().await.unwrap();
            }
            Ok(update)
        }
        Err(e) => Err(e.to_string()),
    }
}
```

### 6. 本地数据存储
```rust
// src-tauri/src/storage.rs
use rusqlite::{Connection, Result};

pub struct Storage {
    conn: Connection,
}

impl Storage {
    pub fn new(db_path: &str) -> Result<Self> {
        let conn = Connection::open(db_path)?;
        Ok(Storage { conn })
    }

    pub fn save_data(&self, key: &str, value: &str) -> Result<()> {
        self.conn.execute(
            "INSERT OR REPLACE INTO storage (key, value) VALUES (?1, ?2)",
            [key, value],
        )?;
        Ok(())
    }

    pub fn get_data(&self, key: &str) -> Result<Option<String>> {
        let mut stmt = self.conn.prepare("SELECT value FROM storage WHERE key = ?1")?;
        let mut rows = stmt.query([key])?;

        if let Some(row) = rows.next()? {
            Ok(Some(row.get(0)?))
        } else {
            Ok(None)
        }
    }
}
```

## Tauri 命令

```rust
// src-tauri/src/commands.rs
use tauri::command;

#[command]
pub fn get_app_version() -> String {
    env!("CARGO_PKG_VERSION").to_string()
}

#[command]
pub async fn open_external_url(url: String) -> Result<(), String> {
    tauri::api::shell::open(&url, None).map_err(|e| e.to_string())
}

#[command]
pub fn minimize_window(window: tauri::Window) {
    window.minimize().unwrap();
}

#[command]
pub fn maximize_window(window: tauri::Window) {
    window.maximize().unwrap();
}

#[command]
pub fn close_window(window: tauri::Window) {
    window.close().unwrap();
}
```

## 前端集成

### 调用 Tauri 命令
```typescript
// hooks/useTauri.ts
import { invoke } from '@tauri-apps/api/tauri';

export const useTauri = () => {
  const getAppVersion = async (): Promise<string> => {
    return await invoke('get_app_version');
  };

  const openExternalUrl = async (url: string): Promise<void> => {
    await invoke('open_external_url', { url });
  };

  const minimizeWindow = async (): Promise<void> => {
    await invoke('minimize_window');
  };

  const maximizeWindow = async (): Promise<void> => {
    await invoke('maximize_window');
  };

  const closeWindow = async (): Promise<void> => {
    await invoke('close_window');
  };

  return {
    getAppVersion,
    openExternalUrl,
    minimizeWindow,
    maximizeWindow,
    closeWindow,
  };
};
```

## 代码复用策略

### 1. 共享组件
```typescript
// 从 Web 前端复用组件
import { Button } from '../../../frontend/src/components/ui/button';
import { Dialog } from '../../../frontend/src/components/ui/dialog';
import { Input } from '../../../frontend/src/components/ui/input';
```

### 2. 共享逻辑
```typescript
// 从 Web 前端复用 Hooks
import { useWallet } from '../../../frontend/src/hooks/useWallet';
import { useAuth } from '../../../frontend/src/hooks/useAuth';
```

### 3. 共享状态
```typescript
// 从 Web 前端复用 Stores
import { useWalletStore } from '../../../frontend/src/stores/walletStore';
import { useAuthStore } from '../../../frontend/src/stores/authStore';
```

## 开发工作流

### 1. 安装依赖
```bash
# 安装前端依赖
npm install

# 安装 Rust 依赖
cd src-tauri
cargo build
```

### 2. 启动开发服务器
```bash
npm run tauri dev
```

### 3. 构建应用
```bash
# 构建所有平台
npm run tauri build

# 构建特定平台
npm run tauri build -- --target x86_64-pc-windows-msvc  # Windows
npm run tauri build -- --target x86_64-apple-darwin     # macOS
npm run tauri build -- --target x86_64-unknown-linux-gnu # Linux
```

### 4. 代码检查
```bash
# 前端代码检查
npm run lint

# Rust 代码检查
cd src-tauri
cargo clippy
```

## 配置文件

### tauri.conf.json
```json
{
  "build": {
    "beforeDevCommand": "npm run dev",
    "beforeBuildCommand": "npm run build",
    "devPath": "http://localhost:5173",
    "distDir": "../dist"
  },
  "package": {
    "productName": "GaaS Platform",
    "version": "1.0.0"
  },
  "tauri": {
    "allowlist": {
      "all": false,
      "fs": {
        "all": true,
        "scope": ["$APP/*"]
      },
      "shell": {
        "open": true
      },
      "notification": {
        "all": true
      },
      "globalShortcut": {
        "all": true
      }
    },
    "bundle": {
      "active": true,
      "targets": "all",
      "identifier": "com.gaas.platform",
      "icon": [
        "icons/32x32.png",
        "icons/128x128.png",
        "icons/icon.icns",
        "icons/icon.ico"
      ]
    },
    "security": {
      "csp": null
    },
    "windows": [
      {
        "fullscreen": false,
        "resizable": true,
        "title": "GaaS Platform",
        "width": 1280,
        "height": 800,
        "minWidth": 800,
        "minHeight": 600
      }
    ],
    "systemTray": {
      "iconPath": "icons/icon.png",
      "iconAsTemplate": true
    },
    "updater": {
      "active": true,
      "endpoints": [
        "https://releases.gaas-platform.com/{{target}}/{{current_version}}"
      ],
      "dialog": true,
      "pubkey": "YOUR_PUBLIC_KEY_HERE"
    }
  }
}
```

## 打包和分发

### 1. 生成应用图标
```bash
# 使用 Tauri Icon 工具生成所有平台图标
npm run tauri icon path/to/icon.png
```

### 2. 代码签名
```bash
# macOS
export APPLE_CERTIFICATE=path/to/cert.p12
export APPLE_CERTIFICATE_PASSWORD=password

# Windows
export WINDOWS_CERTIFICATE=path/to/cert.pfx
export WINDOWS_CERTIFICATE_PASSWORD=password
```

### 3. 发布更新
```bash
# 构建并生成更新文件
npm run tauri build

# 上传到更新服务器
# dist/
#   ├── bundle/
#   │   ├── macos/
#   │   ├── windows/
#   │   └── linux/
#   └── latest.json
```

## 性能优化

### 1. 减小包体积
- 使用 Rust 优化编译选项
- 移除未使用的依赖
- 压缩静态资源

### 2. 启动速度优化
- 延迟加载非关键模块
- 使用 Tauri 的 `invoke` 异步调用
- 优化 WebView 初始化

### 3. 内存优化
- 及时释放不用的资源
- 使用 Rust 的内存管理优势
- 避免内存泄漏

## 故障排查

### 常见问题

#### 1. Tauri 构建失败
- 检查 Rust 版本 (需要 1.75+)
- 检查 Node.js 版本 (需要 18+)
- 清除缓存: `cargo clean && npm run clean`

#### 2. WebView 加载失败
- 检查 `devPath` 配置
- 检查防火墙设置
- 检查 CORS 配置

#### 3. 系统托盘不显示
- 检查图标路径
- 检查操作系统权限
- 检查 Tauri 配置

## 相关资源

### 官方文档
- [Tauri 文档](https://tauri.app)
- [Tauri API 文档](https://tauri.app/v1/api/js/)
- [Rust 文档](https://doc.rust-lang.org)

### 内部文档
- [GaaS Platform 主文档](../../.claude/CLAUDE.md)
- [Web 前端文档](../../frontend/.claude/CLAUDE.md)

---

## 三端架构集成

Desktop 是 GAAS Platform 三端架构（Web + Edge-Host + Desktop）的重要组成部分，提供本地优先的桌面体验。

### 架构定位

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         GAAS Platform 三端架构                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐                  │
│  │   Web 前端    │    │ Edge-Host    │    │   Desktop    │                  │
│  │  (云端部署)   │◄──►│  (ARM64)     │◄──►│  (本地桌面)   │                  │
│  │              │    │              │    │              │                  │
│  │ • 完整功能    │    │ • 边缘计算    │    │ • 本地优先    │                  │
│  │ • 多租户      │    │ • 低功耗      │    │ • 离线支持    │                  │
│  │ • 浏览器访问  │    │ • ARM 优化    │    │ • 原生集成    │                  │
│  └──────┬───────┘    └──────┬───────┘    └──────┬───────┘                  │
│         │                   │                   │                           │
│         └───────────────────┼───────────────────┘                           │
│                             │                                               │
│                    ┌────────┴────────┐                                      │
│                    │  Shared Core    │                                      │
│                    │  • API Client   │                                      │
│                    │  • Types        │                                      │
│                    │  • Components   │                                      │
│                    └────────┬────────┘                                      │
│                             │                                               │
│                    ┌────────┴────────┐                                      │
│                    │  AIZC Backend   │                                      │
│                    └─────────────────┘                                      │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 与 Web 前端共享代码

Desktop 前端与 Web 前端共享大部分代码:

**共享部分**:
- `features/aizc/components/` - AIZC 组件
- `features/aizc/hooks/` - Hooks
- `features/aizc/store/` - 状态管理
- `features/aizc/types/` - 类型定义

**Desktop 特有**:
- `src-tauri/src/commands.rs` - Rust 命令
- `src-tauri/src/main.rs` - 主入口
- `src/services/filesystem.ts` - 文件系统访问
- `src/services/notification.ts` - 系统通知

### 环境检测

```typescript
// 检测 Desktop 环境
const isDesktop = typeof window !== 'undefined' && (window as any).__TAURI__ !== undefined;

// API Client 适配
class ApiClient {
  private baseUrl: string;

  constructor() {
    if (isDesktop) {
      // Desktop: 连接本地后端服务
      this.baseUrl = 'http://localhost:8080/api/v1';
    } else {
      this.baseUrl = '/api/v1';
    }
  }
}
```

### 功能差异

| 功能 | Web | Edge-Host | Desktop |
|------|-----|-----------|---------|
| 完整 UI | ✅ | ⚠️ 精简 | ✅ |
| 任务监控 | ✅ | ✅ | ✅ |
| AI 对话 | ✅ | ⚠️ 基础 | ✅ |
| 知识库 | ✅ | ⚠️ 本地 | ✅ |
| 工作流 | ✅ | ❌ | ✅ |
| 技能管理 | ✅ | ⚠️ 查看 | ✅ |
| Agent 管理 | ✅ | ✅ | ✅ |
| 系统设置 | ✅ | ✅ | ✅ |
| 文件系统 | ❌ | ✅ | ✅ |
| 系统通知 | ❌ | ✅ | ✅ |
| 系统托盘 | ❌ | ✅ | ✅ |
| 全局快捷键 | ❌ | ✅ | ✅ |
| 自动更新 | ❌ | ✅ | ✅ |

---

**最后更新**: 2026-03-20
**维护者**: GaaS Platform Desktop Team
**项目版本**: v1.0.0-alpha
**技术栈版本**: Tauri 2.0 + React 19 + Rust 1.75

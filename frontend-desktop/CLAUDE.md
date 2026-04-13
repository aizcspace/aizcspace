# Frontend Desktop - Tauri 桌面应用

> 基于 Tauri + Rust + React 的跨平台桌面应用，用于本地矿工管理、系统托盘集成和模型部署

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Antigravity-Manager**: `../../references/Antigravity-Manager/`
  - 核心文件: `src-tauri/src/main.rs` - Tauri 应用入口
  - 核心文件: `src-tauri/src/proxy/server.rs` - AI API 代理服务器
  - 核心文件: `src-tauri/src/modules/miner.rs` - 矿工管理模块
  - 核心文件: `src-tauri/src/commands/` - Tauri 命令定义
  - 用途: 桌面矿工管理、代理服务、系统托盘

- **Tauri**: `../../references/tauri/`
  - 核心文件: `core/tauri/src/app.rs` - 应用核心
  - 核心文件: `core/tauri/src/window.rs` - 窗口管理
  - 核心文件: `core/tauri/src/tray.rs` - 系统托盘
  - 用途: 跨平台桌面应用框架

### 辅助参考
- **Axum**: `../../references/axum/`
  - 核心文件: `axum/src/routing/mod.rs` - HTTP 路由
  - 用途: 代理服务器 HTTP 框架

- **Tokio**: `../../references/tokio/`
  - 核心文件: `tokio/src/runtime/mod.rs` - 异步运行时
  - 用途: 异步 I/O 和并发

- **Sysinfo**: `../../references/sysinfo/`
  - 核心文件: `src/lib.rs` - 系统信息获取
  - 用途: CPU、内存、GPU 监控

### 架构对比

**Tauri 架构**:
```
Tauri:
├── Frontend (Web)
│   ├── React/Vue/Svelte (UI 框架)
│   ├── HTML/CSS/JS (Web 技术)
│   └── WebView (渲染引擎)
├── IPC Bridge (进程间通信)
│   ├── Commands (前端调用后端)
│   ├── Events (后端推送前端)
│   └── Invoke (异步调用)
└── Backend (Rust)
    ├── Commands (业务逻辑)
    ├── State Management (状态管理)
    ├── System APIs (系统调用)
    └── Native Modules (原生功能)
```

**Antigravity-Manager 架构**:
```
Antigravity-Manager:
├── Frontend
│   ├── React + TypeScript
│   ├── Context API (状态管理)
│   └── Custom CSS
├── Backend (Rust)
│   ├── Proxy Server (Axum)
│   │   ├── OpenAI API 兼容
│   │   ├── Claude API 兼容
│   │   └── Gemini API 兼容
│   ├── Miner Management
│   │   ├── Account Management
│   │   ├── Model Deployment
│   │   └── Earnings Tracking
│   ├── System Tray
│   │   ├── Quick Actions
│   │   └── Notifications
│   └── Database (SQLite)
│       ├── Miners
│       ├── Models
│       └── Settings
```

**GAAS Frontend Desktop 适配**:
```
GAAS Frontend Desktop:
├── Frontend - 参考 Tauri + 现代化
│   ├── React 19 + TypeScript 5.8
│   ├── Zustand (状态管理)
│   ├── Tailwind + shadcn/ui
│   └── React Router 7.9
├── Backend (Rust) - 参考 Antigravity-Manager + 扩展
│   ├── Proxy Server (Axum)
│   │   ├── OpenAI/Claude/Gemini 兼容
│   │   ├── 流式响应支持
│   │   └── 请求缓存
│   ├── Miner Management - 扩展
│   │   ├── K8S 集成（新增）
│   │   ├── 自动部署模型
│   │   ├── 声誉系统（新增）
│   │   └── 收益锁定/解锁
│   ├── System Integration
│   │   ├── System Tray
│   │   ├── Auto Start
│   │   ├── Notifications
│   │   └── Deep Links
│   └── Database (SQLite)
│       ├── Miners + K8S Config
│       ├── Models + Deployment Status
│       ├── Earnings + Lock Records
│       └── Settings + Preferences
```

### 代码示例

参考 `Antigravity-Manager/src-tauri/src/main.rs:1-100`:
```rust
// Tauri 应用入口（参考 Antigravity-Manager）
use tauri::{Manager, SystemTray, SystemTrayEvent};
use crate::modules::{miner::MinerManager, proxy::ProxyServer, tray};
use crate::commands;

fn main() {
    // 1. 初始化日志（参考 Antigravity-Manager Logger）
    tracing_subscriber::fmt()
        .with_env_filter("info")
        .init();

    // 2. 创建系统托盘（参考 Antigravity-Manager Tray）
    let tray = tray::create_tray();

    // 3. 构建 Tauri 应用（参考 Tauri Builder）
    tauri::Builder::default()
        // 注册系统托盘
        .system_tray(tray)
        .on_system_tray_event(tray::handle_tray_event)
        // 初始化状态管理
        .setup(|app| {
            // 初始化矿工管理器
            let miner_manager = MinerManager::new()?;
            app.manage(miner_manager);

            // 初始化代理服务器
            let proxy_server = ProxyServer::new(8080);
            app.manage(proxy_server);

            // 初始化数据库
            let db = init_database()?;
            app.manage(db);

            Ok(())
        })
        // 注册 Tauri 命令（参考 Antigravity-Manager Commands）
        .invoke_handler(tauri::generate_handler![
            // 矿工管理
            commands::miner::get_miner_info,
            commands::miner::register_miner,
            commands::miner::deploy_model,
            commands::miner::stop_model,
            // 收益管理
            commands::earnings::get_earnings,
            commands::earnings::get_earnings_history,
            commands::earnings::withdraw,
            // 系统信息
            commands::system::get_system_info,
            commands::system::get_gpu_info,
            // 代理服务
            commands::proxy::start_proxy,
            commands::proxy::stop_proxy,
            commands::proxy::get_proxy_status,
            // 自动启动
            commands::autostart::enable_autostart,
            commands::autostart::disable_autostart,
        ])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
```

参考 `Antigravity-Manager/src-tauri/src/proxy/server.rs:1-150`:
```rust
// AI API 代理服务器（参考 Antigravity-Manager Proxy）
use axum::{
    Router, routing::{post, get},
    extract::{State, Json},
    http::StatusCode,
};
use std::sync::Arc;
use tokio::net::TcpListener;

pub struct ProxyServer {
    addr: SocketAddr,
    state: Arc<ProxyState>,
}

struct ProxyState {
    api_keys: HashMap<String, String>,
    router: ModelRouter,
}

impl ProxyServer {
    pub fn new(port: u16) -> Self {
        let addr = SocketAddr::from(([127, 0, 0, 1], port));
        let state = Arc::new(ProxyState {
            api_keys: HashMap::new(),
            router: ModelRouter::new(),
        });

        Self { addr, state }
    }

    pub async fn start(self) -> Result<()> {
        // 1. 创建路由（参考 Axum Router）
        let app = Router::new()
            // OpenAI 兼容端点
            .route("/v1/chat/completions", post(handle_chat_completions))
            .route("/v1/models", get(handle_list_models))
            .route("/v1/embeddings", post(handle_embeddings))
            // 健康检查
            .route("/health", get(handle_health))
            // 共享状态
            .with_state(self.state);

        // 2. 启动服务器（参考 Axum Serve）
        let listener = TcpListener::bind(self.addr).await?;
        tracing::info!("Proxy server listening on {}", self.addr);

        axum::serve(listener, app).await?;
        Ok(())
    }
}

// Chat Completions 处理器（参考 Antigravity-Manager）
async fn handle_chat_completions(
    State(state): State<Arc<ProxyState>>,
    Json(req): Json<ChatCompletionRequest>,
) -> Result<Json<ChatCompletionResponse>, StatusCode> {
    // 1. 验证 API Key
    let api_key = state.api_keys.get(&req.model)
        .ok_or(StatusCode::UNAUTHORIZED)?;

    // 2. 路由到最优模型（参考 GAAS Model Router）
    let model = state.router.select_model(&req.model).await
        .map_err(|_| StatusCode::SERVICE_UNAVAILABLE)?;

    // 3. 调用模型 API
    let response = call_model_api(&model, &req, api_key).await
        .map_err(|_| StatusCode::INTERNAL_SERVER_ERROR)?;

    // 4. 转换响应格式（参考 Antigravity-Manager Mapper）
    let openai_response = map_to_openai_format(response);

    Ok(Json(openai_response))
}
```

参考 `Antigravity-Manager/src-tauri/src/modules/miner.rs:1-200`:
```rust
// 矿工管理模块（参考 Antigravity-Manager + GAAS 扩展）
use serde::{Deserialize, Serialize};
use rusqlite::{Connection, params};
use kube::{Client, Api};
use k8s_openapi::api::apps::v1::Deployment;

pub struct MinerManager {
    db: Connection,
    k8s_client: Option<Client>,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct MinerInfo {
    pub id: String,
    pub name: String,
    pub status: MinerStatus,
    pub models: Vec<Model>,
    pub earnings: Earnings,
    pub reputation: f64,
    pub kubeconfig: Option<String>,
}

impl MinerManager {
    pub fn new() -> Result<Self> {
        // 1. 初始化数据库（参考 Antigravity-Manager DB）
        let db = Connection::open("gaas_miner.db")?;

        // 2. 初始化 K8S 客户端（GAAS 扩展）
        let k8s_client = Self::init_k8s_client().await.ok();

        Ok(Self { db, k8s_client })
    }

    // 获取矿工信息（参考 Antigravity-Manager）
    pub async fn get_info(&self) -> Result<MinerInfo> {
        // 1. 从数据库查询矿工信息
        let mut stmt = self.db.prepare(
            "SELECT id, name, status, kubeconfig FROM miners WHERE id = ?1"
        )?;

        let miner = stmt.query_row(params![self.get_current_miner_id()], |row| {
            Ok(MinerInfo {
                id: row.get(0)?,
                name: row.get(1)?,
                status: row.get(2)?,
                kubeconfig: row.get(3)?,
                models: vec![],
                earnings: Earnings::default(),
                reputation: 0.0,
            })
        })?;

        // 2. 查询模型列表
        let models = self.list_models(&miner.id).await?;

        // 3. 查询收益统计
        let earnings = self.get_earnings(&miner.id).await?;

        // 4. 查询声誉评分（GAAS 扩展）
        let reputation = self.get_reputation(&miner.id).await?;

        Ok(MinerInfo {
            models,
            earnings,
            reputation,
            ..miner
        })
    }

    // 部署模型（参考 Antigravity-Manager + K8S 集成）
    pub async fn deploy_model(&self, config: ModelConfig) -> Result<String> {
        // 1. 验证配置
        config.validate()?;

        // 2. 创建 K8S Deployment（GAAS 扩展）
        if let Some(client) = &self.k8s_client {
            let deployment = self.create_deployment(&config)?;
            let api: Api<Deployment> = Api::namespaced(client.clone(), "gaas");
            api.create(&Default::default(), &deployment).await?;
        }

        // 3. 保存到数据库
        self.db.execute(
            "INSERT INTO models (id, miner_id, name, type, status, price)
             VALUES (?1, ?2, ?3, ?4, ?5, ?6)",
            params![
                config.id,
                self.get_current_miner_id(),
                config.name,
                config.model_type,
                "deploying",
                config.price,
            ],
        )?;

        // 4. 返回模型 ID
        Ok(config.id)
    }

    // 获取声誉评分（GAAS 扩展）
    async fn get_reputation(&self, miner_id: &str) -> Result<f64> {
        // 多维度评分：可用性、响应速度、成功率、用户评价
        let availability = self.calculate_availability(miner_id).await?;
        let response_time = self.calculate_response_time(miner_id).await?;
        let success_rate = self.calculate_success_rate(miner_id).await?;
        let user_rating = self.get_user_rating(miner_id).await?;

        // 加权计算
        let reputation = availability * 0.3
            + response_time * 0.2
            + success_rate * 0.3
            + user_rating * 0.2;

        Ok(reputation)
    }
}
```

### 核心创新

**相比 Antigravity-Manager 的扩展**:
1. **K8S 原生集成**: 直接管理 K8S 集群，自动部署模型到 Pod
2. **声誉系统**: 多维度评分（可用性、响应速度、成功率、用户评价）
3. **收益锁定机制**: 30 天锁定/解锁，保证生态稳定
4. **现代化 UI**: React 19 + Tailwind + shadcn/ui，更好的用户体验
5. **智能路由**: 集成 GAAS 模型路由，自动选择最优模型
6. **实时监控**: GPU 使用率、模型调用统计、收益实时更新
7. **多账户支持**: 支持管理多个矿工账户，快速切换

## 项目概述

Frontend Desktop 是 GAAS Platform 的桌面客户端应用，使用 Tauri 框架构建，提供原生桌面体验。矿工可以通过桌面应用轻松管理本地部署的 AI 模型、监控收益、配置代理服务，并通过系统托盘快速访问核心功能。

### 核心价值

- 🖥️ **原生体验** - Tauri 提供接近原生的性能和体验
- 🔒 **安全可靠** - Rust 后端保证内存安全和线程安全
- 💰 **收益管理** - 实时查看矿工收益和统计数据
- 🚀 **一键部署** - 简化模型部署流程，降低技术门槛
- 📊 **系统监控** - 实时监控 CPU、GPU、内存使用情况
- 🌐 **代理服务** - 内置 AI API 代理，支持多种协议

## 技术栈

### 前端
- **框架**: React 19.1 + TypeScript 5.8
- **构建**: Vite 7.1
- **UI**: Tailwind CSS + shadcn/ui
- **状态管理**: Zustand
- **路由**: React Router 7.9

### 后端 (Rust)
- **框架**: Tauri 2.x
- **语言**: Rust 1.75+
- **异步运行时**: Tokio
- **HTTP 客户端**: Reqwest
- **序列化**: Serde
- **数据库**: SQLite (rusqlite)

### 系统集成
- **系统托盘**: tauri-plugin-tray
- **自动启动**: tauri-plugin-autostart
- **文件系统**: tauri-plugin-fs
- **进程管理**: tauri-plugin-process
- **更新检查**: tauri-plugin-updater

## 项目结构

```
frontend-desktop/
├── src/                        # React 前端代码
│   ├── components/            # UI 组件
│   │   ├── Dashboard.tsx     # 主仪表板
│   │   ├── ModelManager.tsx  # 模型管理
│   │   ├── EarningsChart.tsx # 收益图表
│   │   ├── SystemMonitor.tsx # 系统监控
│   │   └── Settings.tsx      # 设置页面
│   ├── hooks/                # 自定义 Hooks
│   │   ├── useMinerStatus.ts # 矿工状态
│   │   ├── useEarnings.ts    # 收益数据
│   │   └── useSystemInfo.ts  # 系统信息
│   ├── stores/               # Zustand 状态
│   │   ├── minerStore.ts     # 矿工状态
│   │   └── settingsStore.ts  # 设置状态
│   ├── services/             # API 服务
│   │   ├── tauri.ts          # Tauri 命令封装
│   │   └── api.ts            # HTTP API 调用
│   ├── App.tsx               # 应用根组件
│   └── main.tsx              # 入口文件
├── src-tauri/                 # Rust 后端代码
│   ├── src/
│   │   ├── main.rs           # 应用入口
│   │   ├── lib.rs            # 核心库
│   │   ├── commands/         # Tauri 命令
│   │   │   ├── mod.rs
│   │   │   ├── miner.rs      # 矿工管理命令
│   │   │   ├── proxy.rs      # 代理服务命令
│   │   │   ├── system.rs     # 系统信息命令
│   │   │   └── autostart.rs  # 自动启动命令
│   │   ├── modules/          # 功能模块
│   │   │   ├── mod.rs
│   │   │   ├── miner.rs      # 矿工管理
│   │   │   ├── proxy.rs      # 代理服务
│   │   │   ├── db.rs         # 数据库
│   │   │   ├── tray.rs       # 系统托盘
│   │   │   └── logger.rs     # 日志
│   │   ├── models/           # 数据模型
│   │   │   ├── mod.rs
│   │   │   ├── miner.rs      # 矿工模型
│   │   │   ├── model.rs      # AI 模型
│   │   │   └── earnings.rs   # 收益模型
│   │   ├── proxy/            # 代理服务
│   │   │   ├── mod.rs
│   │   │   ├── server.rs     # 代理服务器
│   │   │   ├── handlers/     # 请求处理器
│   │   │   └── mappers/      # 协议映射
│   │   └── error.rs          # 错误处理
│   ├── Cargo.toml            # Rust 依赖
│   ├── tauri.conf.json       # Tauri 配置
│   └── build.rs              # 构建脚本
├── public/                    # 静态资源
├── package.json              # Node.js 依赖
├── vite.config.ts            # Vite 配置
└── tsconfig.json             # TypeScript 配置
```

## 核心功能

### 1. 矿工管理 ⭐⭐⭐

**功能描述**: 管理本地矿工账户、模型部署和收益统计

**前端实现** (`src/components/MinerManager.tsx`):
```typescript
import { invoke } from '@tauri-apps/api/core';
import { useState, useEffect } from 'react';

interface MinerInfo {
  id: string;
  name: string;
  status: 'online' | 'offline';
  models: Model[];
  earnings: number;
  reputation: number;
}

export function MinerManager() {
  const [miner, setMiner] = useState<MinerInfo | null>(null);

  useEffect(() => {
    // 获取矿工信息
    invoke<MinerInfo>('get_miner_info').then(setMiner);
  }, []);

  const deployModel = async (modelConfig: ModelConfig) => {
    await invoke('deploy_model', { config: modelConfig });
  };

  return (
    <div className="miner-manager">
      <h2>矿工管理</h2>
      {miner && (
        <>
          <MinerStatus miner={miner} />
          <ModelList models={miner.models} onDeploy={deployModel} />
          <EarningsChart earnings={miner.earnings} />
        </>
      )}
    </div>
  );
}
```

**后端实现** (`src-tauri/src/commands/miner.rs`):
```rust
use tauri::State;
use crate::modules::miner::MinerManager;
use crate::models::miner::MinerInfo;
use crate::error::Result;

#[tauri::command]
pub async fn get_miner_info(
    miner_manager: State<'_, MinerManager>
) -> Result<MinerInfo> {
    miner_manager.get_info().await
}

#[tauri::command]
pub async fn deploy_model(
    config: ModelConfig,
    miner_manager: State<'_, MinerManager>
) -> Result<()> {
    miner_manager.deploy_model(config).await
}

#[tauri::command]
pub async fn stop_model(
    model_id: String,
    miner_manager: State<'_, MinerManager>
) -> Result<()> {
    miner_manager.stop_model(&model_id).await
}
```

### 2. 代理服务 ⭐⭐⭐

**功能描述**: 内置 AI API 代理服务，支持 OpenAI、Claude、Gemini 协议

**参考实现**: `references/Antigravity-Manager/src-tauri/src/proxy/`

**代理服务器** (`src-tauri/src/proxy/server.rs`):
```rust
use axum::{Router, routing::{post, get}};
use std::net::SocketAddr;
use tokio::net::TcpListener;

pub struct ProxyServer {
    addr: SocketAddr,
    router: Router,
}

impl ProxyServer {
    pub fn new(port: u16) -> Self {
        let addr = SocketAddr::from(([127, 0, 0, 1], port));

        let router = Router::new()
            .route("/v1/chat/completions", post(handle_chat_completions))
            .route("/v1/models", get(handle_list_models))
            .route("/health", get(handle_health));

        Self { addr, router }
    }

    pub async fn start(self) -> Result<()> {
        let listener = TcpListener::bind(self.addr).await?;
        tracing::info!("Proxy server listening on {}", self.addr);

        axum::serve(listener, self.router).await?;
        Ok(())
    }
}
```

**协议映射** (`src-tauri/src/proxy/mappers/openai.rs`):
```rust
use serde::{Deserialize, Serialize};

#[derive(Debug, Deserialize)]
pub struct OpenAIRequest {
    pub model: String,
    pub messages: Vec<Message>,
    pub temperature: Option<f32>,
    pub stream: Option<bool>,
}

#[derive(Debug, Serialize)]
pub struct OpenAIResponse {
    pub id: String,
    pub object: String,
    pub created: i64,
    pub model: String,
    pub choices: Vec<Choice>,
    pub usage: Usage,
}

pub async fn map_to_internal(req: OpenAIRequest) -> InternalRequest {
    // 将 OpenAI 格式转换为内部格式
    InternalRequest {
        model: req.model,
        messages: req.messages,
        temperature: req.temperature.unwrap_or(0.7),
        stream: req.stream.unwrap_or(false),
    }
}

pub async fn map_from_internal(resp: InternalResponse) -> OpenAIResponse {
    // 将内部格式转换为 OpenAI 格式
    OpenAIResponse {
        id: resp.id,
        object: "chat.completion".to_string(),
        created: resp.created,
        model: resp.model,
        choices: resp.choices,
        usage: resp.usage,
    }
}
```

### 3. 系统托盘 ⭐⭐

**功能描述**: 系统托盘图标和快捷菜单

**实现** (`src-tauri/src/modules/tray.rs`):
```rust
use tauri::{
    AppHandle, CustomMenuItem, SystemTray, SystemTrayEvent,
    SystemTrayMenu, SystemTrayMenuItem,
};

pub fn create_tray() -> SystemTray {
    let show = CustomMenuItem::new("show".to_string(), "显示窗口");
    let hide = CustomMenuItem::new("hide".to_string(), "隐藏窗口");
    let earnings = CustomMenuItem::new("earnings".to_string(), "查看收益");
    let quit = CustomMenuItem::new("quit".to_string(), "退出");

    let tray_menu = SystemTrayMenu::new()
        .add_item(show)
        .add_item(hide)
        .add_native_item(SystemTrayMenuItem::Separator)
        .add_item(earnings)
        .add_native_item(SystemTrayMenuItem::Separator)
        .add_item(quit);

    SystemTray::new().with_menu(tray_menu)
}

pub fn handle_tray_event(app: &AppHandle, event: SystemTrayEvent) {
    match event {
        SystemTrayEvent::MenuItemClick { id, .. } => {
            match id.as_str() {
                "show" => {
                    let window = app.get_window("main").unwrap();
                    window.show().unwrap();
                    window.set_focus().unwrap();
                }
                "hide" => {
                    let window = app.get_window("main").unwrap();
                    window.hide().unwrap();
                }
                "earnings" => {
                    // 打开收益页面
                    app.emit_all("navigate", "/earnings").unwrap();
                }
                "quit" => {
                    std::process::exit(0);
                }
                _ => {}
            }
        }
        _ => {}
    }
}
```

### 4. 系统监控 ⭐⭐

**功能描述**: 实时监控 CPU、GPU、内存、网络使用情况

**实现** (`src-tauri/src/commands/system.rs`):
```rust
use sysinfo::{System, SystemExt, CpuExt, NetworkExt};

#[derive(Debug, Serialize)]
pub struct SystemInfo {
    pub cpu_usage: f32,
    pub memory_usage: u64,
    pub memory_total: u64,
    pub gpu_usage: Option<f32>,
    pub network_rx: u64,
    pub network_tx: u64,
}

#[tauri::command]
pub async fn get_system_info() -> Result<SystemInfo> {
    let mut sys = System::new_all();
    sys.refresh_all();

    let cpu_usage = sys.global_cpu_info().cpu_usage();
    let memory_usage = sys.used_memory();
    let memory_total = sys.total_memory();

    // GPU 使用率（需要 NVML 或其他 GPU 库）
    let gpu_usage = get_gpu_usage().await.ok();

    // 网络统计
    let networks = sys.networks();
    let (network_rx, network_tx) = networks.iter()
        .fold((0, 0), |(rx, tx), (_, data)| {
            (rx + data.received(), tx + data.transmitted())
        });

    Ok(SystemInfo {
        cpu_usage,
        memory_usage,
        memory_total,
        gpu_usage,
        network_rx,
        network_tx,
    })
}
```

### 5. 自动启动 ⭐

**功能描述**: 开机自动启动应用

**实现** (`src-tauri/src/commands/autostart.rs`):
```rust
use tauri_plugin_autostart::ManagerExt;

#[tauri::command]
pub async fn enable_autostart(app: tauri::AppHandle) -> Result<()> {
    let autostart_manager = app.autolaunch();
    autostart_manager.enable()?;
    Ok(())
}

#[tauri::command]
pub async fn disable_autostart(app: tauri::AppHandle) -> Result<()> {
    let autostart_manager = app.autolaunch();
    autostart_manager.disable()?;
    Ok(())
}

#[tauri::command]
pub async fn is_autostart_enabled(app: tauri::AppHandle) -> Result<bool> {
    let autostart_manager = app.autolaunch();
    Ok(autostart_manager.is_enabled()?)
}
```

## Multica 借鉴: 跨平台 Internal Packages 复用

> 参考 [Multica](../../references/multica/) 的 monorepo 架构，优化 Desktop 与 Web 前端的代码复用模式

### 当前复用模式的问题

当前 Desktop 通过相对路径直接引用 Web 前端代码：
```typescript
// 当前方式
import { Button } from '../../../frontend/src/components/ui/button';
```

这种方式存在以下问题：
- 路径脆弱，重构时容易断裂
- 无法享受 monorepo 工具链（Turborepo、pnpm workspace）
- 难以引入独立的 `packages/core/` 和 `packages/views/` 分层

### 目标架构: Internal Packages

```
gaas-platform/
├── packages/
│   ├── core/          # Headless 逻辑 (Zustand stores, Query keys, API client)
│   ├── ui/            # 纯 UI 组件 (shadcn/ui)
│   └── views/         # 共享业务页面 (Console, Skills, Workflow)
├── apps/
│   ├── web/           # Web 前端 (Next.js / Vite)
│   └── desktop/       # Desktop 前端 (Tauri + React)
```

**平台桥接**:
```typescript
// packages/core/platform/core-provider.tsx
export function CoreProvider({ children, navigationAdapter }) {
  const queryClient = useQueryClient();
  return <ProviderContext value={{ navigationAdapter, queryClient }}>{children}</ProviderContext>;
}

// apps/desktop/src/platform/desktop-navigation.tsx
export const desktopNavigationAdapter: NavigationAdapter = {
  push: (path) => router.navigate(path),
  replace: (path) => router.navigate(path, { replace: true }),
  back: () => router.back(),
};
```

### 严格状态管理职责分离

参考 Multica 的硬规则：
- **TanStack Query 独占服务端状态** — 任何 API 数据进 Query Cache
- **Zustand 独占客户端状态** — UI 选择、filters、drafts
- **WebSocket 仅用于 query invalidation** — 绝不直接写入 store
- **Hooks 接受 `wsId` 参数** — 不内部调用 `useWorkspaceId()`，保证在 Provider 外可用

### 迁移路径

| 阶段 | 行动 |
|------|------|
| 1 | 在 `frontend-desktop/` 内创建 `packages/core/` 和 `packages/views/` 原型 |
| 2 | 将 `frontend/src/stores/` 中纯逻辑部分迁移到 `packages/core/stores/` |
| 3 | 将 Console / Skills 页面迁移到 `packages/views/` |
| 4 | Web 和 Desktop 同时通过 `packages/*` 引入共享代码 |

### 参考关联

- `references/multica/packages/core/platform/core-provider.tsx` - 平台桥接
- `references/multica/packages/core/issues/queries.ts` - Query Keys 工厂
- `references/multica/packages/views/skills/components/skills-page.tsx` - 共享页面示例

---

## 与参考项目的架构对比

### Antigravity-Manager vs Frontend Desktop

| 特性 | Antigravity-Manager | Frontend Desktop (GAAS) |
|------|---------------------|-------------------------|
| **框架** | Tauri 1.x | Tauri 2.x |
| **前端** | React + TypeScript | React 19 + TypeScript 5.8 |
| **状态管理** | Context API | Zustand |
| **UI 库** | 自定义 CSS | Tailwind + shadcn/ui |
| **代理服务** | ✅ 完整实现 | ✅ 参考实现 |
| **系统托盘** | ✅ | ✅ |
| **自动启动** | ✅ | ✅ |
| **数据库** | SQLite | SQLite |
| **日志** | tracing | tracing |
| **更新检查** | ✅ | ✅ |
| **多账户** | ✅ | ✅ |
| **OAuth 登录** | ✅ | ✅ |
| **Cloudflared** | ✅ | ❌ (不需要) |
| **K8S 集成** | ❌ | ✅ (新增) |
| **收益统计** | ✅ | ✅ (增强) |
| **声誉系统** | ❌ | ✅ (新增) |

### 架构改进

1. **升级到 Tauri 2.x**
   - 更好的性能和安全性
   - 改进的插件系统
   - 更好的跨平台支持

2. **现代化前端**
   - React 19 最新特性
   - Zustand 轻量级状态管理
   - shadcn/ui 高质量组件

3. **K8S 集成**
   - 直接管理 K8S 集群
   - 自动部署模型
   - 实时监控 Pod 状态

4. **增强的收益系统**
   - 实时收益统计
   - 历史收益图表
   - 锁定/解锁状态

5. **声誉系统**
   - 多维度评分
   - 排行榜
   - 奖励机制

## API 接口定义

### Tauri 命令接口

#### 矿工管理

```rust
// 获取矿工信息
#[tauri::command]
async fn get_miner_info() -> Result<MinerInfo>

// 注册矿工
#[tauri::command]
async fn register_miner(name: String, kubeconfig: String) -> Result<String>

// 更新矿工信息
#[tauri::command]
async fn update_miner(id: String, info: MinerInfo) -> Result<()>

// 删除矿工
#[tauri::command]
async fn delete_miner(id: String) -> Result<()>
```

#### 模型管理

```rust
// 部署模型
#[tauri::command]
async fn deploy_model(config: ModelConfig) -> Result<String>

// 停止模型
#[tauri::command]
async fn stop_model(model_id: String) -> Result<()>

// 获取模型列表
#[tauri::command]
async fn list_models() -> Result<Vec<Model>>

// 获取模型状态
#[tauri::command]
async fn get_model_status(model_id: String) -> Result<ModelStatus>
```

#### 收益管理

```rust
// 获取收益统计
#[tauri::command]
async fn get_earnings() -> Result<Earnings>

// 获取收益历史
#[tauri::command]
async fn get_earnings_history(days: u32) -> Result<Vec<EarningsRecord>>

// 提现
#[tauri::command]
async fn withdraw(amount: f64) -> Result<String>
```

#### 系统信息

```rust
// 获取系统信息
#[tauri::command]
async fn get_system_info() -> Result<SystemInfo>

// 获取 GPU 信息
#[tauri::command]
async fn get_gpu_info() -> Result<Vec<GpuInfo>>
```

#### 代理服务

```rust
// 启动代理服务
#[tauri::command]
async fn start_proxy(port: u16) -> Result<()>

// 停止代理服务
#[tauri::command]
async fn stop_proxy() -> Result<()>

// 获取代理状态
#[tauri::command]
async fn get_proxy_status() -> Result<ProxyStatus>
```

### HTTP API 接口

代理服务提供的 HTTP API（兼容 OpenAI/Claude/Gemini）:

```
POST /v1/chat/completions
GET  /v1/models
POST /v1/embeddings
POST /v1/audio/transcriptions
GET  /health
```

## 开发要点

### 1. Tauri 配置

**tauri.conf.json**:
```json
{
  "build": {
    "beforeDevCommand": "npm run dev",
    "beforeBuildCommand": "npm run build",
    "devPath": "http://localhost:5173",
    "distDir": "../dist"
  },
  "package": {
    "productName": "GAAS Miner",
    "version": "1.0.0"
  },
  "tauri": {
    "allowlist": {
      "all": false,
      "fs": {
        "all": true,
        "scope": ["$APPDATA/*", "$RESOURCE/*"]
      },
      "shell": {
        "all": false,
        "open": true
      },
      "dialog": {
        "all": true
      },
      "http": {
        "all": true,
        "scope": ["https://api.gaas.ai/*"]
      }
    },
    "bundle": {
      "active": true,
      "targets": "all",
      "identifier": "com.gaas.miner",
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
        "title": "GAAS Miner",
        "width": 1200,
        "height": 800,
        "resizable": true,
        "fullscreen": false
      }
    ],
    "systemTray": {
      "iconPath": "icons/icon.png",
      "iconAsTemplate": true
    }
  }
}
```

### 2. 错误处理

**统一错误类型** (`src-tauri/src/error.rs`):
```rust
use serde::Serialize;
use thiserror::Error;

#[derive(Debug, Error)]
pub enum AppError {
    #[error("IO error: {0}")]
    Io(#[from] std::io::Error),

    #[error("HTTP error: {0}")]
    Http(#[from] reqwest::Error),

    #[error("Database error: {0}")]
    Database(#[from] rusqlite::Error),

    #[error("Tauri error: {0}")]
    Tauri(#[from] tauri::Error),

    #[error("Custom error: {0}")]
    Custom(String),
}

impl Serialize for AppError {
    fn serialize<S>(&self, serializer: S) -> Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        serializer.serialize_str(&self.to_string())
    }
}

pub type Result<T> = std::result::Result<T, AppError>;
```

### 3. 数据库设计

**SQLite Schema** (`src-tauri/migrations/001_init.sql`):
```sql
-- 矿工表
CREATE TABLE miners (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    kubeconfig TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

-- 模型表
CREATE TABLE models (
    id TEXT PRIMARY KEY,
    miner_id TEXT NOT NULL,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    status TEXT NOT NULL,
    price REAL NOT NULL,
    created_at INTEGER NOT NULL,
    FOREIGN KEY (miner_id) REFERENCES miners(id)
);

-- 收益表
CREATE TABLE earnings (
    id TEXT PRIMARY KEY,
    miner_id TEXT NOT NULL,
    model_id TEXT NOT NULL,
    amount REAL NOT NULL,
    locked_until INTEGER,
    created_at INTEGER NOT NULL,
    FOREIGN KEY (miner_id) REFERENCES miners(id),
    FOREIGN KEY (model_id) REFERENCES models(id)
);

-- 设置表
CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at INTEGER NOT NULL
);
```

### 4. 日志配置

**日志初始化** (`src-tauri/src/modules/logger.rs`):
```rust
use tracing_subscriber::{fmt, EnvFilter};

pub fn init_logger() {
    let filter = EnvFilter::try_from_default_env()
        .unwrap_or_else(|_| EnvFilter::new("info"));

    fmt()
        .with_env_filter(filter)
        .with_target(false)
        .with_thread_ids(true)
        .with_file(true)
        .with_line_number(true)
        .init();
}
```

### 5. 构建和打包

**开发模式**:
```bash
# 安装依赖
npm install
cd src-tauri && cargo build

# 启动开发服务器
npm run tauri dev
```

**生产构建**:
```bash
# 构建应用
npm run tauri build

# 输出位置
# macOS: src-tauri/target/release/bundle/dmg/
# Windows: src-tauri/target/release/bundle/msi/
# Linux: src-tauri/target/release/bundle/deb/
```

### 6. 安全注意事项

1. **API 密钥保护**
   - 使用 Tauri 的安全存储
   - 不要在前端代码中硬编码密钥

2. **文件系统访问**
   - 限制文件系统访问范围
   - 使用 `scope` 配置

3. **HTTP 请求**
   - 限制允许的域名
   - 使用 HTTPS

4. **命令权限**
   - 只暴露必要的命令
   - 验证所有输入参数

### 7. 性能优化

1. **异步操作**
   - 所有 I/O 操作使用异步
   - 避免阻塞主线程

2. **资源管理**
   - 及时释放资源
   - 使用连接池

3. **缓存策略**
   - 缓存频繁访问的数据
   - 定期清理过期缓存

4. **前端优化**
   - 使用 React.memo
   - 虚拟滚动长列表
   - 懒加载组件

## 常用命令

```bash
# 开发
npm run tauri dev

# 构建
npm run tauri build

# 测试
cargo test

# 格式化
cargo fmt
npm run format

# 检查
cargo clippy
npm run lint

# 清理
cargo clean
rm -rf node_modules dist
```

## 故障排查

### 常见问题

1. **Tauri 命令调用失败**
   - 检查命令是否正确注册
   - 检查参数类型是否匹配
   - 查看 Rust 日志

2. **系统托盘不显示**
   - 检查图标路径
   - 检查操作系统权限

3. **自动启动不工作**
   - 检查操作系统权限
   - 查看自动启动配置

4. **代理服务启动失败**
   - 检查端口是否被占用
   - 检查防火墙设置

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**参考项目**: Antigravity-Manager

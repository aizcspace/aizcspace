// Prevents additional console window on Windows in release, DO NOT REMOVE!!
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod commands;
mod error;
mod modules;

use tauri::Manager;
use tracing_subscriber::{fmt, EnvFilter};

fn main() {
    // 初始化日志
    let filter = EnvFilter::try_from_default_env()
        .unwrap_or_else(|_| EnvFilter::new("info"));

    fmt()
        .with_env_filter(filter)
        .with_target(false)
        .with_thread_ids(true)
        .with_file(true)
        .with_line_number(true)
        .init();

    tracing::info!("Starting GAAS Miner Desktop Application");

    tauri::Builder::default()
        .plugin(tauri_plugin_autostart::init(
            tauri_plugin_autostart::MacosLauncher::LaunchAgent,
            Some(vec!["--minimized"]),
        ))
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_fs::init())
        .plugin(tauri_plugin_http::init())
        .plugin(tauri_plugin_notification::init())
        .plugin(tauri_plugin_process::init())
        .plugin(tauri_plugin_shell::init())
        .plugin(tauri_plugin_updater::Builder::new().build())
        .setup(|app| {
            // 初始化数据库
            let db = modules::db::init_database()?;
            app.manage(db);

            // 初始化矿工管理器
            let miner_manager = modules::miner::MinerManager::new()?;
            app.manage(miner_manager);

            // 初始化代理服务器
            let proxy_server = modules::proxy::ProxyServer::new(8080);
            app.manage(proxy_server);

            tracing::info!("Application setup completed");
            Ok(())
        })
        .invoke_handler(tauri::generate_handler![
            commands::miner::get_miner_info,
            commands::miner::register_miner,
            commands::miner::update_miner,
            commands::miner::delete_miner,
            commands::miner::deploy_model,
            commands::miner::stop_model,
            commands::miner::list_models,
            commands::miner::get_model_status,
            commands::earnings::get_earnings,
            commands::earnings::get_earnings_history,
            commands::earnings::withdraw,
            commands::system::get_system_info,
            commands::system::get_gpu_info,
            commands::proxy::start_proxy,
            commands::proxy::stop_proxy,
            commands::proxy::get_proxy_status,
            commands::autostart::enable_autostart,
            commands::autostart::disable_autostart,
            commands::autostart::is_autostart_enabled,
        ])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}

use crate::error::Result;
use crate::modules::proxy::{ProxyServer, ProxyStatus};
use tauri::State;

#[tauri::command]
pub async fn start_proxy(proxy_server: State<'_, ProxyServer>) -> Result<()> {
    tracing::info!("Starting proxy server");
    proxy_server.start().await
}

#[tauri::command]
pub async fn stop_proxy(proxy_server: State<'_, ProxyServer>) -> Result<()> {
    tracing::info!("Stopping proxy server");
    proxy_server.stop().await
}

#[tauri::command]
pub async fn get_proxy_status(proxy_server: State<'_, ProxyServer>) -> Result<ProxyStatus> {
    Ok(proxy_server.get_status().await)
}

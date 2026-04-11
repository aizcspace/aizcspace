use crate::error::Result;
use tauri_plugin_autostart::ManagerExt;

#[tauri::command]
pub async fn enable_autostart(app: tauri::AppHandle) -> Result<()> {
    let autostart_manager = app.autolaunch();
    autostart_manager
        .enable()
        .map_err(|e| crate::error::AppError::Custom(e.to_string()))?;
    tracing::info!("Autostart enabled");
    Ok(())
}

#[tauri::command]
pub async fn disable_autostart(app: tauri::AppHandle) -> Result<()> {
    let autostart_manager = app.autolaunch();
    autostart_manager
        .disable()
        .map_err(|e| crate::error::AppError::Custom(e.to_string()))?;
    tracing::info!("Autostart disabled");
    Ok(())
}

#[tauri::command]
pub async fn is_autostart_enabled(app: tauri::AppHandle) -> Result<bool> {
    let autostart_manager = app.autolaunch();
    autostart_manager
        .is_enabled()
        .map_err(|e| crate::error::AppError::Custom(e.to_string()))
}

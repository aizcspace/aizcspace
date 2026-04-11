use crate::error::Result;
use crate::modules::miner::{MinerInfo, MinerManager, Model, ModelConfig, ModelStatus};
use tauri::State;

#[tauri::command]
pub async fn get_miner_info(miner_manager: State<'_, MinerManager>) -> Result<MinerInfo> {
    tracing::info!("Getting miner info");
    miner_manager.get_info().await
}

#[tauri::command]
pub async fn register_miner(
    name: String,
    kubeconfig: String,
    miner_manager: State<'_, MinerManager>,
) -> Result<String> {
    tracing::info!("Registering miner: {}", name);
    miner_manager.register(name, kubeconfig).await
}

#[tauri::command]
pub async fn update_miner(
    id: String,
    info: MinerInfo,
    miner_manager: State<'_, MinerManager>,
) -> Result<()> {
    tracing::info!("Updating miner: {}", id);
    miner_manager.update(&id, info).await
}

#[tauri::command]
pub async fn delete_miner(id: String, miner_manager: State<'_, MinerManager>) -> Result<()> {
    tracing::info!("Deleting miner: {}", id);
    miner_manager.delete(&id).await
}

#[tauri::command]
pub async fn deploy_model(
    config: ModelConfig,
    miner_manager: State<'_, MinerManager>,
) -> Result<String> {
    tracing::info!("Deploying model: {}", config.name);
    miner_manager.deploy_model(config).await
}

#[tauri::command]
pub async fn stop_model(
    model_id: String,
    miner_manager: State<'_, MinerManager>,
) -> Result<()> {
    tracing::info!("Stopping model: {}", model_id);
    miner_manager.stop_model(&model_id).await
}

#[tauri::command]
pub async fn list_models(miner_manager: State<'_, MinerManager>) -> Result<Vec<Model>> {
    tracing::info!("Listing models");
    miner_manager.list_models().await
}

#[tauri::command]
pub async fn get_model_status(
    model_id: String,
    miner_manager: State<'_, MinerManager>,
) -> Result<ModelStatus> {
    tracing::info!("Getting model status: {}", model_id);
    miner_manager.get_model_status(&model_id).await
}

use crate::error::Result;
use rusqlite::{Connection, params};
use serde::{Deserialize, Serialize};
use std::sync::{Arc, Mutex};
use reqwest::Client;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct MinerInfo {
    pub id: String,
    pub name: String,
    pub status: MinerStatus,
    pub models: Vec<Model>,
    pub earnings: f64,
    pub reputation: f64,
    pub created_at: i64,
    pub updated_at: i64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum MinerStatus {
    Online,
    Offline,
    Deploying,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Model {
    pub id: String,
    pub miner_id: String,
    pub name: String,
    pub model_type: String,
    pub status: ModelStatus,
    pub price: f64,
    pub endpoint: Option<String>,
    pub created_at: i64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum ModelStatus {
    Running,
    Stopped,
    Deploying,
    Failed,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ModelConfig {
    pub name: String,
    pub model_type: String,
    pub image: String,
    pub price: f64,
    pub cpu: String,
    pub memory: String,
    pub gpu: Option<String>,
}

pub struct MinerManager {
    db: Arc<Mutex<Connection>>,
    http_client: Client,
    backend_url: String,
}

impl MinerManager {
    pub fn new() -> Result<Self> {
        let db = crate::modules::db::get_connection()?;
        let http_client = Client::new();

        // 从环境变量或配置读取后端 URL
        let backend_url = std::env::var("BACKEND_URL")
            .unwrap_or_else(|_| "http://localhost:8080".to_string());

        Ok(Self {
            db: Arc::new(Mutex::new(db)),
            http_client,
            backend_url,
        })
    }

    pub async fn get_info(&self) -> Result<MinerInfo> {
        // 从后端 API 获取矿工信息
        let url = format!("{}/api/v1/miners/me", self.backend_url);
        let response = self.http_client
            .get(&url)
            .header("Authorization", self.get_auth_token()?)
            .send()
            .await?;

        if !response.status().is_success() {
            return Err(crate::error::AppError::Custom(
                format!("Failed to get miner info: {}", response.status())
            ));
        }

        let miner: MinerInfo = response.json().await?;

        // 缓存到本地数据库
        self.cache_miner_info(&miner)?;

        Ok(miner)
    }

    fn get_auth_token(&self) -> Result<String> {
        let db = self.db.lock().unwrap();
        let token: String = db.query_row(
            "SELECT value FROM settings WHERE key = 'auth_token'",
            [],
            |row| row.get(0),
        )?;
        Ok(token)
    }

    fn cache_miner_info(&self, miner: &MinerInfo) -> Result<()> {
        let db = self.db.lock().unwrap();
        db.execute(
            "INSERT OR REPLACE INTO miners (id, name, status, earnings, reputation, created_at, updated_at)
             VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7)",
            params![
                miner.id,
                miner.name,
                serde_json::to_string(&miner.status)?,
                miner.earnings,
                miner.reputation,
                miner.created_at,
                miner.updated_at,
            ],
        )?;
        Ok(())
    }

    pub async fn register(&self, name: String, kubeconfig: String) -> Result<String> {
        // 调用后端 API 注册矿工
        let url = format!("{}/api/v1/miners", self.backend_url);
        let response = self.http_client
            .post(&url)
            .header("Authorization", self.get_auth_token()?)
            .json(&serde_json::json!({
                "name": name,
                "kubeconfig": kubeconfig,
            }))
            .send()
            .await?;

        if !response.status().is_success() {
            return Err(crate::error::AppError::Custom(
                format!("Failed to register miner: {}", response.status())
            ));
        }

        let result: serde_json::Value = response.json().await?;
        let miner_id = result["data"]["id"]
            .as_str()
            .ok_or_else(|| crate::error::AppError::Custom("Invalid response".to_string()))?
            .to_string();

        Ok(miner_id)
    }

    pub async fn update(&self, id: &str, info: MinerInfo) -> Result<()> {
        // 调用后端 API 更新矿工信息
        let url = format!("{}/api/v1/miners/{}", self.backend_url, id);
        let response = self.http_client
            .put(&url)
            .header("Authorization", self.get_auth_token()?)
            .json(&info)
            .send()
            .await?;

        if !response.status().is_success() {
            return Err(crate::error::AppError::Custom(
                format!("Failed to update miner: {}", response.status())
            ));
        }

        Ok(())
    }

    pub async fn delete(&self, id: &str) -> Result<()> {
        // 调用后端 API 删除矿工
        let url = format!("{}/api/v1/miners/{}", self.backend_url, id);
        let response = self.http_client
            .delete(&url)
            .header("Authorization", self.get_auth_token()?)
            .send()
            .await?;

        if !response.status().is_success() {
            return Err(crate::error::AppError::Custom(
                format!("Failed to delete miner: {}", response.status())
            ));
        }

        Ok(())
    }

    pub async fn deploy_model(&self, config: ModelConfig) -> Result<String> {
        // 调用后端 API 部署模型
        let url = format!("{}/api/v1/miners/me/models", self.backend_url);
        let response = self.http_client
            .post(&url)
            .header("Authorization", self.get_auth_token()?)
            .json(&config)
            .send()
            .await?;

        if !response.status().is_success() {
            return Err(crate::error::AppError::Custom(
                format!("Failed to deploy model: {}", response.status())
            ));
        }

        let result: serde_json::Value = response.json().await?;
        let model_id = result["data"]["id"]
            .as_str()
            .ok_or_else(|| crate::error::AppError::Custom("Invalid response".to_string()))?
            .to_string();

        Ok(model_id)
    }

    pub async fn stop_model(&self, model_id: &str) -> Result<()> {
        // 调用后端 API 停止模型
        let url = format!("{}/api/v1/miners/me/models/{}", self.backend_url, model_id);
        let response = self.http_client
            .delete(&url)
            .header("Authorization", self.get_auth_token()?)
            .send()
            .await?;

        if !response.status().is_success() {
            return Err(crate::error::AppError::Custom(
                format!("Failed to stop model: {}", response.status())
            ));
        }

        Ok(())
    }

    pub async fn list_models(&self) -> Result<Vec<Model>> {
        // 从后端 API 获取模型列表
        let url = format!("{}/api/v1/miners/me/models", self.backend_url);
        let response = self.http_client
            .get(&url)
            .header("Authorization", self.get_auth_token()?)
            .send()
            .await?;

        if !response.status().is_success() {
            return Err(crate::error::AppError::Custom(
                format!("Failed to list models: {}", response.status())
            ));
        }

        let result: serde_json::Value = response.json().await?;
        let models: Vec<Model> = serde_json::from_value(result["data"].clone())?;

        Ok(models)
    }

    pub async fn get_model_status(&self, model_id: &str) -> Result<ModelStatus> {
        // 调用后端 API 获取模型状态
        let url = format!("{}/api/v1/miners/me/models/{}", self.backend_url, model_id);
        let response = self.http_client
            .get(&url)
            .header("Authorization", self.get_auth_token()?)
            .send()
            .await?;

        if !response.status().is_success() {
            return Err(crate::error::AppError::Custom(
                format!("Failed to get model status: {}", response.status())
            ));
        }

        let result: serde_json::Value = response.json().await?;
        let status: ModelStatus = serde_json::from_value(result["data"]["status"].clone())?;

        Ok(status)
    }
}

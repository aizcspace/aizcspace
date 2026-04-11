use axum::{
    Router,
    routing::{get, post},
    extract::State,
    http::StatusCode,
    Json,
};
use serde::{Deserialize, Serialize};
use std::net::SocketAddr;
use std::sync::Arc;
use tokio::sync::RwLock;

#[derive(Clone)]
pub struct ProxyServer {
    port: u16,
    state: Arc<ProxyState>,
}

struct ProxyState {
    running: RwLock<bool>,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct ProxyStatus {
    pub running: bool,
    pub port: u16,
}

impl ProxyServer {
    pub fn new(port: u16) -> Self {
        Self {
            port,
            state: Arc::new(ProxyState {
                running: RwLock::new(false),
            }),
        }
    }

    pub async fn start(&self) -> crate::error::Result<()> {
        let mut running = self.state.running.write().await;
        if *running {
            return Ok(());
        }

        let addr = SocketAddr::from(([127, 0, 0, 1], self.port));
        let app = Router::new()
            .route("/health", get(health_check))
            .route("/v1/chat/completions", post(chat_completions))
            .route("/v1/models", get(list_models))
            .with_state(self.state.clone());

        *running = true;
        drop(running);

        tokio::spawn(async move {
            let listener = tokio::net::TcpListener::bind(addr).await.unwrap();
            tracing::info!("Proxy server listening on {}", addr);
            axum::serve(listener, app).await.unwrap();
        });

        Ok(())
    }

    pub async fn stop(&self) -> crate::error::Result<()> {
        let mut running = self.state.running.write().await;
        *running = false;
        Ok(())
    }

    pub async fn get_status(&self) -> ProxyStatus {
        let running = *self.state.running.read().await;
        ProxyStatus {
            running,
            port: self.port,
        }
    }
}

async fn health_check() -> &'static str {
    "OK"
}

async fn chat_completions(
    State(_state): State<Arc<ProxyState>>,
    Json(_payload): Json<serde_json::Value>,
) -> Result<Json<serde_json::Value>, StatusCode> {
    // TODO: 实现实际的代理逻辑
    Ok(Json(serde_json::json!({
        "id": "chatcmpl-123",
        "object": "chat.completion",
        "created": 1677652288,
        "model": "gpt-3.5-turbo",
        "choices": [{
            "index": 0,
            "message": {
                "role": "assistant",
                "content": "Hello! This is a proxy response."
            },
            "finish_reason": "stop"
        }]
    })))
}

async fn list_models(
    State(_state): State<Arc<ProxyState>>,
) -> Result<Json<serde_json::Value>, StatusCode> {
    Ok(Json(serde_json::json!({
        "object": "list",
        "data": []
    })))
}

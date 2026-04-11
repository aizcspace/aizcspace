use crate::error::Result;
use serde::{Deserialize, Serialize};
use tauri::State;

#[derive(Debug, Serialize, Deserialize)]
pub struct Earnings {
    pub total: f64,
    pub locked: f64,
    pub available: f64,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct EarningsRecord {
    pub id: String,
    pub amount: f64,
    pub model_id: String,
    pub locked_until: Option<i64>,
    pub created_at: i64,
}

#[tauri::command]
pub async fn get_earnings() -> Result<Earnings> {
    // TODO: 从数据库查询收益
    Ok(Earnings {
        total: 0.0,
        locked: 0.0,
        available: 0.0,
    })
}

#[tauri::command]
pub async fn get_earnings_history(days: u32) -> Result<Vec<EarningsRecord>> {
    // TODO: 从数据库查询收益历史
    Ok(vec![])
}

#[tauri::command]
pub async fn withdraw(amount: f64) -> Result<String> {
    // TODO: 实现提现逻辑
    Ok("tx_hash".to_string())
}

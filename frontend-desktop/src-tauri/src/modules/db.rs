use crate::error::Result;
use rusqlite::Connection;
use std::path::PathBuf;

pub fn init_database() -> Result<Connection> {
    let db_path = get_db_path()?;
    let conn = Connection::open(db_path)?;

    // 创建表
    conn.execute(
        "CREATE TABLE IF NOT EXISTS miners (
            id TEXT PRIMARY KEY,
            name TEXT NOT NULL,
            status TEXT NOT NULL,
            earnings REAL NOT NULL DEFAULT 0.0,
            reputation REAL NOT NULL DEFAULT 0.0,
            created_at INTEGER NOT NULL,
            updated_at INTEGER NOT NULL
        )",
        [],
    )?;

    conn.execute(
        "CREATE TABLE IF NOT EXISTS models (
            id TEXT PRIMARY KEY,
            miner_id TEXT NOT NULL,
            name TEXT NOT NULL,
            type TEXT NOT NULL,
            status TEXT NOT NULL,
            price REAL NOT NULL,
            endpoint TEXT,
            created_at INTEGER NOT NULL,
            FOREIGN KEY (miner_id) REFERENCES miners(id)
        )",
        [],
    )?;

    conn.execute(
        "CREATE TABLE IF NOT EXISTS earnings (
            id TEXT PRIMARY KEY,
            miner_id TEXT NOT NULL,
            model_id TEXT NOT NULL,
            amount REAL NOT NULL,
            locked_until INTEGER,
            created_at INTEGER NOT NULL,
            FOREIGN KEY (miner_id) REFERENCES miners(id),
            FOREIGN KEY (model_id) REFERENCES models(id)
        )",
        [],
    )?;

    conn.execute(
        "CREATE TABLE IF NOT EXISTS settings (
            key TEXT PRIMARY KEY,
            value TEXT NOT NULL,
            updated_at INTEGER NOT NULL
        )",
        [],
    )?;

    tracing::info!("Database initialized successfully");
    Ok(conn)
}

pub fn get_connection() -> Result<Connection> {
    let db_path = get_db_path()?;
    Ok(Connection::open(db_path)?)
}

fn get_db_path() -> Result<PathBuf> {
    let app_dir = dirs::data_dir()
        .ok_or_else(|| crate::error::AppError::Custom("Cannot find data directory".to_string()))?
        .join("gaas-miner");

    std::fs::create_dir_all(&app_dir)?;
    Ok(app_dir.join("gaas_miner.db"))
}

use crate::error::Result;
use serde::{Deserialize, Serialize};
use sysinfo::{System, SystemExt, CpuExt, NetworkExt};

#[derive(Debug, Serialize, Deserialize)]
pub struct SystemInfo {
    pub cpu_usage: f32,
    pub memory_usage: u64,
    pub memory_total: u64,
    pub network_rx: u64,
    pub network_tx: u64,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct GpuInfo {
    pub name: String,
    pub usage: f32,
    pub memory_used: u64,
    pub memory_total: u64,
}

#[tauri::command]
pub async fn get_system_info() -> Result<SystemInfo> {
    let mut sys = System::new_all();
    sys.refresh_all();

    let cpu_usage = sys.global_cpu_info().cpu_usage();
    let memory_usage = sys.used_memory();
    let memory_total = sys.total_memory();

    let networks = sys.networks();
    let (network_rx, network_tx) = networks.iter()
        .fold((0, 0), |(rx, tx), (_, data)| {
            (rx + data.received(), tx + data.transmitted())
        });

    Ok(SystemInfo {
        cpu_usage,
        memory_usage,
        memory_total,
        network_rx,
        network_tx,
    })
}

#[tauri::command]
pub async fn get_gpu_info() -> Result<Vec<GpuInfo>> {
    // TODO: 实现 GPU 信息获取（需要 NVML 或其他 GPU 库）
    Ok(vec![])
}

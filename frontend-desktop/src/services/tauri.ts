import { invoke } from '@tauri-apps/api/core';

export interface MinerInfo {
  id: string;
  name: string;
  status: 'online' | 'offline' | 'deploying';
  kubeconfig?: string;
  models: Model[];
  earnings: number;
  reputation: number;
  created_at: number;
  updated_at: number;
}

export interface Model {
  id: string;
  miner_id: string;
  name: string;
  model_type: string;
  status: 'running' | 'stopped' | 'deploying' | 'failed';
  price: number;
  endpoint?: string;
  created_at: number;
}

export interface ModelConfig {
  name: string;
  model_type: string;
  image: string;
  price: number;
  cpu: string;
  memory: string;
  gpu?: string;
}

export interface SystemInfo {
  cpu_usage: number;
  memory_usage: number;
  memory_total: number;
  network_rx: number;
  network_tx: number;
}

export interface ProxyStatus {
  running: boolean;
  port: number;
}

export const tauriApi = {
  // Miner commands
  getMinerInfo: () => invoke<MinerInfo>('get_miner_info'),
  registerMiner: (name: string, kubeconfig: string) =>
    invoke<string>('register_miner', { name, kubeconfig }),
  deployModel: (config: ModelConfig) => invoke<string>('deploy_model', { config }),
  stopModel: (modelId: string) => invoke<void>('stop_model', { modelId }),
  listModels: () => invoke<Model[]>('list_models'),

  // System commands
  getSystemInfo: () => invoke<SystemInfo>('get_system_info'),

  // Proxy commands
  startProxy: () => invoke<void>('start_proxy'),
  stopProxy: () => invoke<void>('stop_proxy'),
  getProxyStatus: () => invoke<ProxyStatus>('get_proxy_status'),

  // Autostart commands
  enableAutostart: () => invoke<void>('enable_autostart'),
  disableAutostart: () => invoke<void>('disable_autostart'),
  isAutostartEnabled: () => invoke<boolean>('is_autostart_enabled'),
};

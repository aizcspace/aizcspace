import { adminApi } from './adminApi';

export interface PendingProjectItem {
  id: string;
  name: string;
  description?: string | null;
  gitlab_repo_url?: string | null;
  default_branch?: string | null;
  status: 'pending' | 'approved' | 'rejected' | string;
  owner_user_id: string;
  owner_email?: string;
  created_at?: string;
}

export async function listPendingProjects(page = 1, limit = 20) {
  const data = await adminApi.projects.listPending({ page, limit });
  return data as { items: PendingProjectItem[]; page: number; limit: number; total: number };
}

export async function approveProject(id: string) {
  return adminApi.projects.approve(id);
}

export async function rejectProject(id: string, reason?: string) {
  return adminApi.projects.reject(id, reason);
}

const STAKING_CONFIG_KEY = 'gaas_staking_config';
const defaultStakingConfig = {
  config: {
    rpc_url: '',
    contract_address: '',
    method: 'stakeOf',
    decimals: 18,
  },
  source: 'local' as const,
};

export async function getStakingConfig() {
  // TODO: backend /v2/admin/staking-config endpoint does not exist yet
  try {
    const raw = localStorage.getItem(STAKING_CONFIG_KEY);
    if (raw) {
      const parsed = JSON.parse(raw);
      return { ...defaultStakingConfig, config: { ...defaultStakingConfig.config, ...parsed.config }, source: 'local' };
    }
  } catch {}
  return defaultStakingConfig;
}

export async function setStakingConfig(payload: { rpc_url?: string; contract_address?: string; method?: string; decimals?: number }) {
  // TODO: backend /v2/admin/staking-config endpoint does not exist yet; persist to localStorage temporarily
  try {
    localStorage.setItem(STAKING_CONFIG_KEY, JSON.stringify({ config: payload }));
    return { success: true, message: 'saved' };
  } catch {
    return { success: false, message: 'save failed' };
  }
}

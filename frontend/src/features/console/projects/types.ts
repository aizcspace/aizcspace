/**
 * Projects 类型定义
 */

export interface Project {
  id: string;
  name: string;
  description: string;
  category?: string;
  status: 'pending' | 'approved' | 'rejected';
  review_status: 'pending' | 'approved' | 'rejected';
  visibility: 'public' | 'private';
  owner_user_id: string;
  gitlab_project_id?: string;
  gitlab_repo_url?: string;
  default_branch?: string;
  openhands_runtime_id?: string;
  openhands_runtime_url?: string;
  openhands_runtime_status?: 'running' | 'stopped' | 'paused';
  aizc_clt_url?: string;
  aizc_clt_status?: string;
  created_at: string;
  updated_at: string;
}

export interface ProjectBalance {
  wallet: string;
  aizc: {
    contract_address: string;
    balance_raw: string;
    balance_human: number;
    staked_raw: string;
    staked_human: number;
    decimals: number;
  };
  project_token?: {
    contract_address: string;
    balance_raw: string;
    balance_human: number;
    decimals: number;
  };
}

export interface StakingStatus {
  meets: boolean;
  required: number;
  actual: number;
  raw?: any;
}

export interface Investment {
  id: string;
  project_id: string;
  investor_address: string;
  invested_token: 'AIT' | 'AIZC';
  invested_amount: number;
  invested_usd: number;
  status: 'pending' | 'active' | 'completed';
  invested_at: string;
}

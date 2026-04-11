/**
 * 线性释放服务 API 客户端
 * 用于与线性释放智能合约交互
 */

import { apiClient } from '@/services/api-improved';

// ================================================================
// 类型定义
// ================================================================

export interface VestingInfo {
  recipient: string;
  totalAmount: number;
  releasedAmount: number;
  vestedAmount: number;
  claimableAmount: number;
  fullVestTime: number;  // Unix timestamp
  startTime: number;     // Unix timestamp
  vestingDuration: number;  // 秒
  vestingPercentage: number;  // 0-100
  daysElapsed: number;
  daysRemaining: number;
}

export interface ClaimHistoryItem {
  claimId: string;
  amount: number;
  txHash: string;
  vestedPercentage: number;
  daysElapsed: number;
  timestamp: number;
  status: 'pending' | 'completed' | 'failed';
}

export interface EarlyExitResult {
  claimedAmount: number;
  burnedAmount: number;
  treasuryAmount: number;
  minerRewardAmount: number;
  txHash: string;
}

export interface SalaryPayment {
  paymentId: string;
  applicationId: string;
  candidateId: string;
  jobId: string;
  employerId: string;

  // AIZC 薪资
  aizcAmount: number;
  aizcTxHash?: string;
  aizcStatus: 'pending' | 'completed' | 'failed';
  aizcPaidAt?: string;

  // 项目代币薪资
  projectTokenAmount: number;
  projectTokenSymbol: string;
  projectTokenContractAddress?: string;

  // 释放信息
  vestingContractAddress?: string;
  vestingTxHash?: string;
  vestingDuration: number;
  vestingStartTime?: string;
  vestingStatus: 'pending' | 'active' | 'completed' | 'early_exit' | 'failed';

  // 统计
  totalVestedAmount: number;
  totalClaimedAmount: number;
  lastClaimAt?: string;

  // 提前退出
  earlyExitAt?: string;
  earlyExitPenaltyBurn?: number;
  earlyExitPenaltyTreasury?: number;
  earlyExitPenaltyMiners?: number;
  earlyExitReason?: string;

  paymentStatus: 'pending' | 'partial' | 'completed' | 'failed';
  metadata?: Record<string, any>;
  createdAt: string;
  updatedAt: string;
}

// ================================================================
// API 客户端类
// ================================================================

export class LinearVestingService {
  /**
   * 获取释放信息
   */
  async getVestingInfo(address: string): Promise<VestingInfo> {
    const response = await apiClient.get<{
      totalAmount: string;
      releasedAmount: string;
      vestedAmount: string;
      claimableAmount: string;
      fullVestTime: string;
    }>(`/talent/vesting/${address}`);

    const totalAmount = parseFloat(response.totalAmount);
    const releasedAmount = parseFloat(response.releasedAmount);
    const vestedAmount = parseFloat(response.vestedAmount);
    const claimableAmount = parseFloat(response.claimableAmount);
    const fullVestTime = parseInt(response.fullVestTime);

    // 计算额外统计信息
    const now = Math.floor(Date.now() / 1000);
    const vestingDuration = 180 * 24 * 60 * 60;  // 180天
    const startTime = fullVestTime - vestingDuration;
    const elapsed = Math.max(0, now - startTime);
    const daysElapsed = Math.floor(elapsed / 86400);
    const daysRemaining = Math.max(0, 180 - daysElapsed);
    const vestingPercentage = Math.min(100, (elapsed / vestingDuration) * 100);

    return {
      recipient: address,
      totalAmount,
      releasedAmount,
      vestedAmount,
      claimableAmount,
      fullVestTime,
      startTime,
      vestingDuration,
      vestingPercentage,
      daysElapsed,
      daysRemaining,
    };
  }

  /**
   * 领取已释放代币
   */
  async claimVested(privateKey: string): Promise<{ txHash: string; amount: number }> {
    const response = await apiClient.post<{ txHash: string; claimedAmount: string }>(
      '/talent/vesting/claim',
      { privateKey }
    );

    return {
      txHash: response.txHash,
      amount: parseFloat(response.claimedAmount),
    };
  }

  /**
   * 提前退出
   */
  async earlyExit(
    privateKey: string,
    treasuryAddress: string,
    minerPoolAddress: string,
    reason?: string
  ): Promise<EarlyExitResult> {
    const response = await apiClient.post<{
      claimedAmount: string;
      burnedAmount: string;
      treasuryAmount: string;
      minerRewardAmount: string;
      txHash: string;
    }>('/talent/vesting/early-exit', {
      privateKey,
      treasuryAddress,
      minerPoolAddress,
      reason,
    });

    return {
      claimedAmount: parseFloat(response.claimedAmount),
      burnedAmount: parseFloat(response.burnedAmount),
      treasuryAmount: parseFloat(response.treasuryAmount),
      minerRewardAmount: parseFloat(response.minerRewardAmount),
      txHash: response.txHash,
    };
  }

  /**
   * 获取领取历史
   */
  async getClaimHistory(candidateId: string): Promise<ClaimHistoryItem[]> {
    const response = await apiClient.get<{ claims: any[] }>(
      `/talent/vesting/claims/${candidateId}`
    );

    return response.claims.map((claim) => ({
      claimId: claim.claim_id,
      amount: parseFloat(claim.claim_amount),
      txHash: claim.tx_hash,
      vestedPercentage: parseFloat(claim.vested_percentage || '0'),
      daysElapsed: claim.days_elapsed || 0,
      timestamp: new Date(claim.created_at).getTime() / 1000,
      status: claim.status,
    }));
  }

  /**
   * 获取薪资支付记录
   */
  async getSalaryPayments(candidateId: string): Promise<SalaryPayment[]> {
    const response = await apiClient.get<{ payments: any[] }>(
      `/talent/salary-payments/${candidateId}`
    );

    return response.payments.map((p) => ({
      paymentId: p.payment_id,
      applicationId: p.application_id,
      candidateId: p.candidate_id,
      jobId: p.job_id,
      employerId: p.employer_id,
      aizcAmount: parseFloat(p.aizc_amount || '0'),
      aizcTxHash: p.aizc_tx_hash,
      aizcStatus: p.aizc_status,
      aizcPaidAt: p.aizc_paid_at,
      projectTokenAmount: parseFloat(p.project_token_amount || '0'),
      projectTokenSymbol: p.project_token_symbol,
      projectTokenContractAddress: p.project_token_contract_address,
      vestingContractAddress: p.vesting_contract_address,
      vestingTxHash: p.vesting_tx_hash,
      vestingDuration: p.vesting_duration || 15552000,
      vestingStartTime: p.vesting_start_time,
      vestingStatus: p.vesting_status,
      totalVestedAmount: parseFloat(p.total_vested_amount || '0'),
      totalClaimedAmount: parseFloat(p.total_claimed_amount || '0'),
      lastClaimAt: p.last_claim_at,
      earlyExitAt: p.early_exit_at,
      earlyExitPenaltyBurn: p.early_exit_penalty_burn
        ? parseFloat(p.early_exit_penalty_burn)
        : undefined,
      earlyExitPenaltyTreasury: p.early_exit_penalty_treasury
        ? parseFloat(p.early_exit_penalty_treasury)
        : undefined,
      earlyExitPenaltyMiners: p.early_exit_penalty_miners
        ? parseFloat(p.early_exit_penalty_miners)
        : undefined,
      earlyExitReason: p.early_exit_reason,
      paymentStatus: p.payment_status,
      metadata: p.metadata,
      createdAt: p.created_at,
      updatedAt: p.updated_at,
    }));
  }
}

// 导出单例实例
export const linearVestingService = new LinearVestingService();

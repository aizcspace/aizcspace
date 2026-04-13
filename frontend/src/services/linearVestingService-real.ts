/**
 * 线性释放服务 - 真实 Aptos 链集成版本
 * 直接调用 Aptos 智能合约
 */

import { Types } from 'aptos';
import {
  aptosClient,
  FUNCTIONS,
  CONTRACT_ADDRESSES,
  toChainAmount,
  fromChainAmount,
} from '@/config/aptos';

// ================================================================
// 类型定义
// ================================================================

export interface VestingInfo {
  recipient: string;
  totalAmount: number;
  releasedAmount: number;
  vestedAmount: number;
  claimableAmount: number;
  fullVestTime: number;
  startTime: number;
  vestingDuration: number;
  vestingPercentage: number;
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
  aizcAmount: number;
  aizcTxHash?: string;
  aizcStatus: 'pending' | 'completed' | 'failed';
  aizcPaidAt?: string;
  projectTokenAmount: number;
  projectTokenSymbol: string;
  projectTokenContractAddress?: string;
  vestingContractAddress?: string;
  vestingTxHash?: string;
  vestingDuration: number;
  vestingStartTime?: string;
  vestingStatus: 'pending' | 'active' | 'completed' | 'early_exit' | 'failed';
  totalVestedAmount: number;
  totalClaimedAmount: number;
  lastClaimAt?: string;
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
// 线性释放服务类（真实合约版本）
// ================================================================

export class LinearVestingService {
  /**
   * 获取释放信息（从链上查询）
   */
  async getVestingInfo(address: string): Promise<VestingInfo | null> {
    try {
      // 调用链上 view 函数
      const result = await aptosClient.view({
        function: FUNCTIONS.GET_VESTING_INFO,
        type_arguments: [],
        arguments: [address],
      });

      // 解析返回值
      // result = [total_amount, released_amount, vested_amount, claimable_amount, full_vest_time]
      if (!result || result.length < 5) {
        return null;
      }

      const totalAmount = fromChainAmount(result[0] as string);
      const releasedAmount = fromChainAmount(result[1] as string);
      const vestedAmount = fromChainAmount(result[2] as string);
      const claimableAmount = fromChainAmount(result[3] as string);
      const fullVestTime = Number(result[4]);

      // 计算额外统计信息
      const now = Math.floor(Date.now() / 1000);
      const vestingDuration = 180 * 24 * 60 * 60; // 180天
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
    } catch (error) {
      console.error('Failed to fetch vesting info from chain:', error);
      // 如果链上没有数据，返回 null
      return null;
    }
  }

  /**
   * 创建释放计划（管理员操作）
   */
  async createVesting(
    signAndSubmitTransaction: (payload: Types.TransactionPayload) => Promise<Types.PendingTransaction>,
    recipientAddress: string,
    amount: number
  ): Promise<{ txHash: string }> {
    const payload: Types.TransactionPayload = {
      type: 'entry_function_payload',
      function: FUNCTIONS.CREATE_VESTING,
      type_arguments: [],
      arguments: [recipientAddress, toChainAmount(amount).toString()],
    } as any;

    const pendingTx = await signAndSubmitTransaction(payload);

    // 等待交易确认
    const tx = await aptosClient.waitForTransaction(pendingTx.hash) as any;

    return {
      txHash: tx.hash,
    };
  }

  /**
   * 领取已释放代币
   */
  async claimVested(
    signAndSubmitTransaction: (payload: Types.TransactionPayload) => Promise<Types.PendingTransaction>
  ): Promise<{ txHash: string; amount: number }> {
    // 先查询可领取金额
    // 注意：这里需要钱包地址，应该从外部传入
    // 暂时先提交交易，合约会自动计算

    const payload: Types.TransactionPayload = {
      type: 'entry_function_payload',
      function: FUNCTIONS.CLAIM_VESTED,
      type_arguments: [],
      arguments: [],
    } as any;

    const pendingTx = await signAndSubmitTransaction(payload);

    // 等待交易确认
    const tx = await aptosClient.waitForTransaction(pendingTx.hash) as any;

    // 从事件中解析领取金额
    let claimedAmount = 0;
    if ('events' in tx && Array.isArray(tx.events)) {
      // 查找 ClaimEvent
      const claimEvent = tx.events.find((e: any) =>
        e.type?.includes('ClaimEvent')
      );
      if (claimEvent && 'data' in claimEvent) {
        const data = claimEvent.data as { amount?: string };
        if (data.amount) {
          claimedAmount = fromChainAmount(data.amount);
        }
      }
    }

    return {
      txHash: tx.hash,
      amount: claimedAmount,
    };
  }

  /**
   * 提前退出
   */
  async earlyExit(
    signAndSubmitTransaction: (payload: Types.TransactionPayload) => Promise<Types.PendingTransaction>,
    treasuryAddress: string = CONTRACT_ADDRESSES.TREASURY,
    minerPoolAddress: string = CONTRACT_ADDRESSES.HONEST_MINER_POOL
  ): Promise<EarlyExitResult> {
    const payload: Types.TransactionPayload = {
      type: 'entry_function_payload',
      function: FUNCTIONS.EARLY_EXIT,
      type_arguments: [],
      arguments: [treasuryAddress, minerPoolAddress],
    } as any;

    const pendingTx = await signAndSubmitTransaction(payload);

    // 等待交易确认
    const tx = await aptosClient.waitForTransaction(pendingTx.hash) as any;

    // 从事件中解析退出详情
    let result: EarlyExitResult = {
      claimedAmount: 0,
      burnedAmount: 0,
      treasuryAmount: 0,
      minerRewardAmount: 0,
      txHash: tx.hash,
    };

    if ('events' in tx && Array.isArray(tx.events)) {
      const exitEvent = tx.events.find((e: any) =>
        e.type?.includes('EarlyExitEvent')
      );
      if (exitEvent && 'data' in exitEvent) {
        const data = exitEvent.data as {
          claimed_amount?: string;
          burned_amount?: string;
          treasury_amount?: string;
          miner_reward_amount?: string;
        };

        result = {
          claimedAmount: data.claimed_amount
            ? fromChainAmount(data.claimed_amount)
            : 0,
          burnedAmount: data.burned_amount
            ? fromChainAmount(data.burned_amount)
            : 0,
          treasuryAmount: data.treasury_amount
            ? fromChainAmount(data.treasury_amount)
            : 0,
          minerRewardAmount: data.miner_reward_amount
            ? fromChainAmount(data.miner_reward_amount)
            : 0,
          txHash: tx.hash,
        };
      }
    }

    return result;
  }

  /**
   * 获取领取历史（从后端API）
   */
  async getClaimHistory(candidateId: string): Promise<ClaimHistoryItem[]> {
    // 这个仍然从后端API获取，因为需要关联候选人ID
    const response = await fetch(`/api/talent/vesting/claims/${candidateId}`);
    const data = await response.json();

    return data.claims.map((claim: any) => ({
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
   * 获取薪资支付记录（从后端API）
   */
  async getSalaryPayments(candidateId: string): Promise<SalaryPayment[]> {
    const response = await fetch(`/api/talent/salary-payments/${candidateId}`);
    const data = await response.json();

    return data.payments.map((p: any) => ({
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

  /**
   * 转账 AIZC 代币
   */
  async transferAIZC(
    signAndSubmitTransaction: (payload: Types.TransactionPayload) => Promise<Types.PendingTransaction>,
    to: string,
    amount: number
  ): Promise<{ txHash: string }> {
    const payload: Types.TransactionPayload = {
      type: 'entry_function_payload',
      function: FUNCTIONS.TRANSFER_AIZC,
      type_arguments: [],
      arguments: [to, toChainAmount(amount).toString()],
    } as any;

    const pendingTx = await signAndSubmitTransaction(payload);

    const tx = await aptosClient.waitForTransaction(pendingTx.hash) as any;

    return {
      txHash: tx.hash,
    };
  }

  /**
   * 获取 AIZC 余额
   */
  async getAIZCBalance(address: string): Promise<number> {
    try {
      const resources = await aptosClient.getAccountResources(address);

      // 查找 AIZC CoinStore
      const aizcStore = resources.find(
        (r) => r.type === `0x1::coin::CoinStore<${CONTRACT_ADDRESSES.AIZC_TOKEN}::aizc_token::AIZC>`
      );

      if (aizcStore && 'data' in aizcStore) {
        const data = aizcStore.data as { coin: { value: string } };
        return fromChainAmount(data.coin.value);
      }

      return 0;
    } catch (error) {
      console.error('Failed to get AIZC balance:', error);
      return 0;
    }
  }
}

// 导出单例实例
export const linearVestingService = new LinearVestingService();

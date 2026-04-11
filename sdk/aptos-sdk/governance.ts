/**
 * GAAS Platform - Aptos SDK 封装
 * Governance (DAO治理) 模块
 *
 * 提供提案创建、投票、执行、委托投票权等功能
 */

import {
  Aptos,
  Account,
} from '@aptos-labs/ts-sdk';
import { WalletService } from './wallet';

// ============================================================================
// 类型定义
// ============================================================================

/**
 * 提案状态
 */
export enum ProposalStatus {
  PENDING = 1,
  ACTIVE = 2,
  PASSED = 3,
  DEFEATED = 4,
  EXECUTED = 5,
  CANCELLED = 6,
}

/**
 * 投票类型
 */
export enum VoteType {
  YES = 1,
  NO = 2,
  ABSTAIN = 3,
}

/**
 * 提案动作
 */
export interface ProposalAction {
  target: string;
  functionName: string;
  args: number[]; // bytes
}

/**
 * 提案
 */
export interface Proposal {
  id: number;
  title: string;
  description: string;
  proposer: string;
  yesVotes: bigint;
  noVotes: bigint;
  abstainVotes: bigint;
  status: ProposalStatus;
  startTime: number;
  endTime: number;
  executionTime: number;
  actions: ProposalAction[];
  createdAt: number;
  totalVotingPower: bigint;
}

/**
 * 提案详情
 */
export interface ProposalDetails extends Proposal {
  approvalRate: number; // 百分比
  quorumReached: boolean;
  canExecute: boolean;
  canVote: boolean;
  timeRemaining: number; // 秒
}

/**
 * 投票记录
 */
export interface VoteRecord {
  proposalId: number;
  voter: string;
  support: VoteType;
  votingPower: bigint;
  timestamp: number;
}

/**
 * DAO配置
 */
export interface DAOConfig {
  minProposalStake: bigint;
  votingPeriod: number;
  timelockPeriod: number;
  quorum: number; // 基点 (如 4000 = 40%)
  approvalThreshold: number; // 基点 (如 5000 = 50%)
}

/**
 * 委托信息
 */
export interface Delegation {
  delegator: string;
  delegatee: string;
  votingPower: bigint;
  delegatedAt: number;
  active: boolean;
}

/**
 * 投票权快照
 */
export interface VotingPowerSnapshot {
  blockHeight: number;
  timestamp: number;
  totalAccounts: number;
}

/**
 * 创建提案参数
 */
export interface CreateProposalParams {
  title: string;
  description: string;
  actions: ProposalAction[];
}

/**
 * 投票参数
 */
export interface VoteParams {
  proposalId: number;
  support: VoteType;
  votingPower: bigint;
}

/**
 * 交易结果
 */
export interface TransactionResult {
  hash: string;
  success: boolean;
  gasUsed?: bigint;
  events?: any[];
}

/**
 * 治理错误类型
 */
export enum GovernanceErrorCode {
  NOT_INITIALIZED = 'NOT_INITIALIZED',
  ALREADY_INITIALIZED = 'ALREADY_INITIALIZED',
  PROPOSAL_NOT_FOUND = 'PROPOSAL_NOT_FOUND',
  ALREADY_VOTED = 'ALREADY_VOTED',
  VOTING_PERIOD_NOT_ACTIVE = 'VOTING_PERIOD_NOT_ACTIVE',
  INSUFFICIENT_STAKE = 'INSUFFICIENT_STAKE',
  NOT_PROPOSER = 'NOT_PROPOSER',
  PROPOSAL_NOT_PASSED = 'PROPOSAL_NOT_PASSED',
  TIMELOCK_NOT_EXPIRED = 'TIMELOCK_NOT_EXPIRED',
  UNAUTHORIZED = 'UNAUTHORIZED',
  INVALID_STATUS = 'INVALID_STATUS',
  INVALID_DELEGATION = 'INVALID_DELEGATION',
  ALREADY_DELEGATED = 'ALREADY_DELEGATED',
  NOT_DELEGATED = 'NOT_DELEGATED',
  SELF_DELEGATION = 'SELF_DELEGATION',
  DELEGATION_CYCLE = 'DELEGATION_CYCLE',
  SNAPSHOT_NOT_FOUND = 'SNAPSHOT_NOT_FOUND',
  INVALID_BLOCK_HEIGHT = 'INVALID_BLOCK_HEIGHT',
  SNAPSHOT_ALREADY_EXISTS = 'SNAPSHOT_ALREADY_EXISTS',
  TRANSACTION_FAILED = 'TRANSACTION_FAILED',
}

/**
 * 治理错误
 */
export class GovernanceError extends Error {
  constructor(
    public code: GovernanceErrorCode,
    message: string,
    public originalError?: any
  ) {
    super(message);
    this.name = 'GovernanceError';
  }
}

// ============================================================================
// 治理服务类
// ============================================================================

export class GovernanceService {
  private walletService: WalletService;
  private aptos: Aptos;
  private contractAddress: string;

  constructor(walletService: WalletService, contractAddress: string) {
    this.walletService = walletService;
    this.aptos = walletService.getClient();
    this.contractAddress = contractAddress;
  }

  // ============================================================================
  // 初始化
  // ============================================================================

  /**
   * 初始化DAO
   * @param admin 管理员账户
   * @param config DAO配置
   * @returns 交易哈希
   */
  async initializeDAO(
    admin: Account,
    config: DAOConfig
  ): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: admin.accountAddress,
        data: {
          function: `${this.contractAddress}::DAO::initialize`,
          typeArguments: [],
          functionArguments: [
            config.minProposalStake.toString(),
            config.votingPeriod.toString(),
            config.timelockPeriod.toString(),
            config.quorum.toString(),
            config.approvalThreshold.toString(),
          ],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: admin,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 初始化投票模块
   * @param admin 管理员账户
   * @returns 交易哈希
   */
  async initializeVoting(admin: Account): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: admin.accountAddress,
        data: {
          function: `${this.contractAddress}::voting::initialize`,
          typeArguments: [],
          functionArguments: [],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: admin,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  // ============================================================================
  // 提案管理
  // ============================================================================

  /**
   * 创建提案
   * @param proposer 提议者账户
   * @param params 提案参数
   * @returns 交易哈希
   */
  async createProposal(
    proposer: Account,
    params: CreateProposalParams
  ): Promise<string> {
    try {
      // 转换actions为合约格式
      const actions = params.actions.map((action) => ({
        target: action.target,
        function_name: action.functionName,
        args: action.args,
      }));

      const transaction = await this.aptos.transaction.build.simple({
        sender: proposer.accountAddress,
        data: {
          function: `${this.contractAddress}::DAO::create_proposal`,
          typeArguments: [],
          functionArguments: [
            params.title,
            params.description,
            actions,
          ],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: proposer,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 投票
   * @param voter 投票者账户
   * @param params 投票参数
   * @returns 交易哈希
   */
  async vote(voter: Account, params: VoteParams): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: voter.accountAddress,
        data: {
          function: `${this.contractAddress}::DAO::vote`,
          typeArguments: [],
          functionArguments: [
            params.proposalId.toString(),
            params.support,
            params.votingPower.toString(),
          ],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: voter,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 执行提案
   * @param executor 执行者账户
   * @param proposalId 提案ID
   * @returns 交易哈希
   */
  async executeProposal(executor: Account, proposalId: number): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: executor.accountAddress,
        data: {
          function: `${this.contractAddress}::DAO::execute_proposal`,
          typeArguments: [],
          functionArguments: [proposalId.toString()],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: executor,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 取消提案
   * @param proposer 提议者账户
   * @param proposalId 提案ID
   * @returns 交易哈希
   */
  async cancelProposal(proposer: Account, proposalId: number): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: proposer.accountAddress,
        data: {
          function: `${this.contractAddress}::DAO::cancel_proposal`,
          typeArguments: [],
          functionArguments: [proposalId.toString()],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: proposer,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  // ============================================================================
  // 委托投票
  // ============================================================================

  /**
   * 委托投票权
   * @param delegator 委托者账户
   * @param delegatee 被委托者地址
   * @param votingPower 投票权数量
   * @returns 交易哈希
   */
  async delegate(
    delegator: Account,
    delegatee: string,
    votingPower: bigint
  ): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: delegator.accountAddress,
        data: {
          function: `${this.contractAddress}::voting::delegate`,
          typeArguments: [],
          functionArguments: [delegatee, votingPower.toString()],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: delegator,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 撤销委托
   * @param delegator 委托者账户
   * @param delegatee 被委托者地址
   * @returns 交易哈希
   */
  async undelegate(
    delegator: Account,
    delegatee: string
  ): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: delegator.accountAddress,
        data: {
          function: `${this.contractAddress}::voting::undelegate`,
          typeArguments: [],
          functionArguments: [delegatee],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: delegator,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 创建投票权快照
   * @param admin 管理员账户
   * @param blockHeight 区块高度
   * @returns 交易哈希
   */
  async createSnapshot(
    admin: Account,
    blockHeight: number
  ): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: admin.accountAddress,
        data: {
          function: `${this.contractAddress}::voting::create_snapshot`,
          typeArguments: [],
          functionArguments: [blockHeight.toString()],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: admin,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  // ============================================================================
  // 查询功能
  // ============================================================================

  /**
   * 获取提案列表
   * @param limit 限制数量
   * @returns 提案列表
   */
  async getProposals(limit: number = 100): Promise<Proposal[]> {
    const proposals: Proposal[] = [];

    try {
      const count = await this.getProposalCount();
      const actualLimit = Math.min(limit, count);

      for (let i = 0; i < actualLimit; i++) {
        try {
          const proposal = await this.getProposal(i);
          proposals.push(proposal);
        } catch (error) {
          // 提案不存在，跳过
          continue;
        }
      }
    } catch (error) {
      // 忽略错误
    }

    return proposals;
  }

  /**
   * 获取提案
   * @param proposalId 提案ID
   * @returns 提案信息
   */
  async getProposal(proposalId: number): Promise<Proposal> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::DAO::get_proposal`,
          typeArguments: [],
          functionArguments: [proposalId.toString()],
        },
      });

      return {
        id: Number(result[0]),
        title: result[1] as string,
        description: result[2] as string,
        proposer: result[3] as string,
        yesVotes: BigInt(result[4] as string),
        noVotes: BigInt(result[5] as string),
        abstainVotes: BigInt(result[6] as string),
        status: Number(result[7]) as ProposalStatus,
        startTime: Number(result[8]),
        endTime: Number(result[9]),
        executionTime: Number(result[10]),
        actions: (result[11] as any[]).map((a) => ({
          target: a.target,
          functionName: a.function_name,
          args: a.args,
        })),
        createdAt: Number(result[12]),
        totalVotingPower: BigInt(result[13] as string),
      };
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取提案详情
   * @param proposalId 提案ID
   * @returns 提案详情
   */
  async getProposalDetails(proposalId: number): Promise<ProposalDetails> {
    const proposal = await this.getProposal(proposalId);
    const config = await this.getDAOConfig();

    const totalVotes = proposal.yesVotes + proposal.noVotes + proposal.abstainVotes;
    const approvalRate =
      totalVotes > BigInt(0)
        ? Number((proposal.yesVotes * BigInt(10000)) / totalVotes) / 100
        : 0;

    const now = Math.floor(Date.now() / 1000);
    const quorumReached =
      totalVotes >= BigInt(config.quorum); // 简化计算，实际需要基于总投票权

    const canExecute =
      proposal.status === ProposalStatus.ACTIVE &&
      now >= proposal.executionTime &&
      approvalRate >= config.approvalThreshold / 100;

    const canVote =
      proposal.status === ProposalStatus.ACTIVE &&
      now >= proposal.startTime &&
      now <= proposal.endTime;

    const timeRemaining = Math.max(0, proposal.endTime - now);

    return {
      ...proposal,
      approvalRate,
      quorumReached,
      canExecute,
      canVote,
      timeRemaining,
    };
  }

  /**
   * 获取提案数量
   * @returns 提案数量
   */
  async getProposalCount(): Promise<number> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::DAO::get_proposal_count`,
          typeArguments: [],
          functionArguments: [],
        },
      });

      return Number(result[0]);
    } catch (error: any) {
      return 0;
    }
  }

  /**
   * 获取DAO配置
   * @returns DAO配置
   */
  async getDAOConfig(): Promise<DAOConfig> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::DAO::get_dao_config`,
          typeArguments: [],
          functionArguments: [],
        },
      });

      return {
        minProposalStake: BigInt(result[0] as string),
        votingPeriod: Number(result[1]),
        timelockPeriod: Number(result[2]),
        quorum: Number(result[3]),
        approvalThreshold: Number(result[4]),
      };
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取委托信息
   * @param delegator 委托者地址
   * @param delegatee 被委托者地址
   * @returns 委托信息
   */
  async getDelegation(
    delegator: string,
    delegatee: string
  ): Promise<Delegation | null> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::voting::get_delegation`,
          typeArguments: [],
          functionArguments: [delegator, delegatee],
        },
      });

      const votingPower = BigInt(result[0] as string);
      if (votingPower === BigInt(0)) {
        return null;
      }

      return {
        delegator,
        delegatee,
        votingPower,
        delegatedAt: Number(result[1]),
        active: result[2] as boolean,
      };
    } catch (error: any) {
      return null;
    }
  }

  /**
   * 获取委托给他人的列表
   * @param account 账户地址
   * @returns 被委托者地址列表
   */
  async getDelegatedTo(account: string): Promise<string[]> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::voting::get_delegated_to`,
          typeArguments: [],
          functionArguments: [account],
        },
      });

      return result[0] as string[];
    } catch (error: any) {
      return [];
    }
  }

  /**
   * 获取委托给该账户的列表
   * @param account 账户地址
   * @returns 委托者地址列表
   */
  async getDelegatedFrom(account: string): Promise<string[]> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::voting::get_delegated_from`,
          typeArguments: [],
          functionArguments: [account],
        },
      });

      return result[0] as string[];
    } catch (error: any) {
      return [];
    }
  }

  /**
   * 计算投票权
   * @param account 账户地址
   * @param basePower 基础投票权
   * @returns 净投票权
   */
  async calculateVotingPower(
    account: string,
    basePower: bigint
  ): Promise<bigint> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::voting::get_net_voting_power`,
          typeArguments: [],
          functionArguments: [account, basePower.toString()],
        },
      });

      return BigInt(result[0] as string);
    } catch (error: any) {
      return basePower;
    }
  }

  /**
   * 获取快照信息
   * @param blockHeight 区块高度
   * @returns 快照信息
   */
  async getSnapshot(blockHeight: number): Promise<VotingPowerSnapshot | null> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::voting::get_snapshot`,
          typeArguments: [],
          functionArguments: [blockHeight.toString()],
        },
      });

      return {
        blockHeight,
        timestamp: Number(result[0]),
        totalAccounts: Number(result[1]),
      };
    } catch (error: any) {
      return null;
    }
  }

  /**
   * 获取快照中的投票权
   * @param account 账户地址
   * @param blockHeight 区块高度
   * @returns 投票权
   */
  async getVotingPowerAtSnapshot(
    account: string,
    blockHeight: number
  ): Promise<bigint> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::voting::get_voting_power_at_snapshot`,
          typeArguments: [],
          functionArguments: [account, blockHeight.toString()],
        },
      });

      return BigInt(result[0] as string);
    } catch (error: any) {
      return BigInt(0);
    }
  }

  /**
   * 获取最新快照区块
   * @returns 区块高度
   */
  async getLatestSnapshotBlock(): Promise<number> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::voting::get_latest_snapshot_block`,
          typeArguments: [],
          functionArguments: [],
        },
      });

      return Number(result[0]);
    } catch (error: any) {
      return 0;
    }
  }

  /**
   * 获取所有快照区块
   * @returns 区块高度列表
   */
  async getAllSnapshotBlocks(): Promise<number[]> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::voting::get_all_snapshot_blocks`,
          typeArguments: [],
          functionArguments: [],
        },
      });

      return (result[0] as string[]).map((b) => Number(b));
    } catch (error: any) {
      return [];
    }
  }

  /**
   * 获取总委托量
   * @returns 总委托投票权
   */
  async getTotalDelegatedPower(): Promise<bigint> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::voting::get_total_delegated_power`,
          typeArguments: [],
          functionArguments: [],
        },
      });

      return BigInt(result[0] as string);
    } catch (error: any) {
      return BigInt(0);
    }
  }

  // ============================================================================
  // 工具方法
  // ============================================================================

  /**
   * 格式化提案状态
   * @param status 状态码
   * @returns 状态名称
   */
  formatProposalStatus(status: ProposalStatus): string {
    switch (status) {
      case ProposalStatus.PENDING:
        return '待开始';
      case ProposalStatus.ACTIVE:
        return '投票中';
      case ProposalStatus.PASSED:
        return '已通过';
      case ProposalStatus.DEFEATED:
        return '被否决';
      case ProposalStatus.EXECUTED:
        return '已执行';
      case ProposalStatus.CANCELLED:
        return '已取消';
      default:
        return '未知';
    }
  }

  /**
   * 格式化投票类型
   * @param type 投票类型
   * @returns 类型名称
   */
  formatVoteType(type: VoteType): string {
    switch (type) {
      case VoteType.YES:
        return '赞成';
      case VoteType.NO:
        return '反对';
      case VoteType.ABSTAIN:
        return '弃权';
      default:
        return '未知';
    }
  }

  /**
   * 检查是否可以投票
   * @param proposal 提案信息
   * @returns 是否可以投票
   */
  canVote(proposal: Proposal): boolean {
    const now = Math.floor(Date.now() / 1000);
    return (
      proposal.status === ProposalStatus.ACTIVE &&
      now >= proposal.startTime &&
      now <= proposal.endTime
    );
  }

  /**
   * 检查是否可以执行
   * @param proposal 提案信息
   * @param config DAO配置
   * @returns 是否可以执行
   */
  canExecute(proposal: Proposal, config: DAOConfig): boolean {
    const now = Math.floor(Date.now() / 1000);

    if (proposal.status !== ProposalStatus.ACTIVE) return false;
    if (now < proposal.executionTime) return false;

    const totalVotes = proposal.yesVotes + proposal.noVotes + proposal.abstainVotes;
    if (totalVotes === BigInt(0)) return false;

    const approvalRate = Number((proposal.yesVotes * BigInt(10000)) / totalVotes);
    return approvalRate >= config.approvalThreshold;
  }

  /**
   * 计算投票结果
   * @param proposal 提案信息
   * @returns 投票结果统计
   */
  calculateVoteResult(proposal: Proposal): {
    totalVotes: bigint;
    approvalRate: number;
    participationRate: number;
  } {
    const totalVotes = proposal.yesVotes + proposal.noVotes + proposal.abstainVotes;

    const approvalRate =
      totalVotes > BigInt(0)
        ? Number((proposal.yesVotes * BigInt(10000)) / totalVotes) / 100
        : 0;

    const participationRate =
      proposal.totalVotingPower > BigInt(0)
        ? Number((totalVotes * BigInt(10000)) / proposal.totalVotingPower) / 100
        : 0;

    return {
      totalVotes,
      approvalRate,
      participationRate,
    };
  }

  /**
   * 格式化时间剩余
   * @param seconds 秒数
   * @returns 格式化后的时间字符串
   */
  formatTimeRemaining(seconds: number): string {
    if (seconds <= 0) return '已结束';

    const days = Math.floor(seconds / (24 * 60 * 60));
    const hours = Math.floor((seconds % (24 * 60 * 60)) / (60 * 60));
    const minutes = Math.floor((seconds % (60 * 60)) / 60);

    const parts: string[] = [];
    if (days > 0) parts.push(`${days}天`);
    if (hours > 0) parts.push(`${hours}小时`);
    if (minutes > 0) parts.push(`${minutes}分钟`);

    return parts.join(' ') || '不到1分钟';
  }

  /**
   * 解析错误
   */
  private parseError(error: any): GovernanceError {
    const message = error?.message || 'Unknown error';

    // 根据错误消息映射错误码
    if (message.includes('E_NOT_INITIALIZED')) {
      return new GovernanceError(
        GovernanceErrorCode.NOT_INITIALIZED,
        'Module not initialized',
        error
      );
    }
    if (message.includes('E_PROPOSAL_NOT_FOUND')) {
      return new GovernanceError(
        GovernanceErrorCode.PROPOSAL_NOT_FOUND,
        'Proposal not found',
        error
      );
    }
    if (message.includes('E_ALREADY_VOTED')) {
      return new GovernanceError(
        GovernanceErrorCode.ALREADY_VOTED,
        'Already voted',
        error
      );
    }
    if (message.includes('E_VOTING_PERIOD_NOT_ACTIVE')) {
      return new GovernanceError(
        GovernanceErrorCode.VOTING_PERIOD_NOT_ACTIVE,
        'Voting period not active',
        error
      );
    }
    if (message.includes('E_INSUFFICIENT_STAKE')) {
      return new GovernanceError(
        GovernanceErrorCode.INSUFFICIENT_STAKE,
        'Insufficient stake',
        error
      );
    }
    if (message.includes('E_NOT_PROPOSER')) {
      return new GovernanceError(
        GovernanceErrorCode.NOT_PROPOSER,
        'Not the proposer',
        error
      );
    }
    if (message.includes('E_PROPOSAL_NOT_PASSED')) {
      return new GovernanceError(
        GovernanceErrorCode.PROPOSAL_NOT_PASSED,
        'Proposal not passed',
        error
      );
    }
    if (message.includes('E_TIMELOCK_NOT_EXPIRED')) {
      return new GovernanceError(
        GovernanceErrorCode.TIMELOCK_NOT_EXPIRED,
        'Timelock not expired',
        error
      );
    }
    if (message.includes('E_SELF_DELEGATION')) {
      return new GovernanceError(
        GovernanceErrorCode.SELF_DELEGATION,
        'Cannot delegate to self',
        error
      );
    }
    if (message.includes('E_DELEGATION_CYCLE')) {
      return new GovernanceError(
        GovernanceErrorCode.DELEGATION_CYCLE,
        'Delegation cycle detected',
        error
      );
    }

    return new GovernanceError(
      GovernanceErrorCode.TRANSACTION_FAILED,
      message,
      error
    );
  }
}

// ============================================================================
// 便捷函数
// ============================================================================

/**
 * 创建治理服务实例
 */
export function createGovernanceService(
  walletService: WalletService,
  contractAddress: string
): GovernanceService {
  return new GovernanceService(walletService, contractAddress);
}

// 导出类型
export type {
  Proposal,
  ProposalDetails,
  ProposalAction,
  VoteRecord,
  DAOConfig,
  Delegation,
  VotingPowerSnapshot,
  CreateProposalParams,
  VoteParams,
  TransactionResult,
};

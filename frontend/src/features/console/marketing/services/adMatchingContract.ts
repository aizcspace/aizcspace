/**
 * Ad Matching Contract Service
 * 广告撮合引擎合约交互服务
 *
 * 与以下合约交互:
 * - AdMatching.move (主合约)
 * - agent_identity.move (AGENT身份验证)
 * - AIZC.move / AIT.move (代币支付)
 *
 * 核心业务:
 * 1. 广告主创建活动与广告
 * 2. 广告展示/点击/转化记录
 * 3. 用户奖励累积与提现
 * 4. 收益分配: 90%用户 / 10%平台
 */

import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

// 合约地址配置
const CONTRACT_ADDRESS = import.meta.env.VITE_AD_MATCHING_ADDRESS || AIZC_ADMIN_ADDRESS;
const MODULE_AD_MATCHING = 'AdMatching';

// ========== 类型定义 ==========

export interface AdCampaign {
  id: number;
  advertiserAgentId: number;
  advertiserAddr: string;
  name: string;
  totalBudget: number;
  dailyBudget: number;
  spent: number;
  tokenType: TokenType;
  startTime: number;
  endTime: number;
  goal: CampaignGoal;
  status: CampaignStatus;
  impressions: number;
  clicks: number;
  conversions: number;
  createdAt: number;
  updatedAt: number;
}

export interface Advertisement {
  id: number;
  campaignId: number;
  advertiserAgentId: number;
  title: string;
  description: string;
  creativeHash: Uint8Array;
  landingUrlHash: Uint8Array;
  bidType: BidType;
  bidPrice: number;
  status: AdStatus;
  targetingHash: Uint8Array;
  createdAt: number;
  updatedAt: number;
}

export interface AdImpression {
  id: number;
  adId: number;
  campaignId: number;
  userAgentId: number;
  userAddr: string;
  advertiserAgentId: number;
  bidPrice: number;
  tokenType: TokenType;
  userReward: number;
  platformFee: number;
  timestamp: number;
  isClicked: boolean;
  isConverted: boolean;
}

export interface UserRewardAccount {
  userAgentId: number;
  userAddr: string;
  totalEarned: number;
  totalClaimed: number;
  pendingClaim: number;
  impressionCount: number;
  clickCount: number;
  conversionCount: number;
  lastClaimTime: number;
}

export interface AdvertiserBalance {
  advertiserAgentId: number;
  balance: number;
  lockedBudget: number;
}

// ========== 枚举类型 ==========

export enum TokenType {
  AIZC = 1,
  AIT = 2,
}

export enum CampaignGoal {
  BRAND = 1,
  TRAFFIC = 2,
  CONVERSION = 3,
}

export enum CampaignStatus {
  PENDING = 0,
  ACTIVE = 1,
  PAUSED = 2,
  COMPLETED = 3,
  CANCELLED = 4,
}

export enum AdStatus {
  PENDING = 0,
  ACTIVE = 1,
  PAUSED = 2,
}

export enum BidType {
  CPM = 1,
  CPC = 2,
  CPA = 3,
}

// ========== 常量 ==========

export const USER_REWARD_RATE = 9000; // 90%
export const PLATFORM_FEE_RATE = 1000; // 10%
export const FEE_DENOMINATOR = 10000;

// ========== 辅助函数 ==========

function isContractAvailable(): boolean {
  return CONTRACT_ADDRESS && CONTRACT_ADDRESS !== '0x1' && CONTRACT_ADDRESS.startsWith('0x');
}

function getFunctionPath(func: string): `${string}::${string}::${string}` {
  return `${CONTRACT_ADDRESS}::${MODULE_AD_MATCHING}::${func}` as `${string}::${string}::${string}`;
}

// ========== 写操作 (构建交易) ==========

/**
 * 广告主充值预算
 */
export async function advertiserDeposit(
  account: { address: string },
  advertiserAgentId: number,
  amount: number,
  tokenType: TokenType
) {
  if (!isContractAvailable()) {
    throw new Error('AdMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath('advertiser_deposit'),
      functionArguments: [advertiserAgentId, Math.floor(amount), tokenType],
    },
  });
}

/**
 * 创建广告活动
 */
export async function createCampaign(
  account: { address: string },
  advertiserAgentId: number,
  name: string,
  totalBudget: number,
  dailyBudget: number,
  tokenType: TokenType,
  startTime: number,
  endTime: number,
  goal: CampaignGoal
) {
  if (!isContractAvailable()) {
    throw new Error('AdMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath('create_campaign'),
      functionArguments: [
        advertiserAgentId,
        name,
        Math.floor(totalBudget),
        Math.floor(dailyBudget),
        tokenType,
        startTime,
        endTime,
        goal,
      ],
    },
  });
}

/**
 * 创建广告
 */
export async function createAd(
  account: { address: string },
  campaignId: number,
  advertiserAgentId: number,
  title: string,
  description: string,
  creativeHash: Uint8Array,
  landingUrlHash: Uint8Array,
  bidType: BidType,
  bidPrice: number,
  targetingHash: Uint8Array
) {
  if (!isContractAvailable()) {
    throw new Error('AdMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath('create_ad'),
      functionArguments: [
        campaignId,
        advertiserAgentId,
        title,
        description,
        Array.from(creativeHash),
        Array.from(landingUrlHash),
        bidType,
        Math.floor(bidPrice),
        Array.from(targetingHash),
      ],
    },
  });
}

/**
 * 记录广告展示 (平台调用)
 */
export async function recordImpression(
  account: { address: string },
  adId: number,
  userAgentId: number,
  userAddr: string
) {
  if (!isContractAvailable()) {
    throw new Error('AdMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath('record_impression'),
      functionArguments: [adId, userAgentId, userAddr],
    },
  });
}

/**
 * 记录广告点击
 */
export async function recordClick(
  account: { address: string },
  impressionId: number
) {
  if (!isContractAvailable()) {
    throw new Error('AdMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath('record_click'),
      functionArguments: [impressionId],
    },
  });
}

/**
 * 记录广告转化
 */
export async function recordConversion(
  account: { address: string },
  impressionId: number
) {
  if (!isContractAvailable()) {
    throw new Error('AdMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath('record_conversion'),
      functionArguments: [impressionId],
    },
  });
}

/**
 * 用户领取奖励
 */
export async function claimReward(
  account: { address: string },
  userAgentId: number
) {
  if (!isContractAvailable()) {
    throw new Error('AdMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath('claim_reward'),
      functionArguments: [userAgentId],
    },
  });
}

// ========== 读操作 (View 函数) ==========

/**
 * 获取广告活动
 */
export async function getCampaign(campaignId: number): Promise<AdCampaign | null> {
  if (!isContractAvailable()) return null;

  try {
    const [
      id,
      advertiserAgentId,
      advertiserAddr,
      name,
      totalBudget,
      dailyBudget,
      spent,
      tokenType,
      startTime,
      endTime,
      goal,
      status,
      impressions,
      clicks,
      conversions,
      createdAt,
      updatedAt,
    ] = await aptosClient.view({
      payload: {
        function: getFunctionPath('get_campaign'),
        functionArguments: [campaignId],
      },
    });

    return {
      id: Number(id),
      advertiserAgentId: Number(advertiserAgentId),
      advertiserAddr: String(advertiserAddr),
      name: String(name),
      totalBudget: Number(totalBudget),
      dailyBudget: Number(dailyBudget),
      spent: Number(spent),
      tokenType: Number(tokenType) as TokenType,
      startTime: Number(startTime),
      endTime: Number(endTime),
      goal: Number(goal) as CampaignGoal,
      status: Number(status) as CampaignStatus,
      impressions: Number(impressions),
      clicks: Number(clicks),
      conversions: Number(conversions),
      createdAt: Number(createdAt),
      updatedAt: Number(updatedAt),
    };
  } catch (error) {
    console.error('Failed to get campaign:', error);
    return null;
  }
}

/**
 * 获取广告
 */
export async function getAd(adId: number): Promise<Advertisement | null> {
  if (!isContractAvailable()) return null;

  try {
    const [
      id,
      campaignId,
      advertiserAgentId,
      title,
      description,
      creativeHash,
      landingUrlHash,
      bidType,
      bidPrice,
      status,
      targetingHash,
      createdAt,
      updatedAt,
    ] = await aptosClient.view({
      payload: {
        function: getFunctionPath('get_ad'),
        functionArguments: [adId],
      },
    });

    return {
      id: Number(id),
      campaignId: Number(campaignId),
      advertiserAgentId: Number(advertiserAgentId),
      title: String(title),
      description: String(description),
      creativeHash: new Uint8Array(creativeHash as number[]),
      landingUrlHash: new Uint8Array(landingUrlHash as number[]),
      bidType: Number(bidType) as BidType,
      bidPrice: Number(bidPrice),
      status: Number(status) as AdStatus,
      targetingHash: new Uint8Array(targetingHash as number[]),
      createdAt: Number(createdAt),
      updatedAt: Number(updatedAt),
    };
  } catch (error) {
    console.error('Failed to get ad:', error);
    return null;
  }
}

/**
 * 获取用户奖励账户
 */
export async function getUserReward(userAgentId: number): Promise<UserRewardAccount | null> {
  if (!isContractAvailable()) return null;

  try {
    const [
      userAgentId_,
      userAddr,
      totalEarned,
      totalClaimed,
      pendingClaim,
      impressionCount,
      clickCount,
      conversionCount,
      lastClaimTime,
    ] = await aptosClient.view({
      payload: {
        function: getFunctionPath('get_user_reward'),
        functionArguments: [userAgentId],
      },
    });

    return {
      userAgentId: Number(userAgentId_),
      userAddr: String(userAddr),
      totalEarned: Number(totalEarned),
      totalClaimed: Number(totalClaimed),
      pendingClaim: Number(pendingClaim),
      impressionCount: Number(impressionCount),
      clickCount: Number(clickCount),
      conversionCount: Number(conversionCount),
      lastClaimTime: Number(lastClaimTime),
    };
  } catch (error) {
    console.error('Failed to get user reward:', error);
    return null;
  }
}

/**
 * 获取广告主余额
 */
export async function getAdvertiserBalance(
  advertiserAgentId: number
): Promise<AdvertiserBalance | null> {
  if (!isContractAvailable()) return null;

  try {
    const [advertiserAgentId_, balance, lockedBudget] = await aptosClient.view({
      payload: {
        function: getFunctionPath('get_advertiser_balance'),
        functionArguments: [advertiserAgentId],
      },
    });

    return {
      advertiserAgentId: Number(advertiserAgentId_),
      balance: Number(balance),
      lockedBudget: Number(lockedBudget),
    };
  } catch (error) {
    console.error('Failed to get advertiser balance:', error);
    return null;
  }
}

/**
 * 计算收益分配
 */
export async function calculateReward(
  bidPrice: number,
  bidType: BidType
): Promise<{ userReward: number; platformFee: number }> {
  if (!isContractAvailable()) {
    // 前端降级计算
    const cost = bidType === BidType.CPM ? bidPrice / 1000 : bidPrice;
    const userReward = Math.floor((cost * USER_REWARD_RATE) / FEE_DENOMINATOR);
    const platformFee = Math.floor(cost - userReward);
    return { userReward, platformFee };
  }

  try {
    const [userReward, platformFee] = await aptosClient.view({
      payload: {
        function: getFunctionPath('calculate_reward'),
        functionArguments: [Math.floor(bidPrice), bidType],
      },
    });

    return {
      userReward: Number(userReward),
      platformFee: Number(platformFee),
    };
  } catch (error) {
    console.error('Failed to calculate reward:', error);
    const cost = bidType === BidType.CPM ? bidPrice / 1000 : bidPrice;
    const userReward = Math.floor((cost * USER_REWARD_RATE) / FEE_DENOMINATOR);
    const platformFee = Math.floor(cost - userReward);
    return { userReward, platformFee };
  }
}

// ========== 模拟数据生成器 (用于开发和测试) ==========

export function generateMockCampaign(): AdCampaign {
  const goals = [CampaignGoal.BRAND, CampaignGoal.TRAFFIC, CampaignGoal.CONVERSION];
  const statuses = [CampaignStatus.ACTIVE, CampaignStatus.PAUSED, CampaignStatus.COMPLETED];

  return {
    id: Date.now(),
    advertiserAgentId: Math.floor(Math.random() * 1000),
    advertiserAddr: '0x' + Math.random().toString(16).substring(2, 42),
    name: ['夏季促销', '新品发布', '品牌推广', '节日活动'][Math.floor(Math.random() * 4)],
    totalBudget: Math.floor(Math.random() * 100000) + 10000,
    dailyBudget: Math.floor(Math.random() * 10000) + 1000,
    spent: Math.floor(Math.random() * 50000),
    tokenType: TokenType.AIZC,
    startTime: Math.floor(Date.now() / 1000) - 7 * 86400,
    endTime: Math.floor(Date.now() / 1000) + 23 * 86400,
    goal: goals[Math.floor(Math.random() * goals.length)],
    status: statuses[Math.floor(Math.random() * statuses.length)],
    impressions: Math.floor(Math.random() * 1000000),
    clicks: Math.floor(Math.random() * 50000),
    conversions: Math.floor(Math.random() * 5000),
    createdAt: Math.floor(Date.now() / 1000) - 30 * 86400,
    updatedAt: Math.floor(Date.now() / 1000),
  };
}

export function generateMockAd(campaignId?: number): Advertisement {
  const bidTypes = [BidType.CPM, BidType.CPC, BidType.CPA];
  const bidType = bidTypes[Math.floor(Math.random() * bidTypes.length)];

  let bidPrice = 0;
  switch (bidType) {
    case BidType.CPM:
      bidPrice = Math.floor(Math.random() * 100) + 10;
      break;
    case BidType.CPC:
      bidPrice = Math.floor(Math.random() * 10) + 1;
      break;
    case BidType.CPA:
      bidPrice = Math.floor(Math.random() * 100) + 50;
      break;
  }

  return {
    id: Date.now(),
    campaignId: campaignId || Math.floor(Math.random() * 100),
    advertiserAgentId: Math.floor(Math.random() * 1000),
    title: ['限时优惠', '新品上市', '全场包邮', '买一送一'][Math.floor(Math.random() * 4)],
    description: '优质产品，值得信赖',
    creativeHash: new Uint8Array(32),
    landingUrlHash: new Uint8Array(32),
    bidType,
    bidPrice,
    status: AdStatus.ACTIVE,
    targetingHash: new Uint8Array(32),
    createdAt: Math.floor(Date.now() / 1000),
    updatedAt: Math.floor(Date.now() / 1000),
  };
}

export function generateMockUserRewardAccount(userAgentId?: number): UserRewardAccount {
  const totalEarned = Math.floor(Math.random() * 10000) + 1000;
  const totalClaimed = Math.floor(totalEarned * 0.6);

  return {
    userAgentId: userAgentId || Math.floor(Math.random() * 1000),
    userAddr: '0x' + Math.random().toString(16).substring(2, 42),
    totalEarned,
    totalClaimed,
    pendingClaim: totalEarned - totalClaimed,
    impressionCount: Math.floor(Math.random() * 1000),
    clickCount: Math.floor(Math.random() * 100),
    conversionCount: Math.floor(Math.random() * 10),
    lastClaimTime: Math.floor(Date.now() / 1000) - 7 * 86400,
  };
}

// ========== 工具函数 ==========

export function formatBidType(bidType: BidType): string {
  const map: Record<BidType, string> = {
    [BidType.CPM]: 'CPM (每千次展示)',
    [BidType.CPC]: 'CPC (每次点击)',
    [BidType.CPA]: 'CPA (每次转化)',
  };
  return map[bidType] || '未知';
}

export function formatCampaignGoal(goal: CampaignGoal): string {
  const map: Record<CampaignGoal, string> = {
    [CampaignGoal.BRAND]: '品牌曝光',
    [CampaignGoal.TRAFFIC]: '流量获取',
    [CampaignGoal.CONVERSION]: '转化效果',
  };
  return map[goal] || '未知';
}

export function formatCampaignStatus(status: CampaignStatus): string {
  const map: Record<CampaignStatus, string> = {
    [CampaignStatus.PENDING]: '待审核',
    [CampaignStatus.ACTIVE]: '投放中',
    [CampaignStatus.PAUSED]: '已暂停',
    [CampaignStatus.COMPLETED]: '已完成',
    [CampaignStatus.CANCELLED]: '已取消',
  };
  return map[status] || '未知';
}

export function calculateUserReward(bidPrice: number, bidType: BidType): number {
  const cost = bidType === BidType.CPM ? bidPrice / 1000 : bidPrice;
  return Math.floor((cost * USER_REWARD_RATE) / FEE_DENOMINATOR);
}

export function formatAmount(amount: number, decimals: number = 8): string {
  return (amount / Math.pow(10, decimals)).toFixed(2);
}

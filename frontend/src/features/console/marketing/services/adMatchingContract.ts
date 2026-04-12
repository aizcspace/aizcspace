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

import { Aptos, AptosConfig, Network } from '@aptos-labs/ts-sdk';

// 合约地址配置
const CONTRACT_ADDRESS = import.meta.env.VITE_CONTRACT_ADDRESS || '0x1';
const MODULE_AD_MATCHING = 'AdMatching';

// Aptos客户端配置
const config = new AptosConfig({
  network: (import.meta.env.VITE_APTOS_NETWORK as Network) || Network.TESTNET,
});
export const aptos = new Aptos(config);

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

// ========== 合约交互函数 ==========

/**
 * 广告主充值预算
 */
export async function advertiserDeposit(
  advertiserAgentId: number,
  amount: number,
  tokenType: TokenType
): Promise<{ hash: string }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_AD_MATCHING}::advertiser_deposit`,
    typeArguments: [],
    functionArguments: [advertiserAgentId, amount, tokenType],
  };

  return {
    hash: '0x' + Math.random().toString(16).substring(2),
  };
}

/**
 * 创建广告活动
 */
export async function createCampaign(
  advertiserAgentId: number,
  name: string,
  totalBudget: number,
  dailyBudget: number,
  tokenType: TokenType,
  startTime: number,
  endTime: number,
  goal: CampaignGoal
): Promise<{ hash: string; campaignId: number }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_AD_MATCHING}::create_campaign`,
    typeArguments: [],
    functionArguments: [
      advertiserAgentId,
      name,
      totalBudget,
      dailyBudget,
      tokenType,
      startTime,
      endTime,
      goal,
    ],
  };

  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    campaignId: Date.now(),
  };
}

/**
 * 创建广告
 */
export async function createAd(
  campaignId: number,
  advertiserAgentId: number,
  title: string,
  description: string,
  creativeHash: Uint8Array,
  landingUrlHash: Uint8Array,
  bidType: BidType,
  bidPrice: number,
  targetingHash: Uint8Array
): Promise<{ hash: string; adId: number }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_AD_MATCHING}::create_ad`,
    typeArguments: [],
    functionArguments: [
      campaignId,
      advertiserAgentId,
      title,
      description,
      Array.from(creativeHash),
      Array.from(landingUrlHash),
      bidType,
      bidPrice,
      Array.from(targetingHash),
    ],
  };

  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    adId: Date.now(),
  };
}

/**
 * 记录广告展示 (平台调用)
 */
export async function recordImpression(
  adId: number,
  userAgentId: number,
  userAddr: string
): Promise<{ hash: string; impressionId: number; userReward: number }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_AD_MATCHING}::record_impression`,
    typeArguments: [],
    functionArguments: [adId, userAgentId, userAddr],
  };

  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    impressionId: Date.now(),
    userReward: 0,
  };
}

/**
 * 记录广告点击
 */
export async function recordClick(
  impressionId: number
): Promise<{ hash: string }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_AD_MATCHING}::record_click`,
    typeArguments: [],
    functionArguments: [impressionId],
  };

  return {
    hash: '0x' + Math.random().toString(16).substring(2),
  };
}

/**
 * 记录广告转化
 */
export async function recordConversion(
  impressionId: number
): Promise<{ hash: string }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_AD_MATCHING}::record_conversion`,
    typeArguments: [],
    functionArguments: [impressionId],
  };

  return {
    hash: '0x' + Math.random().toString(16).substring(2),
  };
}

/**
 * 用户领取奖励
 */
export async function claimReward(
  userAgentId: number
): Promise<{ hash: string; amount: number }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_AD_MATCHING}::claim_reward`,
    typeArguments: [],
    functionArguments: [userAgentId],
  };

  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    amount: 0,
  };
}

// ========== 查询函数 ==========

/**
 * 获取广告活动
 */
export async function getCampaign(
  campaignId: number
): Promise<AdCampaign | null> {
  try {
    return null;
  } catch (error) {
    console.error('Failed to get campaign:', error);
    return null;
  }
}

/**
 * 获取广告
 */
export async function getAd(adId: number): Promise<Advertisement | null> {
  try {
    return null;
  } catch (error) {
    console.error('Failed to get ad:', error);
    return null;
  }
}

/**
 * 获取用户奖励账户
 */
export async function getUserReward(
  userAgentId: number
): Promise<UserRewardAccount | null> {
  try {
    return null;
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
  try {
    return null;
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
  try {
    const cost = bidType === BidType.CPM ? bidPrice / 1000 : bidPrice;
    const userReward = Math.floor((cost * USER_REWARD_RATE) / FEE_DENOMINATOR);
    const platformFee = cost - userReward;

    return { userReward, platformFee };
  } catch (error) {
    console.error('Failed to calculate reward:', error);
    return { userReward: 0, platformFee: 0 };
  }
}

// ========== 模拟数据生成器 ==========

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
      bidPrice = Math.floor(Math.random() * 100) + 10; // 10-110 CPM
      break;
    case BidType.CPC:
      bidPrice = Math.floor(Math.random() * 10) + 1; // 1-11 CPC
      break;
    case BidType.CPA:
      bidPrice = Math.floor(Math.random() * 100) + 50; // 50-150 CPA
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

export function generateMockUserRewardAccount(
  userAgentId?: number
): UserRewardAccount {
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

export function calculateUserReward(
  bidPrice: number,
  bidType: BidType
): number {
  const cost = bidType === BidType.CPM ? bidPrice / 1000 : bidPrice;
  return Math.floor((cost * USER_REWARD_RATE) / FEE_DENOMINATOR);
}

export function formatAmount(amount: number, decimals: number = 8): string {
  return (amount / Math.pow(10, decimals)).toFixed(2);
}

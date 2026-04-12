/**
 * Supply-Demand Matching Contract Service
 * 供需撮合合约交互服务
 *
 * 与以下合约交互:
 * - SupplyDemandMatching.move
 * - C2MEscrow.move
 * - agent_identity.move
 * - Federated.move
 */

import { Aptos, AptosConfig, Network } from '@aptos-labs/ts-sdk';

// 合约地址配置
const CONTRACT_ADDRESS = import.meta.env.VITE_CONTRACT_ADDRESS || '0x1';
const MODULE_SUPPLY_DEMAND = 'SupplyDemandMatching';
const MODULE_C2M_ESCROW = 'C2MEscrow';
const MODULE_AGENT_IDENTITY = 'x402_agent_identity';
const MODULE_FEDERATED = 'Federated';

// Aptos客户端配置
const config = new AptosConfig({
  network: (import.meta.env.VITE_APTOS_NETWORK as Network) || Network.TESTNET,
});
export const aptos = new Aptos(config);

// ========== 类型定义 ==========

export interface DemandSignal {
  id: number;
  consumerAgentId: number;
  consumerAddr: string;
  federatedTaskId: number;
  category: string;
  description: string;
  specifications: Uint8Array;
  estimatedAmount: number;
  deadline: number;
  status: DemandStatus;
  createdAt: number;
  matchedFactoryAgentId: number;
  escrowId: number;
}

export interface CapacityOffer {
  id: number;
  factoryAgentId: number;
  factoryAddr: string;
  category: string;
  capabilities: string[];
  minOrderAmount: number;
  maxOrderAmount: number;
  leadTimeDays: number;
  reputationThreshold: number;
  isActive: boolean;
  createdAt: number;
  updatedAt: number;
}

export interface SupplyDemandMatch {
  id: number;
  demandId: number;
  capacityId: number;
  consumerAgentId: number;
  factoryAgentId: number;
  proposedPrice: number;
  proposedDeliveryDate: number;
  negotiatedPrice: number;
  negotiatedDeliveryDate: number;
  status: MatchStatus;
  createdAt: number;
  negotiatedAt: number;
  confirmedAt: number;
  expiresAt: number;
}

export interface C2MOrder {
  id: number;
  demandId: number;
  matchId: number;
  consumerAgentId: number;
  factoryAgentId: number;
  consumerAddr: string;
  factoryAddr: string;
  totalAmount: number;
  escrowId: number;
  status: OrderStatus;
  milestones: ProductionMilestone[];
  currentMilestoneIndex: number;
  createdAt: number;
  productionStartedAt: number;
  completedAt: number;
  rating: number;
  review: string;
}

export interface ProductionMilestone {
  id: number;
  name: string;
  description: string;
  paymentPercentage: number;
  status: MilestoneStatus;
  dueDate: number;
  completedAt: number;
  proofHash: Uint8Array;
}

export interface C2MEscrowTransaction {
  id: number;
  baseEscrowId: number;
  buyer: string;
  seller: string;
  totalAmount: number;
  tokenType: TokenType;
  status: EscrowStatus;
  milestones: Milestone[];
  currentMilestoneIndex: number;
  releasedAmount: number;
  createdAt: number;
  shippedAt: number;
  deliveredAt: number;
  completedAt: number;
  orderDetails: string;
  shippingInfoHash: Uint8Array;
}

export interface Milestone {
  id: number;
  name: string;
  description: string;
  paymentPercentage: number;
  status: number;
  dueDate: number;
  completedAt: number;
  paymentReleasedAt: number;
  proofHash: Uint8Array;
  disputePeriodEnd: number;
}

export interface FactoryAgent {
  agentId: number;
  owner: string;
  agentHash: Uint8Array;
  name: string;
  description: string;
  endpoint: string;
  capabilities: string[];
  reputationScore: number;
  trustScore: number;
  transactionCount: number;
  isActive: boolean;
}

// ========== 枚举类型 ==========

export enum DemandStatus {
  PENDING = 0,
  MATCHING = 1,
  NEGOTIATING = 2,
  CONFIRMED = 3,
  PRODUCING = 4,
  COMPLETED = 5,
  CANCELLED = 6,
}

export enum MatchStatus {
  PROPOSED = 0,
  NEGOTIATING = 1,
  ACCEPTED = 2,
  REJECTED = 3,
  EXPIRED = 4,
}

export enum OrderStatus {
  PENDING = 0,
  FUNDED = 1,
  IN_PRODUCTION = 2,
  SHIPPED = 3,
  DELIVERED = 4,
  COMPLETED = 5,
  DISPUTED = 6,
  REFUNDED = 7,
}

export enum MilestoneStatus {
  PENDING = 0,
  COMPLETED = 1,
  PAYMENT_RELEASED = 2,
  DISPUTED = 3,
}

export enum EscrowStatus {
  PENDING = 0,
  FUNDED = 1,
  IN_PRODUCTION = 2,
  SHIPPED = 3,
  DELIVERED = 4,
  COMPLETED = 5,
  DISPUTED = 6,
  REFUNDED = 7,
}

export enum TokenType {
  AIZC = 1,
  AIT = 2,
}

// ========== 合约交互函数 ==========

/**
 * 发布需求信号
 */
export async function publishDemand(
  consumerAgentId: number,
  federatedTaskId: number,
  category: string,
  description: string,
  specifications: Uint8Array,
  estimatedAmount: number,
  deadline: number
): Promise<{ hash: string; demandId: number }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_SUPPLY_DEMAND}::publish_demand`,
    typeArguments: [],
    functionArguments: [
      consumerAgentId,
      federatedTaskId,
      category,
      description,
      Array.from(specifications),
      estimatedAmount,
      deadline,
    ],
  };

  // 返回模拟数据，实际使用时需要连接钱包签名
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    demandId: Date.now(),
  };
}

/**
 * 发布产能供给
 */
export async function publishCapacity(
  factoryAgentId: number,
  category: string,
  capabilities: string[],
  minOrderAmount: number,
  maxOrderAmount: number,
  leadTimeDays: number,
  reputationThreshold: number
): Promise<{ hash: string; capacityId: number }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_SUPPLY_DEMAND}::publish_capacity`,
    typeArguments: [],
    functionArguments: [
      factoryAgentId,
      category,
      capabilities,
      minOrderAmount,
      maxOrderAmount,
      leadTimeDays,
      reputationThreshold,
    ],
  };

  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    capacityId: Date.now(),
  };
}

/**
 * 提出匹配意向
 */
export async function proposeMatch(
  demandId: number,
  factoryAgentId: number,
  proposedPrice: number,
  proposedDeliveryDate: number,
  validityDays: number
): Promise<{ hash: string; matchId: number }> {
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    matchId: Date.now(),
  };
}

/**
 * 协商匹配
 */
export async function negotiateMatch(
  matchId: number,
  newPrice: number,
  newDeliveryDate: number
): Promise<{ hash: string }> {
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
  };
}

/**
 * 确认匹配并创建订单
 */
export async function confirmMatchAndCreateOrder(
  matchId: number,
  milestoneNames: string[],
  milestoneDescriptions: string[],
  milestonePercentages: number[],
  milestoneDueDates: number[]
): Promise<{ hash: string; orderId: number }> {
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    orderId: Date.now(),
  };
}

/**
 * 创建C2M担保交易
 */
export async function createC2MEscrow(
  seller: string,
  totalAmount: number,
  tokenType: TokenType,
  orderDetails: string,
  milestoneNames: string[],
  milestoneDescriptions: string[],
  milestonePercentages: number[],
  milestoneDueDates: number[]
): Promise<{ hash: string; escrowId: number }> {
  const payload = {
    function: `${CONTRACT_ADDRESS}::${MODULE_C2M_ESCROW}::create_c2m_escrow`,
    typeArguments: [],
    functionArguments: [
      seller,
      totalAmount,
      tokenType,
      orderDetails,
      milestoneNames,
      milestoneDescriptions,
      milestonePercentages,
      milestoneDueDates,
    ],
  };

  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    escrowId: Date.now(),
  };
}

/**
 * 充值C2M托管资金
 */
export async function fundC2MEscrow(escrowId: number): Promise<{ hash: string }> {
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
  };
}

/**
 * 完成里程碑
 */
export async function completeMilestone(
  escrowId: number,
  milestoneId: number,
  proofHash: Uint8Array
): Promise<{ hash: string }> {
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
  };
}

/**
 * 确认里程碑并释放支付
 */
export async function confirmMilestoneAndRelease(
  escrowId: number,
  milestoneId: number
): Promise<{ hash: string; releasedAmount: number }> {
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
    releasedAmount: 0,
  };
}

/**
 * 标记发货
 */
export async function markShipped(
  escrowId: number,
  shippingInfoHash: Uint8Array
): Promise<{ hash: string }> {
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
  };
}

/**
 * 标记送达
 */
export async function markDelivered(escrowId: number): Promise<{ hash: string }> {
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
  };
}

/**
 * 确认收货并完成订单
 */
export async function confirmReceiptAndComplete(
  escrowId: number
): Promise<{ hash: string }> {
  return {
    hash: '0x' + Math.random().toString(16).substring(2),
  };
}

// ========== 查询函数 ==========

/**
 * 获取需求信号
 */
export async function getDemand(demandId: number): Promise<DemandSignal | null> {
  try {
    // 实际实现应调用合约view函数
    return null;
  } catch (error) {
    console.error('Failed to get demand:', error);
    return null;
  }
}

/**
 * 获取产能供给
 */
export async function getCapacity(capacityId: number): Promise<CapacityOffer | null> {
  try {
    return null;
  } catch (error) {
    console.error('Failed to get capacity:', error);
    return null;
  }
}

/**
 * 获取匹配记录
 */
export async function getMatch(matchId: number): Promise<SupplyDemandMatch | null> {
  try {
    return null;
  } catch (error) {
    console.error('Failed to get match:', error);
    return null;
  }
}

/**
 * 获取订单
 */
export async function getOrder(orderId: number): Promise<C2MOrder | null> {
  try {
    return null;
  } catch (error) {
    console.error('Failed to get order:', error);
    return null;
  }
}

/**
 * 获取C2M托管交易
 */
export async function getC2MEscrow(escrowId: number): Promise<C2MEscrowTransaction | null> {
  try {
    return null;
  } catch (error) {
    console.error('Failed to get C2M escrow:', error);
    return null;
  }
}

/**
 * 获取分类下的需求列表
 */
export async function getDemandsByCategory(category: string): Promise<number[]> {
  try {
    return [];
  } catch (error) {
    console.error('Failed to get demands by category:', error);
    return [];
  }
}

/**
 * 获取订单进度
 */
export async function getOrderProgress(orderId: number): Promise<{
  currentMilestone: number;
  completedMilestones: number;
  totalMilestones: number;
  releasedAmount: number;
}> {
  try {
    return {
      currentMilestone: 0,
      completedMilestones: 0,
      totalMilestones: 0,
      releasedAmount: 0,
    };
  } catch (error) {
    console.error('Failed to get order progress:', error);
    return {
      currentMilestone: 0,
      completedMilestones: 0,
      totalMilestones: 0,
      releasedAmount: 0,
    };
  }
}

/**
 * 获取锁定余额
 */
export async function getLockedBalance(escrowId: number): Promise<number> {
  try {
    return 0;
  } catch (error) {
    console.error('Failed to get locked balance:', error);
    return 0;
  }
}

/**
 * 获取Factory AGENT信息
 */
export async function getFactoryAgent(agentId: number): Promise<FactoryAgent | null> {
  try {
    return null;
  } catch (error) {
    console.error('Failed to get factory agent:', error);
    return null;
  }
}

// ========== 模拟数据生成器 ==========

export function generateMockDemandSignal(): DemandSignal {
  return {
    id: Date.now(),
    consumerAgentId: Math.floor(Math.random() * 1000),
    consumerAddr: '0x' + Math.random().toString(16).substring(2, 42),
    federatedTaskId: Math.floor(Math.random() * 100),
    category: ['furniture', 'electronics', 'auto_parts', 'clothing'][Math.floor(Math.random() * 4)],
    description: 'Generated demand from federated learning',
    specifications: new Uint8Array(32),
    estimatedAmount: Math.floor(Math.random() * 10000) + 1000,
    deadline: Math.floor(Date.now() / 1000) + 30 * 86400,
    status: DemandStatus.PENDING,
    createdAt: Math.floor(Date.now() / 1000),
    matchedFactoryAgentId: 0,
    escrowId: 0,
  };
}

export function generateMockFactoryAgent(): FactoryAgent {
  const names = ['智能家具制造工厂A', '精密零部件工厂B', '电子产品组装中心C', '自动化工厂D'];
  return {
    agentId: Date.now(),
    owner: '0x' + Math.random().toString(16).substring(2, 42),
    agentHash: new Uint8Array(32),
    name: names[Math.floor(Math.random() * names.length)],
    description: 'Factory agent with verified capabilities',
    endpoint: 'https://factory.example.com/agent',
    capabilities: ['manufacturing', 'assembly', 'quality_control'],
    reputationScore: Math.floor(Math.random() * 5000) + 5000,
    trustScore: Math.floor(Math.random() * 5000) + 5000,
    transactionCount: Math.floor(Math.random() * 1000),
    isActive: true,
  };
}

// ========== 工具函数 ==========

export function formatStatus(status: number, type: 'demand' | 'match' | 'order' | 'escrow'): string {
  const statusMap: Record<string, Record<number, string>> = {
    demand: {
      0: '待匹配',
      1: '匹配中',
      2: '谈判中',
      3: '已确认',
      4: '生产中',
      5: '已完成',
      6: '已取消',
    },
    match: {
      0: '已提议',
      1: '谈判中',
      2: '已接受',
      3: '已拒绝',
      4: '已过期',
    },
    order: {
      0: '待支付',
      1: '已支付',
      2: '生产中',
      3: '已发货',
      4: '已送达',
      5: '已完成',
      6: '争议中',
      7: '已退款',
    },
    escrow: {
      0: '待充值',
      1: '已充值',
      2: '生产中',
      3: '已发货',
      4: '已送达',
      5: '已完成',
      6: '争议中',
      7: '已退款',
    },
  };

  return statusMap[type]?.[status] || '未知';
}

export function calculateMilestonePayment(
  totalAmount: number,
  percentage: number
): number {
  return Math.floor((totalAmount * percentage) / 10000);
}

export function formatAmount(amount: number, decimals: number = 8): string {
  return (amount / Math.pow(10, decimals)).toFixed(2);
}

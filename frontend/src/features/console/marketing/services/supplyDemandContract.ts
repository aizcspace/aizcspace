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

import { aptosClient, AIZC_ADMIN_ADDRESS } from '@/lib/aptos-contracts';

// 合约地址配置
const CONTRACT_ADDRESS = import.meta.env.VITE_SUPPLY_DEMAND_ADDRESS || AIZC_ADMIN_ADDRESS;
const MODULE_SUPPLY_DEMAND = 'SupplyDemandMatching';
const MODULE_C2M_ESCROW = 'C2MEscrow';
const MODULE_AGENT_IDENTITY = 'x402_agent_identity';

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

// ========== 辅助函数 ==========

function isContractAvailable(): boolean {
  return CONTRACT_ADDRESS && CONTRACT_ADDRESS !== '0x1' && CONTRACT_ADDRESS.startsWith('0x');
}

function getFunctionPath(module: string, func: string): `${string}::${string}::${string}` {
  return `${CONTRACT_ADDRESS}::${module}::${func}` as `${string}::${string}::${string}`;
}

// ========== 写操作 (构建交易) ==========

/**
 * 发布需求信号
 */
export async function publishDemand(
  account: { address: string },
  consumerAgentId: number,
  federatedTaskId: number,
  category: string,
  description: string,
  specifications: Uint8Array,
  estimatedAmount: number,
  deadline: number
) {
  if (!isContractAvailable()) {
    throw new Error('SupplyDemandMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'publish_demand'),
      functionArguments: [
        consumerAgentId,
        federatedTaskId,
        category,
        description,
        Array.from(specifications),
        Math.floor(estimatedAmount),
        deadline,
      ],
    },
  });
}

/**
 * 发布产能供给
 */
export async function publishCapacity(
  account: { address: string },
  factoryAgentId: number,
  category: string,
  capabilities: string[],
  minOrderAmount: number,
  maxOrderAmount: number,
  leadTimeDays: number,
  reputationThreshold: number
) {
  if (!isContractAvailable()) {
    throw new Error('SupplyDemandMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'publish_capacity'),
      functionArguments: [
        factoryAgentId,
        category,
        capabilities,
        Math.floor(minOrderAmount),
        Math.floor(maxOrderAmount),
        leadTimeDays,
        reputationThreshold,
      ],
    },
  });
}

/**
 * 提出匹配意向
 */
export async function proposeMatch(
  account: { address: string },
  demandId: number,
  factoryAgentId: number,
  proposedPrice: number,
  proposedDeliveryDate: number,
  validityDays: number
) {
  if (!isContractAvailable()) {
    throw new Error('SupplyDemandMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'propose_match'),
      functionArguments: [
        demandId,
        factoryAgentId,
        Math.floor(proposedPrice),
        proposedDeliveryDate,
        validityDays,
      ],
    },
  });
}

/**
 * 协商匹配
 */
export async function negotiateMatch(
  account: { address: string },
  matchId: number,
  newPrice: number,
  newDeliveryDate: number
) {
  if (!isContractAvailable()) {
    throw new Error('SupplyDemandMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'negotiate_match'),
      functionArguments: [matchId, Math.floor(newPrice), newDeliveryDate],
    },
  });
}

/**
 * 确认匹配并创建订单
 */
export async function confirmMatchAndCreateOrder(
  account: { address: string },
  matchId: number,
  milestoneNames: string[],
  milestoneDescriptions: string[],
  milestonePercentages: number[],
  milestoneDueDates: number[]
) {
  if (!isContractAvailable()) {
    throw new Error('SupplyDemandMatching contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'confirm_match'),
      functionArguments: [
        matchId,
        milestoneNames,
        milestoneDescriptions,
        milestonePercentages,
        milestoneDueDates,
      ],
    },
  });
}

/**
 * 创建C2M担保交易
 */
export async function createC2MEscrow(
  account: { address: string },
  seller: string,
  totalAmount: number,
  tokenType: TokenType,
  orderDetails: string,
  milestoneNames: string[],
  milestoneDescriptions: string[],
  milestonePercentages: number[],
  milestoneDueDates: number[]
) {
  if (!isContractAvailable()) {
    throw new Error('C2MEscrow contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_C2M_ESCROW, 'create_c2m_escrow'),
      functionArguments: [
        seller,
        Math.floor(totalAmount),
        tokenType,
        orderDetails,
        milestoneNames,
        milestoneDescriptions,
        milestonePercentages,
        milestoneDueDates,
      ],
    },
  });
}

/**
 * 充值C2M托管资金
 */
export async function fundC2MEscrow(account: { address: string }, escrowId: number) {
  if (!isContractAvailable()) {
    throw new Error('C2MEscrow contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_C2M_ESCROW, 'fund_order'),
      functionArguments: [escrowId],
    },
  });
}

/**
 * 完成里程碑
 */
export async function completeMilestone(
  account: { address: string },
  escrowId: number,
  milestoneId: number,
  proofHash: Uint8Array
) {
  if (!isContractAvailable()) {
    throw new Error('C2MEscrow contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_C2M_ESCROW, 'complete_milestone'),
      functionArguments: [escrowId, milestoneId, Array.from(proofHash)],
    },
  });
}

/**
 * 确认里程碑并释放支付
 */
export async function confirmMilestoneAndRelease(
  account: { address: string },
  escrowId: number,
  milestoneId: number
) {
  if (!isContractAvailable()) {
    throw new Error('C2MEscrow contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_C2M_ESCROW, 'confirm_milestone_release'),
      functionArguments: [escrowId, milestoneId],
    },
  });
}

/**
 * 标记发货
 */
export async function markShipped(
  account: { address: string },
  escrowId: number,
  shippingInfoHash: Uint8Array
) {
  if (!isContractAvailable()) {
    throw new Error('C2MEscrow contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_C2M_ESCROW, 'mark_shipped'),
      functionArguments: [escrowId, Array.from(shippingInfoHash)],
    },
  });
}

/**
 * 标记送达
 */
export async function markDelivered(account: { address: string }, escrowId: number) {
  if (!isContractAvailable()) {
    throw new Error('C2MEscrow contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_C2M_ESCROW, 'mark_delivered'),
      functionArguments: [escrowId],
    },
  });
}

/**
 * 确认收货并完成订单
 */
export async function confirmReceiptAndComplete(
  account: { address: string },
  escrowId: number
) {
  if (!isContractAvailable()) {
    throw new Error('C2MEscrow contract address not configured');
  }

  return await aptosClient.transaction.build.simple({
    sender: account.address,
    data: {
      function: getFunctionPath(MODULE_C2M_ESCROW, 'confirm_receipt'),
      functionArguments: [escrowId],
    },
  });
}

// ========== 读操作 (View 函数) ==========

/**
 * 获取需求信号
 */
export async function getDemand(demandId: number): Promise<DemandSignal | null> {
  if (!isContractAvailable()) return null;

  try {
    const [
      id,
      consumerAgentId,
      consumerAddr,
      federatedTaskId,
      category,
      description,
      specifications,
      estimatedAmount,
      deadline,
      status,
      createdAt,
      matchedFactoryAgentId,
      escrowId,
    ] = await aptosClient.view({
      payload: {
        function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'get_demand'),
        functionArguments: [demandId],
      },
    });

    return {
      id: Number(id),
      consumerAgentId: Number(consumerAgentId),
      consumerAddr: String(consumerAddr),
      federatedTaskId: Number(federatedTaskId),
      category: String(category),
      description: String(description),
      specifications: new Uint8Array(specifications as number[]),
      estimatedAmount: Number(estimatedAmount),
      deadline: Number(deadline),
      status: Number(status) as DemandStatus,
      createdAt: Number(createdAt),
      matchedFactoryAgentId: Number(matchedFactoryAgentId),
      escrowId: Number(escrowId),
    };
  } catch (error) {
    console.error('Failed to get demand:', error);
    return null;
  }
}

/**
 * 获取产能供给
 */
export async function getCapacity(capacityId: number): Promise<CapacityOffer | null> {
  if (!isContractAvailable()) return null;

  try {
    const [
      id,
      factoryAgentId,
      factoryAddr,
      category,
      capabilities,
      minOrderAmount,
      maxOrderAmount,
      leadTimeDays,
      reputationThreshold,
      isActive,
      createdAt,
      updatedAt,
    ] = await aptosClient.view({
      payload: {
        function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'get_capacity'),
        functionArguments: [capacityId],
      },
    });

    return {
      id: Number(id),
      factoryAgentId: Number(factoryAgentId),
      factoryAddr: String(factoryAddr),
      category: String(category),
      capabilities: capabilities as string[],
      minOrderAmount: Number(minOrderAmount),
      maxOrderAmount: Number(maxOrderAmount),
      leadTimeDays: Number(leadTimeDays),
      reputationThreshold: Number(reputationThreshold),
      isActive: Boolean(isActive),
      createdAt: Number(createdAt),
      updatedAt: Number(updatedAt),
    };
  } catch (error) {
    console.error('Failed to get capacity:', error);
    return null;
  }
}

/**
 * 获取匹配记录
 */
export async function getMatch(matchId: number): Promise<SupplyDemandMatch | null> {
  if (!isContractAvailable()) return null;

  try {
    const [
      id,
      demandId,
      capacityId,
      consumerAgentId,
      factoryAgentId,
      proposedPrice,
      proposedDeliveryDate,
      negotiatedPrice,
      negotiatedDeliveryDate,
      status,
      createdAt,
      negotiatedAt,
      confirmedAt,
      expiresAt,
    ] = await aptosClient.view({
      payload: {
        function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'get_match'),
        functionArguments: [matchId],
      },
    });

    return {
      id: Number(id),
      demandId: Number(demandId),
      capacityId: Number(capacityId),
      consumerAgentId: Number(consumerAgentId),
      factoryAgentId: Number(factoryAgentId),
      proposedPrice: Number(proposedPrice),
      proposedDeliveryDate: Number(proposedDeliveryDate),
      negotiatedPrice: Number(negotiatedPrice),
      negotiatedDeliveryDate: Number(negotiatedDeliveryDate),
      status: Number(status) as MatchStatus,
      createdAt: Number(createdAt),
      negotiatedAt: Number(negotiatedAt),
      confirmedAt: Number(confirmedAt),
      expiresAt: Number(expiresAt),
    };
  } catch (error) {
    console.error('Failed to get match:', error);
    return null;
  }
}

/**
 * 获取订单
 */
export async function getOrder(orderId: number): Promise<C2MOrder | null> {
  if (!isContractAvailable()) return null;

  try {
    const [
      id,
      demandId,
      matchId,
      consumerAgentId,
      factoryAgentId,
      consumerAddr,
      factoryAddr,
      totalAmount,
      escrowId,
      status,
      currentMilestoneIndex,
      createdAt,
      productionStartedAt,
      completedAt,
      rating,
      review,
    ] = await aptosClient.view({
      payload: {
        function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'get_order'),
        functionArguments: [orderId],
      },
    });

    return {
      id: Number(id),
      demandId: Number(demandId),
      matchId: Number(matchId),
      consumerAgentId: Number(consumerAgentId),
      factoryAgentId: Number(factoryAgentId),
      consumerAddr: String(consumerAddr),
      factoryAddr: String(factoryAddr),
      totalAmount: Number(totalAmount),
      escrowId: Number(escrowId),
      status: Number(status) as OrderStatus,
      milestones: [], // View functions may not return nested arrays; fetch separately if needed
      currentMilestoneIndex: Number(currentMilestoneIndex),
      createdAt: Number(createdAt),
      productionStartedAt: Number(productionStartedAt),
      completedAt: Number(completedAt),
      rating: Number(rating),
      review: String(review),
    };
  } catch (error) {
    console.error('Failed to get order:', error);
    return null;
  }
}

/**
 * 获取C2M托管交易
 */
export async function getC2MEscrow(escrowId: number): Promise<C2MEscrowTransaction | null> {
  if (!isContractAvailable()) return null;

  try {
    const [
      id,
      baseEscrowId,
      buyer,
      seller,
      totalAmount,
      tokenType,
      status,
      currentMilestoneIndex,
      releasedAmount,
      createdAt,
      shippedAt,
      deliveredAt,
      completedAt,
      orderDetails,
      shippingInfoHash,
    ] = await aptosClient.view({
      payload: {
        function: getFunctionPath(MODULE_C2M_ESCROW, 'get_escrow'),
        functionArguments: [escrowId],
      },
    });

    return {
      id: Number(id),
      baseEscrowId: Number(baseEscrowId),
      buyer: String(buyer),
      seller: String(seller),
      totalAmount: Number(totalAmount),
      tokenType: Number(tokenType) as TokenType,
      status: Number(status) as EscrowStatus,
      milestones: [],
      currentMilestoneIndex: Number(currentMilestoneIndex),
      releasedAmount: Number(releasedAmount),
      createdAt: Number(createdAt),
      shippedAt: Number(shippedAt),
      deliveredAt: Number(deliveredAt),
      completedAt: Number(completedAt),
      orderDetails: String(orderDetails),
      shippingInfoHash: new Uint8Array(shippingInfoHash as number[]),
    };
  } catch (error) {
    console.error('Failed to get C2M escrow:', error);
    return null;
  }
}

/**
 * 获取分类下的需求列表
 */
export async function getDemandsByCategory(category: string): Promise<number[]> {
  if (!isContractAvailable()) return [];

  try {
    const [demandIds] = await aptosClient.view({
      payload: {
        function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'get_demands_by_category'),
        functionArguments: [category],
      },
    });

    return (demandIds as any[]).map((id) => Number(id));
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
  if (!isContractAvailable()) {
    return {
      currentMilestone: 0,
      completedMilestones: 0,
      totalMilestones: 0,
      releasedAmount: 0,
    };
  }

  try {
    const [currentMilestone, completedMilestones, totalMilestones] = await aptosClient.view({
      payload: {
        function: getFunctionPath(MODULE_SUPPLY_DEMAND, 'get_order_progress'),
        functionArguments: [orderId],
      },
    });

    // Also try to get released amount from escrow
    let releasedAmount = 0;
    try {
      const order = await getOrder(orderId);
      if (order) {
        const escrow = await getC2MEscrow(order.escrowId);
        if (escrow) {
          releasedAmount = escrow.releasedAmount;
        }
      }
    } catch {
      // Ignore escrow fetch errors
    }

    return {
      currentMilestone: Number(currentMilestone),
      completedMilestones: Number(completedMilestones),
      totalMilestones: Number(totalMilestones),
      releasedAmount,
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
  if (!isContractAvailable()) return 0;

  try {
    const [locked] = await aptosClient.view({
      payload: {
        function: getFunctionPath(MODULE_C2M_ESCROW, 'get_locked_balance'),
        functionArguments: [escrowId],
      },
    });

    return Number(locked);
  } catch (error) {
    console.error('Failed to get locked balance:', error);
    return 0;
  }
}

/**
 * 获取Factory AGENT信息
 */
export async function getFactoryAgent(agentId: number): Promise<FactoryAgent | null> {
  if (!isContractAvailable()) return null;

  try {
    const [
      agentId_,
      owner,
      agentHash,
      name,
      description,
      endpoint,
      capabilities,
      reputationScore,
      trustScore,
      transactionCount,
      isActive,
    ] = await aptosClient.view({
      payload: {
        function: getFunctionPath(MODULE_AGENT_IDENTITY, 'get_agent'),
        functionArguments: [agentId],
      },
    });

    return {
      agentId: Number(agentId_),
      owner: String(owner),
      agentHash: new Uint8Array(agentHash as number[]),
      name: String(name),
      description: String(description),
      endpoint: String(endpoint),
      capabilities: capabilities as string[],
      reputationScore: Number(reputationScore),
      trustScore: Number(trustScore),
      transactionCount: Number(transactionCount),
      isActive: Boolean(isActive),
    };
  } catch (error) {
    console.error('Failed to get factory agent:', error);
    return null;
  }
}

// ========== 模拟数据生成器 (用于开发和测试) ==========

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

export function calculateMilestonePayment(totalAmount: number, percentage: number): number {
  return Math.floor((totalAmount * percentage) / 10000);
}

export function formatAmount(amount: number, decimals: number = 8): string {
  return (amount / Math.pow(10, decimals)).toFixed(2);
}

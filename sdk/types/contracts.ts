/**
 * GAAS Platform - TypeScript 类型定义
 * 智能合约相关类型
 */

/**
 * 代币类型
 */
export enum TokenType {
  AIZC = 'AIZC',
  AIT = 'AIT',
}

/**
 * 交易状态
 */
export enum TransactionStatus {
  PENDING = 'pending',
  SUCCESS = 'success',
  FAILED = 'failed',
}

/**
 * 交易类型
 */
export enum TransactionType {
  TRANSFER = 'transfer',
  MINT = 'mint',
  BURN = 'burn',
  LOCK = 'lock',
  UNLOCK = 'unlock',
  SWAP = 'swap',
  ADD_LIQUIDITY = 'add_liquidity',
  REMOVE_LIQUIDITY = 'remove_liquidity',
}

/**
 * 代币信息
 */
export interface Token {
  type: TokenType;
  name: string;
  symbol: string;
  decimals: number;
  totalSupply: string;
  maxSupply?: string;
  contractAddress: string;
  logoUrl?: string;
}

/**
 * 交易记录
 */
export interface Transaction {
  hash: string;
  type: TransactionType;
  status: TransactionStatus;
  from: string;
  to: string;
  amount: string;
  token: TokenType;
  timestamp: number;
  gasUsed?: string;
  memo?: string;
}

/**
 * 钱包余额
 */
export interface WalletBalance {
  address: string;
  apt: string;
  aizc: string;
  ait: string;
  lockedAizc: string;
  lockedAit: string;
}

/**
 * 锁定记录
 */
export interface TokenLock {
  lockId: number;
  token: TokenType;
  amount: string;
  lockTime: number;
  unlockTime: number;
  remainingTime: number;
  canUnlock: boolean;
  status: 'locked' | 'unlocked';
}

/**
 * 市场订单
 */
export interface MarketOrder {
  orderId: string;
  type: 'buy' | 'sell';
  token: TokenType;
  amount: string;
  price: string;
  total: string;
  maker: string;
  status: 'open' | 'filled' | 'cancelled';
  createdAt: number;
  filledAt?: number;
}

/**
 * 流动性池
 */
export interface LiquidityPool {
  poolId: string;
  token0: TokenType;
  token1: TokenType;
  reserve0: string;
  reserve1: string;
  totalLiquidity: string;
  lpTokenSupply: string;
  fee: number; // 基点 (例如: 30 = 0.3%)
}

/**
 * 用户流动性头寸
 */
export interface LiquidityPosition {
  poolId: string;
  lpTokenBalance: string;
  share: number; // 百分比
  token0Amount: string;
  token1Amount: string;
}

/**
 * 交易对
 */
export interface TradingPair {
  pairId: string;
  baseToken: TokenType;
  quoteToken: TokenType;
  lastPrice: string;
  priceChange24h: number;
  volume24h: string;
  high24h: string;
  low24h: string;
}

/**
 * 订单簿
 */
export interface OrderBook {
  pairId: string;
  bids: OrderBookEntry[];
  asks: OrderBookEntry[];
  lastUpdateTime: number;
}

/**
 * 订单簿条目
 */
export interface OrderBookEntry {
  price: string;
  amount: string;
  total: string;
}

/**
 * K线数据
 */
export interface Candlestick {
  timestamp: number;
  open: string;
  high: string;
  low: string;
  close: string;
  volume: string;
}

/**
 * 治理提案
 */
export interface Proposal {
  proposalId: string;
  title: string;
  description: string;
  proposer: string;
  status: 'pending' | 'active' | 'succeeded' | 'defeated' | 'executed';
  votesFor: string;
  votesAgainst: string;
  votesAbstain: string;
  startTime: number;
  endTime: number;
  executionTime?: number;
}

/**
 * 投票记录
 */
export interface Vote {
  proposalId: string;
  voter: string;
  support: 'for' | 'against' | 'abstain';
  votes: string;
  timestamp: number;
}

/**
 * Launchpad 项目
 */
export interface LaunchpadProject {
  projectId: string;
  name: string;
  symbol: string;
  description: string;
  logoUrl: string;
  websiteUrl: string;
  tokenAddress: string;
  totalSupply: string;
  saleAmount: string;
  price: string;
  softCap: string;
  hardCap: string;
  minContribution: string;
  maxContribution: string;
  startTime: number;
  endTime: number;
  vestingSchedule?: VestingSchedule[];
  status: 'upcoming' | 'active' | 'ended' | 'cancelled';
}

/**
 * 代币释放计划
 */
export interface VestingSchedule {
  timestamp: number;
  percentage: number;
  amount: string;
}

/**
 * 用户参与记录
 */
export interface Participation {
  projectId: string;
  user: string;
  contribution: string;
  allocation: string;
  claimed: string;
  claimable: string;
  vestingSchedule: VestingSchedule[];
}

/**
 * 市场统计
 */
export interface MarketStats {
  totalValueLocked: string;
  totalVolume24h: string;
  totalUsers: number;
  totalTransactions: number;
  aizcPrice: string;
  aitPrice: string;
  aizcMarketCap: string;
  aizcCirculatingSupply: string;
}

/**
 * 用户统计
 */
export interface UserStats {
  address: string;
  totalTransactions: number;
  totalVolume: string;
  joinedAt: number;
  lastActiveAt: number;
  referralCount: number;
  rewardsEarned: string;
}

/**
 * 事件类型
 */
export enum EventType {
  TRANSFER = 'Transfer',
  MINT = 'Mint',
  BURN = 'Burn',
  LOCK = 'Lock',
  UNLOCK = 'Unlock',
  SWAP = 'Swap',
  ADD_LIQUIDITY = 'AddLiquidity',
  REMOVE_LIQUIDITY = 'RemoveLiquidity',
  ORDER_PLACED = 'OrderPlaced',
  ORDER_FILLED = 'OrderFilled',
  ORDER_CANCELLED = 'OrderCancelled',
  PROPOSAL_CREATED = 'ProposalCreated',
  VOTE_CAST = 'VoteCast',
  PROPOSAL_EXECUTED = 'ProposalExecuted',
}

/**
 * 事件数据
 */
export interface Event {
  eventType: EventType;
  transactionHash: string;
  blockNumber: number;
  timestamp: number;
  data: Record<string, any>;
}

/**
 * 分页参数
 */
export interface PaginationParams {
  page: number;
  pageSize: number;
  sortBy?: string;
  sortOrder?: 'asc' | 'desc';
}

/**
 * 分页响应
 */
export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  pageSize: number;
  totalPages: number;
}

/**
 * API 响应
 */
export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
  message?: string;
}

/**
 * 错误类型
 */
export enum ErrorCode {
  UNKNOWN_ERROR = 'UNKNOWN_ERROR',
  NETWORK_ERROR = 'NETWORK_ERROR',
  INSUFFICIENT_BALANCE = 'INSUFFICIENT_BALANCE',
  TRANSACTION_FAILED = 'TRANSACTION_FAILED',
  INVALID_ADDRESS = 'INVALID_ADDRESS',
  INVALID_AMOUNT = 'INVALID_AMOUNT',
  CONTRACT_ERROR = 'CONTRACT_ERROR',
  UNAUTHORIZED = 'UNAUTHORIZED',
  NOT_FOUND = 'NOT_FOUND',
}

/**
 * 错误响应
 */
export interface ErrorResponse {
  code: ErrorCode;
  message: string;
  details?: any;
}

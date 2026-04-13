/**
 * 金融工作台 API 服务
 * 提供量化策略、回测、交易代理等功能
 */

import { apiClient } from './api-simple';

// ===== 量化策略管理 =====

export interface QuantStrategy {
  id: string;
  name: string;
  description?: string;
  type: 'trend' | 'grid' | 'arbitrage' | 'options' | 'custom';
  status: 'active' | 'paused' | 'archived';
  config: StrategyConfig;
  performance?: StrategyPerformance;
  createdAt: string;
  updatedAt: string;
  createdBy?: string;
}

export interface StrategyConfig {
  // 通用配置
  symbols: string[];
  timeframe: string;
  initialCapital: number;
  positionSize?: number;
  maxPositions?: number;

  // 趋势策略配置
  indicators?: {
    type: 'macd' | 'rsi' | 'bollinger' | 'ema' | 'sma';
    params: Record<string, number>;
  }[];

  // 网格策略配置
  gridUpper?: number;
  gridLower?: number;
  gridCount?: number;

  // 风控配置
  stopLoss?: number;
  takeProfit?: number;
  trailingStop?: number;
  maxDrawdown?: number;
}

export interface StrategyPerformance {
  totalReturn: number;
  annualizedReturn: number;
  sharpeRatio: number;
  maxDrawdown: number;
  winRate: number;
  profitFactor: number;
  totalTrades: number;
  avgTradeReturn: number;
  lastUpdated: string;
}

export interface CreateStrategyRequest {
  name: string;
  description?: string;
  type: QuantStrategy['type'];
  config: StrategyConfig;
}

export interface UpdateStrategyRequest {
  name?: string;
  description?: string;
  config?: Partial<StrategyConfig>;
  status?: QuantStrategy['status'];
}

export async function listStrategies(params?: {
  type?: string;
  status?: string;
  page?: number;
  limit?: number;
}): Promise<QuantStrategy[]> {
  const data = await apiClient.get<any>('/v2/financial/strategies', params);
  return data?.data?.items || data?.items || data || [];
}

export async function getStrategy(id: string): Promise<QuantStrategy> {
  const data = await apiClient.get<any>(`/v2/financial/strategies/${encodeURIComponent(id)}`);
  return data?.data || data;
}

export async function createStrategy(request: CreateStrategyRequest): Promise<QuantStrategy> {
  const data = await apiClient.post<any>('/v2/financial/strategies', request);
  return data?.data || data;
}

export async function updateStrategy(id: string, request: UpdateStrategyRequest): Promise<QuantStrategy> {
  const data = await apiClient.put<any>(`/v2/financial/strategies/${encodeURIComponent(id)}`, request);
  return data?.data || data;
}

export async function deleteStrategy(id: string): Promise<void> {
  await apiClient.delete(`/v2/financial/strategies/${encodeURIComponent(id)}`);
}

export async function toggleStrategy(id: string, status: 'active' | 'paused'): Promise<QuantStrategy> {
  const data = await apiClient.patch<any>(`/v2/financial/strategies/${encodeURIComponent(id)}/status`, { status });
  return data?.data || data;
}

// ===== 回测管理 =====

export interface Backtest {
  id: string;
  strategyId: string;
  strategyName?: string;
  status: 'pending' | 'running' | 'completed' | 'failed';
  config: BacktestConfig;
  results?: BacktestResults;
  progress?: number;
  createdAt: string;
  completedAt?: string;
  errorMessage?: string;
}

export interface BacktestConfig {
  startDate: string;
  endDate: string;
  symbols: string[];
  timeframe: string;
  initialCapital: number;
  feeRate?: number;
  slippage?: number;
}

export interface BacktestResults {
  // 收益指标
  totalReturn: number;
  annualizedReturn: number;
  benchmarkReturn?: number;
  alpha?: number;
  beta?: number;

  // 风险指标
  volatility: number;
  sharpeRatio: number;
  sortinoRatio?: number;
  maxDrawdown: number;
  calmarRatio?: number;

  // 交易统计
  totalTrades: number;
  winningTrades: number;
  losingTrades: number;
  winRate: number;
  avgWin: number;
  avgLoss: number;
  profitFactor: number;
  expectancy: number;

  // 详细数据
  equityCurve: EquityPoint[];
  trades: TradeRecord[];
  monthlyReturns: MonthlyReturn[];
}

export interface EquityPoint {
  timestamp: string;
  equity: number;
  drawdown: number;
  benchmark?: number;
}

export interface TradeRecord {
  id: string;
  symbol: string;
  side: 'buy' | 'sell';
  entryTime: string;
  exitTime?: string;
  entryPrice: number;
  exitPrice?: number;
  quantity: number;
  pnl?: number;
  pnlPercent?: number;
  status: 'open' | 'closed';
}

export interface MonthlyReturn {
  month: string;
  return: number;
  cumulativeReturn: number;
}

export interface CreateBacktestRequest {
  strategyId: string;
  config: BacktestConfig;
}

export async function listBacktests(params?: {
  strategyId?: string;
  status?: string;
  page?: number;
  limit?: number;
}): Promise<Backtest[]> {
  const data = await apiClient.get<any>('/v2/financial/backtests', params);
  return data?.data?.items || data?.items || data || [];
}

export async function getBacktest(id: string): Promise<Backtest> {
  const data = await apiClient.get<any>(`/v2/financial/backtests/${encodeURIComponent(id)}`);
  return data?.data || data;
}

export async function createBacktest(request: CreateBacktestRequest): Promise<Backtest> {
  const data = await apiClient.post<any>('/v2/financial/backtests', request);
  return data?.data || data;
}

export async function deleteBacktest(id: string): Promise<void> {
  await apiClient.delete(`/v2/financial/backtests/${encodeURIComponent(id)}`);
}

// ===== AI 交易代理 =====

export interface TradingAgent {
  id: string;
  name: string;
  description?: string;
  type: 'scalping' | 'swing' | 'position' | 'arbitrage' | 'market_making';
  status: 'idle' | 'running' | 'paused' | 'error';
  strategyId?: string;
  config: AgentConfig;
  performance?: AgentPerformance;
  currentPositions?: Position[];
  createdAt: string;
  updatedAt: string;
}

export interface AgentConfig {
  // 交易对
  symbols: string[];
  exchanges: string[];

  // 资金管理
  maxPositionSize: number;
  maxPositions: number;
  leverage?: number;

  // 风控参数
  dailyLossLimit?: number;
  weeklyLossLimit?: number;
  maxDrawdownStop?: number;

  // 执行参数
  orderType: 'market' | 'limit' | 'twap' | 'vwap';
  slippageTolerance?: number;

  // AI 参数
  aiEnabled: boolean;
  aiModel?: string;
  confidenceThreshold?: number;
}

export interface AgentPerformance {
  todayPnl: number;
  todayPnlPercent: number;
  weekPnl: number;
  monthPnl: number;
  totalPnl: number;
  totalPnlPercent: number;
  winRate: number;
  avgTradeDuration: number;
  totalTrades: number;
}

export interface Position {
  id: string;
  symbol: string;
  side: 'long' | 'short';
  size: number;
  entryPrice: number;
  currentPrice: number;
  unrealizedPnl: number;
  unrealizedPnlPercent: number;
  openedAt: string;
  stopLoss?: number;
  takeProfit?: number;
}

export interface CreateAgentRequest {
  name: string;
  description?: string;
  type: TradingAgent['type'];
  strategyId?: string;
  config: AgentConfig;
}

export interface UpdateAgentRequest {
  name?: string;
  description?: string;
  config?: Partial<AgentConfig>;
}

export async function listAgents(params?: {
  type?: string;
  status?: string;
  page?: number;
  limit?: number;
}): Promise<TradingAgent[]> {
  const data = await apiClient.get<any>('/v2/financial/agents', params);
  return data?.data?.items || data?.items || data || [];
}

export async function getAgent(id: string): Promise<TradingAgent> {
  const data = await apiClient.get<any>(`/v2/financial/agents/${encodeURIComponent(id)}`);
  return data?.data || data;
}

export async function createAgent(request: CreateAgentRequest): Promise<TradingAgent> {
  const data = await apiClient.post<any>('/v2/financial/agents', request);
  return data?.data || data;
}

export async function updateAgent(id: string, request: UpdateAgentRequest): Promise<TradingAgent> {
  const data = await apiClient.put<any>(`/v2/financial/agents/${encodeURIComponent(id)}`, request);
  return data?.data || data;
}

export async function deleteAgent(id: string): Promise<void> {
  await apiClient.delete(`/v2/financial/agents/${encodeURIComponent(id)}`);
}

export async function startAgent(id: string): Promise<TradingAgent> {
  const data = await apiClient.post<any>(`/v2/financial/agents/${encodeURIComponent(id)}/start`, {});
  return data?.data || data;
}

export async function stopAgent(id: string): Promise<TradingAgent> {
  const data = await apiClient.post<any>(`/v2/financial/agents/${encodeURIComponent(id)}/stop`, {});
  return data?.data || data;
}

export async function pauseAgent(id: string): Promise<TradingAgent> {
  const data = await apiClient.post<any>(`/v2/financial/agents/${encodeURIComponent(id)}/pause`, {});
  return data?.data || data;
}

export async function getAgentPositions(id: string): Promise<Position[]> {
  const data = await apiClient.get<any>(`/v2/financial/agents/${encodeURIComponent(id)}/positions`);
  return data?.data?.items || data?.items || data || [];
}

export async function closePosition(agentId: string, positionId: string): Promise<void> {
  await apiClient.post<any>(`/v2/financial/agents/${encodeURIComponent(agentId)}/positions/${encodeURIComponent(positionId)}/close`, {});
}

// ===== 实时监控 =====

export interface MarketData {
  symbol: string;
  price: number;
  change24h: number;
  change24hValue: number;
  volume24h: number;
  high24h: number;
  low24h: number;
  timestamp: string;
}

export interface PortfolioSummary {
  totalValue: number;
  totalPnl: number;
  totalPnlPercent: number;
  availableBalance: number;
  marginUsed: number;
  marginRatio: number;
  dailyPnl: number;
  weeklyPnl: number;
  monthlyPnl: number;
}

export interface TradeHistory {
  id: string;
  agentId?: string;
  agentName?: string;
  symbol: string;
  side: 'buy' | 'sell';
  type: 'market' | 'limit' | 'stop';
  quantity: number;
  price: number;
  total: number;
  fee: number;
  pnl?: number;
  timestamp: string;
}

export async function getMarketData(symbols?: string[]): Promise<MarketData[]> {
  const data = await apiClient.get<any>('/v2/financial/market/data', {
    params: symbols ? { symbols: symbols.join(',') } : undefined
  });
  return data?.data?.items || data?.items || data || [];
}

export async function getPortfolioSummary(): Promise<PortfolioSummary> {
  const data = await apiClient.get<any>('/v2/financial/portfolio/summary');
  return data?.data || data;
}

export async function getTradeHistory(params?: {
  agentId?: string;
  symbol?: string;
  startTime?: string;
  endTime?: string;
  page?: number;
  limit?: number;
}): Promise<TradeHistory[]> {
  const data = await apiClient.get<any>('/v2/financial/trades', params);
  return data?.data?.items || data?.items || data || [];
}

// ===== 策略模板 =====

export interface StrategyTemplate {
  id: string;
  name: string;
  description: string;
  type: QuantStrategy['type'];
  category: 'beginner' | 'intermediate' | 'advanced';
  defaultConfig: StrategyConfig;
  tags: string[];
  popularity: number;
}

export async function listStrategyTemplates(): Promise<StrategyTemplate[]> {
  const data = await apiClient.get<any>('/v2/financial/strategies/templates');
  return data?.data?.items || data?.items || data || [];
}

export async function applyTemplate(templateId: string, overrides?: Partial<StrategyConfig>): Promise<QuantStrategy> {
  const data = await apiClient.post<any>(`/v2/financial/strategies/templates/${encodeURIComponent(templateId)}/apply`, { overrides });
  return data?.data || data;
}

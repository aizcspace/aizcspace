/**
 * 矿工配置 API 客户端
 * 支持定价策略、配额管理、时间段控制
 */

const API_BASE = '/api/v2/miner';

// ============================================
// 类型定义
// ============================================

export interface MinerUserConfig {
  user_id: string;
  enabled: boolean;
  pricing_strategy: 'discount' | 'fixed' | 'dynamic';
  default_discount: number;
  quota_limit: number;
  quota_used: number;
  time_slots: TimeSlotConfig[];
  created_at: string;
  updated_at: string;
}

export interface TimeSlotConfig {
  slot_id: number;
  enabled: boolean;
  start_hour: number;
  end_hour: number;
  discount_rate: number;  // 该时间段的折扣率 (0.1-1.0)
}

export interface ModelPricingConfig {
  model_id: string;
  model_name: string;
  official_price_input: number;
  official_price_output: number;
  discount_rate: number;
  final_price_input: number;
  final_price_output: number;
  enabled: boolean;
}

export interface QuotaInfo {
  total: number;
  used: number;
  remaining: number;
  percentage: number;
  reset_at?: string;
}

export interface ServiceStatus {
  enabled: boolean;
  current_slot: number;
  slot_enabled: boolean;
  quota_available: boolean;
  can_provide_service: boolean;
  reason?: string;
}

// ============================================
// 矿工配置管理
// ============================================

export async function getMinerConfig(): Promise<MinerUserConfig> {
  const response = await fetch(`${API_BASE}/config`, {
    credentials: 'include',
  });
  if (!response.ok) throw new Error('Failed to get miner config');
  const result = await response.json();
  return result.data;
}

export async function updateMinerConfig(config: Partial<MinerUserConfig>): Promise<MinerUserConfig> {
  const response = await fetch(`${API_BASE}/config`, {
    method: 'PUT',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(config),
  });
  if (!response.ok) throw new Error('Failed to update miner config');
  const result = await response.json();
  return result.data;
}

export async function toggleMinerService(enabled: boolean): Promise<MinerUserConfig> {
  const response = await fetch(`${API_BASE}/config/toggle`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ enabled }),
  });
  if (!response.ok) throw new Error('Failed to toggle miner service');
  const result = await response.json();
  return result.data;
}

// ============================================
// 定价策略管理
// ============================================

export async function getModelPricing(): Promise<ModelPricingConfig[]> {
  const response = await fetch(`${API_BASE}/pricing`, {
    credentials: 'include',
  });
  if (!response.ok) throw new Error('Failed to get model pricing');
  const result = await response.json();
  return result.data;
}

export async function updateModelPricing(
  modelId: string,
  discountRate: number
): Promise<ModelPricingConfig> {
  const response = await fetch(`${API_BASE}/pricing`, {
    method: 'PUT',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ model_id: modelId, discount_rate: discountRate }),
  });
  if (!response.ok) throw new Error('Failed to update model pricing');
  const result = await response.json();
  return result.data;
}

export async function batchUpdateDiscount(discountRate: number): Promise<void> {
  const response = await fetch(`${API_BASE}/pricing/discount`, {
    method: 'PUT',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ discount_rate: discountRate }),
  });
  if (!response.ok) throw new Error('Failed to batch update discount');
}

// ============================================
// 时间段控制
// ============================================

export async function getTimeSlots(): Promise<TimeSlotConfig[]> {
  const response = await fetch(`${API_BASE}/time-slots`, {
    credentials: 'include',
  });
  if (!response.ok) throw new Error('Failed to get time slots');
  const result = await response.json();
  return result.data;
}

export async function updateTimeSlot(
  slotId: number,
  enabled: boolean,
  discountRate?: number
): Promise<TimeSlotConfig> {
  const response = await fetch(`${API_BASE}/time-slots`, {
    method: 'PUT',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ slot_id: slotId, enabled, discount_rate: discountRate }),
  });
  if (!response.ok) throw new Error('Failed to update time slot');
  const result = await response.json();
  return result.data;
}

export async function batchUpdateTimeSlots(
  slots: Array<{ slot_id: number; enabled: boolean; discount_rate?: number }>
): Promise<void> {
  const response = await fetch(`${API_BASE}/time-slots/batch`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ slots }),
  });
  if (!response.ok) throw new Error('Failed to batch update time slots');
}

// ============================================
// 配额管理
// ============================================

export async function getQuotaInfo(): Promise<QuotaInfo> {
  const response = await fetch(`${API_BASE}/quota`, {
    credentials: 'include',
  });
  if (!response.ok) throw new Error('Failed to get quota info');
  const result = await response.json();
  return result.data;
}

export async function getQuotaUsage(days: number = 7): Promise<Array<{ date: string; used: number }>> {
  const response = await fetch(`${API_BASE}/quota/usage?days=${days}`, {
    credentials: 'include',
  });
  if (!response.ok) throw new Error('Failed to get quota usage');
  const result = await response.json();
  return result.data;
}

// ============================================
// 服务状态
// ============================================

export async function getServiceStatus(): Promise<ServiceStatus> {
  const response = await fetch(`${API_BASE}/status`, {
    credentials: 'include',
  });
  if (!response.ok) throw new Error('Failed to get service status');
  const result = await response.json();
  return result.data;
}

export async function checkServiceAvailability(): Promise<{ available: boolean; reason?: string }> {
  const response = await fetch(`${API_BASE}/status/check`, {
    method: 'POST',
    credentials: 'include',
  });
  if (!response.ok) throw new Error('Failed to check service availability');
  const result = await response.json();
  return result.data;
}

// ============================================
// 工具函数
// ============================================

export function getCurrentTimeSlot(): number {
  const hour = new Date().getHours();
  return Math.floor(hour / 4);
}

export function getTimeSlotRange(slotId: number): [number, number] {
  return [slotId * 4, (slotId + 1) * 4];
}

export function formatTimeSlot(slotId: number): string {
  const [start, end] = getTimeSlotRange(slotId);
  return `${start.toString().padStart(2, '0')}:00 - ${end.toString().padStart(2, '0')}:00`;
}

export function calculateFinalPrice(officialPrice: number, discountRate: number): number {
  return Number((officialPrice * discountRate).toFixed(6));
}

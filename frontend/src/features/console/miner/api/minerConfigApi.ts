/**
 * 矿工配置 API 客户端
 * 支持定价策略、配额管理、时间段控制
 */

import apiClient from '@/services/api/client';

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
  return await apiClient.get(`${API_BASE}/config`);
}

export async function updateMinerConfig(config: Partial<MinerUserConfig>): Promise<MinerUserConfig> {
  return await apiClient.put(`${API_BASE}/config`, config);
}

export async function toggleMinerService(enabled: boolean): Promise<MinerUserConfig> {
  return await apiClient.post(`${API_BASE}/config/toggle`, { enabled });
}

// ============================================
// 定价策略管理
// ============================================

export async function getModelPricing(): Promise<ModelPricingConfig[]> {
  return await apiClient.get(`${API_BASE}/pricing`);
}

export async function updateModelPricing(
  modelId: string,
  discountRate: number
): Promise<ModelPricingConfig> {
  return await apiClient.put(`${API_BASE}/pricing`, { model_id: modelId, discount_rate: discountRate });
}

export async function batchUpdateDiscount(discountRate: number): Promise<void> {
  await apiClient.put(`${API_BASE}/pricing/discount`, { discount_rate: discountRate });
}

// ============================================
// 时间段控制
// ============================================

export async function getTimeSlots(): Promise<TimeSlotConfig[]> {
  return await apiClient.get(`${API_BASE}/time-slots`);
}

export async function updateTimeSlot(
  slotId: number,
  enabled: boolean,
  discountRate?: number
): Promise<TimeSlotConfig> {
  return await apiClient.put(`${API_BASE}/time-slots`, { slot_id: slotId, enabled, discount_rate: discountRate });
}

export async function batchUpdateTimeSlots(
  slots: Array<{ slot_id: number; enabled: boolean; discount_rate?: number }>
): Promise<void> {
  await apiClient.post(`${API_BASE}/time-slots/batch`, { slots });
}

// ============================================
// 配额管理
// ============================================

export async function getQuotaInfo(): Promise<QuotaInfo> {
  return await apiClient.get(`${API_BASE}/quota`);
}

export async function getQuotaUsage(days: number = 7): Promise<Array<{ date: string; used: number }>> {
  return await apiClient.get(`${API_BASE}/quota/usage`, { days });
}

// ============================================
// 服务状态
// ============================================

export async function getServiceStatus(): Promise<ServiceStatus> {
  return await apiClient.get(`${API_BASE}/status`);
}

export async function checkServiceAvailability(): Promise<{ available: boolean; reason?: string }> {
  return await apiClient.post(`${API_BASE}/status/check`, {});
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

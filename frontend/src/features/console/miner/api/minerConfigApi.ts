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
  const response = await apiClient.get(`${API_BASE}/config`);
  return response.data;
}

export async function updateMinerConfig(config: Partial<MinerUserConfig>): Promise<MinerUserConfig> {
  const response = await apiClient.put(`${API_BASE}/config`, config);
  return response.data;
}

export async function toggleMinerService(enabled: boolean): Promise<MinerUserConfig> {
  const response = await apiClient.post(`${API_BASE}/config/toggle`, { enabled });
  return response.data;
}

// ============================================
// 定价策略管理
// ============================================

export async function getModelPricing(): Promise<ModelPricingConfig[]> {
  const response = await apiClient.get(`${API_BASE}/pricing`);
  return response.data;
}

export async function updateModelPricing(
  modelId: string,
  discountRate: number
): Promise<ModelPricingConfig> {
  const response = await apiClient.put(`${API_BASE}/pricing`, { model_id: modelId, discount_rate: discountRate });
  return response.data;
}

export async function batchUpdateDiscount(discountRate: number): Promise<void> {
  await apiClient.put(`${API_BASE}/pricing/discount`, { discount_rate: discountRate });
}

// ============================================
// 时间段控制
// ============================================

export async function getTimeSlots(): Promise<TimeSlotConfig[]> {
  const response = await apiClient.get(`${API_BASE}/time-slots`);
  return response.data;
}

export async function updateTimeSlot(
  slotId: number,
  enabled: boolean,
  discountRate?: number
): Promise<TimeSlotConfig> {
  const response = await apiClient.put(`${API_BASE}/time-slots`, { slot_id: slotId, enabled, discount_rate: discountRate });
  return response.data;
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
  const response = await apiClient.get(`${API_BASE}/quota`);
  return response.data;
}

export async function getQuotaUsage(days: number = 7): Promise<Array<{ date: string; used: number }>> {
  const response = await apiClient.get(`${API_BASE}/quota/usage`, { days });
  return response.data;
}

// ============================================
// 服务状态
// ============================================

export async function getServiceStatus(): Promise<ServiceStatus> {
  const response = await apiClient.get(`${API_BASE}/status`);
  return response.data;
}

export async function checkServiceAvailability(): Promise<{ available: boolean; reason?: string }> {
  const response = await apiClient.post(`${API_BASE}/status/check`, {});
  return response.data;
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

import { apiClient } from '@/services/api';
import type { AIModel, ModelDetail, ModelPreference } from '../types';

export interface FetchModelsParams {
  limit?: number;
  offset?: number;
  category?: string;
  search?: string;
}

export async function fetchAIModels(params: FetchModelsParams = {}): Promise<AIModel[]> {
  const { data } = await apiClient.get('/v1/ai-models', { params });
  return data;
}

export async function fetchModelDetail(modelId: string): Promise<ModelDetail> {
  const { data } = await apiClient.get(`/v1/ai-models/${modelId}`);
  return data;
}

export async function fetchBrands(): Promise<string[]> {
  const { data } = await apiClient.get('/v1/ai-models/brands');
  return data;
}

export async function fetchCategories(): Promise<string[]> {
  const { data } = await apiClient.get('/v1/ai-models/categories');
  return data;
}

export async function saveModelPreference(preference: ModelPreference): Promise<void> {
  await apiClient.post('/v1/model-preferences', preference);
}

export async function getModelPreference(params: { preference_type: string }): Promise<ModelPreference | null> {
  const { data } = await apiClient.get('/v1/model-preferences', { params });
  return data;
}

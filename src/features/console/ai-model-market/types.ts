// Shared type definitions for AI Model Market

export interface ProviderCount {
  official: number;
  community: number;
  total: number;
}

export interface ModelProvider {
  id: string;
  type: 'official' | 'community';
  name: string;
  pricing: {
    price: number;
    currency: string;
    unit: string;
  };
  performance: {
    latency: number; // in ms
    availability: number; // percentage
    successRate: number; // percentage
  };
  reputation?: {
    score: number; // 0-5
    reviews: number;
  };
  staking?: {
    amount: number;
    token: string;
  };
  discount?: string;
}

export interface OfficialPricing {
  input: number;
  output: number;
  currency: string;
  unit: string;
  updatedAt: string;
  source: string;
}

export interface ModelDetail {
  id: string;
  name: string;
  provider: string;
  category: 'llm' | 'embedding' | 'image-gen' | 'image-understanding' | 'speech' | 'audio' | 'video';
  capabilities: string[];
  description: string;
  descriptionEn: string;
  pricing: {
    official: OfficialPricing;
  };
  providers: ModelProvider[];
  stats?: {
    calls24h: number;
    avgLatency: number;
    successRate: number;
  };
}

export interface AIModel {
  id: string;
  name: string;
  provider: string;
  type: 'online' | 'local';
  category: 'llm' | 'embedding' | 'image-gen' | 'image-understanding' | 'speech' | 'audio' | 'video';
  isOfficial: boolean;
  capabilities?: string[];
  description: string;
  descriptionEn: string;
  providerCount?: ProviderCount;
  officialPrice: string;
  platformPrice: string;
  priceRatio: string;
  discount?: string;
  status: 'active' | 'inactive' | 'maintenance';
  latency: string;
  accuracy: string;
  color: string;
  icon: string;
  usage: number;
  lastUsed?: Date;
}

export interface OraclePrice {
  symbol: string;
  price: number;
  change24h: number;
  lastUpdate: string;
}

export interface MarketStats {
  calls_24h: number;
  ait_consumption: number;
  official_models_count: number;
  community_models_count: number;
}

export interface ModelPreference {
  model_id: string;
  preference_type: string;
}

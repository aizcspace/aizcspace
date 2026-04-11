/**
 * AI模型数据转换工具
 * 将数据库原始数据和矿工数据转换为前端展示格式
 */

import { AIModel as DBModel } from '../../../../services/adminApi-aimodels';
import { AIModel as UIModel } from '../types';
import { MinerProvider } from '../api/minerApi';

/**
 * 将数据库模型数据转换为UI展示格式
 */
export function transformDBModelToUI(dbModel: DBModel): UIModel {
  const officialPricing = dbModel.official_pricing || {};
  const platformPricing = dbModel.platform_pricing || {};

  const officialPrice = formatPrice(officialPricing);
  const platformPrice = formatPrice(platformPricing);
  const priceRatio = dbModel.price_ratio || '1.0';
  const discount = dbModel.discount_percent ? `${dbModel.discount_percent}%` : undefined;

  const isOfficial = (dbModel.official_provider_count || 0) > 0;
  const type = isOfficial ? 'online' : 'local';

  const providerCount = {
    official: dbModel.official_provider_count || 0,
    community: dbModel.community_provider_count || 0,
    total: (dbModel.official_provider_count || 0) + (dbModel.community_provider_count || 0),
  };

  const latency = dbModel.avg_latency ? `${dbModel.avg_latency}ms` : 'N/A';
  const accuracy = dbModel.accuracy_rate ? `${dbModel.accuracy_rate}%` : 'N/A';

  const color = dbModel.color || getCategoryColor(dbModel.category_code);
  const icon = dbModel.icon || getCategoryIcon(dbModel.category_code);

  return {
    id: dbModel.id,
    name: dbModel.name,
    provider: dbModel.brand_name || 'Unknown',
    type,
    category: mapCategoryCode(dbModel.category_code),
    isOfficial,
    capabilities: dbModel.capabilities || [],
    description: dbModel.description_zh || dbModel.description || '',
    descriptionEn: dbModel.description || '',
    providerCount,
    officialPrice,
    platformPrice,
    priceRatio,
    discount,
    status: mapStatus(dbModel.status),
    latency,
    accuracy,
    color,
    icon,
    usage: dbModel.usage_count || 0,
    lastUsed: dbModel.last_used_at ? new Date(dbModel.last_used_at) : undefined,
  };
}

/**
 * 将矿工数据转换为UI模型格式
 */
export function transformMinerToUI(miner: MinerProvider): UIModel {
  const officialPrice = `$${miner.price_usd_per_1m.toFixed(3)}/1M tokens`;
  const platformPrice = `${miner.price_ait_per_1m.toFixed(2)} AIT/1M tokens`;

  const discount = miner.price_ait_per_1m < miner.price_usd_per_1m * 0.9
    ? `${((1 - miner.price_ait_per_1m / miner.price_usd_per_1m) * 100).toFixed(0)}%`
    : undefined;

  return {
    id: miner.id,
    name: miner.model_name,
    provider: `Miner ${miner.wallet_address.slice(0, 6)}...${miner.wallet_address.slice(-4)}`,
    type: 'local',
    category: inferCategoryFromModel(miner.model_name),
    isOfficial: false,
    capabilities: [],
    description: `社区矿工提供的 ${miner.model_name} 模型服务`,
    descriptionEn: `Community miner providing ${miner.model_name} model service`,
    providerCount: {
      official: 0,
      community: 1,
      total: 1,
    },
    officialPrice,
    platformPrice,
    priceRatio: (miner.price_ait_per_1m / miner.price_usd_per_1m).toFixed(2),
    discount,
    status: miner.status === 'active' ? 'active' : 'inactive',
    latency: 'N/A',
    accuracy: `${(miner.reputation / 5 * 100).toFixed(0)}%`,
    color: getCategoryColor(inferCategoryFromModel(miner.model_name)),
    icon: getCategoryIcon(inferCategoryFromModel(miner.model_name)),
    usage: miner.total_requests,
    lastUsed: miner.last_heartbeat ? new Date(miner.last_heartbeat) : undefined,
  };
}

/**
 * 从模型名称推断分类
 */
function inferCategoryFromModel(modelName: string): UIModel['category'] {
  const name = modelName.toLowerCase();

  if (name.includes('embed')) return 'embedding';
  if (name.includes('vision') || name.includes('image')) return 'image-understanding';
  if (name.includes('dall-e') || name.includes('stable-diffusion')) return 'image-gen';
  if (name.includes('whisper') || name.includes('tts')) return 'speech';
  if (name.includes('audio')) return 'audio';
  if (name.includes('video')) return 'video';

  return 'llm';
}

/**
 * 格式化价格
 */
function formatPrice(pricing: any): string {
  if (!pricing || typeof pricing !== 'object') {
    return 'N/A';
  }

  const input = pricing.input || pricing.input_price || 0;
  const output = pricing.output || pricing.output_price || 0;

  if (input === 0 && output === 0) {
    return 'Free';
  }

  if (input === output) {
    return `$${input.toFixed(3)}/1K tokens`;
  }

  return `$${input.toFixed(3)}/$${output.toFixed(3)}`;
}

/**
 * 映射分类代码到前端类型
 */
function mapCategoryCode(code?: string): UIModel['category'] {
  const mapping: Record<string, UIModel['category']> = {
    'llm': 'llm',
    'text-generation': 'llm',
    'embedding': 'embedding',
    'text-embedding': 'embedding',
    'image-generation': 'image-gen',
    'image-gen': 'image-gen',
    'image-understanding': 'image-understanding',
    'vision': 'image-understanding',
    'speech': 'speech',
    'tts': 'speech',
    'stt': 'speech',
    'audio': 'audio',
    'video': 'video',
  };

  return mapping[code?.toLowerCase() || ''] || 'llm';
}

/**
 * 映射状态
 */
function mapStatus(status?: string): UIModel['status'] {
  const mapping: Record<string, UIModel['status']> = {
    'active': 'active',
    'enabled': 'active',
    'inactive': 'inactive',
    'disabled': 'inactive',
    'maintenance': 'maintenance',
  };

  return mapping[status?.toLowerCase() || ''] || 'active';
}

/**
 * 根据分类获取颜色
 */
function getCategoryColor(code?: string): string {
  const colors: Record<string, string> = {
    'llm': 'from-blue-500 to-cyan-500',
    'text-generation': 'from-blue-500 to-cyan-500',
    'embedding': 'from-purple-500 to-pink-500',
    'text-embedding': 'from-purple-500 to-pink-500',
    'image-generation': 'from-green-500 to-emerald-500',
    'image-gen': 'from-green-500 to-emerald-500',
    'image-understanding': 'from-orange-500 to-red-500',
    'vision': 'from-orange-500 to-red-500',
    'speech': 'from-indigo-500 to-purple-500',
    'tts': 'from-indigo-500 to-purple-500',
    'stt': 'from-indigo-500 to-purple-500',
    'audio': 'from-pink-500 to-rose-500',
    'video': 'from-red-500 to-orange-500',
  };

  return colors[code?.toLowerCase() || ''] || 'from-slate-500 to-gray-500';
}

/**
 * 根据分类获取图标
 */
function getCategoryIcon(code?: string): string {
  const icons: Record<string, string> = {
    'llm': '🤖',
    'text-generation': '✍️',
    'embedding': '🔢',
    'text-embedding': '🔢',
    'image-generation': '🎨',
    'image-gen': '🎨',
    'image-understanding': '👁️',
    'vision': '👁️',
    'speech': '🎤',
    'tts': '🔊',
    'stt': '🎙️',
    'audio': '🎵',
    'video': '🎬',
  };

  return icons[code?.toLowerCase() || ''] || '🤖';
}

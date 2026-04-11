// 环境变量配置

/**
 * API基础URL
 */
export const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8051';

/**
 * WebSocket基础URL
 */
export const WS_BASE_URL = import.meta.env.VITE_WS_URL || 'ws://localhost:8051';

/**
 * 网关URL
 */
export const GATEWAY_URL = import.meta.env.VITE_GATEWAY_URL || 'http://localhost:8051';

/**
 * 是否开发环境
 */
export const IS_DEV = import.meta.env.DEV;

/**
 * 是否生产环境
 */
export const IS_PROD = import.meta.env.PROD;

/**
 * 应用版本
 */
export const APP_VERSION = import.meta.env.VITE_APP_VERSION || '1.0.0';

/**
 * AIZC配置
 */
export const AIZC_CONFIG = {
  apiUrl: `${API_BASE_URL}/api/v1/aizc`,
  wsUrl: `${WS_BASE_URL}/ws/aizc`,
  defaultModel: import.meta.env.VITE_AIZC_DEFAULT_MODEL || 'claude-4-opus',
  maxTokens: parseInt(import.meta.env.VITE_AIZC_MAX_TOKENS || '4096'),
  temperature: parseFloat(import.meta.env.VITE_AIZC_TEMPERATURE || '0.7'),
};

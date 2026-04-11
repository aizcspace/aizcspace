// 简化的API服务配置

import { apiClient as originalApiClient } from './api/client';

// 重新导出 apiClient 以保持兼容性
export const apiClient = originalApiClient;

export const API_CONFIG = {
  // 使用外部域名访问后端服务（浏览器可访问）
  BASE_URL: 'https://gateway.aizcspace.com',
  AUTH_BASE_URL: 'https://gateway.aizcspace.com',
  AUTH_LOGIN_PATH: '/api/v1/auth/login',
  TIMEOUT: 10000,
  // Keycloak配置 - 使用外部域名
  KEYCLOAK_URL: 'https://auth.aizcspace.com',
  KEYCLOAK_REALM: 'gaas-platform',
  KEYCLOAK_CLIENT_ID: 'gaas-frontend',
  // K8S服务地址（仅用于服务端调用）
  K8S_GATEWAY_URL: 'http://gaas-gateway.gaas-platform.svc.cluster.local',
  K8S_USER_SYNC_URL: 'http://gaas-user-svc.gaas-platform.svc.cluster.local:3000',
};
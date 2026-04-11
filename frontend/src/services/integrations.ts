/**
 * 外部集成管理 API 适配器
 *
 * 支持 Slack、GitHub、AWS S3、Webhook 等集成
 */

import { apiClient } from './api';

export type IntegrationType = 'slack' | 'github' | 'aws_s3' | 'webhook' | 'ai_assistant' | 'database';

export interface Integration {
  id: number;
  projectId: string;
  projectName?: string;
  integrationType: IntegrationType;
  name: string;
  status: 'connected' | 'disconnected' | 'error';
  config?: Record<string, any>;
  lastSyncedAt?: string;
  createdAt: string;
  updatedAt: string;
}

export interface SlackIntegrationConfig {
  projectId: string;
  webhookUrl: string;
  name?: string;
}

export interface GitHubIntegrationConfig {
  projectId: string;
  accessToken: string;
  repo: string; // 格式: owner/repo
  name?: string;
}

export interface AWSS3IntegrationConfig {
  projectId: string;
  accessKeyId: string;
  secretAccessKey: string;
  region: string;
  bucket: string;
  name?: string;
}

export interface WebhookIntegrationConfig {
  projectId: string;
  url: string;
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  headers?: Record<string, string>;
  authType?: 'none' | 'bearer' | 'basic';
  authToken?: string;
  name?: string;
}

/**
 * 列出所有集成
 */
export async function listIntegrations(params?: {
  projectId?: string;
  integrationType?: IntegrationType;
}): Promise<Integration[]> {
  const data = await apiClient.get('/v2/integrations', params);
  return data.data || [];
}

/**
 * 获取集成详情
 */
export async function getIntegration(id: number): Promise<Integration> {
  const { data } = await apiClient.get(`/v2/integrations/${id}`);
  return data.data;
}

/**
 * 连接 Slack
 */
export async function connectSlack(config: SlackIntegrationConfig): Promise<{
  id: number;
  integrationType: string;
  status: string;
}> {
  const { data } = await apiClient.post('/v2/integrations/slack/connect', config);
  return data.data;
}

/**
 * 连接 GitHub
 */
export async function connectGitHub(config: GitHubIntegrationConfig): Promise<{
  id: number;
  integrationType: string;
  repo: string;
  status: string;
}> {
  const { data } = await apiClient.post('/v2/integrations/github/connect', config);
  return data.data;
}

/**
 * 连接 AWS S3
 */
export async function connectAWSS3(config: AWSS3IntegrationConfig): Promise<{
  id: number;
  integrationType: string;
  bucket: string;
  region: string;
  status: string;
}> {
  const { data } = await apiClient.post('/v2/integrations/aws_s3/connect', config);
  return data.data;
}

/**
 * 连接通用 Webhook
 */
export async function connectWebhook(config: WebhookIntegrationConfig): Promise<{
  id: number;
  integrationType: string;
  status: string;
}> {
  const { data } = await apiClient.post('/v2/integrations/webhook/connect', config);
  return data.data;
}

/**
 * 更新集成配置
 */
export async function updateIntegration(
  id: number,
  updates: {
    name?: string;
    config?: Record<string, any>;
    status?: 'connected' | 'disconnected' | 'error';
  }
): Promise<void> {
  await apiClient.put(`/v2/integrations/${id}`, updates);
}

/**
 * 删除集成
 */
export async function deleteIntegration(id: number): Promise<void> {
  await apiClient.delete(`/v2/integrations/${id}`);
}

/**
 * 测试集成连接
 */
export async function testIntegration(id: number): Promise<{
  success: boolean;
  message: string;
}> {
  const { data } = await apiClient.post(`/v2/integrations/${id}/test`);
  return data.data;
}

/**
 * 集成类型元数据
 */
export const integrationTypeMetadata: Record<IntegrationType, {
  label: string;
  icon: string;
  description: string;
  fields: Array<{
    name: string;
    label: string;
    type: 'text' | 'password' | 'select';
    required: boolean;
    placeholder?: string;
    options?: Array<{ value: string; label: string }>;
  }>;
}> = {
  slack: {
    label: 'Slack',
    icon: '💬',
    description: '接收通知和执行工作流',
    fields: [
      {
        name: 'name',
        label: '集成名称',
        type: 'text',
        required: false,
        placeholder: 'Slack Integration'
      },
      {
        name: 'webhookUrl',
        label: 'Incoming Webhook URL',
        type: 'text',
        required: true,
        placeholder: 'https://hooks.slack.com/services/...'
      }
    ]
  },
  github: {
    label: 'GitHub',
    icon: '🐙',
    description: 'PR 审查、Issue 管理、代码同步',
    fields: [
      {
        name: 'name',
        label: '集成名称',
        type: 'text',
        required: false,
        placeholder: 'GitHub Integration'
      },
      {
        name: 'accessToken',
        label: 'Personal Access Token',
        type: 'password',
        required: true,
        placeholder: 'ghp_...'
      },
      {
        name: 'repo',
        label: '仓库',
        type: 'text',
        required: true,
        placeholder: 'owner/repository'
      }
    ]
  },
  aws_s3: {
    label: 'AWS S3',
    icon: '☁️',
    description: '文件存储和备份',
    fields: [
      {
        name: 'name',
        label: '集成名称',
        type: 'text',
        required: false,
        placeholder: 'AWS S3 Integration'
      },
      {
        name: 'accessKeyId',
        label: 'Access Key ID',
        type: 'text',
        required: true,
        placeholder: 'AKIA...'
      },
      {
        name: 'secretAccessKey',
        label: 'Secret Access Key',
        type: 'password',
        required: true,
        placeholder: '...'
      },
      {
        name: 'region',
        label: 'AWS Region',
        type: 'select',
        required: true,
        options: [
          { value: 'us-east-1', label: 'US East (N. Virginia)' },
          { value: 'us-west-2', label: 'US West (Oregon)' },
          { value: 'eu-west-1', label: 'Europe (Ireland)' },
          { value: 'ap-southeast-1', label: 'Asia Pacific (Singapore)' }
        ]
      },
      {
        name: 'bucket',
        label: 'S3 Bucket Name',
        type: 'text',
        required: true,
        placeholder: 'my-bucket'
      }
    ]
  },
  webhook: {
    label: 'Webhook',
    icon: '🔗',
    description: '通用 HTTP Webhook 集成',
    fields: [
      {
        name: 'name',
        label: '集成名称',
        type: 'text',
        required: false,
        placeholder: 'Webhook Integration'
      },
      {
        name: 'url',
        label: 'Webhook URL',
        type: 'text',
        required: true,
        placeholder: 'https://example.com/webhook'
      },
      {
        name: 'method',
        label: 'HTTP Method',
        type: 'select',
        required: false,
        options: [
          { value: 'POST', label: 'POST' },
          { value: 'GET', label: 'GET' },
          { value: 'PUT', label: 'PUT' },
          { value: 'DELETE', label: 'DELETE' }
        ]
      },
      {
        name: 'authType',
        label: 'Authentication Type',
        type: 'select',
        required: false,
        options: [
          { value: 'none', label: 'None' },
          { value: 'bearer', label: 'Bearer Token' },
          { value: 'basic', label: 'Basic Auth' }
        ]
      },
      {
        name: 'authToken',
        label: 'Auth Token',
        type: 'password',
        required: false,
        placeholder: '...'
      }
    ]
  },
  ai_assistant: {
    label: 'AI Assistant',
    icon: '🤖',
    description: 'ChatGPT、Claude 等 AI 助手',
    fields: []
  },
  database: {
    label: 'Database',
    icon: '🗄️',
    description: 'MySQL、PostgreSQL 等数据库',
    fields: []
  }
};

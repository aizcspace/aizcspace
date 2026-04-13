/**
 * DIFY插件服务层
 * 提供插件市场、安装、配置等功能
 */

import { apiClient } from './api-simple'

export interface DifyPlugin {
  plugin_id: string
  unique_identifier: string // org/name格式
  name: string
  author: string
  version: string
  category: 'trigger' | 'tool' | 'model'
  manifest: DifyPluginManifest
  installed?: boolean
  installed_at?: string
}

export interface DifyPluginManifest {
  api_version: string
  auth?: {
    type: 'none' | 'api_key' | 'oauth' | 'basic_auth'
    credentials_schema?: Array<{
      name: string
      label: Record<string, string>
      type: string
      required: boolean
    }>
  }
  trigger?: {
    events: Array<{
      name: string
      display_name: string
      description: string
      parameters: Array<{
        name: string
        type: string
        required: boolean
        description?: string
      }>
      output_schema: {
        type: string
        properties: Record<string, any>
      }
    }>
  }
  tool?: {
    name: string
    display_name: string
    description: string
    parameters: Array<{
      name: string
      type: string
      required: boolean
      description?: string
    }>
    output_schema: {
      type: string
      properties: Record<string, any>
    }
  }
}

/**
 * 获取DIFY插件列表
 */
export async function listDifyPlugins(params?: {
  category?: 'trigger' | 'tool'
  search?: string
  page?: number
  pageSize?: number
}): Promise<DifyPlugin[]> {
  try {
    const data = await apiClient.get<any>('/v2/dify/plugins', params)
    return data.items || data || []
  } catch (error) {
    console.error('Failed to list DIFY plugins:', error)
    return []
  }
}

/**
 * 获取插件详情
 */
export async function getDifyPlugin(uniqueIdentifier: string): Promise<DifyPlugin | null> {
  try {
    const data = await apiClient.get<any>(
      `/v2/dify/plugins/${encodeURIComponent(uniqueIdentifier)}`
    )
    return data
  } catch (error) {
    console.error('Failed to get DIFY plugin:', error)
    return null
  }
}

/**
 * 安装插件
 */
export async function installDifyPlugin(uniqueIdentifier: string): Promise<{ success: boolean; message?: string }> {
  try {
    const data = await apiClient.post<any>('/v2/dify/plugins/install', {
      unique_identifier: uniqueIdentifier,
    })
    return { success: true, ...data }
  } catch (error: any) {
    console.error('Failed to install DIFY plugin:', error)
    return {
      success: false,
      message: error.response?.data?.message || error.message || '安装失败',
    }
  }
}

/**
 * 获取已安装插件列表
 */
export async function listInstalledDifyPlugins(): Promise<DifyPlugin[]> {
  try {
    const data = await apiClient.get<any>('/v2/dify/plugins/installed')
    return data.items || data || []
  } catch (error) {
    console.error('Failed to list installed DIFY plugins:', error)
    return []
  }
}

/**
 * 配置插件认证
 */
export async function configureDifyPluginAuth(
  pluginId: string,
  authConfig: Record<string, any>
): Promise<{ success: boolean; message?: string }> {
  try {
    const data = await apiClient.post<any>(
      `/v2/dify/plugins/${pluginId}/auth`,
      authConfig
    )
    return { success: true, ...data }
  } catch (error: any) {
    console.error('Failed to configure DIFY plugin auth:', error)
    return {
      success: false,
      message: error.response?.data?.message || error.message || '配置失败',
    }
  }
}

/**
 * 获取插件触发器订阅列表
 */
export async function getDifyPluginSubscriptions(pluginId: string): Promise<Array<{
  id: string
  name: string
  status: string
  created_at: string
}>> {
  try {
    const data = await apiClient.get<any>(`/v2/dify/plugins/${pluginId}/subscriptions`)
    return data.items || data || []
  } catch (error) {
    console.error('Failed to get plugin subscriptions:', error)
    return []
  }
}

/**
 * 创建插件触发器订阅
 */
export async function createDifyPluginSubscription(
  pluginId: string,
  eventName: string,
  config: Record<string, any>
): Promise<{ success: boolean; subscriptionId?: string; message?: string }> {
  try {
    const data = await apiClient.post<any>(`/v2/dify/plugins/${pluginId}/subscriptions`, {
      event_name: eventName,
      config,
    })
    return { success: true, subscriptionId: data.id, ...data }
  } catch (error: any) {
    console.error('Failed to create plugin subscription:', error)
    return {
      success: false,
      message: error.response?.data?.message || error.message || '创建失败',
    }
  }
}


/**
 * 工作流插件服务层
 * 本地插件注册表，提供插件列表、安装等功能
 */

export interface WorkflowPlugin {
  plugin_id: string
  unique_identifier: string // org/name格式
  name: string
  nameEn?: string
  author: string
  version: string
  category: 'trigger' | 'tool' | 'model'
  manifest: WorkflowPluginManifest
  installed?: boolean
  installed_at?: string
  description?: string
  descriptionEn?: string
  icon?: string
  tags?: string[]
}

export interface WorkflowPluginManifest {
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
      display_name_en?: string
      description: string
      description_en?: string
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
    display_name_en?: string
    description: string
    description_en?: string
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
 * 本地插件注册表
 * 这里定义所有可用的插件
 */
const PLUGIN_REGISTRY: WorkflowPlugin[] = [
  // 示例：触发器插件
  {
    plugin_id: 'webhook-trigger-001',
    unique_identifier: 'system/webhook-trigger',
    name: 'Webhook触发器',
    nameEn: 'Webhook Trigger',
    author: 'System',
    version: '1.0.0',
    category: 'trigger',
    description: '接收HTTP Webhook请求并触发工作流',
    descriptionEn: 'Receive HTTP webhook requests and trigger workflows',
    manifest: {
      api_version: '1.0',
      trigger: {
        events: [
          {
            name: 'webhook_received',
            display_name: 'Webhook接收',
            display_name_en: 'Webhook Received',
            description: '当收到Webhook请求时触发',
            description_en: 'Triggered when a webhook request is received',
            parameters: [
              {
                name: 'method',
                type: 'string',
                required: false,
                description: 'HTTP方法（GET/POST等）',
              },
            ],
            output_schema: {
              type: 'object',
              properties: {
                body: { type: 'object', description: '请求体' },
                headers: { type: 'object', description: '请求头' },
                query: { type: 'object', description: '查询参数' },
              },
            },
          },
        ],
      },
    },
  },
  // 示例：工具插件
  {
    plugin_id: 'http-request-tool-001',
    unique_identifier: 'system/http-request',
    name: 'HTTP请求工具',
    nameEn: 'HTTP Request Tool',
    author: 'System',
    version: '1.0.0',
    category: 'tool',
    description: '发送HTTP请求并获取响应',
    descriptionEn: 'Send HTTP requests and get responses',
    manifest: {
      api_version: '1.0',
      tool: {
        name: 'http_request',
        display_name: 'HTTP请求',
        display_name_en: 'HTTP Request',
        description: '发送HTTP请求',
        description_en: 'Send HTTP request',
        parameters: [
          {
            name: 'url',
            type: 'string',
            required: true,
            description: '请求URL',
          },
          {
            name: 'method',
            type: 'string',
            required: false,
            description: 'HTTP方法',
          },
          {
            name: 'headers',
            type: 'object',
            required: false,
            description: '请求头',
          },
          {
            name: 'body',
            type: 'object',
            required: false,
            description: '请求体',
          },
        ],
        output_schema: {
          type: 'object',
          properties: {
            status: { type: 'number', description: 'HTTP状态码' },
            headers: { type: 'object', description: '响应头' },
            body: { type: 'any', description: '响应体' },
          },
        },
      },
    },
  },
  {
    plugin_id: 'slack-notify-tool-001',
    unique_identifier: 'system/slack-notify',
    name: 'Slack通知',
    nameEn: 'Slack Notification',
    author: 'System',
    version: '1.0.0',
    category: 'tool',
    description: '发送Slack消息通知',
    descriptionEn: 'Send Slack message notifications',
    manifest: {
      api_version: '1.0',
      auth: {
        type: 'api_key',
        credentials_schema: [
          {
            name: 'webhook_url',
            label: { zh: 'Webhook URL', en: 'Webhook URL' },
            type: 'string',
            required: true,
          },
        ],
      },
      tool: {
        name: 'slack_notify',
        display_name: 'Slack通知',
        display_name_en: 'Slack Notify',
        description: '发送消息到Slack频道',
        description_en: 'Send message to Slack channel',
        parameters: [
          {
            name: 'channel',
            type: 'string',
            required: false,
            description: '频道名称',
          },
          {
            name: 'message',
            type: 'string',
            required: true,
            description: '消息内容',
          },
        ],
        output_schema: {
          type: 'object',
          properties: {
            success: { type: 'boolean', description: '是否成功' },
            message_ts: { type: 'string', description: '消息时间戳' },
          },
        },
      },
    },
  },
]

// 本地存储键名
const INSTALLED_PLUGINS_KEY = 'workflow_installed_plugins'

/**
 * 获取已安装插件列表（从localStorage）
 */
function getInstalledPlugins(): string[] {
  try {
    const stored = localStorage.getItem(INSTALLED_PLUGINS_KEY)
    return stored ? JSON.parse(stored) : []
  } catch {
    return []
  }
}

/**
 * 保存已安装插件列表（到localStorage）
 */
function saveInstalledPlugins(pluginIds: string[]): void {
  try {
    localStorage.setItem(INSTALLED_PLUGINS_KEY, JSON.stringify(pluginIds))
  } catch (error) {
    console.error('Failed to save installed plugins:', error)
  }
}

/**
 * 获取插件列表
 */
export async function listWorkflowPlugins(params?: {
  category?: 'trigger' | 'tool'
  search?: string
  page?: number
  pageSize?: number
}): Promise<WorkflowPlugin[]> {
  // 模拟异步操作
  await new Promise(resolve => setTimeout(resolve, 100))
  
  let plugins = [...PLUGIN_REGISTRY]
  const installedIds = getInstalledPlugins()
  
  // 标记已安装的插件
  plugins = plugins.map(p => ({
    ...p,
    installed: installedIds.includes(p.unique_identifier),
  }))
  
  // 按类别筛选
  if (params?.category) {
    plugins = plugins.filter(p => p.category === params.category)
  }
  
  // 搜索筛选
  if (params?.search) {
    const searchLower = params.search.toLowerCase()
    plugins = plugins.filter(p => 
      p.name.toLowerCase().includes(searchLower) ||
      p.nameEn?.toLowerCase().includes(searchLower) ||
      p.description?.toLowerCase().includes(searchLower) ||
      p.descriptionEn?.toLowerCase().includes(searchLower) ||
      p.unique_identifier.toLowerCase().includes(searchLower)
    )
  }
  
  return plugins
}

/**
 * 获取插件详情
 */
export async function getWorkflowPlugin(uniqueIdentifier: string): Promise<WorkflowPlugin | null> {
  await new Promise(resolve => setTimeout(resolve, 50))
  
  const plugin = PLUGIN_REGISTRY.find(p => p.unique_identifier === uniqueIdentifier)
  if (!plugin) return null
  
  const installedIds = getInstalledPlugins()
  return {
    ...plugin,
    installed: installedIds.includes(plugin.unique_identifier),
  }
}

/**
 * 安装插件
 */
export async function installWorkflowPlugin(uniqueIdentifier: string): Promise<{ success: boolean; message?: string }> {
  await new Promise(resolve => setTimeout(resolve, 300))
  
  const plugin = PLUGIN_REGISTRY.find(p => p.unique_identifier === uniqueIdentifier)
  if (!plugin) {
    return {
      success: false,
      message: 'Plugin not found',
    }
  }
  
  const installedIds = getInstalledPlugins()
  if (installedIds.includes(uniqueIdentifier)) {
    return {
      success: true,
      message: 'Plugin already installed',
    }
  }
  
  installedIds.push(uniqueIdentifier)
  saveInstalledPlugins(installedIds)
  
  return {
    success: true,
    message: 'Plugin installed successfully',
  }
}

/**
 * 卸载插件
 */
export async function uninstallWorkflowPlugin(uniqueIdentifier: string): Promise<{ success: boolean; message?: string }> {
  await new Promise(resolve => setTimeout(resolve, 200))
  
  const installedIds = getInstalledPlugins()
  const index = installedIds.indexOf(uniqueIdentifier)
  
  if (index === -1) {
    return {
      success: false,
      message: 'Plugin not installed',
    }
  }
  
  installedIds.splice(index, 1)
  saveInstalledPlugins(installedIds)
  
  return {
    success: true,
    message: 'Plugin uninstalled successfully',
  }
}

/**
 * 获取已安装插件列表
 */
export async function listInstalledWorkflowPlugins(): Promise<WorkflowPlugin[]> {
  await new Promise(resolve => setTimeout(resolve, 50))
  
  const installedIds = getInstalledPlugins()
  const plugins = PLUGIN_REGISTRY
    .filter(p => installedIds.includes(p.unique_identifier))
    .map(p => ({ ...p, installed: true }))
  
  return plugins
}

/**
 * 配置插件认证
 */
export async function configureWorkflowPluginAuth(
  pluginId: string,
  authConfig: Record<string, any>
): Promise<{ success: boolean; message?: string }> {
  await new Promise(resolve => setTimeout(resolve, 200))
  
  // 保存到localStorage
  const authKey = `workflow_plugin_auth_${pluginId}`
  try {
    localStorage.setItem(authKey, JSON.stringify(authConfig))
    return { success: true, message: 'Auth configured' }
  } catch (error) {
    return { success: false, message: 'Failed to save auth config' }
  }
}

/**
 * 获取插件认证配置
 */
export function getWorkflowPluginAuth(pluginId: string): Record<string, any> | null {
  const authKey = `workflow_plugin_auth_${pluginId}`
  try {
    const stored = localStorage.getItem(authKey)
    return stored ? JSON.parse(stored) : null
  } catch {
    return null
  }
}





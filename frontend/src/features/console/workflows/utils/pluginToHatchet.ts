/**
 * 插件到HATCHET的转换工具
 * 将插件节点转换为HATCHET可执行的Step格式
 */

import type { WorkflowNode, WorkflowDsl } from './dslGraphAdapter'

export interface HatchetStep {
  stepId: string
  stepType: string
  config: Record<string, any>
  retry?: {
    max: number
    backoff?: 'exponential' | 'linear'
  }
  timeout?: number
}

export interface HatchetWorkflow {
  name: string
  steps: HatchetStep[]
  edges: Array<{
    from: string
    to: string
  }>
}

/**
 * 将插件触发器节点转换为HATCHET Step
 */
export function convertPluginTriggerToHatchet(
  node: WorkflowNode
): HatchetStep {
  const config = node.config || {}
  const pluginId = config.pluginId
  const triggerName = config.triggerName
  const subscriptionId = config.subscriptionId
  const parameters = config.parameters || {}
  const auth = config.auth || {}
  
  return {
    stepId: node.id,
    stepType: 'plugin-trigger',
    config: {
      plugin_id: pluginId,
      trigger_name: triggerName,
      subscription_id: subscriptionId,
      parameters,
      auth,
    },
    retry: {
      max: config.retry?.max || 3,
      backoff: config.retry?.backoff || 'exponential',
    },
    timeout: config.timeout || 300,
  }
}

/**
 * 将插件工具节点转换为HATCHET Step
 */
export function convertPluginToolToHatchet(node: WorkflowNode): HatchetStep {
  const config = node.config || {}
  const pluginId = config.pluginId
  const toolName = config.toolName
  const parameters = config.parameters || {}
  const auth = config.auth || {}
  
  return {
    stepId: node.id,
    stepType: 'plugin-tool',
    config: {
      plugin_id: pluginId,
      tool_name: toolName,
      parameters,
      auth,
    },
    retry: {
      max: config.retry?.max || 3,
    },
    timeout: config.timeout || 300,
  }
}

/**
 * 将整个工作流DSL转换为HATCHET格式
 */
export function convertDslToHatchetWorkflow(dsl: WorkflowDsl): HatchetWorkflow {
  const steps = dsl.nodes.map(node => {
    // 插件节点
    if (node.type === 'plugin.trigger') {
      return convertPluginTriggerToHatchet(node)
    }
    if (node.type === 'plugin.tool') {
      return convertPluginToolToHatchet(node)
    }
    
    // 其他节点类型转换（保持现有逻辑）
    // ...
    
    // 默认转换
    return convertGenericNodeToHatchet(node)
  })
  
  return {
    name: dsl.name || `workflow-${dsl.id}`,
    steps,
    edges: dsl.edges.map(e => ({
      from: e.source,
      to: e.target,
    })),
  }
}

/**
 * 通用节点转换（占位，实际实现需要根据具体节点类型）
 */
function convertGenericNodeToHatchet(node: WorkflowNode): HatchetStep {
  return {
    stepId: node.id,
    stepType: 'task',
    config: {
      ...node.config,
    },
    retry: {
      max: node.config?.retry?.max || 3,
    },
    timeout: node.config?.timeout || 300,
  }
}

/**
 * 解析变量引用（在运行时）
 * 将 {{nodes.node1.output.result}} 格式转换为实际值
 */
export function resolveHatchetVariables(
  value: any,
  context: {
    nodes: Record<string, { outputs?: Record<string, any> }>
    env?: Record<string, any>
  }
): any {
  if (typeof value === 'string' && value.startsWith('{{') && value.endsWith('}}')) {
    const path = value.slice(2, -2).trim()
    const parts = path.split('.')
    
    // 环境变量: {{env.API_KEY}}
    if (parts[0] === 'env' && parts.length === 2) {
      return context.env?.[parts[1]] ?? value
    }
    
    // 节点输出: {{nodes.node1.output.result}}
    if (parts[0] === 'nodes' && parts.length >= 3) {
      const nodeId = parts[1]
      const outputKey = parts.slice(2).join('.')
      const nodeOutputs = context.nodes[nodeId]?.outputs
      if (nodeOutputs) {
        return nodeOutputs[outputKey] ?? value
      }
    }
  }
  
  // 递归处理对象和数组
  if (Array.isArray(value)) {
    return value.map(item => resolveHatchetVariables(item, context))
  }
  
  if (value && typeof value === 'object') {
    const resolved: Record<string, any> = {}
    for (const [key, val] of Object.entries(value)) {
      resolved[key] = resolveHatchetVariables(val, context)
    }
    return resolved
  }
  
  return value
}





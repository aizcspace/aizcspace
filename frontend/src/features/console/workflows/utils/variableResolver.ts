/**
 * 变量解析器
 * 参考 DIFY 设计，支持运行时解析变量引用
 */

import type { ValueSelector } from '../hooks/useWorkflowVariables'

export interface VariableReference {
  type: 'node' | 'env' | 'workflow'
  nodeId?: string
  key: string
  path?: string[] // 嵌套路径，如 ['data', 'items', '0', 'name']
}

/**
 * 解析变量引用字符串
 * 支持格式：
 * - {{nodes.nodeId.output.key}}
 * - {{nodes.nodeId.output.key.path.to.nested.value}}
 * - {{env.VAR_NAME}}
 * - {{workflow.varName}}
 */
export function parseVariableReference(ref: string): VariableReference | null {
  if (!ref || typeof ref !== 'string') {
    return null
  }

  // 检查是否是变量引用格式 {{...}}
  if (!ref.startsWith('{{') || !ref.endsWith('}}')) {
    return null
  }

  const refPath = ref.slice(2, -2).trim()
  const parts = refPath.split('.')

  if (parts.length < 2) {
    return null
  }

  // 环境变量: {{env.API_KEY}}
  if (parts[0] === 'env' && parts.length === 2) {
    return { type: 'env', key: parts[1] }
  }

  // 工作流变量: {{workflow.varName}}
  if (parts[0] === 'workflow' && parts.length >= 2) {
    return { type: 'workflow', key: parts.slice(1).join('.') }
  }

  // 节点输出: {{nodes.nodeId.output.key}} 或 {{nodes.nodeId.output.key.path.to.value}}
  if (parts[0] === 'nodes' && parts.length >= 3) {
    return {
      type: 'node',
      nodeId: parts[1],
      key: parts[2],
      path: parts.length > 3 ? parts.slice(3) : undefined,
    }
  }

  return null
}

/**
 * 变量解析器类
 * 支持解析字符串中的变量引用，支持嵌套路径和混合文本
 */
export class VariableResolver {
  private context: {
    nodes: Record<string, { outputs?: Record<string, any> }>
    env?: Record<string, any>
    workflow?: Record<string, any>
  }

  constructor(context: {
    nodes: Record<string, { outputs?: Record<string, any> }>
    env?: Record<string, any>
    workflow?: Record<string, any>
  }) {
    this.context = context
  }

  /**
   * 解析值（支持字符串、数组、对象）
   */
  resolve(value: any): any {
    if (typeof value === 'string') {
      return this.resolveString(value)
    }
    if (Array.isArray(value)) {
      return value.map(item => this.resolve(item))
    }
    if (value && typeof value === 'object') {
      const resolved: Record<string, any> = {}
      for (const [key, val] of Object.entries(value)) {
        resolved[key] = this.resolve(val)
      }
      return resolved
    }
    return value
  }

  /**
   * 解析字符串中的变量引用
   * 支持混合文本：Hello {{nodes.node1.output.name}}!
   */
  private resolveString(str: string): string {
    // 如果整个字符串就是一个变量引用，直接返回解析后的值
    const singleRef = parseVariableReference(str)
    if (singleRef) {
      const value = this.getVariableValue(singleRef)
      return value !== undefined ? (typeof value === 'string' ? value : JSON.stringify(value)) : str
    }

    // 支持混合文本中的变量引用
    return str.replace(/\{\{([^}]+)\}\}/g, (match) => {
      const ref = parseVariableReference(match)
      if (!ref) return match

      const value = this.getVariableValue(ref)
      if (value === undefined) return match

      // 如果值是对象或数组，转换为 JSON 字符串
      if (typeof value === 'object') {
        return JSON.stringify(value)
      }

      return String(value)
    })
  }

  /**
   * 获取变量值
   */
  private getVariableValue(ref: VariableReference): any {
    if (ref.type === 'env') {
      return this.context.env?.[ref.key]
    }

    if (ref.type === 'workflow') {
      let value = this.context.workflow?.[ref.key]
      // 支持嵌套路径
      if (ref.key.includes('.')) {
        const parts = ref.key.split('.')
        value = this.context.workflow?.[parts[0]]
        for (let i = 1; i < parts.length && value !== undefined; i++) {
          value = value?.[parts[i]]
        }
      }
      return value
    }

    if (ref.type === 'node') {
      const node = this.context.nodes[ref.nodeId!]
      if (!node?.outputs) return undefined

      let value = node.outputs[ref.key]
      
      // 支持嵌套路径
      if (ref.path && ref.path.length > 0) {
        for (const key of ref.path) {
          // 支持数组索引
          if (Array.isArray(value) && /^\d+$/.test(key)) {
            value = value[parseInt(key)]
          } else if (value && typeof value === 'object') {
            value = value[key]
          } else {
            return undefined
          }
        }
      }

      return value
    }

    return undefined
  }

  /**
   * 批量解析配置对象
   */
  resolveConfig(config: Record<string, any>): Record<string, any> {
    return this.resolve(config) as Record<string, any>
  }
}

/**
 * 从 ValueSelector 获取变量值
 */
export function getValueFromSelector(
  selector: ValueSelector,
  context: {
    nodes: Record<string, { outputs?: Record<string, any> }>
    env?: Record<string, any>
    workflow?: Record<string, any>
  }
): any {
  const [nodeId, type, key] = selector

  if (type === 'env') {
    return context.env?.[key]
  }

  if (type === 'output') {
    const node = context.nodes[nodeId]
    return node?.outputs?.[key]
  }

  return undefined
}

/**
 * 将 ValueSelector 转换为变量引用字符串
 */
export function selectorToReference(selector: ValueSelector): string {
  const [nodeId, type, key] = selector
  if (type === 'env') {
    return `{{env.${key}}}`
  }
  if (type === 'output') {
    return `{{nodes.${nodeId}.output.${key}}}`
  }
  return ''
}

/**
 * 从变量引用字符串转换为 ValueSelector
 */
export function referenceToSelector(ref: string): ValueSelector | null {
  const parsed = parseVariableReference(ref)
  if (!parsed) return null

  if (parsed.type === 'env') {
    return ['env', 'env', parsed.key]
  }

  if (parsed.type === 'node' && parsed.nodeId) {
    return [parsed.nodeId, 'output', parsed.key]
  }

  return null
}


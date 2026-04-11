/**
 * 工作流变量收集Hook
 * 参考DIFY设计，收集所有节点的输出变量，供变量选择器使用
 */

import { useMemo } from 'react'
import type { Node, Edge } from 'reactflow'
import { getNodeOutputs } from '../utils/nodeOutputSchemas'

export type ValueSelector = [string, 'output' | 'env', string] // [nodeId, 'output'|'env', key]

export interface WorkflowVariable {
  id: string
  nodeId: string
  nodeName: string
  variable: string
  valueType: string
  selector: ValueSelector
  label: string
  description?: string
  required?: boolean
}

/**
 * 收集工作流中所有可用的变量
 */
export function useWorkflowVariables(
  nodes: Node[],
  edges: Edge[],
  environmentVariables?: Array<{ name: string; value: string; valueType: string }>
): WorkflowVariable[] {
  return useMemo(() => {
    const variables: WorkflowVariable[] = []
    
    // 收集所有节点的输出变量（使用统一的 Schema 注册表）
    nodes.forEach(node => {
      const nodeType = node.data?.type || 'task'
      const nodeName = node.data?.name || node.data?.label || node.id
      const outputs = getNodeOutputs(nodeType, node.data)
      
      outputs.forEach(output => {
        variables.push({
          id: `${node.id}.${output.key}`,
          nodeId: node.id,
          nodeName,
          variable: output.key,
          valueType: output.type,
          selector: [node.id, 'output', output.key],
          label: `${nodeName}.${output.key}`,
          description: output.description,
          required: output.required,
        })
      })
    })
    
    // 添加环境变量
    if (environmentVariables) {
      environmentVariables.forEach(envVar => {
        variables.push({
          id: `env.${envVar.name}`,
          nodeId: 'env',
          nodeName: '环境变量',
          variable: envVar.name,
          valueType: envVar.valueType || 'string',
          selector: ['env', 'env', envVar.name],
          label: `环境变量.${envVar.name}`,
          description: '环境变量',
        })
      })
    }
    
    return variables
  }, [nodes, edges, environmentVariables])
}

/**
 * 解析变量引用表达式
 * 支持格式: {{nodes.node1.output.result}} 或 {{env.API_KEY}}
 */
export function resolveVariableReference(
  expression: string,
  variables: WorkflowVariable[],
  nodeContext?: { nodeId: string; outputs?: Record<string, any> }
): any {
  if (!expression || typeof expression !== 'string') {
    return expression
  }
  
  // 检查是否是变量引用格式 {{...}}
  if (!expression.startsWith('{{') || !expression.endsWith('}}')) {
    return expression
  }
  
  const path = expression.slice(2, -2).trim()
  const parts = path.split('.')
  
  if (parts.length < 2) {
    return expression
  }
  
  // 环境变量: {{env.API_KEY}}
  if (parts[0] === 'env' && parts.length === 2) {
    // 实际运行时从环境变量获取，这里只返回引用
    return expression
  }
  
  // 节点输出: {{nodes.node1.output.result}}
  if (parts[0] === 'nodes' && parts.length >= 3) {
    const nodeId = parts[1]
    const outputKey = parts.slice(2).join('.')
    
    // 如果提供了节点上下文，尝试解析实际值
    if (nodeContext && nodeContext.nodeId === nodeId && nodeContext.outputs) {
      const value = nodeContext.outputs[outputKey]
      if (value !== undefined) {
        return value
      }
    }
    
    // 否则返回变量引用
    const variable = variables.find(v => 
      v.selector[0] === nodeId && 
      v.selector[1] === 'output' && 
      v.variable === outputKey
    )
    
    if (variable) {
      return expression // 保持引用格式，运行时解析
    }
  }
  
  return expression
}


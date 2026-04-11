/**
 * 工作流版本管理工具
 * 参考DIFY设计，提供版本历史管理功能
 */

import { apiClient } from '@/services/api-simple'

export interface WorkflowVersion {
  id: string
  workflowId: string
  version: number
  name: string
  comment?: string
  definition: any
  hash: string
  createdAt: string
  createdBy: {
    id: string
    name: string
  }
}

/**
 * 获取工作流版本列表
 */
export async function listWorkflowVersions(workflowId: string): Promise<WorkflowVersion[]> {
  try {
    const { data } = await apiClient.get(`/v2/workflows/${workflowId}/versions`)
    return data.items || data || []
  } catch (error) {
    console.error('Failed to list workflow versions:', error)
    return []
  }
}

/**
 * 创建新版本
 */
export async function createWorkflowVersion(
  workflowId: string,
  name: string,
  comment?: string
): Promise<WorkflowVersion | null> {
  try {
    const { data } = await apiClient.post(`/v2/workflows/${workflowId}/versions`, {
      name,
      comment,
    })
    return data
  } catch (error) {
    console.error('Failed to create workflow version:', error)
    return null
  }
}

/**
 * 恢复指定版本
 */
export async function restoreWorkflowVersion(
  workflowId: string,
  versionId: string
): Promise<{ success: boolean; message?: string }> {
  try {
    const { data } = await apiClient.post(
      `/v2/workflows/${workflowId}/versions/${versionId}/restore`
    )
    return { success: true, ...data }
  } catch (error: any) {
    console.error('Failed to restore workflow version:', error)
    return {
      success: false,
      message: error.response?.data?.message || error.message || '恢复失败',
    }
  }
}

/**
 * 计算工作流定义的哈希值（用于版本比较）
 */
export function calculateWorkflowHash(definition: any): string {
  // 简单的哈希计算，实际可以使用更复杂的算法
  const str = JSON.stringify(definition)
  let hash = 0
  for (let i = 0; i < str.length; i++) {
    const char = str.charCodeAt(i)
    hash = ((hash << 5) - hash) + char
    hash = hash & hash // Convert to 32bit integer
  }
  return Math.abs(hash).toString(16)
}


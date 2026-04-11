/**
 * 节点运行状态Hook (SSE版本)
 * 从HATCHET运行详情中提取节点状态并实时更新
 * 使用SSE streamRunLogs替代HTTP轮询，实现真正的实时推送
 */

import { useState, useEffect } from 'react'
import { getWorkflowRun } from '@/services/workflows'
import { streamRunLogs } from '../api/workflowsApi'

export type NodeRunningStatus = 'idle' | 'running' | 'success' | 'failed' | 'cancelled'

export interface NodeStatus {
  status: NodeRunningStatus
  startedAt?: string
  finishedAt?: string
  elapsedTime?: number
  error?: string
  inputs?: Record<string, any>
  outputs?: Record<string, any>
}

/**
 * 将HATCHET状态映射到节点状态
 */
function mapHatchetStatusToNodeStatus(hatchetStatus: string): NodeRunningStatus {
  const map: Record<string, NodeRunningStatus> = {
    'QUEUED': 'idle',
    'RUNNING': 'running',
    'SUCCEEDED': 'success',
    'FAILED': 'failed',
    'CANCELLED': 'cancelled',
  }
  return map[hatchetStatus] || 'idle'
}

/**
 * 从HATCHET运行详情中提取节点状态
 */
function extractNodeStatusFromHatchetRun(hatchetRun: any): Record<string, NodeStatus> {
  const statusMap: Record<string, NodeStatus> = {}

  // 从Hatchet运行详情中提取任务状态
  if (hatchetRun.tasks) {
    hatchetRun.tasks.forEach((task: any) => {
      const nodeId = task.nodeId || task.stepId || task.id
      if (nodeId) {
        statusMap[nodeId] = {
          status: mapHatchetStatusToNodeStatus(task.status),
          startedAt: task.startedAt,
          finishedAt: task.finishedAt,
          elapsedTime: task.elapsedTime,
          error: task.error,
          inputs: task.inputs,
          outputs: task.outputs,
        }
      }
    })
  }

  // 如果Hatchet使用steps格式
  if (hatchetRun.steps) {
    hatchetRun.steps.forEach((step: any) => {
      const nodeId = step.stepId || step.id
      if (nodeId) {
        statusMap[nodeId] = {
          status: mapHatchetStatusToNodeStatus(step.status),
          startedAt: step.startedAt,
          finishedAt: step.finishedAt,
          elapsedTime: step.elapsedTime,
          error: step.error,
          inputs: step.inputs,
          outputs: step.outputs,
        }
      }
    })
  }

  return statusMap
}

/**
 * 从SSE日志消息更新节点状态
 */
function updateStatusFromLog(
  prev: Record<string, NodeStatus>,
  log: any
): Record<string, NodeStatus> {
  const next = { ...prev }
  const nodeId = log?.taskId || log?.stepId || log?.nodeId || log?.id

  if (nodeId) {
    const existing = next[nodeId]
    next[nodeId] = {
      status: mapHatchetStatusToNodeStatus(log?.status || log?.taskStatus),
      startedAt: log?.startedAt ?? existing?.startedAt,
      finishedAt: log?.finishedAt ?? existing?.finishedAt,
      elapsedTime: log?.elapsedTime ?? existing?.elapsedTime,
      error: log?.error ?? existing?.error,
      inputs: log?.inputs ?? existing?.inputs,
      outputs: log?.outputs ?? existing?.outputs,
    }
  }

  // 某些SSE端点会发送完整的run快照 (tasks/steps)
  if (log?.tasks || log?.steps) {
    const snapshot = extractNodeStatusFromHatchetRun(log)
    Object.assign(next, snapshot)
  }

  return next
}

/**
 * Hook: 获取节点运行状态 (SSE实时推送)
 * @param runId 运行ID
 * @param options 配置选项
 */
export function useNodeRunningStatus(
  runId: string | null,
  options?: {
    enabled?: boolean // 是否启用监听，默认true
  }
): Record<string, NodeStatus> {
  const [nodeStatus, setNodeStatus] = useState<Record<string, NodeStatus>>({})
  const enabled = options?.enabled !== false

  useEffect(() => {
    if (!runId || !enabled) {
      setNodeStatus({})
      return
    }

    let isMounted = true
    let cleanupStream: (() => void) | null = null
    let reconnectTimer: NodeJS.Timeout | null = null

    const startStream = async () => {
      try {
        // 1. 先获取一次完整状态作为baseline
        const run = await getWorkflowRun(runId)
        if (!isMounted) return

        const baseline = extractNodeStatusFromHatchetRun(run)
        setNodeStatus(baseline)

        // 如果所有节点已完成，不需要开启SSE
        const allFinished = Object.values(baseline).every(
          s => s.status === 'success' || s.status === 'failed' || s.status === 'cancelled'
        )
        if (allFinished) return

        // 2. 开启SSE流接收实时更新
        cleanupStream = streamRunLogs(
          runId,
          (log) => {
            if (!isMounted) return
            setNodeStatus(prev => updateStatusFromLog(prev, log))
          },
          (error) => {
            console.error('[useNodeRunningStatus] SSE error for run', runId, error)
            // 出错后3秒自动重连
            if (isMounted) {
              reconnectTimer = setTimeout(startStream, 3000)
            }
          }
        )
      } catch (error) {
        console.error('[useNodeRunningStatus] Failed to start stream:', error)
        // 失败后3秒自动重连
        if (isMounted) {
          reconnectTimer = setTimeout(startStream, 3000)
        }
      }
    }

    startStream()

    return () => {
      isMounted = false
      if (cleanupStream) cleanupStream()
      if (reconnectTimer) clearTimeout(reconnectTimer)
    }
  }, [runId, enabled])

  return nodeStatus
}

/**
 * Hook: 获取单个节点的运行状态
 */
export function useSingleNodeStatus(
  runId: string | null,
  nodeId: string
): NodeStatus | null {
  const allStatus = useNodeRunningStatus(runId)
  return allStatus[nodeId] || null
}

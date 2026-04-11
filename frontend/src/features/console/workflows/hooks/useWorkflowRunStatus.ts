/**
 * 工作流运行状态Hook
 * 管理整个工作流的运行状态，包括运行ID、状态、节点状态等
 */

import { useState, useEffect, useCallback } from 'react'
import { getWorkflowRun } from '@/services/workflows'
import { useNodeRunningStatus } from './useNodeRunningStatus'

export interface WorkflowRunStatus {
  runId: string | null
  status: 'idle' | 'running' | 'success' | 'failed' | 'cancelled'
  startedAt?: string
  finishedAt?: string
  error?: string
}

/**
 * Hook: 管理工作流运行状态
 */
export function useWorkflowRunStatus(
  initialRunId: string | null = null
): {
  runStatus: WorkflowRunStatus
  nodeStatus: Record<string, any>
  setRunId: (runId: string | null) => void
  clearRun: () => void
} {
  const [runId, setRunId] = useState<string | null>(initialRunId)
  const [runStatus, setRunStatus] = useState<WorkflowRunStatus>({
    runId: null,
    status: 'idle',
  })

  // 使用节点状态Hook
  const nodeStatus = useNodeRunningStatus(runId)

  // 轮询工作流运行状态
  useEffect(() => {
    if (!runId) {
      setRunStatus({ runId: null, status: 'idle' })
      return
    }

    let isMounted = true
    let pollTimer: NodeJS.Timeout | null = null

    const pollRunStatus = async () => {
      try {
        const run = await getWorkflowRun(runId)
        
        if (!isMounted) return

        // 映射HATCHET状态到工作流状态
        const hatchetStatus = (run as any).status || (run as any).state || 'UNKNOWN'
        const mappedStatus: WorkflowRunStatus['status'] = 
          hatchetStatus === 'RUNNING' ? 'running' :
          hatchetStatus === 'SUCCEEDED' ? 'success' :
          hatchetStatus === 'FAILED' ? 'failed' :
          hatchetStatus === 'CANCELLED' ? 'cancelled' :
          'idle'

        setRunStatus({
          runId,
          status: mappedStatus,
          startedAt: (run as any).startedAt || (run as any).createdAt,
          finishedAt: (run as any).finishedAt || (run as any).endedAt,
          error: (run as any).error || (run as any).failureReason,
        })

        // 如果运行已完成，停止轮询
        if (mappedStatus === 'success' || mappedStatus === 'failed' || mappedStatus === 'cancelled') {
          return
        }

        // 继续轮询
        pollTimer = setTimeout(pollRunStatus, 2000) // 每2秒轮询一次
      } catch (error) {
        console.error('Failed to poll run status:', error)
        if (isMounted) {
          pollTimer = setTimeout(pollRunStatus, 5000) // 出错时延长轮询间隔
        }
      }
    }

    // 立即执行一次
    pollRunStatus()

    return () => {
      isMounted = false
      if (pollTimer) {
        clearTimeout(pollTimer)
      }
    }
  }, [runId])

  const clearRun = useCallback(() => {
    setRunId(null)
    setRunStatus({ runId: null, status: 'idle' })
  }, [])

  return {
    runStatus,
    nodeStatus,
    setRunId,
    clearRun,
  }
}


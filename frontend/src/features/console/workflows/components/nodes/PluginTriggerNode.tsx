/**
 * 插件触发器节点组件 - 深色主题版
 * 在工作流画布中显示插件触发器节点
 */

import React from 'react'
import { Handle, Position } from 'reactflow'
import { Plug, Zap } from 'lucide-react'
import { useNodeRunningStatus } from '../../hooks/useNodeRunningStatus'

interface PluginTriggerNodeData {
  type: 'plugin.trigger'
  label: string
  config?: {
    pluginId?: string
    pluginUniqueIdentifier?: string
    pluginName?: string
    triggerName?: string
    subscriptionId?: string
    parameters?: Record<string, any>
    auth?: {
      type: string
      credentials?: Record<string, any>
    }
  }
  status?: 'idle' | 'running' | 'success' | 'failed'
  _runId?: string
}

interface PluginTriggerNodeProps {
  id: string
  data: PluginTriggerNodeData
  selected: boolean
}

export const PluginTriggerNode: React.FC<PluginTriggerNodeProps> = ({
  id,
  data,
  selected,
}) => {
  const nodeStatus = useNodeRunningStatus(data._runId || null, {
    enabled: !!data._runId
  })
  const status = nodeStatus[id]?.status || data.status || 'idle'

  const pluginName = data.config?.pluginName || data.config?.pluginId || '未选择插件'
  const triggerName = data.config?.triggerName || ''

  return (
    <div
      className={`
        relative bg-slate-900/80 backdrop-blur-xl border rounded-2xl
        min-w-[220px] px-5 py-4
        transition-all duration-300
        ${selected
          ? 'border-emerald-500/60 shadow-lg shadow-emerald-500/20 ring-1 ring-emerald-500/30'
          : 'border-white/10 hover:border-emerald-500/40 hover:shadow-lg hover:shadow-emerald-500/10'
        }
      `}
      style={{
        background: 'linear-gradient(135deg, rgba(6, 78, 59, 0.3) 0%, rgba(5, 150, 105, 0.1) 100%)',
        boxShadow: selected
          ? '0 0 30px rgba(16, 185, 129, 0.3), inset 0 1px 0 rgba(255, 255, 255, 0.1)'
          : '0 4px 20px rgba(0, 0, 0, 0.4), inset 0 1px 0 rgba(255, 255, 255, 0.05)'
      }}
    >
      <Handle
        type="target"
        position={Position.Top}
        className="!w-3 !h-3 !bg-gradient-to-r !from-emerald-400 !to-emerald-600 !border-2 !border-white/30 !transition-all !duration-200 hover:!scale-125"
        style={{
          top: -6,
          boxShadow: '0 0 10px rgba(16, 185, 129, 0.5)'
        }}
      />

      <div className="flex items-center gap-4">
        {/* 渐变图标容器 */}
        <div
          className="w-10 h-10 rounded-xl flex items-center justify-center flex-shrink-0"
          style={{
            background: 'linear-gradient(135deg, #10b981 0%, #059669 50%, #047857 100%)',
            boxShadow: '0 4px 15px rgba(16, 185, 129, 0.4)'
          }}
        >
          <Plug className="w-5 h-5 text-white" />
        </div>

        <div className="flex-1 min-w-0">
          <div className="text-sm font-semibold text-white truncate">{pluginName}</div>
          {triggerName && (
            <div className="text-xs text-emerald-300/80 truncate mt-1 flex items-center gap-1">
              <Zap className="w-3 h-3" />
              {triggerName}
            </div>
          )}
        </div>
      </div>

      {/* 状态指示器 - 发光效果 */}
      {status === 'running' && (
        <div
          className="absolute top-3 right-3 w-3 h-3 rounded-full animate-pulse"
          style={{
            background: 'linear-gradient(135deg, #fbbf24 0%, #f59e0b 100%)',
            boxShadow: '0 0 10px #fbbf24, 0 0 20px rgba(251, 191, 36, 0.5)'
          }}
        />
      )}
      {status === 'success' && (
        <div
          className="absolute top-3 right-3 w-3 h-3 rounded-full"
          style={{
            background: 'linear-gradient(135deg, #34d399 0%, #10b981 100%)',
            boxShadow: '0 0 10px #34d399, 0 0 20px rgba(52, 211, 153, 0.5)'
          }}
        />
      )}
      {status === 'failed' && (
        <div
          className="absolute top-3 right-3 w-3 h-3 rounded-full"
          style={{
            background: 'linear-gradient(135deg, #f87171 0%, #ef4444 100%)',
            boxShadow: '0 0 10px #f87171, 0 0 20px rgba(248, 113, 113, 0.5)'
          }}
        />
      )}

      <Handle
        type="source"
        position={Position.Bottom}
        className="!w-3 !h-3 !bg-gradient-to-r !from-emerald-400 !to-emerald-600 !border-2 !border-white/30 !transition-all !duration-200 hover:!scale-125"
        style={{
          bottom: -6,
          boxShadow: '0 0 10px rgba(16, 185, 129, 0.5)'
        }}
      />
    </div>
  )
}

export default PluginTriggerNode

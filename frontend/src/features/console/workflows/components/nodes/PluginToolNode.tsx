/**
 * 插件工具节点组件 - 深色主题版
 * 在工作流画布中显示插件工具节点
 */

import React from 'react'
import { Handle, Position } from 'reactflow'
import { Wrench, Settings } from 'lucide-react'
import { useNodeRunningStatus } from '../../hooks/useNodeRunningStatus'

interface PluginToolNodeData {
  type: 'plugin.tool'
  label: string
  config?: {
    pluginId?: string
    pluginUniqueIdentifier?: string
    pluginName?: string
    toolName?: string
    parameters?: Record<string, any>
    auth?: {
      type: string
      credentials?: Record<string, any>
    }
  }
  status?: 'idle' | 'running' | 'success' | 'failed'
  _runId?: string
}

interface PluginToolNodeProps {
  id: string
  data: PluginToolNodeData
  selected: boolean
}

export const PluginToolNode: React.FC<PluginToolNodeProps> = ({
  id,
  data,
  selected,
}) => {
  const nodeStatus = useNodeRunningStatus(data._runId || null, {
    enabled: !!data._runId
  })
  const status = nodeStatus[id]?.status || data.status || 'idle'

  const toolName = data.config?.toolName || data.config?.pluginName || '未选择工具'

  return (
    <div
      className={`
        relative bg-slate-900/80 backdrop-blur-xl border rounded-2xl
        min-w-[220px] px-5 py-4
        transition-all duration-300
        ${selected
          ? 'border-blue-500/60 shadow-lg shadow-blue-500/20 ring-1 ring-blue-500/30'
          : 'border-white/10 hover:border-blue-500/40 hover:shadow-lg hover:shadow-blue-500/10'
        }
      `}
      style={{
        background: 'linear-gradient(135deg, rgba(30, 58, 138, 0.3) 0%, rgba(37, 99, 235, 0.1) 100%)',
        boxShadow: selected
          ? '0 0 30px rgba(59, 130, 246, 0.3), inset 0 1px 0 rgba(255, 255, 255, 0.1)'
          : '0 4px 20px rgba(0, 0, 0, 0.4), inset 0 1px 0 rgba(255, 255, 255, 0.05)'
      }}
    >
      <Handle
        type="target"
        position={Position.Top}
        className="!w-3 !h-3 !bg-gradient-to-r !from-blue-400 !to-blue-600 !border-2 !border-white/30 !transition-all !duration-200 hover:!scale-125"
        style={{
          top: -6,
          boxShadow: '0 0 10px rgba(59, 130, 246, 0.5)'
        }}
      />

      <div className="flex items-center gap-4">
        {/* 渐变图标容器 */}
        <div
          className="w-10 h-10 rounded-xl flex items-center justify-center flex-shrink-0"
          style={{
            background: 'linear-gradient(135deg, #3b82f6 0%, #2563eb 50%, #1d4ed8 100%)',
            boxShadow: '0 4px 15px rgba(59, 130, 246, 0.4)'
          }}
        >
          <Wrench className="w-5 h-5 text-white" />
        </div>

        <div className="flex-1 min-w-0">
          <div className="text-sm font-semibold text-white truncate">{toolName}</div>
          <div className="text-xs text-blue-300/80 truncate mt-1 flex items-center gap-1">
            <Settings className="w-3 h-3" />
            Plugin Tool
          </div>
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
        className="!w-3 !h-3 !bg-gradient-to-r !from-blue-400 !to-blue-600 !border-2 !border-white/30 !transition-all !duration-200 hover:!scale-125"
        style={{
          bottom: -6,
          boxShadow: '0 0 10px rgba(59, 130, 246, 0.5)'
        }}
      />
    </div>
  )
}

export default PluginToolNode

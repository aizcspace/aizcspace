/**
 * 变量监视器组件
 * DIFY风格：在画布底部显示所有变量，可编辑
 */

import React, { useState, useMemo } from 'react'
import type { Node, Edge } from 'reactflow'
import { useWorkflowVariables, type WorkflowVariable } from '../hooks/useWorkflowVariables'
import { useLanguage } from '@/context/LanguageContext'
import { Eye, Edit2, Check, X } from 'lucide-react'
import { Button } from '@/components/ui/button'

interface VariableMonitorProps {
  nodes: Node[]
  edges: Edge[]
  onVariableChange?: (variableId: string, value: any) => void
}

export const VariableMonitor: React.FC<VariableMonitorProps> = ({
  nodes,
  edges,
  onVariableChange,
}) => {
  const { isZh } = useLanguage()
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editValue, setEditValue] = useState<string>('')
  const [variableValues, setVariableValues] = useState<Record<string, any>>({})

  const variables = useWorkflowVariables(nodes, edges)

  const handleStartEdit = (variable: WorkflowVariable) => {
    const currentValue = variableValues[variable.id] ?? ''
    setEditingId(variable.id)
    setEditValue(typeof currentValue === 'string' ? currentValue : JSON.stringify(currentValue, null, 2))
  }

  const handleSaveEdit = (variable: WorkflowVariable) => {
    try {
      let parsedValue: any = editValue
      // 尝试解析JSON
      if (editValue.trim().startsWith('{') || editValue.trim().startsWith('[')) {
        parsedValue = JSON.parse(editValue)
      }
      setVariableValues(prev => ({ ...prev, [variable.id]: parsedValue }))
      onVariableChange?.(variable.id, parsedValue)
      setEditingId(null)
    } catch {
      // 如果不是JSON，直接保存字符串
      setVariableValues(prev => ({ ...prev, [variable.id]: editValue }))
      onVariableChange?.(variable.id, editValue)
      setEditingId(null)
    }
  }

  const handleCancelEdit = () => {
    setEditingId(null)
    setEditValue('')
  }

  // 按节点分组变量
  const groupedVariables = useMemo(() => {
    const groups: Record<string, WorkflowVariable[]> = {}
    variables.forEach(v => {
      if (!groups[v.nodeId]) {
        groups[v.nodeId] = []
      }
      groups[v.nodeId].push(v)
    })
    return groups
  }, [variables])

  return (
    <div className="h-full flex flex-col bg-slate-900 border-t border-white/10">
      {/* 标题栏 */}
      <div className="px-4 py-2 border-b border-white/10 bg-slate-800/50 flex items-center justify-between">
        <div className="flex items-center gap-2">
          <Eye className="w-4 h-4 text-gray-600" />
          <span className="text-sm font-medium text-white">
            {isZh ? '变量监视器' : 'Variable Monitor'}
          </span>
          <span className="text-xs text-gray-500">
            ({variables.length} {isZh ? '个变量' : 'variables'})
          </span>
        </div>
      </div>

      {/* 变量列表 */}
      <div className="flex-1 overflow-auto p-4 space-y-4">
        {Object.entries(groupedVariables).map(([nodeId, nodeVars]) => {
          const node = nodes.find(n => n.id === nodeId)
          const nodeName = node?.data?.label || nodeId

          return (
            <div key={nodeId} className="space-y-2">
              <div className="text-xs font-medium text-gray-300 mb-1">
                {nodeName}
              </div>
              {nodeVars.map(variable => (
                <div
                  key={variable.id}
                  className="bg-white/5 border border-white/10 rounded-lg p-3 space-y-2"
                >
                  <div className="flex items-center justify-between">
                    <div className="flex-1 min-w-0">
                      <div className="text-sm font-medium text-white truncate">
                        {variable.label}
                      </div>
                      <div className="text-xs text-gray-500">
                        {variable.valueType} {variable.description && `· ${variable.description}`}
                      </div>
                    </div>
                    {editingId !== variable.id && (
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => handleStartEdit(variable)}
                        className="h-7 w-7 p-0"
                      >
                        <Edit2 className="w-3 h-3" />
                      </Button>
                    )}
                  </div>

                  {editingId === variable.id ? (
                    <div className="space-y-2">
                      <textarea
                        value={editValue}
                        onChange={(e) => setEditValue(e.target.value)}
                        className="w-full h-20 border rounded p-2 text-xs font-mono"
                        placeholder={isZh ? '输入变量值...' : 'Enter variable value...'}
                      />
                      <div className="flex items-center gap-2">
                        <Button
                          size="sm"
                          variant="default"
                          onClick={() => handleSaveEdit(variable)}
                          className="h-7"
                        >
                          <Check className="w-3 h-3 mr-1" />
                          {isZh ? '保存' : 'Save'}
                        </Button>
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={handleCancelEdit}
                          className="h-7"
                        >
                          <X className="w-3 h-3 mr-1" />
                          {isZh ? '取消' : 'Cancel'}
                        </Button>
                      </div>
                    </div>
                  ) : (
                    <div className="text-xs text-gray-600 bg-slate-800 border border-white/10 rounded p-2 font-mono break-all">
                      {variableValues[variable.id] !== undefined
                        ? (typeof variableValues[variable.id] === 'object'
                            ? JSON.stringify(variableValues[variable.id], null, 2)
                            : String(variableValues[variable.id]))
                        : (isZh ? '未设置' : 'Not set')}
                    </div>
                  )}
                </div>
              ))}
            </div>
          )
        })}

        {variables.length === 0 && (
          <div className="text-center py-8 text-gray-500 text-sm">
            {isZh ? '暂无变量' : 'No variables available'}
          </div>
        )}
      </div>
    </div>
  )
}


/**
 * 变量选择器组件
 * 参考DIFY设计，支持在文本和变量之间切换
 */

import React, { useState, useMemo } from 'react'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { WorkflowVariable, ValueSelector } from '../hooks/useWorkflowVariables'
import { useLanguage } from '@/context/LanguageContext'

interface VariableSelectorProps {
  value: ValueSelector | string | null | undefined
  onChange: (value: ValueSelector | string) => void
  availableVariables: WorkflowVariable[]
  nodeId: string
  placeholder?: string
  disabled?: boolean
  className?: string
}

export const VariableSelector: React.FC<VariableSelectorProps> = ({
  value,
  onChange,
  availableVariables,
  nodeId,
  placeholder,
  disabled = false,
  className = '',
}) => {
  const { isZh } = useLanguage()
  const [mode, setMode] = useState<'text' | 'variable'>(
    Array.isArray(value) ? 'variable' : 'text'
  )
  
  // 过滤可用变量（排除当前节点自身）
  const filteredVariables = useMemo(() => {
    return availableVariables.filter(v => v.nodeId !== nodeId)
  }, [availableVariables, nodeId])
  
  // 当前选中的变量
  const selectedVariable = useMemo(() => {
    if (!Array.isArray(value)) return null
    return filteredVariables.find(v => 
      v.selector[0] === value[0] && 
      v.selector[1] === value[1] && 
      v.selector[2] === value[2]
    )
  }, [value, filteredVariables])
  
  const handleModeChange = (newMode: 'text' | 'variable') => {
    setMode(newMode)
    if (newMode === 'text' && Array.isArray(value)) {
      // 切换到文本模式，清空变量选择
      onChange('')
    } else if (newMode === 'variable' && typeof value === 'string') {
      // 切换到变量模式，如果没有选中变量，选择第一个
      if (filteredVariables.length > 0) {
        onChange(filteredVariables[0].selector)
      }
    }
  }
  
  const handleTextChange = (text: string) => {
    onChange(text)
  }
  
  const handleVariableChange = (varId: string) => {
    const variable = filteredVariables.find(v => v.id === varId)
    if (variable) {
      onChange(variable.selector)
    }
  }
  
  return (
    <div className={`variable-selector ${className}`}>
      <div className="flex items-center gap-2 mb-2">
        <div className="flex border rounded-md">
          <button
            type="button"
            onClick={() => handleModeChange('text')}
            disabled={disabled}
            className={`px-3 py-1 text-xs rounded-l-md ${
              mode === 'text'
                ? 'bg-blue-600 text-white'
                : 'bg-white text-gray-700 hover:bg-gray-50'
            } ${disabled ? 'opacity-50 cursor-not-allowed' : ''}`}
          >
            {isZh ? '文本' : 'Text'}
          </button>
          <button
            type="button"
            onClick={() => handleModeChange('variable')}
            disabled={disabled}
            className={`px-3 py-1 text-xs rounded-r-md border-l ${
              mode === 'variable'
                ? 'bg-blue-600 text-white'
                : 'bg-white text-gray-700 hover:bg-gray-50'
            } ${disabled ? 'opacity-50 cursor-not-allowed' : ''}`}
          >
            {isZh ? '变量' : 'Variable'}
          </button>
        </div>
      </div>
      
      {mode === 'text' ? (
        <Input
          value={typeof value === 'string' ? value : ''}
          onChange={(e) => handleTextChange(e.target.value)}
          placeholder={placeholder || (isZh ? '输入文本或使用 {{变量}} 格式' : 'Enter text or use {{variable}} format')}
          disabled={disabled}
        />
      ) : (
        <Select
          value={selectedVariable?.id || ''}
          onValueChange={handleVariableChange}
          disabled={disabled || filteredVariables.length === 0}
        >
          <SelectTrigger>
            <SelectValue 
              placeholder={
                filteredVariables.length === 0
                  ? (isZh ? '无可用变量' : 'No variables available')
                  : (isZh ? '选择变量' : 'Select variable')
              }
            />
          </SelectTrigger>
          <SelectContent>
            {filteredVariables.length === 0 ? (
              <SelectItem value="" disabled>
                {isZh ? '无可用变量' : 'No variables available'}
              </SelectItem>
            ) : (
              <>
                {/* 按节点分组 */}
                {Array.from(new Set(filteredVariables.map(v => v.nodeId))).map(nodeId => {
                  const nodeVars = filteredVariables.filter(v => v.nodeId === nodeId)
                  const nodeName = nodeVars[0]?.nodeName || nodeId
                  return (
                    <div key={nodeId}>
                      <div className="px-2 py-1 text-xs font-semibold text-gray-500 bg-gray-50">
                        {nodeName}
                      </div>
                      {nodeVars.map((v: WorkflowVariable) => (
                        <SelectItem key={v.id} value={v.id}>
                          <div className="flex flex-col">
                            <span>{v.variable}</span>
                            {v.description && (
                              <span className="text-xs text-gray-400">{v.description}</span>
                            )}
                          </div>
                        </SelectItem>
                      ))}
                    </div>
                  )
                })}
              </>
            )}
          </SelectContent>
        </Select>
      )}
      
      {mode === 'text' && typeof value === 'string' && value.includes('{{') && (
        <div className="mt-1 text-xs text-blue-600">
          {isZh ? '提示：使用变量模式可以直接选择变量' : 'Tip: Use variable mode to select variables directly'}
        </div>
      )}
    </div>
  )
}


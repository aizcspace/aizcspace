/**
 * Schema 驱动的表单组件
 * 参考 DIFY 设计，基于 JSON Schema 自动生成配置表单
 */

import React from 'react'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { VariableSelector } from './VariableSelector'
import type { WorkflowVariable, ValueSelector } from '../hooks/useWorkflowVariables'
import { useLanguage } from '@/context/LanguageContext'
import { selectorToReference, referenceToSelector } from '../utils/variableResolver'

interface SchemaFormProps {
  schema: any // JSON Schema
  value: Record<string, any>
  onChange: (value: Record<string, any>) => void
  availableVariables?: WorkflowVariable[]
  currentNodeId?: string
  className?: string
}

export const SchemaForm: React.FC<SchemaFormProps> = ({
  schema,
  value,
  onChange,
  availableVariables = [],
  currentNodeId,
  className = '',
}) => {
  const { isZh } = useLanguage()

  if (!schema || !schema.properties) {
    return (
      <div className={`text-sm text-gray-500 ${className}`}>
        {isZh ? '无配置项' : 'No configuration'}
      </div>
    )
  }

  const requiredFields = schema.required || []

  const updateField = (key: string, newValue: any) => {
    onChange({ ...value, [key]: newValue })
  }

  const renderField = (key: string, fieldSchema: any) => {
    const fieldValue = value[key] ?? fieldSchema.default
    const isRequired = requiredFields.includes(key)
    const widget = fieldSchema['ui:widget'] || fieldSchema.type
    const isSecret = fieldSchema['ui:secret'] === true
    const supportsVariable = fieldSchema['ui:variable'] !== false && 
                             (fieldSchema.type === 'string' || fieldSchema.type === 'number')

    // 支持变量引用的字段使用 VariableSelector
    if (supportsVariable && availableVariables.length > 0) {
      // 检查当前值是否是变量引用
      const isVariableRef = typeof fieldValue === 'string' && 
                            (fieldValue.startsWith('{{') && fieldValue.endsWith('}}'))
      
      // 如果是变量引用，转换为 ValueSelector
      const selectorValue: ValueSelector | string = isVariableRef && fieldValue
        ? (referenceToSelector(fieldValue) || fieldValue)
        : fieldValue

      return (
        <div key={key} className="mb-4">
          <Label className="block text-sm font-medium mb-1">
            {fieldSchema.title || key}
            {isRequired && <span className="text-red-500 ml-1">*</span>}
          </Label>
          {fieldSchema.description && (
            <p className="text-xs text-gray-500 mb-1">{fieldSchema.description}</p>
          )}
          <VariableSelector
            value={selectorValue}
            onChange={(newValue) => {
              // 如果选择的是变量，转换为引用字符串
              if (Array.isArray(newValue)) {
                updateField(key, selectorToReference(newValue))
              } else {
                updateField(key, newValue)
              }
            }}
            availableVariables={availableVariables}
            nodeId={currentNodeId || ''}
            placeholder={fieldSchema.description || fieldSchema.title || key}
          />
        </div>
      )
    }

    // 根据类型和 widget 渲染不同的输入组件
    switch (widget) {
      case 'textarea':
        return (
          <div key={key} className="mb-4">
            <Label className="block text-sm font-medium mb-1">
              {fieldSchema.title || key}
              {isRequired && <span className="text-red-500 ml-1">*</span>}
            </Label>
            {fieldSchema.description && (
              <p className="text-xs text-gray-500 mb-1">{fieldSchema.description}</p>
            )}
            <Textarea
              value={fieldValue || ''}
              onChange={(e) => updateField(key, e.target.value)}
              className="w-full"
              rows={fieldSchema['ui:rows'] || 4}
              placeholder={fieldSchema.description}
            />
          </div>
        )

      case 'code':
        return (
          <div key={key} className="mb-4">
            <Label className="block text-sm font-medium mb-1">
              {fieldSchema.title || key}
              {isRequired && <span className="text-red-500 ml-1">*</span>}
            </Label>
            {fieldSchema.description && (
              <p className="text-xs text-gray-500 mb-1">{fieldSchema.description}</p>
            )}
            <Textarea
              value={fieldValue || ''}
              onChange={(e) => updateField(key, e.target.value)}
              className="w-full font-mono text-sm"
              rows={8}
              placeholder={fieldSchema.description || 'Enter code...'}
            />
          </div>
        )

      case 'json':
        return (
          <div key={key} className="mb-4">
            <Label className="block text-sm font-medium mb-1">
              {fieldSchema.title || key}
              {isRequired && <span className="text-red-500 ml-1">*</span>}
            </Label>
            {fieldSchema.description && (
              <p className="text-xs text-gray-500 mb-1">{fieldSchema.description}</p>
            )}
            <Textarea
              value={typeof fieldValue === 'string' ? fieldValue : JSON.stringify(fieldValue || {}, null, 2)}
              onChange={(e) => {
                try {
                  const parsed = JSON.parse(e.target.value)
                  updateField(key, parsed)
                } catch {
                  updateField(key, e.target.value)
                }
              }}
              className="w-full font-mono text-sm"
              rows={6}
              placeholder="{}"
            />
          </div>
        )

      default:
        if (fieldSchema.type === 'boolean') {
          return (
            <div key={key} className="mb-4 flex items-center gap-2">
              <Checkbox
                id={key}
                checked={fieldValue || false}
                onCheckedChange={(checked) => updateField(key, checked)}
              />
              <Label htmlFor={key} className="text-sm font-medium cursor-pointer">
                {fieldSchema.title || key}
                {isRequired && <span className="text-red-500 ml-1">*</span>}
              </Label>
              {fieldSchema.description && (
                <p className="text-xs text-gray-500">{fieldSchema.description}</p>
              )}
            </div>
          )
        }

        if (fieldSchema.enum || fieldSchema.oneOf) {
          const options = fieldSchema.enum || fieldSchema.oneOf?.map((item: any) => item.const || item)
          return (
            <div key={key} className="mb-4">
              <Label className="block text-sm font-medium mb-1">
                {fieldSchema.title || key}
                {isRequired && <span className="text-red-500 ml-1">*</span>}
              </Label>
              {fieldSchema.description && (
                <p className="text-xs text-gray-500 mb-1">{fieldSchema.description}</p>
              )}
              <Select
                value={fieldValue || fieldSchema.default || (options?.[0]?.const || options?.[0])}
                onValueChange={(newValue) => updateField(key, newValue)}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {options?.map((option: any) => {
                    const optionValue = option?.const || option
                    const optionLabel = option?.title || option?.label || optionValue
                    return (
                      <SelectItem key={optionValue} value={String(optionValue)}>
                        {optionLabel}
                      </SelectItem>
                    )
                  })}
                </SelectContent>
              </Select>
            </div>
          )
        }

        if (fieldSchema.type === 'array') {
          return (
            <div key={key} className="mb-4">
              <Label className="block text-sm font-medium mb-1">
                {fieldSchema.title || key}
                {isRequired && <span className="text-red-500 ml-1">*</span>}
              </Label>
              {fieldSchema.description && (
                <p className="text-xs text-gray-500 mb-1">{fieldSchema.description}</p>
              )}
              <Textarea
                value={Array.isArray(fieldValue) ? JSON.stringify(fieldValue, null, 2) : (fieldValue || '')}
                onChange={(e) => {
                  try {
                    const parsed = JSON.parse(e.target.value)
                    if (Array.isArray(parsed)) {
                      updateField(key, parsed)
                    }
                  } catch {
                    // 如果不是有效 JSON，保持原值
                  }
                }}
                className="w-full font-mono text-sm"
                rows={4}
                placeholder="[]"
              />
            </div>
          )
        }

        if (fieldSchema.type === 'object') {
          return (
            <div key={key} className="mb-4">
              <Label className="block text-sm font-medium mb-1">
                {fieldSchema.title || key}
                {isRequired && <span className="text-red-500 ml-1">*</span>}
              </Label>
              {fieldSchema.description && (
                <p className="text-xs text-gray-500 mb-1">{fieldSchema.description}</p>
              )}
              <Textarea
                value={typeof fieldValue === 'object' ? JSON.stringify(fieldValue || {}, null, 2) : (fieldValue || '')}
                onChange={(e) => {
                  try {
                    const parsed = JSON.parse(e.target.value)
                    if (typeof parsed === 'object') {
                      updateField(key, parsed)
                    }
                  } catch {
                    // 如果不是有效 JSON，保持原值
                  }
                }}
                className="w-full font-mono text-sm"
                rows={6}
                placeholder="{}"
              />
            </div>
          )
        }

        // 默认文本输入
        return (
          <div key={key} className="mb-4">
            <Label className="block text-sm font-medium mb-1">
              {fieldSchema.title || key}
              {isRequired && <span className="text-red-500 ml-1">*</span>}
            </Label>
            {fieldSchema.description && (
              <p className="text-xs text-gray-500 mb-1">{fieldSchema.description}</p>
            )}
            <Input
              type={fieldSchema.type === 'number' ? 'number' : (isSecret ? 'password' : 'text')}
              value={fieldValue || ''}
              onChange={(e) => {
                const newValue = fieldSchema.type === 'number'
                  ? (e.target.value === '' ? undefined : Number(e.target.value))
                  : e.target.value
                updateField(key, newValue)
              }}
              placeholder={fieldSchema.description || fieldSchema.title || key}
            />
          </div>
        )
    }
  }

  return (
    <div className={`schema-form space-y-2 ${className}`}>
      {Object.entries(schema.properties || {}).map(([key, fieldSchema]: [string, any]) =>
        renderField(key, fieldSchema)
      )}
    </div>
  )
}


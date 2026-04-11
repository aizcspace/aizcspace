/**
 * 快速搜索组件
 * DIFY风格：Cmd/Ctrl+K 快速搜索节点、应用、知识库等
 */

import React, { useState, useEffect, useMemo } from 'react'
import type { Node } from 'reactflow'
import { Search, Command, Boxes } from 'lucide-react'
import { useLanguage } from '@/context/LanguageContext'

interface QuickSearchProps {
  nodes: Node[]
  onNodeSelect?: (nodeId: string) => void
  onClose?: () => void
}

interface SearchResult {
  type: 'node' | 'app' | 'knowledge' | 'plugin'
  id: string
  title: string
  description?: string
  icon: React.ComponentType<any>
}

export const QuickSearch: React.FC<QuickSearchProps> = ({
  nodes,
  onNodeSelect,
  onClose,
}) => {
  const { isZh } = useLanguage()
  const [query, setQuery] = useState('')
  const [selectedIndex, setSelectedIndex] = useState(0)

  // 搜索结果
  const results = useMemo(() => {
    if (!query.trim()) return []

    const searchLower = query.toLowerCase()
    const searchResults: SearchResult[] = []

    // 搜索节点
    nodes.forEach(node => {
      const label = node.data?.label || node.id
      const desc = node.data?.desc || ''
      if (
        label.toLowerCase().includes(searchLower) ||
        desc.toLowerCase().includes(searchLower) ||
        node.id.toLowerCase().includes(searchLower)
      ) {
        searchResults.push({
          type: 'node',
          id: node.id,
          title: label,
          description: desc,
          icon: Boxes,
        })
      }
    })

    // TODO: 搜索应用、知识库、插件等
    // 这里可以扩展搜索其他资源

    return searchResults.slice(0, 10) // 限制结果数量
  }, [query, nodes])

  // 键盘导航
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'ArrowDown') {
        e.preventDefault()
        setSelectedIndex(prev => Math.min(prev + 1, results.length - 1))
      } else if (e.key === 'ArrowUp') {
        e.preventDefault()
        setSelectedIndex(prev => Math.max(prev - 1, 0))
      } else if (e.key === 'Enter' && results[selectedIndex]) {
        e.preventDefault()
        const result = results[selectedIndex]
        if (result.type === 'node') {
          onNodeSelect?.(result.id)
        }
        onClose?.()
      } else if (e.key === 'Escape') {
        onClose?.()
      }
    }

    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [results, selectedIndex, onNodeSelect, onClose])

  if (!query) {
    return null
  }

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center pt-20">
      <div className="bg-slate-900 border border-white/10 rounded-xl shadow-2xl shadow-black/50 w-full max-w-2xl">
        {/* 搜索框 */}
        <div className="flex items-center gap-3 p-4 border-b border-white/10">
          <Search className="w-5 h-5 text-gray-400" />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={isZh ? '搜索节点、应用、知识库...' : 'Search nodes, apps, knowledge bases...'}
            className="flex-1 outline-none text-sm bg-transparent text-white placeholder:text-gray-500"
            autoFocus
          />
          <div className="flex items-center gap-1 text-xs text-gray-400">
            <Command className="w-3 h-3" />
            <span>K</span>
          </div>
        </div>

        {/* 结果列表 */}
        <div className="max-h-96 overflow-auto">
          {results.length === 0 ? (
            <div className="p-8 text-center text-sm text-gray-500">
              {isZh ? '未找到结果' : 'No results found'}
            </div>
          ) : (
            <div className="py-2">
              {results.map((result, index) => {
                const Icon = result.icon
                return (
                  <div
                    key={`${result.type}-${result.id}`}
                    onClick={() => {
                      if (result.type === 'node') {
                        onNodeSelect?.(result.id)
                      }
                      onClose?.()
                    }}
                    className={`px-4 py-3 cursor-pointer flex items-center gap-3 transition-colors ${
                      index === selectedIndex
                        ? 'bg-blue-500/20 border-l-2 border-blue-500'
                        : 'hover:bg-white/5'
                    }`}
                  >
                    <Icon className="w-5 h-5 text-gray-400" />
                    <div className="flex-1 min-w-0">
                      <div className="text-sm font-medium text-white truncate">
                        {result.title}
                      </div>
                      {result.description && (
                        <div className="text-xs text-gray-500 truncate mt-0.5">
                          {result.description}
                        </div>
                      )}
                    </div>
                    <div className="text-xs text-gray-400 px-2 py-1 bg-white/10 rounded">
                      {result.type === 'node' ? (isZh ? '节点' : 'Node') : result.type}
                    </div>
                  </div>
                )
              })}
            </div>
          )}
        </div>

        {/* 提示 */}
        <div className="px-4 py-2 border-t border-white/10 bg-slate-800/50 text-xs text-gray-500 flex items-center justify-between">
          <span>{isZh ? '使用 ↑↓ 导航，Enter 选择，Esc 关闭' : 'Use ↑↓ to navigate, Enter to select, Esc to close'}</span>
          <span>{results.length} {isZh ? '个结果' : 'results'}</span>
        </div>
      </div>
    </div>
  )
}


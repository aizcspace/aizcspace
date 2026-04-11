/**
 * 关系面板组件
 * DIFY风格：显示节点间的依赖关系
 * 选中节点时按住Shift键，相关节点和连线会自动高亮
 */

import React, { useMemo } from 'react'
import type { Node, Edge } from 'reactflow'
import { useLanguage } from '@/context/LanguageContext'
import { GitBranch, ArrowRight } from 'lucide-react'

interface RelationshipPanelProps {
  selectedNodeId: string | null
  nodes: Node[]
  edges: Edge[]
  onNodeClick?: (nodeId: string) => void
}

export const RelationshipPanel: React.FC<RelationshipPanelProps> = ({
  selectedNodeId,
  nodes,
  edges,
  onNodeClick,
}) => {
  const { isZh } = useLanguage()

  // 计算相关节点和连线
  const relationships = useMemo(() => {
    if (!selectedNodeId) return { upstream: [], downstream: [], relatedEdges: [] }

    const upstream: Node[] = []
    const downstream: Node[] = []
    const relatedEdges: Edge[] = []

    // 找到所有上游节点（连接到当前节点的节点）
    edges.forEach(edge => {
      if (edge.target === selectedNodeId) {
        const sourceNode = nodes.find(n => n.id === edge.source)
        if (sourceNode) {
          upstream.push(sourceNode)
          relatedEdges.push(edge)
        }
      }
    })

    // 找到所有下游节点（当前节点连接到的节点）
    edges.forEach(edge => {
      if (edge.source === selectedNodeId) {
        const targetNode = nodes.find(n => n.id === edge.target)
        if (targetNode) {
          downstream.push(targetNode)
          relatedEdges.push(edge)
        }
      }
    })

    return { upstream, downstream, relatedEdges }
  }, [selectedNodeId, nodes, edges])

  if (!selectedNodeId) {
    return (
      <div className="p-4 text-sm text-gray-500 text-center">
        {isZh ? '选择一个节点查看关系' : 'Select a node to view relationships'}
      </div>
    )
  }

  const selectedNode = nodes.find(n => n.id === selectedNodeId)

  return (
    <div className="p-4 space-y-4">
      {/* 当前选中节点 */}
      <div className="bg-blue-500/10 border border-blue-500/20 rounded-lg p-3">
        <div className="flex items-center gap-2 mb-2">
          <GitBranch className="w-4 h-4 text-blue-600" />
          <span className="text-sm font-medium text-blue-300">
            {isZh ? '当前节点' : 'Selected Node'}
          </span>
        </div>
        <div className="text-sm text-gray-400">
          {selectedNode?.data?.label || selectedNode?.id}
        </div>
      </div>

      {/* 上游节点 */}
      {relationships.upstream.length > 0 && (
        <div>
          <div className="text-xs font-medium text-gray-500 mb-2 flex items-center gap-1">
            <ArrowRight className="w-3 h-3 rotate-180" />
            {isZh ? '上游节点' : 'Upstream Nodes'} ({relationships.upstream.length})
          </div>
          <div className="space-y-1">
            {relationships.upstream.map(node => (
              <div
                key={node.id}
                onClick={() => onNodeClick?.(node.id)}
                className="bg-white/5 border border-white/10 rounded px-3 py-2 text-sm cursor-pointer hover:bg-white/10 transition-colors"
              >
                {node.data?.label || node.id}
              </div>
            ))}
          </div>
        </div>
      )}

      {/* 下游节点 */}
      {relationships.downstream.length > 0 && (
        <div>
          <div className="text-xs font-medium text-gray-500 mb-2 flex items-center gap-1">
            <ArrowRight className="w-3 h-3" />
            {isZh ? '下游节点' : 'Downstream Nodes'} ({relationships.downstream.length})
          </div>
          <div className="space-y-1">
            {relationships.downstream.map(node => (
              <div
                key={node.id}
                onClick={() => onNodeClick?.(node.id)}
                className="bg-white/5 border border-white/10 rounded px-3 py-2 text-sm cursor-pointer hover:bg-white/10 transition-colors"
              >
                {node.data?.label || node.id}
              </div>
            ))}
          </div>
        </div>
      )}

      {relationships.upstream.length === 0 && relationships.downstream.length === 0 && (
        <div className="text-sm text-gray-500 text-center py-4">
          {isZh ? '该节点没有连接关系' : 'No connections for this node'}
        </div>
      )}
    </div>
  )
}





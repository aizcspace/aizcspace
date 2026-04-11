import React, { useState } from 'react';
import { Handle, Position, type NodeProps } from 'reactflow';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Brain,
  Code,
  MessageCircle,
  Cloud,
  Link,
  Settings,
  Play,
  AlertCircle,
  CheckCircle,
  ExternalLink
} from 'lucide-react';

// 节点类型定义
interface ExternalApiNodeData {
  id: string;
  type: string;
  name: string;
  category: 'ai' | 'development' | 'communication' | 'storage' | 'blockchain';
  integration: {
    id: string;
    name: string;
    icon: string;
    color: string;
  };
  config: {
    credential_id: string;
    action: string;
    parameters: Record<string, any>;
  };
  status: 'idle' | 'running' | 'success' | 'error';
  lastResult?: any;
  error?: string;
}

// 图标映射
const ICON_MAP = {
  Brain,
  Code,
  MessageCircle,
  Cloud,
  Link
};

// 颜色映射 - 深色主题渐变
const COLOR_MAP = {
  purple: {
    bg: 'from-purple-500 to-violet-600',
    text: 'text-purple-200',
    border: 'border-purple-500/40',
    glow: 'shadow-purple-500/20',
    gradient: 'linear-gradient(135deg, rgba(139, 92, 246, 0.3) 0%, rgba(124, 58, 237, 0.1) 100%)'
  },
  blue: {
    bg: 'from-blue-500 to-cyan-600',
    text: 'text-blue-200',
    border: 'border-blue-500/40',
    glow: 'shadow-blue-500/20',
    gradient: 'linear-gradient(135deg, rgba(59, 130, 246, 0.3) 0%, rgba(37, 99, 235, 0.1) 100%)'
  },
  green: {
    bg: 'from-emerald-500 to-teal-600',
    text: 'text-emerald-200',
    border: 'border-emerald-500/40',
    glow: 'shadow-emerald-500/20',
    gradient: 'linear-gradient(135deg, rgba(16, 185, 129, 0.3) 0%, rgba(5, 150, 105, 0.1) 100%)'
  },
  orange: {
    bg: 'from-orange-500 to-amber-600',
    text: 'text-orange-200',
    border: 'border-orange-500/40',
    glow: 'shadow-orange-500/20',
    gradient: 'linear-gradient(135deg, rgba(245, 158, 11, 0.3) 0%, rgba(217, 119, 6, 0.1) 100%)'
  },
  yellow: {
    bg: 'from-yellow-500 to-amber-600',
    text: 'text-yellow-200',
    border: 'border-yellow-500/40',
    glow: 'shadow-yellow-500/20',
    gradient: 'linear-gradient(135deg, rgba(251, 191, 36, 0.3) 0%, rgba(245, 158, 11, 0.1) 100%)'
  }
};

const ExternalApiNode: React.FC<NodeProps<ExternalApiNodeData>> = ({
  data,
  selected
}) => {
  const [isExpanded, setIsExpanded] = useState(false);
  const [isTesting, setIsTesting] = useState(false);

  const Icon = ICON_MAP[data.integration.icon as keyof typeof ICON_MAP] || Settings;
  const colorTheme = COLOR_MAP[data.integration.color as keyof typeof COLOR_MAP] || COLOR_MAP.blue;

  // 状态指示器 - 深色主题发光效果
  const getStatusIcon = () => {
    switch (data.status) {
      case 'running':
        return (
          <div
            className="w-3 h-3 rounded-full animate-pulse"
            style={{
              background: 'linear-gradient(135deg, #fbbf24 0%, #f59e0b 100%)',
              boxShadow: '0 0 10px #fbbf24, 0 0 20px rgba(251, 191, 36, 0.5)'
            }}
          />
        );
      case 'success':
        return (
          <div
            className="w-3 h-3 rounded-full"
            style={{
              background: 'linear-gradient(135deg, #34d399 0%, #10b981 100%)',
              boxShadow: '0 0 10px #34d399, 0 0 20px rgba(52, 211, 153, 0.5)'
            }}
          />
        );
      case 'error':
        return (
          <div
            className="w-3 h-3 rounded-full"
            style={{
              background: 'linear-gradient(135deg, #f87171 0%, #ef4444 100%)',
              boxShadow: '0 0 10px #f87171, 0 0 20px rgba(248, 113, 113, 0.5)'
            }}
          />
        );
      default:
        return (
          <div
            className="w-3 h-3 rounded-full"
            style={{
              background: 'rgba(148, 163, 184, 0.5)',
              boxShadow: '0 0 5px rgba(148, 163, 184, 0.3)'
            }}
          />
        );
    }
  };

  // 测试连接
  const handleTestConnection = async () => {
    setIsTesting(true);
    try {
      // 这里应该调用实际的API测试
      await new Promise(resolve => setTimeout(resolve, 2000)); // 模拟API调用
      // 更新节点状态
      data.status = 'success';
    } catch (error) {
      data.status = 'error';
      data.error = error instanceof Error ? error.message : 'Unknown error';
    } finally {
      setIsTesting(false);
    }
  };

  // 执行节点
  const handleExecute = async () => {
    data.status = 'running';
    try {
      // 这里应该调用实际的工作流执行API
      await new Promise(resolve => setTimeout(resolve, 3000)); // 模拟执行
      data.status = 'success';
      data.lastResult = { message: '执行成功', timestamp: new Date().toISOString() };
    } catch (error) {
      data.status = 'error';
      data.error = error instanceof Error ? error.message : '执行失败';
    }
  };

  return (
    <div
      className={`
        relative bg-slate-900/80 backdrop-blur-xl border rounded-2xl
        min-w-[240px] px-5 py-4
        transition-all duration-300
        ${selected
          ? `border-white/40 shadow-lg ${colorTheme.glow} ring-1 ring-white/20`
          : 'border-white/10 hover:border-white/30 hover:shadow-lg'
        }
      `}
      style={{
        background: colorTheme.gradient,
        boxShadow: selected
          ? `0 0 30px rgba(59, 130, 246, 0.2), inset 0 1px 0 rgba(255, 255, 255, 0.1)`
          : '0 4px 20px rgba(0, 0, 0, 0.4), inset 0 1px 0 rgba(255, 255, 255, 0.05)'
      }}
    >
      {/* 输入连接点 */}
      <Handle
        type="target"
        position={Position.Top}
        className="!w-3 !h-3 !bg-gradient-to-r !from-blue-400 !to-purple-600 !border-2 !border-white/30 !transition-all !duration-200 hover:!scale-125"
        style={{
          top: -6,
          boxShadow: '0 0 10px rgba(59, 130, 246, 0.5)'
        }}
      />

      {/* 节点头部 - 深色主题 */}
      <div className="flex items-center gap-4 mb-3">
        {/* 渐变图标 */}
        <div
          className={`w-10 h-10 rounded-xl flex items-center justify-center flex-shrink-0 bg-gradient-to-br ${colorTheme.bg}`}
          style={{
            boxShadow: `0 4px 15px rgba(59, 130, 246, 0.3)`
          }}
        >
          <Icon className="w-5 h-5 text-white" />
        </div>

        <div className="flex-1 min-w-0">
          <div className="text-sm font-semibold text-white truncate">{data.name}</div>
          <div className="text-xs text-slate-300/70 truncate mt-1 flex items-center gap-1">
            <ExternalLink className="w-3 h-3" />
            {data.integration.name} · {data.config.action}
          </div>
        </div>

        <div className="flex items-center gap-2 flex-shrink-0">
          {getStatusIcon()}
          <Button
            size="sm"
            variant="ghost"
            onClick={() => setIsExpanded(!isExpanded)}
            className="h-7 w-7 p-0 text-slate-300 hover:text-white hover:bg-white/10"
          >
            <Settings className="w-4 h-4" />
          </Button>
        </div>
      </div>

      {/* 状态信息 */}
      {data.status === 'error' && data.error && (
        <div
          className="text-xs text-red-200 p-3 rounded-xl mb-3 border"
          style={{
            background: 'linear-gradient(135deg, rgba(239, 68, 68, 0.2) 0%, rgba(220, 38, 38, 0.1) 100%)',
            borderColor: 'rgba(239, 68, 68, 0.3)'
          }}
        >
          {data.error}
        </div>
      )}

      {data.status === 'success' && data.lastResult && (
        <div
          className="text-xs text-emerald-200 p-3 rounded-xl mb-3 border"
          style={{
            background: 'linear-gradient(135deg, rgba(16, 185, 129, 0.2) 0%, rgba(5, 150, 105, 0.1) 100%)',
            borderColor: 'rgba(16, 185, 129, 0.3)'
          }}
        >
          执行成功: {data.lastResult.message}
        </div>
      )}

      {/* 展开的配置信息 */}
      {isExpanded && (
        <div className="space-y-3 mt-4 pt-4 border-t border-white/10">
          <div className="text-xs">
            <div className="font-medium mb-2 text-slate-200">配置信息:</div>
            <div className="space-y-2 text-slate-400">
              <div>凭证ID: <span className="text-slate-300">{data.config.credential_id || '未配置'}</span></div>
              <div>操作: <span className="text-slate-300">{data.config.action}</span></div>
              <div>参数: <span className="text-slate-300">{Object.keys(data.config.parameters).length} 个</span></div>
            </div>
          </div>

          <div className="flex gap-2">
            <Button
              size="sm"
              variant="outline"
              onClick={handleTestConnection}
              disabled={isTesting || !data.config.credential_id}
              className="flex-1 text-xs bg-slate-800/50 border-white/10 text-slate-300 hover:bg-slate-700/50 hover:text-white"
            >
              {isTesting ? '测试中...' : '测试连接'}
            </Button>
            <Button
              size="sm"
              variant="outline"
              onClick={handleExecute}
              disabled={data.status === 'running'}
              className="flex-1 text-xs bg-slate-800/50 border-white/10 text-slate-300 hover:bg-slate-700/50 hover:text-white"
            >
              <Play className="w-3 h-3 mr-1" />
              执行
            </Button>
          </div>
        </div>
      )}

      {/* 参数标签 */}
      {Object.keys(data.config.parameters).length > 0 && (
        <div className="flex flex-wrap gap-2 mt-3">
          {Object.entries(data.config.parameters).slice(0, 2).map(([key, value]) => (
            <Badge
              key={key}
              variant="outline"
              className="text-xs bg-slate-800/50 border-white/10 text-slate-400"
            >
              {key}: {String(value).substring(0, 10)}...
            </Badge>
          ))}
          {Object.keys(data.config.parameters).length > 2 && (
            <Badge
              variant="outline"
              className="text-xs bg-slate-800/50 border-white/10 text-slate-400"
            >
              +{Object.keys(data.config.parameters).length - 2}
            </Badge>
          )}
        </div>
      )}

      {/* 输出连接点 */}
      <Handle
        type="source"
        position={Position.Bottom}
        className="!w-3 !h-3 !bg-gradient-to-r !from-blue-400 !to-purple-600 !border-2 !border-white/30 !transition-all !duration-200 hover:!scale-125"
        style={{
          bottom: -6,
          boxShadow: '0 0 10px rgba(59, 130, 246, 0.5)'
        }}
      />
    </div>
  );
};

export default ExternalApiNode;

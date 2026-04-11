import { useState } from 'react';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Avatar, AvatarFallback } from '../../../../components/ui/avatar';
import { 
  MoreHorizontal, 
  Plus, 
  Settings, 
  MessageCircle,
  Code,
  BarChart3,
  Zap
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';

interface Agent {
  id: string;
  name: string;
  description: string;
  type: 'chat' | 'code' | 'analysis' | 'automation';
  model: string;
  status: 'online' | 'offline' | 'busy';
  capabilities: string[];
  lastActive: string;
  avatar: string;
  color: string;
  unreadCount?: number;
}

interface AgentSwitcherProps {
  agents: Agent[];
  currentAgent: Agent | null;
  onAgentSelect: (agent: Agent) => void;
  onNewAgent: () => void;
  collapsed?: boolean;
}

export default function AgentSwitcher({ 
  agents, 
  currentAgent, 
  onAgentSelect, 
  onNewAgent,
  collapsed = false
}: AgentSwitcherProps) {
  const { isZh } = useLanguage();
  const [showAll, setShowAll] = useState(false);

  // 获取代理类型图标
  const getTypeIcon = (type: string) => {
    switch (type) {
      case 'chat': return MessageCircle;
      case 'code': return Code;
      case 'analysis': return BarChart3;
      case 'automation': return Zap;
      default: return MessageCircle;
    }
  };

  // 获取状态颜色
  const getStatusColor = (status: string) => {
    switch (status) {
      case 'online': return 'bg-green-500';
      case 'busy': return 'bg-yellow-500';
      case 'offline': return 'bg-gray-400';
      default: return 'bg-gray-400';
    }
  };

  // 获取类型颜色
  const getTypeColor = (type: string) => {
    switch (type) {
      case 'chat': return 'text-blue-600 bg-blue-50';
      case 'code': return 'text-green-600 bg-green-50';
      case 'analysis': return 'text-purple-600 bg-purple-50';
      case 'automation': return 'text-orange-600 bg-orange-50';
      default: return 'text-gray-600 bg-gray-50';
    }
  };

  // 显示所有代理或只显示前3个
  const displayAgents = showAll ? agents : agents.slice(0, 3);

  return (
    <div className="space-y-2">
      {/* 头部 */}
      {!collapsed && (
        <div className="flex items-center justify-between px-2">
          <h3 className="text-sm font-medium text-gray-700">
            {isZh ? 'AI代理' : 'AI Agents'}
          </h3>
          <div className="flex items-center space-x-1">
            <Button variant="ghost" size="sm" onClick={onNewAgent}>
              <Plus className="w-4 h-4" />
            </Button>
            <Button variant="ghost" size="sm">
              <Settings className="w-4 h-4" />
            </Button>
            <Button variant="ghost" size="sm">
              <MoreHorizontal className="w-4 h-4" />
            </Button>
          </div>
        </div>
      )}

      {/* 代理列表 */}
      <div className="space-y-1">
        {displayAgents.map((agent) => {
          const TypeIcon = getTypeIcon(agent.type);
          const isSelected = currentAgent?.id === agent.id;
          
          return (
            <div
              key={agent.id}
              className={`flex items-center space-x-3 p-2 rounded-lg cursor-pointer transition-colors ${
                isSelected 
                  ? 'bg-blue-50 border border-blue-200' 
                  : 'hover:bg-gray-50'
              }`}
              onClick={() => onAgentSelect(agent)}
            >
              {/* 代理头像 */}
              <div className="relative">
                <Avatar className="w-8 h-8">
                  <AvatarFallback className="text-lg">{agent.avatar}</AvatarFallback>
                </Avatar>
                <div className={`absolute -bottom-1 -right-1 w-3 h-3 rounded-full border-2 border-white ${getStatusColor(agent.status)}`} />
              </div>

              {!collapsed && (
                <>
                  {/* 代理信息 */}
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center space-x-2">
                      <span className="text-sm font-medium text-gray-900 truncate">
                        {agent.name}
                      </span>
                      <Badge className={`text-xs ${getTypeColor(agent.type)}`}>
                        <TypeIcon className="w-3 h-3 mr-1" />
                        {agent.type}
                      </Badge>
                    </div>
                    <div className="text-xs text-gray-500 truncate">
                      {agent.description}
                    </div>
                    <div className="text-xs text-gray-400">
                      {isZh ? '最后活跃' : 'Last active'}: {agent.lastActive}
                    </div>
                  </div>

                  {/* 未读消息数量 */}
                  {agent.unreadCount && agent.unreadCount > 0 && (
                    <Badge variant="destructive" className="ml-2">
                      {agent.unreadCount}
                    </Badge>
                  )}
                </>
              )}
            </div>
          );
        })}
      </div>

      {/* 显示更多按钮 */}
      {!collapsed && agents.length > 3 && (
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setShowAll(!showAll)}
          className="w-full text-xs text-gray-500"
        >
          {showAll 
            ? `${isZh ? '收起' : 'Collapse'} (${agents.length - 3})` 
            : `${isZh ? '显示更多' : 'Show more'} (${agents.length - 3})`
          }
        </Button>
      )}

      {/* 折叠模式下的代理数量指示器 */}
      {collapsed && agents.length > 3 && (
        <div className="text-center">
          <Badge variant="secondary" className="text-xs">
            +{agents.length - 3}
          </Badge>
        </div>
      )}
    </div>
  );
}

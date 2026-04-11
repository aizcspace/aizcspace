import { useState } from 'react';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Input } from '../../../../components/ui/input';
import { Card } from '../../../../components/ui/card';
import { 
  Plus, 
  Search, 
  Pin, 
  Archive, 
  MoreHorizontal,
  MessageCircle,
  Clock,
  Star,
  Trash2,
  Edit
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';

interface ChatSession {
  id: string;
  agentId: string;
  agentName: string;
  title: string;
  lastMessage: string;
  lastMessageTime: string;
  unreadCount: number;
  status: 'active' | 'archived' | 'pinned';
  isFavorite?: boolean;
}

interface ChatSessionsProps {
  sessions: ChatSession[];
  currentSession: ChatSession | null;
  onSessionSelect: (session: ChatSession) => void;
  onNewSession: () => void;
  onSessionAction?: (session: ChatSession, action: string) => void;
}

export default function ChatSessions({ 
  sessions, 
  currentSession, 
  onSessionSelect, 
  onNewSession,
  onSessionAction
}: ChatSessionsProps) {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [filter, setFilter] = useState<'all' | 'pinned' | 'archived' | 'favorites'>('all');
  const [showArchived, setShowArchived] = useState(false);

  // 过滤会话
  const filteredSessions = sessions.filter(session => {
    const matchesSearch = session.title.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         session.lastMessage.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         session.agentName.toLowerCase().includes(searchQuery.toLowerCase());
    
    if (!matchesSearch) return false;

    switch (filter) {
      case 'pinned':
        return session.status === 'pinned';
      case 'archived':
        return session.status === 'archived';
      case 'favorites':
        return session.isFavorite;
      default:
        return session.status !== 'archived' || showArchived;
    }
  });

  // 获取状态颜色
  const getStatusColor = (status: string) => {
    switch (status) {
      case 'pinned': return 'text-yellow-600 bg-yellow-50';
      case 'archived': return 'text-gray-600 bg-gray-50';
      case 'active': return 'text-green-600 bg-green-50';
      default: return 'text-gray-600 bg-gray-50';
    }
  };

  // 获取状态文本
  const getStatusText = (status: string) => {
    switch (status) {
      case 'pinned': return isZh ? '置顶' : 'Pinned';
      case 'archived': return isZh ? '已归档' : 'Archived';
      case 'active': return isZh ? '活跃' : 'Active';
      default: return status;
    }
  };

  return (
    <div className="space-y-3">
      {/* 头部 */}
      <div className="flex items-center justify-between">
        <h3 className="text-sm font-medium text-gray-700">
          {isZh ? '聊天记录' : 'Chat History'}
        </h3>
        <div className="flex items-center space-x-1">
          <Button variant="ghost" size="sm" onClick={onNewSession}>
            <Plus className="w-4 h-4" />
          </Button>
          <Button variant="ghost" size="sm">
            <MoreHorizontal className="w-4 h-4" />
          </Button>
        </div>
      </div>

      {/* 搜索框 */}
      <div className="relative">
        <Search className="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" />
        <Input
          placeholder={isZh ? '搜索聊天记录...' : 'Search chat history...'}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="pl-9"
        />
      </div>

      {/* 过滤标签 */}
      <div className="flex space-x-1">
        {[
          { id: 'all', name: isZh ? '全部' : 'All' },
          { id: 'pinned', name: isZh ? '置顶' : 'Pinned' },
          { id: 'favorites', name: isZh ? '收藏' : 'Favorites' },
          { id: 'archived', name: isZh ? '归档' : 'Archived' }
        ].map((filterItem) => (
          <Button
            key={filterItem.id}
            variant={filter === filterItem.id ? 'default' : 'ghost'}
            size="sm"
            onClick={() => setFilter(filterItem.id as any)}
            className="text-xs"
          >
            {filterItem.name}
          </Button>
        ))}
      </div>

      {/* 会话列表 */}
      <div className="space-y-2 max-h-96 overflow-y-auto">
        {filteredSessions.length === 0 ? (
          <div className="text-center py-8 text-gray-500">
            <MessageCircle className="w-8 h-8 mx-auto mb-2 text-gray-300" />
            <div className="text-sm">
              {isZh ? '没有找到聊天记录' : 'No chat sessions found'}
            </div>
          </div>
        ) : (
          filteredSessions.map((session) => (
            <Card
              key={session.id}
              className={`p-3 cursor-pointer transition-all hover:shadow-md ${
                currentSession?.id === session.id 
                  ? 'ring-2 ring-blue-500 bg-blue-50' 
                  : 'hover:bg-gray-50'
              }`}
              onClick={() => onSessionSelect(session)}
            >
              <div className="flex items-start justify-between">
                <div className="flex-1 min-w-0">
                  {/* 会话标题和状态 */}
                  <div className="flex items-center space-x-2 mb-1">
                    <h4 className="text-sm font-medium text-gray-900 truncate">
                      {session.title}
                    </h4>
                    {session.status === 'pinned' && (
                      <Pin className="w-3 h-3 text-yellow-500" />
                    )}
                    {session.isFavorite && (
                      <Star className="w-3 h-3 text-yellow-500 fill-current" />
                    )}
                  </div>

                  {/* 代理名称 */}
                  <div className="text-xs text-gray-500 mb-1">
                    {isZh ? '代理' : 'Agent'}: {session.agentName}
                  </div>

                  {/* 最后消息 */}
                  <div className="text-xs text-gray-600 truncate mb-2">
                    {session.lastMessage}
                  </div>

                  {/* 时间和状态 */}
                  <div className="flex items-center justify-between">
                    <div className="flex items-center space-x-2">
                      <Clock className="w-3 h-3 text-gray-400" />
                      <span className="text-xs text-gray-400">
                        {session.lastMessageTime}
                      </span>
                    </div>
                    <div className="flex items-center space-x-1">
                      <Badge className={`text-xs ${getStatusColor(session.status)}`}>
                        {getStatusText(session.status)}
                      </Badge>
                      {session.unreadCount > 0 && (
                        <Badge variant="destructive" className="text-xs">
                          {session.unreadCount}
                        </Badge>
                      )}
                    </div>
                  </div>
                </div>

                {/* 操作按钮 */}
                <div className="flex items-center space-x-1 ml-2">
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={(e) => {
                      e.stopPropagation();
                      onSessionAction?.(session, 'edit');
                    }}
                  >
                    <Edit className="w-3 h-3" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={(e) => {
                      e.stopPropagation();
                      onSessionAction?.(session, 'archive');
                    }}
                  >
                    <Archive className="w-3 h-3" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={(e) => {
                      e.stopPropagation();
                      onSessionAction?.(session, 'delete');
                    }}
                  >
                    <Trash2 className="w-3 h-3" />
                  </Button>
                </div>
              </div>
            </Card>
          ))
        )}
      </div>

      {/* 显示归档会话切换 */}
      {filter === 'all' && (
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setShowArchived(!showArchived)}
          className="w-full text-xs"
        >
          {showArchived 
            ? `${isZh ? '隐藏归档会话' : 'Hide archived sessions'}` 
            : `${isZh ? '显示归档会话' : 'Show archived sessions'}`
          }
        </Button>
      )}
    </div>
  );
}

import React from 'react';
import { Card, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { useLanguage } from '@/context/LanguageContext';
import { 
  Star, 
  ExternalLink, 
  Settings, 
  Play,
  Clock
} from 'lucide-react';
import type { McpServer } from '../adapters/mcpApi';

interface McpServerCardProps {
  server: McpServer;
  onClick: (serverId: string) => void;
  onConfigure?: (server: McpServer) => void;
  onTest?: (server: McpServer) => void;
}

const McpServerCardOptimized: React.FC<McpServerCardProps> = ({
  server,
  onClick,
  onConfigure,
  onTest
}) => {
  const { isZh } = useLanguage();

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'active':
        return 'bg-green-500';
      case 'inactive':
        return 'bg-gray-400';
      case 'error':
        return 'bg-red-500';
      default:
        return 'bg-gray-400';
    }
  };

  const getStatusText = (status: string) => {
    if (isZh) {
      switch (status) {
        case 'active': return '活跃';
        case 'inactive': return '未激活';
        case 'error': return '错误';
        default: return '未知';
      }
    } else {
      switch (status) {
        case 'active': return 'Active';
        case 'inactive': return 'Inactive';
        case 'error': return 'Error';
        default: return 'Unknown';
      }
    }
  };

  const isFree = server.pricingSummary?.toLowerCase().startsWith('free') ?? false;

  return (
    <Card 
      className="group cursor-pointer transition-all duration-200 hover:shadow-lg hover:border-blue-300 border border-gray-200"
      onClick={() => onClick(server.id)}
    >
      <CardContent className="p-4">
        <div className="flex items-start justify-between mb-3">
          <div className="flex items-center gap-3">
            {/* 服务器图标 */}
            <div 
              className="w-10 h-10 rounded-lg flex items-center justify-center text-white flex-shrink-0"
              style={{ backgroundColor: server.isOfficial ? '#3B82F6' : '#8B5CF6' }}
            >
              {server.isOfficial ? '★' : '🔧'}
            </div>
            
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-2 mb-1">
                <h3 className="font-semibold text-sm text-gray-900 truncate">
                  {server.name}
                </h3>
                {server.isOfficial && (
                  <Badge variant="outline" className="text-xs bg-blue-50 text-blue-600 border-blue-200">
                    {isZh ? '官方' : 'Official'}
                  </Badge>
                )}
              </div>
              
              <div className="flex items-center gap-2 mb-2">
                <span className="text-xs text-gray-500">{server.provider}</span>
                <div className={`w-2 h-2 rounded-full ${getStatusColor('active')}`}></div>
                <span className="text-xs text-gray-600">{getStatusText('active')}</span>
              </div>
            </div>
          </div>
          
          {/* 评分 */}
          <div className="flex items-center gap-1 text-xs text-gray-600">
            <Star className="w-3 h-3 fill-yellow-400 text-yellow-400" />
            <span>{server.rating.toFixed(1)}</span>
          </div>
        </div>

        {/* 描述 */}
        <p className="text-xs text-gray-600 mb-3 line-clamp-2">
          {server.brief}
        </p>

        {/* 标签 */}
        <div className="flex flex-wrap gap-1 mb-3">
          {server.categories.slice(0, 3).map(category => (
            <Badge 
              key={category} 
              variant="outline" 
              className="text-xs px-2 py-0.5 bg-gray-100 text-gray-600 border-gray-200"
            >
              {category}
            </Badge>
          ))}
          {server.categories.length > 3 && (
            <Badge variant="outline" className="text-xs px-2 py-0.5 bg-gray-100 text-gray-600 border-gray-200">
              +{server.categories.length - 3}
            </Badge>
          )}
        </div>

        {/* 价格和协议信息 */}
        <div className="flex items-center justify-between mb-3">
          <div className="flex items-center gap-2">
            <Badge 
              variant={isFree ? 'outline' : 'default'}
              className={`text-xs ${
                isFree 
                  ? 'bg-green-50 text-green-600 border-green-200' 
                  : 'bg-blue-50 text-blue-600 border-blue-200'
              }`}
            >
              {server.pricingSummary || (isZh ? '免费' : 'Free')}
            </Badge>
            {server.protocolVersion && (
              <span className="text-xs text-gray-500">
                v{server.protocolVersion}
              </span>
            )}
          </div>
          
          <div className="flex items-center gap-1 text-xs text-gray-500">
            <Clock className="w-3 h-3" />
            <span>{new Date(server.updatedAt).toLocaleDateString()}</span>
          </div>
        </div>

        {/* 操作按钮 */}
        <div className="flex gap-2">
          <Button
            size="sm"
            variant="outline"
            className="flex-1 h-8 text-xs"
            onClick={(e) => {
              e.stopPropagation();
              onConfigure?.(server);
            }}
          >
            <Settings className="w-3 h-3 mr-1" />
            {isZh ? '配置' : 'Configure'}
          </Button>
          
          <Button
            size="sm"
            variant="outline"
            className="flex-1 h-8 text-xs"
            onClick={(e) => {
              e.stopPropagation();
              onTest?.(server);
            }}
          >
            <Play className="w-3 h-3 mr-1" />
            {isZh ? '测试' : 'Test'}
          </Button>
          
          <Button
            size="sm"
            variant="ghost"
            className="h-8 w-8 p-0"
            onClick={(e) => {
              e.stopPropagation();
              onClick(server.id);
            }}
          >
            <ExternalLink className="w-3 h-3" />
          </Button>
        </div>
      </CardContent>
    </Card>
  );
};

export default McpServerCardOptimized;

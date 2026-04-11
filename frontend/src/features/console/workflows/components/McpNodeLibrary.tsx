import React, { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { 
  Wrench,
  Globe,
  Code,
  Database,
  MessageCircle,
  Cloud,
  Settings,
  TestTube,
  Search
} from 'lucide-react';

// MCP服务器类型定义（暂时未使用，但保留以备将来扩展）
// interface McpServer {
//   id: string;
//   name: string;
//   provider: string;
//   categories: string[];
//   tags: string[];
//   brief: string;
//   rating: number;
//   updatedAt: string;
//   isOfficial: boolean;
//   pricingSummary?: string;
//   protocolVersion?: string;
//   transport?: 'http'|'websocket'|'stdio';
// }

// MCP工具类型定义
interface McpTool {
  name: string;
  description: string;
  category: string;
  icon: React.ComponentType<any>;
}

// 示例MCP工具数据
const MCP_TOOLS: McpTool[] = [
  {
    name: 'browser.open',
    description: '打开网页',
    category: 'web',
    icon: Globe
  },
  {
    name: 'repo.clone',
    description: '克隆仓库',
    category: 'development',
    icon: Code
  },
  {
    name: 'shell.exec',
    description: '执行Shell命令',
    category: 'system',
    icon: Settings
  },
  {
    name: 'db.query',
    description: '执行数据库查询',
    category: 'database',
    icon: Database
  },
  {
    name: 'file.read',
    description: '读取文件',
    category: 'storage',
    icon: Cloud
  },
  {
    name: 'webhook.send',
    description: '发送Webhook',
    category: 'communication',
    icon: MessageCircle
  }
];

interface McpNodeLibraryProps {
  onNodeSelect: (nodeType: string, data: any) => void;
  onConfigureNode?: (data: any) => void;
  onTestNode?: (data: any) => void;
}

const McpNodeLibrary: React.FC<McpNodeLibraryProps> = ({
  onNodeSelect,
  onConfigureNode,
  onTestNode
}) => {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<string>('all');

  // 分类定义
  const categories = {
    all: { name: isZh ? '全部' : 'All', icon: Wrench },
    web: { name: isZh ? 'Web' : 'Web', icon: Globe },
    development: { name: isZh ? '开发' : 'Development', icon: Code },
    storage: { name: isZh ? '存储' : 'Storage', icon: Cloud },
    database: { name: isZh ? '数据库' : 'Database', icon: Database },
    communication: { name: isZh ? '通信' : 'Communication', icon: MessageCircle }
  };

  // 过滤工具
  const filteredTools = MCP_TOOLS.filter(tool => {
    const matchesCategory = selectedCategory === 'all' || tool.category === selectedCategory;
    const matchesSearch = tool.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                          tool.description.toLowerCase().includes(searchQuery.toLowerCase());
    return matchesCategory && matchesSearch;
  });

  const handleNodeDrag = (tool: McpTool) => {
    onNodeSelect('mcp_tool', tool);
  };

  return (
    <div className="px-2 py-2 h-full flex flex-col relative">
      {/* 搜索框 */}
      <div className="relative mb-2">
        <Search className="w-3.5 h-3.5 absolute left-2 top-2 text-gray-400"/>
        <input
          type="text"
          placeholder={isZh ? '搜索MCP工具...' : 'Search MCP tools...'}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="w-full pl-7 h-8 text-xs border border-white/10 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 bg-white/5 text-white placeholder:text-gray-500"
        />
      </div>

      {/* 分类筛选 */}
      <div className="mb-3">
        <div className="flex flex-wrap gap-1">
          {Object.entries(categories).map(([key, category]) => {
            const Icon = category.icon;
            return (
              <button
                key={key}
                className={`text-[10px] px-2 py-1 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${
                  selectedCategory === key
                    ? 'bg-white/10 text-white hover:bg-white/15'
                    : 'text-gray-400 hover:text-gray-200'
                }`}
                onClick={() => setSelectedCategory(key)}
              >
                <Icon className="w-3 h-3 mr-1" />
                {category.name}
              </button>
            );
          })}
        </div>
      </div>

      {/* MCP工具列表 */}
      <div className="space-y-2 text-xs flex-1 overflow-auto pr-1 scrollbar-invisible">
        {filteredTools.map(tool => {
          const Icon = tool.icon;
          return (
            <div
              key={tool.name}
              className="w-full h-8 px-2 rounded-md border border-white/10 bg-white/5 hover:bg-white/10 cursor-move flex items-center gap-2 text-gray-300 hover:text-white transition group"
              title={`${tool.name} - ${tool.description}`}
              draggable
              onDragStart={() => handleNodeDrag(tool)}
            >
              {/* 图标 */}
              <div className="w-4 h-4 rounded flex items-center justify-center text-white bg-blue-500 flex-shrink-0">
                <Icon className="w-2.5 h-2.5" />
              </div>
              
              {/* 工具名称 */}
              <span className="truncate flex-1 text-[11px] font-mono">
                {tool.name}
              </span>
              
              {/* 操作按钮 - 只在hover时显示 */}
              <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                <button
                  className="w-4 h-4 rounded flex items-center justify-center text-gray-500 hover:text-blue-600 hover:bg-blue-50"
                  onClick={(e) => {
                    e.stopPropagation();
                    onTestNode?.(tool);
                  }}
                  title={isZh ? '测试' : 'Test'}
                >
                  <TestTube className="w-2.5 h-2.5" />
                </button>
                <button
                  className="w-4 h-4 rounded flex items-center justify-center text-gray-500 hover:text-blue-600 hover:bg-blue-50"
                  onClick={(e) => {
                    e.stopPropagation();
                    onConfigureNode?.(tool);
                  }}
                  title={isZh ? '配置' : 'Configure'}
                >
                  <Settings className="w-2.5 h-2.5" />
                </button>
              </div>
            </div>
          );
        })}
        
        {filteredTools.length === 0 && (
          <div className="text-center py-8 text-gray-500">
            <Wrench className="w-8 h-8 mx-auto mb-2 opacity-50" />
            <p className="text-xs">{isZh ? '没有找到匹配的MCP工具' : 'No matching MCP tools found'}</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default McpNodeLibrary;

import React, { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';
import { 
  Brain, 
  Code, 
  MessageCircle, 
  Cloud, 
  Link, 
  Settings,
  TestTube,
  Search
} from 'lucide-react';

// 集成类型定义
interface IntegrationType {
  id: string;
  name: string;
  nameEn: string;
  category: 'ai' | 'development' | 'communication' | 'storage' | 'blockchain';
  icon: React.ComponentType<any>;
  color: string;
  description: string;
  descriptionEn: string;
  status: 'active' | 'inactive' | 'error';
  configured: boolean;
  actions: string[];
  lastUsed?: Date;
  usageCount?: number;
}

// 节点分类
const NODE_CATEGORIES = {
  ai: {
    name: 'AI服务',
    nameEn: 'AI Services',
    icon: Brain,
    color: 'purple',
    description: '人工智能和机器学习服务',
    descriptionEn: 'AI and machine learning services'
  },
  development: {
    name: '开发工具',
    nameEn: 'Development Tools',
    icon: Code,
    color: 'blue',
    description: '代码管理和项目管理工具',
    descriptionEn: 'Code management and project management tools'
  },
  communication: {
    name: '通信服务',
    nameEn: 'Communication',
    icon: MessageCircle,
    color: 'green',
    description: '团队协作和消息服务',
    descriptionEn: 'Team collaboration and messaging services'
  },
  storage: {
    name: '存储服务',
    nameEn: 'Storage',
    icon: Cloud,
    color: 'orange',
    description: '文件和数据存储服务',
    descriptionEn: 'File and data storage services'
  },
  blockchain: {
    name: '区块链',
    nameEn: 'Blockchain',
    icon: Link,
    color: 'yellow',
    description: '区块链和Web3服务',
    descriptionEn: 'Blockchain and Web3 services'
  }
};

// 示例集成数据
const INTEGRATIONS: IntegrationType[] = [
  // AI服务
  {
    id: 'openai',
    name: 'OpenAI',
    nameEn: 'OpenAI',
    category: 'ai',
    icon: Brain,
    color: 'purple',
    description: 'GPT-4, DALL-E, Whisper等AI服务',
    descriptionEn: 'GPT-4, DALL-E, Whisper and other AI services',
    status: 'active',
    configured: true,
    actions: ['chat_completion', 'image_generation', 'text_to_speech'],
    lastUsed: new Date('2024-01-15'),
    usageCount: 156
  },
  {
    id: 'anthropic',
    name: 'Anthropic',
    nameEn: 'Anthropic',
    category: 'ai',
    icon: Brain,
    color: 'purple',
    description: 'Claude AI助手服务',
    descriptionEn: 'Claude AI assistant service',
    status: 'active',
    configured: true,
    actions: ['chat_completion', 'text_analysis'],
    lastUsed: new Date('2024-01-14'),
    usageCount: 89
  },
  
  // 开发工具
  {
    id: 'github',
    name: 'GitHub',
    nameEn: 'GitHub',
    category: 'development',
    icon: Code,
    color: 'blue',
    description: '代码仓库和项目管理',
    descriptionEn: 'Code repository and project management',
    status: 'active',
    configured: true,
    actions: ['create_issue', 'create_pr', 'get_repo_info', 'webhook'],
    lastUsed: new Date('2024-01-13'),
    usageCount: 234
  },
  {
    id: 'gitlab',
    name: 'GitLab',
    nameEn: 'GitLab',
    category: 'development',
    icon: Code,
    color: 'blue',
    description: 'DevOps平台和代码管理',
    descriptionEn: 'DevOps platform and code management',
    status: 'inactive',
    configured: false,
    actions: ['create_issue', 'create_merge_request', 'get_project_info'],
    lastUsed: undefined,
    usageCount: 0
  },
  
  // 通信服务
  {
    id: 'slack',
    name: 'Slack',
    nameEn: 'Slack',
    category: 'communication',
    icon: MessageCircle,
    color: 'green',
    description: '团队协作和消息平台',
    descriptionEn: 'Team collaboration and messaging platform',
    status: 'active',
    configured: true,
    actions: ['send_message', 'create_channel', 'upload_file'],
    lastUsed: new Date('2024-01-12'),
    usageCount: 67
  },
  {
    id: 'discord',
    name: 'Discord',
    nameEn: 'Discord',
    category: 'communication',
    icon: MessageCircle,
    color: 'green',
    description: '游戏和社区聊天平台',
    descriptionEn: 'Gaming and community chat platform',
    status: 'inactive',
    configured: false,
    actions: ['send_message', 'create_channel', 'manage_roles'],
    lastUsed: undefined,
    usageCount: 0
  },
  
  // 存储服务
  {
    id: 'aws-s3',
    name: 'AWS S3',
    nameEn: 'AWS S3',
    category: 'storage',
    icon: Cloud,
    color: 'orange',
    description: 'Amazon云存储服务',
    descriptionEn: 'Amazon cloud storage service',
    status: 'active',
    configured: true,
    actions: ['upload_file', 'download_file', 'list_files', 'delete_file'],
    lastUsed: new Date('2024-01-11'),
    usageCount: 45
  },
  {
    id: 'minio',
    name: 'MinIO',
    nameEn: 'MinIO',
    category: 'storage',
    icon: Cloud,
    color: 'orange',
    description: '开源对象存储服务',
    descriptionEn: 'Open source object storage service',
    status: 'active',
    configured: true,
    actions: ['upload_file', 'download_file', 'list_files', 'delete_file'],
    lastUsed: new Date('2024-01-10'),
    usageCount: 23
  },
  
  // 区块链
  {
    id: 'ethereum',
    name: 'Ethereum',
    nameEn: 'Ethereum',
    category: 'blockchain',
    icon: Link,
    color: 'yellow',
    description: '以太坊区块链网络',
    descriptionEn: 'Ethereum blockchain network',
    status: 'inactive',
    configured: false,
    actions: ['send_transaction', 'call_contract', 'get_balance'],
    lastUsed: undefined,
    usageCount: 0
  }
];

interface WorkflowNodeLibraryProps {
  onNodeSelect: (nodeType: string, integration: IntegrationType) => void;
  onConfigureIntegration: (integration: IntegrationType) => void;
  onTestIntegration: (integration: IntegrationType) => void;
}

const WorkflowNodeLibraryOptimized: React.FC<WorkflowNodeLibraryProps> = ({
  onNodeSelect,
  onConfigureIntegration,
  onTestIntegration
}) => {
  const { isZh } = useLanguage();
  const [selectedCategory, setSelectedCategory] = useState<string>('all');
  const [searchQuery, setSearchQuery] = useState('');

  // 过滤集成
  const filteredIntegrations = INTEGRATIONS.filter(integration => {
    const matchesCategory = selectedCategory === 'all' || integration.category === selectedCategory;
    const matchesSearch = (isZh ? integration.name : integration.nameEn).toLowerCase().includes(searchQuery.toLowerCase()) ||
                          (isZh ? integration.description : integration.descriptionEn).toLowerCase().includes(searchQuery.toLowerCase());
    return matchesCategory && matchesSearch;
  });

  // 按类别分组
  const groupedIntegrations = filteredIntegrations.reduce((acc, integration) => {
    (acc[integration.category] = acc[integration.category] || []).push(integration);
    return acc;
  }, {} as Record<string, IntegrationType[]>);

  const handleNodeDrag = (integration: IntegrationType) => {
    onNodeSelect(integration.id, integration);
  };

  return (
    <div className="h-full flex flex-col bg-white">
      {/* 搜索区域 */}
      <div className="p-3 border-b bg-gray-50">
        <div className="relative mb-3">
          <Search className="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" />
          <input
            type="text"
            placeholder={isZh ? '搜索节点' : 'Search Nodes'}
            className="w-full pl-10 pr-4 py-2 text-sm border border-gray-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500 bg-white"
          />
        </div>
        
        <div className="relative">
          <Search className="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" />
          <input
            type="text"
            placeholder={isZh ? '搜索集成服务...' : 'Search Integration Services...'}
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="w-full pl-10 pr-4 py-2 text-sm border border-gray-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500 bg-white"
          />
        </div>
      </div>
      
      {/* 分类筛选 */}
      <div className="p-3 border-b">
        <div className="flex flex-wrap gap-2">
          <Button
            variant={selectedCategory === 'all' ? 'default' : 'outline'}
            size="sm"
            onClick={() => setSelectedCategory('all')}
            className={`text-xs px-3 py-1.5 h-7 ${
              selectedCategory === 'all' 
                ? 'bg-blue-600 text-white border-blue-600' 
                : 'bg-gray-100 text-gray-700 border-gray-200 hover:bg-gray-200'
            }`}
          >
            {isZh ? '全部' : 'All'}
          </Button>
          {Object.entries(NODE_CATEGORIES).map(([key, category]) => {
            const Icon = category.icon;
            return (
              <Button
                key={key}
                variant={selectedCategory === key ? 'default' : 'outline'}
                size="sm"
                onClick={() => setSelectedCategory(key)}
                className={`text-xs px-3 py-1.5 h-7 flex items-center gap-1.5 ${
                  selectedCategory === key 
                    ? 'bg-blue-600 text-white border-blue-600' 
                    : 'bg-gray-100 text-gray-700 border-gray-200 hover:bg-gray-200'
                }`}
              >
                <Icon className="w-3.5 h-3.5" />
                {isZh ? category.name : category.nameEn}
              </Button>
            );
          })}
        </div>
      </div>

      {/* 集成列表 */}
      <div className="flex-1 overflow-y-auto">
        {Object.entries(groupedIntegrations).map(([categoryKey, integrations]) => {
          const category = NODE_CATEGORIES[categoryKey as keyof typeof NODE_CATEGORIES];
          const Icon = category.icon;
          
          return (
            <div key={categoryKey} className="mb-6">
              {/* 分类标题 */}
              <div className="px-4 py-2 bg-gray-50 border-b border-gray-200">
                <div className="flex items-center gap-2">
                  <Icon className="w-4 h-4 text-gray-600" />
                  <h3 className="text-sm font-semibold text-gray-700">
                    {isZh ? category.name : category.nameEn}
                  </h3>
                  <Badge variant="secondary" className="text-xs bg-gray-200 text-gray-600">
                    {integrations.length}
                  </Badge>
                </div>
              </div>
              
              {/* 集成卡片列表 */}
              <div className="p-2 space-y-2">
                {integrations.map(integration => {
                  const IntegrationIcon = integration.icon;
                  return (
                    <div
                      key={integration.id}
                      className="group p-3 bg-white border border-gray-200 rounded-lg hover:border-blue-300 hover:shadow-sm transition-all duration-200 cursor-grab active:cursor-grabbing"
                      draggable
                      onDragStart={() => handleNodeDrag(integration)}
                    >
                      <div className="flex items-center space-x-3">
                        {/* 图标 */}
                        <div 
                          className="w-8 h-8 rounded-lg flex items-center justify-center text-white flex-shrink-0"
                          style={{ backgroundColor: integration.color || '#007bff' }}
                        >
                          <IntegrationIcon className="w-4 h-4" />
                        </div>
                        
                        {/* 内容区域 */}
                        <div className="flex-1 min-w-0">
                          <div className="flex items-center gap-2 mb-1">
                            <h4 className="font-medium text-sm text-gray-900 truncate">
                              {isZh ? integration.name : integration.nameEn}
                            </h4>
                            {integration.configured && (
                              <div className="w-2 h-2 bg-green-500 rounded-full flex-shrink-0"></div>
                            )}
                            <div className={`w-2 h-2 rounded-full flex-shrink-0 ${
                              integration.status === 'active' ? 'bg-blue-500' : 'bg-gray-400'
                            }`}></div>
                          </div>
                          
                          <p className="text-xs text-gray-600 mb-2 line-clamp-1">
                            {isZh ? integration.description : integration.descriptionEn}
                          </p>
                          
                          <div className="flex flex-wrap gap-1">
                            {integration.actions.slice(0, 2).map(action => (
                              <span 
                                key={action} 
                                className="px-2 py-0.5 bg-gray-100 text-gray-600 text-xs rounded"
                              >
                                {action}
                              </span>
                            ))}
                            {integration.actions.length > 2 && (
                              <span className="px-2 py-0.5 bg-gray-100 text-gray-600 text-xs rounded">
                                +{integration.actions.length - 2}
                              </span>
                            )}
                          </div>
                        </div>
                        
                        {/* 操作按钮 */}
                        <div className="flex gap-1 flex-shrink-0 opacity-0 group-hover:opacity-100 transition-opacity">
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={(e) => {
                              e.stopPropagation();
                              onTestIntegration(integration);
                            }}
                            disabled={!integration.configured}
                            className="h-6 w-6 p-0 text-gray-500 hover:text-blue-600"
                          >
                            <TestTube className="w-3 h-3" />
                          </Button>
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={(e) => {
                              e.stopPropagation();
                              onConfigureIntegration(integration);
                            }}
                            className="h-6 w-6 p-0 text-gray-500 hover:text-blue-600"
                          >
                            <Settings className="w-3 h-3" />
                          </Button>
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          );
        })}
        
        {filteredIntegrations.length === 0 && (
          <div className="text-center py-8 text-gray-500">
            <Settings className="w-12 h-12 mx-auto mb-4 opacity-50" />
            <p>{isZh ? '没有找到匹配的集成服务' : 'No matching integration services found'}</p>
            <Button 
              variant="outline" 
              className="mt-4"
              onClick={() => {
                setSearchQuery('');
                setSelectedCategory('all');
              }}
            >
              {isZh ? '重置筛选' : 'Reset Filters'}
            </Button>
          </div>
        )}
      </div>
    </div>
  );
};

export default WorkflowNodeLibraryOptimized;

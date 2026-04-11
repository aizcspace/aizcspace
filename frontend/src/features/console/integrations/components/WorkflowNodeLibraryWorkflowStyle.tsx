import React, { useState } from 'react';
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

interface WorkflowNodeLibraryWorkflowStyleProps {
  onNodeSelect: (nodeType: string, integration: IntegrationType) => void;
  onConfigureIntegration: (integration: IntegrationType) => void;
  onTestIntegration: (integration: IntegrationType) => void;
}

const WorkflowNodeLibraryWorkflowStyle: React.FC<WorkflowNodeLibraryWorkflowStyleProps> = ({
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
    <div className="px-2 py-2 h-full flex flex-col relative">
      {/* 搜索框 */}
      <div className="relative mb-2">
        <Search className="w-3.5 h-3.5 absolute left-2 top-2 text-gray-400"/>
        <input
          type="text"
          placeholder={isZh ? '搜索集成服务...' : 'Search integration services...'}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="w-full pl-7 h-8 text-xs border border-gray-200 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 bg-white"
        />
      </div>

      {/* 分类筛选 */}
      <div className="mb-3">
        <div className="flex flex-wrap gap-1">
          <button
            className={`text-[10px] px-2 py-1 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${
              selectedCategory === 'all' 
                ? 'bg-blue-600 text-white' 
                : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
            }`}
            onClick={() => setSelectedCategory('all')}
          >
            {isZh ? '全部' : 'All'}
          </button>
          {Object.entries(NODE_CATEGORIES).map(([key, category]) => {
            const Icon = category.icon;
            return (
              <button
                key={key}
                className={`text-[10px] px-2 py-1 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${
                  selectedCategory === key 
                    ? 'bg-blue-600 text-white' 
                    : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                }`}
                onClick={() => setSelectedCategory(key)}
              >
                <Icon className="w-3 h-3 mr-1" />
                {isZh ? category.name : category.nameEn}
              </button>
            );
          })}
        </div>
      </div>

      {/* 集成列表 */}
      <div className="space-y-2 text-xs flex-1 overflow-auto pr-1 scrollbar-invisible">
        {Object.entries(groupedIntegrations).map(([categoryKey, integrations]) => {
          const category = NODE_CATEGORIES[categoryKey as keyof typeof NODE_CATEGORIES];
          const Icon = category.icon;
          
          return (
            <div key={categoryKey} className="space-y-1">
              {/* 分类标题 */}
              <div className="flex items-center gap-1 text-[10px] font-medium text-gray-600 px-1 py-1">
                <Icon className="w-3 h-3" />
                {isZh ? category.name : category.nameEn} {integrations.length}
              </div>
              
              {/* 集成节点列表 */}
              {integrations.map(integration => {
                const IntegrationIcon = integration.icon;
                return (
                  <div
                    key={integration.id}
                    className="w-full h-8 px-2 rounded-md border border-slate-200 bg-white hover:bg-slate-50 cursor-move flex items-center gap-2 text-slate-700 transition group"
                    title={`${isZh ? integration.name : integration.nameEn} - ${isZh ? integration.description : integration.descriptionEn}`}
                    draggable
                    onDragStart={() => handleNodeDrag(integration)}
                  >
                    {/* 图标 */}
                    <div 
                      className="w-4 h-4 rounded flex items-center justify-center text-white flex-shrink-0"
                      style={{ backgroundColor: integration.color || '#007bff' }}
                    >
                      <IntegrationIcon className="w-2.5 h-2.5" />
                    </div>
                    
                    {/* 名称 */}
                    <span className="truncate flex-1 text-[11px]">
                      {isZh ? integration.name : integration.nameEn}
                    </span>
                    
                    {/* 状态指示器 */}
                    <div className="flex items-center gap-1 flex-shrink-0">
                      {integration.configured && (
                        <div className="w-1.5 h-1.5 bg-green-500 rounded-full" title={isZh ? '已配置' : 'Configured'}></div>
                      )}
                      <div 
                        className={`w-1.5 h-1.5 rounded-full ${
                          integration.status === 'active' ? 'bg-blue-500' : 'bg-gray-400'
                        }`}
                        title={integration.status === 'active' ? (isZh ? '活跃' : 'Active') : (isZh ? '未激活' : 'Inactive')}
                      ></div>
                    </div>
                    
                    {/* 操作按钮 - 只在hover时显示 */}
                    <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                      <button
                        className="w-4 h-4 rounded flex items-center justify-center text-gray-500 hover:text-blue-600 hover:bg-blue-50"
                        onClick={(e) => {
                          e.stopPropagation();
                          onTestIntegration(integration);
                        }}
                        disabled={!integration.configured}
                        title={isZh ? '测试' : 'Test'}
                      >
                        <TestTube className="w-2.5 h-2.5" />
                      </button>
                      <button
                        className="w-4 h-4 rounded flex items-center justify-center text-gray-500 hover:text-blue-600 hover:bg-blue-50"
                        onClick={(e) => {
                          e.stopPropagation();
                          onConfigureIntegration(integration);
                        }}
                        title={isZh ? '配置' : 'Configure'}
                      >
                        <Settings className="w-2.5 h-2.5" />
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          );
        })}
        
        {filteredIntegrations.length === 0 && (
          <div className="text-center py-8 text-gray-500">
            <Settings className="w-8 h-8 mx-auto mb-2 opacity-50" />
            <p className="text-xs">{isZh ? '没有找到匹配的集成服务' : 'No matching integration services found'}</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default WorkflowNodeLibraryWorkflowStyle;

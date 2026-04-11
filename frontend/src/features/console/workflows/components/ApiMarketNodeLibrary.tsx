import React, { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { 
  Plug,
  Globe,
  Code,
  MessageCircle,
  Cloud,
  Link,
  Settings,
  TestTube,
  Search,
  Star,
  ExternalLink
} from 'lucide-react';

// API服务类型定义
interface ApiService {
  id: string;
  name: string;
  provider: string;
  categories: string[];
  tags: string[];
  brief: string;
  rating: number;
  updatedAt: string;
  isOfficial: boolean;
  pricingSummary?: string;
  baseUrl?: string;
  endpoints: string[];
}

// 示例API服务数据
const API_SERVICES: ApiService[] = [
  {
    id: 'openai-api',
    name: 'OpenAI API',
    provider: 'OpenAI',
    categories: ['ai'],
    tags: ['gpt', 'dall-e', 'whisper'],
    brief: 'OpenAI API服务',
    rating: 4.9,
    updatedAt: '2024-01-15',
    isOfficial: true,
    pricingSummary: 'Pay per use',
    baseUrl: 'https://api.openai.com',
    endpoints: ['/v1/chat/completions', '/v1/images/generations', '/v1/audio/transcriptions']
  },
  {
    id: 'github-api',
    name: 'GitHub API',
    provider: 'GitHub',
    categories: ['development'],
    tags: ['git', 'repository', 'issues'],
    brief: 'GitHub REST API',
    rating: 4.7,
    updatedAt: '2024-01-14',
    isOfficial: true,
    pricingSummary: 'Free tier available',
    baseUrl: 'https://api.github.com',
    endpoints: ['/repos', '/issues', '/pulls', '/users']
  },
  {
    id: 'slack-api',
    name: 'Slack API',
    provider: 'Slack',
    categories: ['communication'],
    tags: ['messaging', 'team', 'bot'],
    brief: 'Slack Web API',
    rating: 4.6,
    updatedAt: '2024-01-13',
    isOfficial: true,
    pricingSummary: 'Free tier available',
    baseUrl: 'https://slack.com/api',
    endpoints: ['/chat.postMessage', '/conversations.list', '/users.list']
  },
  {
    id: 'aws-s3-api',
    name: 'AWS S3 API',
    provider: 'Amazon',
    categories: ['storage'],
    tags: ['storage', 'cloud', 'files'],
    brief: 'Amazon S3 REST API',
    rating: 4.5,
    updatedAt: '2024-01-12',
    isOfficial: true,
    pricingSummary: 'Pay per use',
    baseUrl: 'https://s3.amazonaws.com',
    endpoints: ['/bucket', '/object', '/multipart']
  },
  {
    id: 'stripe-api',
    name: 'Stripe API',
    provider: 'Stripe',
    categories: ['payment'],
    tags: ['payment', 'billing', 'subscription'],
    brief: 'Stripe支付API',
    rating: 4.8,
    updatedAt: '2024-01-11',
    isOfficial: true,
    pricingSummary: 'Transaction fees',
    baseUrl: 'https://api.stripe.com',
    endpoints: ['/v1/charges', '/v1/customers', '/v1/subscriptions']
  },
  {
    id: 'twilio-api',
    name: 'Twilio API',
    provider: 'Twilio',
    categories: ['communication'],
    tags: ['sms', 'voice', 'video'],
    brief: 'Twilio通信API',
    rating: 4.4,
    updatedAt: '2024-01-10',
    isOfficial: true,
    pricingSummary: 'Pay per use',
    baseUrl: 'https://api.twilio.com',
    endpoints: ['/Messages', '/Calls', '/Video']
  }
];

interface ApiMarketNodeLibraryProps {
  onNodeSelect: (nodeType: string, data: any) => void;
  onConfigureNode?: (data: any) => void;
  onTestNode?: (data: any) => void;
}

const ApiMarketNodeLibrary: React.FC<ApiMarketNodeLibraryProps> = ({
  onNodeSelect,
  onConfigureNode,
  onTestNode
}) => {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<string>('all');

  // 分类定义
  const categories = {
    all: { name: isZh ? '全部' : 'All', icon: Plug },
    ai: { name: isZh ? 'AI服务' : 'AI Services', icon: Globe },
    development: { name: isZh ? '开发工具' : 'Development', icon: Code },
    communication: { name: isZh ? '通信' : 'Communication', icon: MessageCircle },
    storage: { name: isZh ? '存储' : 'Storage', icon: Cloud },
    payment: { name: isZh ? '支付' : 'Payment', icon: Link }
  };

  // 过滤API服务
  const filteredServices = API_SERVICES.filter(service => {
    const matchesCategory = selectedCategory === 'all' || service.categories.includes(selectedCategory);
    const matchesSearch = service.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                          service.brief.toLowerCase().includes(searchQuery.toLowerCase()) ||
                          service.tags.some(tag => tag.toLowerCase().includes(searchQuery.toLowerCase()));
    return matchesCategory && matchesSearch;
  });

  const handleNodeDrag = (service: ApiService) => {
    onNodeSelect('api_service', service);
  };

  const getCategoryIcon = (categories: string[]) => {
    if (categories.includes('ai')) return Globe;
    if (categories.includes('development')) return Code;
    if (categories.includes('communication')) return MessageCircle;
    if (categories.includes('storage')) return Cloud;
    if (categories.includes('payment')) return Link;
    return Plug;
  };

  const getCategoryColor = (categories: string[]) => {
    if (categories.includes('ai')) return 'bg-purple-500';
    if (categories.includes('development')) return 'bg-blue-500';
    if (categories.includes('communication')) return 'bg-green-500';
    if (categories.includes('storage')) return 'bg-orange-500';
    if (categories.includes('payment')) return 'bg-yellow-500';
    return 'bg-gray-500';
  };

  return (
    <div className="px-2 py-2 h-full flex flex-col relative">
      {/* 搜索框 */}
      <div className="relative mb-2">
        <Search className="w-3.5 h-3.5 absolute left-2 top-2 text-gray-400"/>
        <input
          type="text"
          placeholder={isZh ? '搜索API服务...' : 'Search API services...'}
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

      {/* API服务列表 */}
      <div className="space-y-2 text-xs flex-1 overflow-auto pr-1 scrollbar-invisible">
        {filteredServices.map(service => {
          const Icon = getCategoryIcon(service.categories);
          const colorClass = getCategoryColor(service.categories);
          
          return (
            <div
              key={service.id}
              className="w-full h-8 px-2 rounded-md border border-white/10 bg-white/5 hover:bg-white/10 cursor-move flex items-center gap-2 text-gray-300 hover:text-white transition group"
              title={`${service.name} - ${service.brief}`}
              draggable
              onDragStart={() => handleNodeDrag(service)}
            >
              {/* 图标 */}
              <div className={`w-4 h-4 rounded flex items-center justify-center text-white ${colorClass} flex-shrink-0`}>
                <Icon className="w-2.5 h-2.5" />
              </div>
              
              {/* 服务名称 */}
              <span className="truncate flex-1 text-[11px]">
                {service.name}
              </span>
              
              {/* 评分 */}
              <div className="flex items-center gap-1 text-[10px] text-gray-500 flex-shrink-0">
                <Star className="w-2.5 h-2.5 fill-yellow-400 text-yellow-400" />
                <span>{service.rating}</span>
              </div>
              
              {/* 操作按钮 - 只在hover时显示 */}
              <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                <button
                  className="w-4 h-4 rounded flex items-center justify-center text-gray-500 hover:text-blue-600 hover:bg-blue-50"
                  onClick={(e) => {
                    e.stopPropagation();
                    onTestNode?.(service);
                  }}
                  title={isZh ? '测试' : 'Test'}
                >
                  <TestTube className="w-2.5 h-2.5" />
                </button>
                <button
                  className="w-4 h-4 rounded flex items-center justify-center text-gray-500 hover:text-blue-600 hover:bg-blue-50"
                  onClick={(e) => {
                    e.stopPropagation();
                    onConfigureNode?.(service);
                  }}
                  title={isZh ? '配置' : 'Configure'}
                >
                  <Settings className="w-2.5 h-2.5" />
                </button>
                <button
                  className="w-4 h-4 rounded flex items-center justify-center text-gray-500 hover:text-blue-600 hover:bg-blue-50"
                  onClick={(e) => {
                    e.stopPropagation();
                    window.open(service.baseUrl, '_blank');
                  }}
                  title={isZh ? '查看文档' : 'View Docs'}
                >
                  <ExternalLink className="w-2.5 h-2.5" />
                </button>
              </div>
            </div>
          );
        })}
        
        {filteredServices.length === 0 && (
          <div className="text-center py-8 text-gray-500">
            <Plug className="w-8 h-8 mx-auto mb-2 opacity-50" />
            <p className="text-xs">{isZh ? '没有找到匹配的API服务' : 'No matching API services found'}</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default ApiMarketNodeLibrary;

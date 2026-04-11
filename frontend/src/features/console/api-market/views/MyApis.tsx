import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useApiMarketI18n } from '../i18n';
import { 
  Activity, 
  Settings, 
  TestTube, 
  BarChart3, 
  Clock, 
  CheckCircle, 
  AlertCircle,
  ExternalLink,
  Play,
  Pause,
} from 'lucide-react';

// 我的API数据类型
interface MyApi {
  id: string;
  name: string;
  nameEn: string;
  category: string;
  status: 'active' | 'inactive' | 'expired' | 'suspended';
  subscriptionType: 'free' | 'premium' | 'enterprise';
  usage: {
    current: number;
    limit: number;
    resetDate: string;
  };
  lastUsed?: string;
  totalCalls: number;
  successRate: number;
  avgResponseTime: number;
  endpoints: string[];
  pricing: {
    plan: string;
    cost: number;
    currency: string;
    tokenCost: number;
  };
}

// 模拟数据
const MOCK_APIS: MyApi[] = [
  {
    id: 'openai-1',
    name: 'OpenAI API',
    nameEn: 'OpenAI API',
    category: 'AI服务',
    status: 'active',
    subscriptionType: 'premium',
    usage: {
      current: 1250,
      limit: 10000,
      resetDate: '2024-02-01'
    },
    lastUsed: '2024-01-15T10:30:00Z',
    totalCalls: 15420,
    successRate: 98.5,
    avgResponseTime: 1.2,
    endpoints: ['chat/completions', 'embeddings', 'images/generations'],
    pricing: {
      plan: 'Premium',
      cost: 50.00,
      currency: 'USD',
      tokenCost: 500
    }
  },
  {
    id: 'github-1',
    name: 'GitHub API',
    nameEn: 'GitHub API',
    category: '开发工具',
    status: 'active',
    subscriptionType: 'free',
    usage: {
      current: 4500,
      limit: 5000,
      resetDate: '2024-02-01'
    },
    lastUsed: '2024-01-14T15:45:00Z',
    totalCalls: 8920,
    successRate: 99.2,
    avgResponseTime: 0.8,
    endpoints: ['repos', 'issues', 'pull_requests', 'webhooks'],
    pricing: {
      plan: 'Free',
      cost: 0,
      currency: 'USD',
      tokenCost: 0
    }
  },
  {
    id: 'slack-1',
    name: 'Slack API',
    nameEn: 'Slack API',
    category: '通信服务',
    status: 'inactive',
    subscriptionType: 'premium',
    usage: {
      current: 0,
      limit: 1000,
      resetDate: '2024-02-01'
    },
    lastUsed: '2024-01-10T09:15:00Z',
    totalCalls: 2340,
    successRate: 97.8,
    avgResponseTime: 0.5,
    endpoints: ['chat.postMessage', 'conversations.list', 'users.list'],
    pricing: {
      plan: 'Premium',
      cost: 25.00,
      currency: 'USD',
      tokenCost: 250
    }
  }
];

type Props = { projectId: string };

const MyApis: React.FC<Props> = ({ projectId }) => {
  const { isZh } = useLanguage();
  const { t } = useApiMarketI18n();
  const [loading, setLoading] = React.useState(false);
  const [apis, setApis] = React.useState<MyApi[]>([]);
  const [selectedCategory, setSelectedCategory] = React.useState<string>('all');
  const [selectedStatus, setSelectedStatus] = React.useState<string>('all');

  React.useEffect(() => {
    if (!projectId) { 
      setApis([]); 
      return; 
    }
    setLoading(true);
    // 模拟API调用
    setTimeout(() => {
      setApis(MOCK_APIS);
      setLoading(false);
    }, 500);
  }, [projectId]);

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'active':
        return <CheckCircle className="w-4 h-4 text-green-500" />;
      case 'inactive':
        return <Pause className="w-4 h-4 text-gray-400" />;
      case 'expired':
        return <AlertCircle className="w-4 h-4 text-red-500" />;
      case 'suspended':
        return <AlertCircle className="w-4 h-4 text-orange-500" />;
      default:
        return <AlertCircle className="w-4 h-4 text-gray-400" />;
    }
  };

  const getStatusText = (status: string) => {
    const statusMap = {
      active: isZh ? '活跃' : 'Active',
      inactive: isZh ? '未激活' : 'Inactive',
      expired: isZh ? '已过期' : 'Expired',
      suspended: isZh ? '已暂停' : 'Suspended'
    };
    return statusMap[status as keyof typeof statusMap] || status;
  };

  const getSubscriptionBadge = (type: string) => {
    const typeMap = {
      free: { text: isZh ? '免费' : 'Free', color: 'bg-green-100 text-green-800' },
      premium: { text: isZh ? '高级' : 'Premium', color: 'bg-blue-100 text-blue-800' },
      enterprise: { text: isZh ? '企业' : 'Enterprise', color: 'bg-purple-100 text-purple-800' }
    };
    const config = typeMap[type as keyof typeof typeMap] || { text: type, color: 'bg-gray-100 text-gray-800' };
    return (
      <span className={`px-2 py-1 rounded-full text-xs font-medium ${config.color}`}>
        {config.text}
      </span>
    );
  };

  const filteredApis = apis.filter(api => {
    const matchesCategory = selectedCategory === 'all' || api.category === selectedCategory;
    const matchesStatus = selectedStatus === 'all' || api.status === selectedStatus;
    return matchesCategory && matchesStatus;
  });

  if (!projectId) {
    return (
      <div className="bg-white rounded-lg border border-gray-200 p-8 text-center">
        <div className="text-gray-500 text-sm">{t('select.project')}</div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* 统计概览 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <div className="bg-white rounded-lg border border-gray-200 p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-600">{isZh ? '总API数' : 'Total APIs'}</p>
              <p className="text-2xl font-bold text-gray-900">{apis.length}</p>
            </div>
            <Activity className="w-8 h-8 text-blue-500" />
          </div>
        </div>
        
        <div className="bg-white rounded-lg border border-gray-200 p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-600">{isZh ? '活跃API' : 'Active APIs'}</p>
              <p className="text-2xl font-bold text-green-600">
                {apis.filter(api => api.status === 'active').length}
              </p>
            </div>
            <CheckCircle className="w-8 h-8 text-green-500" />
          </div>
        </div>
        
        <div className="bg-white rounded-lg border border-gray-200 p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-600">{isZh ? '本月调用' : 'This Month'}</p>
              <p className="text-2xl font-bold text-purple-600">
                {apis.reduce((sum, api) => sum + api.totalCalls, 0).toLocaleString()}
              </p>
            </div>
            <BarChart3 className="w-8 h-8 text-purple-500" />
          </div>
        </div>
        
        <div className="bg-white rounded-lg border border-gray-200 p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-600">{isZh ? '月代币消耗' : 'Monthly Token Cost'}</p>
              <p className="text-2xl font-bold text-orange-600">
                {apis.reduce((sum, api) => sum + api.pricing.tokenCost, 0).toLocaleString()} {isZh ? '代币' : 'Tokens'}
              </p>
            </div>
            <Clock className="w-8 h-8 text-orange-500" />
          </div>
        </div>
      </div>

      {/* 筛选器 */}
      <div className="bg-white rounded-lg border border-gray-200 p-4">
        <div className="flex flex-wrap gap-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              {isZh ? '分类' : 'Category'}
            </label>
            <select
              value={selectedCategory}
              onChange={(e) => setSelectedCategory(e.target.value)}
              className="border border-gray-300 rounded-md px-3 py-2 text-sm"
            >
              <option value="all">{isZh ? '全部分类' : 'All Categories'}</option>
              <option value="AI服务">{isZh ? 'AI服务' : 'AI Services'}</option>
              <option value="开发工具">{isZh ? '开发工具' : 'Development Tools'}</option>
              <option value="通信服务">{isZh ? '通信服务' : 'Communication'}</option>
              <option value="存储服务">{isZh ? '存储服务' : 'Storage'}</option>
            </select>
          </div>
          
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              {isZh ? '状态' : 'Status'}
            </label>
            <select
              value={selectedStatus}
              onChange={(e) => setSelectedStatus(e.target.value)}
              className="border border-gray-300 rounded-md px-3 py-2 text-sm"
            >
              <option value="all">{isZh ? '全部状态' : 'All Status'}</option>
              <option value="active">{isZh ? '活跃' : 'Active'}</option>
              <option value="inactive">{isZh ? '未激活' : 'Inactive'}</option>
              <option value="expired">{isZh ? '已过期' : 'Expired'}</option>
              <option value="suspended">{isZh ? '已暂停' : 'Suspended'}</option>
            </select>
          </div>
        </div>
      </div>

      {/* API列表 */}
      <div className="bg-white rounded-lg border border-gray-200">
        {loading ? (
          <div className="p-8 text-center text-gray-500">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500 mx-auto mb-4"></div>
            {t('common.loading')}
          </div>
        ) : filteredApis.length === 0 ? (
          <div className="p-8 text-center text-gray-500">
            <Activity className="w-12 h-12 mx-auto mb-4 text-gray-300" />
            <p className="text-sm">{isZh ? '暂无API数据' : 'No APIs found'}</p>
          </div>
        ) : (
          <div className="max-h-[600px] overflow-y-auto hide-scrollbar">
            <div className="divide-y divide-gray-200">
              {filteredApis.map((api) => (
              <div key={api.id} className="p-6 hover:bg-gray-50 transition-colors">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="flex items-center gap-3 mb-2">
                      <h3 className="text-lg font-semibold text-gray-900">
                        {isZh ? api.name : api.nameEn}
                      </h3>
                      {getStatusIcon(api.status)}
                      <span className="text-sm text-gray-500">
                        {getStatusText(api.status)}
                      </span>
                      {getSubscriptionBadge(api.subscriptionType)}
                    </div>
                    
                    <p className="text-sm text-gray-600 mb-3">{api.category}</p>
                    
                    {/* 使用统计 */}
                    <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-4">
                      <div>
                        <p className="text-xs text-gray-500">{isZh ? '本月使用' : 'This Month'}</p>
                        <p className="text-sm font-medium">
                          {api.usage.current.toLocaleString()} / {api.usage.limit.toLocaleString()}
                        </p>
                        <div className="w-full bg-gray-200 rounded-full h-2 mt-1">
                          <div 
                            className="bg-blue-500 h-2 rounded-full" 
                            style={{ width: `${(api.usage.current / api.usage.limit) * 100}%` }}
                          ></div>
                        </div>
                      </div>
                      
                      <div>
                        <p className="text-xs text-gray-500">{isZh ? '总调用次数' : 'Total Calls'}</p>
                        <p className="text-sm font-medium">{api.totalCalls.toLocaleString()}</p>
                      </div>
                      
                      <div>
                        <p className="text-xs text-gray-500">{isZh ? '成功率' : 'Success Rate'}</p>
                        <p className="text-sm font-medium">{api.successRate}%</p>
                      </div>
                      
                      <div>
                        <p className="text-xs text-gray-500">{isZh ? '平均响应时间' : 'Avg Response'}</p>
                        <p className="text-sm font-medium">{api.avgResponseTime}s</p>
                      </div>
                    </div>
                    
                    {/* 端点信息 */}
                    <div className="mb-3">
                      <p className="text-xs text-gray-500 mb-1">{isZh ? '可用端点' : 'Available Endpoints'}</p>
                      <div className="flex flex-wrap gap-1">
                        {api.endpoints.map((endpoint, index) => (
                          <span 
                            key={index}
                            className="px-2 py-1 bg-gray-100 text-gray-700 text-xs rounded"
                          >
                            {endpoint}
                          </span>
                        ))}
                      </div>
                    </div>
                    
                    {/* 定价信息 */}
                    <div className="mb-3">
                      <p className="text-xs text-gray-500 mb-1">{isZh ? '定价信息' : 'Pricing Info'}</p>
                      <div className="flex items-center gap-4 text-sm">
                        <span className="text-gray-600">
                          {isZh ? '代币价格' : 'Token Price'}: <span className="font-medium text-blue-600">{api.pricing.tokenCost} {isZh ? '代币/月' : 'Tokens/Month'}</span>
                        </span>
                        {api.pricing.cost > 0 && (
                          <span className="text-gray-500">
                            (≈ ${api.pricing.cost}/月)
                          </span>
                        )}
                      </div>
                    </div>
                    
                    {/* 最后使用时间 */}
                    {api.lastUsed && (
                      <p className="text-xs text-gray-500">
                        {isZh ? '最后使用' : 'Last used'}: {new Date(api.lastUsed).toLocaleString()}
                      </p>
                    )}
                  </div>
                  
                  {/* 操作按钮 */}
                  <div className="flex flex-col gap-2 ml-4">
                    <button className="flex items-center gap-2 px-3 py-2 bg-blue-500 text-white text-sm rounded-md hover:bg-blue-600 transition-colors">
                      <TestTube className="w-4 h-4" />
                      {isZh ? '测试' : 'Test'}
                    </button>
                    <button className="flex items-center gap-2 px-3 py-2 bg-gray-100 text-gray-700 text-sm rounded-md hover:bg-gray-200 transition-colors">
                      <Settings className="w-4 h-4" />
                      {isZh ? '配置' : 'Configure'}
                    </button>
                    <button className="flex items-center gap-2 px-3 py-2 bg-gray-100 text-gray-700 text-sm rounded-md hover:bg-gray-200 transition-colors">
                      <ExternalLink className="w-4 h-4" />
                      {isZh ? '文档' : 'Docs'}
                    </button>
                    {api.status === 'inactive' && (
                      <button className="flex items-center gap-2 px-3 py-2 bg-green-500 text-white text-sm rounded-md hover:bg-green-600 transition-colors">
                        <Play className="w-4 h-4" />
                        {isZh ? '激活' : 'Activate'}
                      </button>
                    )}
                    {api.status === 'active' && (
                      <button className="flex items-center gap-2 px-3 py-2 bg-orange-500 text-white text-sm rounded-md hover:bg-orange-600 transition-colors">
                        <Pause className="w-4 h-4" />
                        {isZh ? '暂停' : 'Pause'}
                      </button>
                    )}
                  </div>
                </div>
              </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

export default MyApis;

import React from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useApiMarketI18n } from '../../api-market/i18n';
import { 
  Activity, 
  Settings, 
  TestTube, 
  Clock, 
  CheckCircle, 
  AlertCircle,
  ExternalLink,
  Play,
  Pause,
  RotateCcw,
  Wrench,
  Database,
  Globe,
  Code
} from 'lucide-react';

// 我的MCP数据类型
interface MyMcp {
  id: string;
  name: string;
  nameEn: string;
  category: string;
  status: 'active' | 'inactive' | 'error' | 'maintenance';
  subscriptionType: 'free' | 'premium' | 'enterprise';
  tools: {
    name: string;
    description: string;
    lastUsed?: string;
    usageCount: number;
  }[];
  usage: {
    current: number;
    limit: number;
    resetDate: string;
  };
  lastUsed?: string;
  totalCalls: number;
  successRate: number;
  avgResponseTime: number;
  serverInfo: {
    version: string;
    protocol: string;
    transport: string;
    endpoint?: string;
  };
  pricing: {
    plan: string;
    cost: number;
    currency: string;
    tokenCost: number;
  };
}

// 模拟数据
const MOCK_MCPS: MyMcp[] = [
  {
    id: 'obsidian-1',
    name: 'Obsidian MCP',
    nameEn: 'Obsidian MCP',
    category: '开发工具',
    status: 'active',
    subscriptionType: 'free',
    tools: [
      { name: 'file.read', description: '读取文件', usageCount: 45, lastUsed: '2024-01-15T10:30:00Z' },
      { name: 'file.write', description: '写入文件', usageCount: 23, lastUsed: '2024-01-14T15:45:00Z' },
      { name: 'search', description: '搜索内容', usageCount: 67, lastUsed: '2024-01-15T09:20:00Z' }
    ],
    usage: {
      current: 135,
      limit: 1000,
      resetDate: '2024-02-01'
    },
    lastUsed: '2024-01-15T10:30:00Z',
    totalCalls: 892,
    successRate: 99.1,
    avgResponseTime: 0.3,
    serverInfo: {
      version: '1.2.0',
      protocol: 'MCP',
      transport: 'stdio',
      endpoint: 'obsidian-mcp'
    },
    pricing: {
      plan: 'Free',
      cost: 0,
      currency: 'USD',
      tokenCost: 0
    }
  },
  {
    id: 'github-1',
    name: 'GitHub MCP',
    nameEn: 'GitHub MCP',
    category: '开发工具',
    status: 'active',
    subscriptionType: 'premium',
    tools: [
      { name: 'repo.clone', description: '克隆仓库', usageCount: 12, lastUsed: '2024-01-14T16:20:00Z' },
      { name: 'issue.create', description: '创建Issue', usageCount: 8, lastUsed: '2024-01-13T14:10:00Z' },
      { name: 'pr.create', description: '创建PR', usageCount: 5, lastUsed: '2024-01-12T11:30:00Z' }
    ],
    usage: {
      current: 25,
      limit: 500,
      resetDate: '2024-02-01'
    },
    lastUsed: '2024-01-14T16:20:00Z',
    totalCalls: 156,
    successRate: 98.7,
    avgResponseTime: 0.8,
    serverInfo: {
      version: '2.1.0',
      protocol: 'MCP',
      transport: 'http',
      endpoint: 'https://mcp.github.com'
    },
    pricing: {
      plan: 'Premium',
      cost: 29.99,
      currency: 'USD',
      tokenCost: 300
    }
  },
  {
    id: 'browser-1',
    name: 'Browser MCP',
    nameEn: 'Browser MCP',
    category: 'Web工具',
    status: 'error',
    subscriptionType: 'premium',
    tools: [
      { name: 'browser.open', description: '打开网页', usageCount: 0 },
      { name: 'browser.click', description: '点击元素', usageCount: 0 },
      { name: 'browser.screenshot', description: '截图', usageCount: 0 }
    ],
    usage: {
      current: 0,
      limit: 200,
      resetDate: '2024-02-01'
    },
    lastUsed: '2024-01-10T09:15:00Z',
    totalCalls: 34,
    successRate: 85.3,
    avgResponseTime: 2.1,
    serverInfo: {
      version: '1.0.5',
      protocol: 'MCP',
      transport: 'websocket',
      endpoint: 'wss://mcp.browser.com'
    },
    pricing: {
      plan: 'Premium',
      cost: 19.99,
      currency: 'USD',
      tokenCost: 200
    }
  }
];

type Props = { projectId: string };

const MyMcps: React.FC<Props> = ({ projectId }) => {
  const { isZh } = useLanguage();
  const { t } = useApiMarketI18n();
  const [loading, setLoading] = React.useState(false);
  const [mcps, setMcps] = React.useState<MyMcp[]>([]);
  const [selectedCategory, setSelectedCategory] = React.useState<string>('all');
  const [selectedStatus, setSelectedStatus] = React.useState<string>('all');

  React.useEffect(() => {
    if (!projectId) { 
      setMcps([]); 
      return; 
    }
    setLoading(true);
    // 模拟API调用
    setTimeout(() => {
      setMcps(MOCK_MCPS);
      setLoading(false);
    }, 500);
  }, [projectId]);

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'active':
        return <CheckCircle className="w-4 h-4 text-green-500" />;
      case 'inactive':
        return <Pause className="w-4 h-4 text-gray-400" />;
      case 'error':
        return <AlertCircle className="w-4 h-4 text-red-500" />;
      case 'maintenance':
        return <Wrench className="w-4 h-4 text-orange-500" />;
      default:
        return <AlertCircle className="w-4 h-4 text-gray-400" />;
    }
  };

  const getStatusText = (status: string) => {
    const statusMap = {
      active: isZh ? '活跃' : 'Active',
      inactive: isZh ? '未激活' : 'Inactive',
      error: isZh ? '错误' : 'Error',
      maintenance: isZh ? '维护中' : 'Maintenance'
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

  const getCategoryIcon = (category: string) => {
    switch (category) {
      case '开发工具':
        return <Code className="w-4 h-4 text-blue-500" />;
      case 'Web工具':
        return <Globe className="w-4 h-4 text-green-500" />;
      case '数据库':
        return <Database className="w-4 h-4 text-purple-500" />;
      default:
        return <Wrench className="w-4 h-4 text-gray-500" />;
    }
  };

  const filteredMcps = mcps.filter(mcp => {
    const matchesCategory = selectedCategory === 'all' || mcp.category === selectedCategory;
    const matchesStatus = selectedStatus === 'all' || mcp.status === selectedStatus;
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
              <p className="text-sm text-gray-600">{isZh ? '总MCP数' : 'Total MCPs'}</p>
              <p className="text-2xl font-bold text-gray-900">{mcps.length}</p>
            </div>
            <Wrench className="w-8 h-8 text-blue-500" />
          </div>
        </div>
        
        <div className="bg-white rounded-lg border border-gray-200 p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-600">{isZh ? '活跃MCP' : 'Active MCPs'}</p>
              <p className="text-2xl font-bold text-green-600">
                {mcps.filter(mcp => mcp.status === 'active').length}
              </p>
            </div>
            <CheckCircle className="w-8 h-8 text-green-500" />
          </div>
        </div>
        
        <div className="bg-white rounded-lg border border-gray-200 p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-600">{isZh ? '总工具数' : 'Total Tools'}</p>
              <p className="text-2xl font-bold text-purple-600">
                {mcps.reduce((sum, mcp) => sum + mcp.tools.length, 0)}
              </p>
            </div>
            <Activity className="w-8 h-8 text-purple-500" />
          </div>
        </div>
        
        <div className="bg-white rounded-lg border border-gray-200 p-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-600">{isZh ? '月代币消耗' : 'Monthly Token Cost'}</p>
              <p className="text-2xl font-bold text-orange-600">
                {mcps.reduce((sum, mcp) => sum + mcp.pricing.tokenCost, 0).toLocaleString()} {isZh ? '代币' : 'Tokens'}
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
              <option value="开发工具">{isZh ? '开发工具' : 'Development Tools'}</option>
              <option value="Web工具">{isZh ? 'Web工具' : 'Web Tools'}</option>
              <option value="数据库">{isZh ? '数据库' : 'Database'}</option>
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
              <option value="error">{isZh ? '错误' : 'Error'}</option>
              <option value="maintenance">{isZh ? '维护中' : 'Maintenance'}</option>
            </select>
          </div>
        </div>
      </div>

      {/* MCP列表 */}
      <div className="bg-white rounded-lg border border-gray-200">
        {loading ? (
          <div className="p-8 text-center text-gray-500">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500 mx-auto mb-4"></div>
            {t('common.loading')}
          </div>
        ) : filteredMcps.length === 0 ? (
          <div className="p-8 text-center text-gray-500">
            <Wrench className="w-12 h-12 mx-auto mb-4 text-gray-300" />
            <p className="text-sm">{isZh ? '暂无MCP数据' : 'No MCPs found'}</p>
          </div>
        ) : (
          <div className="max-h-[600px] overflow-y-auto hide-scrollbar">
            <div className="divide-y divide-gray-200">
              {filteredMcps.map((mcp) => (
              <div key={mcp.id} className="p-6 hover:bg-gray-50 transition-colors">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="flex items-center gap-3 mb-2">
                      {getCategoryIcon(mcp.category)}
                      <h3 className="text-lg font-semibold text-gray-900">
                        {isZh ? mcp.name : mcp.nameEn}
                      </h3>
                      {getStatusIcon(mcp.status)}
                      <span className="text-sm text-gray-500">
                        {getStatusText(mcp.status)}
                      </span>
                      {getSubscriptionBadge(mcp.subscriptionType)}
                    </div>
                    
                    <p className="text-sm text-gray-600 mb-3">{mcp.category}</p>
                    
                    {/* 使用统计 */}
                    <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-4">
                      <div>
                        <p className="text-xs text-gray-500">{isZh ? '本月使用' : 'This Month'}</p>
                        <p className="text-sm font-medium">
                          {mcp.usage.current.toLocaleString()} / {mcp.usage.limit.toLocaleString()}
                        </p>
                        <div className="w-full bg-gray-200 rounded-full h-2 mt-1">
                          <div 
                            className="bg-blue-500 h-2 rounded-full" 
                            style={{ width: `${(mcp.usage.current / mcp.usage.limit) * 100}%` }}
                          ></div>
                        </div>
                      </div>
                      
                      <div>
                        <p className="text-xs text-gray-500">{isZh ? '总调用次数' : 'Total Calls'}</p>
                        <p className="text-sm font-medium">{mcp.totalCalls.toLocaleString()}</p>
                      </div>
                      
                      <div>
                        <p className="text-xs text-gray-500">{isZh ? '成功率' : 'Success Rate'}</p>
                        <p className="text-sm font-medium">{mcp.successRate}%</p>
                      </div>
                      
                      <div>
                        <p className="text-xs text-gray-500">{isZh ? '平均响应时间' : 'Avg Response'}</p>
                        <p className="text-sm font-medium">{mcp.avgResponseTime}s</p>
                      </div>
                    </div>
                    
                    {/* 工具列表 */}
                    <div className="mb-3">
                      <p className="text-xs text-gray-500 mb-2">{isZh ? '可用工具' : 'Available Tools'}</p>
                      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-2">
                        {mcp.tools.map((tool, index) => (
                          <div key={index} className="flex items-center justify-between p-2 bg-gray-50 rounded text-xs">
                            <div>
                              <span className="font-medium text-gray-700">{tool.name}</span>
                              <p className="text-gray-500">{tool.description}</p>
                            </div>
                            <div className="text-right">
                              <p className="text-gray-500">{tool.usageCount} {isZh ? '次' : 'times'}</p>
                              {tool.lastUsed && (
                                <p className="text-gray-400">
                                  {new Date(tool.lastUsed).toLocaleDateString()}
                                </p>
                              )}
                            </div>
                          </div>
                        ))}
                      </div>
                    </div>
                    
                    {/* 服务器信息 */}
                    <div className="mb-3">
                      <p className="text-xs text-gray-500 mb-1">{isZh ? '服务器信息' : 'Server Info'}</p>
                      <div className="flex flex-wrap gap-4 text-xs text-gray-600">
                        <span>{isZh ? '版本' : 'Version'}: {mcp.serverInfo.version}</span>
                        <span>{isZh ? '协议' : 'Protocol'}: {mcp.serverInfo.protocol}</span>
                        <span>{isZh ? '传输' : 'Transport'}: {mcp.serverInfo.transport}</span>
                        {mcp.serverInfo.endpoint && (
                          <span>{isZh ? '端点' : 'Endpoint'}: {mcp.serverInfo.endpoint}</span>
                        )}
                      </div>
                    </div>
                    
                    {/* 定价信息 */}
                    <div className="mb-3">
                      <p className="text-xs text-gray-500 mb-1">{isZh ? '定价信息' : 'Pricing Info'}</p>
                      <div className="flex items-center gap-4 text-sm">
                        <span className="text-gray-600">
                          {isZh ? '代币价格' : 'Token Price'}: <span className="font-medium text-blue-600">{mcp.pricing.tokenCost} {isZh ? '代币/月' : 'Tokens/Month'}</span>
                        </span>
                        {mcp.pricing.cost > 0 && (
                          <span className="text-gray-500">
                            (≈ ${mcp.pricing.cost}/月)
                          </span>
                        )}
                      </div>
                    </div>
                    
                    {/* 最后使用时间 */}
                    {mcp.lastUsed && (
                      <p className="text-xs text-gray-500">
                        {isZh ? '最后使用' : 'Last used'}: {new Date(mcp.lastUsed).toLocaleString()}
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
                    {mcp.status === 'inactive' && (
                      <button className="flex items-center gap-2 px-3 py-2 bg-green-500 text-white text-sm rounded-md hover:bg-green-600 transition-colors">
                        <Play className="w-4 h-4" />
                        {isZh ? '激活' : 'Activate'}
                      </button>
                    )}
                    {mcp.status === 'error' && (
                      <button className="flex items-center gap-2 px-3 py-2 bg-orange-500 text-white text-sm rounded-md hover:bg-orange-600 transition-colors">
                        <RotateCcw className="w-4 h-4" />
                        {isZh ? '重试' : 'Retry'}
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

export default MyMcps;

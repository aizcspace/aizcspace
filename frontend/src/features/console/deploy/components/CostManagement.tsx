import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { 
  DollarSign, 
  TrendingUp, 
  TrendingDown, 
  Clock,
  Server,
  Activity,
  Download,
  Plus
} from 'lucide-react';
import { useLanguage } from '@/hooks/useLanguage';

// 成本数据接口
interface CostSummary {
  total: {
    daily: number;
    weekly: number;
    monthly: number;
    yearly: number;
  };
  tokenTotal: {
    daily: number;
    weekly: number;
    monthly: number;
    yearly: number;
  };
  breakdown: {
    compute: number;
    storage: number;
    network: number;
    loadBalancer: number;
    other: number;
  };
  tokenBreakdown: {
    compute: number;
    storage: number;
    network: number;
    loadBalancer: number;
    other: number;
  };
  trend: {
    daily: number;
    weekly: number;
    monthly: number;
  };
  forecast: {
    nextMonth: number;
    nextQuarter: number;
  };
  tokenBalance: number;
  tokenUsage: number;
}

interface ClusterCost {
  clusterId: string;
  name: string;
  costs: {
    hourly: number;
    daily: number;
    monthly: number;
  };
  breakdown: {
    compute: number;
    storage: number;
    network: number;
    loadBalancer: number;
    other: number;
  };
  trend: 'up' | 'down' | 'stable';
  efficiency: number;
}

interface ApplicationCost {
  applicationId: string;
  name: string;
  clusterId: string;
  costs: {
    daily: number;
    monthly: number;
  };
  resources: {
    cpu: number;
    memory: number;
    storage: number;
  };
  efficiency: number;
}

interface Budget {
  id: string;
  name: string;
  amount: number;
  period: 'daily' | 'weekly' | 'monthly';
  alertThreshold: number;
  currentSpend: number;
  status: 'within_budget' | 'approaching_limit' | 'exceeded';
  createdAt: Date;
  expiresAt: Date;
}

interface CostRecommendation {
  id: string;
  type: 'rightsizing' | 'reserved_instances' | 'spot_instances' | 'auto_scaling' | 'storage_optimization';
  title: string;
  description: string;
  potentialSavings: number;
  implementation: string;
  priority: 'low' | 'medium' | 'high';
  effort: 'low' | 'medium' | 'high';
  impact: 'low' | 'medium' | 'high';
}

const CostManagement: React.FC = () => {
  const { isZh } = useLanguage();
  const [costSummary, setCostSummary] = useState<CostSummary | null>(null);
  const [clusterCosts, setClusterCosts] = useState<ClusterCost[]>([]);
  const [, setApplicationCosts] = useState<ApplicationCost[]>([]);
  const [budgets, setBudgets] = useState<Budget[]>([]);
  const [recommendations, setRecommendations] = useState<CostRecommendation[]>([]);
  const [timeRange, setTimeRange] = useState<string>('monthly');
  const [selectedCluster, setSelectedCluster] = useState<string>('all');

  // 模拟数据
  useEffect(() => {
    setCostSummary({
      total: {
        daily: 45.2,
        weekly: 316.4,
        monthly: 1356.0,
        yearly: 16272.0
      },
      tokenTotal: {
        daily: 1808,
        weekly: 12656,
        monthly: 54240,
        yearly: 650880
      },
      breakdown: {
        compute: 1080.0,
        storage: 180.0,
        network: 60.0,
        loadBalancer: 30.0,
        other: 6.0
      },
      tokenBreakdown: {
        compute: 43200,
        storage: 7200,
        network: 2400,
        loadBalancer: 1200,
        other: 240
      },
      trend: {
        daily: 5.2,
        weekly: 12.4,
        monthly: 8.0
      },
      forecast: {
        nextMonth: 1420.0,
        nextQuarter: 4200.0
      },
      tokenBalance: 50000,
      tokenUsage: 54240
    });

    setClusterCosts([
      {
        clusterId: '1',
        name: 'production-cluster',
        costs: { hourly: 2.5, daily: 60.0, monthly: 1800.0 },
        breakdown: { compute: 1440.0, storage: 240.0, network: 80.0, loadBalancer: 40.0, other: 0.0 },
        trend: 'up',
        efficiency: 85
      },
      {
        clusterId: '2',
        name: 'staging-cluster',
        costs: { hourly: 1.2, daily: 28.8, monthly: 864.0 },
        breakdown: { compute: 720.0, storage: 120.0, network: 20.0, loadBalancer: 4.0, other: 0.0 },
        trend: 'stable',
        efficiency: 92
      },
      {
        clusterId: '3',
        name: 'dev-cluster',
        costs: { hourly: 0.0, daily: 0.0, monthly: 0.0 },
        breakdown: { compute: 0.0, storage: 0.0, network: 0.0, loadBalancer: 0.0, other: 0.0 },
        trend: 'down',
        efficiency: 0
      }
    ]);

    setApplicationCosts([
      {
        applicationId: '1',
        name: 'ai-chat-app',
        clusterId: '1',
        costs: { daily: 15.0, monthly: 450.0 },
        resources: { cpu: 3, memory: 6, storage: 20 },
        efficiency: 78
      },
      {
        applicationId: '2',
        name: 'ml-model-api',
        clusterId: '1',
        costs: { daily: 25.0, monthly: 750.0 },
        resources: { cpu: 4, memory: 16, storage: 50 },
        efficiency: 82
      },
      {
        applicationId: '3',
        name: 'data-processor',
        clusterId: '2',
        costs: { daily: 8.0, monthly: 240.0 },
        resources: { cpu: 2, memory: 8, storage: 30 },
        efficiency: 88
      }
    ]);

    setBudgets([
      {
        id: '1',
        name: 'Monthly Production Budget',
        amount: 2000.0,
        period: 'monthly',
        alertThreshold: 80,
        currentSpend: 1800.0,
        status: 'within_budget',
        createdAt: new Date('2024-01-01'),
        expiresAt: new Date('2024-12-31')
      },
      {
        id: '2',
        name: 'Daily Development Budget',
        amount: 50.0,
        period: 'daily',
        alertThreshold: 90,
        currentSpend: 45.0,
        status: 'approaching_limit',
        createdAt: new Date('2024-01-01'),
        expiresAt: new Date('2024-12-31')
      }
    ]);

    setRecommendations([
      {
        id: '1',
        type: 'rightsizing',
        title: 'Right-size worker-1 resources',
        description: 'worker-1 is using only 60% of allocated CPU and memory resources',
        potentialSavings: 120.0,
        implementation: 'Reduce CPU requests from 8 to 5 cores and memory from 16Gi to 10Gi',
        priority: 'high',
        effort: 'low',
        impact: 'medium'
      },
      {
        id: '2',
        type: 'spot_instances',
        title: 'Use spot instances for batch workloads',
        description: 'Batch processing jobs can use spot instances for 60-70% cost savings',
        potentialSavings: 300.0,
        implementation: 'Configure data-processor to use spot instances during off-peak hours',
        priority: 'medium',
        effort: 'medium',
        impact: 'high'
      },
      {
        id: '3',
        type: 'auto_scaling',
        title: 'Enable auto-scaling for ai-chat-app',
        description: 'ai-chat-app has predictable traffic patterns suitable for auto-scaling',
        potentialSavings: 80.0,
        implementation: 'Configure HPA to scale between 2-8 replicas based on CPU usage',
        priority: 'medium',
        effort: 'low',
        impact: 'medium'
      }
    ]);
  }, []);

  const TEXT = {
    title: { zh: '成本管理', en: 'Cost Management' },
    subtitle: { zh: '跟踪和管理部署成本', en: 'Track and manage deployment costs' },
    timeRange: { zh: '时间范围', en: 'Time Range' },
    daily: { zh: '日', en: 'Daily' },
    weekly: { zh: '周', en: 'Weekly' },
    monthly: { zh: '月', en: 'Monthly' },
    yearly: { zh: '年', en: 'Yearly' },
    selectCluster: { zh: '选择集群', en: 'Select Cluster' },
    allClusters: { zh: '所有集群', en: 'All Clusters' },
    refresh: { zh: '刷新', en: 'Refresh' },
    export: { zh: '导出', en: 'Export' },
    costOverview: { zh: '成本概览', en: 'Cost Overview' },
    totalCost: { zh: '总成本', en: 'Total Cost' },
    trend: { zh: '趋势', en: 'Trend' },
    breakdown: { zh: '成本分解', en: 'Cost Breakdown' },
    forecast: { zh: '成本预测', en: 'Cost Forecast' },
    clusterCosts: { zh: '集群成本', en: 'Cluster Costs' },
    applicationCosts: { zh: '应用成本', en: 'Application Costs' },
    budgets: { zh: '预算管理', en: 'Budget Management' },
    recommendations: { zh: '优化建议', en: 'Optimization Recommendations' },
    createBudget: { zh: '创建预算', en: 'Create Budget' },
    withinBudget: { zh: '预算内', en: 'Within Budget' },
    approachingLimit: { zh: '接近限制', en: 'Approaching Limit' },
    exceeded: { zh: '超出预算', en: 'Exceeded' },
    efficiency: { zh: '效率', en: 'Efficiency' },
    up: { zh: '上升', en: 'Up' },
    down: { zh: '下降', en: 'Down' },
    stable: { zh: '稳定', en: 'Stable' },
    compute: { zh: '计算', en: 'Compute' },
    storage: { zh: '存储', en: 'Storage' },
    network: { zh: '网络', en: 'Network' },
    loadBalancer: { zh: '负载均衡', en: 'Load Balancer' },
    other: { zh: '其他', en: 'Other' },
    nextMonth: { zh: '下月预测', en: 'Next Month' },
    nextQuarter: { zh: '下季度预测', en: 'Next Quarter' },
    high: { zh: '高', en: 'High' },
    medium: { zh: '中', en: 'Medium' },
    low: { zh: '低', en: 'Low' },
    rightsizing: { zh: '资源调整', en: 'Right-sizing' },
    reservedInstances: { zh: '预留实例', en: 'Reserved Instances' },
    spotInstances: { zh: '竞价实例', en: 'Spot Instances' },
    autoScaling: { zh: '自动扩缩容', en: 'Auto Scaling' },
    storageOptimization: { zh: '存储优化', en: 'Storage Optimization' },
    potentialSavings: { zh: '潜在节省', en: 'Potential Savings' },
    implementation: { zh: '实施建议', en: 'Implementation' },
    priority: { zh: '优先级', en: 'Priority' },
    effort: { zh: '实施难度', en: 'Effort' },
    impact: { zh: '影响程度', en: 'Impact' },
    apply: { zh: '应用建议', en: 'Apply Recommendation' },
    dismiss: { zh: '忽略', en: 'Dismiss' },
    usage: { zh: '使用率', en: 'Usage' }
  };

  const getTrendIcon = (trend: string) => {
    switch (trend) {
      case 'up': return <TrendingUp className="h-4 w-4 text-red-600" />;
      case 'down': return <TrendingDown className="h-4 w-4 text-green-600" />;
      case 'stable': return <Clock className="h-4 w-4 text-gray-600" />;
      default: return <Clock className="h-4 w-4 text-gray-600" />;
    }
  };

  const getTrendColor = (trend: string) => {
    switch (trend) {
      case 'up': return 'text-red-600';
      case 'down': return 'text-green-600';
      case 'stable': return 'text-gray-600';
      default: return 'text-gray-600';
    }
  };

  const getBudgetStatusVariant = (status: string) => {
    switch (status) {
      case 'within_budget': return 'default';
      case 'approaching_limit': return 'secondary';
      case 'exceeded': return 'destructive';
      default: return 'secondary';
    }
  };

  const getPriorityVariant = (priority: string) => {
    switch (priority) {
      case 'high': return 'destructive';
      case 'medium': return 'default';
      case 'low': return 'secondary';
      default: return 'secondary';
    }
  };

  const getTypeLabel = (type: string) => {
    switch (type) {
      case 'rightsizing': return TEXT.rightsizing[isZh ? 'zh' : 'en'];
      case 'reserved_instances': return TEXT.reservedInstances[isZh ? 'zh' : 'en'];
      case 'spot_instances': return TEXT.spotInstances[isZh ? 'zh' : 'en'];
      case 'auto_scaling': return TEXT.autoScaling[isZh ? 'zh' : 'en'];
      case 'storage_optimization': return TEXT.storageOptimization[isZh ? 'zh' : 'en'];
      default: return type;
    }
  };

  const getStatusLabel = (status: string) => {
    switch (status) {
      case 'within_budget': return TEXT.withinBudget[isZh ? 'zh' : 'en'];
      case 'approaching_limit': return TEXT.approachingLimit[isZh ? 'zh' : 'en'];
      case 'exceeded': return TEXT.exceeded[isZh ? 'zh' : 'en'];
      default: return status;
    }
  };

  const filteredClusterCosts = selectedCluster === 'all' 
    ? clusterCosts 
    : clusterCosts.filter(cost => cost.clusterId === selectedCluster);

  return (
    <div className="space-y-3">
      {/* 控制面板 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <CardTitle className="text-base font-semibold">{TEXT.title[isZh ? 'zh' : 'en']}</CardTitle>
              <CardDescription className="text-xs text-gray-600">{TEXT.subtitle[isZh ? 'zh' : 'en']}</CardDescription>
            </div>
            <div className="flex items-center space-x-4">
              <Select value={timeRange} onValueChange={setTimeRange}>
                <SelectTrigger className="w-32">
                  <SelectValue placeholder={TEXT.timeRange[isZh ? 'zh' : 'en']} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="daily">{TEXT.daily[isZh ? 'zh' : 'en']}</SelectItem>
                  <SelectItem value="weekly">{TEXT.weekly[isZh ? 'zh' : 'en']}</SelectItem>
                  <SelectItem value="monthly">{TEXT.monthly[isZh ? 'zh' : 'en']}</SelectItem>
                  <SelectItem value="yearly">{TEXT.yearly[isZh ? 'zh' : 'en']}</SelectItem>
                </SelectContent>
              </Select>
              
              <Select value={selectedCluster} onValueChange={setSelectedCluster}>
                <SelectTrigger className="w-40">
                  <SelectValue placeholder={TEXT.selectCluster[isZh ? 'zh' : 'en']} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{TEXT.allClusters[isZh ? 'zh' : 'en']}</SelectItem>
                  <SelectItem value="1">production-cluster</SelectItem>
                  <SelectItem value="2">staging-cluster</SelectItem>
                </SelectContent>
              </Select>
              
              <Button variant="outline" size="sm">
                <Download className="h-4 w-4 mr-2" />
                {TEXT.export[isZh ? 'zh' : 'en']}
              </Button>
            </div>
          </div>
        </CardHeader>
      </Card>

      {/* 成本概览 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">
              {TEXT.totalCost[isZh ? 'zh' : 'en']} ({timeRange})
            </CardTitle>
            <DollarSign className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">
              ${costSummary?.total[timeRange as keyof typeof costSummary.total] || 0}
            </div>
            <div className="flex items-center text-xs text-muted-foreground">
              {getTrendIcon(costSummary?.trend[timeRange as keyof typeof costSummary.trend] || 0 > 0 ? 'up' : 'down')}
              <span className="ml-1">
                {Math.abs(costSummary?.trend[timeRange as keyof typeof costSummary.trend] || 0)}%
              </span>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">
              {TEXT.breakdown[isZh ? 'zh' : 'en']} - {TEXT.compute[isZh ? 'zh' : 'en']}
            </CardTitle>
            <Server className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">${costSummary?.breakdown.compute || 0}</div>
            <p className="text-xs text-muted-foreground">
              {Math.round((costSummary?.breakdown.compute || 0) / (costSummary?.total.monthly || 1) * 100)}% {TEXT.totalCost[isZh ? 'zh' : 'en']}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">
              {TEXT.breakdown[isZh ? 'zh' : 'en']} - {TEXT.storage[isZh ? 'zh' : 'en']}
            </CardTitle>
            <Activity className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">${costSummary?.breakdown.storage || 0}</div>
            <p className="text-xs text-muted-foreground">
              {Math.round((costSummary?.breakdown.storage || 0) / (costSummary?.total.monthly || 1) * 100)}% {TEXT.totalCost[isZh ? 'zh' : 'en']}
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">
              {isZh ? '代币余额' : 'Token Balance'}
            </CardTitle>
            <DollarSign className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-blue-600">
              {costSummary?.tokenBalance || 0} {isZh ? '代币' : 'tokens'}
            </div>
            <p className="text-xs text-muted-foreground">
              {isZh ? '已使用' : 'Used'}: {costSummary?.tokenUsage || 0} {isZh ? '代币' : 'tokens'}
            </p>
          </CardContent>
        </Card>
      </div>

      {/* 成本分解图表 */}
      <Card>
        <CardHeader>
          <CardTitle>{TEXT.breakdown[isZh ? 'zh' : 'en']}</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            {Object.entries(costSummary?.breakdown || {}).map(([key, value]) => (
              <div key={key} className="flex items-center justify-between">
                <div className="flex items-center space-x-2">
                  <div className="w-3 h-3 rounded-full bg-blue-500" />
                  <span className="text-sm font-medium">
                    {key === 'compute' ? TEXT.compute[isZh ? 'zh' : 'en'] :
                     key === 'storage' ? TEXT.storage[isZh ? 'zh' : 'en'] :
                     key === 'network' ? TEXT.network[isZh ? 'zh' : 'en'] :
                     key === 'loadBalancer' ? TEXT.loadBalancer[isZh ? 'zh' : 'en'] :
                     TEXT.other[isZh ? 'zh' : 'en']}
                  </span>
                </div>
                <div className="flex items-center space-x-4">
                  <div className="w-32 bg-gray-200 rounded-full h-2">
                    <div 
                      className="bg-blue-500 h-2 rounded-full" 
                      style={{ width: `${(value / (costSummary?.total.monthly || 1)) * 100}%` }}
                    />
                  </div>
                  <span className="text-sm font-semibold w-16 text-right">${value}</span>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      {/* 集群成本 */}
      <Card>
        <CardHeader>
          <CardTitle>{TEXT.clusterCosts[isZh ? 'zh' : 'en']}</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="max-h-[500px] overflow-y-auto hide-scrollbar space-y-4">
            {filteredClusterCosts.map(cluster => (
              <div key={cluster.clusterId} className="flex items-center justify-between p-4 border rounded-lg">
                <div className="flex items-center space-x-4">
                  <div>
                    <h4 className="font-semibold">{cluster.name}</h4>
                    <p className="text-sm text-gray-600">
                      {TEXT.efficiency[isZh ? 'zh' : 'en']}: {cluster.efficiency}%
                    </p>
                  </div>
                </div>
                
                <div className="flex items-center space-x-6">
                  <div className="text-center">
                    <div className="text-lg font-semibold">${cluster.costs.monthly}</div>
                    <div className="text-sm text-gray-600">{TEXT.monthly[isZh ? 'zh' : 'en']}</div>
                  </div>
                  <div className="flex items-center space-x-2">
                    {getTrendIcon(cluster.trend)}
                    <span className={`text-sm ${getTrendColor(cluster.trend)}`}>
                      {cluster.trend === 'up' ? TEXT.up[isZh ? 'zh' : 'en'] :
                       cluster.trend === 'down' ? TEXT.down[isZh ? 'zh' : 'en'] :
                       TEXT.stable[isZh ? 'zh' : 'en']}
                    </span>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      {/* 预算管理 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>{TEXT.budgets[isZh ? 'zh' : 'en']}</CardTitle>
            <Button size="sm">
              <Plus className="h-4 w-4 mr-2" />
              {TEXT.createBudget[isZh ? 'zh' : 'en']}
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <div className="max-h-[500px] overflow-y-auto hide-scrollbar space-y-4">
            {budgets.map(budget => (
              <div key={budget.id} className="flex items-center justify-between p-4 border rounded-lg">
                <div className="flex items-center space-x-4">
                  <div>
                    <h4 className="font-semibold">{budget.name}</h4>
                    <p className="text-sm text-gray-600">
                      ${budget.currentSpend} / ${budget.amount} ({budget.period})
                    </p>
                  </div>
                </div>
                
                <div className="flex items-center space-x-4">
                  <div className="text-center">
                    <div className="text-lg font-semibold">
                      {Math.round((budget.currentSpend / budget.amount) * 100)}%
                    </div>
                    <div className="text-sm text-gray-600">{TEXT.usage[isZh ? 'zh' : 'en']}</div>
                  </div>
                  <Badge variant={getBudgetStatusVariant(budget.status)}>
                    {getStatusLabel(budget.status)}
                  </Badge>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      {/* 优化建议 */}
      <Card>
        <CardHeader>
          <CardTitle>{TEXT.recommendations[isZh ? 'zh' : 'en']}</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="max-h-[500px] overflow-y-auto hide-scrollbar space-y-4">
            {recommendations.map(rec => (
              <div key={rec.id} className="p-4 border rounded-lg">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="flex items-center space-x-2 mb-2">
                      <h4 className="font-semibold">{rec.title}</h4>
                      <Badge variant={getPriorityVariant(rec.priority)}>
                        {rec.priority === 'high' ? TEXT.high[isZh ? 'zh' : 'en'] :
                         rec.priority === 'medium' ? TEXT.medium[isZh ? 'zh' : 'en'] :
                         TEXT.low[isZh ? 'zh' : 'en']}
                      </Badge>
                      <Badge variant="outline">
                        {getTypeLabel(rec.type)}
                      </Badge>
                    </div>
                    <p className="text-sm text-gray-600 mb-3">{rec.description}</p>
                    <p className="text-sm text-gray-500 mb-3">{rec.implementation}</p>
                    <div className="flex items-center space-x-4 text-sm">
                      <span>
                        {TEXT.potentialSavings[isZh ? 'zh' : 'en']}: 
                        <span className="font-semibold text-green-600 ml-1">${rec.potentialSavings}</span>
                      </span>
                      <span>
                        {TEXT.effort[isZh ? 'zh' : 'en']}: {rec.effort}
                      </span>
                      <span>
                        {TEXT.impact[isZh ? 'zh' : 'en']}: {rec.impact}
                      </span>
                    </div>
                  </div>
                  
                  <div className="flex items-center space-x-2 ml-4">
                    <Button size="sm" variant="outline">
                      {TEXT.apply[isZh ? 'zh' : 'en']}
                    </Button>
                    <Button size="sm" variant="outline">
                      {TEXT.dismiss[isZh ? 'zh' : 'en']}
                    </Button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
};

export default CostManagement;

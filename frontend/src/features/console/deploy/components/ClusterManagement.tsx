import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { 
  Plus, 
  Server, 
  Eye, 
  Settings, 
  Trash2, 
  Play, 
  Square,
  AlertCircle,
  CheckCircle,
  Clock,
  Cpu,
  DollarSign
} from 'lucide-react';
import { useLanguage } from '@/hooks/useLanguage';

// 集群数据接口
interface Cluster {
  id: string;
  name: string;
  status: 'creating' | 'running' | 'stopped' | 'error' | 'updating';
  type: 'development' | 'staging' | 'production' | 'testing' | 'backup' | 'demo';
  version: string;
  nodes: ClusterNode[];
  createdAt: Date;
  lastDeployed: Date;
  cost: ClusterCost;
  health: ClusterHealth;
}

interface ClusterNode {
  id: string;
  name: string;
  role: 'master' | 'worker';
  status: 'ready' | 'not_ready' | 'unknown';
  resources: NodeResources;
  labels: Record<string, string>;
}

interface NodeResources {
  cpu: string;
  memory: string;
  storage: string;
}

interface ClusterCost {
  hourly: number;
  daily: number;
  monthly: number;
  tokenCost: number; // 代币成本
  tokenBalance: number; // 当前代币余额
}

interface ClusterHealth {
  score: number;
  issues: string[];
}

interface ClusterTemplate {
  id: string;
  name: string;
  description: string;
  category: 'basic' | 'ai' | 'high_performance' | 'cost_optimized';
  configuration: ClusterConfig;
  estimatedCost: number;
  tokenCost: number; // 代币成本
  recommended: boolean;
}

interface ClusterConfig {
  masterNodes: number;
  workerNodes: number;
  nodeSpec: NodeSpec;
  storage: StorageConfig;
  networking: NetworkConfig;
  addons: string[];
}

interface NodeSpec {
  cpu: number;
  memory: number;
  storage: number;
}

interface StorageConfig {
  type: 'ssd' | 'hdd';
  size: number;
}

interface NetworkConfig {
  cni: string;
  serviceCIDR: string;
  podCIDR: string;
}

const ClusterManagement: React.FC = () => {
  const { isZh } = useLanguage();
  const [clusters, setClusters] = useState<Cluster[]>([]);
  const [templates, setTemplates] = useState<ClusterTemplate[]>([]);
  const [, setShowCreateCluster] = useState(false);
  const [searchTerm, setSearchTerm] = useState('');
  const [filterStatus, setFilterStatus] = useState<string>('all');

  // 模拟数据
  useEffect(() => {
    setClusters([
      {
        id: '1',
        name: 'production-cluster',
        status: 'running',
        type: 'production',
        version: 'v1.28.0',
        nodes: [
          { id: '1', name: 'master-1', role: 'master', status: 'ready', resources: { cpu: '4', memory: '8Gi', storage: '100Gi' }, labels: {} },
          { id: '2', name: 'worker-1', role: 'worker', status: 'ready', resources: { cpu: '8', memory: '16Gi', storage: '200Gi' }, labels: {} },
          { id: '3', name: 'worker-2', role: 'worker', status: 'ready', resources: { cpu: '8', memory: '16Gi', storage: '200Gi' }, labels: {} }
        ],
        createdAt: new Date('2024-01-15'),
        lastDeployed: new Date('2024-01-20'),
        cost: { hourly: 2.5, daily: 60, monthly: 1800, tokenCost: 1200, tokenBalance: 5000 },
        health: { score: 95, issues: [] }
      },
      {
        id: '2',
        name: 'staging-cluster',
        status: 'running',
        type: 'staging',
        version: 'v1.28.0',
        nodes: [
          { id: '4', name: 'master-1', role: 'master', status: 'ready', resources: { cpu: '2', memory: '4Gi', storage: '50Gi' }, labels: {} },
          { id: '5', name: 'worker-1', role: 'worker', status: 'ready', resources: { cpu: '4', memory: '8Gi', storage: '100Gi' }, labels: {} }
        ],
        createdAt: new Date('2024-01-10'),
        lastDeployed: new Date('2024-01-18'),
        cost: { hourly: 1.2, daily: 28.8, monthly: 864, tokenCost: 576, tokenBalance: 5000 },
        health: { score: 88, issues: ['High memory usage on worker-1'] }
      },
      {
        id: '3',
        name: 'dev-cluster',
        status: 'stopped',
        type: 'development',
        version: 'v1.27.0',
        nodes: [
          { id: '6', name: 'master-1', role: 'master', status: 'not_ready', resources: { cpu: '2', memory: '4Gi', storage: '50Gi' }, labels: {} }
        ],
        createdAt: new Date('2024-01-05'),
        lastDeployed: new Date('2024-01-12'),
        cost: { hourly: 0.5, daily: 12, monthly: 360, tokenCost: 240, tokenBalance: 5000 },
        health: { score: 0, issues: ['Cluster stopped'] }
      },
      {
        id: '4',
        name: 'test-cluster-1',
        status: 'running',
        type: 'testing',
        version: 'v1.28.0',
        nodes: [
          { id: '8', name: 'master-1', role: 'master', status: 'ready', resources: { cpu: '2', memory: '4Gi', storage: '50Gi' }, labels: {} },
          { id: '9', name: 'worker-1', role: 'worker', status: 'ready', resources: { cpu: '4', memory: '8Gi', storage: '100Gi' }, labels: {} }
        ],
        createdAt: new Date('2024-01-08'),
        lastDeployed: new Date('2024-01-19'),
        cost: { hourly: 1.0, daily: 24, monthly: 720, tokenCost: 480, tokenBalance: 5000 },
        health: { score: 92, issues: [] }
      },
      {
        id: '5',
        name: 'test-cluster-2',
        status: 'running',
        type: 'testing',
        version: 'v1.28.0',
        nodes: [
          { id: '10', name: 'master-1', role: 'master', status: 'ready', resources: { cpu: '2', memory: '4Gi', storage: '50Gi' }, labels: {} },
          { id: '11', name: 'worker-1', role: 'worker', status: 'ready', resources: { cpu: '4', memory: '8Gi', storage: '100Gi' }, labels: {} }
        ],
        createdAt: new Date('2024-01-12'),
        lastDeployed: new Date('2024-01-21'),
        cost: { hourly: 1.0, daily: 24, monthly: 720, tokenCost: 480, tokenBalance: 5000 },
        health: { score: 90, issues: [] }
      },
      {
        id: '6',
        name: 'backup-cluster',
        status: 'running',
        type: 'backup',
        version: 'v1.27.0',
        nodes: [
          { id: '12', name: 'master-1', role: 'master', status: 'ready', resources: { cpu: '2', memory: '4Gi', storage: '50Gi' }, labels: {} },
          { id: '13', name: 'worker-1', role: 'worker', status: 'ready', resources: { cpu: '4', memory: '8Gi', storage: '100Gi' }, labels: {} }
        ],
        createdAt: new Date('2024-01-14'),
        lastDeployed: new Date('2024-01-22'),
        cost: { hourly: 0.9, daily: 21.6, monthly: 648, tokenCost: 432, tokenBalance: 5000 },
        health: { score: 85, issues: ['Low disk space on worker-1'] }
      },
      {
        id: '7',
        name: 'demo-cluster',
        status: 'stopped',
        type: 'demo',
        version: 'v1.26.0',
        nodes: [
          { id: '14', name: 'master-1', role: 'master', status: 'not_ready', resources: { cpu: '1', memory: '2Gi', storage: '25Gi' }, labels: {} }
        ],
        createdAt: new Date('2024-01-16'),
        lastDeployed: new Date('2024-01-17'),
        cost: { hourly: 0.3, daily: 7.2, monthly: 216, tokenCost: 144, tokenBalance: 5000 },
        health: { score: 0, issues: ['Cluster stopped'] }
      }
    ]);

    setTemplates([
      {
        id: '1',
        name: 'Basic Cluster',
        description: '适合开发和测试的基础集群配置',
        category: 'basic',
        configuration: {
          masterNodes: 1,
          workerNodes: 2,
          nodeSpec: { cpu: 2, memory: 4, storage: 50 },
          storage: { type: 'ssd', size: 50 },
          networking: { cni: 'flannel', serviceCIDR: '10.96.0.0/12', podCIDR: '10.244.0.0/16' },
          addons: ['dashboard', 'metrics-server']
        },
        estimatedCost: 0.8,
        tokenCost: 320, // 代币成本
        recommended: true
      },
      {
        id: '2',
        name: 'AI Workload Cluster',
        description: '专为AI工作负载优化的集群配置',
        category: 'ai',
        configuration: {
          masterNodes: 3,
          workerNodes: 5,
          nodeSpec: { cpu: 8, memory: 32, storage: 200 },
          storage: { type: 'ssd', size: 200 },
          networking: { cni: 'calico', serviceCIDR: '10.96.0.0/12', podCIDR: '10.244.0.0/16' },
          addons: ['dashboard', 'metrics-server', 'gpu-operator', 'istio']
        },
        estimatedCost: 4.5,
        tokenCost: 1800, // 代币成本
        recommended: false
      },
      {
        id: '3',
        name: 'High Performance Cluster',
        description: '高性能生产环境集群配置',
        category: 'high_performance',
        configuration: {
          masterNodes: 3,
          workerNodes: 10,
          nodeSpec: { cpu: 16, memory: 64, storage: 500 },
          storage: { type: 'ssd', size: 500 },
          networking: { cni: 'calico', serviceCIDR: '10.96.0.0/12', podCIDR: '10.244.0.0/16' },
          addons: ['dashboard', 'metrics-server', 'prometheus', 'grafana', 'istio']
        },
        estimatedCost: 12.0,
        tokenCost: 4800, // 代币成本
        recommended: false
      }
    ]);
  }, []);

  const TEXT = {
    title: { zh: 'Kubernetes集群', en: 'Kubernetes Clusters' },
    createCluster: { zh: '创建集群', en: 'Create Cluster' },
    search: { zh: '搜索集群...', en: 'Search clusters...' },
    filterStatus: { zh: '状态筛选', en: 'Filter by Status' },
    all: { zh: '全部', en: 'All' },
    running: { zh: '运行中', en: 'Running' },
    stopped: { zh: '已停止', en: 'Stopped' },
    error: { zh: '错误', en: 'Error' },
    templates: { zh: '集群模板', en: 'Cluster Templates' },
    templateDescription: { zh: '选择预定义的集群配置模板', en: 'Select predefined cluster configuration templates' },
    recommended: { zh: '推荐', en: 'Recommended' },
    basic: { zh: '基础', en: 'Basic' },
    ai: { zh: 'AI工作负载', en: 'AI Workload' },
    highPerformance: { zh: '高性能', en: 'High Performance' },
    costOptimized: { zh: '成本优化', en: 'Cost Optimized' },
    estimatedCost: { zh: '预估成本', en: 'Estimated Cost' },
    perHour: { zh: '/小时', en: '/hour' },
    select: { zh: '选择', en: 'Select' },
    view: { zh: '查看', en: 'View' },
    manage: { zh: '管理', en: 'Manage' },
    delete: { zh: '删除', en: 'Delete' },
    start: { zh: '启动', en: 'Start' },
    stop: { zh: '停止', en: 'Stop' },
    type: { zh: '类型', en: 'Type' },
    nodes: { zh: '节点', en: 'Nodes' },
    version: { zh: '版本', en: 'Version' },
    createdAt: { zh: '创建时间', en: 'Created At' },
    cost: { zh: '成本', en: 'Cost' },
    health: { zh: '健康度', en: 'Health' },
    issues: { zh: '问题', en: 'Issues' }
  };

  const getStatusVariant = (status: string) => {
    switch (status) {
      case 'running': return 'default';
      case 'stopped': return 'secondary';
      case 'error': return 'destructive';
      case 'creating': return 'outline';
      case 'updating': return 'outline';
      default: return 'secondary';
    }
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'running': return <CheckCircle className="h-4 w-4 text-green-600" />;
      case 'stopped': return <Square className="h-4 w-4 text-gray-600" />;
      case 'error': return <AlertCircle className="h-4 w-4 text-red-600" />;
      case 'creating': return <Clock className="h-4 w-4 text-blue-600" />;
      case 'updating': return <Clock className="h-4 w-4 text-blue-600" />;
      default: return <AlertCircle className="h-4 w-4 text-gray-600" />;
    }
  };

  const filteredClusters = clusters.filter(cluster => {
    const matchesSearch = cluster.name.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesStatus = filterStatus === 'all' || cluster.status === filterStatus;
    return matchesSearch && matchesStatus;
  });

  return (
    <div className="space-y-4">
      {/* 集群列表 */}
      <div className="bg-white/70 backdrop-blur-sm rounded-2xl border border-white/50 shadow-lg">
        <div className="p-6 border-b border-gray-200/50">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-xl font-bold text-gray-900">{TEXT.title[isZh ? 'zh' : 'en']}</h2>
              <p className="text-sm text-gray-600 mt-1">
                {isZh ? '管理您的Kubernetes集群' : 'Manage your Kubernetes clusters'}
              </p>
            </div>
            <button 
              onClick={() => setShowCreateCluster(true)}
              className="group px-6 py-3 bg-gradient-to-r from-blue-500 to-purple-600 text-white rounded-xl shadow-lg hover:shadow-xl transform hover:scale-105 active:scale-95 transition-all duration-200"
            >
              <Plus className="w-4 h-4 mr-2 inline group-hover:rotate-90 transition-transform duration-200" />
              {TEXT.createCluster[isZh ? 'zh' : 'en']}
            </button>
          </div>
        </div>
        <div className="p-6">
          {/* 搜索和筛选 */}
          <div className="flex items-center space-x-4 mb-6">
            <div className="flex-1">
              <Input
                placeholder={TEXT.search[isZh ? 'zh' : 'en']}
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                className="max-w-sm"
              />
            </div>
            <Select value={filterStatus} onValueChange={setFilterStatus}>
              <SelectTrigger className="w-40">
                <SelectValue placeholder={TEXT.filterStatus[isZh ? 'zh' : 'en']} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">{TEXT.all[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="running">{TEXT.running[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="stopped">{TEXT.stopped[isZh ? 'zh' : 'en']}</SelectItem>
                <SelectItem value="error">{TEXT.error[isZh ? 'zh' : 'en']}</SelectItem>
              </SelectContent>
            </Select>
          </div>

          {/* 集群卡片列表 - 添加滚动效果 */}
          <div className="max-h-[500px] overflow-y-auto hide-scrollbar space-y-4">
            {filteredClusters.map(cluster => (
              <div key={cluster.id} className="group bg-white/50 backdrop-blur-sm rounded-xl border border-gray-200/50 hover:border-blue-300/50 shadow-md hover:shadow-lg transition-all duration-300 hover:scale-[1.02]">
                <div className="p-6">
                  <div className="flex items-start justify-between">
                    <div className="space-y-2 flex-1">
                      <div className="flex items-center gap-3">
                        <h3 className="text-lg font-semibold">{cluster.name}</h3>
                        <div className="flex items-center gap-2">
                          {getStatusIcon(cluster.status)}
                          <Badge variant={getStatusVariant(cluster.status)}>
                            {cluster.status}
                          </Badge>
                        </div>
                        <Badge variant="outline">
                          {cluster.type}
                        </Badge>
                      </div>
                      
                      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm text-gray-600">
                        <div className="flex items-center gap-2">
                          <Server className="h-4 w-4" />
                          <span>{TEXT.nodes[isZh ? 'zh' : 'en']}: {cluster.nodes.length}</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <Cpu className="h-4 w-4" />
                          <span>{TEXT.version[isZh ? 'zh' : 'en']}: {cluster.version}</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <Clock className="h-4 w-4" />
                          <span>{TEXT.createdAt[isZh ? 'zh' : 'en']}: {cluster.createdAt.toLocaleDateString()}</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <DollarSign className="h-4 w-4" />
                          <span>{TEXT.cost[isZh ? 'zh' : 'en']}: ${cluster.cost.daily}/天</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <span className="text-blue-600 font-semibold">
                            {isZh ? '代币成本' : 'Token Cost'}: {cluster.cost.tokenCost} {isZh ? '代币/月' : 'tokens/month'}
                          </span>
                        </div>
                      </div>

                      {/* 健康状态 */}
                      <div className="flex items-center gap-4">
                        <div className="flex items-center gap-2">
                          <span className="text-sm font-medium">{TEXT.health[isZh ? 'zh' : 'en']}:</span>
                          <div className="flex items-center gap-1">
                            <div className="w-16 bg-gray-200 rounded-full h-2">
                              <div 
                                className="bg-green-500 h-2 rounded-full" 
                                style={{ width: `${cluster.health.score}%` }}
                              />
                            </div>
                            <span className="text-sm text-gray-600">{cluster.health.score}%</span>
                          </div>
                        </div>
                        {cluster.health.issues.length > 0 && (
                          <div className="flex items-center gap-1 text-orange-600">
                            <AlertCircle className="h-4 w-4" />
                            <span className="text-sm">{cluster.health.issues.length} {TEXT.issues[isZh ? 'zh' : 'en']}</span>
                          </div>
                        )}
                      </div>
                    </div>
                    
                    <div className="flex items-center gap-2 ml-4">
                      <Button 
                        size="sm" 
                        variant="outline"
                        className="hover:bg-blue-50 hover:border-blue-300 hover:text-blue-600 transform hover:scale-105 active:scale-95 transition-all duration-200"
                      >
                        <Eye className="w-4 h-4 mr-1" />
                        {TEXT.view[isZh ? 'zh' : 'en']}
                      </Button>
                      <Button 
                        size="sm" 
                        variant="outline"
                        className="hover:bg-gray-50 hover:border-gray-300 hover:text-gray-600 transform hover:scale-105 active:scale-95 transition-all duration-200"
                      >
                        <Settings className="w-4 h-4 mr-1" />
                        {TEXT.manage[isZh ? 'zh' : 'en']}
                      </Button>
                      {cluster.status === 'running' ? (
                        <Button 
                          size="sm" 
                          variant="outline"
                          className="hover:bg-orange-50 hover:border-orange-300 hover:text-orange-600 transform hover:scale-105 active:scale-95 transition-all duration-200"
                        >
                          <Square className="w-4 h-4 mr-1" />
                          {TEXT.stop[isZh ? 'zh' : 'en']}
                        </Button>
                      ) : (
                        <Button 
                          size="sm" 
                          variant="outline"
                          className="hover:bg-green-50 hover:border-green-300 hover:text-green-600 transform hover:scale-105 active:scale-95 transition-all duration-200"
                        >
                          <Play className="w-4 h-4 mr-1" />
                          {TEXT.start[isZh ? 'zh' : 'en']}
                        </Button>
                      )}
                      <Button 
                        size="sm" 
                        variant="outline" 
                        className="text-red-600 hover:text-red-700 hover:bg-red-50 hover:border-red-300 transform hover:scale-105 active:scale-95 transition-all duration-200"
                      >
                        <Trash2 className="w-4 h-4 mr-1" />
                        {TEXT.delete[isZh ? 'zh' : 'en']}
                      </Button>
                    </div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* 集群模板 */}
      <Card>
        <CardHeader>
          <CardTitle>{TEXT.templates[isZh ? 'zh' : 'en']}</CardTitle>
          <CardDescription>{TEXT.templateDescription[isZh ? 'zh' : 'en']}</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            {templates.map(template => (
              <Card key={template.id} className="hover:shadow-md transition-shadow cursor-pointer">
                <CardContent className="p-6">
                  <div className="space-y-3">
                    <div className="flex items-center justify-between">
                      <h3 className="font-semibold">{template.name}</h3>
                      {template.recommended && (
                        <Badge variant="default" className="text-xs">
                          {TEXT.recommended[isZh ? 'zh' : 'en']}
                        </Badge>
                      )}
                    </div>
                    
                    <p className="text-sm text-gray-600">{template.description}</p>
                    
                    <div className="space-y-2 text-sm">
                      <div className="flex justify-between">
                        <span>{TEXT.type[isZh ? 'zh' : 'en']}:</span>
                        <span className="capitalize">{template.category}</span>
                      </div>
                      <div className="flex justify-between">
                        <span>Master:</span>
                        <span>{template.configuration.masterNodes}</span>
                      </div>
                      <div className="flex justify-between">
                        <span>Worker:</span>
                        <span>{template.configuration.workerNodes}</span>
                      </div>
                      <div className="flex justify-between">
                        <span>CPU:</span>
                        <span>{template.configuration.nodeSpec.cpu} cores</span>
                      </div>
                      <div className="flex justify-between">
                        <span>Memory:</span>
                        <span>{template.configuration.nodeSpec.memory}GB</span>
                      </div>
                    </div>
                    
                    <div className="flex items-center justify-between pt-2 border-t">
                      <div className="space-y-1">
                        <div className="text-sm font-medium text-green-600">
                          ${template.estimatedCost} {TEXT.perHour[isZh ? 'zh' : 'en']}
                        </div>
                        <div className="text-xs text-blue-600 font-semibold">
                          {template.tokenCost} {isZh ? '代币/月' : 'tokens/month'}
                        </div>
                      </div>
                      <Button size="sm">
                        {TEXT.select[isZh ? 'zh' : 'en']}
                      </Button>
                    </div>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
};

export default ClusterManagement;

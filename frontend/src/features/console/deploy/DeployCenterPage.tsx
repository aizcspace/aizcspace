import React, { useState } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/hooks/use-toast';
import { motion } from 'framer-motion';
import {
  Server,
  HardDrive,
  Cpu,
  Activity,
  Plus,
  Terminal,
  Settings,
  Play,
  Pause,
  RotateCw,
  Trash2,
  Eye,
  Edit,
  CheckCircle,
  XCircle,
  Clock,
  Database,
  Globe,
  Shield,
  Zap,
  TrendingUp,
  TrendingDown,
  Bot,
  Wallet,
  Monitor,
  ChevronRight,
  RefreshCw,
  Code,
  Network
} from 'lucide-react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

// VM 类型
interface VM {
  id: string;
  name: string;
  status: 'running' | 'stopped' | 'creating' | 'error';
  cpu: number;
  memory: string;
  storage: string;
  ip?: string;
  createdAt: string;
  image: string;
  cpuUsage: number;
  memoryUsage: number;
  storageUsage: number;
  health: number;
  nodes: number;
  version: string;
}

// 存储卷类型
interface Volume {
  id: string;
  name: string;
  size: string;
  status: 'bound' | 'unbound' | 'pending';
  vm?: string;
  createdAt: string;
}

// AI代理类型
interface AIAgent {
  id: string;
  name: string;
  status: 'active' | 'inactive';
  cluster: string;
  deployments: number;
  lastActivity: string;
  cost: number;
}

// 代币支付记录
interface TokenPayment {
  id: string;
  type: string;
  description: string;
  amount: number;
  date: string;
  status: 'completed' | 'pending';
}

// 模拟数据
const mockVMs: VM[] = [
  {
    id: 'vm-1',
    name: 'production-cluster',
    status: 'running',
    cpu: 4,
    memory: '8GB',
    storage: '100GB',
    ip: '10.0.1.15',
    createdAt: '2026-03-15',
    image: 'Ubuntu 22.04 LTS',
    cpuUsage: 65,
    memoryUsage: 78,
    storageUsage: 45,
    health: 98,
    nodes: 3,
    version: 'v1.28.2'
  },
  {
    id: 'vm-2',
    name: 'staging-cluster',
    status: 'running',
    cpu: 4,
    memory: '8GB',
    storage: '100GB',
    ip: '10.0.1.16',
    createdAt: '2026-03-15',
    image: 'Ubuntu 22.04 LTS',
    cpuUsage: 42,
    memoryUsage: 56,
    storageUsage: 32,
    health: 95,
    nodes: 2,
    version: 'v1.28.2'
  },
  {
    id: 'vm-3',
    name: 'dev-cluster',
    status: 'stopped',
    cpu: 2,
    memory: '4GB',
    storage: '50GB',
    createdAt: '2026-03-10',
    image: 'CentOS 8',
    cpuUsage: 0,
    memoryUsage: 0,
    storageUsage: 28,
    health: 0,
    nodes: 1,
    version: 'v1.27.1'
  }
];

const mockVolumes: Volume[] = [
  {
    id: 'vol-1',
    name: 'data-postgres-01',
    size: '500GB',
    status: 'bound',
    vm: 'production-cluster',
    createdAt: '2026-03-15'
  },
  {
    id: 'vol-2',
    name: 'data-redis-01',
    size: '100GB',
    status: 'bound',
    vm: 'staging-cluster',
    createdAt: '2026-03-15'
  },
  {
    id: 'vol-3',
    name: 'backup-storage',
    size: '1TB',
    status: 'unbound',
    createdAt: '2026-03-01'
  }
];

const mockAIAgents: AIAgent[] = [
  {
    id: 'agent-1',
    name: 'K8S部署代理-001',
    status: 'active',
    cluster: 'production-cluster',
    deployments: 12,
    lastActivity: '5分钟前',
    cost: 15
  },
  {
    id: 'agent-2',
    name: 'K8S部署代理-002',
    status: 'active',
    cluster: 'staging-cluster',
    deployments: 8,
    lastActivity: '1小时前',
    cost: 12
  },
  {
    id: 'agent-3',
    name: 'K8S部署代理-003',
    status: 'inactive',
    cluster: 'dev-cluster',
    deployments: 0,
    lastActivity: '1天前',
    cost: 5
  }
];

const mockTokenPayments: TokenPayment[] = [
  {
    id: 'pay-1',
    type: 'cluster_cost',
    description: '集群运行费用 - 2026-03-22',
    amount: 45.20,
    date: '2026-03-22',
    status: 'completed'
  },
  {
    id: 'pay-2',
    type: 'storage_cost',
    description: '存储费用 - 2026-03-21',
    amount: 12.50,
    date: '2026-03-21',
    status: 'completed'
  },
  {
    id: 'pay-3',
    type: 'agent_cost',
    description: 'AI代理费用 - 2026-03-20',
    amount: 8.30,
    date: '2026-03-20',
    status: 'completed'
  }
];

// KPI卡片组件
const KPICard = ({ icon: Icon, title, value, delta, accent, trend, trendValue, isZh }: {
  icon: any;
  title: string;
  value: string;
  delta: string;
  accent: string;
  trend: 'up' | 'down' | 'stable';
  trendValue: string;
  isZh: boolean;
}) => (
  <motion.div
    whileHover={{ scale: 1.02 }}
    className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl p-6"
  >
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5" />
    <div className="relative z-10">
      <div className="flex items-center justify-between">
        <div className="flex-1">
          <div className="flex items-center gap-2 mb-2">
            <p className="text-sm font-medium text-gray-400">{title}</p>
            {trend === 'up' && <TrendingUp className="h-3 w-3 text-emerald-400" />}
            {trend === 'down' && <TrendingDown className="h-3 w-3 text-red-400" />}
            {trend === 'stable' && <Activity className="h-3 w-3 text-gray-500" />}
          </div>
          <p className="text-3xl font-bold text-white mb-1">{value}</p>
          <div className="flex items-center gap-2">
            <p className="text-xs text-gray-500">{delta}</p>
            <span className={`text-xs px-2 py-1 rounded-full ${
              trend === 'up' ? 'bg-emerald-500/20 text-emerald-400' :
              trend === 'down' ? 'bg-red-500/20 text-red-400' :
              'bg-gray-500/20 text-gray-400'
            }`}>
              {trendValue}
            </span>
          </div>
        </div>
        <div className={`p-3 rounded-xl bg-gradient-to-br ${accent} text-white shadow-lg`}>
          <Icon className="h-5 w-5" />
        </div>
      </div>
    </div>
  </motion.div>
);

export default function DeployCenterPage() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [activeTab, setActiveTab] = useState<'clusters' | 'agents' | 'resources' | 'payments' | 'gateway'>('clusters');
  const [vms, setVms] = useState<VM[]>(mockVMs);
  const [volumes] = useState<Volume[]>(mockVolumes);
  const [aiAgents] = useState<AIAgent[]>(mockAIAgents);
  const [tokenPayments] = useState<TokenPayment[]>(mockTokenPayments);
  const [selectedVM, setSelectedVM] = useState<VM | null>(null);
  const [showConsole, setShowConsole] = useState(false);
  const [showCreateDialog, setShowCreateDialog] = useState(false);
  const [loading, setLoading] = useState(false);

  // 统计
  const runningVMs = vms.filter(vm => vm.status === 'running').length;
  const totalVMs = vms.length;
  const boundVolumes = volumes.filter(v => v.status === 'bound').length;
  const totalVolumes = volumes.length;
  const activeAgents = aiAgents.filter(a => a.status === 'active').length;

  // KPI数据
  const kpis = [
    {
      icon: Server,
      title: isZh ? '集群总数' : 'Total Clusters',
      value: totalVMs.toString(),
      delta: `${runningVMs} ${isZh ? '运行中' : 'running'}`,
      accent: 'from-blue-500 to-indigo-500',
      trend: 'up' as const,
      trendValue: '+2'
    },
    {
      icon: Bot,
      title: isZh ? 'AI代理' : 'AI Agents',
      value: aiAgents.length.toString(),
      delta: `${activeAgents} ${isZh ? '活跃中' : 'active'}`,
      accent: 'from-emerald-500 to-teal-500',
      trend: 'stable' as const,
      trendValue: '0'
    },
    {
      icon: Activity,
      title: isZh ? '资源使用' : 'Resource Usage',
      value: '65%',
      delta: `CPU: 65%`,
      accent: 'from-orange-500 to-amber-500',
      trend: 'up' as const,
      trendValue: '+5%'
    },
    {
      icon: Zap,
      title: isZh ? '代币余额' : 'Token Balance',
      value: '1,250',
      delta: 'AIZC ' + (isZh ? '代币' : 'tokens'),
      accent: 'from-purple-500 to-fuchsia-500',
      trend: 'down' as const,
      trendValue: '-50'
    }
  ];

  // 操作处理
  const handleStartVM = (vm: VM) => {
    setVms(prev => prev.map(v => v.id === vm.id ? { ...v, status: 'running' } : v));
    toast({
      title: isZh ? '启动成功' : 'Started',
      description: `${vm.name} ${isZh ? '已启动' : 'has been started'}`,
    });
  };

  const handleStopVM = (vm: VM) => {
    setVms(prev => prev.map(v => v.id === vm.id ? { ...v, status: 'stopped', ip: undefined } : v));
    toast({
      title: isZh ? '停止成功' : 'Stopped',
      description: `${vm.name} ${isZh ? '已停止' : 'has been stopped'}`,
    });
  };

  const handleRefresh = () => {
    setLoading(true);
    setTimeout(() => {
      setLoading(false);
      toast({
        title: isZh ? '刷新成功' : 'Refreshed',
        description: isZh ? '数据已更新' : 'Data has been updated',
      });
    }, 1000);
  };

  const handleOpenConsole = (vm: VM) => {
    setSelectedVM(vm);
    setShowConsole(true);
  };

  const getStatusColor = (status: VM['status']) => {
    switch (status) {
      case 'running': return 'bg-emerald-500';
      case 'stopped': return 'bg-gray-500';
      case 'error': return 'bg-red-500';
      default: return 'bg-yellow-500';
    }
  };

  const getStatusLabel = (status: VM['status']) => {
    switch (status) {
      case 'running': return isZh ? '运行中' : 'Running';
      case 'stopped': return isZh ? '已停止' : 'Stopped';
      case 'error': return isZh ? '错误' : 'Error';
      default: return isZh ? '创建中' : 'Creating';
    }
  };

  return (
    <div className="h-full overflow-y-auto p-6 space-y-6">
      {/* 顶部操作栏 */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-white flex items-center gap-3">
            <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500">
              <Server className="w-6 h-6 text-white" />
            </div>
            {isZh ? '部署中心' : 'Deploy Center'}
          </h1>
          <p className="text-gray-400 mt-1 text-sm">
            {isZh ? '管理K8S集群和应用部署' : 'Manage K8S clusters and application deployments'}
          </p>
        </div>
        <Button
          onClick={handleRefresh}
          variant="outline"
          className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white"
          disabled={loading}
        >
          <RefreshCw className={`w-4 h-4 mr-2 ${loading ? 'animate-spin' : ''}`} />
          {isZh ? '刷新' : 'Refresh'}
        </Button>
      </div>

      {/* 加载状态 */}
      {loading && (
        <div className="flex items-center justify-center py-12">
          <RefreshCw className="w-8 h-8 text-gray-400 animate-spin" />
          <span className="ml-3 text-gray-400">{isZh ? '加载中...' : 'Loading...'}</span>
        </div>
      )}

      {/* KPI概览 */}
      {!loading && (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          {kpis.map((kpi, idx) => (
            <KPICard key={idx} {...kpi} isZh={isZh} />
          ))}
        </div>
      )}

      {/* 栏目切换 - 胶囊分段控件 */}
      <div className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl p-3">
        <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5" />
        <div className="relative z-10 grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
          {[
            { key: 'clusters' as const, labelZh: '集群管理', labelEn: 'Clusters', Icon: Server, color: 'blue' },
            { key: 'agents' as const, labelZh: 'AI部署代理', labelEn: 'AI Deploy Agents', Icon: Bot, color: 'emerald' },
            { key: 'gateway' as const, labelZh: '公网网关', labelEn: 'Public Gateway', Icon: Globe, color: 'purple' },
            { key: 'resources' as const, labelZh: '集群应用部署', labelEn: 'Cluster App Deploy', Icon: Monitor, color: 'orange' },
            { key: 'payments' as const, labelZh: '代币支付管理', labelEn: 'Payments', Icon: Wallet, color: 'indigo' },
          ].map((tab) => {
            const isActive = activeTab === tab.key;
            const IconComp = tab.Icon;
            return (
              <Button
                key={tab.key}
                size="sm"
                onClick={() => setActiveTab(tab.key)}
                className={`h-12 w-full justify-center rounded-xl transition-all duration-300 hover:scale-105 ${
                  isActive
                    ? `bg-gradient-to-r from-${tab.color}-500 to-${tab.color}-600 text-white shadow-lg shadow-${tab.color}-500/25`
                    : 'bg-white/5 text-gray-400 hover:bg-white/10 hover:text-white border border-white/10'
                }`}
                variant="ghost"
              >
                <div className="flex flex-col items-center gap-1">
                  <IconComp className="h-5 w-5" />
                  <span className="text-xs font-medium">{isZh ? tab.labelZh : tab.labelEn}</span>
                </div>
              </Button>
            );
          })}
        </div>
      </div>

      {/* 1. 集群管理 */}
      {activeTab === 'clusters' && (
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl"
        >
          <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5" />
          <div className="relative z-10">
            <div className="p-6 border-b border-white/10">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="h-10 w-10 rounded-lg bg-gradient-to-br from-blue-500 to-indigo-500 text-white flex items-center justify-center">
                    <Server className="h-5 w-5" />
                  </div>
                  <div>
                    <h2 className="text-xl font-bold text-white">{isZh ? '集群管理' : 'Cluster Management'}</h2>
                    <p className="text-sm text-gray-400">{isZh ? '管理和监控Kubernetes集群' : 'Manage and monitor Kubernetes clusters'}</p>
                  </div>
                </div>
                <div className="flex gap-3">
                  <Button
                    size="sm"
                    className="bg-gradient-to-r from-blue-500 to-indigo-500 hover:from-blue-600 hover:to-indigo-600 text-white shadow-lg shadow-blue-500/25"
                    onClick={() => setShowCreateDialog(true)}
                  >
                    <Plus className="h-4 w-4 mr-2" />
                    {isZh ? '创建集群' : 'Create Cluster'}
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    className="border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white"
                  >
                    <Settings className="h-4 w-4 mr-2" />
                    {isZh ? '集群设置' : 'Cluster Settings'}
                  </Button>
                </div>
              </div>
            </div>

            <div className="p-6 space-y-4">
              {vms.map((vm) => (
                <motion.div
                  key={vm.id}
                  whileHover={{ scale: 1.01 }}
                  className="relative overflow-hidden rounded-xl border border-white/10 bg-slate-950/50 p-6 hover:border-white/20 transition-all duration-300"
                >
                  <div className="flex items-center justify-between mb-4">
                    <div className="flex items-center gap-4">
                      <div className="flex items-center gap-3">
                        <div className={`w-4 h-4 rounded-full ${getStatusColor(vm.status)} animate-pulse`} />
                        <div className="h-12 w-12 rounded-lg bg-gradient-to-br from-blue-500 to-indigo-500 text-white flex items-center justify-center">
                          <Server className="h-6 w-6" />
                        </div>
                      </div>
                      <div>
                        <h4 className="font-bold text-xl text-white">{vm.name}</h4>
                        <div className="flex items-center gap-4 text-sm text-gray-400">
                          <div className="flex items-center gap-1">
                            <Database className="h-4 w-4" />
                            <span>{vm.nodes} {isZh ? '节点' : 'nodes'}</span>
                          </div>
                          <div className="flex items-center gap-1">
                            <Code className="h-4 w-4" />
                            <span>{vm.version}</span>
                          </div>
                          <div className="flex items-center gap-1">
                            <Activity className="h-4 w-4" />
                            <span>{isZh ? '健康度' : 'Health'}: {vm.health}%</span>
                          </div>
                        </div>
                      </div>
                    </div>
                    <div className="flex items-center gap-2">
                      <Badge className={`${
                        vm.status === 'running'
                          ? 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30'
                          : 'bg-gray-500/20 text-gray-400 border-gray-500/30'
                      }`}>
                        {vm.status === 'running' ? (
                          <div className="flex items-center gap-1">
                            <CheckCircle className="h-3 w-3" />
                            {getStatusLabel(vm.status)}
                          </div>
                        ) : (
                          <div className="flex items-center gap-1">
                            <XCircle className="h-3 w-3" />
                            {getStatusLabel(vm.status)}
                          </div>
                        )}
                      </Badge>
                      <Button variant="ghost" size="sm" className="hover:bg-white/10 text-blue-400">
                        <Eye className="h-4 w-4" />
                      </Button>
                      <Button variant="ghost" size="sm" className="hover:bg-white/10 text-emerald-400">
                        <Edit className="h-4 w-4" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        className={vm.status === 'running' ? 'hover:bg-white/10 text-red-400' : 'hover:bg-white/10 text-emerald-400'}
                        onClick={() => vm.status === 'running' ? handleStopVM(vm) : handleStartVM(vm)}
                      >
                        {vm.status === 'running' ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
                      </Button>
                    </div>
                  </div>

                  {/* 资源使用情况 */}
                  <div className="grid grid-cols-3 gap-4">
                    <div className="p-4 rounded-lg bg-gradient-to-r from-orange-500/10 to-amber-500/10 border border-orange-500/20">
                      <div className="flex items-center justify-between text-sm mb-2">
                        <div className="flex items-center gap-2">
                          <Cpu className="h-4 w-4 text-orange-400" />
                          <span className="text-gray-300 font-medium">CPU</span>
                        </div>
                        <span className="font-bold text-orange-400">{vm.cpuUsage}%</span>
                      </div>
                      <div className="w-full bg-slate-800 rounded-full h-2">
                        <div className="bg-gradient-to-r from-orange-500 to-amber-500 h-2 rounded-full transition-all duration-500" style={{ width: `${vm.cpuUsage}%` }} />
                      </div>
                    </div>
                    <div className="p-4 rounded-lg bg-gradient-to-r from-blue-500/10 to-indigo-500/10 border border-blue-500/20">
                      <div className="flex items-center justify-between text-sm mb-2">
                        <div className="flex items-center gap-2">
                          <HardDrive className="h-4 w-4 text-blue-400" />
                          <span className="text-gray-300 font-medium">{isZh ? '内存' : 'Memory'}</span>
                        </div>
                        <span className="font-bold text-blue-400">{vm.memoryUsage}%</span>
                      </div>
                      <div className="w-full bg-slate-800 rounded-full h-2">
                        <div className="bg-gradient-to-r from-blue-500 to-indigo-500 h-2 rounded-full transition-all duration-500" style={{ width: `${vm.memoryUsage}%` }} />
                      </div>
                    </div>
                    <div className="p-4 rounded-lg bg-gradient-to-r from-emerald-500/10 to-teal-500/10 border border-emerald-500/20">
                      <div className="flex items-center justify-between text-sm mb-2">
                        <div className="flex items-center gap-2">
                          <Database className="h-4 w-4 text-emerald-400" />
                          <span className="text-gray-300 font-medium">{isZh ? '存储' : 'Storage'}</span>
                        </div>
                        <span className="font-bold text-emerald-400">{vm.storageUsage}%</span>
                      </div>
                      <div className="w-full bg-slate-800 rounded-full h-2">
                        <div className="bg-gradient-to-r from-emerald-500 to-teal-500 h-2 rounded-full transition-all duration-500" style={{ width: `${vm.storageUsage}%` }} />
                      </div>
                    </div>
                  </div>
                </motion.div>
              ))}
            </div>
          </div>
        </motion.div>
      )}

      {/* 2. AI部署代理 */}
      {activeTab === 'agents' && (
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl"
        >
          <div className="absolute inset-0 bg-gradient-to-br from-emerald-500/5 via-teal-500/5 to-cyan-500/5" />
          <div className="relative z-10">
            <div className="p-6 border-b border-white/10">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="h-10 w-10 rounded-lg bg-gradient-to-br from-emerald-500 to-teal-500 text-white flex items-center justify-center">
                    <Bot className="h-5 w-5" />
                  </div>
                  <div>
                    <h2 className="text-xl font-bold text-white">{isZh ? 'AI部署代理' : 'AI Deploy Agents'}</h2>
                    <p className="text-sm text-gray-400">{isZh ? '智能自动化部署管理' : 'Intelligent automated deployment management'}</p>
                  </div>
                </div>
                <Button className="bg-gradient-to-r from-emerald-500 to-teal-500 hover:from-emerald-600 hover:to-teal-600 text-white shadow-lg shadow-emerald-500/25">
                  <Plus className="h-4 w-4 mr-2" />
                  {isZh ? '创建代理' : 'Create Agent'}
                </Button>
              </div>
            </div>

            <div className="p-6 space-y-4">
              {aiAgents.map((agent) => (
                <motion.div
                  key={agent.id}
                  whileHover={{ scale: 1.01 }}
                  className="flex items-center justify-between p-4 rounded-xl border border-white/10 bg-slate-950/50 hover:border-white/20 transition-all duration-300"
                >
                  <div className="flex items-center gap-4">
                    <div className={`w-3 h-3 rounded-full ${agent.status === 'active' ? 'bg-emerald-500 animate-pulse' : 'bg-gray-500'}`} />
                    <div className="h-10 w-10 rounded-lg bg-gradient-to-br from-emerald-500 to-teal-500 text-white flex items-center justify-center">
                      <Bot className="h-5 w-5" />
                    </div>
                    <div>
                      <h4 className="font-bold text-white">{agent.name}</h4>
                      <p className="text-sm text-gray-400">
                        {isZh ? '集群' : 'Cluster'}: {agent.cluster} • {agent.deployments} {isZh ? '次部署' : 'deployments'}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-4">
                    <div className="text-right">
                      <p className="text-sm text-gray-400">{agent.lastActivity}</p>
                      <p className="text-sm text-emerald-400">{agent.cost} AIZC</p>
                    </div>
                    <Button variant="ghost" size="sm" className="hover:bg-white/10">
                      <ChevronRight className="h-4 w-4" />
                    </Button>
                  </div>
                </motion.div>
              ))}
            </div>
          </div>
        </motion.div>
      )}

      {/* 3. 公网网关 */}
      {activeTab === 'gateway' && (
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl p-12"
        >
          <div className="absolute inset-0 bg-gradient-to-br from-purple-500/5 via-pink-500/5 to-rose-500/5" />
          <div className="relative z-10 flex flex-col items-center justify-center text-center">
            <Globe className="w-16 h-16 text-purple-400 mb-4" />
            <h3 className="text-xl font-bold text-white mb-2">
              {isZh ? '公网网关管理' : 'Public Gateway Management'}
            </h3>
            <p className="text-gray-400 max-w-md">
              {isZh ? '配置和管理外部访问入口、域名解析和SSL证书' : 'Configure and manage external access endpoints, DNS and SSL certificates'}
            </p>
          </div>
        </motion.div>
      )}

      {/* 4. 集群应用部署 */}
      {activeTab === 'resources' && (
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl p-12"
        >
          <div className="absolute inset-0 bg-gradient-to-br from-orange-500/5 via-amber-500/5 to-yellow-500/5" />
          <div className="relative z-10 flex flex-col items-center justify-center text-center">
            <Monitor className="w-16 h-16 text-orange-400 mb-4" />
            <h3 className="text-xl font-bold text-white mb-2">
              {isZh ? '应用部署管理' : 'Application Deployment'}
            </h3>
            <p className="text-gray-400 max-w-md">
              {isZh ? '部署应用到集群、管理容器镜像和自动扩缩容' : 'Deploy applications to clusters, manage container images and auto-scaling'}
            </p>
          </div>
        </motion.div>
      )}

      {/* 5. 代币支付管理 */}
      {activeTab === 'payments' && (
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl"
        >
          <div className="absolute inset-0 bg-gradient-to-br from-indigo-500/5 via-purple-500/5 to-pink-500/5" />
          <div className="relative z-10">
            <div className="p-6 border-b border-white/10">
              <div className="flex items-center gap-3">
                <div className="h-10 w-10 rounded-lg bg-gradient-to-br from-indigo-500 to-purple-500 text-white flex items-center justify-center">
                  <Wallet className="h-5 w-5" />
                </div>
                <div>
                  <h2 className="text-xl font-bold text-white">{isZh ? '代币支付管理' : 'Token Payments'}</h2>
                  <p className="text-sm text-gray-400">{isZh ? '查看资源使用费用和支付记录' : 'View resource usage costs and payment history'}</p>
                </div>
              </div>
            </div>

            <div className="p-6 space-y-4">
              {tokenPayments.map((payment) => (
                <motion.div
                  key={payment.id}
                  whileHover={{ scale: 1.01 }}
                  className="flex items-center justify-between p-4 rounded-xl border border-white/10 bg-slate-950/50 hover:border-white/20 transition-all duration-300"
                >
                  <div className="flex items-center gap-4">
                    <div className="h-10 w-10 rounded-lg bg-gradient-to-br from-indigo-500 to-purple-500 text-white flex items-center justify-center">
                      <Zap className="h-5 w-5" />
                    </div>
                    <div>
                      <h4 className="font-bold text-white">{payment.description}</h4>
                      <p className="text-sm text-gray-400">{payment.date}</p>
                    </div>
                  </div>
                  <div className="flex items-center gap-4">
                    <span className="text-lg font-bold text-white">{payment.amount} AIZC</span>
                    <Badge className="bg-emerald-500/20 text-emerald-400 border-emerald-500/30">
                      {isZh ? '已完成' : 'Completed'}
                    </Badge>
                  </div>
                </motion.div>
              ))}
            </div>
          </div>
        </motion.div>
      )}

      {/* 创建虚拟机对话框 */}
      <Dialog open={showCreateDialog} onOpenChange={setShowCreateDialog}>
        <DialogContent className="bg-slate-900 border-white/10 text-white">
          <DialogHeader>
            <DialogTitle>{isZh ? '创建集群' : 'Create Cluster'}</DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh ? '配置并部署新的Kubernetes集群' : 'Configure and deploy a new Kubernetes cluster'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label className="text-gray-300">{isZh ? '名称' : 'Name'}</Label>
              <Input placeholder={isZh ? '输入集群名称' : 'Enter cluster name'} className="bg-white/5 border-white/10 text-white" />
            </div>
            <div className="space-y-2">
              <Label className="text-gray-300">{isZh ? '镜像' : 'Image'}</Label>
              <Input defaultValue="Ubuntu 22.04 LTS" className="bg-white/5 border-white/10 text-white" />
            </div>
            <div className="grid grid-cols-3 gap-4">
              <div className="space-y-2">
                <Label className="text-gray-300">{isZh ? 'CPU' : 'CPU'}</Label>
                <Input defaultValue="2" className="bg-white/5 border-white/10 text-white" />
              </div>
              <div className="space-y-2">
                <Label className="text-gray-300">{isZh ? '内存 (GB)' : 'Memory (GB)'}</Label>
                <Input defaultValue="4" className="bg-white/5 border-white/10 text-white" />
              </div>
              <div className="space-y-2">
                <Label className="text-gray-300">{isZh ? '存储 (GB)' : 'Storage (GB)'}</Label>
                <Input defaultValue="50" className="bg-white/5 border-white/10 text-white" />
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowCreateDialog(false)} className="border-white/10 text-gray-300 hover:bg-white/10">
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button onClick={() => {
              setShowCreateDialog(false);
              toast({
                title: isZh ? '创建成功' : 'Created',
                description: isZh ? '集群创建任务已启动' : 'Cluster creation task started',
              });
            }} className="bg-gradient-to-r from-blue-500 to-indigo-500 text-white">
              {isZh ? '创建' : 'Create'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* 终端控制台对话框 */}
      <Dialog open={showConsole} onOpenChange={setShowConsole}>
        <DialogContent className="max-w-3xl bg-slate-900 border-white/10 text-white">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2 text-white">
              <Terminal className="h-5 w-5" />
              {selectedVM ? selectedVM.name : isZh ? '终端' : 'Terminal'}
            </DialogTitle>
          </DialogHeader>
          <div className="bg-black rounded-lg p-4 font-mono text-sm text-emerald-400 h-80 overflow-auto border border-white/10">
            <div className="space-y-1">
              <p>Last login: {new Date().toLocaleString()} from 10.0.0.1</p>
              <p className="text-slate-600">---</p>
              <p>Welcome to Ubuntu 22.04.4 LTS (GNU/Linux 5.15.0 x86_64)</p>
              <p className="text-slate-600">---</p>
              <p>root@{selectedVM?.name || 'vm'}:~# </p>
            </div>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

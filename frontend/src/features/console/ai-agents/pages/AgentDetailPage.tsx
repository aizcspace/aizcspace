import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  ArrowLeft,
  Play,
  Pause,
  Settings,
  Trash2,
  Code2,
  Zap,
  Activity,
  Clock,
  TrendingUp,
  CheckCircle2,
  XCircle,
  AlertCircle,
  Cpu,
  Terminal,
  BarChart3,
  RefreshCw,
  FileCode,
  Calendar,
  User,
  Tag,
  ChevronRight,
  Download,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Separator } from '@/components/ui/separator';
import { useLanguage } from '@/context/LanguageContext';
import type { AIAgent, AgentLog, AgentMetrics } from '@/features/console/ai-agents/types';
import { mockAgents, mockAgentLogs, mockMetricsHistory } from '@/features/console/ai-agents/mocks/agents';

const TEXT = {
  back: { zh: '返回', en: 'Back' },
  edit: { zh: '编辑', en: 'Edit' },
  delete: { zh: '删除', en: 'Delete' },
  start: { zh: '启动', en: 'Start' },
  stop: { zh: '停止', en: 'Stop' },
  compile: { zh: '编译', en: 'Compile' },
  deploy: { zh: '部署', en: 'Deploy' },
  overview: { zh: '概览', en: 'Overview' },
  logs: { zh: '日志', en: 'Logs' },
  metrics: { zh: '指标', en: 'Metrics' },
  code: { zh: '代码', en: 'Code' },
  basicInfo: { zh: '基本信息', en: 'Basic Info' },
  capabilities: { zh: '能力', en: 'Capabilities' },
  statistics: { zh: '统计', en: 'Statistics' },
  runs: { zh: '运行次数', en: 'Runs' },
  successRate: { zh: '成功率', en: 'Success Rate' },
  avgResponseTime: { zh: '平均响应时间', en: 'Avg Response' },
  errorsPerHour: { zh: '每小时错误', en: 'Errors/Hour' },
  created: { zh: '创建时间', en: 'Created' },
  updated: { zh: '更新时间', en: 'Updated' },
  deployed: { zh: '部署时间', en: 'Deployed' },
  lastRun: { zh: '最后运行', en: 'Last Run' },
  noLogs: { zh: '暂无日志', en: 'No logs available' },
  noMetrics: { zh: '暂无指标数据', en: 'No metrics data' },
  noCode: { zh: '暂无代码', en: 'No code available' },
  refresh: { zh: '刷新', en: 'Refresh' },
  downloadLogs: { zh: '下载日志', en: 'Download Logs' },
};

const statusConfig = {
  active: { icon: CheckCircle2, color: 'text-emerald-400', bg: 'bg-emerald-500/10', border: 'border-emerald-500/20', label: { zh: '运行中', en: 'Active' } },
  inactive: { icon: Pause, color: 'text-slate-400', bg: 'bg-slate-500/10', border: 'border-slate-500/20', label: { zh: '已停止', en: 'Inactive' } },
  compiling: { icon: RefreshCw, color: 'text-amber-400', bg: 'bg-amber-500/10', border: 'border-amber-500/20', label: { zh: '编译中', en: 'Compiling' } },
  deploying: { icon: Zap, color: 'text-blue-400', bg: 'bg-blue-500/10', border: 'border-blue-500/20', label: { zh: '部署中', en: 'Deploying' } },
  error: { icon: AlertCircle, color: 'text-red-400', bg: 'bg-red-500/10', border: 'border-red-500/20', label: { zh: '异常', en: 'Error' } },
};

const logLevelConfig = {
  info: { color: 'text-blue-400', bg: 'bg-blue-500/10' },
  warning: { color: 'text-amber-400', bg: 'bg-amber-500/10' },
  error: { color: 'text-red-400', bg: 'bg-red-500/10' },
  success: { color: 'text-emerald-400', bg: 'bg-emerald-500/10' },
};

export default function AgentDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigation = useNavigationAdapter();
  const { isZh } = useLanguage();
  const [agent, setAgent] = useState<AIAgent | null>(null);
  const [logs, setLogs] = useState<AgentLog[]>([]);
  const [metrics, setMetrics] = useState<AgentMetrics | null>(null);
  const [activeTab, setActiveTab] = useState('overview');
  const [isRefreshing, setIsRefreshing] = useState(false);

  useEffect(() => {
    // Load agent data
    const foundAgent = mockAgents.find((a) => a.id === id);
    if (foundAgent) {
      setAgent(foundAgent);
      setLogs(mockAgentLogs[id] || []);
      setMetrics(foundAgent.metrics || null);
    }
  }, [id]);

  const handleRefresh = async () => {
    setIsRefreshing(true);
    // Simulate refresh
    await new Promise((resolve) => setTimeout(resolve, 1000));
    setIsRefreshing(false);
  };

  const toggleAgentStatus = () => {
    if (agent) {
      const newStatus = agent.status === 'active' ? 'inactive' : 'active';
      setAgent({ ...agent, status: newStatus });
    }
  };

  const formatDate = (dateString: string | undefined) => {
    if (!dateString) return '-';
    return new Date(dateString).toLocaleString(isZh ? 'zh-CN' : 'en-US');
  };

  const formatDuration = (ms: number) => {
    if (ms < 1000) return `${ms}ms`;
    return `${(ms / 1000).toFixed(1)}s`;
  };

  if (!agent) {
    return (
      <div className="min-h-screen bg-slate-950 flex items-center justify-center">
        <div className="text-center">
          <div className="w-16 h-16 rounded-full bg-slate-800 flex items-center justify-center mb-4">
            <Activity className="w-8 h-8 text-gray-500 animate-pulse" />
          </div>
          <p className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</p>
        </div>
      </div>
    );
  }

  const status = statusConfig[agent.status];

  return (
    <div className="min-h-screen bg-slate-950">
      {/* Header */}
      <div className="border-b border-white/10 bg-slate-900/50 backdrop-blur-xl">
        <div className="px-6 py-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <Button
                variant="ghost"
                size="icon"
                onClick={() => navigation.replace('/console/ai-agents')}
                className="text-gray-400 hover:text-white"
              >
                <ArrowLeft className="w-5 h-5" />
              </Button>
              <div>
                <div className="flex items-center gap-3">
                  <h1 className="text-2xl font-bold text-white">{agent.name}</h1>
                  <Badge variant="outline" className={`${status.color} ${status.bg} ${status.border}`}>
                    {isZh ? status.label.zh : status.label.en}
                  </Badge>
                </div>
                <p className="text-sm text-gray-400 mt-1">{agent.description}</p>
              </div>
            </div>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                onClick={handleRefresh}
                disabled={isRefreshing}
                className="bg-slate-800/50 border-white/10 text-gray-300 hover:bg-white/5"
              >
                <RefreshCw className={`w-4 h-4 mr-2 ${isRefreshing ? 'animate-spin' : ''}`} />
                {isZh ? TEXT.refresh.zh : TEXT.refresh.en}
              </Button>
              <Button
                variant="outline"
                onClick={() => navigation.push(`/console/ai-agents/${agent.id}/compile`)}
                className="bg-slate-800/50 border-white/10 text-gray-300 hover:bg-white/5"
              >
                <Code2 className="w-4 h-4 mr-2" />
                {isZh ? TEXT.compile.zh : TEXT.compile.en}
              </Button>
              <Button
                variant="outline"
                onClick={() => navigation.push(`/console/ai-agents/${agent.id}/edit`)}
                className="bg-slate-800/50 border-white/10 text-gray-300 hover:bg-white/5"
              >
                <Settings className="w-4 h-4 mr-2" />
                {isZh ? TEXT.edit.zh : TEXT.edit.en}
              </Button>
              <Button
                onClick={toggleAgentStatus}
                className={agent.status === 'active'
                  ? 'bg-amber-500 hover:bg-amber-600 text-white'
                  : 'bg-emerald-500 hover:bg-emerald-600 text-white'
                }
              >
                {agent.status === 'active' ? (
                  <>
                    <Pause className="w-4 h-4 mr-2" />
                    {isZh ? TEXT.stop.zh : TEXT.stop.en}
                  </>
                ) : (
                  <>
                    <Play className="w-4 h-4 mr-2" />
                    {isZh ? TEXT.start.zh : TEXT.start.en}
                  </>
                )}
              </Button>
            </div>
          </div>
        </div>

        {/* Tabs */}
        <div className="px-6">
          <Tabs value={activeTab} onValueChange={setActiveTab}>
            <TabsList className="bg-transparent border-b border-white/10 w-full justify-start rounded-none h-auto p-0 gap-6">
              {['overview', 'logs', 'metrics', 'code'].map((tab) => (
                <TabsTrigger
                  key={tab}
                  value={tab}
                  className="data-[state=active]:bg-transparent data-[state=active]:text-white data-[state=active]:border-b-2 data-[state=active]:border-blue-500 rounded-none px-0 py-3 text-gray-400 hover:text-white transition-colors"
                >
                  {isZh ? TEXT[tab as keyof typeof TEXT].zh : TEXT[tab as keyof typeof TEXT].en}
                </TabsTrigger>
              ))}
            </TabsList>
          </Tabs>
        </div>
      </div>

      {/* Content */}
      <div className="p-6">
        <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
          {/* Overview Tab */}
          <TabsContent value="overview" className="mt-0 space-y-6">
            {/* Quick Stats */}
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
              {[
                { label: TEXT.runs, value: agent.runCount.toLocaleString(), icon: Activity },
                { label: TEXT.successRate, value: `${agent.successRate}%`, icon: TrendingUp, color: 'text-emerald-400' },
                { label: { zh: '版本', en: 'Version' }, value: `v${agent.version}`, icon: Tag },
                { label: { zh: '最后运行', en: 'Last Run' }, value: agent.lastRunAt ? formatDuration(Date.now() - new Date(agent.lastRunAt).getTime()) : '-', icon: Clock },
              ].map((stat, index) => (
                <Card key={index} className="bg-slate-900/50 backdrop-blur-xl border-white/10">
                  <CardContent className="p-4">
                    <div className="flex items-center gap-3">
                      <div className="w-10 h-10 rounded-lg bg-slate-800 flex items-center justify-center">
                        <stat.icon className={`w-5 h-5 ${stat.color || 'text-gray-400'}`} />
                      </div>
                      <div>
                        <p className="text-sm text-gray-400">{isZh ? stat.label.zh : stat.label.en}</p>
                        <p className="text-xl font-bold text-white">{stat.value}</p>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
              {/* Basic Info */}
              <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
                <CardHeader>
                  <CardTitle className="text-white flex items-center gap-2">
                    <FileCode className="w-5 h-5 text-blue-400" />
                    {isZh ? TEXT.basicInfo.zh : TEXT.basicInfo.en}
                  </CardTitle>
                </CardHeader>
                <CardContent className="space-y-4">
                  <div className="space-y-3">
                    <div className="flex items-center gap-3">
                      <User className="w-4 h-4 text-gray-500" />
                      <span className="text-sm text-gray-400">ID</span>
                      <span className="text-sm text-white ml-auto font-mono">{agent.id}</span>
                    </div>
                    <Separator className="bg-white/5" />
                    <div className="flex items-center gap-3">
                      <Calendar className="w-4 h-4 text-gray-500" />
                      <span className="text-sm text-gray-400">{isZh ? TEXT.created.zh : TEXT.created.en}</span>
                      <span className="text-sm text-white ml-auto">{formatDate(agent.createdAt)}</span>
                    </div>
                    <Separator className="bg-white/5" />
                    <div className="flex items-center gap-3">
                      <RefreshCw className="w-4 h-4 text-gray-500" />
                      <span className="text-sm text-gray-400">{isZh ? TEXT.updated.zh : TEXT.updated.en}</span>
                      <span className="text-sm text-white ml-auto">{formatDate(agent.updatedAt)}</span>
                    </div>
                    <Separator className="bg-white/5" />
                    <div className="flex items-center gap-3">
                      <Zap className="w-4 h-4 text-gray-500" />
                      <span className="text-sm text-gray-400">{isZh ? TEXT.deployed.zh : TEXT.deployed.en}</span>
                      <span className="text-sm text-white ml-auto">{formatDate(agent.deployedAt)}</span>
                    </div>
                    <Separator className="bg-white/5" />
                    <div className="flex items-center gap-3">
                      <Clock className="w-4 h-4 text-gray-500" />
                      <span className="text-sm text-gray-400">{isZh ? TEXT.lastRun.zh : TEXT.lastRun.en}</span>
                      <span className="text-sm text-white ml-auto">{formatDate(agent.lastRunAt)}</span>
                    </div>
                  </div>
                </CardContent>
              </Card>

              {/* Capabilities */}
              <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
                <CardHeader>
                  <CardTitle className="text-white flex items-center gap-2">
                    <Cpu className="w-5 h-5 text-purple-400" />
                    {isZh ? TEXT.capabilities.zh : TEXT.capabilities.en}
                  </CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="flex flex-wrap gap-2">
                    {agent.capabilities.map((cap) => (
                      <Badge
                        key={cap}
                        variant="outline"
                        className="bg-purple-500/10 border-purple-500/20 text-purple-400 px-3 py-1"
                      >
                        {cap}
                      </Badge>
                    ))}
                  </div>
                </CardContent>
              </Card>

              {/* Current Metrics */}
              {metrics && (
                <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
                  <CardHeader>
                    <CardTitle className="text-white flex items-center gap-2">
                      <BarChart3 className="w-5 h-5 text-emerald-400" />
                      {isZh ? TEXT.statistics.zh : TEXT.statistics.en}
                    </CardTitle>
                  </CardHeader>
                  <CardContent className="space-y-4">
                    <div>
                      <div className="flex justify-between mb-1">
                        <span className="text-sm text-gray-400">CPU</span>
                        <span className="text-sm text-white">{metrics.cpuUsage}%</span>
                      </div>
                      <div className="h-2 bg-slate-800 rounded-full overflow-hidden">
                        <motion.div
                          initial={{ width: 0 }}
                          animate={{ width: `${metrics.cpuUsage}%` }}
                          className="h-full bg-gradient-to-r from-blue-500 to-cyan-500 rounded-full"
                        />
                      </div>
                    </div>
                    <div>
                      <div className="flex justify-between mb-1">
                        <span className="text-sm text-gray-400">{isZh ? '内存' : 'Memory'}</span>
                        <span className="text-sm text-white">{metrics.memoryUsage} MB</span>
                      </div>
                      <div className="h-2 bg-slate-800 rounded-full overflow-hidden">
                        <motion.div
                          initial={{ width: 0 }}
                          animate={{ width: `${(metrics.memoryUsage / 1024) * 100}%` }}
                          className="h-full bg-gradient-to-r from-purple-500 to-pink-500 rounded-full"
                        />
                      </div>
                    </div>
                    <div>
                      <div className="flex justify-between mb-1">
                        <span className="text-sm text-gray-400">{isZh ? TEXT.avgResponseTime.zh : TEXT.avgResponseTime.en}</span>
                        <span className="text-sm text-white">{metrics.responseTime}ms</span>
                      </div>
                      <div className="h-2 bg-slate-800 rounded-full overflow-hidden">
                        <motion.div
                          initial={{ width: 0 }}
                          animate={{ width: `${Math.min((metrics.responseTime / 1000) * 100, 100)}%` }}
                          className="h-full bg-gradient-to-r from-amber-500 to-orange-500 rounded-full"
                        />
                      </div>
                    </div>
                  </CardContent>
                </Card>
              )}
            </div>
          </TabsContent>

          {/* Logs Tab */}
          <TabsContent value="logs" className="mt-0">
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardHeader className="flex flex-row items-center justify-between">
                <CardTitle className="text-white flex items-center gap-2">
                  <Terminal className="w-5 h-5 text-blue-400" />
                  {isZh ? TEXT.logs.zh : TEXT.logs.en}
                </CardTitle>
                <Button variant="outline" size="sm" className="bg-slate-800/50 border-white/10">
                  <Download className="w-4 h-4 mr-2" />
                  {isZh ? TEXT.downloadLogs.zh : TEXT.downloadLogs.en}
                </Button>
              </CardHeader>
              <CardContent>
                <ScrollArea className="h-[500px] w-full rounded-md border border-white/10 bg-slate-950/50 p-4">
                  {logs.length === 0 ? (
                    <div className="text-center py-10">
                      <p className="text-gray-500">{isZh ? TEXT.noLogs.zh : TEXT.noLogs.en}</p>
                    </div>
                  ) : (
                    <div className="space-y-2 font-mono text-sm">
                      {logs.map((log) => {
                        const levelConfig = logLevelConfig[log.level];
                        return (
                          <div key={log.id} className="flex gap-3 p-2 rounded hover:bg-white/5">
                            <span className="text-gray-500 whitespace-nowrap">
                              {new Date(log.timestamp).toLocaleTimeString()}
                            </span>
                            <Badge variant="outline" className={`${levelConfig.color} ${levelConfig.bg} text-xs shrink-0`}>
                              {log.level.toUpperCase()}
                            </Badge>
                            <span className="text-gray-300">{log.message}</span>
                            {log.metadata && (
                              <span className="text-gray-500 ml-auto">
                                {JSON.stringify(log.metadata)}
                              </span>
                            )}
                          </div>
                        );
                      })}
                    </div>
                  )}
                </ScrollArea>
              </CardContent>
            </Card>
          </TabsContent>

          {/* Metrics Tab */}
          <TabsContent value="metrics" className="mt-0">
            {metrics ? (
              <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
                  <CardHeader>
                    <CardTitle className="text-white">{isZh ? '请求速率' : 'Request Rate'}</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="h-64 flex items-end justify-between gap-2">
                      {mockMetricsHistory.map((m, i) => (
                        <div key={i} className="flex-1 flex flex-col items-center gap-2">
                          <motion.div
                            initial={{ height: 0 }}
                            animate={{ height: `${(m.requestsPerMinute / 150) * 100}%` }}
                            className="w-full bg-gradient-to-t from-blue-500/20 to-blue-500 rounded-t"
                          />
                          <span className="text-xs text-gray-500">{m.requestsPerMinute}</span>
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </Card>

                <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
                  <CardHeader>
                    <CardTitle className="text-white">{isZh ? '响应时间' : 'Response Time'}</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="h-64 flex items-end justify-between gap-2">
                      {mockMetricsHistory.map((m, i) => (
                        <div key={i} className="flex-1 flex flex-col items-center gap-2">
                          <motion.div
                            initial={{ height: 0 }}
                            animate={{ height: `${(m.responseTime / 1500) * 100}%` }}
                            className="w-full bg-gradient-to-t from-emerald-500/20 to-emerald-500 rounded-t"
                          />
                          <span className="text-xs text-gray-500">{m.responseTime}ms</span>
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </Card>
              </div>
            ) : (
              <div className="text-center py-20">
                <BarChart3 className="w-16 h-16 text-gray-600 mx-auto mb-4" />
                <p className="text-gray-400">{isZh ? TEXT.noMetrics.zh : TEXT.noMetrics.en}</p>
              </div>
            )}
          </TabsContent>

          {/* Code Tab */}
          <TabsContent value="code" className="mt-0">
            <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
              <CardHeader className="flex flex-row items-center justify-between">
                <CardTitle className="text-white flex items-center gap-2">
                  <Code2 className="w-5 h-5 text-purple-400" />
                  {isZh ? TEXT.code.zh : TEXT.code.en}
                </CardTitle>
                <div className="flex gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => navigation.push(`/console/ai-agents/${agent.id}/compile`)}
                    className="bg-slate-800/50 border-white/10"
                  >
                    <Code2 className="w-4 h-4 mr-2" />
                    {isZh ? TEXT.compile.zh : TEXT.compile.en}
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => navigation.push(`/console/ai-agents/${agent.id}/edit`)}
                    className="bg-slate-800/50 border-white/10"
                  >
                    <Settings className="w-4 h-4 mr-2" />
                    {isZh ? TEXT.edit.zh : TEXT.edit.en}
                  </Button>
                </div>
              </CardHeader>
              <CardContent>
                {agent.code ? (
                  <ScrollArea className="h-[500px] w-full rounded-md border border-white/10 bg-slate-950">
                    <pre className="p-4 text-sm font-mono text-gray-300">
                      <code>{agent.code}</code>
                    </pre>
                  </ScrollArea>
                ) : (
                  <div className="text-center py-20">
                    <FileCode className="w-16 h-16 text-gray-600 mx-auto mb-4" />
                    <p className="text-gray-400">{isZh ? TEXT.noCode.zh : TEXT.noCode.en}</p>
                    <Button
                      className="mt-4 bg-gradient-to-r from-blue-500 to-purple-500"
                      onClick={() => navigation.push(`/console/ai-agents/${agent.id}/edit`)}
                    >
                      <Code2 className="w-4 h-4 mr-2" />
                      {isZh ? '添加代码' : 'Add Code'}
                    </Button>
                  </div>
                )}
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}

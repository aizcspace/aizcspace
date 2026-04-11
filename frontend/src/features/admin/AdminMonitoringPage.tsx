import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { useLanguage } from '../../context/LanguageContext';
import { Activity, Server, BarChart3, AlertTriangle, LayoutDashboard, Search, RefreshCw, Filter, Download, Eye, ExternalLink, CheckCircle2, TrendingUp, Cpu, MemoryStick, HardDrive, Network } from 'lucide-react';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, AreaChart, Area, PieChart, Pie, Cell } from 'recharts';


export default function AdminMonitoringPage(){
  const { isZh } = useLanguage();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [logOpen, setLogOpen] = useState(false);
  const [traceOpen, setTraceOpen] = useState(false);
  const [alertOpen, setAlertOpen] = useState(false);
  const [currentLog, setCurrentLog] = useState<any>(null);
  const [currentTrace, setCurrentTrace] = useState<any>(null);
  const [currentAlert, setCurrentAlert] = useState<any>(null);

  // 获取KPI数据
  const { data: kpisData, isLoading: kpisLoading } = useQuery({
    queryKey: ['admin-monitoring-kpis'],
    queryFn: () => adminApi.monitoring.getKPIs(),
  });

  // 获取服务列表
  const { data: servicesData, isLoading: servicesLoading } = useQuery({
    queryKey: ['admin-monitoring-services'],
    queryFn: () => adminApi.monitoring.getServices(),
  });

  // 获取指标列表
  const { data: metricsData, isLoading: metricsLoading } = useQuery({
    queryKey: ['admin-monitoring-metrics-list'],
    queryFn: () => adminApi.monitoring.getMetricsList(),
  });

  // 获取日志
  const { data: logsData, isLoading: logsLoading } = useQuery({
    queryKey: ['admin-monitoring-logs', q],
    queryFn: () => adminApi.monitoring.getLogs({ limit: 50 }),
  });

  // 获取链路追踪
  const { data: tracesData, isLoading: tracesLoading } = useQuery({
    queryKey: ['admin-monitoring-traces'],
    queryFn: () => adminApi.monitoring.getTraces({ limit: 50 }),
  });

  // 获取告警
  const { data: alertsData, isLoading: alertsLoading } = useQuery({
    queryKey: ['admin-monitoring-alerts'],
    queryFn: () => adminApi.monitoring.getAlerts(),
  });

  // 格式化KPI数据
  const kpis = kpisData || [
    { label:isZh?'服务可用(%)':'Availability(%)', value:'99.9%', icon:Activity, color:'text-emerald-400', bgColor: 'from-emerald-500/20 to-green-500/20' },
    { label:isZh?'P95 延迟(ms)':'P95 Latency(ms)', value:'42ms', icon:BarChart3, color:'text-blue-400', bgColor: 'from-blue-500/20 to-cyan-500/20' },
    { label:isZh?'错误率(%)':'Error Rate(%)', value:'0.12%', icon:AlertTriangle, color:'text-amber-400', bgColor: 'from-amber-500/20 to-yellow-500/20' },
    { label:isZh?'活跃实例':'Active Pods', value:'47', icon:Server, color:'text-purple-400', bgColor: 'from-purple-500/20 to-pink-500/20' },
  ];

  const services = servicesData?.services || [];
  const metrics = metricsData?.metrics || [];
  const logs = logsData?.logs || [];
  const traces = tracesData?.traces || [];
  const alerts = alertsData?.alerts || [];

  if (error)   return (
    <div className="w-full px-6 py-8">
      <div className="text-center text-red-400 bg-red-500/10 border border-red-500/20 rounded-xl p-8">
        <AlertTriangle className="w-12 h-12 mx-auto mb-4 text-red-400" />
        <p className="text-lg">{error}</p>
      </div>
    </div>
  );

  return (
    <>
    <div className="min-h-screen bg-slate-950 p-6">
      <div className="w-full">
        {/* Header */}
        <div className="sticky top-0 z-30 bg-slate-950/80 supports-[backdrop-filter]:bg-slate-900/60 backdrop-blur-xl border-b border-white/10 flex items-center justify-between mb-6 py-4 px-2">
          <div>
            <div className="flex items-center gap-3 text-2xl font-bold text-white">
              <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
                <LayoutDashboard className="w-5 h-5 text-blue-400" />
              </div>
              {isZh?'监控与可观测性':'Monitoring & Observability'}
            </div>
            <div className="text-sm text-gray-400 mt-2 ml-13">{isZh?'服务/指标/日志/链路/告警/看板':'Services/Metrics/Logs/Traces/Alerts/Dashboards'}</div>
          </div>
          <div className="flex gap-3">
            <Button variant="outline" className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white">
              <Download className="w-4 h-4 mr-2" />{isZh?'导出':'Export'}
            </Button>
            <Button onClick={() => window.location.reload()} className="bg-blue-500 hover:bg-blue-600">
              <RefreshCw className="w-4 h-4 mr-2" />{isZh?'刷新':'Refresh'}
            </Button>
          </div>
        </div>

        {/* Toolbar */}
        <Card className="mb-6 bg-slate-900/50 border-white/10 backdrop-blur-sm">
          <CardContent className="p-4 flex items-center gap-4 flex-wrap">
            <div className="relative flex-1 max-w-md">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-10 bg-slate-950/50 border-white/10 text-white placeholder:text-gray-500 focus:border-blue-500/50" placeholder={isZh?'搜索服务/指标/日志关键字':'Search services/metrics/logs'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <Button variant="outline" className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white">
              <Filter className="w-4 h-4 mr-2" />{isZh?'筛选':'Filter'}
            </Button>
          </CardContent>
        </Card>

        {/* KPI Cards */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
          {kpisLoading ? (
            <div className="col-span-full flex items-center justify-center py-12">
              <RefreshCw className="w-6 h-6 animate-spin mr-3 text-blue-400" />
              <span className="text-gray-400">{isZh ? '加载中...' : 'Loading...'}</span>
            </div>
          ) : (
            kpis.map((k: any, i: number) => {
              const I = k.icon as any;
              return (
                <Card key={i} className="bg-slate-900/50 border-white/10 backdrop-blur-sm overflow-hidden group hover:bg-slate-800/50 transition-all duration-300">
                  <CardHeader className="pb-3">
                    <CardTitle className="text-sm flex items-center gap-2 text-gray-400">
                      <div className={`w-8 h-8 rounded-lg bg-gradient-to-br ${k.bgColor} flex items-center justify-center`}>
                        <I className={`w-4 h-4 ${k.color}`} />
                      </div>
                      {k.label || k.name}
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="text-3xl font-bold text-white">{k.value || k.value || '--'}</div>
                    <div className="text-xs text-gray-500 mt-1 flex items-center gap-1">
                      <TrendingUp className="w-3 h-3 text-emerald-400" />
                      <span className="text-emerald-400">+2.4%</span> vs last hour
                    </div>
                  </CardContent>
                </Card>
              );
            })
          )}
        </div>

        {/* Charts Row */}
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-6">
          {/* Main Chart */}
          <Card className="lg:col-span-2 bg-slate-900/50 border-white/10 backdrop-blur-sm">
            <CardHeader>
              <CardTitle className="text-white flex items-center gap-2">
                <Activity className="w-5 h-5 text-blue-400" />
                {isZh ? '系统资源趋势' : 'System Resource Trends'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="h-[300px]">
                {metricsData?.chartData?.length ? (
                  <ResponsiveContainer width="100%" height="100%">
                    <AreaChart data={metricsData.chartData}>
                      <defs>
                        <linearGradient id="colorCpu" x1="0" y1="0" x2="0" y2="1">
                          <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.3}/>
                          <stop offset="95%" stopColor="#3b82f6" stopOpacity={0}/>
                        </linearGradient>
                        <linearGradient id="colorMemory" x1="0" y1="0" x2="0" y2="1">
                          <stop offset="5%" stopColor="#8b5cf6" stopOpacity={0.3}/>
                          <stop offset="95%" stopColor="#8b5cf6" stopOpacity={0}/>
                        </linearGradient>
                      </defs>
                      <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
                      <XAxis dataKey="time" stroke="#9ca3af" />
                      <YAxis stroke="#9ca3af" />
                      <Tooltip
                        contentStyle={{ backgroundColor: '#1e293b', border: '1px solid #374151', borderRadius: '8px' }}
                        labelStyle={{ color: '#f3f4f6' }}
                      />
                      <Area type="monotone" dataKey="cpu" stroke="#3b82f6" fillOpacity={1} fill="url(#colorCpu)" name="CPU" />
                      <Area type="monotone" dataKey="memory" stroke="#8b5cf6" fillOpacity={1} fill="url(#colorMemory)" name="Memory" />
                      <Line type="monotone" dataKey="network" stroke="#10b981" name="Network" />
                    </AreaChart>
                  </ResponsiveContainer>
                ) : (
                  <div className="h-full flex items-center justify-center text-gray-400 text-sm">
                    {isZh ? '暂无趋势数据' : 'No trend data'}
                  </div>
                )}
              </div>
            </CardContent>
          </Card>

          {/* Service Health Pie Chart */}
          <Card className="bg-slate-900/50 border-white/10 backdrop-blur-sm">
            <CardHeader>
              <CardTitle className="text-white flex items-center gap-2">
                <Server className="w-5 h-5 text-emerald-400" />
                {isZh ? '服务健康度' : 'Service Health'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="h-[300px]">
                {servicesData?.healthDistribution?.length ? (
                  <ResponsiveContainer width="100%" height="100%">
                    <PieChart>
                      <Pie
                        data={servicesData.healthDistribution}
                        cx="50%"
                        cy="50%"
                        innerRadius={60}
                        outerRadius={100}
                        paddingAngle={5}
                        dataKey="value"
                      >
                        {servicesData.healthDistribution.map((entry: any, index: number) => (
                          <Cell key={`cell-${index}`} fill={entry.color} />
                        ))}
                      </Pie>
                      <Tooltip
                        contentStyle={{ backgroundColor: '#1e293b', border: '1px solid #374151', borderRadius: '8px' }}
                        labelStyle={{ color: '#f3f4f6' }}
                      />
                    </PieChart>
                  </ResponsiveContainer>
                ) : (
                  <div className="h-full flex items-center justify-center text-gray-400 text-sm">
                    {isZh ? '暂无服务健康数据' : 'No health data'}
                  </div>
                )}
              </div>
              {servicesData?.healthDistribution?.length ? (
                <div className="flex flex-wrap justify-center gap-2 mt-4">
                  {servicesData.healthDistribution.map((service: any, idx: number) => (
                    <div key={idx} className="flex items-center gap-1 text-xs">
                      <div className="w-2 h-2 rounded-full" style={{ backgroundColor: service.color }} />
                      <span className="text-gray-400">{service.name}</span>
                    </div>
                  ))}
                </div>
              ) : null}
            </CardContent>
          </Card>
        </div>

        {/* Tabs */}
        <Card className="bg-slate-900/50 border-white/10 backdrop-blur-sm">
          <CardContent className="p-6">
            <Tabs defaultValue="overview" className="w-full">
              <TabsList className="grid grid-cols-7 bg-slate-950/50 border border-white/10 p-1">
                <TabsTrigger value="overview" className="data-[state=active]:bg-blue-500/20 data-[state=active]:text-blue-400">{isZh?'概览':'Overview'}</TabsTrigger>
                <TabsTrigger value="services" className="data-[state=active]:bg-blue-500/20 data-[state=active]:text-blue-400">{isZh?'服务':'Services'}<Badge variant="outline" className="ml-2 bg-slate-800/50">{services.length}</Badge></TabsTrigger>
                <TabsTrigger value="metrics" className="data-[state=active]:bg-blue-500/20 data-[state=active]:text-blue-400">{isZh?'指标':'Metrics'}<Badge variant="outline" className="ml-2 bg-slate-800/50">{metrics.length}</Badge></TabsTrigger>
                <TabsTrigger value="logs" className="data-[state=active]:bg-blue-500/20 data-[state=active]:text-blue-400">{isZh?'日志':'Logs'}<Badge variant="outline" className="ml-2 bg-slate-800/50">{logs.length}</Badge></TabsTrigger>
                <TabsTrigger value="traces" className="data-[state=active]:bg-blue-500/20 data-[state=active]:text-blue-400">{isZh?'链路':'Traces'}<Badge variant="outline" className="ml-2 bg-slate-800/50">{traces.length}</Badge></TabsTrigger>
                <TabsTrigger value="alerts" className="data-[state=active]:bg-blue-500/20 data-[state=active]:text-blue-400">{isZh?'告警':'Alerts'}<Badge variant="outline" className="ml-2 bg-slate-800/50">{alerts.length}</Badge></TabsTrigger>
                <TabsTrigger value="dashboards" className="data-[state=active]:bg-blue-500/20 data-[state=active]:text-blue-400">{isZh?'看板':'Dashboards'}</TabsTrigger>
              </TabsList>

              <TabsContent value="overview" className="mt-6 space-y-6">
                <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                  <Card className="bg-slate-950/30 border-white/5">
                    <CardHeader className="pb-2">
                      <CardTitle className="text-sm text-gray-400 flex items-center gap-2">
                        <AlertTriangle className="w-4 h-4 text-red-400" />
                        {isZh?'Top 错误服务':'Top error services'}
                      </CardTitle>
                    </CardHeader>
                    <CardContent className="h-32 flex items-center justify-center">
                      {servicesLoading ? (
                        <div className="text-gray-400 text-sm">{isZh ? '加载中...' : 'Loading...'}</div>
                      ) : services.length > 0 ? (
                        <div className="text-center">
                          <div className="text-2xl font-bold text-white">
                            {(() => {
                              const sorted = [...services].sort((a: any, b: any) => {
                                const parse = (v: any) => parseFloat(String(v?.errorRate || v?.err || '0').replace('%', '')) || 0;
                                return parse(b) - parse(a);
                              });
                              return sorted[0]?.name || sorted[0]?.service || '-';
                            })()}
                          </div>
                          <div className="text-sm text-red-400">
                            {(() => {
                              const sorted = [...services].sort((a: any, b: any) => {
                                const parse = (v: any) => parseFloat(String(v?.errorRate || v?.err || '0').replace('%', '')) || 0;
                                return parse(b) - parse(a);
                              });
                              return sorted[0]?.errorRate || sorted[0]?.err || '-';
                            })()} error rate
                          </div>
                        </div>
                      ) : (
                        <div className="text-gray-400 text-sm">{isZh ? '暂无数据' : 'No data'}</div>
                      )}
                    </CardContent>
                  </Card>
                  <Card className="bg-slate-950/30 border-white/5">
                    <CardHeader className="pb-2">
                      <CardTitle className="text-sm text-gray-400 flex items-center gap-2">
                        <BarChart3 className="w-4 h-4 text-amber-400" />
                        {isZh?'慢接口':'Slow endpoints'}
                      </CardTitle>
                    </CardHeader>
                    <CardContent className="h-32 flex items-center justify-center">
                      {metricsLoading ? (
                        <div className="text-gray-400 text-sm">{isZh ? '加载中...' : 'Loading...'}</div>
                      ) : metrics.length > 0 ? (
                        <div className="text-center">
                          <div className="text-2xl font-bold text-white">
                            {(() => {
                              const latency = metrics.find((m: any) => (m.name || m.metric)?.toLowerCase().includes('latency') || (m.name || m.metric)?.includes('响应时间'));
                              return latency ? (latency.recent || latency.value || '-') : '-';
                            })()}
                          </div>
                          <div className="text-sm text-amber-400">
                            {isZh ? '平均延迟' : 'Avg latency'}
                          </div>
                        </div>
                      ) : (
                        <div className="text-gray-400 text-sm">{isZh ? '暂无数据' : 'No data'}</div>
                      )}
                    </CardContent>
                  </Card>
                  <Card className="bg-slate-950/30 border-white/5">
                    <CardHeader className="pb-2">
                      <CardTitle className="text-sm text-gray-400 flex items-center gap-2">
                        <Cpu className="w-4 h-4 text-purple-400" />
                        {isZh?'资源热点':'Resource hot spots'}
                      </CardTitle>
                    </CardHeader>
                    <CardContent className="h-32 flex items-center justify-center">
                      {metricsLoading ? (
                        <div className="text-gray-400 text-sm">{isZh ? '加载中...' : 'Loading...'}</div>
                      ) : metrics.length > 0 ? (
                        <div className="text-center">
                          <div className="text-2xl font-bold text-white">
                            {(() => {
                              const cpu = metrics.find((m: any) => (m.name || m.metric)?.toLowerCase().includes('cpu'));
                              return cpu ? (cpu.recent || cpu.value || '-') : '-';
                            })()}
                          </div>
                          <div className="text-sm text-purple-400">
                            {isZh ? 'CPU 使用率' : 'CPU usage'}
                          </div>
                        </div>
                      ) : (
                        <div className="text-gray-400 text-sm">{isZh ? '暂无数据' : 'No data'}</div>
                      )}
                    </CardContent>
                  </Card>
                </div>
              </TabsContent>

              <TabsContent value="services" className="mt-6">
                <div className="overflow-x-auto">
                  {servicesLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : services.length === 0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">{isZh ? '暂无服务' : 'No services'}</div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-slate-950">
                        <tr className="text-gray-400 border-b border-white/10">
                          <th className="py-3 text-left font-medium">Service</th>
                          <th className="py-3 text-left font-medium">NS</th>
                          <th className="py-3 text-left font-medium">Status</th>
                          <th className="py-3 text-left font-medium">Pods</th>
                          <th className="py-3 text-left font-medium">P95</th>
                          <th className="py-3 text-left font-medium">Error</th>
                        </tr>
                      </thead>
                      <tbody>
                        {services.map((s: any) => (
                          <tr key={s.name || s.id} className="border-b border-white/5 last:border-0 hover:bg-white/5 transition-colors">
                            <td className="py-3 text-white font-medium">{s.name || s.service}</td>
                            <td className="py-3 text-gray-400">{s.namespace || s.ns || '-'}</td>
                            <td className="py-3">
                              <Badge variant={s.status === 'healthy' ? 'default' : 'outline'} className={s.status === 'degraded' ? 'text-amber-400 border-amber-400/30 bg-amber-400/10' : s.status === 'healthy' ? 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30' : ''}>
                                {s.status || 'unknown'}
                              </Badge>
                            </td>
                            <td className="py-3 text-gray-300">{s.pods || s.podCount || '-'}</td>
                            <td className="py-3 text-gray-300">{s.p95 || s.latencyP95 || '-'}</td>
                            <td className="py-3 text-gray-300">{s.errorRate || s.err || '-'}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="metrics" className="mt-6">
                <div className="overflow-x-auto">
                  {metricsLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : metrics.length === 0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">{isZh ? '暂无指标' : 'No metrics'}</div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-slate-950">
                        <tr className="text-gray-400 border-b border-white/10">
                          <th className="py-3 text-left font-medium">Metric</th>
                          <th className="py-3 text-left font-medium">Unit</th>
                          <th className="py-3 text-left font-medium">Recent</th>
                          <th className="py-3 text-left font-medium">Trend</th>
                        </tr>
                      </thead>
                      <tbody>
                        {metrics.map((m: any) => (
                          <tr key={m.name || m.metric} className="border-b border-white/5 last:border-0 hover:bg-white/5 transition-colors">
                            <td className="py-3 text-white">{m.name || m.metric}</td>
                            <td className="py-3 text-gray-400">{m.unit || '-'}</td>
                            <td className="py-3 text-gray-300">{m.recent || m.value || '-'}</td>
                            <td className="py-3">
                              <span className={m.trend?.startsWith('+') ? 'text-emerald-400' : m.trend?.startsWith('-') ? 'text-red-400' : 'text-gray-400'}>
                                {m.trend || '-'}
                              </span>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="logs" className="mt-6">
                <div className="overflow-x-auto">
                  {logsLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : logs.length === 0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">{isZh ? '暂无日志' : 'No logs'}</div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-slate-950">
                        <tr className="text-gray-400 border-b border-white/10">
                          <th className="py-3 text-left font-medium">Time</th>
                          <th className="py-3 text-left font-medium">Service</th>
                          <th className="py-3 text-left font-medium">Level</th>
                          <th className="py-3 text-left font-medium">Message</th>
                          <th className="py-3 text-left font-medium">{isZh ? '操作' : 'Actions'}</th>
                        </tr>
                      </thead>
                      <tbody>
                        {logs.map((l: any, i: number) => (
                          <tr key={i} className="border-b border-white/5 last:border-0 hover:bg-white/5 transition-colors">
                            <td className="py-3 text-gray-400 text-xs">{l.timestamp || l.t || l.time || '-'}</td>
                            <td className="py-3 text-gray-300">{l.service || l.svc || '-'}</td>
                            <td className="py-3">
                              <Badge variant="outline" className={
                                l.level === 'ERROR' ? 'text-red-400 border-red-400/30 bg-red-400/10' :
                                l.level === 'WARN' ? 'text-amber-400 border-amber-400/30 bg-amber-400/10' :
                                'text-emerald-400 border-emerald-400/30 bg-emerald-400/10'
                              }>
                                {l.level || l.lvl || '-'}
                              </Badge>
                            </td>
                            <td className="py-3 text-xs text-gray-300 truncate max-w-[520px]">{l.message || l.msg || '-'}</td>
                            <td className="py-3">
                              <Button size="sm" variant="outline" className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white" onClick={() => { setCurrentLog(l); setLogOpen(true); }}>
                                <Eye className="w-4 h-4 mr-1" />
                                {isZh ? '查看' : 'View'}
                              </Button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="traces" className="mt-6">
                <div className="overflow-x-auto">
                  {tracesLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : traces.length === 0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">{isZh ? '暂无链路' : 'No traces'}</div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-slate-950">
                        <tr className="text-gray-400 border-b border-white/10">
                          <th className="py-3 text-left font-medium">Trace ID</th>
                          <th className="py-3 text-left font-medium">Root</th>
                          <th className="py-3 text-left font-medium">Duration</th>
                          <th className="py-3 text-left font-medium">Path</th>
                          <th className="py-3 text-left font-medium">Status</th>
                          <th className="py-3 text-left font-medium">{isZh ? '操作' : 'Actions'}</th>
                        </tr>
                      </thead>
                      <tbody>
                        {traces.map((t: any) => (
                          <tr key={t.id || t.traceId} className="border-b border-white/5 last:border-0 hover:bg-white/5 transition-colors">
                            <td className="py-3 text-gray-300 font-mono text-xs">{t.id || t.traceId}</td>
                            <td className="py-3 text-white">{t.root || t.operation || '-'}</td>
                            <td className="py-3 text-gray-300">{t.duration || t.dur || '-'}</td>
                            <td className="py-3 text-xs text-gray-400">{t.path || t.svc || t.servicePath || '-'}</td>
                            <td className="py-3">
                              <Badge variant={t.status === 'ok' || t.status === 'success' ? 'default' : 'outline'} className={
                                t.status === 'ok' || t.status === 'success' ? 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30' :
                                t.status === 'slow' ? 'bg-amber-500/20 text-amber-400 border-amber-500/30' :
                                'bg-red-500/20 text-red-400 border-red-500/30'
                              }>
                                {t.status || 'unknown'}
                              </Badge>
                            </td>
                            <td className="py-3 space-x-2">
                              <Button size="sm" variant="outline" className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white" onClick={() => { setCurrentTrace(t); setTraceOpen(true); }}>
                                <Eye className="w-4 h-4 mr-1" />
                                {isZh ? '查看' : 'View'}
                              </Button>
                              {t.id && (
                                <Button size="sm" variant="outline" className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white" onClick={() => window.open(`https://grafana.example/traces/${t.id}`, '_blank')}>
                                  <ExternalLink className="w-4 h-4 mr-1" />
                                  Grafana
                                </Button>
                              )}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="alerts" className="mt-6">
                <div className="overflow-x-auto">
                  {alertsLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : alerts.length === 0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-400 text-sm">{isZh ? '暂无告警' : 'No alerts'}</div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-slate-950">
                        <tr className="text-gray-400 border-b border-white/10">
                          <th className="py-3 text-left font-medium">ID</th>
                          <th className="py-3 text-left font-medium">Severity</th>
                          <th className="py-3 text-left font-medium">Title</th>
                          <th className="py-3 text-left font-medium">Since</th>
                          <th className="py-3 text-left font-medium">Status</th>
                          <th className="py-3 text-left font-medium">{isZh ? '操作' : 'Actions'}</th>
                        </tr>
                      </thead>
                      <tbody>
                        {alerts.map((a: any) => (
                          <tr key={a.id || a.alertId} className="border-b border-white/5 last:border-0 hover:bg-white/5 transition-colors">
                            <td className="py-3 text-gray-400 font-mono text-xs">{a.id || a.alertId}</td>
                            <td className="py-3">
                              <Badge variant="outline" className={
                                a.severity === 'critical' ? 'text-red-400 border-red-400/30 bg-red-400/10' :
                                a.severity === 'warning' ? 'text-amber-400 border-amber-400/30 bg-amber-400/10' :
                                'text-blue-400 border-blue-400/30 bg-blue-400/10'
                              }>
                                {a.severity || a.sev || '-'}
                              </Badge>
                            </td>
                            <td className="py-3 text-white">{a.title || a.name || '-'}</td>
                            <td className="py-3 text-gray-400 text-xs">{a.since || a.startsAt || a.createdAt || '-'}</td>
                            <td className="py-3">
                              <Badge variant={a.status === 'firing' ? 'default' : 'outline'} className={a.status === 'resolved' ? 'text-emerald-400 border-emerald-400/30 bg-emerald-400/10' : a.status === 'firing' ? 'bg-red-500/20 text-red-400 border-red-500/30' : ''}>
                                {a.status || 'unknown'}
                              </Badge>
                            </td>
                            <td className="py-3 space-x-2">
                              <Button size="sm" variant="outline" className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white" onClick={() => { setCurrentAlert({ ...a, op: 'ack' }); setAlertOpen(true); }}>
                                {isZh ? '确认' : 'Ack'}
                              </Button>
                              <Button size="sm" variant="outline" className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white" onClick={() => { setCurrentAlert({ ...a, op: 'assign' }); setAlertOpen(true); }}>
                                {isZh ? '指派' : 'Assign'}
                              </Button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="dashboards" className="mt-6">
                <div className="h-64 bg-slate-950/30 border border-white/5 rounded-xl flex flex-col items-center justify-center text-gray-400">
                  <BarChart3 className="w-12 h-12 mb-4 opacity-50" />
                  <p className="text-lg">{isZh?'Grafana/看板集成':'Grafana/Dashboards Integration'}</p>
                  <p className="text-sm text-gray-500 mt-2">{isZh?'即将推出':'Coming soon'}</p>
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>
    </div>
    {/* 日志详情弹窗 */}
    <Dialog open={logOpen} onOpenChange={setLogOpen}>
      <DialogContent className="max-w-2xl bg-slate-900 border-white/10 text-white">
        <div className="text-lg font-semibold mb-4 flex items-center gap-2">
          <Eye className="w-5 h-5 text-blue-400" />
          {isZh?'日志详情':'Log Detail'}
        </div>
        <div className="text-sm text-gray-300 bg-slate-950/50 rounded-lg p-4 border border-white/5">
          <pre className="whitespace-pre-wrap">{currentLog ? JSON.stringify(currentLog, null, 2) : '-'}</pre>
        </div>
        <div className="text-xs text-gray-500 mt-4">{isZh?'可对接 Loki 查询链接':'Wire to Loki query link'}</div>
      </DialogContent>
    </Dialog>
    {/* 链路详情弹窗 */}
    <Dialog open={traceOpen} onOpenChange={setTraceOpen}>
      <DialogContent className="max-w-2xl bg-slate-900 border-white/10 text-white">
        <div className="text-lg font-semibold mb-4 flex items-center gap-2">
          <Activity className="w-5 h-5 text-purple-400" />
          {isZh?'链路详情':'Trace Detail'}
        </div>
        <div className="text-sm text-gray-300 bg-slate-950/50 rounded-lg p-4 border border-white/5">
          <pre className="whitespace-pre-wrap">{currentTrace ? JSON.stringify(currentTrace, null, 2) : '-'}</pre>
        </div>
        <div className="text-xs text-gray-500 mt-4">{isZh?'可对接 Tempo/JAEGER 链路可视化':'Wire to Tempo/Jaeger visualization'}</div>
      </DialogContent>
    </Dialog>
    {/* 告警操作弹窗 */}
    <Dialog open={alertOpen} onOpenChange={setAlertOpen}>
      <DialogContent className="max-w-md bg-slate-900 border-white/10 text-white">
        <div className="text-lg font-semibold mb-4 flex items-center gap-2">
          <CheckCircle2 className="w-5 h-5 text-emerald-400" />
          {currentAlert?.op==='assign' ? (isZh?'指派告警':'Assign Alert') : (isZh?'确认告警':'Acknowledge')}
        </div>
        <div className="text-sm text-gray-300 mb-4 bg-slate-950/50 rounded-lg p-3 border border-white/5">{currentAlert ? `${currentAlert.id} · ${currentAlert.title}` : '-'}</div>
        {currentAlert?.op==='assign' && (
          <div className="text-sm mb-4">
            <label className="text-gray-400 text-sm mb-2 block">{isZh?'指派给':'Assign to'}</label>
            <Input placeholder="oncall@team" className="bg-slate-950/50 border-white/10 text-white placeholder:text-gray-500" />
          </div>
        )}
        <div className="flex justify-end gap-3">
          <Button variant="outline" className="bg-white/5 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white" onClick={()=>setAlertOpen(false)}>{isZh?'取消':'Cancel'}</Button>
          <Button onClick={()=>setAlertOpen(false)} className="bg-blue-500 hover:bg-blue-600">
            <CheckCircle2 className="w-4 h-4 mr-2" />{isZh?'确定':'Confirm'}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
    </>
  );
}



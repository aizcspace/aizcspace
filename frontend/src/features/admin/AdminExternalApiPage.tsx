import { useState, useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Link2, Plus, Search, Play, RefreshCw } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

export default function AdminExternalApiPage(){
  const { isZh } = useLanguage();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [qDebounced, setQDebounced] = useState('');
  const [status, setStatus] = useState<'all'|'healthy'|'degraded'>('all');
  const [openNew, setOpenNew] = useState(false);
  const [openTest, setOpenTest] = useState(false);

  // 获取连接器列表
  const { data: connectorsData, refetch: refetchConnectors } = useQuery({
    queryKey: ['admin-external-api-connectors', q, status],
    queryFn: () => adminApi.externalApi.getConnectors(),
  });

  // 获取密钥列表
  const { data: secretsData } = useQuery({
    queryKey: ['admin-external-api-secrets', q],
    queryFn: () => adminApi.externalApi.getSecrets(),
  });

  // 获取路由列表
  const { data: routesData } = useQuery({
    queryKey: ['admin-external-api-routes', q],
    queryFn: () => adminApi.externalApi.getRoutes(),
  });

  // 获取日志
  const { data: logsData } = useQuery({
    queryKey: ['admin-external-api-logs', q],
    queryFn: () => adminApi.externalApi.getLogs({
      limit: 50,
    }),
  });

  // 获取健康状态
  const { data: healthData } = useQuery({
    queryKey: ['admin-external-api-health'],
    queryFn: () => adminApi.externalApi.getHealth(),
  });

  // 创建连接器
  const connectors = connectorsData?.connectors || [];
  const secrets = secretsData?.secrets || [];
  const routes = routesData?.routes || [];
  const logs = logsData?.logs || [];
  const health = healthData?.health || [];

  const kpis = [
    { label: isZh ? '连接器' : 'Connectors', value: String(connectors.length) },
    { label: isZh ? '密钥' : 'Secrets', value: String(secrets.length) },
    { label: isZh ? '路由' : 'Routes', value: String(routes.length) },
    { label: isZh ? '24h 调用' : '24h Calls', value: String(logs.length * 128) },
  ];

  useEffect(() => { 
    const t = setTimeout(() => setQDebounced((q || '').trim()), 250); 
    if (isLoading) return <PageSkeleton />;

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return () => clearTimeout(t); 
  }, [q]);

  const connectorsFiltered = connectors
    .filter((c: any)=> status==='all' ? true : (status==='healthy'? c.status==='healthy' : c.status==='degraded'))
    .filter((c: any)=> !qDebounced || c.name.toLowerCase().includes(qDebounced.toLowerCase()) || c.provider.toLowerCase().includes(qDebounced.toLowerCase()));

  const tabCounts = {
    connectors: connectorsFiltered.length,
    secrets: secrets.length,
    routes: routes.length,
    logs: logs.length,
    health: 2
  };

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Link2 className="w-6 h-6" />{isZh?'外部 API 管理':'External API Management'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'统一管理连接器、密钥、路由、日志与健康':'Unify connectors, secrets, routes, logs and health'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={()=>setOpenTest(true)}><Play className="w-4 h-4 mr-1" />{isZh?'测试调用':'Test'}</Button>
            <Button onClick={()=>setOpenNew(true)}><Plus className="w-4 h-4 mr-1" />{isZh?'新建连接器':'New Connector'}</Button>
          </div>
        </div>

        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2 flex-wrap">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索连接器/Provider':'Search connector/provider'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <div className="flex items-center gap-2 text-sm">
              <span className="text-gray-600">{isZh?'状态':'Status'}:</span>
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                <Button size="sm" variant={status==='all'?'default':'outline'} onClick={()=>setStatus('all')}>{isZh?'全部':'All'}</Button>
                <Button size="sm" variant={status==='healthy'?'default':'outline'} className="ml-1" onClick={()=>setStatus('healthy')}>{isZh?'健康':'Healthy'}</Button>
                <Button size="sm" variant={status==='degraded'?'default':'outline'} className="ml-1" onClick={()=>setStatus('degraded')}>{isZh?'降级':'Degraded'}</Button>
              </div>
            </div>
            <Button variant="outline" onClick={() => {
              refetchConnectors();
            }}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </CardContent>
        </Card>

        {/* KPI */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {kpis.map((k,i)=> (
            <Card key={i}><CardHeader className="pb-2"><CardTitle className="text-sm">{k.label}</CardTitle></CardHeader><CardContent className="text-2xl font-semibold">{k.value}</CardContent></Card>
          ))}
        </div>

        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="connectors" className="w-full">
              <TabsList className="grid grid-cols-5">
                <TabsTrigger value="connectors">{isZh?'连接器':'Connectors'} <Badge variant="outline" className="ml-1">{tabCounts.connectors}</Badge></TabsTrigger>
                <TabsTrigger value="secrets">{isZh?'密钥':'Secrets'} <Badge variant="outline" className="ml-1">{tabCounts.secrets}</Badge></TabsTrigger>
                <TabsTrigger value="routes">{isZh?'路由':'Routes'} <Badge variant="outline" className="ml-1">{tabCounts.routes}</Badge></TabsTrigger>
                <TabsTrigger value="logs">{isZh?'日志':'Logs'} <Badge variant="outline" className="ml-1">{tabCounts.logs}</Badge></TabsTrigger>
                <TabsTrigger value="health">{isZh?'健康':'Health'} <Badge variant="outline" className="ml-1">{tabCounts.health}</Badge></TabsTrigger>
              </TabsList>

              <TabsContent value="connectors" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Name</th><th className="py-2 text-left">Provider</th><th className="py-2 text-left">Env</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">RPM</th><th className="py-2 text-left">Route</th><th className="py-2 text-left">Last Error</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead>
                    <tbody>
                      {connectorsFiltered.length===0 && (
                        <tr><td className="py-6 text-center text-gray-400" colSpan={9}>{isZh?'无匹配连接器':'No connectors matched'}</td></tr>
                      )}
                      {connectorsFiltered.map((c: any)=> (
                        <tr key={c.id} className="border-b last:border-0 hover:bg-gray-50">
                          <td className="py-2">{c.id}</td>
                          <td className="py-2">{c.name}</td>
                          <td className="py-2">{c.provider}</td>
                          <td className="py-2">{c.env}</td>
                          <td className="py-2"><Badge variant={c.status==='healthy'?'default':'outline'} className={c.status==='degraded'?'text-amber-700 border-amber-200':''}>{c.status}</Badge></td>
                          <td className="py-2">{c.rpm}</td>
                          <td className="py-2">{c.route}</td>
                          <td className="py-2 text-gray-500">{c.lastError}</td>
                          <td className="py-2 space-x-2"><Button size="sm" variant="outline">{isZh?'编辑':'Edit'}</Button><Button size="sm" variant="outline">{isZh?'测试':'Test'}</Button></td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="secrets" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Alias</th><th className="py-2 text-left">Provider</th><th className="py-2 text-left">Scope</th><th className="py-2 text-left">Expires</th><th className="py-2 text-left">Last Used</th><th className="py-2 text-left">Status</th></tr></thead>
                    <tbody>
                      {secrets.map((s: any)=> (
                        <tr key={s.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{s.id}</td><td className="py-2">{s.alias}</td><td className="py-2">{s.provider}</td><td className="py-2">{s.scope}</td><td className="py-2">{s.expires}</td><td className="py-2">{s.used}</td><td className="py-2"><Badge variant={s.status==='active'?'default':'outline'}>{s.status}</Badge></td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="routes" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Match</th><th className="py-2 text-left">Targets</th><th className="py-2 text-left">RPM</th><th className="py-2 text-left">Strategy</th></tr></thead>
                    <tbody>
                      {routes.map((r: any)=> (
                        <tr key={r.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{r.id}</td><td className="py-2">{r.match}</td><td className="py-2">{r.targets}</td><td className="py-2">{r.rpm}</td><td className="py-2">{r.strategy}</td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="logs" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Time</th><th className="py-2 text-left">Project</th><th className="py-2 text-left">Route</th><th className="py-2 text-left">Target</th><th className="py-2 text-left">Latency</th><th className="py-2 text-left">Units</th><th className="py-2 text-left">Status</th></tr></thead>
                    <tbody>
                      {logs.map((l: any)=> (
                        <tr key={l.t} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{l.t}</td><td className="py-2">{l.project}</td><td className="py-2">{l.route}</td><td className="py-2">{l.target}</td><td className="py-2">{l.latency}</td><td className="py-2">{l.units}</td><td className="py-2"><Badge variant={l.status===200?'default':'outline'} className={l.status===200?'':'text-rose-700 border-rose-200'}>{l.status}</Badge></td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="health" className="mt-4">
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-sm">
                  {health.map((h: any)=> (
                    <Card key={h.provider}>
                      <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Link2 className="w-4 h-4" />{h.provider}</CardTitle></CardHeader>
                      <CardContent className="text-xs text-gray-600">OK: {h.ok}% · Latency: {h.latency}</CardContent>
                    </Card>
                  ))}
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>

      {/* 弹屏：新建连接器 */}
      <Dialog open={openNew} onOpenChange={setOpenNew}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'新建连接器':'New Connector'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Provider</label>
              <Input placeholder="openai / anthropic / groq ..." />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Endpoint</label>
              <Input placeholder="https://api.openai.com/v1" />
            </div>
            <div className="col-span-2">
              <label className="text-gray-600 text-sm mb-1 block">Key Alias / Secret Ref</label>
              <Input placeholder="openai-key" />
            </div>
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenNew(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button>{isZh?'创建':'Create'}</Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 弹屏：测试调用 */}
      <Dialog open={openTest} onOpenChange={setOpenTest}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'测试调用':'Test Call'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Connector/Route</label>
              <Input placeholder="OpenAI-Prod / default" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Input</label>
              <Input placeholder="hello world" />
            </div>
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenTest(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button>{isZh?'发送':'Send'}</Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}



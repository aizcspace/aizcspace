import { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Cpu, Layers, Search, Plus, Filter, Play } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

export default function AdminModelsPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [debouncedQ, setDebouncedQ] = useState('');
  const [openTest, setOpenTest] = useState(false);
  const [openCreate, setOpenCreate] = useState(false);
  const [typeFilter, setTypeFilter] = useState<'all'|'chat'|'embed'|'image'|'audio'|'tool'>('all');
  const [createDraft, setCreateDraft] = useState<any>({ id:'', provider:'', type:'chat', context:'128k', rpm:300, tpm:1e6, price:'' });

  // 获取Providers
  const { data: providersData } = useQuery({
    queryKey: ['admin-models-providers'],
    queryFn: () => adminApi.models.getProviders(),
  });

  // 获取模型列表
  const { data: modelsData } = useQuery({
    queryKey: ['admin-models-models'],
    queryFn: () => adminApi.models.getModels(),
  });

  // 获取路由列表
  const { data: routesData } = useQuery({
    queryKey: ['admin-models-routes'],
    queryFn: () => adminApi.models.getRoutes(),
  });

  // 获取密钥列表
  const { data: keysData } = useQuery({
    queryKey: ['admin-models-keys'],
    queryFn: () => adminApi.models.getKeys(),
  });

  // 获取调用日志
  const { data: logsData } = useQuery({
    queryKey: ['admin-models-logs'],
    queryFn: () => adminApi.models.getLogs({ limit: 50 }),
  });

  // 创建路由
  useMutation({
    mutationFn: (route: any) => adminApi.models.createRoute(route),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-models-routes'] });
      setOpenCreate(false);
    },
  });

  // 测试调用
  useMutation({
    mutationFn: (request: any) => adminApi.models.testCall(request),
  });

  const providers = providersData?.providers || [];
  const models = modelsData?.models || [];
  const routes = routesData?.routes || [];
  const keys = keysData?.keys || [];
  const logs = logsData?.logs || [];

  useEffect(() => {
    const t = setTimeout(() => setDebouncedQ(q), 300);
    return () => clearTimeout(t);
  }, [q]);

  if (isLoading) return <PageSkeleton />;

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  const filteredModels = models
    .filter((m: any) => typeFilter === 'all' ? true : m.type === typeFilter)
    .filter((m: any) => !debouncedQ || m.id?.includes(debouncedQ) || m.provider?.includes(debouncedQ));

  const counts = {
    providers: providers.length,
    models: models.length,
    routes: routes.length,
    keys: keys.length,
    logs: logs.length
  };

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        <div className="flex items-center justify-between mb-4">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Cpu className="w-6 h-6" />{isZh?'模型与路由 (LiteLLM)':'Models & Routing (LiteLLM)'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'统一管理 Provider、模型、路由、密钥、调用日志':'Manage providers, models, routes, keys and logs via LiteLLM'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={()=>setOpenTest(true)}><Play className="w-4 h-4 mr-1" />{isZh?'测试调用':'Test Call'}</Button>
            <Button onClick={()=>setOpenCreate(true)}><Plus className="w-4 h-4 mr-1" />{isZh?'新增模型':'New Model'}</Button>
          </div>
        </div>

        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2 flex-wrap">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索模型/Provider':'Search model/provider'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <div className="flex items-center gap-2 text-sm">
              <span className="text-gray-600"><Filter className="w-4 h-4 inline mr-1" />{isZh?'类型':'Type'}:</span>
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                {(['all','chat','embed','image','audio','tool'] as const).map(t=> (
                  <Button key={t} size="sm" variant={typeFilter===t?'default':'outline'} className={t==='all'?'':'ml-1'} onClick={()=>setTypeFilter(t)}>{t}</Button>
                ))}
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="providers" className="w-full">
              <TabsList className="grid grid-cols-5">
                <TabsTrigger value="providers">{isZh?'Providers':'Providers'} <Badge variant="outline" className="ml-1">{counts.providers}</Badge></TabsTrigger>
                <TabsTrigger value="models">{isZh?'模型':'Models'} <Badge variant="outline" className="ml-1">{counts.models}</Badge></TabsTrigger>
                <TabsTrigger value="routes">{isZh?'路由':'Routes'} <Badge variant="outline" className="ml-1">{counts.routes}</Badge></TabsTrigger>
                <TabsTrigger value="keys">{isZh?'密钥':'Keys'} <Badge variant="outline" className="ml-1">{counts.keys}</Badge></TabsTrigger>
                <TabsTrigger value="logs">{isZh?'日志':'Logs'} <Badge variant="outline" className="ml-1">{counts.logs}</Badge></TabsTrigger>
              </TabsList>

              <TabsContent value="providers" className="mt-4">
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-sm">
                  {providers.map((p: any)=> (
                    <Card key={p.name} className="hover:shadow">
                      <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Layers className="w-4 h-4" />{p.name}
                        <Badge variant={p.status==='online'?'default':'outline'} className={p.status==='degraded'?'text-amber-700 border-amber-200':''}>{p.status}</Badge>
                      </CardTitle></CardHeader>
                      <CardContent className="text-xs text-gray-600">{p.models.join(', ')}</CardContent>
                    </Card>
                  ))}
                </div>
              </TabsContent>

              <TabsContent value="models" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Provider</th><th className="py-2 text-left">Type</th><th className="py-2 text-left">Context</th><th className="py-2 text-left">RPM/TPM</th><th className="py-2 text-left">Price(in/out)</th></tr></thead>
                    <tbody>
                      {filteredModels.length === 0 && (
                        <tr><td className="py-6 text-center text-gray-400" colSpan={6}>{isZh?'没有匹配模型':'No models matched'}</td></tr>
                      )}
                      {filteredModels.map((m:any)=> (
                        <tr key={m.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{m.id}</td><td className="py-2">{m.provider}</td><td className="py-2">{m.type}</td><td className="py-2">{String(m.context)}</td><td className="py-2">{m.rpm}/{m.tpm}</td><td className="py-2">{m.price}</td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="routes" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Match</th><th className="py-2 text-left">To</th><th className="py-2 text-left">Strategy</th></tr></thead>
                    <tbody>
                      {routes.map((r: any)=> (
                        <tr key={r.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{r.id}</td><td className="py-2">{r.match}</td><td className="py-2">{r.to}</td><td className="py-2">{r.strategy}</td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="keys" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Provider</th><th className="py-2 text-left">Masked</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead>
                    <tbody>
                      {keys.map((k: any)=> (
                        <tr key={k.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{k.id}</td><td className="py-2">{k.provider}</td><td className="py-2">{k.masked}</td><td className="py-2"><Badge variant={k.status==='active'?'default':'outline'}>{k.status}</Badge></td><td className="py-2"><Button size="sm" variant="outline" onClick={()=>navigator.clipboard?.writeText(k.masked)}>{isZh?'复制':'Copy'}</Button></td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="logs" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Time</th><th className="py-2 text-left">Route</th><th className="py-2 text-left">Model</th><th className="py-2 text-left">Latency</th><th className="py-2 text-left">Tokens</th><th className="py-2 text-left">Status</th></tr></thead>
                    <tbody>
                      {logs.map((l: any)=> (
                        <tr key={l.t} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{l.t}</td><td className="py-2">{l.route}</td><td className="py-2">{l.model}</td><td className="py-2">{l.latency}</td><td className="py-2">{l.tokens}</td><td className="py-2"><Badge variant={l.status===200?'default':'outline'} className={l.status===200?'':'text-rose-700 border-rose-200'}>{l.status}</Badge></td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>

      {/* 测试调用弹屏 */}
      <Dialog open={openTest} onOpenChange={setOpenTest}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'测试调用':'Test Call'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Route/Model</label>
              <Input placeholder="default 或 openai:gpt-4o-mini" />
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

      {/* 新增模型弹窗 */}
      <Dialog open={openCreate} onOpenChange={setOpenCreate}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'新增模型':'New Model'} </div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div><label className="text-gray-600 text-sm mb-1 block">ID</label><Input value={createDraft.id} onChange={e=>setCreateDraft({...createDraft, id:e.target.value})} placeholder="openai:gpt-4o-mini" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Provider</label><Input value={createDraft.provider} onChange={e=>setCreateDraft({...createDraft, provider:e.target.value})} placeholder="openai/anthropic/groq" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Type</label><select className="w-full border rounded px-2 py-2" value={createDraft.type} onChange={e=>setCreateDraft({...createDraft, type:e.target.value})}><option value="chat">chat</option><option value="embed">embed</option><option value="image">image</option><option value="audio">audio</option><option value="tool">tool</option></select></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Context</label><Input value={createDraft.context} onChange={e=>setCreateDraft({...createDraft, context:e.target.value})} placeholder="128k" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">RPM</label><Input value={createDraft.rpm} onChange={e=>setCreateDraft({...createDraft, rpm:e.target.value})} /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">TPM</label><Input value={createDraft.tpm} onChange={e=>setCreateDraft({...createDraft, tpm:e.target.value})} /></div>
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">Price(in/out)</label><Input value={createDraft.price} onChange={e=>setCreateDraft({...createDraft, price:e.target.value})} placeholder="$in/$out" /></div>
          </div>
          <div className="text-xs text-gray-500 mt-2">{isZh?'说明：点击保存将调用后端接口创建新模型。':'Note: Save will call backend API to create a new model.'}</div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenCreate(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button onClick={()=>{ setOpenCreate(false); }}>{isZh?'保存':'Save'}</Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}



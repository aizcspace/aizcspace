import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Database, Box, Network, RefreshCw, Search, DollarSign, Activity, Plus, Play, RotateCcw } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

export default function AdminAIZCPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [createOpen, setCreateOpen] = useState(false);
  const [reindexOpen, setReindexOpen] = useState(false);
  const [jobOpen, setJobOpen] = useState(false);
  const [dsDraft, setDsDraft] = useState<any>({ name:'', type:'text', visibility:'project' });
  const [reindexDraft, setReindexDraft] = useState<any>({ targetIndex:'I-1001', model:'text-embed-3-large', shards:2 });
  const [jobDraft, setJobDraft] = useState<any>({ type:'rebuild', target:'I-1001', note:'' });

  // 获取数据集列表
  const { data: datasetsData, refetch: refetchDatasets } = useQuery({
    queryKey: ['admin-aizc-datasets', q],
    queryFn: () => adminApi.aizc.getDatasets(),
  });

  // 获取索引列表
  const { data: indexesData, refetch: refetchIndexes } = useQuery({
    queryKey: ['admin-aizc-indexes', q],
    queryFn: () => adminApi.aizc.getIndexes(),
  });

  // 获取作业列表
  const { data: jobsData, refetch: refetchJobs } = useQuery({
    queryKey: ['admin-aizc-jobs', q],
    queryFn: () => adminApi.aizc.getJobs(),
  });

  // 创建数据集
  useMutation({
    mutationFn: (dataset: any) => adminApi.aizc.createDataset(dataset),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-aizc-datasets'] });
      setCreateOpen(false);
    },
  });

  // 重建索引
  useMutation({
    mutationFn: (id: string) => adminApi.aizc.rebuildIndex(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-aizc-indexes'] });
      setReindexOpen(false);
    },
  });

  // 启动作业
  useMutation({
    mutationFn: (id: string) => adminApi.aizc.startJob(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-aizc-jobs'] });
      setJobOpen(false);
    },
  });

  const datasets = datasetsData?.datasets || [];
  const indexes = indexesData?.indexes || [];
  const jobs = jobsData?.jobs || [];
  const graphs: any[] = []; // 图谱数据可以从stats获取
  const pipelines: any[] = []; // 管线数据可以从stats获取
  const connectors: any[] = []; // 连接器数据可以从stats获取
  const metrics: any[] = []; // 指标数据可以从stats获取
  const policies: any[] = []; // 策略数据可以从stats获取
  const billing: any[] = []; // 计费数据可以从stats获取

  if (isLoading) return <PageSkeleton />;

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <>
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        <div className="flex items-center justify-between mb-4 sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Box className="w-6 h-6" />{isZh?'AIZC 治理':'AIZC Governance'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'数据→索引→检索→推理 全链路治理':'End-to-end governance: data → index → retrieve → reason'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={()=>setCreateOpen(true)}><Plus className="w-4 h-4 mr-1" />{isZh?'新建数据集':'New Dataset'}</Button>
            <Button variant="outline" onClick={()=>setReindexOpen(true)}><RotateCcw className="w-4 h-4 mr-1" />{isZh?'重建索引':'Reindex'}</Button>
            <Button variant="outline" onClick={()=>setJobOpen(true)}><Play className="w-4 h-4 mr-1" />{isZh?'启动作业':'Start Job'}</Button>
            <Button onClick={() => {
              refetchDatasets();
              refetchIndexes();
              refetchJobs();
            }}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </div>
        </div>

        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索数据集/索引/作业':'Search dataset/index/job'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="overview" className="w-full">
              <TabsList className="grid grid-cols-10">
                <TabsTrigger value="overview">{isZh?'概览':'Overview'}</TabsTrigger>
                <TabsTrigger value="datasets">{isZh?'数据集':'Datasets'}<Badge variant="outline" className="ml-2">{datasets.length}</Badge></TabsTrigger>
                <TabsTrigger value="indexes">{isZh?'向量索引':'Indexes'}<Badge variant="outline" className="ml-2">{indexes.length}</Badge></TabsTrigger>
                <TabsTrigger value="graph">{isZh?'图谱':'Graph'}<Badge variant="outline" className="ml-2">{graphs.length}</Badge></TabsTrigger>
                <TabsTrigger value="pipelines">{isZh?'管线':'Pipelines'}<Badge variant="outline" className="ml-2">{pipelines.length}</Badge></TabsTrigger>
                <TabsTrigger value="jobs">{isZh?'作业':'Jobs'}<Badge variant="outline" className="ml-2">{jobs.length}</Badge></TabsTrigger>
                <TabsTrigger value="connectors">{isZh?'连接器':'Connectors'}<Badge variant="outline" className="ml-2">{connectors.length}</Badge></TabsTrigger>
                <TabsTrigger value="monitoring">{isZh?'监控':'Monitoring'}</TabsTrigger>
                <TabsTrigger value="policies">{isZh?'策略':'Policies'}<Badge variant="outline" className="ml-2">{policies.length}</Badge></TabsTrigger>
                <TabsTrigger value="billing">{isZh?'费用':'Billing'}<Badge variant="outline" className="ml-2">{billing.length}</Badge></TabsTrigger>
              </TabsList>

              <TabsContent value="overview" className="mt-4">
                <div className="grid grid-cols-1 md:grid-cols-4 gap-3 text-sm">
                  {[{icon:Database,label:isZh?'数据集':'Datasets',value:'2'},{icon:Network,label:isZh?'检索QPS':'QPS',value:'182'},{icon:Activity,label:isZh?'P95 延迟':'P95 Latency',value:'220ms'},{icon:DollarSign,label:isZh?'本期费用(AIZC)':'Cost(AIZC)',value:'1,240'}].map((k,i)=>{const I=k.icon as any;return <Card key={i}><CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><I className="w-4 h-4" />{k.label}</CardTitle></CardHeader><CardContent className="text-xl font-semibold">{k.value}</CardContent></Card>})}
                </div>
              </TabsContent>

              <TabsContent value="datasets" className="mt-4">
                <div className="overflow-x-auto">
                  {datasets.filter((d: any)=>!q||(d.name||'').toLowerCase().includes(q.toLowerCase())).length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'没有匹配的数据集':'No matching datasets'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Name</th><th className="py-2 text-left">Type</th><th className="py-2 text-left">Size</th><th className="py-2 text-left">Docs</th><th className="py-2 text-left">Visibility</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">Updated</th></tr></thead><tbody>{datasets.filter((d: any)=>!q||d.name.toLowerCase().includes(q.toLowerCase())).map((d: any)=> (<tr key={d.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{d.id}</td><td className="py-2">{d.name}</td><td className="py-2">{d.type}</td><td className="py-2">{d.size}</td><td className="py-2">{d.docs}</td><td className="py-2">{d.visibility}</td><td className="py-2"><Badge variant={d.status==='ready'?'default':'outline'}>{d.status}</Badge></td><td className="py-2">{d.updated}</td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="indexes" className="mt-4">
                <div className="overflow-x-auto">
                  {indexes.filter((i: any)=>!q||[i.id,i.dataset,i.model].join(' ').toLowerCase().includes(q.toLowerCase())).length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'没有索引':'No indexes'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Dataset</th><th className="py-2 text-left">Dim</th><th className="py-2 text-left">Model</th><th className="py-2 text-left">Shards</th><th className="py-2 text-left">Capacity</th><th className="py-2 text-left">Recall</th><th className="py-2 text-left">Status</th></tr></thead><tbody>{indexes.filter((i: any)=>!q||[i.id,i.dataset,i.model].join(' ').toLowerCase().includes(q.toLowerCase())).map((i: any)=> (<tr key={i.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{i.id}</td><td className="py-2">{i.dataset}</td><td className="py-2">{i.dim}</td><td className="py-2">{i.model}</td><td className="py-2">{i.shards}</td><td className="py-2">{i.capacity}</td><td className="py-2">{i.recall}</td><td className="py-2"><Badge variant={i.status==='online'?'default':'outline'}>{i.status}</Badge></td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="graph" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'数据集':'Dataset'}</th><th className="py-2 text-left">{isZh?'节点':'Nodes'}</th><th className="py-2 text-left">{isZh?'边':'Edges'}</th><th className="py-2 text-left">Schema</th><th className="py-2 text-left">{isZh?'模式':'Mode'}</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th></tr></thead><tbody>{graphs.map(g=> (<tr key={g.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{g.id}</td><td className="py-2">{g.dataset}</td><td className="py-2">{g.nodes.toLocaleString()}</td><td className="py-2">{g.edges.toLocaleString()}</td><td className="py-2">{g.schema}</td><td className="py-2">{g.mode}</td><td className="py-2"><Badge variant={g.status==='ready'?'default':'outline'}>{g.status}</Badge></td></tr>))}</tbody></table>
                </div>
              </TabsContent>

              <TabsContent value="pipelines" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'名称':'Name'}</th><th className="py-2 text-left">{isZh?'项目':'Project'}</th><th className="py-2 text-left">{isZh?'节点数':'Nodes'}</th><th className="py-2 text-left">{isZh?'最近运行':'Last Run'}</th><th className="py-2 text-left">{isZh?'成功率':'Success'}</th><th className="py-2 text-left">P95</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th></tr></thead><tbody>{pipelines.map(p=> (<tr key={p.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{p.id}</td><td className="py-2">{p.name}</td><td className="py-2">{p.project}</td><td className="py-2">{p.nodes}</td><td className="py-2">{p.lastRun}</td><td className="py-2">{p.success}</td><td className="py-2">{p.p95}</td><td className="py-2"><Badge variant={p.status==='released'?'default':'outline'}>{p.status}</Badge></td></tr>))}</tbody></table>
                </div>
              </TabsContent>

              <TabsContent value="jobs" className="mt-4">
                <div className="overflow-x-auto">
                  {jobs.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无作业':'No jobs'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Type</th><th className="py-2 text-left">Target</th><th className="py-2 text-left">Progress</th><th className="py-2 text-left">Duration</th><th className="py-2 text-left">Trigger</th><th className="py-2 text-left">Status</th></tr></thead><tbody>{jobs.map((j: any)=> (<tr key={j.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{j.id}</td><td className="py-2">{j.type}</td><td className="py-2">{j.target}</td><td className="py-2">{j.progress}</td><td className="py-2">{j.duration}</td><td className="py-2">{j.trigger}</td><td className="py-2"><Badge variant={j.status==='running'?'default':'outline'}>{j.status}</Badge></td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="connectors" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'类型':'Kind'}</th><th className="py-2 text-left">Provider</th><th className="py-2 text-left">Scope</th><th className="py-2 text-left">Config</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th></tr></thead><tbody>{connectors.map(c=> (<tr key={c.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{c.id}</td><td className="py-2">{c.kind}</td><td className="py-2">{c.provider}</td><td className="py-2">{c.scope}</td><td className="py-2 text-xs text-gray-600">{c.config}</td><td className="py-2"><Badge variant={c.status==='active'?'default':'outline'}>{c.status}</Badge></td></tr>))}</tbody></table>
                </div>
              </TabsContent>

              <TabsContent value="monitoring" className="mt-4 space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-4 gap-3 text-sm">
                  {metrics.map(m=> (<Card key={m.k}><CardHeader className="pb-2"><CardTitle className="text-sm">{m.k}</CardTitle></CardHeader><CardContent className="text-xl font-semibold">{m.v}</CardContent></Card>))}
                </div>
                <div className="h-40 bg-gray-50 border rounded flex items-center justify-center text-gray-400 text-sm">{isZh?'图表占位：QPS/延迟趋势':'Charts placeholder: QPS/Latency trend'}</div>
              </TabsContent>

              <TabsContent value="policies" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'名称':'Name'}</th><th className="py-2 text-left">{isZh?'作用域':'Scope'}</th><th className="py-2 text-left">{isZh?'规则':'Rule'}</th><th className="py-2 text-left">{isZh?'更新时间':'Updated'}</th></tr></thead><tbody>{policies.map(p=> (<tr key={p.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{p.id}</td><td className="py-2">{p.name}</td><td className="py-2">{p.scope}</td><td className="py-2 text-xs text-gray-600">{p.rule}</td><td className="py-2">{p.updated}</td></tr>))}</tbody></table>
                </div>
              </TabsContent>

              <TabsContent value="billing" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">{isZh?'类别':'Category'}</th><th className="py-2 text-left">AIZC</th></tr></thead><tbody>{billing.map(b=> (<tr key={b.cate} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{b.cate}</td><td className="py-2">{b.amount}</td></tr>))}</tbody></table>
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>
    </div>

    {/* 创建数据集 */}
    <Dialog open={createOpen} onOpenChange={setCreateOpen}>
      <DialogContent className="max-w-lg">
        <div className="text-lg font-semibold mb-2">{isZh?'新建数据集':'Create Dataset'}</div>
        <div className="grid grid-cols-2 gap-3 text-sm">
          <div className="col-span-2">
            <label className="text-gray-600 text-sm mb-1 block">{isZh?'名称':'Name'}</label>
            <Input value={dsDraft.name} onChange={e=>setDsDraft({...dsDraft, name:e.target.value})} placeholder="Docs" />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">Type</label>
            <Input value={dsDraft.type} onChange={e=>setDsDraft({...dsDraft, type:e.target.value})} placeholder="text/image/video" />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">Visibility</label>
            <Input value={dsDraft.visibility} onChange={e=>setDsDraft({...dsDraft, visibility:e.target.value})} placeholder="project/org/global" />
          </div>
        </div>
        <div className="flex justify-end gap-2 pt-3">
          <Button variant="outline" onClick={()=>setCreateOpen(false)}>{isZh?'取消':'Cancel'}</Button>
          <Button onClick={()=>{ setCreateOpen(false); }}>{isZh?'创建(演示)':'Create (demo)'}</Button>
        </div>
      </DialogContent>
    </Dialog>

    {/* 重建索引 */}
    <Dialog open={reindexOpen} onOpenChange={setReindexOpen}>
      <DialogContent className="max-w-lg">
        <div className="text-lg font-semibold mb-2">{isZh?'重建索引':'Rebuild Index'}</div>
        <div className="grid grid-cols-2 gap-3 text-sm">
          <div className="col-span-2">
            <label className="text-gray-600 text-sm mb-1 block">Target Index</label>
            <Input value={reindexDraft.targetIndex} onChange={e=>setReindexDraft({...reindexDraft, targetIndex:e.target.value})} />
          </div>
          <div className="col-span-2">
            <label className="text-gray-600 text-sm mb-1 block">Model</label>
            <Input value={reindexDraft.model} onChange={e=>setReindexDraft({...reindexDraft, model:e.target.value})} />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">Shards</label>
            <Input value={reindexDraft.shards} onChange={e=>setReindexDraft({...reindexDraft, shards:e.target.value})} />
          </div>
        </div>
        <div className="flex justify-end gap-2 pt-3">
          <Button variant="outline" onClick={()=>setReindexOpen(false)}>{isZh?'取消':'Cancel'}</Button>
          <Button onClick={()=>{ setReindexOpen(false); }}>{isZh?'提交任务(演示)':'Submit (demo)'}</Button>
        </div>
      </DialogContent>
    </Dialog>

    {/* 启动作业 */}
    <Dialog open={jobOpen} onOpenChange={setJobOpen}>
      <DialogContent className="max-w-lg">
        <div className="text-lg font-semibold mb-2">{isZh?'启动作业':'Start Job'}</div>
        <div className="grid grid-cols-2 gap-3 text-sm">
          <div>
            <label className="text-gray-600 text-sm mb-1 block">Type</label>
            <Input value={jobDraft.type} onChange={e=>setJobDraft({...jobDraft, type:e.target.value})} placeholder="rebuild/ingest/compact" />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">Target</label>
            <Input value={jobDraft.target} onChange={e=>setJobDraft({...jobDraft, target:e.target.value})} placeholder="I-1001/D-001" />
          </div>
          <div className="col-span-2">
            <label className="text-gray-600 text-sm mb-1 block">{isZh?'备注':'Note'}</label>
            <Input value={jobDraft.note} onChange={e=>setJobDraft({...jobDraft, note:e.target.value})} />
          </div>
        </div>
        <div className="flex justify-end gap-2 pt-3">
          <Button variant="outline" onClick={()=>setJobOpen(false)}>{isZh?'取消':'Cancel'}</Button>
          <Button onClick={()=>{ setJobOpen(false); }}>{isZh?'启动(演示)':'Start (demo)'}</Button>
        </div>
      </DialogContent>
    </Dialog>
    </>
  );
}



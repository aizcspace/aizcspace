import { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Wrench, Search, RefreshCw, CheckCircle2, XCircle, Plus, Rocket } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

export default function AdminMcpMarketPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [qDebounced, setQDebounced] = useState('');
  const [status, setStatus] = useState<'all'|'online'|'pending'>('all');
  const [openReview, setOpenReview] = useState(false);
  const [openNew, setOpenNew] = useState(false);
  const [openPublish, setOpenPublish] = useState(false);
  const [createDraft, setCreateDraft] = useState<any>({ name:'', vendor:'', category:'', transport:'sse', tags:'' });
  const [publishDraft, setPublishDraft] = useState<any>({ id:'', version:'v1.0.0', visibility:'public', tenant:'', project:'', notes:'' });
  // 获取MCP服务器列表
  const { data: serversData, refetch: refetchServers } = useQuery({
    queryKey: ['admin-mcp-market-servers', q, status],
    queryFn: () => adminApi.mcpMarket.getServers({
      ...(q && { search: q }),
      ...(status !== 'all' && { status }),
    }),
  });

  // 获取市场KPI
  const { data: kpisData } = useQuery({
    queryKey: ['admin-mcp-market-kpis'],
    queryFn: () => adminApi.mcpMarket.getKPIs(),
  });

  // 发布MCP
  useMutation({
    mutationFn: (mcpData: any) => adminApi.mcpMarket.publishMcp(mcpData),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-mcp-market-servers'] });
      setOpenPublish(false);
    },
  });

  const data = serversData?.servers || [];
  const kpis = kpisData || [
    { label:isZh?'服务器':'Servers', value:String(data.length) },
    { label:isZh?'在线':'Online', value:String(data.filter((d: any)=>d.status==='online').length) },
    { label:isZh?'待审核':'Pending', value:String(data.filter((d: any)=>d.status==='pending').length) },
    { label:isZh?'平均评分':'Avg Rating', value:data.length > 0 ? (data.reduce((s: number, d: any)=>s+(d.rating||0),0)/data.length).toFixed(1) : '0.0' },
  ];

  useEffect(() => {
    const t = setTimeout(() => setQDebounced(q.trim().toLowerCase()), 250);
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
  const filtered = data
    .filter((d: any)=> status==='all' ? true : d.status===status)
    .filter((d: any)=> !qDebounced || [d.name,d.vendor,(d.tags||[]).join(',')].join(' ').toLowerCase().includes(qDebounced));
  const tabCount = filtered.length;

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Wrench className="w-6 h-6" />{isZh?'MCP 市场治理':'MCP Market Governance'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'管理 MCP Server 上架/审核/风控/统计':'Manage MCP servers: publish/review/moderation/analytics'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={()=>setOpenReview(true)}>{isZh?'审核队列':'Review Queue'}</Button>
            <Button variant="outline" onClick={()=>setOpenPublish(true)}><Rocket className="w-4 h-4 mr-1" />{isZh?'发布 MCP':'Publish MCP'}</Button>
            <Button onClick={()=>setOpenNew(true)}><Plus className="w-4 h-4 mr-1" />{isZh?'新增 MCP':'New MCP'}</Button>
          </div>
        </div>

        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2 flex-wrap">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索服务器/供应商/标签':'Search server/vendor/tags'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <div className="flex items-center gap-2 text-sm">
              <span className="text-gray-600">{isZh?'状态':'Status'}:</span>
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                <Button size="sm" variant={status==='all'?'default':'outline'} onClick={()=>setStatus('all')}>{isZh?'全部':'All'}</Button>
                <Button size="sm" variant={status==='online'?'default':'outline'} className="ml-1" onClick={()=>setStatus('online')}>{isZh?'在线':'Online'}</Button>
                <Button size="sm" variant={status==='pending'?'default':'outline'} className="ml-1" onClick={()=>setStatus('pending')}>{isZh?'待审核':'Pending'}</Button>
              </div>
            </div>
            <Button variant="outline" onClick={() => refetchServers()}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </CardContent>
        </Card>

        {/* KPI */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {kpis.map((k: any, i: number)=> (
            <Card key={i}><CardHeader className="pb-2"><CardTitle className="text-sm">{k.label}</CardTitle></CardHeader><CardContent className="text-2xl font-semibold">{k.value}</CardContent></Card>
          ))}
        </div>

        <Card>
          <CardHeader><CardTitle>{isZh?'服务器列表':'Servers'} <span className="text-xs text-gray-500 ml-2">{tabCount}</span></CardTitle></CardHeader>
          <CardContent>
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Name</th><th className="py-2 text-left">Vendor</th><th className="py-2 text-left">Category</th><th className="py-2 text-left">Transport</th><th className="py-2 text-left">Tags</th><th className="py-2 text-left">Rating</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">Updated</th></tr></thead>
                <tbody>
                  {filtered.length===0 && (
                    <tr><td className="py-6 text-center text-gray-400" colSpan={9}>{isZh?'无匹配服务器':'No servers matched'}</td></tr>
                  )}
                  {filtered.map((d: any)=> (
                    <tr key={d.id} className="border-b last:border-0 hover:bg-gray-50">
                      <td className="py-2">{d.id}</td>
                      <td className="py-2">{d.name}</td>
                      <td className="py-2">{d.vendor}</td>
                      <td className="py-2">{d.category}</td>
                      <td className="py-2">{d.transport.toUpperCase()}</td>
                      <td className="py-2">{(d.tags||[]).map((t: string)=> <Badge key={t} variant="outline" className="mr-1">{t}</Badge>)}</td>
                      <td className="py-2">{d.rating}</td>
                      <td className="py-2"><Badge variant={d.status==='online'?'default':'outline'} className={d.status==='pending'?'text-amber-700 border-amber-200':''}>{d.status}</Badge></td>
                      <td className="py-2">{d.updated}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 新增 MCP 弹窗 */}
      <Dialog open={openNew} onOpenChange={setOpenNew}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'新增 MCP Server':'New MCP Server'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div><label className="text-gray-600 text-sm mb-1 block">Name</label><Input value={createDraft.name} onChange={e=>setCreateDraft({...createDraft, name:e.target.value})} placeholder="SearchHub" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Vendor</label><Input value={createDraft.vendor} onChange={e=>setCreateDraft({...createDraft, vendor:e.target.value})} placeholder="Acme" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Category</label><Input value={createDraft.category} onChange={e=>setCreateDraft({...createDraft, category:e.target.value})} placeholder="Search/Browser/..." /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Transport</label><select className="w-full border rounded px-2 py-2" value={createDraft.transport} onChange={e=>setCreateDraft({...createDraft, transport:e.target.value})}><option value="sse">sse</option><option value="ws">ws</option><option value="http">http</option></select></div>
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">Tags</label><Input value={createDraft.tags} onChange={e=>setCreateDraft({...createDraft, tags:e.target.value})} placeholder="web,docs" /></div>
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenNew(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button onClick={()=>{ setOpenNew(false); }}>{isZh?'创建':'Create'}</Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 发布 MCP 弹窗 */}
      <Dialog open={openPublish} onOpenChange={setOpenPublish}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'发布 MCP 到平台':'Publish MCP to Platform'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">MCP ID</label><Input value={publishDraft.id} onChange={e=>setPublishDraft({...publishDraft, id:e.target.value})} placeholder="M-001" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Version</label><Input value={publishDraft.version} onChange={e=>setPublishDraft({...publishDraft, version:e.target.value})} placeholder="v1.0.0" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Visibility</label><select className="w-full border rounded px-2 py-2" value={publishDraft.visibility} onChange={e=>setPublishDraft({...publishDraft, visibility:e.target.value})}><option value="public">public</option><option value="tenant">tenant</option><option value="project">project</option></select></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Tenant</label><Input value={publishDraft.tenant} onChange={e=>setPublishDraft({...publishDraft, tenant:e.target.value})} placeholder="T-001 (可选)" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Project</label><Input value={publishDraft.project} onChange={e=>setPublishDraft({...publishDraft, project:e.target.value})} placeholder="P-101 (可选)" /></div>
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">Notes</label><Input value={publishDraft.notes} onChange={e=>setPublishDraft({...publishDraft, notes:e.target.value})} /></div>
          </div>
          <div className="text-xs text-gray-500 mt-2">{isZh?'说明：发布后将提交到后端审批/上架接口。':'Note: Will submit to backend approval/publish APIs.'}</div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenPublish(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button onClick={()=>{ setOpenPublish(false); }}>{isZh?'提交发布':'Submit'}</Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 审核队列弹屏 */}
      <Dialog open={openReview} onOpenChange={setOpenReview}>
        <DialogContent className="max-w-3xl">
          <div className="text-lg font-semibold mb-2">{isZh?'审核队列':'Review Queue'}</div>
          <div className="space-y-2 text-sm">
            <div className="h-32 flex items-center justify-center text-gray-400 text-sm">
              {isZh ? '暂无待审核项目' : 'No pending reviews'}
            </div>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}



import { useMemo, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Rocket, CheckCircle2, XCircle, RefreshCw, Search, Coins, TrendingUp, Users } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminLaunchpadPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [openReview, setOpenReview] = useState(false);
  const [openLaunch, setOpenLaunch] = useState(false);
  const [current, setCurrent] = useState<any>(null);
  const [reviewComment, setReviewComment] = useState('');
  const [launchPayload, setLaunchPayload] = useState<any>({ pricing:'fixed', price:'1.00', cap:'10000', lockup:'0', whitelist:'', network:'internal' });
  const [status, setStatus] = useState<'all'|'live'|'pending'|'approved'|'review'>('all');
  const [reviewLoading, setReviewLoading] = useState(false);
  const [launchLoading, setLaunchLoading] = useState(false);

  // 获取项目列表
  const { data: projectsData, isLoading: projectsLoading, refetch: refetchProjects } = useQuery({
    queryKey: ['admin-launchpad-projects', q, status],
    queryFn: () => adminApi.launchpad.getProjects(),
  });

  // 获取订单列表
  const { data: ordersData, isLoading: ordersLoading, refetch: refetchOrders } = useQuery({
    queryKey: ['admin-launchpad-orders', q],
    queryFn: () => adminApi.launchpad.getOrders(),
  });

  // 批准项目
  const approveProjectMutation = useMutation({
    mutationFn: ({ id }: { id: string; comment?: string }) => adminApi.launchpad.approveProject(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-launchpad-projects'] });
      setOpenReview(false);
    },
  });

  // 拒绝项目
  const rejectProjectMutation = useMutation({
    mutationFn: ({ id, comment }: { id: string; comment?: string }) => adminApi.launchpad.rejectProject(id, comment),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-launchpad-projects'] });
      setOpenReview(false);
    },
  });

  // 上线项目
  const launchProjectMutation = useMutation({
    mutationFn: (projectId: string) => adminApi.launchpad.launchProject(projectId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-launchpad-projects'] });
      setOpenLaunch(false);
    },
  });

  const approveProject = async (id: string, options?: { comment?: string }) => {
    await approveProjectMutation.mutateAsync({ id, comment: options?.comment });
    refetchProjects();
  };

  const rejectProject = async (id: string, options?: { comment?: string }) => {
    await rejectProjectMutation.mutateAsync({ id, comment: options?.comment });
    refetchProjects();
  };

  const launchProject = async (id: string) => {
    await launchProjectMutation.mutateAsync(id);
    refetchProjects();
  };

  const load = () => {
    refetchProjects();
    refetchOrders();
  };

  const projects = projectsData?.projects || { items: [], total: 0 };
  const orders = ordersData?.orders || { items: [], total: 0 };
  const loading = projectsLoading || ordersLoading;

  const kpis = useMemo(()=>{
    const totalProjects = projects?.total || projects.items.length || 0;
    const live = (projects.items||[]).filter((p:any)=>p.status==='live').length;
    const totalOrders = orders?.total || orders.items.length || 0;
    const raised = (orders.items||[]).reduce((s:number, o:any)=> s + (parseFloat(o.amount)||0), 0);
    return [
      { label: isZh?'项目总数':'Projects', value: String(totalProjects), icon: Users, color:'text-blue-600' },
      { label: isZh?'进行中':'Live', value: String(live), icon: TrendingUp, color:'text-emerald-600' },
      { label: isZh?'订单数':'Orders', value: String(totalOrders), icon: TrendingUp, color:'text-purple-600' },
      { label: isZh?'募集总额(AIZ)':'Raised(AIZ)', value: String(raised), icon: Coins, color:'text-amber-600' },
    ];
  }, [projects, orders, isZh]);

  const filteredProjects = useMemo(()=>{
    let items = projects.items||[];
    if (status!=='all') {
      if (status==='review') items = items.filter((p:any)=>p.stage==='review');
      else if (status==='approved') items = items.filter((p:any)=>p.stage==='approved');
      else items = items.filter((p:any)=>p.status===status);
    }
    if (q) items = items.filter((p:any)=> (p.name+p.owner+p.id).toLowerCase().includes(q.toLowerCase()));
    return items;
  }, [projects, status, q]);

  if (error)   return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Rocket className="w-6 h-6" />{isZh?'Launchpad 管理':'Launchpad Admin'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'项目审核、发行配置、募集订单与结算治理':'Projects review, launch config, fundraising orders & settlements'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={() => setOpenReview(true)}>
              <CheckCircle2 className="w-4 h-4 mr-1" />
              {isZh ? '审核队列' : 'Review Queue'}
            </Button>
            <Button variant="outline" onClick={() => setOpenLaunch(true)}>
              {isZh ? '上线发行' : 'Launch'}
            </Button>
            <Button variant="outline" onClick={() => {
              refetchProjects();
              refetchOrders();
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
              <Input className="pl-9" placeholder={isZh?'搜索项目/订单':'Search projects/orders'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <div className="ml-auto flex items-center gap-2 text-sm">
              <span className="text-gray-600">{isZh?'项目状态':'Project Status'}:</span>
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                <Button size="sm" variant={status==='all'?'default':'outline'} onClick={()=>setStatus('all')}>{isZh?'全部':'All'}</Button>
                <Button size="sm" variant={status==='live'?'default':'outline'} onClick={()=>setStatus('live')} className="ml-1">Live</Button>
                <Button size="sm" variant={status==='pending'?'default':'outline'} onClick={()=>setStatus('pending')} className="ml-1">Pending</Button>
                <Button size="sm" variant={status==='approved'?'default':'outline'} onClick={()=>setStatus('approved')} className="ml-1">Approved</Button>
                <Button size="sm" variant={status==='review'?'default':'outline'} onClick={()=>setStatus('review')} className="ml-1">Review</Button>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* KPI */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {kpis.map((k,i)=>{ const I = k.icon as any; return (
            <Card key={i}>
              <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><I className={`w-4 h-4 ${k.color}`} />{k.label}</CardTitle></CardHeader>
              <CardContent className="text-2xl font-semibold">{k.value}</CardContent>
            </Card>
          );})}
        </div>

        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="projects" className="w-full">
              <TabsList className="grid grid-cols-4">
                <TabsTrigger value="projects">{isZh?'项目':'Projects'}<Badge variant="outline" className="ml-2">{filteredProjects.length}</Badge></TabsTrigger>
                <TabsTrigger value="review">{isZh?'审核':'Review'}<Badge variant="outline" className="ml-2">2</Badge></TabsTrigger>
                <TabsTrigger value="launch">{isZh?'发行配置':'Launch'}</TabsTrigger>
                <TabsTrigger value="orders">{isZh?'订单':'Orders'}<Badge variant="outline" className="ml-2">{orders.items.length}</Badge></TabsTrigger>
              </TabsList>

              <TabsContent value="projects" className="mt-4">
                <div className="overflow-x-auto">
                  {loading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'加载中...':'Loading...'}</div>
                  ) : filteredProjects.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无项目':'No projects'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'名称':'Name'}</th><th className="py-2 text-left">Owner</th><th className="py-2 text-left">Stage</th><th className="py-2 text-left">Goal</th><th className="py-2 text-left">Raised</th><th className="py-2 text-left">{isZh?'时间':'Period'}</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead><tbody>{filteredProjects.map((p:any)=> (<tr key={p.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{p.id}</td><td className="py-2">{p.name}</td><td className="py-2">{p.owner}</td><td className="py-2">{p.stage}</td><td className="py-2">{p.goal}</td><td className="py-2">{p.raised}</td><td className="py-2">{p.start} ~ {p.end}</td><td className="py-2"><Badge variant={p.status==='live'?'default':'outline'} className={p.status==='pending'?'text-amber-700 border-amber-200':''}>{p.status}</Badge></td><td className="py-2 space-x-2">{p.stage==='review' && (<Button size="sm" variant="outline" onClick={()=>{setCurrent(p); setOpenReview(true);}}>{isZh?'审核':'Review'}</Button>)}{p.stage==='approved' && (<Button size="sm" variant="outline" onClick={()=>{setCurrent(p); setOpenLaunch(true);}}>{isZh?'上线':'Launch'}</Button>)}</td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="review" className="mt-4">
                <div className="space-y-2 text-sm">
                  {[{name:'AI客服系统',owner:'Acme',risk:'low',todo:'补充合约审阅'},{name:'RAG 知识平台',owner:'CryptoDAO',risk:'medium',todo:'白皮书二校'}].map((r,i)=> (
                    <div key={i} className="p-2 border rounded flex items-center justify-between">
                      <div>
                        <div className="font-medium">{r.name} · {r.owner}</div>
                        <div className="text-xs text-gray-600">{isZh?'风险':'Risk'}: {r.risk} · {isZh?'待办':'Todo'}: {r.todo}</div>
                      </div>
                      <div className="space-x-2">
                        <Button size="sm" variant="outline" className="border-green-200 text-green-700"><CheckCircle2 className="w-4 h-4 mr-1" />{isZh?'通过':'Approve'}</Button>
                        <Button size="sm" variant="outline" className="border-rose-200 text-rose-700"><XCircle className="w-4 h-4 mr-1" />{isZh?'驳回':'Reject'}</Button>
                      </div>
                    </div>
                  ))}
                </div>
              </TabsContent>

              <TabsContent value="launch" className="mt-4">
                <div className="h-40 bg-gray-50 border rounded flex items-center justify-center text-gray-400 text-sm">{isZh?'发行配置占位：价格/份额/锁仓/白名单/网络等':'Launch config placeholder: price/cap/lockup/whitelist/network'}</div>
              </TabsContent>

              <TabsContent value="orders" className="mt-4">
                <div className="overflow-x-auto">
                  {orders.items.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无订单':'No orders'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Project</th><th className="py-2 text-left">Wallet</th><th className="py-2 text-left">Amount</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">Created</th></tr></thead><tbody>{orders.items.map((o:any)=> (<tr key={o.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{o.id}</td><td className="py-2">{o.project}</td><td className="py-2">{o.wallet}</td><td className="py-2">{o.amount}</td><td className="py-2"><Badge variant={o.status==='paid'?'default':'outline'}>{o.status}</Badge></td><td className="py-2">{o.created}</td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>

      {/* 审核与上线弹窗占位 */}
      <Dialog open={openReview} onOpenChange={setOpenReview}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'审核项目':'Review Project'} · {current?.id}</div>
          <div className="text-sm text-gray-600 mb-2">{current?.name} · {current?.owner}</div>
          <div className="text-sm">
            <label className="block text-gray-600 text-sm mb-1">{isZh?'意见(可选)':'Comment (optional)'}</label>
            <Input value={reviewComment} onChange={(e)=>setReviewComment(e.target.value)} placeholder={isZh?'填写审核意见':'Enter comment'} />
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenReview(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button variant="outline" className="border-rose-200 text-rose-700" disabled={reviewLoading} onClick={async()=>{ setReviewLoading(true); try { await rejectProject(current.id,{ comment:reviewComment }); } finally { setReviewLoading(false); setOpenReview(false); load(); } }}>{isZh?'驳回':'Reject'}</Button>
            <Button disabled={reviewLoading} onClick={async()=>{ setReviewLoading(true); try { await approveProject(current.id,{ comment:reviewComment }); } finally { setReviewLoading(false); setOpenReview(false); load(); } }}>{isZh?'通过':'Approve'}</Button>
          </div>
        </DialogContent>
      </Dialog>
      <Dialog open={openLaunch} onOpenChange={setOpenLaunch}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'上线发行':'Launch'} · {current?.id}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'定价模型':'Pricing'}</label><select className="w-full border rounded px-2 py-1" value={launchPayload.pricing} onChange={(e)=>setLaunchPayload({...launchPayload, pricing:e.target.value})}><option value="fixed">fixed</option><option value="tier">tiered</option></select></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'单价(AIZ)':'Price(AIZ)'}</label><Input value={launchPayload.price} onChange={(e)=>setLaunchPayload({...launchPayload, price:e.target.value})} /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'份额上限':'Cap'}</label><Input value={launchPayload.cap} onChange={(e)=>setLaunchPayload({...launchPayload, cap:e.target.value})} /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'锁仓(天)':'Lockup(days)'}</label><Input value={launchPayload.lockup} onChange={(e)=>setLaunchPayload({...launchPayload, lockup:e.target.value})} /></div>
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">{isZh?'白名单(逗号分隔)':'Whitelist (comma separated)'}</label><Input value={launchPayload.whitelist} onChange={(e)=>setLaunchPayload({...launchPayload, whitelist:e.target.value})} placeholder="0xabc...,0xdef..." /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'网络/合约':'Network'}</label><Input value={launchPayload.network} onChange={(e)=>setLaunchPayload({...launchPayload, network:e.target.value})} placeholder="internal or chain-id" /></div>
          </div>
          <div className="flex justify-end gap-2 pt-3"><Button variant="outline" onClick={()=>setOpenLaunch(false)}>{isZh?'取消':'Cancel'}</Button><Button disabled={launchLoading} onClick={async()=>{ setLaunchLoading(true); try { await launchProject(current.id); } finally { setLaunchLoading(false); setOpenLaunch(false); load(); } }}>{isZh?'上线':'Launch'}</Button></div>
        </DialogContent>
      </Dialog>
    </div>
  );
}



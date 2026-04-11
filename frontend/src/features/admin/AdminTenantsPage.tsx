import { useEffect, useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Building2, Plus, Search, RefreshCw, Cpu, Bot, FolderOpen, Download } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';

export default function AdminTenantsPage(){
  const { isZh } = useLanguage();
  const [searchParams, setSearchParams] = useSearchParams();
  const [q, setQ] = useState('');
  const [status, setStatus] = useState<'all'|'active'|'suspended'>('all');
  const [page, setPage] = useState(1);
  const pageSize = 10;
  const [open, setOpen] = useState(false);
  const [detailOpen, setDetailOpen] = useState(false);
  const [current, setCurrent] = useState<any>(null);
  const [viewTab, setViewTab] = useState<'tenants'|'reviews'>('tenants');
  const [selected, setSelected] = useState<any | null>(null);

  // 初始化：从 URL 恢复视图
  useEffect(() => {
    const v = (searchParams.get('view') || '').toLowerCase();
    if (v === 'reviews') setViewTab('reviews');
    else setViewTab('tenants');
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // 同步到 URL，便于刷新/分享
  useEffect(() => {
    const params = new URLSearchParams(searchParams);
    params.set('view', viewTab);
    setSearchParams(params, { replace: true });
  }, [viewTab, searchParams, setSearchParams]);

  // 获取租户列表
  const { data: tenantsData, isLoading: loading, refetch: refetchTenants } = useQuery({
    queryKey: ['admin-tenants', q, page, pageSize, status],
    queryFn: () => adminApi.organizations.list({
      page,
      limit: pageSize,
      ...(q && { search: q }),
      ...(status !== 'all' && { status }),
    }),
  });

  const data = tenantsData?.organizations || [];
  const totals = tenantsData?.totals || { tenants: data.length, projects_total: 0, projects_pending: 0, projects_approved: 0 };

  const filtered = data
    .filter((d: any) => !q || (d.name || d.domain || '').toLowerCase().includes(q.toLowerCase()) || (d.domain || '').includes(q))
    .filter((d: any) => (status === 'all' ? true : d.status === status));
  const total = filtered.length;
  const paged = filtered.slice((page - 1) * pageSize, page * pageSize);

  // KPI 统计（现代化信息卡片）
  const kpis = useMemo(() => {
    const totalTenants = totals?.tenants ?? filtered.length;
    const totalPods = 0;
    const totalAgents = 0;
    const totalOrgs = totals?.projects_total ?? 0;
    return [
      { label: isZh ? '租户总数' : 'Tenants', value: String(totalTenants), icon: Building2, color: 'text-blue-600' },
      { label: 'OpenHands Pods', value: String(totalPods), icon: Cpu, color: 'text-purple-600' },
      { label: isZh ? 'AI 代理' : 'AI Agents', value: String(totalAgents), icon: Bot, color: 'text-emerald-600' },
      { label: isZh ? '组织(项目)' : 'Organizations', value: String(totalOrgs), icon: FolderOpen, color: 'text-amber-600' }
    ];
  }, [filtered, isZh, totals]);

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Building2 className="w-6 h-6" />{isZh?'租户与组织':'Tenants & Orgs'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'多租户治理：配额、成员、域名与安全策略管理':'Multi-tenant governance: quotas, members, domains and policies'}</div>
          </div>
          <div className="flex gap-2 items-center">
            <Button variant="outline"><Download className="w-4 h-4 mr-1" />{isZh?'导出':'Export'}</Button>
            <Button variant="outline" onClick={()=>setOpen(true)}><Plus className="w-4 h-4 mr-1" />{isZh?'新建租户':'New Tenant'}</Button>
          </div>
        </div>

        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索租户/域名':'Search tenant/domain'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <div className="ml-auto flex items-center gap-2 text-sm">
              <span className="text-gray-600">{isZh?'状态':'Status'}:</span>
              <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                <Button size="sm" variant={status==='all'?'default':'outline'} onClick={()=>{ setStatus('all'); setPage(1); }}>{isZh?'全部':'All'}</Button>
                <Button size="sm" variant={status==='active'?'default':'outline'} onClick={()=>{ setStatus('active'); setPage(1); }} className="ml-1">{isZh?'正常':'Active'}</Button>
                <Button size="sm" variant={status==='suspended'?'default':'outline'} onClick={()=>{ setStatus('suspended'); setPage(1); }} className="ml-1">{isZh?'停用':'Suspended'}</Button>
              </div>
            </div>
            <Button variant="outline" onClick={() => refetchTenants()}><RefreshCw className="w-4 h-4 mr-1" />{isZh?'刷新':'Refresh'}</Button>
          </CardContent>
        </Card>

        {/* KPI Cards */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {kpis.map((k, i)=>{ const I = k.icon as any; return (
            <Card key={i} className="hover:shadow-sm transition-shadow">
              <CardHeader className="pb-2">
                <CardTitle className="text-sm flex items-center gap-2">
                  <I className={`w-4 h-4 ${k.color}`} />{k.label}
                </CardTitle>
              </CardHeader>
              <CardContent className="text-2xl font-semibold">{k.value}</CardContent>
            </Card>
          );})}
        </div>

        {/* 视图切换条（位于正文区域顶部） */}
        <div className="flex items-center justify-between mb-3">
          <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
            <Button size="sm" variant={viewTab==='tenants'?'default':'outline'} onClick={()=>setViewTab('tenants')}>{isZh?'租户列表':'Tenants'}</Button>
            <Button size="sm" variant={viewTab==='reviews'?'default':'outline'} onClick={()=>setViewTab('reviews')} className="ml-1">{isZh?'项目审核':'Project Review'}</Button>
          </div>
        </div>

        {viewTab==='tenants' ? (
        <div className="grid grid-cols-1 gap-4">
          {/* 左：租户表格（占2列） */}
          <Card>
            <CardHeader><CardTitle>{isZh?'租户列表':'Tenants'}</CardTitle></CardHeader>
            <CardContent>
              <div className="flex items-center justify-between mb-2 text-sm text-gray-600">
              <div>{isZh?'共':'Total'} {total}</div>
              <div className="flex items-center gap-2">
                <span>{isZh?'页':'Page'} {page}</span>
                <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                  <Button size="sm" variant="outline" onClick={()=>setPage(p=>Math.max(1,p-1))}>{isZh?'上一页':'Prev'}</Button>
                  <Button size="sm" variant="outline" onClick={()=>setPage(p=> (p*pageSize<total ? p+1 : p))} className="ml-1">{isZh?'下一页':'Next'}</Button>
                </div>
              </div>
              </div>
              <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="text-gray-500 border-b">
                    <th className="py-2 text-left">ID</th>
                    <th className="py-2 text-left">{isZh?'名称':'Name'}</th>
                    <th className="py-2 text-left">{isZh?'成员':'Members'}</th>
                    <th className="py-2 text-left">{isZh?'项目':'Projects'}</th>
                    <th className="py-2 text-left">Plan</th>
                    <th className="py-2 text-left">Domain</th>
                    <th className="py-2 text-left">OH Pods</th>
                    <th className="py-2 text-left">Agents</th>
                    <th className="py-2 text-left">{isZh?'状态':'Status'}</th>
                    <th className="py-2 text-left">{isZh?'操作':'Actions'}</th>
                  </tr>
                </thead>
                <tbody>
                  {loading && (
                    <tr><td className="py-3 text-gray-500" colSpan={10}>{isZh?'加载中…':'Loading…'}</td></tr>
                  )}
                  {paged.map((t: any) => (
                    <tr
                      key={t.id}
                      className={`border-b last:border-0 hover:bg-gray-50 ${selected?.id === t.id ? 'bg-blue-50/50' : ''}`}
                      onClick={() => {
                        setSelected(t);
                      }}
                    >
                      <td className="py-2">{t.id}</td>
                      <td className="py-2">
                        <div className="flex items-center gap-2">
                          <span className={`inline-block w-2 h-2 rounded-full ${t.status==='active'?'bg-emerald-500':'bg-amber-500'}`} />
                          <span className="font-medium text-gray-900">{t.name}</span>
                        </div>
                      </td>
                      <td className="py-2">{t.admins} {isZh?'管理员':'admins'} / {t.users} {isZh?'用户':'users'}</td>
                      <td className="py-2">{t.projects}</td>
                      <td className="py-2"><Badge variant="outline">{t.plan}</Badge></td>
                      <td className="py-2">{t.domain}</td>
                      <td className="py-2">{t.pods?.length ?? 0}</td>
                      <td className="py-2">{t.agents?.length ?? 0}</td>
                      <td className="py-2"><Badge variant={t.status==='active'?'default':'outline'} className={t.status==='active'?'':'text-amber-700 border-amber-200'}>{t.status}</Badge></td>
                      <td className="py-2 space-x-2">
                        <Button size="sm" variant="outline" onClick={()=>{ setCurrent(t); setDetailOpen(true); }}>{isZh?'详情/审核':'Details/Review'}</Button>
                        <Button size="sm" variant="outline">{isZh?'成员':'Members'}</Button>
                        <Button size="sm" variant="outline">{isZh?'策略':'Policies'}</Button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              </div>
            </CardContent>
          </Card>

          
        </div>
        ) : (
          <PendingProjectsFull />
        )}
      </div>

      {/* 弹屏：新建租户 */}
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="max-w-lg">
          <div className="text-lg font-semibold mb-2">{isZh?'新建租户':'Create Tenant'}</div>
          <div className="grid grid-cols-1 gap-3 text-sm">
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'租户名称':'Tenant Name'}</label>
              <Input placeholder="Acme Inc" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'自定义域名':'Custom Domain'}</label>
              <Input placeholder="acme.example" />
            </div>
            <div className="flex justify-end gap-2 pt-2">
              <Button variant="outline" onClick={()=>setOpen(false)}>{isZh?'取消':'Cancel'}</Button>
              <Button onClick={()=>setOpen(false)}>{isZh?'创建':'Create'}</Button>
            </div>
          </div>
        </DialogContent>
      </Dialog>

      {/* 弹屏：租户详情（OpenHands 主Pods、AI代理、组织=项目） */}
      <Dialog open={detailOpen} onOpenChange={setDetailOpen}>
        <DialogContent className="max-w-4xl">
          <div className="text-lg font-semibold mb-2 flex items-center gap-3">
            <span>{isZh?'租户详情':'Tenant Details'} · {current?.name}</span>
            {current?.status && <Badge variant={current?.status==='active'?'default':'outline'}>{current?.status}</Badge>}
            {current?.plan && <Badge variant="outline">Plan: {current?.plan}</Badge>}
            {current?.domain && <Badge variant="outline">{current?.domain}</Badge>}
          </div>
          <Tabs defaultValue="overview" className="w-full">
            <TabsList className="grid grid-cols-6">
              <TabsTrigger value="overview">{isZh?'概览':'Overview'}</TabsTrigger>
              <TabsTrigger value="pods">OpenHands Pods</TabsTrigger>
              <TabsTrigger value="agents">{isZh?'AI代理':'AI Agents'}</TabsTrigger>
              <TabsTrigger value="orgs">{isZh?'已上线项目':'Approved Projects'}</TabsTrigger>
              <TabsTrigger value="pending">{isZh?'待审核项目':'Pending'}</TabsTrigger>
              <TabsTrigger value="allProjects">{isZh?'全部项目':'All Projects'}</TabsTrigger>
            </TabsList>
            <TabsContent value="overview" className="mt-4 grid grid-cols-1 md:grid-cols-3 gap-3 text-sm">
              <div className="p-3 rounded border bg-white flex items-center gap-2"><Cpu className="w-4 h-4" />OpenHands Pods：{current?.pods?.length ?? 0}</div>
              <div className="p-3 rounded border bg-white flex items-center gap-2"><Bot className="w-4 h-4" />{isZh?'AI代理':'AI Agents'}：{current?.agents?.length ?? 0}</div>
              <div className="p-3 rounded border bg-white flex items-center gap-2"><FolderOpen className="w-4 h-4" />{isZh?'组织(项目)':'Organizations(Projects)'}：{current?.orgs?.length ?? 0}</div>
            </TabsContent>
            <TabsContent value="pods" className="mt-4">
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead><tr className="text-gray-500 border-b"><th className="py-2 text-left">Name</th><th className="py-2 text-left">Status</th></tr></thead>
                  <tbody>
                    {(current?.pods||[]).map((p:any,idx:number)=> (
                      <tr key={idx} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{p.name}</td><td className="py-2"><Badge variant={p.status==='Running'?'default':'outline'} className={p.status==='Running'?'':'text-rose-700 border-rose-200'}>{p.status}</Badge></td></tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </TabsContent>
            <TabsContent value="agents" className="mt-4">
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead><tr className="text-gray-500 border-b"><th className="py-2 text-left">Name</th><th className="py-2 text-left">Status</th></tr></thead>
                  <tbody>
                    {(current?.agents||[]).map((a:any,idx:number)=> (
                      <tr key={idx} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{a.name}</td><td className="py-2"><Badge variant={a.status==='Idle'?'outline':'default'} className={a.status==='Busy'?'bg-amber-500':''}>{a.status}</Badge></td></tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </TabsContent>
            <TenantProjectsByDomain domain={current?.domain} scope="approved" />
            <TenantProjectsByDomain domain={current?.domain} scope="pending" />
            <TenantProjectsByDomain domain={current?.domain} scope="all" />
          </Tabs>
        </DialogContent>
      </Dialog>
    </div>
  );
}

// 旧的紧凑项目列表（已不再使用）

function TenantProjectsByDomain({ domain, scope }:{ domain?: string; scope:'approved'|'pending'|'all' }){
  const { isZh } = useLanguage();
  const [items, setItems] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);

  const load = async () => {
    if (!domain) return;
    setLoading(true);
    try {
      if (scope === 'all') {
        const a: any = await adminApi.projects.list({ status: 'approved', domain });
        const b: any = await adminApi.projects.list({ status: 'pending', domain });
        setItems([...(a?.data?.items||a?.items||[]), ...(b?.data?.items||b?.items||[])]);
      } else {
        const res: any = await adminApi.projects.list({ status: scope, domain });
        setItems(res?.data?.items || res?.items || []);
      }
    } finally { setLoading(false); }
  };

  useEffect(()=>{ load(); }, [domain, scope]);

  const tabValue = scope === 'approved' ? 'orgs' : (scope === 'pending' ? 'pending' : 'allProjects');
  return (
    <TabsContent value={tabValue} className="mt-4">
      <div className="overflow-x-auto">
        {loading ? (
          <div className="text-gray-500">{isZh?'加载中…':'Loading…'}</div>
        ) : (
          <table className="w-full text-sm">
            <thead>
              <tr className="text-gray-500 border-b">
                <th className="py-2 text-left">ID</th>
                <th className="py-2 text-left">{isZh?'项目名称':'Project Name'}</th>
                <th className="py-2 text-left">{isZh?'状态':'Status'}</th>
                <th className="py-2 text-left">Repo</th>
                <th className="py-2 text-left">Branch</th>
              </tr>
            </thead>
            <tbody>
              {items.map((p:any)=> (
                <tr key={p.id} className="border-b last:border-0 hover:bg-gray-50">
                  <td className="py-2">{p.id}</td>
                  <td className="py-2">{p.name}</td>
                  <td className="py-2">{p.review_status || p.status || '-'}</td>
                  <td className="py-2">{p.gitlab_repo_url || '-'}</td>
                  <td className="py-2">{p.default_branch || '-'}</td>
                </tr>
              ))}
              {!loading && items.length===0 && (
                <tr><td className="py-3 text-gray-500" colSpan={5}>{isZh?'暂无数据':'No data'}</td></tr>
              )}
            </tbody>
          </table>
        )}
      </div>
    </TabsContent>
  );
}

function PendingProjectsFull(){
  const { isZh } = useLanguage();
  const [items, setItems] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [debugInfo, setDebugInfo] = useState<any>(null);
  const [q, setQ] = useState('');
  const [approvingId, setApprovingId] = useState<string|null>(null);
  const [rejectingId, setRejectingId] = useState<string|null>(null);

  const load = async () => {
    setLoading(true);
    setError(null);
    try {
      const res: any = await adminApi.projects.listPending();
      setItems(res?.data?.items || res?.items || []);
    } catch (e: any) {
      const msg = e?.message || '';
      setError(msg);
      // 控制台辅助诊断
      console.warn('[PendingProjects] load failed:', e);
    } finally { setLoading(false); }
  };
  useEffect(()=>{ load(); }, []);

  const filtered = items.filter(p => `${p.name} ${p.description||''}`.toLowerCase().includes(q.toLowerCase()));

  const onApprove = async (id: string) => {
    try { setApprovingId(id); await adminApi.projects.approve(id); await load(); } finally { setApprovingId(null); }
  };
  const onReject = async (id: string) => {
    const reason = prompt(isZh?'请输入驳回原因（可留空）':'Reject reason (optional)') || '';
    try { setRejectingId(id); await adminApi.projects.reject(id, reason); await load(); } finally { setRejectingId(null); }
  };

  return (
    <Card>
      <CardHeader><CardTitle>{isZh?'项目审核':'Project Review'}</CardTitle></CardHeader>
      <CardContent>
        <div className="flex items-center gap-3 mb-3">
          <div className="relative max-w-md flex-1 min-w-[220px]">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
            <Input value={q} onChange={e=>setQ(e.target.value)} placeholder={isZh?'搜索项目…':'Search projects…'} className="pl-9" />
          </div>
          <Button variant="outline" onClick={load}><RefreshCw className="w-4 h-4 mr-1" />{isZh?'刷新':'Refresh'}</Button>
        </div>

        {loading ? (
          <div className="text-gray-500">{isZh?'加载中…':'Loading…'}</div>
        ) : error ? (
          <div className="text-red-600 text-sm">
            {isZh ? '加载失败：' : 'Failed to load: '} {error}
            {error?.includes('403') && (
              <span className="ml-1">{isZh ? '需要管理员权限，请将您的邮箱加入 ADMIN_EMAILS 或授予管理员角色' : 'Admin permission required. Add your email to ADMIN_EMAILS or grant admin role.'}</span>
            )}
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
            {filtered.map((p:any)=> (
              <Card key={p.id} className="hover:shadow-sm">
                <CardHeader className="pb-2"><CardTitle className="text-base flex items-center justify-between"><span>{p.name}</span><Badge variant="outline">{p.review_status||p.status||'pending'}</Badge></CardTitle></CardHeader>
                <CardContent className="space-y-2 text-sm">
                  <div className="text-gray-600 line-clamp-2">{p.description || '-'}</div>
                  <div className="text-xs text-gray-500 break-all">Repo: {p.gitlab_repo_url || '-'}</div>
                  <div className="text-xs text-gray-500">{isZh?'分支':'Branch'}: {p.default_branch || '-'}</div>
                  <div className="text-xs text-gray-500">{p.owner_email || '-'} · {p.created_at ? new Date(p.created_at).toLocaleString() : ''} · {p.visibility || 'private'}</div>
                  <div><TenantStakingBadge ownerUserId={p.owner_user_id} /></div>
                  <div className="flex gap-2 pt-1">
                    <Button size="sm" variant="outline" onClick={()=>onApprove(p.id)} disabled={approvingId===p.id}>{approvingId===p.id ? (isZh?'通过中…':'Approving…') : (isZh?'通过':'Approve')}</Button>
                    <Button size="sm" variant="outline" onClick={()=>onReject(p.id)} disabled={rejectingId===p.id}>{rejectingId===p.id ? (isZh?'驳回中…':'Rejecting…') : (isZh?'驳回':'Reject')}</Button>
                  </div>
                </CardContent>
              </Card>
            ))}
            {!loading && filtered.length===0 && (
              <div className="text-gray-500">{isZh?'暂无待审项目':'No pending projects'}</div>
            )}
          </div>
        )}
        {error && (
          <div className="mt-3">
            <Button size="sm" variant="outline" onClick={async()=>{
              try { const res:any = await adminApi.projects.debugMe(); setDebugInfo(res?.data || res); }
              catch (e:any){ setDebugInfo({ error: e?.message || String(e) }); }
            }}>{isZh?'权限诊断':'Debug Access'}</Button>
            {debugInfo && (
              <pre className="mt-2 p-2 bg-gray-50 border rounded text-xs overflow-auto max-h-64">
{JSON.stringify(debugInfo, null, 2)}
              </pre>
            )}
          </div>
        )}
      </CardContent>
    </Card>
  );
}


function TenantStakingBadge({ ownerUserId }:{ ownerUserId?: string }){
  const { isZh } = useLanguage();
  const [text, setText] = useState<string>('--');
  useEffect(()=>{
    let cancelled = false;
    const run = async () => {
      if (!ownerUserId) return;
      try {
        const res: any = await adminApi.projects.getUserStaking(ownerUserId);
        const human = res?.data?.staking_amount_human ?? res?.data?.staking_amount;
        if (!cancelled) setText(human != null ? String(human) : '--');
      } catch { if (!cancelled) setText('--'); }
    };
    run();
    return () => { cancelled = true; };
  }, [ownerUserId]);
  return <Badge variant="outline" className="text-[10px]">{isZh?'质押':'Stake'}: {text}</Badge>;
}


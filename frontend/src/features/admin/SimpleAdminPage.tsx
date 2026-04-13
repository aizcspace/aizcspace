import { useEffect, useState } from 'react';
import { useLanguage } from '../../context/LanguageContext';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Activity, Users, Shield, Server, Database, BarChart3, Workflow, Globe, CreditCard, RefreshCw, Download, Search } from 'lucide-react';
import { apiClient } from '../../services/api-simple';
import { useToast } from '@/hooks/use-toast';

export function SimpleAdminPage() {
  const { isZh } = useLanguage();

  console.log('🔍 SimpleAdminPage render:', {
    isZh,
    timestamp: new Date().toISOString()
  });

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        {/* Header */}
        <div className="sticky top-0 z-30 bg-white/80 supports-[backdrop-filter]:bg-white/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Shield className="w-6 h-6" />{isZh ? '管理员后台' : 'Admin Panel'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh ? '治理平台：用户/项目/市场/工作流/部署/计费的统一运维与风控中心' : 'Ops & governance for users, projects, markets, workflows, deploy and billing'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline"><Download className="w-4 h-4 mr-1" />{isZh?'导出报表':'Export'}</Button>
            <Button><RefreshCw className="w-4 h-4 mr-1" />{isZh?'刷新':'Refresh'}</Button>
          </div>
        </div>

        {/* KPI Cards */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {[
            {icon: Users, color:'text-blue-600', zh:'活跃用户', en:'Active Users', value:'--'},
            {icon: Workflow, color:'text-emerald-600', zh:'运行工作流', en:'Running Flows', value:'--'},
            {icon: Server, color:'text-purple-600', zh:'K8S 节点', en:'K8S Nodes', value:'--'},
            {icon: CreditCard, color:'text-rose-600', zh:'本期收入(AIZ)', en:'Revenue(AIZ)', value:'--'}
          ].map((k,i)=>{
            const I = k.icon as any; return (
            <Card key={i}>
              <CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><I className={`w-4 h-4 ${k.color}`} />{isZh?k.zh:k.en}</CardTitle></CardHeader>
              <CardContent><div className="text-2xl font-semibold">{k.value}</div></CardContent>
            </Card> );
          })}
        </div>

        {/* Tabs */}
        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="overview" className="w-full">
              <TabsList className="grid grid-cols-6">
                <TabsTrigger value="overview">{isZh?'概览':'Overview'}</TabsTrigger>
                <TabsTrigger value="users">{isZh?'用户':'Users'}</TabsTrigger>
                <TabsTrigger value="projects">{isZh?'项目':'Projects'}</TabsTrigger>
                <TabsTrigger value="markets">{isZh?'市场':'Markets'}</TabsTrigger>
                <TabsTrigger value="deploy">{isZh?'部署':'Deploy'}</TabsTrigger>
                <TabsTrigger value="billing">{isZh?'计费':'Billing'}</TabsTrigger>
              </TabsList>

              <TabsContent value="overview" className="mt-4 space-y-4">
                <Card>
                  <CardHeader><CardTitle className="flex items-center gap-2"><Activity className="w-4 h-4" />{isZh?'系统健康':'System Health'}</CardTitle></CardHeader>
                  <CardContent className="grid grid-cols-1 md:grid-cols-3 gap-3 text-sm">
                    <div className="p-3 rounded border bg-white flex items-center gap-2"><BarChart3 className="w-4 h-4 text-emerald-600" />{isZh?'服务正常':'All services OK'}</div>
                    <div className="p-3 rounded border bg-white flex items-center gap-2"><Globe className="w-4 h-4 text-blue-600" />{isZh?'网关延迟：':'Gateway latency: '}--</div>
                    <div className="p-3 rounded border bg-white flex items-center gap-2"><Database className="w-4 h-4 text-purple-600" />{isZh?'数据库连接：':'DB connections: '}--</div>
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader><CardTitle>{isZh?'近7日关键指标':'Key metrics last 7 days'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="h-40 flex items-center justify-center text-gray-400 text-sm">
                      {isZh ? '暂无数据' : 'No data'}
                    </div>
                  </CardContent>
                </Card>
              </TabsContent>

              <TabsContent value="users" className="mt-4">
                <Card>
                  <CardHeader><CardTitle>{isZh?'用户列表':'Users'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="h-40 flex items-center justify-center text-gray-400 text-sm">{isZh?'暂无数据':'No data'}</div>
                  </CardContent>
                </Card>
              </TabsContent>

              <TabsContent value="projects" className="mt-4">
                <AdminPendingReviewCard />
              </TabsContent>

              <TabsContent value="markets" className="mt-4 space-y-4">
                <Card>
                  <CardHeader><CardTitle>{isZh?'API 产品':'API Products'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="h-40 flex items-center justify-center text-gray-400 text-sm">{isZh?'暂无数据':'No data'}</div>
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader><CardTitle>{isZh?'MCP 服务器':'MCP Servers'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="h-40 flex items-center justify-center text-gray-400 text-sm">{isZh?'暂无数据':'No data'}</div>
                  </CardContent>
                </Card>
              </TabsContent>

              <TabsContent value="deploy" className="mt-4 space-y-4">
                <Card>
                  <CardHeader><CardTitle>{isZh?'集群概览':'Clusters Overview'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="h-40 flex items-center justify-center text-gray-400 text-sm">{isZh?'暂无数据':'No data'}</div>
                  </CardContent>
                </Card>
                <Card>
                  <CardHeader><CardTitle>{isZh?'最近部署任务':'Recent Deploys'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="h-40 flex items-center justify-center text-gray-400 text-sm">{isZh?'暂无数据':'No data'}</div>
                  </CardContent>
                </Card>
              </TabsContent>

              <TabsContent value="billing" className="mt-4 space-y-4">
                <Card>
                  <CardHeader><CardTitle>{isZh?'分类消耗（本期）':'Category Spend (period)'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="h-40 flex items-center justify-center text-gray-400 text-sm">{isZh?'暂无数据':'No data'}</div>
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader><CardTitle>{isZh?'最新流水':'Latest Transactions'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="h-40 flex items-center justify-center text-gray-400 text-sm">{isZh?'暂无数据':'No data'}</div>
                  </CardContent>
                </Card>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

function AdminPendingReviewCard(){
  const { isZh } = useLanguage();
  const [items, setItems] = useState<any[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [q, setQ] = useState('');
  const [approvingId, setApprovingId] = useState<string|null>(null);
  const [rejectingId, setRejectingId] = useState<string|null>(null);

  const load = async () => {
    setLoading(true);
    try {
      const res: any = await (apiClient as any).adminListPendingProjects({ page: 1, limit: 12 });
      setItems(res?.data?.items || []);
    } finally { setLoading(false); }
  };
  useEffect(()=>{ load(); }, []);

  const filtered = items.filter(p => `${p.name} ${p.description||''}`.toLowerCase().includes(q.toLowerCase()));

  const onApprove = async (id: string, force = false) => {
    try { setApprovingId(id); force ? await (apiClient as any).adminForceApproveProject(id) : await (apiClient as any).adminApproveProject(id); await load(); } finally { setApprovingId(null); }
  };
  const onReject = async (id: string) => {
    const reason = prompt(isZh?'请输入驳回原因（可留空）':'Reject reason (optional)') || '';
    try { setRejectingId(id); await (apiClient as any).adminRejectProject(id, reason); await load(); } finally { setRejectingId(null); }
  };

  return (
    <Card>
      <CardHeader><CardTitle className="flex items-center justify-between"><span>{isZh?'项目审核队列':'Project Review Queue'}</span><Badge variant="outline">{filtered.length}</Badge></CardTitle></CardHeader>
      <CardContent>
        <div className="flex items-center gap-3 mb-3">
          <div className="relative max-w-md flex-1 min-w-[220px]">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
            <Input value={q} onChange={e=>setQ(e.target.value)} placeholder={isZh?'搜索项目…':'Search projects…'} className="pl-9" />
          </div>
          <Button variant="outline" onClick={load}><RefreshCw className={`w-4 h-4 mr-1 ${loading ? 'animate-spin':''}`} />{isZh?'刷新':'Refresh'}</Button>
        </div>

        {loading ? (
          <div className="text-gray-500">{isZh?'加载中…':'Loading…'}</div>
        ) : (
          <ul className="text-sm space-y-2">
            {filtered.map((p:any)=> (
              <li key={p.id} className="flex items-center justify-between p-2 border rounded">
                <div className="min-w-0">
                  <div className="font-medium text-gray-900 truncate">{p.name}</div>
                  <div className="text-xs text-gray-500 truncate">{p.gitlab_repo_url || '-'}</div>
                </div>
                <div className="space-x-2">
                  <Button size="sm" variant="outline" onClick={() => onApprove(p.id)} disabled={approvingId===p.id}>{approvingId===p.id ? (isZh?'通过中…':'Approving…') : (isZh?'通过':'Approve')}</Button>
                  <Button size="sm" variant="outline" onClick={() => onApprove(p.id, true)} disabled={approvingId===p.id}>{isZh?'强制通过':'Force'}</Button>
                  <Button size="sm" variant="outline" onClick={() => onReject(p.id)} disabled={rejectingId===p.id}>{rejectingId===p.id ? (isZh?'驳回中…':'Rejecting…') : (isZh?'驳回':'Reject')}</Button>
                </div>
              </li>
            ))}
            {!loading && filtered.length===0 && (
              <li className="p-2 text-gray-500">{isZh?'暂无待审项目':'No pending projects'}</li>
            )}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}

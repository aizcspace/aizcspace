import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Building, Search, Users, Workflow, Globe, RefreshCw } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { useNavigationAdapter } from '@/packages/core/platform';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminOrgsPage(){
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState(false);
  const [current, setCurrent] = useState<any>(null);
  const [filter, setFilter] = useState<'all'|'active'|'review'>('all');
  const [page, setPage] = useState(1);
  const pageSize = 20;

  // 获取组织列表
  const { data: orgsData, isLoading: orgsLoading, refetch: refetchOrgs } = useQuery({
    queryKey: ['admin-organizations', page, pageSize, q, filter],
    queryFn: () => adminApi.organizations.list({
      page,
      limit: pageSize,
      ...(q && { search: q }),
      ...(filter !== 'all' && { status: filter }),
    }),
  });

  const data = orgsData?.organizations || [];
  const filtered = data
    .filter((p: any) => (filter === 'all') || (filter === 'active' ? p.status === 'active' : p.status === 'review'))
    .filter((p: any) => !q || (p.name || '').includes(q) || (p.tenant || '').includes(q) || (p.id || '').includes(q));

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
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Building className="w-6 h-6" />{isZh?'组织（以项目为单位）':'Organizations (Projects)'} </div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'组织=项目；用于跨租户的项目级治理、成员与工流监管':'Org equals Project; cross-tenant governance for members and workflows.'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={() => refetchOrgs()}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
            <Button variant="outline">{isZh ? '导出' : 'Export'}</Button>
          </div>
        </div>

        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索项目/组织/租户':'Search project/org/tenant'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <div className="flex items-center gap-2 text-xs">
              <Button variant={filter==='all'?'default':'outline'} size="sm" onClick={()=>setFilter('all')}>{isZh?'全部':'All'}</Button>
              <Button variant={filter==='active'?'default':'outline'} size="sm" onClick={()=>setFilter('active')}>{isZh?'活跃':'Active'}</Button>
              <Button variant={filter==='review'?'default':'outline'} size="sm" onClick={()=>setFilter('review')}>{isZh?'审核中':'Review'}</Button>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader><CardTitle>{isZh ? '组织列表' : 'Organizations'}</CardTitle></CardHeader>
          <CardContent>
            {orgsLoading ? (
              <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                {isZh ? '加载中...' : 'Loading...'}
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="text-gray-500 border-b">
                      <th className="py-2 text-left">ID</th>
                      <th className="py-2 text-left">{isZh ? '项目/组织名' : 'Project/Org'}</th>
                      <th className="py-2 text-left">{isZh ? '所属租户' : 'Tenant'}</th>
                      <th className="py-2 text-left">{isZh ? '成员' : 'Members'}</th>
                      <th className="py-2 text-left">Workflows</th>
                      <th className="py-2 text-left">{isZh ? '状态' : 'Status'}</th>
                      <th className="py-2 text-left">{isZh ? '操作' : 'Actions'}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filtered.map((p: any) => (
                      <tr key={p.id || p.projectId} className="border-b last:border-0 hover:bg-gray-50">
                        <td className="py-2">{p.id || p.projectId || '-'}</td>
                        <td className="py-2">{p.name || p.title || '-'}</td>
                        <td className="py-2">{p.tenant || p.tenantName || '-'}</td>
                        <td className="py-2">{p.members || p.memberCount || 0}</td>
                        <td className="py-2">{p.workflows || p.workflowCount || 0}</td>
                        <td className="py-2">
                          <Badge variant={p.status === 'active' ? 'default' : 'outline'} className={p.status === 'review' ? 'text-amber-700 border-amber-200' : ''}>
                            {p.status || 'unknown'}
                          </Badge>
                        </td>
                        <td className="py-2 space-x-2">
                          <Button size="sm" variant="outline" onClick={() => { setCurrent(p); setOpen(true); }}>
                            {isZh ? '详情' : 'Details'}
                          </Button>
                          <Button size="sm" variant="outline" onClick={() => navigation.push(`/console/projects/${(p.id || p.projectId || '').replace('P-', '')}`)}>
                            {isZh ? '打开控制台' : 'Open Console'}
                          </Button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            {!orgsLoading && filtered.length > 0 && (
              <div className="flex items-center justify-end gap-2 mt-4 text-sm">
                <Button variant="outline" size="sm" onClick={() => setPage(Math.max(1, page - 1))} disabled={page === 1}>
                  {isZh ? '上一页' : 'Prev'}
                </Button>
                <span>{page}</span>
                <Button variant="outline" size="sm" onClick={() => setPage(page + 1)} disabled={filtered.length < pageSize}>
                  {isZh ? '下一页' : 'Next'}
                </Button>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {/* 弹屏：组织详情 */}
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="max-w-3xl">
          <div className="text-lg font-semibold mb-2">{isZh?'组织详情':'Organization Details'} · {current?.name}</div>
          <Tabs defaultValue="overview" className="w-full">
            <TabsList className="grid grid-cols-3">
              <TabsTrigger value="overview">{isZh?'概览':'Overview'}</TabsTrigger>
              <TabsTrigger value="members">{isZh?'成员':'Members'}</TabsTrigger>
              <TabsTrigger value="workflows">Workflows</TabsTrigger>
            </TabsList>
            <TabsContent value="overview" className="mt-4 grid grid-cols-1 md:grid-cols-3 gap-3 text-sm">
              <div className="p-3 rounded border bg-white flex items-center gap-2"><Users className="w-4 h-4" />{isZh?'成员':'Members'}：{current?.members}</div>
              <div className="p-3 rounded border bg-white flex items-center gap-2"><Workflow className="w-4 h-4" />Workflows：{current?.workflows}</div>
              <div className="p-3 rounded border bg-white flex items-center gap-2"><Globe className="w-4 h-4" />Domain：{current?.domain}</div>
            </TabsContent>
            <TabsContent value="members" className="mt-4">
              <div className="text-sm text-gray-600">{isZh?'成员列表':'Members'}</div>
            </TabsContent>
            <TabsContent value="workflows" className="mt-4">
              <div className="text-sm text-gray-600">{isZh?'工作流列表':'Workflows'}</div>
            </TabsContent>
          </Tabs>
        </DialogContent>
      </Dialog>
    </div>
  );
}



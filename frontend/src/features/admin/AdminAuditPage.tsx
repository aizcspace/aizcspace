import { useState } from 'react';
import { useQuery, useMutation } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { useLanguage } from '../../context/LanguageContext';
import { FileText, Search, Filter, Download, RefreshCw } from 'lucide-react';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminAuditPage(){
  const { isZh } = useLanguage();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [page, setPage] = useState(1);
  const pageSize = 20;

  // 获取审计事件
  const { data: eventsData, isLoading: eventsLoading, refetch: refetchEvents } = useQuery({
    queryKey: ['admin-audit-events', page, pageSize, q],
    queryFn: () => adminApi.audit.getEvents({
      page,
      limit: pageSize,
      ...(q && { user: q }),
    }),
  });

  // 获取实体统计
  const { data: entitiesData, isLoading: entitiesLoading } = useQuery({
    queryKey: ['admin-audit-entities'],
    queryFn: () => adminApi.audit.getEntities(),
  });

  // 获取用户统计
  const { data: usersData, isLoading: usersLoading } = useQuery({
    queryKey: ['admin-audit-users'],
    queryFn: () => adminApi.audit.getUsers(),
  });

  // 获取会话统计
  const { data: sessionsData, isLoading: sessionsLoading } = useQuery({
    queryKey: ['admin-audit-sessions'],
    queryFn: () => adminApi.audit.getSessions(),
  });

  // 导出审计日志
  const exportMutation = useMutation({
    mutationFn: (params: { format: 'csv' | 'json'; start?: string; end?: string }) => 
      adminApi.export.exportAudit(params),
    onSuccess: (data) => {
      // 处理导出文件下载
      if (data.downloadUrl) {
        window.open(data.downloadUrl, '_blank');
      }
    },
  });

  const events = eventsData?.events || [];
  const entities = entitiesData?.entities || [];
  const users = usersData?.users || [];
  const sessions = sessionsData?.sessions || [];

  // 计算KPI
  const kpis = [
    { 
      label: isZh ? '24h 审计事件' : 'Events(24h)', 
      value: eventsData?.total24h?.toLocaleString() || events.length.toString() 
    },
    { 
      label: isZh ? '失败/拒绝' : 'Denied', 
      value: events.filter((e: any) => e.result === 'denied' || e.result === 'failed').length.toString() 
    },
    { 
      label: isZh ? '用户参与' : 'Users', 
      value: users.length.toString() 
    },
    { 
      label: isZh ? '实体覆盖' : 'Entities', 
      value: entities.length.toString() 
    },
  ];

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
        {/* Header */}
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><FileText className="w-6 h-6" />{isZh?'审计与合规可追溯':'Audit & Traceability'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'事件/实体/用户/会话 · 过滤与导出 · 政策':'Events/Entities/Users/Sessions · Filters & Exports · Policies'}</div>
          </div>
          <div className="flex gap-2">
            <Button 
              variant="outline" 
              onClick={() => exportMutation.mutate({ format: 'csv' })}
              disabled={exportMutation.isPending}
            >
              <Download className="w-4 h-4 mr-1" />
              {isZh ? '导出' : 'Export'}
            </Button>
            <Button onClick={() => {
              refetchEvents();
            }}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </div>
        </div>

        {/* Toolbar */}
        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2 flex-wrap">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索用户/实体/动作/IP':'Search user/entity/action/ip'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <Button variant="outline"><Filter className="w-4 h-4 mr-1" />{isZh?'筛选':'Filter'}</Button>
          </CardContent>
        </Card>

        {/* KPI */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {kpis.map((k, i) => (
            <Card key={i}>
              <CardHeader className="pb-2">
                <CardTitle className="text-sm">{k.label}</CardTitle>
              </CardHeader>
              <CardContent className="text-2xl font-semibold">
                {eventsLoading ? '...' : k.value}
              </CardContent>
            </Card>
          ))}
        </div>

        {/* Tabs */}
        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="events" className="w-full">
              <TabsList className="grid grid-cols-7">
                <TabsTrigger value="events">{isZh?'事件':'Events'}<Badge variant="outline" className="ml-2">{events.length}</Badge></TabsTrigger>
                <TabsTrigger value="entities">{isZh?'实体':'Entities'}<Badge variant="outline" className="ml-2">{entities.length}</Badge></TabsTrigger>
                <TabsTrigger value="users">{isZh?'用户':'Users'}<Badge variant="outline" className="ml-2">{users.length}</Badge></TabsTrigger>
                <TabsTrigger value="sessions">{isZh?'会话':'Sessions'}<Badge variant="outline" className="ml-2">{sessions.length}</Badge></TabsTrigger>
                <TabsTrigger value="exports">{isZh?'导出':'Exports'}</TabsTrigger>
                <TabsTrigger value="policies">{isZh?'政策':'Policies'}</TabsTrigger>
                <TabsTrigger value="settings">{isZh?'设置':'Settings'}</TabsTrigger>
              </TabsList>

              {/* Events */}
              <TabsContent value="events" className="mt-4">
                <div className="overflow-x-auto">
                  {eventsLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">Time</th>
                          <th className="py-2 text-left">User</th>
                          <th className="py-2 text-left">Entity</th>
                          <th className="py-2 text-left">Action</th>
                          <th className="py-2 text-left">Result</th>
                          <th className="py-2 text-left">IP</th>
                          <th className="py-2 text-left">UA</th>
                        </tr>
                      </thead>
                      <tbody>
                        {events.filter((e: any) => !q || Object.values(e).join(' ').toLowerCase().includes(q.toLowerCase())).map((e: any) => (
                          <tr key={e.id || e.eventId} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{e.timestamp || e.ts || e.time || '-'}</td>
                            <td className="py-2">{e.user || e.userId || '-'}</td>
                            <td className="py-2">{e.entity || e.entityId || '-'}</td>
                            <td className="py-2">{e.action || '-'}</td>
                            <td className="py-2">
                              <Badge variant={e.result === 'ok' || e.result === 'success' ? 'default' : 'outline'} className={e.result !== 'ok' && e.result !== 'success' ? 'text-rose-700 border-rose-200' : ''}>
                                {e.result || 'unknown'}
                              </Badge>
                            </td>
                            <td className="py-2">{e.ip || e.ipAddress || '-'}</td>
                            <td className="py-2 text-xs text-gray-600">{e.userAgent || e.ua || '-'}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                  {!eventsLoading && events.length > 0 && (
                    <div className="flex items-center justify-end gap-2 mt-4 text-sm">
                      <Button variant="outline" size="sm" onClick={() => setPage(Math.max(1, page - 1))} disabled={page === 1}>
                        {isZh ? '上一页' : 'Prev'}
                      </Button>
                      <span>{page}</span>
                      <Button variant="outline" size="sm" onClick={() => setPage(page + 1)} disabled={events.length < pageSize}>
                        {isZh ? '下一页' : 'Next'}
                      </Button>
                    </div>
                  )}
                </div>
              </TabsContent>

              {/* Entities */}
              <TabsContent value="entities" className="mt-4">
                <div className="overflow-x-auto">
                  {entitiesLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">Type</th>
                          <th className="py-2 text-left">ID</th>
                          <th className="py-2 text-left">Events</th>
                          <th className="py-2 text-left">Last</th>
                        </tr>
                      </thead>
                      <tbody>
                        {entities.filter((e: any) => !q || Object.values(e).join(' ').toLowerCase().includes(q.toLowerCase())).map((e: any) => (
                          <tr key={e.id || e.entityId} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{e.type || e.entityType || '-'}</td>
                            <td className="py-2">{e.id || e.entityId || '-'}</td>
                            <td className="py-2">{e.events || e.eventCount || 0}</td>
                            <td className="py-2">{e.last || e.lastEvent || e.lastActivity || '-'}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              {/* Users */}
              <TabsContent value="users" className="mt-4">
                <div className="overflow-x-auto">
                  {usersLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">ID</th>
                          <th className="py-2 text-left">User</th>
                          <th className="py-2 text-left">Roles</th>
                          <th className="py-2 text-left">Events</th>
                          <th className="py-2 text-left">Last</th>
                        </tr>
                      </thead>
                      <tbody>
                        {users.filter((u: any) => !q || Object.values(u).join(' ').toLowerCase().includes(q.toLowerCase())).map((u: any) => (
                          <tr key={u.id || u.userId} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{u.id || u.userId || '-'}</td>
                            <td className="py-2">{u.name || u.username || u.email || '-'}</td>
                            <td className="py-2">{Array.isArray(u.roles) ? u.roles.join(', ') : (u.roles || '-')}</td>
                            <td className="py-2">{u.events || u.eventCount || 0}</td>
                            <td className="py-2">{u.last || u.lastEvent || u.lastActivity || '-'}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              {/* Sessions */}
              <TabsContent value="sessions" className="mt-4">
                <div className="overflow-x-auto">
                  {sessionsLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">Session</th>
                          <th className="py-2 text-left">User</th>
                          <th className="py-2 text-left">IP</th>
                          <th className="py-2 text-left">UA</th>
                          <th className="py-2 text-left">Start</th>
                          <th className="py-2 text-left">Last</th>
                          <th className="py-2 text-left">Status</th>
                        </tr>
                      </thead>
                      <tbody>
                        {sessions.filter((s: any) => !q || Object.values(s).join(' ').toLowerCase().includes(q.toLowerCase())).map((s: any) => (
                          <tr key={s.id || s.sessionId} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{s.id || s.sessionId || '-'}</td>
                            <td className="py-2">{s.user || s.userId || '-'}</td>
                            <td className="py-2">{s.ip || s.ipAddress || '-'}</td>
                            <td className="py-2 text-xs text-gray-600">{s.userAgent || s.ua || '-'}</td>
                            <td className="py-2">{s.start || s.startedAt || '-'}</td>
                            <td className="py-2">{s.last || s.lastActivity || s.lastAccess || '-'}</td>
                            <td className="py-2">
                              <Badge variant={s.status === 'active' ? 'default' : 'outline'} className={s.status !== 'active' ? 'text-gray-700' : ''}>
                                {s.status || 'unknown'}
                              </Badge>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              {/* Exports */}
              <TabsContent value="exports" className="mt-4 space-y-3">
                <div className="h-40 bg-gray-50 rounded border flex items-center justify-center text-gray-400 text-sm">{isZh?'导出作业列表':'Export jobs list'}</div>
              </TabsContent>

              {/* Policies */}
              <TabsContent value="policies" className="mt-4 space-y-3">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'可见性与留存策略':'Visibility & Retention'}</CardTitle></CardHeader>
                  <CardContent className="text-sm text-gray-600">{isZh?'审计对管理员可见；普通用户可见自身事件。':'Admins can view all; users can view self.'}</CardContent>
                </Card>
              </TabsContent>

              {/* Settings */}
              <TabsContent value="settings" className="mt-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
                  <Card>
                    <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'脱敏与掩码':'Masking'}</CardTitle></CardHeader>
                    <CardContent className="space-y-3">
                      <label className="flex items-center gap-2"><input type="checkbox" defaultChecked />{isZh?'掩码邮箱与钱包地址':'Mask emails & wallet addresses'}</label>
                      <label className="flex items-center gap-2"><input type="checkbox" defaultChecked />{isZh?'掩码密钥/Token':'Mask secrets/tokens'}</label>
                    </CardContent>
                  </Card>
                  <Card>
                    <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'导出与可见范围':'Export & Visibility'}</CardTitle></CardHeader>
                    <CardContent className="space-y-3">
                      <label className="flex items-center gap-2"><input type="checkbox" defaultChecked />{isZh?'管理员可导出':'Admins can export'}</label>
                      <label className="flex items-center gap-2"><input type="checkbox" />{isZh?'项目 Owner 可导出':'Project owners can export'}</label>
                    </CardContent>
                  </Card>
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}



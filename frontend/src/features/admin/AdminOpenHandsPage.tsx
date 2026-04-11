import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import { Server, Pause, RotateCcw, RefreshCw, Search } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminOpenHandsPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);

  // 获取运行时会话列表
  const { data: sessionsData, isLoading: sessionsLoading, refetch: refetchSessions } = useQuery({
    queryKey: ['admin-openhands-sessions', q],
    queryFn: () => adminApi.openhands.getSessions({
      ...(q && { search: q }),
    }),
  });

  // 获取会话统计
  useQuery({
    queryKey: ['admin-openhands-stats'],
    queryFn: () => adminApi.openhands.getStats(),
  });

  // 停止会话
  const stopSessionMutation = useMutation({
    mutationFn: (id: string) => adminApi.openhands.stopSession(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-openhands-sessions'] });
    },
  });

  const runners = sessionsData?.sessions || [];
  const queues: any[] = []; // 队列数据可以从stats获取
  const projects: any[] = []; // 项目数据可以从stats获取

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        <div className="flex items-center justify-between mb-4">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Server className="w-6 h-6" />{isZh?'OpenHands 运行中心':'OpenHands Operations'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'全局执行器/队列/项目用量与版本发布':'Global runners, queues, usage and releases'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={() => refetchSessions()}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
            <Button variant="outline">
              <RotateCcw className="w-4 h-4 mr-1" />
              {isZh ? '回滚' : 'Rollback'}
            </Button>
          </div>
        </div>

        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索runner/队列/项目':'Search runner/queue/project'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="runners" className="w-full">
              <TabsList className="grid grid-cols-4">
                <TabsTrigger value="runners">{isZh?'执行器/Runner':'Runners'}</TabsTrigger>
                <TabsTrigger value="queues">{isZh?'队列/任务':'Queues'}</TabsTrigger>
                <TabsTrigger value="projects">{isZh?'项目用量':'Projects'}</TabsTrigger>
                <TabsTrigger value="versions">{isZh?'版本与发布':'Versions'}</TabsTrigger>
              </TabsList>

              <TabsContent value="runners" className="mt-4">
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
                          <th className="py-2 text-left">ID</th>
                          <th className="py-2 text-left">Replicas</th>
                          <th className="py-2 text-left">CPU</th>
                          <th className="py-2 text-left">MEM</th>
                          <th className="py-2 text-left">Queue</th>
                          <th className="py-2 text-left">Version</th>
                          <th className="py-2 text-left">Status</th>
                          <th className="py-2 text-left">Actions</th>
                        </tr>
                      </thead>
                      <tbody>
                        {runners.filter((r: any) => !q || (r.id || r.sessionId || '').includes(q)).map((r: any) => (
                          <tr key={r.id || r.sessionId} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{r.id || r.sessionId || '-'}</td>
                            <td className="py-2">{r.replicas || r.instanceCount || '-'}</td>
                            <td className="py-2">{r.cpu || r.cpuUsage || '-'}</td>
                            <td className="py-2">{r.mem || r.memoryUsage || '-'}</td>
                            <td className="py-2">{r.queue || r.queueSize || '-'}</td>
                            <td className="py-2">{r.version || '-'}</td>
                            <td className="py-2">
                              <Badge variant={r.status === 'running' ? 'default' : 'outline'}>
                                {r.status || 'unknown'}
                              </Badge>
                            </td>
                            <td className="py-2 space-x-2">
                              <Button 
                                size="sm" 
                                variant="outline"
                                onClick={() => stopSessionMutation.mutate(r.id || r.sessionId)}
                                disabled={stopSessionMutation.isPending}
                              >
                                <Pause className="w-4 h-4" />
                              </Button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="queues" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Name</th><th className="py-2 text-left">Pending</th><th className="py-2 text-left">Rate</th><th className="py-2 text-left">Fail</th><th className="py-2 text-left">Retry</th></tr></thead><tbody>{queues.filter(c=>!q||c.name.includes(q)).map(c=> (<tr key={c.name} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{c.name}</td><td className="py-2">{c.pending}</td><td className="py-2">{c.rate}</td><td className="py-2">{c.fail}</td><td className="py-2">{c.retry}</td></tr>))}</tbody></table>
                </div>
              </TabsContent>

              <TabsContent value="projects" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Project</th><th className="py-2 text-left">Jobs</th><th className="py-2 text-left">Success</th><th className="py-2 text-left">P95</th></tr></thead><tbody>{projects.filter(p=>!q||p.id.includes(q)).map(p=> (<tr key={p.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{p.id}</td><td className="py-2">{p.jobs}</td><td className="py-2">{p.success}</td><td className="py-2">{p.p95}</td></tr>))}</tbody></table>
                </div>
              </TabsContent>

              <TabsContent value="versions" className="mt-4">
                <div className="h-40 bg-gray-50 border rounded flex items-center justify-center text-gray-400 text-sm">{isZh?'版本与发布占位：当前/可用版本、变更、滚动升级/回滚':'Releases placeholder: current/available versions, changes, rollout/rollback'}</div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}



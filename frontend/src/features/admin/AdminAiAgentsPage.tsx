import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Bot, HeartPulse, Shield, Search, RefreshCw, Play, Pause, StopCircle, Upload } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminAiAgentsPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [openPublish, setOpenPublish] = useState(false);
  const [openPolicy, setOpenPolicy] = useState(false);

  // 获取AI代理列表
  const { data: agentsData, isLoading: agentsLoading, refetch: refetchAgents } = useQuery({
    queryKey: ['admin-ai-agents', q],
    queryFn: () => adminApi.aiAgents.list(),
  });

  // 获取代理统计（暂未使用）
  // const { data: statsData } = useQuery({
  //   queryKey: ['admin-ai-agents-stats'],
  //   queryFn: () => adminApi.aiAgents.getStatistics(),
  // });

  // 发布工作流相关状态
  const [tpl, setTpl] = useState('ETL Pipeline');
  const [tplVer, setTplVer] = useState('v1');
  const [wfName, setWfName] = useState('');
  const [projectId, setProjectId] = useState('');
  const [namespace, setNamespace] = useState('default');
  const [visibility, setVisibility] = useState<'project'|'org'|'public'>('project');
  const [editable, setEditable] = useState(false);
  const [tags, setTags] = useState('');
  const [envVars, setEnvVars] = useState('');
  const [secrets, setSecrets] = useState('');
  const [cpu, setCpu] = useState('');
  const [mem, setMem] = useState('');
  const [rolloutMode, setRolloutMode] = useState<'now'|'canary'|'schedule'>('now');
  const [canaryPercent, setCanaryPercent] = useState('');
  const [scheduleAt, setScheduleAt] = useState('');
  const [notes, setNotes] = useState('');

  const canSubmit = wfName.trim() !== '' && projectId.trim() !== '';

  // 更新代理状态
  const updateAgentStatusMutation = useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) => 
      adminApi.aiAgents.updateStatus(id, status),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-ai-agents'] });
    },
  });

  const agents = agentsData?.agents || [];
  const flows: any[] = []; // 工作流数据可以从workflows API获取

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
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Bot className="w-6 h-6" />{isZh?'AI 代理与自动化':'AI Agents & Automation'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'代理/工作流 · 启停与调度 · 健康与日志':'Agents/Flows · Control & Scheduling · Health & Logs'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={()=>setOpenPolicy(true)}><Shield className="w-4 h-4 mr-1" />{isZh?'策略':'Policies'}</Button>
            <Button onClick={()=>setOpenPublish(true)}><Upload className="w-4 h-4 mr-1" />{isZh?'发布平台工作流':'Publish Workflow'}</Button>
          </div>
        </div>

        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2 flex-wrap">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索代理/工作流/项目':'Search agent/workflow/project'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <Button variant="outline" onClick={() => refetchAgents()}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="agents" className="w-full">
              <TabsList className="grid grid-cols-4">
                <TabsTrigger value="agents">{isZh?'代理':'Agents'} <Badge variant="outline" className="ml-1">{agents.length}</Badge></TabsTrigger>
                <TabsTrigger value="workflows">{isZh?'工作流':'Workflows'} <Badge variant="outline" className="ml-1">{flows.length}</Badge></TabsTrigger>
                <TabsTrigger value="health">{isZh?'健康':'Health'}</TabsTrigger>
                <TabsTrigger value="logs">{isZh?'日志':'Logs'}</TabsTrigger>
              </TabsList>

              <TabsContent value="agents" className="mt-4">
                <div className="overflow-x-auto">
                  {agentsLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">ID</th>
                          <th className="py-2 text-left">Name</th>
                          <th className="py-2 text-left">Project</th>
                          <th className="py-2 text-left">Version</th>
                          <th className="py-2 text-left">CPU%</th>
                          <th className="py-2 text-left">Mem%</th>
                          <th className="py-2 text-left">Tasks</th>
                          <th className="py-2 text-left">Status</th>
                          <th className="py-2 text-left">Updated</th>
                          <th className="py-2 text-left">{isZh ? '操作' : 'Actions'}</th>
                        </tr>
                      </thead>
                      <tbody>
                        {agents.filter((a: any) => !q || [a.name, a.project].join(' ').toLowerCase().includes(q.toLowerCase())).map((a: any) => (
                          <tr key={a.id || a.agentId} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{a.id || a.agentId}</td>
                            <td className="py-2">{a.name || '-'}</td>
                            <td className="py-2">{a.project || a.projectId || '-'}</td>
                            <td className="py-2">{a.version || '-'}</td>
                            <td className="py-2">{a.cpu || a.cpuUsage || 0}%</td>
                            <td className="py-2">{a.mem || a.memoryUsage || 0}%</td>
                            <td className="py-2">{a.tasks || a.taskCount || 0}</td>
                            <td className="py-2">
                              <Badge variant={a.status === 'running' ? 'default' : 'outline'} className={a.status === 'degraded' ? 'text-amber-700 border-amber-200' : a.status === 'stopped' ? 'text-rose-700 border-rose-200' : ''}>
                                {a.status || 'unknown'}
                              </Badge>
                            </td>
                            <td className="py-2">{a.updated || a.updatedAt || '-'}</td>
                            <td className="py-2 space-x-2">
                              <Button 
                                size="sm" 
                                variant="outline"
                                onClick={() => updateAgentStatusMutation.mutate({ id: a.id || a.agentId, status: 'running' })}
                                disabled={updateAgentStatusMutation.isPending}
                              >
                                <Play className="w-4 h-4" />
                              </Button>
                              <Button 
                                size="sm" 
                                variant="outline"
                                onClick={() => updateAgentStatusMutation.mutate({ id: a.id || a.agentId, status: 'paused' })}
                                disabled={updateAgentStatusMutation.isPending}
                              >
                                <Pause className="w-4 h-4" />
                              </Button>
                              <Button 
                                size="sm" 
                                variant="outline"
                                onClick={() => updateAgentStatusMutation.mutate({ id: a.id || a.agentId, status: 'stopped' })}
                                disabled={updateAgentStatusMutation.isPending}
                              >
                                <StopCircle className="w-4 h-4" />
                              </Button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="workflows" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Name</th><th className="py-2 text-left">Project</th><th className="py-2 text-left">Runs(Today)</th><th className="py-2 text-left">Avg Latency</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">Updated</th></tr></thead>
                    <tbody>
                      {flows.filter(f=>!q || [f.name,f.project].join(' ').toLowerCase().includes(q.toLowerCase())).map(f=> (
                        <tr key={f.id} className="border-b last:border-0 hover:bg-gray-50">
                          <td className="py-2">{f.id}</td>
                          <td className="py-2">{f.name}</td>
                          <td className="py-2">{f.project}</td>
                          <td className="py-2">{f.runsToday}</td>
                          <td className="py-2">{f.avgLatency}</td>
                          <td className="py-2"><Badge variant={f.status==='healthy'?'default':'outline'} className={f.status==='degraded'?'text-amber-700 border-amber-200':''}>{f.status}</Badge></td>
                          <td className="py-2">{f.updated}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="health" className="mt-4">
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-sm">
                  {[{name:'Agent avg latency', val:'120ms'},{name:'Workflow success', val:'99.2%'},{name:'Queue backlog', val:'12'}].map((h,i)=> (
                    <Card key={i}><CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><HeartPulse className="w-4 h-4" />{h.name}</CardTitle></CardHeader><CardContent className="text-xl font-semibold">{h.val}</CardContent></Card>
                  ))}
                </div>
              </TabsContent>

              <TabsContent value="logs" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Time</th><th className="py-2 text-left">Subject</th><th className="py-2 text-left">Action</th><th className="py-2 text-left">Result</th></tr></thead>
                    <tbody>
                      {[['09:20','DeployAgent','start','ok'],['09:05','CI/CD Pipeline','run','ok']].map((l,i)=> (
                        <tr key={i} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{l[0]}</td><td className="py-2">{l[1]}</td><td className="py-2">{l[2]}</td><td className="py-2"><Badge variant={l[3]==='ok'?'default':'outline'}>{l[3]}</Badge></td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>

      {/* 策略弹屏（演示） */}
      <Dialog open={openPolicy} onOpenChange={setOpenPolicy}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'策略与访问控制（演示）':'Policies & Access (demo)'}</div>
          <div className="text-sm text-gray-600">{isZh?'可设置：并发/速率、租户白名单、敏感操作审批等':'Set concurrency/rate, tenant whitelist, approvals for sensitive ops'}</div>
        </DialogContent>
      </Dialog>

      {/* 发布平台工作流到用户项目（演示） */}
      <Dialog open={openPublish} onOpenChange={setOpenPublish}>
        <DialogContent className="max-w-3xl">
          <div className="text-lg font-semibold mb-2">{isZh?'发布平台工作流':'Publish Platform Workflow'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'模板':'Template'}</label>
              <select className="w-full border rounded px-2 py-1" value={tpl} onChange={(e)=>setTpl(e.target.value)}>
                <option value="ETL Pipeline">ETL Pipeline</option>
                <option value="CI/CD Demo">CI/CD Demo</option>
                <option value="RAG Knowledge">RAG Knowledge</option>
              </select>
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'模板版本':'Template Version'}</label>
              <select className="w-full border rounded px-2 py-1" value={tplVer} onChange={(e)=>setTplVer(e.target.value)}>
                <option value="v1">v1</option>
                <option value="v2">v2</option>
              </select>
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'工作流名称':'Workflow Name'}</label>
              <Input value={wfName} onChange={(e)=>setWfName(e.target.value)} placeholder="My Workflow" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'目标项目ID':'Target Project ID'}</label>
              <Input value={projectId} onChange={(e)=>setProjectId(e.target.value)} placeholder="P-101" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Namespace</label>
              <Input value={namespace} onChange={(e)=>setNamespace(e.target.value)} placeholder="default" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'可见性':'Visibility'}</label>
              <select className="w-full border rounded px-2 py-1" value={visibility} onChange={(e)=>setVisibility(e.target.value as any)}>
                <option value="project">{isZh?'项目内':'Project'}</option>
                <option value="org">{isZh?'组织内':'Organization'}</option>
                <option value="public">{isZh?'平台公开':'Public'}</option>
              </select>
            </div>
            <div className="col-span-2 flex items-center gap-2">
              <input id="editable" type="checkbox" checked={editable} onChange={(e)=>setEditable(e.target.checked)} />
              <label htmlFor="editable">{isZh?'用户可编辑':'Editable by user'}</label>
            </div>
            <div className="col-span-2">
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'标签(逗号分隔)':'Tags (comma separated)'}</label>
              <Input value={tags} onChange={(e)=>setTags(e.target.value)} placeholder="etl, nightly" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'环境变量(k=v;换行)':'Env Vars (k=v; newline)'}</label>
              <textarea className="w-full border rounded px-2 py-1 h-24" value={envVars} onChange={(e)=>setEnvVars(e.target.value)} />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'密钥引用(一行一条)':'Secret Refs (one per line)'}</label>
              <textarea className="w-full border rounded px-2 py-1 h-24" value={secrets} onChange={(e)=>setSecrets(e.target.value)} />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">CPU</label>
              <Input value={cpu} onChange={(e)=>setCpu(e.target.value)} placeholder="500m" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Memory</label>
              <Input value={mem} onChange={(e)=>setMem(e.target.value)} placeholder="512Mi" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'发布方式':'Rollout Mode'}</label>
              <select className="w-full border rounded px-2 py-1" value={rolloutMode} onChange={(e)=>setRolloutMode(e.target.value as any)}>
                <option value="now">{isZh?'立即':'Now'}</option>
                <option value="canary">{isZh?'灰度':'Canary'}</option>
                <option value="schedule">{isZh?'定时':'Schedule'}</option>
              </select>
            </div>
            {rolloutMode==='canary' && (
              <div>
                <label className="text-gray-600 text-sm mb-1 block">{isZh?'灰度比例(%)':'Canary %'}</label>
                <Input value={canaryPercent} onChange={(e)=>setCanaryPercent(e.target.value)} placeholder="20" />
              </div>
            )}
            {rolloutMode==='schedule' && (
              <div className="col-span-2">
                <label className="text-gray-600 text-sm mb-1 block">{isZh?'执行时间(ISO)':'Schedule At (ISO)'}</label>
                <Input value={scheduleAt} onChange={(e)=>setScheduleAt(e.target.value)} placeholder="2025-09-02T09:30:00Z" />
              </div>
            )}
            <div className="col-span-2">
              <label className="text-gray-600 text-sm mb-1 block">{isZh?'备注':'Notes'}</label>
              <Input value={notes} onChange={(e)=>setNotes(e.target.value)} placeholder={isZh?'将以快照发布，支持回滚':'Snapshot will be created for rollback'} />
            </div>
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenPublish(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button disabled={!canSubmit} onClick={()=>{ console.log('publish', {tpl,tplVer,wfName,projectId,namespace,editable,visibility,tags,envVars,secrets,cpu,mem,rolloutMode,canaryPercent,scheduleAt,notes}); setOpenPublish(false); }}>{isZh?'发布到用户项目':'Publish to User Project'}</Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}



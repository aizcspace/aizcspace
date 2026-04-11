import { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Layers, RefreshCw, Search, Upload, Play, StopCircle, FileText } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminWorkflowsPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [openRelease, setOpenRelease] = useState(false);
  const [openRun, setOpenRun] = useState(false);
  const [openLogs, setOpenLogs] = useState(false);
  const [releaseDraft, setReleaseDraft] = useState<any>({ template:'', version:'', target:'project:P-101', namespace:'default', vars:'' });
  const [runDraft, setRunDraft] = useState<any>({ workflow:'etl-v2', project:'P-101' });
  const [logLines, setLogLines] = useState<string[]>([]);

  // 获取模板列表
  const { data: templatesData, isLoading: templatesLoading, refetch: refetchTemplates } = useQuery({
    queryKey: ['admin-workflows-templates'],
    queryFn: () => adminApi.workflows.getTemplates(),
  });

  // 获取版本列表
  const { data: versionsData, isLoading: versionsLoading } = useQuery({
    queryKey: ['admin-workflows-versions'],
    queryFn: () => adminApi.workflows.getVersions(),
  });

  // 获取发布列表
  const { data: releasesData, isLoading: releasesLoading, refetch: refetchReleases } = useQuery({
    queryKey: ['admin-workflows-releases'],
    queryFn: () => adminApi.workflows.getReleases(),
  });

  // 获取运行列表
  const { data: runsData, isLoading: runsLoading, refetch: refetchRuns } = useQuery({
    queryKey: ['admin-workflows-runs'],
    queryFn: () => adminApi.workflows.getRuns(),
  });

  // 发布工作流
  useMutation({
    mutationFn: (release: any) => adminApi.workflows.releaseWorkflow(release),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-workflows-releases'] });
      setOpenRelease(false);
    },
  });

  // 启动运行
  useMutation({
    mutationFn: (run: any) => adminApi.workflows.startRun(run),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-workflows-runs'] });
      setOpenRun(false);
    },
  });

  // 取消运行
  const cancelRunMutation = useMutation({
    mutationFn: (id: string) => adminApi.workflows.cancelRun(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-workflows-runs'] });
    },
  });


  const [selectedRunId, setSelectedRunId] = useState<string>('');

  // 获取运行日志
  const { data: runLogsData } = useQuery({
    queryKey: ['admin-workflows-run-logs', selectedRunId],
    queryFn: () => adminApi.workflows.getRunLogs(selectedRunId),
    enabled: !!selectedRunId && openLogs,
  });

  useEffect(() => {
    if (runLogsData?.logs) {
      setLogLines(runLogsData.logs);
    }
  }, [runLogsData]);

  const tpls = templatesData?.templates || [];
  const vers = versionsData?.versions || [];
  const rels = releasesData?.releases || [];
  const runs = runsData?.runs || [];
  const loading = templatesLoading || versionsLoading || releasesLoading || runsLoading;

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
        <div className="flex items-center justify-between mb-4 sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Layers className="w-6 h-6" />{isZh?'平台工作流总管控':'Platform Workflows'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'模板/版本/发布/运行观测一体化':'Templates, versions, releases and runs'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" onClick={() => setOpenRun(true)}>
              <Play className="w-4 h-4 mr-1" />
              {isZh ? '启动运行' : 'Start Run'}
            </Button>
            <Button variant="outline" onClick={() => setOpenRelease(true)}>
              <Upload className="w-4 h-4 mr-1" />
              {isZh ? '发布' : 'Release'}
            </Button>
            <Button variant="outline" onClick={() => {
              refetchTemplates();
              refetchReleases();
              refetchRuns();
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
              <Input className="pl-9" placeholder={isZh?'搜索模板/版本/项目':'Search template/version/project'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="overview" className="w-full">
              <TabsList className="grid grid-cols-4 md:grid-cols-5">
                <TabsTrigger value="overview">{isZh?'概览':'Overview'}</TabsTrigger>
                <TabsTrigger value="templates">{isZh?'模板库':'Templates'}<Badge variant="outline" className="ml-2">{tpls.length}</Badge></TabsTrigger>
                <TabsTrigger value="versions">{isZh?'版本':'Versions'}<Badge variant="outline" className="ml-2">{vers.length}</Badge></TabsTrigger>
                <TabsTrigger value="releases">{isZh?'发布与分发':'Releases'}<Badge variant="outline" className="ml-2">{rels.length}</Badge></TabsTrigger>
                <TabsTrigger value="runs" className="hidden md:inline-flex">{isZh?'运行观测':'Runs'}<Badge variant="outline" className="ml-2">{runs.length}</Badge></TabsTrigger>
              </TabsList>

              <TabsContent value="overview" className="mt-4">
                <div className="grid grid-cols-1 md:grid-cols-4 gap-3 text-sm">
                  {[{k:isZh?'模板数':'Templates',v:String(tpls.length)},{k:isZh?'已发布版本':'Released',v:String(vers.length)},{k:isZh?'近7日运行':'Runs(7d)',v:'1,820'},{k:isZh?'成功率':'Success',v:'99.2%'}].map((i)=> (
                    <Card key={i.k}><CardHeader className="pb-2"><CardTitle className="text-sm">{i.k}</CardTitle></CardHeader><CardContent className="text-xl font-semibold">{i.v}</CardContent></Card>
                  ))}
                </div>
                {loading && <div className="text-xs text-gray-500 mt-2">{isZh?'加载中...':'Loading...'}</div>}
              </TabsContent>

              <TabsContent value="templates" className="mt-4">
                <div className="overflow-x-auto">
                  {tpls.filter((t: any)=>!q||t.name.toLowerCase().includes(q.toLowerCase())).length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无模板':'No templates'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Name</th><th className="py-2 text-left">Category</th><th className="py-2 text-left">Nodes</th><th className="py-2 text-left">Owner</th><th className="py-2 text-left">Tags</th><th className="py-2 text-left">Updated</th><th className="py-2 text-left">Status</th></tr></thead><tbody>{tpls.filter((t: any)=>!q||t.name.toLowerCase().includes(q.toLowerCase())).map((t: any)=> (<tr key={t.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{t.id}</td><td className="py-2">{t.name}</td><td className="py-2">{t.category}</td><td className="py-2">{t.nodes}</td><td className="py-2">{t.owner}</td><td className="py-2">{t.tags}</td><td className="py-2">{t.updated}</td><td className="py-2"><Badge variant={t.status==='ready'?'default':'outline'}>{t.status}</Badge></td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="versions" className="mt-4">
                <div className="overflow-x-auto">
                  {vers.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无版本':'No versions'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Template</th><th className="py-2 text-left">Version</th><th className="py-2 text-left">Changelog</th><th className="py-2 text-left">Built</th><th className="py-2 text-left">Status</th></tr></thead><tbody>{vers.map((v: any)=> (<tr key={v.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{v.id}</td><td className="py-2">{v.template}</td><td className="py-2">{v.version}</td><td className="py-2 text-xs text-gray-600">{v.changelog}</td><td className="py-2">{v.built}</td><td className="py-2"><Badge variant={v.status==='released'?'default':'outline'}>{v.status}</Badge></td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="releases" className="mt-4">
                <div className="overflow-x-auto">
                  {rels.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无发布':'No releases'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Template</th><th className="py-2 text-left">Version</th><th className="py-2 text-left">Target</th><th className="py-2 text-left">Editable</th><th className="py-2 text-left">Rollout</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">Created</th></tr></thead><tbody>{rels.map((r: any)=> (<tr key={r.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{r.id}</td><td className="py-2">{r.template}</td><td className="py-2">{r.version}</td><td className="py-2">{r.target}</td><td className="py-2">{r.editable?'yes':'no'}</td><td className="py-2">{r.rollout}</td><td className="py-2"><Badge variant={r.status==='released'?'default':'outline'}>{r.status}</Badge></td><td className="py-2">{r.created}</td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              <TabsContent value="runs" className="mt-4">
                <div className="overflow-x-auto">
                  {runs.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无运行':'No runs'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Workflow</th><th className="py-2 text-left">Project</th><th className="py-2 text-left">Runs</th><th className="py-2 text-left">Success</th><th className="py-2 text-left">P95</th><th className="py-2 text-left">Failed</th><th className="py-2 text-left">Last</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">Actions</th></tr></thead><tbody>{runs.map((u: any)=> (
                      <tr key={u.id} className="border-b last:border-0 hover:bg-gray-50">
                        <td className="py-2">{u.id}</td>
                        <td className="py-2">{u.workflow||'-'}</td>
                        <td className="py-2">{u.project}</td>
                        <td className="py-2">{u.runs}</td>
                        <td className="py-2">{u.success}</td>
                        <td className="py-2">{u.p95}</td>
                        <td className="py-2">{u.failed}</td>
                        <td className="py-2">{u.last}</td>
                        <td className="py-2"><Badge variant={u.status==='running'?'default':'outline'}>{u.status||'idle'}</Badge></td>
                        <td className="py-2 space-x-2">
                          <Button size="sm" variant="outline" onClick={async ()=>{ setSelectedRunId(u.id); setOpenLogs(true); }}><FileText className="w-4 h-4 mr-1" />{isZh?'日志':'Logs'}</Button>
                          <Button size="sm" variant="outline" onClick={async ()=>{ await cancelRunMutation.mutateAsync(u.id); refetchRuns(); }} disabled={u.status!=='running'}><StopCircle className="w-4 h-4 mr-1" />{isZh?'取消':'Cancel'}</Button>
                        </td>
                      </tr>
                  ))}</tbody></table>
                  )}
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>

      {/* 发布弹窗（与 /admin/ai-agents 发布表单保持一致字段，可后续合并组件） */}
      <Dialog open={openRelease} onOpenChange={setOpenRelease}>
        <DialogContent className="max-w-3xl">
          <div className="text-lg font-semibold mb-2">{isZh?'发布工作流':'Release Workflow'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'模板':'Template'}</label><Input value={releaseDraft.template} onChange={e=>setReleaseDraft({...releaseDraft, template:e.target.value})} placeholder="ETL Pipeline" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'版本':'Version'}</label><Input value={releaseDraft.version} onChange={e=>setReleaseDraft({...releaseDraft, version:e.target.value})} placeholder="v2" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'目标(项目/组织/公开)':'Target'}</label><Input value={releaseDraft.target} onChange={e=>setReleaseDraft({...releaseDraft, target:e.target.value})} placeholder="project:P-101" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">{isZh?'命名空间':'Namespace'}</label><Input value={releaseDraft.namespace} onChange={e=>setReleaseDraft({...releaseDraft, namespace:e.target.value})} placeholder="default" /></div>
            <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">{isZh?'变量与密钥映射':'Vars & Secrets'}</label><Input value={releaseDraft.vars} onChange={e=>setReleaseDraft({...releaseDraft, vars:e.target.value})} placeholder="KEY=VALUE; SECRET_REF" /></div>
          </div>
          <div className="flex justify-end gap-2 pt-3"><Button variant="outline" onClick={()=>setOpenRelease(false)}>{isZh?'取消':'Cancel'}</Button><Button onClick={async ()=>{ await adminApi.workflows.releaseWorkflow(releaseDraft); refetchReleases(); setOpenRelease(false); }}>{isZh?'发布':'Release'}</Button></div>
        </DialogContent>
      </Dialog>

      {/* 启动运行 */}
      <Dialog open={openRun} onOpenChange={setOpenRun}>
        <DialogContent className="max-w-md">
          <div className="text-lg font-semibold mb-2">{isZh?'启动运行':'Start Run'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div><label className="text-gray-600 text-sm mb-1 block">Workflow</label><Input value={runDraft.workflow} onChange={e=>setRunDraft({...runDraft, workflow:e.target.value})} placeholder="etl-v2" /></div>
            <div><label className="text-gray-600 text-sm mb-1 block">Project</label><Input value={runDraft.project} onChange={e=>setRunDraft({...runDraft, project:e.target.value})} placeholder="P-101" /></div>
          </div>
          <div className="flex justify-end gap-2 pt-3"><Button variant="outline" onClick={()=>setOpenRun(false)}>{isZh?'取消':'Cancel'}</Button><Button onClick={async ()=>{ await adminApi.workflows.startRun(runDraft); refetchRuns(); setOpenRun(false); }}>{isZh?'启动':'Start'}</Button></div>
        </DialogContent>
      </Dialog>

      {/* 查看日志 */}
      <Dialog open={openLogs} onOpenChange={setOpenLogs}>
        <DialogContent className="max-w-2xl">
          <div className="text-lg font-semibold mb-2">{isZh?'运行日志':'Run Logs'}</div>
          <div className="bg-black text-green-300 rounded p-3 h-64 overflow-auto text-xs font-mono whitespace-pre-wrap">
            {logLines.join('\n')}
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}



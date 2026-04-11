import { useState, useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { Network, Activity, Search, RefreshCw, Plus, Download, Server, Cpu, Play, AlertTriangle } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminApi } from '../../services/adminApi';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

export default function AdminGatewayPage(){
  const { isZh } = useLanguage();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [openNewRoute, setOpenNewRoute] = useState(false);
  const [openProvision, setOpenProvision] = useState(false);
  const [openAppReview, setOpenAppReview] = useState(false);
  const [currentApp, setCurrentApp] = useState<any>(null);
  const [openVm, setOpenVm] = useState(false);
  const [openK8s, setOpenK8s] = useState(false);
  const [vmDraft, setVmDraft] = useState<any>({ name:'gw-edge-2', image:'gw-1.0.0', cpu:2, mem:4, disk:40, net:'vlan10' });
  const [k8sDraft, setK8sDraft] = useState<any>({ ns:'gateway', deploy:'gw-proxy', replicas:2, svc:'gw-svc(LB)', ing:'gw.example.com' });
  const [applications, setApplications] = useState<any[]>([]);
  const [health, setHealth] = useState<any[]>([]);

  // 获取网关状态
  const { data: statusData, refetch: refetchStatus } = useQuery({
    queryKey: ['admin-gateway-status'],
    queryFn: () => adminApi.gateway.getStatus(),
  });

  // 获取网关配置
  const { data: configData } = useQuery({
    queryKey: ['admin-gateway-config'],
    queryFn: () => adminApi.gateway.getConfig(),
  });

  // 获取网关指标
  const { data: metricsData } = useQuery({
    queryKey: ['admin-gateway-metrics'],
    queryFn: () => adminApi.gateway.getMetrics(),
  });

  const routes: any[] = configData?.routes || [];
  const domains: any[] = configData?.domains || [];
  const certs: any[] = configData?.certificates || [];
  const limits: any[] = configData?.rateLimits || [];
  const logs: any[] = metricsData?.logs || [];
  
  // Initialize health from statusData if available
  useEffect(() => {
    if (statusData?.health) {
      setHealth(statusData.health);
    }
  }, [statusData]);

  if (isLoading) return <PageSkeleton />;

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
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Network className="w-6 h-6" />{isZh?'网关与 K8S 部署':'Gateway & K8S Provisioning'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'用户申请、自动化供应（Harvester/K8S）、域名/证书、路由与运维一体化':'User requests, automated provisioning (Harvester/K8S), domains/certs, routing and ops'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline"><Download className="w-4 h-4 mr-1" />{isZh?'导出日志':'Export Logs'}</Button>
            <Button variant="outline" onClick={()=>setOpenProvision(true)}><Play className="w-4 h-4 mr-1" />{isZh?'新建网关':'New Gateway'}</Button>
            <Button onClick={()=>setOpenNewRoute(true)}><Plus className="w-4 h-4 mr-1" />{isZh?'新建路由':'New Route'}</Button>
            <Button variant="outline" onClick={()=>setOpenVm(true)}><Server className="w-4 h-4 mr-1" />{isZh?'新建 VM(Harvester)':'New VM (Harvester)'}</Button>
            <Button variant="outline" onClick={()=>setOpenK8s(true)}><Cpu className="w-4 h-4 mr-1" />{isZh?'新建 K8S 集群':'New K8S Cluster'}</Button>
          </div>
        </div>

        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索路径/域名/证书':'Search path/domain/cert'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <Button variant="outline" onClick={() => {
              refetchStatus();
            }}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="routes" className="w-full">
              <TabsList className="grid grid-cols-9">
                <TabsTrigger value="routes">{isZh?'路由':'Routes'}</TabsTrigger>
                <TabsTrigger value="domains">{isZh?'域名':'Domains'}</TabsTrigger>
                <TabsTrigger value="certs">{isZh?'证书':'Certificates'}</TabsTrigger>
                <TabsTrigger value="limits">{isZh?'限流/WAF':'Rate/WAF'}</TabsTrigger>
                <TabsTrigger value="logs">{isZh?'日志':'Logs'}</TabsTrigger>
                <TabsTrigger value="health">{isZh?'健康':'Health'}</TabsTrigger>
                <TabsTrigger value="resource">{isZh?'资源':'Resource'}</TabsTrigger>
                <TabsTrigger value="provision">{isZh?'供应任务':'Provisioning'}</TabsTrigger>
                <TabsTrigger value="applications">{isZh?'用户申请':'Applications'}</TabsTrigger>
              </TabsList>

              <TabsContent value="routes" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Path</th><th className="py-2 text-left">Service</th><th className="py-2 text-left">Methods</th><th className="py-2 text-left">Rate</th><th className="py-2 text-left">Policy</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">Updated</th></tr></thead>
                    <tbody>
                      {routes.filter(r=>!q || r.path.includes(q)).map(r=> (
                        <tr key={r.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{r.id}</td><td className="py-2">{r.path}</td><td className="py-2">{r.service}</td><td className="py-2">{r.methods}</td><td className="py-2">{r.rate}</td><td className="py-2">{r.policy}</td><td className="py-2"><Badge variant={r.status==='active'?'default':'outline'}>{r.status}</Badge></td><td className="py-2">{r.updated}</td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="domains" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Host</th><th className="py-2 text-left">TLS</th><th className="py-2 text-left">HSTS</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">Updated</th></tr></thead>
                    <tbody>
                      {domains.filter(d=>!q || d.host.includes(q)).map(d=> (
                        <tr key={d.host} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{d.host}</td><td className="py-2">{d.tls}</td><td className="py-2">{d.hsts?'on':'off'}</td><td className="py-2"><Badge variant={d.status==='active'?'default':'outline'}>{d.status}</Badge></td><td className="py-2">{d.updated}</td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="certs" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">CN</th><th className="py-2 text-left">Issuer</th><th className="py-2 text-left">Expires</th><th className="py-2 text-left">Days Left</th><th className="py-2 text-left">Status</th></tr></thead>
                    <tbody>
                      {certs.filter(c=>!q || c.cn.includes(q)).map(c=> {
                        const warn = c.daysLeft<=30;
                        return (
                          <tr key={c.id} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{c.id}</td>
                            <td className="py-2">{c.cn}</td>
                            <td className="py-2">{c.issuer}</td>
                            <td className="py-2">{c.expires}</td>
                            <td className={`py-2 ${warn?'text-amber-700':''}`}>{c.daysLeft}</td>
                            <td className="py-2">
                              <div className="flex items-center gap-2">
                                {warn && <AlertTriangle className="w-4 h-4 text-amber-600" />}
                                <Badge variant={c.status==='ok'?'default':'outline'}>{c.status}</Badge>
                              </div>
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="limits" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">Scope</th><th className="py-2 text-left">RPM</th><th className="py-2 text-left">Burst</th><th className="py-2 text-left">Action</th></tr></thead>
                    <tbody>
                      {limits.map(l=> (
                        <tr key={l.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{l.id}</td><td className="py-2">{l.scope}</td><td className="py-2">{l.rpm}</td><td className="py-2">{l.burst}</td><td className="py-2">{l.action}</td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="logs" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Time</th><th className="py-2 text-left">Method</th><th className="py-2 text-left">Path</th><th className="py-2 text-left">Status</th><th className="py-2 text-left">Latency</th><th className="py-2 text-left">IP</th></tr></thead>
                    <tbody>
                      {logs.map(l=> (
                        <tr key={l.t} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{l.t}</td><td className="py-2">{l.method}</td><td className="py-2">{l.path}</td><td className="py-2"><Badge variant={l.status===200?'default':'outline'} className={l.status===200?'':'text-rose-700 border-rose-200'}>{l.status}</Badge></td><td className="py-2">{l.latency}</td><td className="py-2">{l.ip}</td></tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>

              <TabsContent value="health" className="mt-4">
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3 text-sm">
                  {health.map(h=> (
                    <Card key={h.node}><CardHeader className="pb-2"><CardTitle className="text-sm flex items-center gap-2"><Activity className="w-4 h-4" />{h.node}</CardTitle></CardHeader><CardContent>CPU {h.cpu} · MEM {h.mem} · RPS {h.rps}</CardContent></Card>
                  ))}
                </div>
              </TabsContent>

              {/* 新增：资源（Harvester/K8S） */}
              <TabsContent value="resource" className="mt-4 space-y-4">
                <Card>
                  <CardHeader><CardTitle className="flex items-center gap-2"><Server className="w-4 h-4" />{isZh?'Harvester 虚拟机':'Harvester VMs'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="overflow-x-auto">
                      <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Name</th><th className="py-2 text-left">Image</th><th className="py-2 text-left">vCPU</th><th className="py-2 text-left">Mem(GB)</th><th className="py-2 text-left">Disk(GB)</th><th className="py-2 text-left">Network</th><th className="py-2 text-left">Status</th></tr></thead><tbody>
                        {health.length === 0 ? (
                          <tr><td className="py-6 text-center text-gray-400" colSpan={7}>{isZh?'无虚拟机数据':'No VM data'}</td></tr>
                        ) : (
                          health.map((h: any) => (
                            <tr key={h.node} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{h.node}</td><td className="py-2">-</td><td className="py-2">-</td><td className="py-2">-</td><td className="py-2">-</td><td className="py-2">-</td><td className="py-2"><Badge variant={h.status==='ok'?'default':'outline'}>{h.status}</Badge></td></tr>
                          ))
                        )}
                      </tbody></table>
                    </div>
                  </CardContent>
                </Card>
                <Card>
                  <CardHeader><CardTitle className="flex items-center gap-2"><Cpu className="w-4 h-4" />K8S</CardTitle></CardHeader>
                  <CardContent>
                    <div className="overflow-x-auto">
                      <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Namespace</th><th className="py-2 text-left">Deployment</th><th className="py-2 text-left">Replicas</th><th className="py-2 text-left">Service</th><th className="py-2 text-left">Ingress</th></tr></thead><tbody>
                        <tr><td className="py-6 text-center text-gray-400" colSpan={5}>{isZh?'无 K8S 数据':'No K8S data'}</td></tr>
                      </tbody></table>
                    </div>
                  </CardContent>
                </Card>
              </TabsContent>

              {/* 新增：供应任务 */}
              <TabsContent value="provision" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Task</th><th className="py-2 text-left">Gateway</th><th className="py-2 text-left">Stage</th><th className="py-2 text-left">Progress</th><th className="py-2 text-left">Updated</th></tr></thead><tbody>
                    <tr><td className="py-6 text-center text-gray-400" colSpan={5}>{isZh?'无供应任务':'No provisioning tasks'}</td></tr>
                  </tbody></table>
                </div>
              </TabsContent>

              {/* 新增：用户申请（网关/K8S） */}
              <TabsContent value="applications" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">{isZh?'类型':'Type'}</th><th className="py-2 text-left">{isZh?'申请方(项目)':'Applicant(Project)'}</th><th className="py-2 text-left">{isZh?'规格':'Spec'}</th><th className="py-2 text-left">{isZh?'理由':'Reason'}</th><th className="py-2 text-left">{isZh?'状态':'Status'}</th><th className="py-2 text-left">{isZh?'创建时间':'Created'}</th><th className="py-2 text-left">{isZh?'操作':'Actions'}</th></tr></thead>
                    <tbody>
                      {applications.filter(a=>!q || a.applicant.includes(q) || a.id.includes(q)).map(a=> (
                        <tr key={a.id} className="border-b last:border-0 hover:bg-gray-50">
                          <td className="py-2">{a.id}</td>
                          <td className="py-2">{a.type}</td>
                          <td className="py-2">{a.applicant}</td>
                          <td className="py-2 text-xs text-gray-600">{JSON.stringify(a.spec)}</td>
                          <td className="py-2 text-xs text-gray-600">{a.reason}</td>
                          <td className="py-2"><Badge variant={a.status==='pending'?'outline':'default'} className={a.status==='pending'?'text-amber-700 border-amber-200':''}>{a.status}</Badge></td>
                          <td className="py-2">{a.created}</td>
                          <td className="py-2 space-x-2"><Button size="sm" variant="outline" onClick={()=>{setCurrentApp(a); setOpenAppReview(true);}}>{isZh?'审核':'Review'}</Button></td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>

      {/* 新建路由弹屏 */}
      <Dialog open={openNewRoute} onOpenChange={setOpenNewRoute}>
        <DialogContent className="max-w-xl">
          <div className="text-lg font-semibold mb-2">{isZh?'新建路由':'New Route'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Path</label>
              <Input placeholder="/api/*" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Service</label>
              <Input placeholder="api-svc" />
            </div>
            <div className="col-span-2">
              <label className="text-gray-600 text-sm mb-1 block">Methods</label>
              <Input placeholder="GET,POST" />
            </div>
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenNewRoute(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button>{isZh?'创建':'Create'}</Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 新建网关 */}
      <Dialog open={openProvision} onOpenChange={setOpenProvision}>
        <DialogContent className="max-w-3xl">
          <div className="text-lg font-semibold mb-2">{isZh?'新建网关':'New Gateway'}</div>
          <div className="grid grid-cols-2 gap-3 text-sm">
            <div>
              <label className="text-gray-600 text-sm mb-1 block">Harvester 镜像</label>
              <Input placeholder="gw-1.0.0" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">机型(vCPU/内存)</label>
              <Input placeholder="2C/4G" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">K8S 命名空间</label>
              <Input placeholder="gateway" />
            </div>
            <div>
              <label className="text-gray-600 text-sm mb-1 block">副本数</label>
              <Input placeholder="2" />
            </div>
            <div className="col-span-2">
              <label className="text-gray-600 text-sm mb-1 block">域名</label>
              <Input placeholder="gw.example.com" />
            </div>
          </div>
          <div className="flex justify-end gap-2 pt-3">
            <Button variant="outline" onClick={()=>setOpenProvision(false)}>{isZh?'取消':'Cancel'}</Button>
            <Button>{isZh?'提交创建':'Create'}</Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 用户申请审核弹屏 */}
      <Dialog open={openAppReview} onOpenChange={setOpenAppReview}>
        <DialogContent className="max-w-xl">
          <div className="text-lg font-semibold mb-2">{isZh?'审核用户申请':'Review Application'}</div>
          <div className="text-sm text-gray-600 mb-2">ID: {currentApp?.id} · {currentApp?.type} · {currentApp?.applicant}</div>
          <div className="text-xs text-gray-600 mb-3">Spec: {currentApp ? JSON.stringify(currentApp.spec) : '-'}</div>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={()=>setOpenAppReview(false)}>{isZh?'取消':'Cancel'}</Button>
        <Button variant="outline" className="border-rose-200 text-rose-700" onClick={()=>{ if(!currentApp) return; setApplications((list: any[])=> list.map((a: any)=> a.id===currentApp.id? {...a, status:'rejected'}:a)); setOpenAppReview(false); }}>{isZh?'驳回':'Reject'}</Button>
        <Button onClick={async()=>{ if(!currentApp) return; 
          try{
            // 1) 标记审批通过（占位 - 这些函数需要实际实现）
            // await approveApplication(currentApp.id);
            // 2) 调用创建（占位 - 这些函数需要实际实现）
            // let taskId = '';
            // if(currentApp.type==='gateway' || currentApp.type==='vm'){
            //   const { taskId: tid } = await createHarvesterVM({
            //     name: currentApp.spec?.name || `edge-auto-${currentApp.id}`,
            //     image: currentApp.spec?.image || 'gw-1.0.0',
            //     cpu: currentApp.spec?.cpu || 2,
            //     mem: currentApp.spec?.mem || 4,
            //     disk: currentApp.spec?.disk || 40,
            //     net: currentApp.spec?.net || 'vlan10'
            //   });
            //   taskId = tid;
            // } else if(currentApp.type==='k8s'){
            //   const { taskId: tid } = await createK8sResources({
            //     ns: currentApp.spec?.namespace || 'gateway',
            //     deploy: currentApp.spec?.deploy || 'gw-proxy',
            //     replicas: currentApp.spec?.replicas || 2,
            //     svc: currentApp.spec?.svc || 'gw-svc(LB)',
            //     ing: currentApp.spec?.ing || 'gw.example.com'
            //   });
            //   taskId = tid;
            // }
            // 3) 轮询结果
            // const status = await pollTask(taskId);
            // if(status==='succeeded'){
            //   if(currentApp.type==='gateway' || currentApp.type==='vm'){
            //     setHealth((h: any[])=> [...h, { node: currentApp.spec?.name || 'edge-auto-'+currentApp.id, cpu:'0%', mem:'0%', rps:0, status:'ok' }]);
            //   }
            //   setApplications((list: any[])=> list.map((a: any)=> a.id===currentApp.id? {...a, status:'approved'}:a));
            // } else {
            //   setApplications((list: any[])=> list.map((a: any)=> a.id===currentApp.id? {...a, status:'failed'}:a));
            // }
            // Placeholder: just update status
            setApplications((list: any[])=> list.map((a: any)=> a.id===currentApp.id? {...a, status:'approved'}:a));
            if(currentApp.type==='gateway' || currentApp.type==='vm'){
              setHealth((h: any[])=> [...h, { node: currentApp.spec?.name || 'edge-auto-'+currentApp.id, cpu:'0%', mem:'0%', rps:0, status:'ok' }]);
            }
          } finally{
            setOpenAppReview(false);
          }
        }}>{isZh?'通过并创建任务':'Approve & Create Task'}</Button>
          </div>
        </DialogContent>
      </Dialog>

  {/* 新建 VM (Harvester) */}
  <Dialog open={openVm} onOpenChange={setOpenVm}>
    <DialogContent className="max-w-xl">
      <div className="text-lg font-semibold mb-2">{isZh?'新建 Harvester 虚拟机':'Create Harvester VM'}</div>
      <div className="grid grid-cols-2 gap-3 text-sm">
        <div><label className="text-gray-600 text-sm mb-1 block">Name</label><Input value={vmDraft.name} onChange={e=>setVmDraft({...vmDraft, name:e.target.value})} /></div>
        <div><label className="text-gray-600 text-sm mb-1 block">Image</label><Input value={vmDraft.image} onChange={e=>setVmDraft({...vmDraft, image:e.target.value})} /></div>
        <div><label className="text-gray-600 text-sm mb-1 block">vCPU</label><Input value={vmDraft.cpu} onChange={e=>setVmDraft({...vmDraft, cpu:e.target.value})} /></div>
        <div><label className="text-gray-600 text-sm mb-1 block">Mem(GB)</label><Input value={vmDraft.mem} onChange={e=>setVmDraft({...vmDraft, mem:e.target.value})} /></div>
        <div><label className="text-gray-600 text-sm mb-1 block">Disk(GB)</label><Input value={vmDraft.disk} onChange={e=>setVmDraft({...vmDraft, disk:e.target.value})} /></div>
        <div><label className="text-gray-600 text-sm mb-1 block">Network</label><Input value={vmDraft.net} onChange={e=>setVmDraft({...vmDraft, net:e.target.value})} /></div>
      </div>
      <div className="flex justify-end gap-2 pt-3">
        <Button variant="outline" onClick={()=>setOpenVm(false)}>{isZh?'取消':'Cancel'}</Button>
        <Button onClick={()=>{ setHealth((h: any[])=> [...h, { node: vmDraft.name, cpu:'0%', mem:'0%', rps:0, status:'ok' }]); setOpenVm(false); }}>{isZh?'创建':'Create'}</Button>
      </div>
    </DialogContent>
  </Dialog>

  {/* 新建 K8S 集群 */}
  <Dialog open={openK8s} onOpenChange={setOpenK8s}>
    <DialogContent className="max-w-xl">
      <div className="text-lg font-semibold mb-2">{isZh?'新建 K8S 集群资源':'Create K8S Resources'}</div>
      <div className="grid grid-cols-2 gap-3 text-sm">
        <div><label className="text-gray-600 text-sm mb-1 block">Namespace</label><Input value={k8sDraft.ns} onChange={e=>setK8sDraft({...k8sDraft, ns:e.target.value})} /></div>
        <div><label className="text-gray-600 text-sm mb-1 block">Deployment</label><Input value={k8sDraft.deploy} onChange={e=>setK8sDraft({...k8sDraft, deploy:e.target.value})} /></div>
        <div><label className="text-gray-600 text-sm mb-1 block">Replicas</label><Input value={k8sDraft.replicas} onChange={e=>setK8sDraft({...k8sDraft, replicas:e.target.value})} /></div>
        <div><label className="text-gray-600 text-sm mb-1 block">Service</label><Input value={k8sDraft.svc} onChange={e=>setK8sDraft({...k8sDraft, svc:e.target.value})} /></div>
        <div className="col-span-2"><label className="text-gray-600 text-sm mb-1 block">Ingress</label><Input value={k8sDraft.ing} onChange={e=>setK8sDraft({...k8sDraft, ing:e.target.value})} /></div>
      </div>
      <div className="flex justify-end gap-2 pt-3">
        <Button variant="outline" onClick={()=>setOpenK8s(false)}>{isZh?'取消':'Cancel'}</Button>
        <Button onClick={()=>{ /* 占位：此处应创建 K8S 对象 */ setOpenK8s(false); }}>{isZh?'创建':'Create'}</Button>
      </div>
    </DialogContent>
  </Dialog>
    </div>
  );
}



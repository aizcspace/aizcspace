import { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { useLanguage } from '../../context/LanguageContext';
import { Shield, Search, RefreshCw, Download, Filter, Lock, Globe, Activity, FileText, Check, X, Plus, Trash2, Edit } from 'lucide-react';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminSecurityPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [qDebounced, setQDebounced] = useState('');
  const [wafDialogOpen, setWafDialogOpen] = useState(false);
  const [wafDraft, setWafDraft] = useState<any>(null);
  const [secretDialogOpen, setSecretDialogOpen] = useState(false);
  const [secretDraft, setSecretDraft] = useState<any>(null);
  const [scope, setScope] = useState<'global'|'route'|'tenant'|'project'>('global');

  // 获取安全KPI
  const { data: kpisData, isLoading: kpisLoading } = useQuery({
    queryKey: ['admin-security-kpis'],
    queryFn: () => adminApi.security.getKPIs(),
  });

  // 获取WAF规则
  const { data: wafRulesData, isLoading: wafLoading, refetch: refetchWaf } = useQuery({
    queryKey: ['admin-security-waf-rules'],
    queryFn: () => adminApi.security.getWafRules(),
  });

  // 获取密钥列表
  const { data: secretsData, isLoading: secretsLoading, refetch: refetchSecrets } = useQuery({
    queryKey: ['admin-security-secrets'],
    queryFn: () => adminApi.security.getSecrets(),
  });

  // 获取风险事件
  const { data: risksData, isLoading: risksLoading } = useQuery({
    queryKey: ['admin-security-risks'],
    queryFn: () => adminApi.security.getRisks(),
  });

  // 获取规则类型
  useQuery({
    queryKey: ['admin-security-rule-types'],
    queryFn: () => adminApi.security.getRuleTypes(),
  });

  // 获取密钥类型
  useQuery({
    queryKey: ['admin-security-secret-types'],
    queryFn: () => adminApi.security.getSecretTypes(),
  });

  // 创建WAF规则
  const createWafRuleMutation = useMutation({
    mutationFn: (rule: any) => adminApi.security.createWafRule(rule),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-security-waf-rules'] });
      setWafDialogOpen(false);
    },
  });

  // 更新WAF规则
  const updateWafRuleMutation = useMutation({
    mutationFn: ({ id, rule }: { id: string; rule: any }) => adminApi.security.updateWafRule(id, rule),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-security-waf-rules'] });
      setWafDialogOpen(false);
    },
  });

  // 删除WAF规则
  const deleteWafRuleMutation = useMutation({
    mutationFn: (id: string) => adminApi.security.deleteWafRule(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-security-waf-rules'] });
    },
  });

  // 创建密钥
  const createSecretMutation = useMutation({
    mutationFn: (secret: any) => adminApi.security.createSecret(secret),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-security-secrets'] });
      setSecretDialogOpen(false);
    },
  });

  // 删除密钥
  const deleteSecretMutation = useMutation({
    mutationFn: (id: string) => adminApi.security.deleteSecret(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-security-secrets'] });
    },
  });

  // 轮换密钥
  const rotateSecretMutation = useMutation({
    mutationFn: (id: string) => adminApi.security.rotateSecret(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-security-secrets'] });
    },
  });

  // 格式化KPI数据
  const kpis = kpisData || [
    { icon:Activity, label:isZh?'异常登录(24h)':'Anom. Logins(24h)', value:'--' },
    { icon:Globe, label:isZh?'WAF 拦截(24h)':'WAF Blocks(24h)', value:'--' },
    { icon:Lock, label:isZh?'活跃策略':'Active Policies', value:'--' },
    { icon:FileText, label:isZh?'审计事件(24h)':'Audit(24h)', value:'--' },
  ];

  const roles: any[] = [];

  const wafRules = wafRulesData?.rules || [];
  const secrets = secretsData?.secrets || [];
  const risks = risksData?.risks || [];
  const audit: any[] = []; // 审计数据可以从audit API获取
  const hits: any[] = []; // 实时命中数据（演示占位）

  // 去抖搜索
  useEffect(() => {
    const t = setTimeout(() => setQDebounced(q.trim().toLowerCase()), 300);
    return () => clearTimeout(t);
  }, [q]);

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  const filterByQ = (text: string) => !qDebounced || text.toLowerCase().includes(qDebounced);

  const rolesFiltered = roles.filter((r: any) => filterByQ(r.role) || filterByQ(r.perms.join(',')));
  const wafFiltered = wafRules.filter((r: any) => filterByQ(r.id + r.type + r.pattern + r.action));
  const secretsFiltered = secrets.filter((s: any) => filterByQ([s.id,s.scope,s.type,s.alias].join(' ')));
  const auditFiltered = audit.filter((a: any) => filterByQ([a.id,a.user,a.entity,a.action,a.ip].join(' ')));
  const risksFiltered = risks.filter((r: any) => filterByQ([r.id,r.policy,r.target,r.action,r.status].join(' ')));

  // counts placeholder removed (not used)

  return (
    <>
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        {/* Header */}
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><Shield className="w-6 h-6" />{isZh?'安全与合规治理':'Security & Compliance'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'访问控制 · WAF/限速 · 密钥/凭证 · 风险 · 审计 · 合规':'Access · WAF/Rate · Secrets · Risk · Audit · Compliance'}</div>
          </div>
          <div className="flex gap-2">
            <Button variant="outline"><Download className="w-4 h-4 mr-1" />{isZh?'导出':'Export'}</Button>
            <Button onClick={() => {
              refetchWaf();
              refetchSecrets();
            }}>
              <RefreshCw className="w-4 h-4 mr-1" />
              {isZh?'刷新':'Refresh'}
            </Button>
          </div>
        </div>

        {/* Toolbar */}
        <Card className="mb-4">
          <CardContent className="p-4 flex items-center gap-2 flex-wrap">
            <div className="relative w-full max-w-sm">
              <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input className="pl-9" placeholder={isZh?'搜索用户/项目/规则/Key':'Search user/project/rule/key'} value={q} onChange={e=>setQ(e.target.value)} />
            </div>
            <Button variant="outline"><Filter className="w-4 h-4 mr-1" />{isZh?'筛选':'Filter'}</Button>
          </CardContent>
        </Card>

        {/* KPI */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-4">
          {kpisLoading ? (
            <div className="col-span-4 flex items-center justify-center py-8">
              <RefreshCw className="w-5 h-5 animate-spin mr-2" />
              {isZh ? '加载中...' : 'Loading...'}
            </div>
          ) : (
            kpis.map((k: any, i: number) => {
              const I = k.icon as any;
              return (
                <Card key={i}>
                  <CardHeader className="pb-2">
                    <CardTitle className="text-sm flex items-center gap-2">
                      {I ? <I className="w-4 h-4" /> : <div className="w-4 h-4" />}
                      {k.label || k.name}
                    </CardTitle>
                  </CardHeader>
                  <CardContent className="text-2xl font-semibold">
                    {k.value || k.count || '--'}
                  </CardContent>
                </Card>
              );
            })
          )}
        </div>

        {/* Tabs */}
        <Card>
          <CardContent className="p-4">
            <Tabs defaultValue="overview" className="w-full">
              <TabsList className="grid grid-cols-8">
                <TabsTrigger value="overview">{isZh?'概览':'Overview'}</TabsTrigger>
                <TabsTrigger value="access">{isZh?'访问控制':'Access'}</TabsTrigger>
                <TabsTrigger value="secrets">{isZh?'密钥/凭证':'Secrets'}</TabsTrigger>
                <TabsTrigger value="waf">{isZh?'WAF/限速':'WAF/Rate'}</TabsTrigger>
                <TabsTrigger value="risk">{isZh?'风险':'Risk'}</TabsTrigger>
                <TabsTrigger value="audit">{isZh?'审计':'Audit'}</TabsTrigger>
                <TabsTrigger value="compliance">{isZh?'合规':'Compliance'}</TabsTrigger>
                <TabsTrigger value="alerts">{isZh?'告警':'Alerts'}</TabsTrigger>
              </TabsList>

              {/* Overview */}
              <TabsContent value="overview" className="mt-4 space-y-4">
                <div className="h-40 bg-gray-50 border rounded flex items-center justify-center text-gray-400 text-sm">{isZh?'7日安全事件趋势':'7d security incidents trend'}</div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
                  <Card><CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'国家/地区分布':'Country/Region'}</CardTitle></CardHeader><CardContent className="h-32" /></Card>
                  <Card><CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'来源/UA 分布':'Source/UA'}</CardTitle></CardHeader><CardContent className="h-32" /></Card>
                </div>
              </TabsContent>

              {/* Access */}
              <TabsContent value="access" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Role</th><th className="py-2 text-left">{isZh?'权限':'Permissions'}</th></tr></thead><tbody>{rolesFiltered.map(r=> (<tr key={r.role} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2 font-medium">{r.role}</td><td className="py-2 text-xs text-gray-700">{r.perms.join(', ')}</td></tr>))}</tbody></table>
                </div>
              </TabsContent>

              {/* Secrets */}
              <TabsContent value="secrets" className="mt-4">
                <div className="mb-3 flex justify-end">
                  <Button size="sm" onClick={() => {
                    setSecretDraft({ scope: 'global', type: 'api', alias: '', expires: '' });
                    setSecretDialogOpen(true);
                  }}>
                    <Plus className="w-4 h-4 mr-1" />
                    {isZh ? '创建密钥' : 'Create Secret'}
                  </Button>
                </div>
                <div className="overflow-x-auto">
                  {secretsLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">ID</th>
                          <th className="py-2 text-left">Scope</th>
                          <th className="py-2 text-left">Type</th>
                          <th className="py-2 text-left">Alias</th>
                          <th className="py-2 text-left">Last Used</th>
                          <th className="py-2 text-left">Expires</th>
                          <th className="py-2 text-left">Status</th>
                          <th className="py-2 text-left">{isZh ? '操作' : 'Actions'}</th>
                        </tr>
                      </thead>
                      <tbody>
                        {secretsFiltered.map((s: any) => (
                          <tr key={s.id || s.secretId} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{s.id || s.secretId}</td>
                            <td className="py-2">{s.scope || '-'}</td>
                            <td className="py-2">{s.type || '-'}</td>
                            <td className="py-2">{s.alias || s.name || '-'}</td>
                            <td className="py-2">{s.lastUsed || s.lastUsedAt || '-'}</td>
                            <td className="py-2">{s.expires || s.expiresAt || '-'}</td>
                            <td className="py-2">
                              <Badge variant={s.status === 'active' ? 'default' : 'outline'}>
                                {s.status || 'unknown'}
                              </Badge>
                            </td>
                            <td className="py-2 space-x-2">
                              <Button
                                size="sm"
                                variant="outline"
                                onClick={() => rotateSecretMutation.mutate(s.id || s.secretId)}
                                disabled={rotateSecretMutation.isPending}
                              >
                                {isZh ? '轮换' : 'Rotate'}
                              </Button>
                              <Button
                                size="sm"
                                variant="outline"
                                onClick={() => {
                                  if (confirm(isZh ? '确定要删除此密钥吗？' : 'Are you sure you want to delete this secret?')) {
                                    deleteSecretMutation.mutate(s.id || s.secretId);
                                  }
                                }}
                                disabled={deleteSecretMutation.isPending}
                              >
                                <Trash2 className="w-4 h-4" />
                              </Button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              {/* WAF */}
              <TabsContent value="waf" className="mt-4">
                <div className="mb-3 flex justify-end">
                  <Button size="sm" onClick={() => {
                    setWafDraft({ type: 'ip', pattern: '', action: 'block', enabled: true, mode: 'create' });
                    setWafDialogOpen(true);
                  }}>
                    <Plus className="w-4 h-4 mr-1" />
                    {isZh ? '创建规则' : 'Create Rule'}
                  </Button>
                </div>
                <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
                  <div className="lg:col-span-2 overflow-x-auto">
                    {wafLoading ? (
                      <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                        <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                        {isZh ? '加载中...' : 'Loading...'}
                      </div>
                    ) : (
                      <table className="w-full text-sm">
                        <thead className="sticky top-0 bg-white">
                          <tr className="text-gray-500 border-b">
                            <th className="py-2 text-left">ID</th>
                            <th className="py-2 text-left">Type</th>
                            <th className="py-2 text-left">Pattern</th>
                            <th className="py-2 text-left">Action</th>
                            <th className="py-2 text-left">Enabled</th>
                            <th className="py-2 text-left">Hits(24h)</th>
                            <th className="py-2 text-left">{isZh ? '操作' : 'Actions'}</th>
                          </tr>
                        </thead>
                        <tbody>
                          {wafFiltered.map((r: any) => (
                            <tr key={r.id || r.ruleId} className="border-b last:border-0 hover:bg-gray-50">
                              <td className="py-2">{r.id || r.ruleId}</td>
                              <td className="py-2">{r.type || '-'}</td>
                              <td className="py-2">{r.pattern || r.match || '-'}</td>
                              <td className="py-2">{r.action || '-'}</td>
                              <td className="py-2">{r.enabled ? 'yes' : 'no'}</td>
                              <td className="py-2">{r.hits || r.hitCount || 0}</td>
                              <td className="py-2 space-x-2">
                                <Button
                                  size="sm"
                                  variant="outline"
                                  onClick={() => {
                                    setWafDraft({ ...r, mode: 'edit' });
                                    setWafDialogOpen(true);
                                  }}
                                >
                                  <Edit className="w-4 h-4" />
                                </Button>
                                <Button
                                  size="sm"
                                  variant="outline"
                                  onClick={() => {
                                    if (confirm(isZh ? '确定要删除此规则吗？' : 'Are you sure you want to delete this rule?')) {
                                      deleteWafRuleMutation.mutate(r.id || r.ruleId);
                                    }
                                  }}
                                  disabled={deleteWafRuleMutation.isPending}
                                >
                                  <Trash2 className="w-4 h-4" />
                                </Button>
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    )}
                  </div>
                  <div>
                    <Card>
                      <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'实时命中':'Live hits'}</CardTitle></CardHeader>
                      <CardContent>
                        <div className="h-64 overflow-y-auto text-xs text-gray-700 space-y-2">
                          {hits.map((h: any, i: number)=> (
                            <div key={i} className="border rounded p-2 bg-white">
                              <div className="flex justify-between"><span>{h.t}</span><span className="text-gray-500">{h.ip}</span></div>
                              <div className="mt-1">{h.path}</div>
                              <div className="mt-1 text-gray-500">rule {h.rule} · {h.action}</div>
                            </div>
                          ))}
                        </div>
                      </CardContent>
                    </Card>
                    <Card className="mt-4">
                      <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'限速作用域':'Rate limit scope'}</CardTitle></CardHeader>
                      <CardContent className="text-sm">
                        <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                          <Button size="sm" variant={scope==='global'?'default':'outline'} onClick={()=>setScope('global')}>global</Button>
                          <Button size="sm" variant={scope==='route'?'default':'outline'} onClick={()=>setScope('route')} className="ml-1">route</Button>
                          <Button size="sm" variant={scope==='tenant'?'default':'outline'} onClick={()=>setScope('tenant')} className="ml-1">tenant</Button>
                          <Button size="sm" variant={scope==='project'?'default':'outline'} onClick={()=>setScope('project')} className="ml-1">project</Button>
                        </div>
                        <div className="text-xs text-gray-600 mt-2">{isZh?'选择作用域将影响策略下发的目标维度':'Selected scope affects policy target'}</div>
                      </CardContent>
                    </Card>
                  </div>
                </div>
              </TabsContent>

              {/* Risk */}
              <TabsContent value="risk" className="mt-4">
                <div className="overflow-x-auto">
                  {risksLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">ID</th>
                          <th className="py-2 text-left">Policy</th>
                          <th className="py-2 text-left">Target</th>
                          <th className="py-2 text-left">Action</th>
                          <th className="py-2 text-left">Status</th>
                          <th className="py-2 text-left">Time</th>
                        </tr>
                      </thead>
                      <tbody>
                        {risksFiltered.map((r: any) => (
                          <tr key={r.id || r.riskId} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{r.id || r.riskId}</td>
                            <td className="py-2">{r.policy || r.rule || '-'}</td>
                            <td className="py-2">{r.target || r.targetId || '-'}</td>
                            <td className="py-2">{r.action || '-'}</td>
                            <td className="py-2">
                              <Badge variant={r.status === 'triggered' ? 'default' : 'outline'} className={r.status === 'observing' ? 'text-amber-700 border-amber-200' : ''}>
                                {r.status || 'unknown'}
                              </Badge>
                            </td>
                            <td className="py-2">{r.timestamp || r.ts || r.createdAt || '-'}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              {/* Audit */}
              <TabsContent value="audit" className="mt-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">ID</th><th className="py-2 text-left">User</th><th className="py-2 text-left">Entity</th><th className="py-2 text-left">Action</th><th className="py-2 text-left">Result</th><th className="py-2 text-left">IP</th><th className="py-2 text-left">Time</th></tr></thead><tbody>{auditFiltered.map(a=> (<tr key={a.id} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{a.id}</td><td className="py-2">{a.user}</td><td className="py-2">{a.entity}</td><td className="py-2">{a.action}</td><td className="py-2">{a.result}</td><td className="py-2">{a.ip}</td><td className="py-2">{a.ts}</td></tr>))}</tbody></table>
                </div>
              </TabsContent>

              {/* Compliance */}
              <TabsContent value="compliance" className="mt-4 space-y-3">
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'数据留存策略':'Data Retention Policies'}</CardTitle></CardHeader>
                  <CardContent className="text-sm text-gray-600">{isZh?'审计、WAF 命中、访问日志的留存策略配置':'Audit, WAF hits and access logs retention policies'}</CardContent>
                </Card>
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'DLP/脱敏':'DLP/Masking'}</CardTitle></CardHeader>
                  <CardContent className="text-sm text-gray-600">{isZh?'邮箱/钱包地址/密钥自动掩码配置':'Mask email/wallet/keys configuration'}</CardContent>
                </Card>
              </TabsContent>

              {/* Alerts */}
              <TabsContent value="alerts" className="mt-4">
                <div className="h-40 bg-gray-50 border rounded flex items-center justify-center text-gray-400 text-sm">{isZh?'告警列表':'Alerts list'}</div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>
    </div>
    {/* WAF规则编辑弹窗 */}
    <Dialog open={wafDialogOpen} onOpenChange={setWafDialogOpen}>
      <DialogContent className="max-w-lg">
        <div className="text-lg font-semibold mb-2">
          {wafDraft?.mode === 'create' ? (isZh ? '创建WAF规则' : 'Create WAF Rule') : (isZh ? '编辑WAF规则' : 'Edit WAF Rule')}
        </div>
        <div className="grid grid-cols-1 gap-3 text-sm">
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh ? '类型' : 'Type'}</label>
            <Input
              value={wafDraft?.type || ''}
              onChange={e => setWafDraft({ ...wafDraft, type: e.target.value })}
              placeholder="ip/country/path"
            />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh ? '模式' : 'Pattern'}</label>
            <Input
              value={wafDraft?.pattern || ''}
              onChange={e => setWafDraft({ ...wafDraft, pattern: e.target.value })}
              placeholder="10.0.0.0/8 or regex"
            />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh ? '动作' : 'Action'}</label>
            <Input
              value={wafDraft?.action || ''}
              onChange={e => setWafDraft({ ...wafDraft, action: e.target.value })}
              placeholder="block/allow/challenge"
            />
          </div>
          <div>
            <label className="flex items-center gap-2">
              <input
                type="checkbox"
                checked={wafDraft?.enabled !== false}
                onChange={e => setWafDraft({ ...wafDraft, enabled: e.target.checked })}
              />
              {isZh ? '启用' : 'Enabled'}
            </label>
          </div>
        </div>
        <div className="flex justify-end gap-2 pt-3">
          <Button variant="outline" onClick={() => setWafDialogOpen(false)}>
            <X className="w-4 h-4 mr-1" />
            {isZh ? '取消' : 'Cancel'}
          </Button>
          <Button
            onClick={() => {
              if (wafDraft?.mode === 'create') {
                createWafRuleMutation.mutate(wafDraft);
              } else if (wafDraft?.id) {
                updateWafRuleMutation.mutate({ id: wafDraft.id, rule: wafDraft });
              }
            }}
            disabled={createWafRuleMutation.isPending || updateWafRuleMutation.isPending}
          >
            <Check className="w-4 h-4 mr-1" />
            {isZh ? '确认' : 'Confirm'}
          </Button>
        </div>
      </DialogContent>
    </Dialog>

    {/* 密钥创建/编辑弹窗 */}
    <Dialog open={secretDialogOpen} onOpenChange={setSecretDialogOpen}>
      <DialogContent className="max-w-lg">
        <div className="text-lg font-semibold mb-2">
          {isZh ? '创建密钥' : 'Create Secret'}
        </div>
        <div className="grid grid-cols-1 gap-3 text-sm">
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh ? '作用域' : 'Scope'}</label>
            <Input
              value={secretDraft?.scope || ''}
              onChange={e => setSecretDraft({ ...secretDraft, scope: e.target.value })}
            />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh ? '类型' : 'Type'}</label>
            <Input
              value={secretDraft?.type || ''}
              onChange={e => setSecretDraft({ ...secretDraft, type: e.target.value })}
            />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh ? '别名' : 'Alias'}</label>
            <Input
              value={secretDraft?.alias || ''}
              onChange={e => setSecretDraft({ ...secretDraft, alias: e.target.value })}
            />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh ? '密钥值' : 'Secret Value'}</label>
            <Input
              type="password"
              value={secretDraft?.value || ''}
              onChange={e => setSecretDraft({ ...secretDraft, value: e.target.value })}
            />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh ? '过期时间' : 'Expires'}</label>
            <Input
              value={secretDraft?.expires || ''}
              onChange={e => setSecretDraft({ ...secretDraft, expires: e.target.value })}
              placeholder="2026-01-01"
            />
          </div>
        </div>
        <div className="flex justify-end gap-2 pt-3">
          <Button variant="outline" onClick={() => setSecretDialogOpen(false)}>
            <X className="w-4 h-4 mr-1" />
            {isZh ? '取消' : 'Cancel'}
          </Button>
          <Button
            onClick={() => createSecretMutation.mutate(secretDraft)}
            disabled={createSecretMutation.isPending}
          >
            <Check className="w-4 h-4 mr-1" />
            {isZh ? '确认' : 'Confirm'}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
    </>
  );
}

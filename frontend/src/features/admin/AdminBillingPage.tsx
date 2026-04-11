import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { useLanguage } from '../../context/LanguageContext';
import { CreditCard, Coins, TrendingUp, Download, Search, Filter, RefreshCw, Edit3, Save, X, Plus } from 'lucide-react';
import { Dialog, DialogContent } from '../../components/ui/dialog';
import { adminApi } from '../../services/adminApi';
import { useToast } from '@/hooks/use-toast';

export default function AdminBillingPage(){
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [dim, setDim] = useState<'category'|'project'|'org'>('category');
  const [editOpen, setEditOpen] = useState(false);
  const [priceDraft, setPriceDraft] = useState<any>(null);
  const [verOpen, setVerOpen] = useState(false);
  const [verDraft, setVerDraft] = useState<any>({ version:'v1', price:'', effectiveFrom:'', effectiveTo:'', note:'' });
  const [versions, setVersions] = useState<Record<string, any[]>>({});
  const [showTxFilters, setShowTxFilters] = useState(false);
  const [txType, setTxType] = useState<string>('');
  const [txProject, setTxProject] = useState<string>('');
  const [amtMin, setAmtMin] = useState<string>('');
  const [amtMax, setAmtMax] = useState<string>('');
  const [dateFrom, setDateFrom] = useState<string>('');
  const [dateTo, setDateTo] = useState<string>('');
  const [exportOpen, setExportOpen] = useState(false);
  const [exportErr, setExportErr] = useState<string>('');
  const [exportScope, setExportScope] = useState<'transactions'|'categories'>('transactions');
  const [page, setPage] = useState(1);
  const pageSize = 20;

  // 获取计费KPI
  const { data: kpisData, isLoading: kpisLoading } = useQuery({
    queryKey: ['admin-billing-kpis'],
    queryFn: () => adminApi.billing.getKPIs(),
  });

  // 获取定价配置
  const { data: pricingData, isLoading: pricingLoading, refetch: refetchPricing } = useQuery({
    queryKey: ['admin-billing-pricing'],
    queryFn: () => adminApi.billing.getPricing(),
  });

  // 获取交易记录
  const { data: transactionsData, isLoading: transactionsLoading } = useQuery({
    queryKey: ['admin-billing-transactions', page, pageSize, txType, txProject],
    queryFn: () => adminApi.billing.getTransactions({
      page,
      limit: pageSize,
      ...(txType && { type: txType }),
    }),
  });

  // 获取钱包列表
  const { data: walletsData, isLoading: walletsLoading } = useQuery({
    queryKey: ['admin-billing-wallets'],
    queryFn: () => adminApi.billing.getWallets(),
  });

  // 获取用量统计
  const { data: usageData, isLoading: usageLoading } = useQuery({
    queryKey: ['admin-billing-usage', dim],
    queryFn: () => adminApi.billing.getUsage({
      category: dim === 'category' ? undefined : dim,
    }),
  });

  // 创建定价
  const createPricingMutation = useMutation({
    mutationFn: (pricing: any) => adminApi.billing.createPricing(pricing),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-billing-pricing'] });
      setEditOpen(false);
    },
  });

  // 更新定价
  const updatePricingMutation = useMutation({
    mutationFn: ({ id, pricing }: { id: string; pricing: any }) => adminApi.billing.updatePricing(id, pricing),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-billing-pricing'] });
      setEditOpen(false);
    },
  });

  // 创建定价版本
  const createPricingVersionMutation = useMutation({
    mutationFn: ({ id, version }: { id: string; version: any }) => adminApi.billing.createPricingVersion(id, version),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-billing-pricing'] });
      setVerOpen(false);
    },
  });

  // 导出计费数据
  const exportMutation = useMutation({
    mutationFn: (params: { format: 'csv' | 'json'; start?: string; end?: string }) => 
      adminApi.export.exportBilling(params),
    onSuccess: (data) => {
      if (data.downloadUrl) {
        window.open(data.downloadUrl, '_blank');
      }
      setExportOpen(false);
    },
  });

  // 格式化KPI数据
  const kpis = kpisData || [
    { label:isZh?'平台余额(AIZ)':'Platform Balance(AIZ)', value:'--', icon:Coins, color:'text-amber-600' },
    { label:isZh?'本期总用量(AIZ)':'Usage (Period)', value:'--', icon:TrendingUp, color:'text-emerald-600' },
    { label:isZh?'用户数(计费活跃)':'Active Billed Users', value:'--', icon:CreditCard, color:'text-blue-600' },
    { label:isZh?'订单/流水(24h)':'Tx (24h)', value:'--', icon:CreditCard, color:'text-purple-600' },
  ];

  const pricings = pricingData?.pricing || [];
  const txs = transactionsData?.transactions || [];
  const wallets = walletsData?.wallets || [];
  const categories = usageData?.categories || [];
  const categoriesProject = usageData?.byProject || [];
  const categoriesOrg = usageData?.byOrg || [];
  const allowances: any[] = []; // 授权额度数据

  // 过滤交易记录
  const filteredTxs = txs.filter((r: any) => {
    const hitQ = !q || JSON.stringify(r).toLowerCase().includes(q.toLowerCase());
    const hitType = !txType || (r.type && r.type.toLowerCase().includes(txType.toLowerCase()));
    const hitProj = !txProject || (r.project && r.project.toLowerCase().includes(txProject.toLowerCase()));
    const val = Math.abs(parseFloat(r.amount || r.value || 0));
    const passMin = !amtMin || val >= Number(amtMin);
    const passMax = !amtMax || val <= Number(amtMax);
    const t = r.timestamp || r.time || r.createdAt || '';
    const passFrom = !dateFrom || t >= dateFrom;
    const passTo = !dateTo || t <= dateTo;
    return hitQ && hitType && hitProj && passMin && passMax && passFrom && passTo;
  });

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center text-red-600">
        <p>{error}</p>
      </div>
    </div>
  );

  return (
    <>
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        {/* Header */}
        <div className="sticky top-0 z-30 bg-gray-50/80 supports-[backdrop-filter]:bg-gray-50/60 backdrop-blur border-b flex items-center justify-between mb-4 py-3">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900"><CreditCard className="w-6 h-6" />{isZh?'费用与账单（管理员）':'Billing (Admin)'}</div>
            <div className="text-sm text-gray-600 mt-1">{isZh?'平台币结算 · 余额/用量/流水/分类消耗 · 价格策略/报表':'Token settlement · Balance/Usage/Tx · Category spend · Pricing/Reports'}</div>
          </div>
          <div className="flex gap-2">
            <Button 
              variant="outline" 
              onClick={() => setExportOpen(true)}
            >
              <Download className="w-4 h-4 mr-1" />
              {isZh ? '导出报表' : 'Export'}
            </Button>
            <Button onClick={() => {
              refetchPricing();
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
              <Input className="pl-9" placeholder={isZh?'搜索项目/交易哈希/批次ID':'Search project/tx-hash/batch'} value={q} onChange={e=>setQ(e.target.value)} />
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
                      {I ? <I className={`w-4 h-4 ${k.color || ''}`} /> : <div className="w-4 h-4" />}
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
                <TabsTrigger value="categories">{isZh?'分类消耗':'Categories'}<Badge variant="outline" className="ml-2">{categories.length}</Badge></TabsTrigger>
                <TabsTrigger value="transactions">{isZh?'流水':'Transactions'}<Badge variant="outline" className="ml-2">{filteredTxs.length}</Badge></TabsTrigger>
                <TabsTrigger value="wallets">{isZh?'项目钱包':'Wallets'}<Badge variant="outline" className="ml-2">{wallets.length}</Badge></TabsTrigger>
                <TabsTrigger value="allowance">{isZh?'授权额度':'Allowance'}<Badge variant="outline" className="ml-2">{allowances.length}</Badge></TabsTrigger>
                <TabsTrigger value="pricing">{isZh?'价格策略':'Pricing'}<Badge variant="outline" className="ml-2">{pricings.length}</Badge></TabsTrigger>
                <TabsTrigger value="reports">{isZh?'报表':'Reports'}</TabsTrigger>
                <TabsTrigger value="settings">{isZh?'设置':'Settings'}</TabsTrigger>
              </TabsList>

              {/* Overview */}
              <TabsContent value="overview" className="mt-4 space-y-4">
                <div className="h-40 bg-gray-50 rounded border flex items-center justify-center text-gray-400 text-sm">{isZh?'平台用量/费用趋势':'Usage/Spend trend'}</div>
                <Card>
                  <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'近 24 小时关键指标':'Key metrics last 24h'}</CardTitle></CardHeader>
                  <CardContent>
                    <div className="grid grid-cols-2 md:grid-cols-4 gap-3 text-sm">
                      <div className="p-3 rounded border bg-white">Tx: {txs.length}</div>
                      <div className="p-3 rounded border bg-white">Active Projects: {wallets.length}</div>
                      <div className="p-3 rounded border bg-white">Avg Tx/s: --</div>
                      <div className="p-3 rounded border bg-white">Failed: --</div>
                    </div>
                  </CardContent>
                </Card>
              </TabsContent>

              {/* Categories */}
              <TabsContent value="categories" className="mt-4">
                <div className="flex items-center gap-2 mb-3 text-sm">
                  <span className="text-gray-600">{isZh ? '维度' : 'Dimension'}:</span>
                  <div className="bg-gray-100 rounded-md p-0.5 inline-flex">
                    <Button size="sm" variant={dim === 'category' ? 'default' : 'outline'} onClick={() => setDim('category')}>
                      {isZh ? '按类别' : 'By Category'}
                    </Button>
                    <Button size="sm" variant={dim === 'project' ? 'default' : 'outline'} onClick={() => setDim('project')} className="ml-1">
                      {isZh ? '按项目' : 'By Project'}
                    </Button>
                    <Button size="sm" variant={dim === 'org' ? 'default' : 'outline'} onClick={() => setDim('org')} className="ml-1">
                      {isZh ? '按组织' : 'By Org'}
                    </Button>
                  </div>
                  <Button size="sm" variant="outline" className="ml-auto" onClick={() => { setExportScope('categories'); setExportOpen(true); }}>
                    {isZh ? '导出本视图' : 'Export view'}
                  </Button>
                </div>
                {usageLoading ? (
                  <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                    <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                    {isZh ? '加载中...' : 'Loading...'}
                  </div>
                ) : dim === 'category' ? (
                  <div className="grid grid-cols-2 md:grid-cols-4 gap-3 text-sm">
                    {categories.map((c: any) => (
                      <Card key={c.category || c.cate}>
                        <CardHeader className="pb-2">
                          <CardTitle className="text-sm">{c.category || c.cate || '-'}</CardTitle>
                        </CardHeader>
                        <CardContent className="text-xl font-semibold">
                          {c.amount || c.aiz || 0} AIZ
                        </CardContent>
                      </Card>
                    ))}
                  </div>
                ) : dim === 'project' ? (
                  <div className="overflow-x-auto">
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">Project</th>
                          <th className="py-2 text-left">Category</th>
                          <th className="py-2 text-left">AIZ</th>
                        </tr>
                      </thead>
                      <tbody>
                        {categoriesProject.map((r: any, i: number) => (
                          <tr key={i} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{r.project || r.projectId || '-'}</td>
                            <td className="py-2">{r.category || r.cate || '-'}</td>
                            <td className="py-2">{r.amount || r.aiz || 0}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                ) : (
                  <div className="overflow-x-auto">
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">Org</th>
                          <th className="py-2 text-left">Category</th>
                          <th className="py-2 text-left">AIZ</th>
                        </tr>
                      </thead>
                      <tbody>
                        {categoriesOrg.map((r: any, i: number) => (
                          <tr key={i} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{r.org || r.organization || '-'}</td>
                            <td className="py-2">{r.category || r.cate || '-'}</td>
                            <td className="py-2">{r.amount || r.aiz || 0}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </TabsContent>

              {/* Transactions */}
              <TabsContent value="transactions" className="mt-4 space-y-3">
                <Card>
                  <CardContent className="p-4">
                    <div className="flex flex-wrap items-center gap-2">
                      <div className="relative">
                        <Search className="w-4 h-4 text-gray-400 absolute left-3 top-1/2 -translate-y-1/2" />
                        <Input className="pl-9 w-64" placeholder={isZh?'搜索明细/哈希/批次ID':'Search details/hash/batch'} />
                      </div>
                      <Button variant="outline" onClick={()=>setShowTxFilters(v=>!v)}><Filter className="w-4 h-4 mr-1" />{isZh?'高级筛选':'Advanced'}</Button>
                      <Button variant="outline" onClick={()=>setExportOpen(true)}><Download className="w-4 h-4 mr-1" />CSV</Button>
                    </div>
                    {showTxFilters && (
                      <div className="mt-3 grid grid-cols-2 md:grid-cols-6 gap-3 text-sm">
                        <div>
                          <label className="text-gray-600 text-sm mb-1 block">{isZh?'类型':'Type'}</label>
                          <Input value={txType} onChange={e=>setTxType(e.target.value)} placeholder="workflow/api/gateway/deposit" />
                        </div>
                        <div>
                          <label className="text-gray-600 text-sm mb-1 block">{isZh?'项目/备注':'Project/Note'}</label>
                          <Input value={txProject} onChange={e=>setTxProject(e.target.value)} placeholder="P-101/keyword" />
                        </div>
                        <div>
                          <label className="text-gray-600 text-sm mb-1 block">{isZh?'金额≥':'Amount ≥'}</label>
                          <Input value={amtMin} onChange={e=>setAmtMin(e.target.value)} placeholder="0" />
                        </div>
                        <div>
                          <label className="text-gray-600 text-sm mb-1 block">{isZh?'金额≤':'Amount ≤'}</label>
                          <Input value={amtMax} onChange={e=>setAmtMax(e.target.value)} placeholder="1000" />
                        </div>
                        <div>
                          <label className="text-gray-600 text-sm mb-1 block">{isZh?'自':'From'}</label>
                          <Input value={dateFrom} onChange={e=>setDateFrom(e.target.value)} placeholder="08:00" />
                        </div>
                        <div>
                          <label className="text-gray-600 text-sm mb-1 block">{isZh?'至':'To'}</label>
                          <Input value={dateTo} onChange={e=>setDateTo(e.target.value)} placeholder="23:59" />
                        </div>
                        <div className="col-span-2 flex items-end gap-2">
                          <Button onClick={()=>{ /* 即时过滤，已绑定 state */ }}>{isZh?'应用':'Apply'}</Button>
                          <Button variant="outline" onClick={()=>{ setTxType(''); setTxProject(''); setAmtMin(''); setAmtMax(''); setDateFrom(''); setDateTo(''); }}>{isZh?'重置':'Reset'}</Button>
                        </div>
                      </div>
                    )}
                  </CardContent>
                </Card>
                <Card>
                  <CardContent>
                    <div className="overflow-x-auto">
                      {transactionsLoading ? (
                        <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                          <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                          {isZh ? '加载中...' : 'Loading...'}
                        </div>
                      ) : filteredTxs.length === 0 ? (
                        <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh ? '暂无流水' : 'No transactions'}</div>
                      ) : (
                        <table className="w-full text-sm">
                          <thead className="sticky top-0 bg-white">
                            <tr className="text-gray-500 border-b">
                              <th className="py-2 text-left">Time</th>
                              <th className="py-2 text-left">Type</th>
                              <th className="py-2 text-left">Detail</th>
                              <th className="py-2 text-left">AIZ</th>
                            </tr>
                          </thead>
                          <tbody>
                            {filteredTxs.map((r: any, i: number) => (
                              <tr key={i} className="border-b last:border-0 hover:bg-gray-50">
                                <td className="py-2">{r.timestamp || r.time || r.createdAt || '-'}</td>
                                <td className="py-2">{r.type || '-'}</td>
                                <td className="py-2">{r.description || r.detail || r.note || '-'}</td>
                                <td className="py-2">{r.amount || r.value || 0}</td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      )}
                    </div>
                    {!transactionsLoading && filteredTxs.length > 0 && (
                      <div className="flex items-center justify-end gap-2 mt-4 text-sm">
                        <Button variant="outline" size="sm" onClick={() => setPage(Math.max(1, page - 1))} disabled={page === 1}>
                          {isZh ? '上一页' : 'Prev'}
                        </Button>
                        <span>{page}</span>
                        <Button variant="outline" size="sm" onClick={() => setPage(page + 1)} disabled={filteredTxs.length < pageSize}>
                          {isZh ? '下一页' : 'Next'}
                        </Button>
                      </div>
                    )}
                  </CardContent>
                </Card>
              </TabsContent>

              {/* Wallets */}
              <TabsContent value="wallets" className="mt-4">
                <div className="overflow-x-auto">
                  {walletsLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : wallets.length === 0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh ? '暂无项目钱包' : 'No wallets'}</div>
                  ) : (
                    <table className="w-full text-sm">
                      <thead className="sticky top-0 bg-white">
                        <tr className="text-gray-500 border-b">
                          <th className="py-2 text-left">Project</th>
                          <th className="py-2 text-left">Owner</th>
                          <th className="py-2 text-left">Balance(AIZ)</th>
                          <th className="py-2 text-left">Updated</th>
                        </tr>
                      </thead>
                      <tbody>
                        {wallets.map((w: any) => (
                          <tr key={w.project || w.projectId} className="border-b last:border-0 hover:bg-gray-50">
                            <td className="py-2">{w.project || w.projectId || '-'}</td>
                            <td className="py-2">{w.owner || w.ownerEmail || '-'}</td>
                            <td className="py-2">{w.balance || w.balanceAmount || 0}</td>
                            <td className="py-2">{w.updated || w.updatedAt || '-'}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  )}
                </div>
              </TabsContent>

              {/* Allowance */}
              <TabsContent value="allowance" className="mt-4">
                <div className="overflow-x-auto">
                  {allowances.length===0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh?'暂无授权额度':'No allowances'}</div>
                  ) : (
                    <table className="w-full text-sm"><thead className="sticky top-0 bg-white"><tr className="text-gray-500 border-b"><th className="py-2 text-left">Project</th><th className="py-2 text-left">Spender</th><th className="py-2 text-left">Amount(AIZ)</th><th className="py-2 text-left">Updated</th></tr></thead><tbody>{allowances.map(a=> (<tr key={a.project} className="border-b last:border-0 hover:bg-gray-50"><td className="py-2">{a.project}</td><td className="py-2">{a.spender}</td><td className="py-2">{a.amount}</td><td className="py-2">{a.updated}</td></tr>))}</tbody></table>
                  )}
                </div>
              </TabsContent>

              {/* Pricing */}
              <TabsContent value="pricing" className="mt-4">
                <div className="mb-3 flex justify-end">
                  <Button size="sm" onClick={() => {
                    setPriceDraft({ item: '', price: '', mode: 'create' });
                    setEditOpen(true);
                  }}>
                    <Plus className="w-4 h-4 mr-1" />
                    {isZh ? '创建定价' : 'Create Pricing'}
                  </Button>
                </div>
                <div className="overflow-x-auto">
                  {pricingLoading ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">
                      <RefreshCw className="w-5 h-5 animate-spin mr-2" />
                      {isZh ? '加载中...' : 'Loading...'}
                    </div>
                  ) : pricings.length === 0 ? (
                    <div className="h-32 flex items-center justify-center text-gray-500 text-sm">{isZh ? '暂无价格策略' : 'No pricing items'}</div>
                  ) : (
                    <>
                      <table className="w-full text-sm">
                        <thead className="sticky top-0 bg-white">
                          <tr className="text-gray-500 border-b">
                            <th className="py-2 text-left">Item</th>
                            <th className="py-2 text-left">Price</th>
                            <th className="py-2 text-left">Actions</th>
                          </tr>
                        </thead>
                        <tbody>
                          {pricings.map((p: any) => (
                            <tr key={p.id || p.pricingId} className="border-b last:border-0 hover:bg-gray-50">
                              <td className="py-2">{p.item || p.name || '-'}</td>
                              <td className="py-2">{p.price || p.amount || '-'}</td>
                              <td className="py-2 space-x-2">
                                <Button 
                                  size="sm" 
                                  variant="outline" 
                                  onClick={() => { 
                                    setPriceDraft({ ...p, mode: 'edit' }); 
                                    setEditOpen(true); 
                                  }}
                                >
                                  <Edit3 className="w-4 h-4 mr-1" />
                                  {isZh ? '编辑' : 'Edit'}
                                </Button>
                                <Button 
                                  size="sm" 
                                  variant="outline" 
                                  onClick={() => { 
                                    adminApi.billing.getPricingVersions(p.id || p.pricingId).then((vers: any) => {
                                      setVersions({ [p.id || p.pricingId]: vers.versions || [] });
                                      setVerDraft({ 
                                        version: 'v' + (((vers.versions?.length || 0) + 1)), 
                                        price: p.price || p.amount, 
                                        effectiveFrom: '', 
                                        effectiveTo: '', 
                                        note: '', 
                                        pid: p.id || p.pricingId, 
                                        item: p.item || p.name 
                                      }); 
                                      setVerOpen(true); 
                                    });
                                  }}
                                >
                                  {isZh ? '新版本' : 'New Ver'}
                                </Button>
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                      <div className="mt-4 text-xs text-gray-600">
                        {isZh ? '提示：价格策略支持版本化与生效时间' : 'Tip: Pricing supports versioning and effective time'}
                      </div>
                    </>
                  )}
                </div>
              </TabsContent>

              {/* Reports */}
              <TabsContent value="reports" className="mt-4 space-y-3">
                <div className="h-40 bg-gray-50 rounded border flex items-center justify-center text-gray-400 text-sm">{isZh?'分账/营收报表':'Revenue / Split reports'}</div>
                <div className="h-40 bg-gray-50 rounded border flex items-center justify-center text-gray-400 text-sm">{isZh?'项目/组织维度报表':'Project/Org reports'}</div>
              </TabsContent>

              {/* Settings */}
              <TabsContent value="settings" className="mt-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
                  <Card>
                    <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'结算设置':'Settlement Settings'}</CardTitle></CardHeader>
                    <CardContent className="space-y-3">
                      <label className="flex items-center gap-2"><input type="checkbox" defaultChecked />{isZh?'启用平台币结算':'Enable token settlement'}</label>
                      <label className="flex items-center gap-2"><input type="checkbox" defaultChecked />{isZh?'允许项目内转账':'Allow intra-project transfer'}</label>
                    </CardContent>
                  </Card>
                  <Card>
                    <CardHeader className="pb-2"><CardTitle className="text-sm">{isZh?'告警与限额':'Alerts & Limits'}</CardTitle></CardHeader>
                    <CardContent className="space-y-3">
                      <div className="text-xs text-gray-600">{isZh?'单项目日限额':'Per-project daily limit'}: --</div>
                      <div className="text-xs text-gray-600">{isZh?'额度低提醒':'Low balance alert'}: --</div>
                    </CardContent>
                  </Card>
                </div>
              </TabsContent>
            </Tabs>
          </CardContent>
        </Card>
      </div>
    </div>
    
    <Dialog open={editOpen} onOpenChange={setEditOpen}>
      <DialogContent className="max-w-lg">
        <div className="text-lg font-semibold mb-2">
          {priceDraft?.mode === 'create' ? (isZh ? '创建价格策略' : 'Create Pricing') : (isZh ? '编辑价格策略' : 'Edit Pricing')}
        </div>
        <div className="grid grid-cols-1 gap-3 text-sm">
          <div>
            <label className="text-gray-600 text-sm mb-1 block">Item</label>
            <Input 
              value={priceDraft?.item || ''} 
              onChange={e => setPriceDraft({ ...priceDraft, item: e.target.value })} 
            />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">Price</label>
            <Input 
              value={priceDraft?.price || ''} 
              onChange={e => setPriceDraft({ ...priceDraft, price: e.target.value })} 
            />
          </div>
        </div>
        <div className="flex justify-end gap-2 pt-3">
          <Button variant="outline" onClick={() => setEditOpen(false)}>
            <X className="w-4 h-4 mr-1" />
            {isZh ? '取消' : 'Cancel'}
          </Button>
          <Button 
            onClick={() => {
              if (priceDraft?.mode === 'create') {
                createPricingMutation.mutate(priceDraft);
              } else if (priceDraft?.id) {
                updatePricingMutation.mutate({ id: priceDraft.id, pricing: priceDraft });
              }
            }}
            disabled={createPricingMutation.isPending || updatePricingMutation.isPending}
          >
            <Save className="w-4 h-4 mr-1" />
            {isZh ? '保存' : 'Save'}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
    
    <Dialog open={verOpen} onOpenChange={setVerOpen}>
      <DialogContent className="max-w-lg">
        <div className="text-lg font-semibold mb-2">{isZh?'新建价格版本':'New Pricing Version'}</div>
        <div className="text-sm text-gray-600 mb-1">{verDraft?.item}</div>
        <div className="grid grid-cols-2 gap-3 text-sm">
          <div className="col-span-2">
            <label className="text-gray-600 text-sm mb-1 block">Version</label>
            <Input value={verDraft.version} onChange={e=>setVerDraft({...verDraft, version:e.target.value})} />
          </div>
          <div className="col-span-2">
            <label className="text-gray-600 text-sm mb-1 block">Price</label>
            <Input value={verDraft.price} onChange={e=>setVerDraft({...verDraft, price:e.target.value})} />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh?'生效自':'Effective from'}</label>
            <Input value={verDraft.effectiveFrom} onChange={e=>setVerDraft({...verDraft, effectiveFrom:e.target.value})} placeholder="2025-09-01 00:00" />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh?'生效至':'Effective to'}</label>
            <Input value={verDraft.effectiveTo} onChange={e=>setVerDraft({...verDraft, effectiveTo:e.target.value})} placeholder="2025-09-30 23:59" />
          </div>
          <div className="col-span-2">
            <label className="text-gray-600 text-sm mb-1 block">{isZh?'备注':'Note'}</label>
            <Input value={verDraft.note} onChange={e=>setVerDraft({...verDraft, note:e.target.value})} />
          </div>
        </div>
        {/* 历史版本 */}
        <div className="mt-3">
          <div className="text-sm font-medium mb-1">{isZh?'历史版本':'History'}</div>
          <div className="max-h-40 overflow-y-auto">
            <table className="w-full text-xs">
              <thead><tr className="text-gray-500 border-b"><th className="py-1 text-left">Ver</th><th className="py-1 text-left">Price</th><th className="py-1 text-left">From</th><th className="py-1 text-left">To</th><th className="py-1 text-left">Note</th></tr></thead>
              <tbody>
                {(versions[verDraft?.pid||'']||[]).map((v,i)=> (
                  <tr key={i} className="border-b last:border-0"><td className="py-1">{v.version}</td><td className="py-1">{v.price}</td><td className="py-1">{v.effectiveFrom}</td><td className="py-1">{v.effectiveTo}</td><td className="py-1">{v.note}</td></tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
        <div className="flex justify-end gap-2 pt-3">
          <Button variant="outline" onClick={() => setVerOpen(false)}>
            <X className="w-4 h-4 mr-1" />
            {isZh ? '取消' : 'Cancel'}
          </Button>
          <Button 
            onClick={() => {
              if (!verDraft?.pid) return setVerOpen(false);
              createPricingVersionMutation.mutate({
                id: verDraft.pid,
                version: {
                  version: verDraft.version,
                  price: verDraft.price,
                  effectiveFrom: verDraft.effectiveFrom,
                  effectiveTo: verDraft.effectiveTo,
                  note: verDraft.note,
                },
              });
            }}
            disabled={createPricingVersionMutation.isPending}
          >
            {isZh ? '保存版本' : 'Save Version'}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
    
    <Dialog open={exportOpen} onOpenChange={(v)=>{ setExportOpen(v); if(!v){ setExportErr(''); } }}>
      <DialogContent className="max-w-lg">
        <div className="text-lg font-semibold mb-2">{exportScope==='transactions' ? (isZh?'导出流水':'Export Transactions') : (isZh?'导出分类消耗':'Export Categories')}</div>
        <div className="grid grid-cols-2 gap-3 text-sm">
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh?'时间自':'From'}</label>
            <Input value={dateFrom} onChange={e=>setDateFrom(e.target.value)} placeholder="2025-09-01 00:00" />
          </div>
          <div>
            <label className="text-gray-600 text-sm mb-1 block">{isZh?'时间至':'To'}</label>
            <Input value={dateTo} onChange={e=>setDateTo(e.target.value)} placeholder="2025-09-30 23:59" />
          </div>
          <div className="col-span-2">
            <label className="text-gray-600 text-sm mb-1 block">Format</label>
            <Input placeholder="CSV (default)" disabled />
          </div>
        </div>
        {!!exportErr && <div className="text-xs text-rose-600 mt-2">{exportErr}</div>}
        <div className="flex justify-end gap-2 pt-3">
          <Button variant="outline" onClick={() => setExportOpen(false)}>
            <X className="w-4 h-4 mr-1" />
            {isZh ? '取消' : 'Cancel'}
          </Button>
          <Button 
            onClick={() => {
              if (!dateFrom || !dateTo) {
                setExportErr(isZh ? '请填写时间范围' : 'Please fill time range');
                return;
              }
              exportMutation.mutate({
                format: 'csv',
                start: dateFrom,
                end: dateTo,
              });
            }}
            disabled={exportMutation.isPending}
          >
            <Download className="w-4 h-4 mr-1" />
            {isZh ? '导出' : 'Export'}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
    </>
  );
}



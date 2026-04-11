import React, { useEffect, useMemo, useState } from 'react';
import { fetchProjects } from './api';
import type { InvestProject } from './api';
import { ProjectCard } from './ProjectCard';
import { ProjectPreviewDrawer } from './ProjectPreviewDrawer';
import { Input } from '../../../components/ui/input';
import { Button } from '../../../components/ui/button';
import { useSearchParams } from 'react-router-dom';
import { useLanguage } from '../../../hooks/useLanguage';
import AdsBanner from './AdsBanner';
import '../../../styles/scrollbar.css';
import { TrendingUp, Filter, Grid, List, Search, Star, User, BarChart3, Clock, Shield, Zap, RefreshCw, Users, Eye, Rocket, ChevronRight } from 'lucide-react';
import { useToast } from '@/hooks/use-toast';
import { motion } from 'framer-motion';

// i18n 词典
const getTranslations = (isZh: boolean) => {
  const zh = {
    all: '全部',
    inProgress: '进行中',
    upcoming: '即将开始',
    ended: '已结束',
    favorites: '收藏',
    myInvestments: '我的投资',
    cards: '卡片',
    table: '表格',
    searchPlaceholder: '搜索名称/符号',
    allIssuanceMethods: '全部发行方式',
    kycAll: 'KYC：全部',
    required: '需要',
    noKyc: '免 KYC',
    allChains: '全部链',
    hottest: '最热',
    deadline: '截止时间',
    status: '状态',
    issuanceMethod: '发行方式',
    chain: '链',
    project: '项目',
    method: '方式',
    progress: '进度',
    participate: '参与',
    time: '时间',
    view: '查看',
    loadFailed: '加载失败',
    retry: '重试',
    noProjects: '暂无符合条件的项目，调整筛选条件试试。',
    investmentTitle: '投资中心',
    investmentSubtitle: '发现并参与优质区块链项目投资',
  };
  const en = {
    all: 'All',
    inProgress: 'In Progress',
    upcoming: 'Upcoming',
    ended: 'Ended',
    favorites: 'Favorites',
    myInvestments: 'My Investments',
    cards: 'Cards',
    table: 'Table',
    searchPlaceholder: 'Search name/symbol',
    allIssuanceMethods: 'All Issuance Methods',
    kycAll: 'KYC: All',
    required: 'Required',
    noKyc: 'No KYC',
    allChains: 'All Chains',
    hottest: 'Hottest',
    deadline: 'Deadline',
    status: 'Status',
    issuanceMethod: 'Issuance Method',
    chain: 'Chain',
    project: 'Project',
    method: 'Method',
    progress: 'Progress',
    participate: 'Participate',
    time: 'Time',
    view: 'View',
    loadFailed: 'Load Failed',
    retry: 'Retry',
    noProjects: 'No projects match the criteria. Try adjusting filters.',
    investmentTitle: 'Investment Center',
    investmentSubtitle: 'Discover and participate in quality blockchain projects',
  };
  return isZh ? zh : en;
};

// 动画组件
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    {/* 发光边框 */}
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 状态标签组件
const StatusBadge = ({ label, count, isActive, icon: Icon, onClick }: { label: string; count: number; isActive: boolean; icon: any; onClick: () => void }) => (
  <motion.button
    whileHover={{ scale: 1.02 }}
    whileTap={{ scale: 0.98 }}
    onClick={onClick}
    className={`px-4 py-2 rounded-xl text-sm transition-all flex items-center gap-2 ${
      isActive
        ? 'bg-gradient-to-r from-blue-500/20 to-purple-500/20 border border-blue-500/30 text-white shadow-lg shadow-blue-500/10'
        : 'bg-slate-800/50 border border-white/5 text-gray-400 hover:text-white hover:bg-slate-700/50'
    }`}
  >
    <Icon className="w-4 h-4" />
    <span>{label}</span>
    <span className={`ml-1 text-xs ${isActive ? 'text-blue-400' : 'text-gray-500'}`}>{count}</span>
  </motion.button>
);

// 筛选标签组件
const FilterBadge = ({ label, isActive, onClick }: { label: string; isActive: boolean; onClick: () => void }) => (
  <button
    onClick={onClick}
    className={`px-3 py-1.5 rounded-lg text-sm transition-all ${
      isActive
        ? 'bg-gradient-to-r from-blue-500 to-purple-500 text-white shadow-lg shadow-purple-500/25'
        : 'bg-slate-800/50 text-gray-400 border border-white/5 hover:text-white hover:bg-slate-700/50'
    }`}
  >
    {label}
  </button>
);

// 视图切换按钮
const ViewToggle = ({ isCard, onToggle }: { isCard: boolean; onToggle: (view: 'card' | 'table') => void }) => (
  <div className="flex items-center gap-1 bg-slate-800/50 rounded-xl p-1 border border-white/5">
    <button
      onClick={() => onToggle('card')}
      className={`px-3 py-1.5 rounded-lg flex items-center gap-1.5 transition-all ${
        isCard ? 'bg-slate-700 text-white shadow-sm' : 'text-gray-400 hover:text-white'
      }`}
    >
      <Grid className="w-4 h-4" />
    </button>
    <button
      onClick={() => onToggle('table')}
      className={`px-3 py-1.5 rounded-lg flex items-center gap-1.5 transition-all ${
        !isCard ? 'bg-slate-700 text-white shadow-sm' : 'text-gray-400 hover:text-white'
      }`}
    >
      <List className="w-4 h-4" />
    </button>
  </div>
);

export const InvestmentPage: React.FC = () => {
  const { toast } = useToast();
  const [q, setQ] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [status, setStatus] = useState('all');
  const [saleType, setSaleType] = useState('all');
  const [kyc, setKyc] = useState('all');
  const [sort, setSort] = useState('hot');
  const [chainId, setChainId] = useState('all');
  // 支付资产统一使用平台代币，移除前端筛选
  const [list, setList] = useState<InvestProject[]>([]);
  const [loading, setLoading] = useState(true);
  // 取消分页后不再需要 total
  const [page, setPage] = useState(1);
  const [preview, setPreview] = useState<InvestProject | undefined>();
  const [open, setOpen] = useState(false);
  const [stats, setStats] = useState<{all:number; live:number; upcoming:number; ended:number}>({all:0, live:0, upcoming:0, ended:0});
  const [view, setView] = useState<'card'|'table'>('card');
  const [filterView, setFilterView] = useState<'all'|'fav'|'mine'>('all');
  const [err, setErr] = useState<string>('');
  const [searchParams, setSearchParams] = useSearchParams();
  const { isZh } = useLanguage(); // 使用系统的语言管理
  const T = useMemo(() => getTranslations(isZh), [isZh]);
  // 区间筛选
  const [startFrom, setStartFrom] = useState<string>('');
  const [startTo, setStartTo] = useState<string>('');
  const [endFrom, setEndFrom] = useState<string>('');
  const [endTo, setEndTo] = useState<string>('');
  const [minRaise, setMinRaise] = useState<number|undefined>(undefined);
  const [maxRaise, setMaxRaise] = useState<number|undefined>(undefined);
  const [minProgress, setMinProgress] = useState<number|undefined>(undefined);
  const [maxProgress, setMaxProgress] = useState<number|undefined>(undefined);
  // 时间范围交互已移除，保留 start/end 字段以兼容 URL 同步

  const load = async () => {
    setLoading(true);
    setErr('');
    try {
      const filters = {
        search: q,
        status: status === 'all' ? 'all' : status,
        category: 'all',
        kyc: kyc === 'all' ? 'all' : (kyc === 'yes' ? 'required' : 'no'),
        chain: chainId === 'all' ? 'all' : chainId,
        issuanceMethod: saleType === 'all' ? 'all' : saleType,
        minAmount: minRaise || 0,
        maxAmount: maxRaise || 100000,
        sortBy: (sort === 'hot' ? 'popular' : 'newest') as 'popular' | 'newest' | 'oldest' | 'progress' | 'rating',
        viewMode: view as 'cards' | 'table'
      };
      const res = await fetchProjects(filters);
      setList(res.items);
      // mock 返回扩展字段
      if ((res as any).stats) setStats((res as any).stats);
    } catch (e:any) {
      setErr(e?.message || '加载失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [q, status, saleType, kyc, sort, chainId, page, startFrom, startTo, endFrom, endTo, minRaise, maxRaise, minProgress, maxProgress]);

  // 隐藏窗口滚动条，改为子容器滚动
  useEffect(()=>{
    const prevBody = document.body.style.overflow;
    const prevHtml = (document.documentElement as HTMLElement).style.overflow;
    document.body.style.overflow = 'hidden';
    (document.documentElement as HTMLElement).style.overflow = 'hidden';
    document.body.classList.add('scrollbar-hidden');
    document.documentElement.classList.add('scrollbar-hidden');
    return ()=> {
      document.body.style.overflow = prevBody;
      (document.documentElement as HTMLElement).style.overflow = prevHtml;
      document.body.classList.remove('scrollbar-hidden');
      document.documentElement.classList.remove('scrollbar-hidden');
    };
  }, []);

  // URL 参数同步
  useEffect(()=>{
    const params: Record<string,string> = {};
    if (q) params.q=q;
    if (status!=='all') params.status=status;
    if (saleType!=='all') params.saleType=saleType;
    if (kyc!=='all') params.kyc=kyc;
    if (chainId!=='all') params.chainId=chainId;
    // paymentToken 固定为平台代币，不再同步
    if (sort!=='hot') params.sort=sort;
    if (page>1) params.page=String(page);
    if (startFrom) params.startFrom=startFrom;
    if (startTo) params.startTo=startTo;
    if (endFrom) params.endFrom=endFrom;
    if (endTo) params.endTo=endTo;
    if (minRaise!=null) params.minRaise=String(minRaise);
    if (maxRaise!=null) params.maxRaise=String(maxRaise);
    if (minProgress!=null) params.minProgress=String(minProgress);
    if (maxProgress!=null) params.maxProgress=String(maxProgress);
    setSearchParams(params, { replace: true });
  }, [q,status,saleType,kyc,sort,chainId,page,startFrom,startTo,endFrom,endTo,minRaise,maxRaise,minProgress,maxProgress]);

  useEffect(()=>{
    // 首次载入读取 URL
    const sp = Object.fromEntries(searchParams.entries());
    if (sp.q) setQ(sp.q);
    if (sp.status) setStatus(sp.status);
    if (sp.saleType) setSaleType(sp.saleType);
    if (sp.kyc) setKyc(sp.kyc);
    if (sp.chainId) setChainId(sp.chainId);
    // paymentToken 固定为平台代币，不再读取
    if (sp.sort) setSort(sp.sort);
    if (sp.page) setPage(Number(sp.page));
    if (sp.startFrom) setStartFrom(sp.startFrom);
    if (sp.startTo) setStartTo(sp.startTo);
    if (sp.endFrom) setEndFrom(sp.endFrom);
    if (sp.endTo) setEndTo(sp.endTo);
    if (sp.minRaise) setMinRaise(Number(sp.minRaise));
    if (sp.maxRaise) setMaxRaise(Number(sp.maxRaise));
    if (sp.minProgress) setMinProgress(Number(sp.minProgress));
    if (sp.maxProgress) setMaxProgress(Number(sp.maxProgress));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // 本地收藏/我的投资过滤
  const isFav = (p: InvestProject) => { try { return localStorage.getItem('inv_fav_'+p.id) === '1'; } catch { return false; } };
  const isMine = (p: InvestProject) => { try { return localStorage.getItem('inv_mine_'+p.id) === '1'; } catch { return false; } };
  const displayList = useMemo(()=>{
    if (filterView === 'fav') return list.filter(isFav);
    if (filterView === 'mine') return list.filter(isMine);
    return list;
  }, [list, filterView]);
  const favCount = useMemo(()=> list.filter(isFav).length, [list]);
  const mineCount = useMemo(()=> list.filter(isMine).length, [list]);

  if (error) {
    return (
      <div className="p-6">
        <GlassCard className="p-8">
          <div className="text-center">
            <div className="w-16 h-16 bg-red-500/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-3xl">⚠️</span>
            </div>
            <p className="text-red-400 text-lg">{error}</p>
          </div>
        </GlassCard>
      </div>
    );
  }

  return (
    <div className="p-6 bg-slate-950 min-h-screen">
      <div className="space-y-6 h-[calc(100vh-120px)] overflow-y-auto scrollbar-hidden smooth-scroll pr-1">

        {/* Header */}
        <FadeIn>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div>
              <div className="flex items-center gap-3">
                <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                  <Rocket className="w-6 h-6 text-white" />
                </div>
                <div>
                  <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                    {T.investmentTitle}
                  </h1>
                  <p className="text-sm text-gray-500 mt-1">
                    {T.investmentSubtitle}
                  </p>
                </div>
              </div>
            </div>
            <div className="flex gap-3">
              <Button
                variant="outline"
                onClick={() => setFilterView(filterView === 'fav' ? 'all' : 'fav')}
                className={`rounded-xl border-white/10 hover:bg-white/10 transition-all ${
                  filterView === 'fav' ? 'bg-gradient-to-r from-amber-500 to-orange-500 text-white border-transparent' : 'bg-white/5 text-gray-300'
                }`}
              >
                <Star className="w-4 h-4 mr-2" />
                {T.favorites} {favCount > 0 && `(${favCount})`}
              </Button>
              <Button
                variant="outline"
                onClick={() => setFilterView(filterView === 'mine' ? 'all' : 'mine')}
                className={`rounded-xl border-white/10 hover:bg-white/10 transition-all ${
                  filterView === 'mine' ? 'bg-gradient-to-r from-blue-500 to-cyan-500 text-white border-transparent' : 'bg-white/5 text-gray-300'
                }`}
              >
                <User className="w-4 h-4 mr-2" />
                {T.myInvestments} {mineCount > 0 && `(${mineCount})`}
              </Button>
            </div>
          </div>
        </FadeIn>

        {/* 广告横幅 */}
        <FadeIn delay={0.1}>
          <GlassCard className="overflow-hidden">
            <AdsBanner heightClass="h-40" isZh={isZh} />
          </GlassCard>
        </FadeIn>

        {/* 状态筛选栏 */}
        <FadeIn delay={0.2}>
          <GlassCard className="p-4">
            <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
              <div className="flex items-center gap-2 flex-wrap">
                <StatusBadge
                  label={T.all}
                  count={stats.all}
                  isActive={status === 'all'}
                  icon={BarChart3}
                  onClick={() => { setStatus('all'); setPage(1); }}
                />
                <StatusBadge
                  label={T.inProgress}
                  count={stats.live}
                  isActive={status === 'live'}
                  icon={Zap}
                  onClick={() => { setStatus('live'); setPage(1); }}
                />
                <StatusBadge
                  label={T.upcoming}
                  count={stats.upcoming}
                  isActive={status === 'upcoming'}
                  icon={Clock}
                  onClick={() => { setStatus('upcoming'); setPage(1); }}
                />
                <StatusBadge
                  label={T.ended}
                  count={stats.ended}
                  isActive={status === 'ended'}
                  icon={Shield}
                  onClick={() => { setStatus('ended'); setPage(1); }}
                />
              </div>

              <div className="flex items-center gap-3">
                <ViewToggle isCard={view === 'card'} onToggle={setView} />
              </div>
            </div>
          </GlassCard>
        </FadeIn>

        {/* 筛选栏 */}
        <FadeIn delay={0.3}>
          <GlassCard className="p-4">
            <div className="flex flex-col lg:flex-row gap-4">
              {/* 搜索框 */}
              <div className="relative flex-shrink-0">
                <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 w-4 h-4 text-gray-500" />
                <Input
                  placeholder={T.searchPlaceholder}
                  value={q}
                  onChange={(e) => setQ(e.target.value)}
                  className="w-64 text-sm pl-10 bg-slate-800/50 border-white/10 text-white placeholder:text-gray-500 focus:border-blue-500/50 focus:ring-blue-500/20"
                />
              </div>

              {/* 筛选器 */}
              <div className="flex items-center gap-2 flex-wrap">
                <div className="flex items-center gap-2">
                  <Filter className="w-4 h-4 text-gray-500" />
                  <select
                    value={saleType}
                    onChange={(e) => setSaleType(e.target.value)}
                    className="h-9 rounded-lg px-3 bg-slate-800/50 border border-white/10 text-sm text-white focus:ring-2 focus:ring-blue-500/30 focus:border-blue-500/50"
                  >
                    <option value="all" className="bg-slate-900">{T.allIssuanceMethods}</option>
                    <option value="auction" className="bg-slate-900">Auction</option>
                    <option value="lbp" className="bg-slate-900">LBP</option>
                  </select>
                </div>

                <select
                  value={kyc}
                  onChange={(e) => setKyc(e.target.value)}
                  className="h-9 rounded-lg px-3 bg-slate-800/50 border border-white/10 text-sm text-white focus:ring-2 focus:ring-blue-500/30 focus:border-blue-500/50"
                >
                  <option value="all" className="bg-slate-900">{T.kycAll}</option>
                  <option value="yes" className="bg-slate-900">{T.required}</option>
                  <option value="no" className="bg-slate-900">{T.noKyc}</option>
                </select>

                <select
                  value={chainId}
                  onChange={(e) => setChainId(e.target.value)}
                  className="h-9 rounded-lg px-3 bg-slate-800/50 border border-white/10 text-sm text-white focus:ring-2 focus:ring-blue-500/30 focus:border-blue-500/50"
                >
                  <option value="all" className="bg-slate-900">{T.allChains}</option>
                  <option value="42161" className="bg-slate-900">Arbitrum</option>
                  <option value="10" className="bg-slate-900">Optimism</option>
                  <option value="137" className="bg-slate-900">Polygon</option>
                </select>

                <div className="flex items-center gap-2">
                  <TrendingUp className="w-4 h-4 text-gray-500" />
                  <select
                    value={sort}
                    onChange={(e) => setSort(e.target.value)}
                    className="h-9 rounded-lg px-3 bg-slate-800/50 border border-white/10 text-sm text-white focus:ring-2 focus:ring-blue-500/30 focus:border-blue-500/50"
                  >
                    <option value="hot" className="bg-slate-900">{T.hottest}</option>
                    <option value="deadline" className="bg-slate-900">{T.deadline}</option>
                  </select>
                </div>
              </div>
            </div>

            {/* 已选条件 Tags */}
            <div className="flex flex-wrap items-center gap-2 mt-4 pt-4 border-t border-white/5">
              {[
                {k:T.status,v:status!=='all'?status:''},
                {k:T.issuanceMethod,v:saleType!=='all'?saleType:''},
                {k:'KYC',v:kyc!=='all'?kyc:''},
                {k:T.chain,v:chainId!=='all'?chainId:''}
              ].filter(x=>x.v).map((x,i)=> (
                <motion.span
                  key={i}
                  initial={{ opacity: 0, scale: 0.8 }}
                  animate={{ opacity: 1, scale: 1 }}
                  className="text-xs px-3 py-1.5 rounded-full bg-gradient-to-r from-blue-500/20 to-purple-500/20 text-blue-300 border border-blue-500/30"
                >
                  {x.k}：{x.v}
                </motion.span>
              ))}
              {[startFrom&&`开始>=${new Date(startFrom).toLocaleString()}`, startTo&&`开始<=${new Date(startTo).toLocaleString()}`, endFrom&&`结束>=${new Date(endFrom).toLocaleString()}`, endTo&&`结束<=${new Date(endTo).toLocaleString()}`].filter(Boolean).map((txt,i)=> (
                <motion.span
                  key={'r'+i}
                  initial={{ opacity: 0, scale: 0.8 }}
                  animate={{ opacity: 1, scale: 1 }}
                  className="text-xs px-3 py-1.5 rounded-full bg-gradient-to-r from-purple-500/20 to-pink-500/20 text-purple-300 border border-purple-500/30"
                >
                  {txt as string}
                </motion.span>
              ))}
            </div>
          </GlassCard>
        </FadeIn>

        {/* 主体内容 */}
        <FadeIn delay={0.4}>
          <div className="grid grid-cols-1 gap-4">
            <div className="col-span-1">
              {err ? (
                <GlassCard className="p-8">
                  <div className="h-60 flex flex-col items-center justify-center">
                    <div className="w-16 h-16 bg-red-500/10 rounded-full flex items-center justify-center mb-4">
                      <span className="text-2xl">⚠️</span>
                    </div>
                    <div className="text-lg font-semibold mb-2 text-red-400">{T.loadFailed}</div>
                    <div className="text-sm mb-4 text-gray-500">{err}</div>
                    <Button
                      variant="outline"
                      onClick={load}
                      className="border-red-500/30 text-red-400 hover:bg-red-500/10 rounded-xl"
                    >
                      <RefreshCw className="w-4 h-4 mr-2" />
                      {T.retry}
                    </Button>
                  </div>
                </GlassCard>
              ) : loading ? (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                  {Array.from({ length: 6 }).map((_,i)=> (
                    <GlassCard key={i} className="h-64 p-5">
                      <div className="flex items-start gap-4">
                        <div className="h-12 w-12 bg-slate-700/50 rounded-xl animate-pulse" />
                        <div className="flex-1 space-y-3">
                          <div className="h-4 bg-slate-700/50 rounded w-3/4 animate-pulse" />
                          <div className="h-3 bg-slate-700/50 rounded w-1/2 animate-pulse" />
                          <div className="h-3 bg-slate-700/50 rounded w-full animate-pulse" />
                          <div className="h-2 bg-slate-700/50 rounded w-full animate-pulse" />
                          <div className="flex gap-2">
                            <div className="h-8 bg-slate-700/50 rounded w-16 animate-pulse" />
                            <div className="h-8 bg-slate-700/50 rounded w-16 animate-pulse" />
                          </div>
                        </div>
                      </div>
                    </GlassCard>
                  ))}
                </div>
              ) : displayList.length===0 ? (
                <GlassCard className="p-8">
                  <div className="h-60 flex flex-col items-center justify-center text-gray-500">
                    <div className="w-16 h-16 bg-slate-800/50 rounded-full flex items-center justify-center mb-4">
                      <BarChart3 className="w-8 h-8 text-gray-600" />
                    </div>
                    <div className="text-lg font-semibold mb-2 text-gray-400">{isZh ? '暂无项目' : 'No Projects'}</div>
                    <div className="text-sm text-center max-w-md">{T.noProjects}</div>
                  </div>
                </GlassCard>
              ) : view==='card' ? (
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                  {displayList.map((p, index)=> (
                    <motion.div
                      key={p.id}
                      initial={{ opacity: 0, y: 20 }}
                      animate={{ opacity: 1, y: 0 }}
                      transition={{ duration: 0.3, delay: index * 0.05 }}
                    >
                      <ProjectCard
                        p={p}
                        onPreview={(pp)=>{setPreview(pp); setOpen(true);}}
                        onParticipate={(pp)=>{setPreview(pp); setOpen(true);}}
                        isZh={isZh}
                      />
                    </motion.div>
                  ))}
                </div>
              ) : (
                <GlassCard className="overflow-hidden">
                  <div className="overflow-x-auto">
                    <table className="w-full text-sm">
                      <thead>
                        <tr className="text-left text-gray-400 border-b border-white/10 bg-slate-800/30">
                          <th className="py-4 px-4 font-semibold">{T.project}</th>
                          <th className="py-4 px-4 font-semibold">{T.method}</th>
                          <th className="py-4 px-4 font-semibold">{T.chain}</th>
                          <th className="py-4 px-4 font-semibold">{T.progress}</th>
                          <th className="py-4 px-4 font-semibold">{T.participate}</th>
                          <th className="py-4 px-4 font-semibold">{T.time}</th>
                          <th className="py-4 px-4 font-semibold">操作</th>
                        </tr>
                      </thead>
                      <tbody>
                        {displayList.map((p, index)=>{
                          const raised = p.raised || p.raisedAmount;
                          const hardCap = p.hardCap || p.targetAmount;
                          const percent = Math.min(100, Math.round((raised / Math.max(1, hardCap)) * 100));
                          return (
                            <motion.tr
                              key={p.id}
                              initial={{ opacity: 0, x: -20 }}
                              animate={{ opacity: 1, x: 0 }}
                              transition={{ duration: 0.3, delay: index * 0.03 }}
                              className="border-b border-white/5 last:border-0 hover:bg-white/5 transition-colors"
                            >
                              <td className="py-4 px-4">
                                <div className="flex items-center gap-3">
                                  <div className="h-8 w-8 rounded-lg bg-gradient-to-br from-blue-500 to-purple-500 text-white flex items-center justify-center text-xs font-bold">
                                    {p.symbol.slice(0,3)}
                                  </div>
                                  <div>
                                    <div className="font-semibold text-white">{p.name} · {p.symbol}</div>
                                    <div className="text-xs text-gray-500">{p.status}</div>
                                  </div>
                                </div>
                              </td>
                              <td className="py-4 px-4">
                                <span className="px-2 py-1 bg-blue-500/10 text-blue-400 rounded-md text-xs font-medium border border-blue-500/20">
                                  {p.saleType || p.issuanceMethod}
                                </span>
                              </td>
                              <td className="py-4 px-4">
                                <span className="px-2 py-1 bg-slate-700/50 text-gray-300 rounded-md text-xs font-medium border border-white/5">
                                  {p.chainId || p.chain}
                                </span>
                              </td>
                              <td className="py-4 px-4">
                                <div className="w-48">
                                  <div className="flex items-center justify-between mb-1">
                                    <span className="text-xs font-medium text-gray-400">{isZh ? '进度' : 'Progress'}</span>
                                    <span className="text-xs font-bold text-blue-400">{percent}%</span>
                                  </div>
                                  <div className="w-full bg-slate-700/50 h-2 rounded-full overflow-hidden">
                                    <motion.div
                                      initial={{ width: 0 }}
                                      animate={{ width: `${percent}%` }}
                                      transition={{ duration: 0.8, delay: 0.2 }}
                                      className="h-full bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 rounded-full"
                                    />
                                  </div>
                                  <div className="text-xs text-gray-500 mt-1 flex justify-between">
                                    <span>{raised.toLocaleString()}</span>
                                    <span>{hardCap.toLocaleString()}</span>
                                  </div>
                                </div>
                              </td>
                              <td className="py-4 px-4">
                                <div className="flex items-center gap-1 text-gray-400">
                                  <Users className="w-4 h-4" />
                                  <span className="font-medium">{p.participants || p.investors}</span>
                                </div>
                              </td>
                              <td className="py-4 px-4">
                                <div className="text-xs text-gray-500">
                                  <div className="flex items-center gap-1 mb-1">
                                    <Clock className="w-3 h-3" />
                                    <span>{isZh ? '开始' : 'Start'}: {new Date(p.startAt || p.startDate).toLocaleDateString()}</span>
                                  </div>
                                  <div className="flex items-center gap-1">
                                    <Clock className="w-3 h-3" />
                                    <span>{isZh ? '结束' : 'End'}: {new Date(p.endAt || p.endDate).toLocaleDateString()}</span>
                                  </div>
                                </div>
                              </td>
                              <td className="py-4 px-4">
                                <div className="flex items-center gap-2">
                                  <Button
                                    size="sm"
                                    onClick={()=>{setPreview(p); setOpen(true);}}
                                    variant="outline"
                                    className="border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 rounded-lg"
                                  >
                                    <Eye className="w-4 h-4 mr-1" />
                                    {T.view}
                                  </Button>
                                  {p.status==='in-progress' && (
                                    <Button
                                      size="sm"
                                      onClick={()=>{setPreview(p); setOpen(true);}}
                                      className="bg-gradient-to-r from-emerald-500 to-teal-500 hover:from-emerald-600 hover:to-teal-600 text-white rounded-lg shadow-lg shadow-emerald-500/20"
                                    >
                                      <TrendingUp className="w-4 h-4 mr-1" />
                                      {isZh ? '参与' : 'Join'}
                                    </Button>
                                  )}
                                </div>
                              </td>
                            </motion.tr>
                          );
                        })}
                      </tbody>
                    </table>
                  </div>
                </GlassCard>
              )}
            </div>
          </div>
        </FadeIn>

        <ProjectPreviewDrawer open={open} onOpenChange={setOpen} p={preview} isZh={isZh} />
      </div>
    </div>
  );
};

export default InvestmentPage;

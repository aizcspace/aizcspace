import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useProjectStakingStatus, useStakingConfig } from '../../../hooks/useStaking';
import { motion } from 'framer-motion';
import {
  Pencil, UploadCloud, Film, Rocket, MessageSquare, Building2, ArrowUpRight,
  ShieldCheck, Coins, Activity, Plus, RefreshCcw, ChevronRight, Pause, Play,
  Square, Trash2, ExternalLink, AlertCircle, CheckCircle2, Clock
} from 'lucide-react';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '../../../components/ui/dialog';
import { Input } from '../../../components/ui/input';
import { saveProjectDraft } from '../../launchpad/api/launchpad';
import { ProjectForumCard } from './components/ProjectForumCard';
import { ProjectIntroCard } from './components/ProjectIntroCard';
import { StakeBalanceCard } from './components/StakeBalanceCard';
import { ProjectContributorsCard } from './components/ProjectContributorsCard';
import { ProjectInvestorsCard } from './components/ProjectInvestorsCard';
import { ProjectResourceList } from './components/ProjectResourceList';

import { Button } from '../../../components/ui/button';
import { Badge } from '../../../components/ui/badge';
import { useLanguage } from '../../../context/LanguageContext';
import { apiClient } from '../../../services/api';
import { listProjectMembers, listGitlabMRs, getProjectBalance } from '../../../services/projects';
import { useToast } from '@/hooks/use-toast';
import { Skeleton } from '@/components/ui/skeleton';

// Animation Components
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// Glass Card Component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// Status Badge Component
const StatusBadge = ({ status, color }: { status: string; color: string }) => (
  <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${color}`}>
    <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
    {status}
  </span>
);

// Alert Component
const AlertBanner = ({ type, children, action }: { type: 'warning' | 'error' | 'success' | 'info'; children: React.ReactNode; action?: React.ReactNode }) => {
  const colors = {
    warning: 'from-amber-500/10 to-orange-500/10 border-amber-500/30 text-amber-400',
    error: 'from-red-500/10 to-pink-500/10 border-red-500/30 text-red-400',
    success: 'from-emerald-500/10 to-green-500/10 border-emerald-500/30 text-emerald-400',
    info: 'from-blue-500/10 to-cyan-500/10 border-blue-500/30 text-blue-400',
  };

  const icons = {
    warning: AlertCircle,
    error: AlertCircle,
    success: CheckCircle2,
    info: Activity,
  };

  const Icon = icons[type];

  return (
    <div className={`relative overflow-hidden rounded-xl border ${colors[type]} bg-gradient-to-r ${colors[type].split(' ')[0]} backdrop-blur-sm p-4`}>
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <Icon className="w-5 h-5 flex-shrink-0" />
          <div className="text-sm">{children}</div>
        </div>
        {action && <div>{action}</div>}
      </div>
    </div>
  );
};

export function ProjectDetailPage() {
  const { isZh } = useLanguage();
  const { id = '' } = useParams();
  const navigation = useNavigationAdapter();
  const { data: stakingCfg } = useStakingConfig();
  const { data: stakingStatus, refresh: refreshStaking } = useProjectStakingStatus(id);
  const [runtimeInfo, setRuntimeInfo] = useState<any>(null);
  const [error, setError] = useState<string | null>(null);
  const [autoRefreshing, setAutoRefreshing] = useState<boolean>(false);
  const [data, setData] = useState<any>();
  const [balance, setBalance] = useState<any>();
  const [loading, setLoading] = useState(true);
  const [launchOpen, setLaunchOpen] = useState(false);
  const [saleType, setSaleType] = useState<'auction' | 'lbp'>('auction');
  const [price, setPrice] = useState('1');
  const [startAt, setStartAt] = useState('');
  const [endAt, setEndAt] = useState('');
  const [swapOpen, setSwapOpen] = useState(false);
  const [swapAmount, setSwapAmount] = useState('');
  const [listType, setListType] = useState<'git' | 'agents' | 'flows'>('git');
  const [hasForum] = useState(false);
  const [forumStats] = useState({
    topics: 0,
    replies: 0,
    views: 0,
    lastActivity: '刚刚'
  });
  const [errText, setErrText] = useState<string>('');

  const agentsDemo = [
    { name: isZh ? '默认代理' : 'Default Agent', prompt: '构建/测试/部署流水线', url: 'https://proj_demo_3.oph.local', cpu: '4C 20%', mem: '3G/8G', disk: '20/100G', status: 'running' },
    { name: isZh ? '评审代理' : 'Review Agent', prompt: '代码评审与安全检查', url: 'https://proj_demo_4.oph.local', cpu: '2C 15%', mem: '2G/8G', disk: '10/100G', status: 'stopped' },
  ];
  const flowsDemo = [
    { name: isZh ? '工作流A' : 'Flow A', type: 'pipeline', trigger: isZh ? '手动' : 'manual', schedule: '', url: 'https://flow_a.local', cpu: '4C 30%', mem: '4G/8G', disk: '20/100G', status: 'running', lastRun: '2小时前', duration: '3m20s', successRate: 0.99, runsToday: 3 },
    { name: isZh ? '工作流B' : 'Flow B', type: 'cron', trigger: isZh ? '定时' : 'scheduled', schedule: '0 2 * * *', url: 'https://flow_b.local', cpu: '2C 10%', mem: '1G/8G', disk: '5/100G', status: 'stopped', lastRun: '1天前', duration: '1m12s', successRate: 0.95, runsToday: 0 },
  ];

  const reposDemo = [
    {
      id: 'repo-main',
      name: isZh ? '主仓库' : 'Main Repo',
      branches: [
        { key: 'main', label: 'main' },
        { key: 'develop', label: 'develop' },
        { key: 'feature/user-dashboard', label: 'feature/user-dashboard' },
      ],
    },
    {
      id: 'repo-web',
      name: isZh ? '前端仓库' : 'Web Repo',
      branches: [
        { key: 'main', label: 'main' },
        { key: 'feature/ui-polish', label: 'feature/ui-polish' },
      ],
    },
  ];

  const [gitItems, setGitItems] = useState<any[]>([
    {
      name: isZh ? '主分支' : 'Main Branch',
      branch: 'main',
      lastCommit: 'feat: 添加用户认证功能',
      author: '张三',
      time: '2小时前',
      status: 'up_to_date',
      url: 'https://github.com/user/project-main'
    },
    {
      name: isZh ? '开发分支' : 'Dev Branch',
      branch: 'develop',
      lastCommit: 'fix: 修复登录页面样式问题',
      author: '李四',
      time: '1天前',
      status: 'behind',
      url: 'https://github.com/user/project-develop'
    },
    {
      name: isZh ? '功能分支' : 'Feature Branch',
      branch: 'feature/user-dashboard',
      lastCommit: 'feat: 实现用户仪表板',
      author: '王五',
      time: '3天前',
      status: 'ahead',
      url: 'https://github.com/user/project-feature'
    },
  ]);

  const [selectedRepoId, setSelectedRepoId] = useState<string>(reposDemo[0]?.id || '');
  const currentRepo = reposDemo.find(r => r.id === selectedRepoId) || reposDemo[0];
  const [selectedBranch, setSelectedBranch] = useState<string>(currentRepo?.branches[0]?.key || '');

  useEffect(() => {
    if (currentRepo && currentRepo.branches.length > 0) {
      setSelectedBranch(currentRepo.branches[0].key);
    }
  }, [selectedRepoId]);

  useEffect(() => {
    if (!autoRefreshing || !id || !data?.openhands_runtime_id) return;
    let timer: any;
    const tick = async () => {
      try {
        const r = await fetch(`/api/v2/projects/${encodeURIComponent(id)}/runtime`);
        const j = await r.json();
        setRuntimeInfo(j?.runtime || null);
      } catch { }
      timer = setTimeout(tick, 15000);
    };
    tick();
    return () => { if (timer) clearTimeout(timer); };
  }, [autoRefreshing, id, data?.openhands_runtime_id]);

  const handleEnterForum = (projectId: string) => {
    navigation.push(`/console/community/project/${projectId}`);
  };

  useEffect(() => {
    let mounted = true;
    (async () => {
      try {
        const [{ data: detail }, members, mrs] = await Promise.all([
          apiClient.get(`/v2/projects/${id}`),
          listProjectMembers(id),
          listGitlabMRs(id, { state: 'opened', page: 1, per_page: 10 })
        ]);
        if (!mounted) return;
        setData({ ...detail, contributors: members || [] });
        try {
          const bal = await getProjectBalance(id);
          setBalance(bal ? {
            balance_token: bal?.aizc?.balance_human,
            staked_value: bal?.aizc?.staked_human,
            account_crypto: bal?.project_token?.balance_human,
            expected_r2r: undefined
          } : undefined);
        } catch { }
        if (Array.isArray(mrs) && mrs.length > 0) {
          const mapped = mrs.map((m: any) => ({
            name: m.title || 'MR',
            branch: m.source_branch || '-',
            lastCommit: (m.sha || '').slice(0, 7),
            author: m.author?.name || m.author?.username || '-',
            time: m.created_at || '',
            status: m.state === 'opened' ? 'behind' : 'up_to_date',
            url: m.web_url || '#',
          }));
          setGitItems(mapped);
        }
      } catch (e) {
        // noop
      } finally {
        setLoading(false);
      }
    })();
    return () => { mounted = false; };
  }, [id]);

  if (error) return (
    <div className="container mx-auto px-4 py-8">
      <AlertBanner type="error">{error}</AlertBanner>
    </div>
  );

  return (
    <div className="min-h-screen bg-slate-950 space-y-6">
      {/* Error Banner */}
      {!!errText && (
        <AlertBanner type="error" action={
          <Button size="sm" variant="outline" onClick={() => setErrText('')} className="border-red-500/30 text-red-400 hover:bg-red-500/10">
            {isZh ? '关闭' : 'Dismiss'}
          </Button>
        }>
          {errText}
        </AlertBanner>
      )}

      {/* Review Status Banner */}
      {data && data.status !== 'approved' && (
        <AlertBanner type="warning" action={
          <Button size="sm" variant="outline" onClick={() => navigation.replace('/console/projects')} className="border-amber-500/30 text-amber-400 hover:bg-amber-500/10">
            {isZh ? '返回列表' : 'Back to List'}
          </Button>
        }>
          {isZh ? '项目审核中：管理员审核通过后将自动为你创建 AI工作空间 运行环境。' : 'Project is under review. AI Workspace runtime will be provisioned after approval.'}
        </AlertBanner>
      )}

      {/* Staking Status Banner */}
      {stakingCfg?.required_stake_tokens !== undefined && stakingStatus && (
        <AlertBanner
          type={stakingStatus.meets ? 'success' : 'warning'}
          action={
            <Button size="sm" variant="outline" onClick={refreshStaking} className={stakingStatus.meets ? "border-emerald-500/30 text-emerald-400 hover:bg-emerald-500/10" : "border-amber-500/30 text-amber-400 hover:bg-amber-500/10"}>
              <RefreshCcw className="w-3 h-3 mr-1" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          }
        >
          {stakingStatus.meets
            ? (isZh ? `已达标质押：${stakingStatus.actual} / 需要 ${stakingCfg.required_stake_tokens}` : `Staking satisfied: ${stakingStatus.actual} / required ${stakingCfg.required_stake_tokens}`)
            : (isZh ? `质押不足：当前 ${stakingStatus.actual} / 需要 ${stakingCfg.required_stake_tokens}。审核通过前请先完成质押。` : `Insufficient staking: ${stakingStatus.actual} / required ${stakingCfg.required_stake_tokens}. Please stake before approval.`)}
        </AlertBanner>
      )}

      {/* Header */}
      <FadeIn>
        <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
              <Building2 className="w-6 h-6 text-white" />
            </div>
            <div>
              <div className="flex items-center gap-3">
                <h1 className="text-2xl font-bold text-white">{data?.name || (isZh ? '项目详情' : 'Project Detail')}</h1>
                {data?.status && (
                  <StatusBadge
                    status={data.status === 'approved' ? (isZh ? '已通过' : 'Approved') : data.status === 'pending' ? (isZh ? '审核中' : 'Pending') : (isZh ? '已拒绝' : 'Rejected')}
                    color={data.status === 'approved' ? 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20' : data.status === 'pending' ? 'text-amber-400 bg-amber-500/10 border-amber-500/20' : 'text-red-400 bg-red-500/10 border-red-500/20'}
                  />
                )}
              </div>
              <p className="text-sm text-gray-500 mt-1">
                {isZh ? '管理项目、资源、质押和团队协作' : 'Manage project, resources, staking and team collaboration'}
              </p>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <div className="flex items-center gap-2 mr-4">
              <Button size="sm" variant="outline" onClick={() => navigation.push(`/console/projects/${id}/participation`)} className="rounded-full border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
                <Activity className="w-3 h-3 mr-1" />
                {isZh ? '参与者' : 'Devs'}: {data?.contributors?.length || 0}
              </Button>
              <Button size="sm" variant="outline" onClick={() => navigation.push(`/console/projects/${id}/investment`)} className="rounded-full border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
                <Coins className="w-3 h-3 mr-1" />
                {isZh ? '投资人' : 'Investors'}: {data?.investors?.length || 0}
              </Button>
            </div>
          </div>
        </div>
      </FadeIn>

      {/* Action Buttons */}
      <FadeIn delay={0.1}>
        <div className="flex flex-wrap items-center gap-2">
          {!!data?.openhands_runtime_url && (
            <Button
              variant="outline"
              className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
              asChild
            >
              <a href={data.openhands_runtime_url} target="_blank" rel="noreferrer">
                <ExternalLink className="w-4 h-4 mr-2" />
                {isZh ? '进入AI工作空间' : 'Open AI Workspace'}
              </a>
            </Button>
          )}

          {!!data?.openhands_runtime_id && (
            <>
              <Button
                variant="outline"
                onClick={async () => {
                  try {
                    const r = await apiClient.get(`/v2/projects/${encodeURIComponent(id || '')}/runtime`);
                    const j = r?.data || {};
                    setRuntimeInfo(j?.runtime || null);
                  } catch (e: any) { setErrText(e?.message || ''); }
                }}
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
              >
                <Activity className="w-4 h-4 mr-2" />
                {isZh ? '工作空间详情' : 'Workspace Info'}
              </Button>
              <Button
                variant="outline"
                onClick={async () => { try { await apiClient.post(`/v2/projects/${encodeURIComponent(id || '')}/runtime/pause`); } catch (e: any) { setErrText(e?.message || ''); } }}
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
              >
                <Pause className="w-4 h-4 mr-2" />
                {isZh ? '暂停' : 'Pause'}
              </Button>
              <Button
                variant="outline"
                onClick={async () => { try { await apiClient.post(`/v2/projects/${encodeURIComponent(id || '')}/runtime/resume`); } catch (e: any) { setErrText(e?.message || ''); } }}
                className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
              >
                <Play className="w-4 h-4 mr-2" />
                {isZh ? '恢复' : 'Resume'}
              </Button>
              <Button
                variant="outline"
                onClick={async () => { try { await apiClient.post(`/v2/projects/${encodeURIComponent(id || '')}/runtime/stop`); } catch (e: any) { setErrText(e?.message || ''); } }}
                className="rounded-xl border-red-500/30 bg-red-500/10 hover:bg-red-500/20 text-red-400"
              >
                <Square className="w-4 h-4 mr-2" />
                {isZh ? '停止' : 'Stop'}
              </Button>
            </>
          )}

          <Button variant="outline" onClick={() => navigation.push(`/console/projects/${id}/upload-docs`)} className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
            <UploadCloud className="w-4 h-4 mr-2" />
            {isZh ? '上传文档' : 'Docs'}
          </Button>
          <Button variant="outline" onClick={() => navigation.push(`/console/projects/${id}/upload-video`)} className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
            <Film className="w-4 h-4 mr-2" />
            {isZh ? '上传视频' : 'Video'}
          </Button>

          <Dialog open={launchOpen} onOpenChange={setLaunchOpen}>
            <DialogTrigger asChild>
              <Button variant="outline" className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
                <Rocket className="w-4 h-4 mr-2" />
                {isZh ? '发行向导' : 'Launchpad'}
              </Button>
            </DialogTrigger>
            <DialogContent className="sm:max-w-[640px] rounded-2xl bg-slate-950 border-white/10">
              <DialogHeader>
                <DialogTitle className="text-white">{isZh ? '快速创建发行草稿' : 'Quick Launchpad Draft'}</DialogTitle>
              </DialogHeader>
              <div className="space-y-4 text-sm">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <label className="text-gray-400 text-xs">{isZh ? '发行方式' : 'Sale Type'}</label>
                    <select
                      value={saleType}
                      onChange={(e) => setSaleType(e.target.value as any)}
                      className="h-10 w-full border border-white/10 rounded-xl px-3 bg-white/5 text-white text-sm mt-1"
                    >
                      <option value="auction">Gnosis Auction</option>
                      <option value="lbp">Balancer LBP</option>
                    </select>
                  </div>
                  <div>
                    <label className="text-gray-400 text-xs">{isZh ? '价格/起始比' : 'Price/Start ratio'}</label>
                    <Input value={price} onChange={(e) => setPrice(e.target.value)} className="mt-1 bg-white/5 border-white/10 text-white" />
                  </div>
                </div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <label className="text-gray-400 text-xs">{isZh ? '开始时间(UTC)' : 'Start At (UTC)'}</label>
                    <Input type="datetime-local" value={startAt} onChange={(e) => setStartAt(e.target.value)} className="mt-1 bg-white/5 border-white/10 text-white" />
                  </div>
                  <div>
                    <label className="text-gray-400 text-xs">{isZh ? '结束时间(UTC)' : 'End At (UTC)'}</label>
                    <Input type="datetime-local" value={endAt} onChange={(e) => setEndAt(e.target.value)} className="mt-1 bg-white/5 border-white/10 text-white" />
                  </div>
                </div>
                <div className="text-xs text-gray-500">{isZh ? '提示：可点击"创建草稿"后稍后在发行向导完善全部参数。' : 'Tip: You can create a draft now and complete details later in wizard.'}</div>
                <div className="flex justify-end gap-2 pt-4">
                  <Button variant="outline" onClick={() => setLaunchOpen(false)} className="rounded-xl border-white/10 text-gray-300 hover:bg-white/10">
                    {isZh ? '取消' : 'Cancel'}
                  </Button>
                  <Button
                    onClick={async () => {
                      const draft = {
                        basic: { name: data?.name || '', slug: id || '', logoUrl: '', brief: '', links: {}, tosAccepted: true, riskAccepted: true },
                        token: { mode: 'existing' },
                        whitelist: { kycRequired: true, restrictedRegions: [], items: [] },
                        payment: { networks: [{ chainId: 42161, token: 'USDT', recvAddress: '' }] },
                      } as any;
                      await saveProjectDraft(id || 'draft', draft);
                      setLaunchOpen(false);
                    }}
                    className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white"
                  >
                    {isZh ? '创建草稿' : 'Create Draft'}
                  </Button>
                </div>
              </div>
            </DialogContent>
          </Dialog>

          <Button variant="outline" onClick={() => navigation.replace('/console/projects')} className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300">
            <ChevronRight className="w-4 h-4 mr-2 rotate-180" />
            {isZh ? '返回' : 'Back'}
          </Button>
          <Button onClick={() => navigation.push(`/console/projects/${id}/repo`)} className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white">
            <Pencil className="w-4 h-4 mr-2" />
            {isZh ? '编辑' : 'Edit'}
          </Button>
          <Button
            variant="outline"
            onClick={async () => {
              if (!id) return;
              if (!confirm(isZh ? '确定要删除此项目吗？此操作不可恢复。' : 'Delete this project? This cannot be undone.')) return;
              try {
                await apiClient.delete(`/v2/projects/${encodeURIComponent(id)}`);
                navigation.replace('/console/projects');
              } catch (e: any) {
                alert(e?.message || 'Delete failed');
              }
            }}
            className="rounded-xl border-red-500/30 bg-red-500/10 hover:bg-red-500/20 text-red-400"
          >
            <Trash2 className="w-4 h-4 mr-2" />
            {isZh ? '删除' : 'Delete'}
          </Button>
        </div>
      </FadeIn>

      {/* Runtime Info */}
      {runtimeInfo && (
        <FadeIn delay={0.15}>
          <GlassCard className="p-4" hover={false}>
            <div className="flex items-center gap-2 text-xs mb-3">
              {(() => {
                const s = String(runtimeInfo?.status || runtimeInfo?.state || '').toLowerCase();
                const pod = String(runtimeInfo?.pod_status || '').toLowerCase();
                const cls = s.includes('running') ? 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20' : s.includes('pending') || s.includes('starting') ? 'text-amber-400 bg-amber-500/10 border-amber-500/20' : 'text-gray-400 bg-gray-500/10 border-gray-500/20';
                return (
                  <>
                    <span className={`px-2.5 py-1 rounded-full border text-xs ${cls}`}>
                      {isZh ? '状态' : 'Status'}: {runtimeInfo?.status || runtimeInfo?.state || '-'}
                    </span>
                    {!!pod && <span className={`px-2.5 py-1 rounded-full border text-xs ${cls}`}>pod: {runtimeInfo?.pod_status}</span>}
                  </>
                );
              })()}
            </div>
            <div className="text-xs text-gray-400 p-3 border border-white/10 rounded-xl bg-slate-950/50 whitespace-pre-wrap font-mono max-h-48 overflow-auto">
              {(runtimeInfo?.pod_logs || '') ? (runtimeInfo.pod_logs as string).slice(0, 4000) : JSON.stringify(runtimeInfo, null, 2)}
            </div>
          </GlassCard>
        </FadeIn>
      )}

      {!!data?.openhands_runtime_id && (
        <FadeIn delay={0.2}>
          <div className="flex items-center gap-2 text-xs">
            <Button
              size="sm"
              variant={autoRefreshing ? "default" : "outline"}
              onClick={() => setAutoRefreshing(!autoRefreshing)}
              className={autoRefreshing ? "rounded-full bg-emerald-500/20 text-emerald-400 border-emerald-500/30" : "rounded-full border-white/10 bg-white/5 text-gray-400 hover:bg-white/10"}
            >
              <RefreshCcw className={`w-3 h-3 mr-1 ${autoRefreshing ? 'animate-spin' : ''}`} />
              {autoRefreshing ? (isZh ? '自动刷新中' : 'Auto refreshing') : (isZh ? '启用自动刷新' : 'Enable auto refresh')}
            </Button>
            {!!data?.openhands_runtime_url && (
              <Button
                size="sm"
                variant="outline"
                onClick={() => { try { navigator.clipboard.writeText(String(data.openhands_runtime_url)); } catch { } }}
                className="rounded-full border-white/10 bg-white/5 text-gray-400 hover:bg-white/10"
              >
                <ExternalLink className="w-3 h-3 mr-1" />
                {isZh ? '复制运行时URL' : 'Copy Runtime URL'}
              </Button>
            )}
          </div>
        </FadeIn>
      )}

      {/* Main Content */}
      {loading ? (
        <div className="space-y-6">
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <GlassCard className="lg:col-span-2 p-6 h-96" hover={false}>
              <Skeleton className="h-8 w-1/3 bg-white/10 mb-4" />
              <Skeleton className="h-32 w-full bg-white/10 mb-4" />
              <Skeleton className="h-16 w-full bg-white/10" />
            </GlassCard>
            <GlassCard className="p-6 h-96" hover={false}>
              <Skeleton className="h-8 w-1/2 bg-white/10 mb-4" />
              <Skeleton className="h-24 w-full bg-white/10 mb-4" />
              <Skeleton className="h-24 w-full bg-white/10" />
            </GlassCard>
          </div>
        </div>
      ) : (
        <>
          {/* Project Intro & Balance - Top Section */}
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 items-start">
            <div className="lg:col-span-2">
              <ProjectIntroCard data={data} runtime={runtimeInfo} />
            </div>
            <StakeBalanceCard balance={balance} />
          </div>

          {/* Contributors, Investors, Forum - Middle Section */}
          <FadeIn delay={0.3}>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <ProjectContributorsCard data={data} />
              <ProjectInvestorsCard data={data} />
              <GlassCard className="h-[28rem] flex flex-col">
                <div className="p-5 border-b border-white/10 bg-gradient-to-r from-purple-500/10 via-violet-500/10 to-indigo-500/10">
                  <div className="flex items-center gap-3">
                    <div className="p-2 rounded-lg bg-gradient-to-br from-purple-500 to-violet-600">
                      <MessageSquare className="w-5 h-5 text-white" />
                    </div>
                    <div className="flex-1">
                      <h3 className="font-semibold text-white">{isZh ? '项目论坛' : 'Project Forum'}</h3>
                      <p className="text-xs text-gray-500">{isZh ? '社区讨论和交流平台' : 'Community discussion platform'}</p>
                    </div>
                    <Badge variant="outline" className="text-xs px-2 py-1 bg-purple-500/10 text-purple-400 border-purple-500/30">
                      {hasForum ? (isZh ? '活跃' : 'Active') : (isZh ? '未创建' : 'Not Created')}
                    </Badge>
                  </div>
                </div>
                <div className="flex-1 flex flex-col items-center justify-center p-4">
                  <ProjectForumCard
                    projectId={id || ''}
                    projectName={data?.name || 'Unknown Project'}
                    hasForum={hasForum}
                    forumStats={hasForum ? forumStats : undefined}
                    onEnterForum={handleEnterForum}
                  />
                </div>
              </GlassCard>
            </div>
          </FadeIn>
        </>
      )}

      {/* Resource List */}
      <FadeIn delay={0.4}>
        <ProjectResourceList
          listType={listType}
          setListType={setListType}
          selectedRepoId={selectedRepoId}
          setSelectedRepoId={setSelectedRepoId}
          selectedBranch={selectedBranch}
          setSelectedBranch={setSelectedBranch}
          reposDemo={reposDemo}
          currentRepo={currentRepo}
          gitDemo={gitItems}
          agentsDemo={agentsDemo}
          flowsDemo={flowsDemo}
          data={data}
          navigate={(path: string) => navigation.push(path)}
          id={id}
        />
      </FadeIn>

      {/* Swap Modal */}
      {swapOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm">
          <motion.div
            initial={{ opacity: 0, scale: 0.95 }}
            animate={{ opacity: 1, scale: 1 }}
            className="rounded-2xl border border-white/10 bg-slate-950 backdrop-blur-xl w-[360px] p-5 space-y-4 shadow-2xl"
          >
            <div className="text-lg font-semibold text-white">{isZh ? '自动兑换 R2R' : 'Auto Swap R2R'}</div>
            <div className="text-sm text-gray-400">{isZh ? '请输入要自动兑换的代币数量' : 'Enter amount to auto swap'}</div>
            <Input
              value={swapAmount}
              onChange={(e) => setSwapAmount(e.target.value)}
              className="bg-white/5 border-white/10 text-white"
              placeholder={isZh ? '数量' : 'Amount'}
            />
            <div className="flex justify-end gap-2 pt-2">
              <Button variant="outline" onClick={() => setSwapOpen(false)} className="rounded-xl border-white/10 text-gray-300 hover:bg-white/10">
                {isZh ? '取消' : 'Cancel'}
              </Button>
              <Button onClick={() => setSwapOpen(false)} className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white">
                {isZh ? '兑换' : 'Swap'}
              </Button>
            </div>
          </motion.div>
        </div>
      )}
    </div>
  );
}

export default ProjectDetailPage;

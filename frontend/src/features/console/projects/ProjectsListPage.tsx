import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useEffect, useMemo, useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  Plus, FolderPlus, ShieldCheck, Coins, Sparkles, Bot, Workflow as WorkflowIcon,
  UploadCloud, Users as UsersIcon, Wrench, Rocket, Brain, ServerCog, Send,
  RefreshCcw, ChevronRight, FilePlus2, BookText, User, Cpu, HardDrive, MemoryStick,
  Search, Filter, Grid, List, ArrowUpRight, Activity, Building2, Eye
} from 'lucide-react';

import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { Badge } from '../../../components/ui/badge';
import { Dialog, DialogContent, DialogTitle } from '../../../components/ui/dialog';
import { useLanguage } from '../../../context/LanguageContext';
import { listMyProjects } from '../../../services/projects';
import CreateProjectWizard from './CreateProjectWizard';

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
const GlassCard = ({ children, className = '', hover = true, onClick }: { children: React.ReactNode; className?: string; hover?: boolean; onClick?: () => void }) => (
  <div onClick={onClick} className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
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

// KPI Card Component
const KpiCard = ({ kpi, isZh, index }: { kpi: any; isZh: boolean; index: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay: index * 0.1 }}
  >
    <GlassCard className="p-5">
      <div className={`absolute top-0 right-0 w-32 h-32 bg-gradient-to-br ${kpi.accent} opacity-5 rounded-full blur-3xl group-hover:opacity-10 transition-opacity`} />
      <div className="flex items-start justify-between">
        <div>
          <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${kpi.accent} flex items-center justify-center shadow-lg mb-3`}>
            {kpi.icon}
          </div>
          <p className="text-gray-400 text-xs mb-1">{isZh ? kpi.zh : kpi.en}</p>
          <div className="flex items-baseline gap-2">
            <span className="text-2xl font-bold text-white">{kpi.value}</span>
            {kpi.delta && (
              <span className="text-xs text-emerald-400">{kpi.delta}</span>
            )}
          </div>
        </div>
      </div>
    </GlassCard>
  </motion.div>
);

// Process Step Component
const ProcessStep = ({ step, index, total, isZh }: { step: any; index: number; total: number; isZh: boolean }) => (
  <motion.div
    initial={{ opacity: 0, x: -20 }}
    animate={{ opacity: 1, x: 0 }}
    transition={{ duration: 0.3, delay: index * 0.05 }}
    className="flex items-center"
  >
    <div className="group relative rounded-xl border border-white/10 bg-white/5 backdrop-blur-sm px-3 py-2 flex items-center gap-2 hover:border-blue-500/30 hover:bg-white/10 transition-all duration-300 cursor-default">
      <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-500/20 to-purple-500/20 text-blue-400 flex items-center justify-center group-hover:from-blue-500/30 group-hover:to-purple-500/30 group-hover:text-blue-300 transition-all">
        {step.icon}
      </div>
      <span className="text-xs text-gray-300 whitespace-nowrap group-hover:text-white transition-colors">{step.label}</span>
    </div>
    {index < total - 1 && (
      <ChevronRight className="w-4 h-4 mx-1 text-gray-600" />
    )}
  </motion.div>
);

// Project Card Component
const ProjectCard = ({ project, isZh, navigation }: { project: any; isZh: boolean; navigation: ReturnType<typeof useNavigationAdapter> }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.3 }}
  >
    <GlassCard
      className="cursor-pointer h-full"
      onClick={() => navigation.push(`/console/projects/${project.id}`)}
    >
      <div className="p-5">
        {/* Header */}
        <div className="flex items-start justify-between mb-4">
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2 mb-1">
              <h3 className="font-semibold text-white truncate group-hover:text-blue-400 transition-colors">{project.name}</h3>
            </div>
            <p className="text-xs text-gray-500">{project.category || (isZh ? '未分类' : 'Uncategorized')}</p>
          </div>
          <div className="flex items-center gap-1 flex-shrink-0">
            <StatusBadge
              status={project.review_status === 'approved' ? (isZh ? '已通过' : 'Approved') : project.review_status === 'rejected' ? (isZh ? '已拒绝' : 'Rejected') : (isZh ? '待审核' : 'Pending')}
              color={project.review_status === 'approved' ? 'text-emerald-400 bg-emerald-500/10 border-emerald-500/20' : project.review_status === 'rejected' ? 'text-red-400 bg-red-500/10 border-red-500/20' : 'text-amber-400 bg-amber-500/10 border-amber-500/20'}
            />
          </div>
        </div>

        {/* Description */}
        <p className="text-sm text-gray-400 mb-4 flex items-start gap-2 line-clamp-2">
          <BookText className="w-4 h-4 mt-0.5 text-gray-500 flex-shrink-0" />
          <span className="truncate">{(() => {
            const intro = (project.description || '').replace(/^(演示项目[:：]\s*)/, '');
            return intro.length > 80 ? intro.slice(0, 80) + '…' : intro || (isZh ? '暂无简介' : 'No description');
          })()}</span>
        </p>

        {/* Stats Grid */}
        <div className="grid grid-cols-2 gap-2 text-xs mb-4">
          <div className="flex items-center gap-1.5 text-gray-400">
            <Coins className="w-3.5 h-3.5" />
            <span>{isZh ? '代币' : 'Token'}: {project.token_issued ? (project.token_symbol || 'AIZC') : (isZh ? '未发行' : 'Not issued')}</span>
          </div>
          <div className="flex items-center gap-1.5 text-gray-400">
            <ShieldCheck className="w-3.5 h-3.5" />
            <span>{isZh ? '余额' : 'Balance'}: <span className="text-gray-300 font-medium">{project.balance_token ?? project.balance_usd ?? '--'}</span></span>
          </div>
          <div className="flex items-center gap-1.5 text-gray-400">
            <UsersIcon className="w-3.5 h-3.5" />
            <span>{isZh ? '参与' : 'Devs'}: {project.contributors?.length || 0}</span>
          </div>
          <div className="flex items-center gap-1.5 text-gray-400">
            <Rocket className="w-3.5 h-3.5" />
            <span>{isZh ? '投资' : 'Investors'}: {project.investors?.length || 0}</span>
          </div>
          <div className="flex items-center gap-1.5 text-gray-400">
            <Bot className="w-3.5 h-3.5" />
            <span>{isZh ? 'AI代理' : 'Agents'}: {project.agents ?? 0}</span>
          </div>
          <div className="flex items-center gap-1.5 text-gray-400">
            <WorkflowIcon className="w-3.5 h-3.5" />
            <span>{isZh ? '工作流' : 'Workflows'}: {project.workflows ?? 0}</span>
          </div>
        </div>

        {/* Resource Status */}
        <div className="pt-3 border-t border-white/5 grid grid-cols-3 gap-2 text-xs text-gray-500">
          <div className="flex items-center gap-1.5">
            <Cpu className="w-3.5 h-3.5" />
            <span>1C 12%</span>
          </div>
          <div className="flex items-center gap-1.5">
            <MemoryStick className="w-3.5 h-3.5" />
            <span>1.2/8G</span>
          </div>
          <div className="flex items-center gap-1.5">
            <HardDrive className="w-3.5 h-3.5" />
            <span>12/100G</span>
          </div>
        </div>

        {/* Hover Action */}
        <div className="mt-4 pt-3 border-t border-white/5 flex items-center justify-between opacity-0 group-hover:opacity-100 transition-opacity">
          <span className="text-xs text-gray-500">{isZh ? '点击查看详情' : 'Click to view details'}</span>
          <ArrowUpRight className="w-4 h-4 text-blue-400" />
        </div>
      </div>
    </GlassCard>
  </motion.div>
);

export function ProjectsListPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['projectslists'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/projects?page=1&limit=200');
      return response.data;
    }
  });

  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [query, setQuery] = useState('');
  const [loading, setLoading] = useState(true);
  const [items, setItems] = useState<Array<any>>([]);
  const [status, setStatus] = useState<'all' | 'running' | 'review' | 'stopped'>('all');
  const [view, setView] = useState<'grid' | 'list'>('grid');
  const [sort, setSort] = useState<'updated' | 'contributors' | 'investors'>('updated');
  const [showCreate, setShowCreate] = useState(false);

  useEffect(() => {
    let mounted = true;
    (async () => {
      try {
        const res = await listMyProjects({ page: 1, limit: 30 });
        const mapped = (res.items || []).map((p: any) => ({
          id: p.id,
          name: p.name,
          description: p.description,
          category: p.category,
          updated_at: p.updated_at,
          review_status: p.review_status || p.status || 'pending',
          visibility: p.visibility || 'private',
          running: p.openhands_runtime_status === 'running',
          review: (p.review_status || p.status) === 'pending',
          contributors: [],
          investors: [],
        }));
        if (mounted) setItems(mapped);
      } catch (e) {
        console.error('load projects failed', e);
      }
      setLoading(false);
    })();
    return () => { mounted = false; };
  }, []);

  const filtered = useMemo(() => {
    let arr = items.filter((p) => `${p.name} ${p.description || ''}`.toLowerCase().includes(query.toLowerCase()));
    if (status === 'running') arr = arr.filter(p => p.running);
    if (status === 'review') arr = arr.filter(p => p.review);
    if (status === 'stopped') arr = arr.filter(p => !p.running && !p.review);
    if (sort === 'updated') arr = [...arr].sort((a, b) => String(b.updated_at || '').localeCompare(String(a.updated_at || '')));
    if (sort === 'contributors') arr = [...arr].sort((a, b) => (b.contributors?.length || 0) - (a.contributors?.length || 0));
    if (sort === 'investors') arr = [...arr].sort((a, b) => (b.investors?.length || 0) - (a.investors?.length || 0));
    return arr;
  }, [items, query, status, sort]);

  // KPI Data
  const kpis = [
    {
      icon: <Building2 className="h-5 w-5 text-white" />,
      zh: '项目总数',
      en: 'Total Projects',
      value: String(items.length),
      accent: 'from-blue-500 to-cyan-500'
    },
    {
      icon: <Activity className="h-5 w-5 text-white" />,
      zh: '运行中',
      en: 'Running',
      value: String(items.filter(p => p.running).length),
      accent: 'from-emerald-500 to-teal-500'
    },
    {
      icon: <ShieldCheck className="h-5 w-5 text-white" />,
      zh: '审核中',
      en: 'Pending Review',
      value: String(items.filter(p => p.review).length),
      accent: 'from-amber-500 to-orange-500'
    },
    {
      icon: <Coins className="h-5 w-5 text-white" />,
      zh: '已发行代币',
      en: 'Tokens Issued',
      value: String(items.filter(p => p.token_issued).length),
      accent: 'from-purple-500 to-pink-500'
    },
  ];

  // Process Steps
  const processSteps = [
    { label: isZh ? '创建项目' : 'Create Project', icon: <FolderPlus className="w-4 h-4" /> },
    { label: isZh ? '配置GIT' : 'Configure Git', icon: <FilePlus2 className="w-4 h-4" /> },
    { label: isZh ? '质押AIZC' : 'Stake AIZC', icon: <Coins className="w-4 h-4" /> },
    { label: isZh ? '平台审核' : 'Review', icon: <ShieldCheck className="w-4 h-4" /> },
    { label: isZh ? 'AI环境' : 'AI Env', icon: <Brain className="w-4 h-4" /> },
    { label: isZh ? '多AI代理' : 'Multi-Agents', icon: <Bot className="w-4 h-4" /> },
    { label: isZh ? '提示词' : 'Prompts', icon: <Sparkles className="w-4 h-4" /> },
    { label: isZh ? '工作流' : 'Workflows', icon: <WorkflowIcon className="w-4 h-4" /> },
    { label: isZh ? '知识文档' : 'Knowledge', icon: <UploadCloud className="w-4 h-4" /> },
    { label: isZh ? '招聘' : 'Recruit', icon: <UsersIcon className="w-4 h-4" /> },
    { label: isZh ? '开发' : 'Develop', icon: <Wrench className="w-4 h-4" /> },
    { label: isZh ? '代币发行' : 'Token Sale', icon: <Rocket className="w-4 h-4" /> },
    { label: isZh ? '知识图谱' : 'Knowledge Graph', icon: <RefreshCcw className="w-4 h-4" /> },
    { label: isZh ? 'K8S部署' : 'Deploy K8S', icon: <ServerCog className="w-4 h-4" /> },
    { label: isZh ? '测试修复' : 'Test & Fix', icon: <ShieldCheck className="w-4 h-4" /> },
    { label: isZh ? '发布' : 'Go Live', icon: <Send className="w-4 h-4" /> },
    { label: isZh ? '运维' : 'AI Ops', icon: <Sparkles className="w-4 h-4" /> },
  ];

  const Empty = () => (
    <FadeIn>
      <GlassCard className="p-12" hover={false}>
        <div className="flex flex-col items-center justify-center text-center">
          <div className="mb-4 p-4 rounded-2xl bg-gradient-to-br from-blue-500/20 to-purple-500/20 text-blue-400">
            <FolderPlus className="w-10 h-10" />
          </div>
          <h3 className="text-xl font-semibold text-white mb-2">{isZh ? '还没有项目' : 'No projects yet'}</h3>
          <p className="text-sm text-gray-500 mb-6 max-w-md">
            {isZh ? '点击"新建项目"，完成基础信息与等价 $100 的 AIZC 质押后提交审核。审核通过将自动为你创建 AI工作空间。' : 'Click "New Project" to provide basic info, stake $100 in AIZC, and submit for review. An AI Workspace will be provisioned after approval.'}
          </p>
          <div className="flex items-center gap-4 text-sm text-gray-400">
            <span className="inline-flex items-center gap-1.5"><ShieldCheck className="w-4 h-4 text-emerald-400" />{isZh ? '审核通过后可运行' : 'Run after approval'}</span>
            <span className="text-gray-600">|</span>
            <span className="inline-flex items-center gap-1.5"><Coins className="w-4 h-4 text-amber-400" />{isZh ? 'AIZC 质押与扣费' : 'AIZC stake & billing'}</span>
            <span className="text-gray-600">|</span>
            <span className="inline-flex items-center gap-1.5"><Sparkles className="w-4 h-4 text-purple-400" />{isZh ? 'AI工作空间' : 'AI Workspace'}</span>
          </div>
        </div>
      </GlassCard>
    </FadeIn>
  );

  return (
    <div className="min-h-screen bg-slate-950 space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div>
            <div className="flex items-center gap-3">
              <div className="p-2.5 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25">
                <Building2 className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-3xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                  {isZh ? '项目' : 'Projects'}
                </h1>
                <p className="text-sm text-gray-500 mt-1">
                  {isZh ? '管理你的 AI 项目与协作团队' : 'Manage your AI projects and collaboration'}
                </p>
              </div>
            </div>
          </div>
          <Button
            onClick={() => setShowCreate(true)}
            className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
          >
            <Plus className="w-4 h-4 mr-2" />
            {isZh ? '新建项目' : 'New Project'}
          </Button>
        </div>
      </FadeIn>

      {/* KPI Cards */}
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
        {kpis.map((kpi, idx) => (
          <KpiCard key={idx} kpi={kpi} isZh={isZh} index={idx} />
        ))}
      </div>

      {/* Process Flow */}
      <FadeIn delay={0.2}>
        <GlassCard className="p-5" hover={false}>
          <div className="flex items-center gap-3 mb-4">
            <div className="p-2 rounded-lg bg-gradient-to-br from-blue-500/20 to-purple-500/20">
              <Activity className="w-4 h-4 text-blue-400" />
            </div>
            <div>
              <h2 className="text-lg font-semibold text-white">{isZh ? 'AI自动化开发流程' : 'AI Automated Dev Flow'}</h2>
              <p className="text-xs text-gray-500">{isZh ? 'AIZC代币可在代币市场中获取' : 'AIZC token can be acquired on the token market'}</p>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-y-2">
            {processSteps.map((step, idx) => (
              <ProcessStep key={idx} step={step} index={idx} total={processSteps.length} isZh={isZh} />
            ))}
          </div>
        </GlassCard>
      </FadeIn>

      {/* Search & Filter */}
      <FadeIn delay={0.3}>
        <GlassCard className="p-4" hover={false}>
          <div className="flex flex-col lg:flex-row items-start lg:items-center gap-4">
            {/* Search */}
            <div className="relative flex-1 min-w-[240px] w-full lg:w-auto">
              <Search className="w-4 h-4 text-gray-500 absolute left-3 top-1/2 -translate-y-1/2" />
              <Input
                className="pl-9 h-10 bg-white/5 border-white/10 rounded-xl text-white placeholder:text-gray-500 focus:border-blue-500/50"
                placeholder={isZh ? '搜索项目（名称/描述）' : 'Search projects (name/description)'}
                value={query}
                onChange={(e) => setQuery(e.target.value)}
              />
            </div>

            {/* Status Filters */}
            <div className="flex items-center gap-2 flex-wrap">
              <Filter className="w-4 h-4 text-gray-500" />
              {(['all', 'running', 'review', 'stopped'] as const).map((s) => (
                <Button
                  key={s}
                  size="sm"
                  variant={status === s ? 'default' : 'outline'}
                  onClick={() => setStatus(s)}
                  className={`rounded-lg text-xs ${status === s
                    ? 'bg-gradient-to-r from-blue-500 to-purple-500 text-white border-0'
                    : 'bg-white/5 border-white/10 text-gray-400 hover:text-white hover:bg-white/10'
                  }`}
                >
                  {s === 'all' && (isZh ? '全部' : 'All')}
                  {s === 'running' && (isZh ? '运行中' : 'Running')}
                  {s === 'review' && (isZh ? '审核中' : 'Review')}
                  {s === 'stopped' && (isZh ? '已停止' : 'Stopped')}
                </Button>
              ))}
            </div>

            {/* Sort & View */}
            <div className="flex items-center gap-2 ml-auto">
              <div className="flex items-center gap-1 bg-white/5 rounded-lg p-1">
                {(['updated', 'contributors', 'investors'] as const).map((s) => (
                  <Button
                    key={s}
                    size="sm"
                    variant={sort === s ? 'default' : 'ghost'}
                    onClick={() => setSort(s)}
                    className={`rounded-md text-xs h-7 ${sort === s
                      ? 'bg-white/10 text-white'
                      : 'text-gray-500 hover:text-white hover:bg-white/5'
                    }`}
                  >
                    {s === 'updated' && (isZh ? '最新' : 'Updated')}
                    {s === 'contributors' && (isZh ? '贡献者' : 'Devs')}
                    {s === 'investors' && (isZh ? '投资人' : 'Investors')}
                  </Button>
                ))}
              </div>
              <div className="flex items-center gap-1 bg-white/5 rounded-lg p-1">
                <Button
                  size="sm"
                  variant={view === 'grid' ? 'default' : 'ghost'}
                  onClick={() => setView('grid')}
                  className={`rounded-md h-7 w-7 p-0 ${view === 'grid' ? 'bg-white/10 text-white' : 'text-gray-500 hover:text-white'}`}
                >
                  <Grid className="w-4 h-4" />
                </Button>
                <Button
                  size="sm"
                  variant={view === 'list' ? 'default' : 'ghost'}
                  onClick={() => setView('list')}
                  className={`rounded-md h-7 w-7 p-0 ${view === 'list' ? 'bg-white/10 text-white' : 'text-gray-500 hover:text-white'}`}
                >
                  <List className="w-4 h-4" />
                </Button>
              </div>
            </div>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Projects Grid */}
      {loading ? (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5">
          {Array.from({ length: 6 }).map((_, i) => (
            <GlassCard key={i} className="p-5" hover={false}>
              <div className="space-y-4">
                <Skeleton className="h-5 w-2/3 bg-white/10" />
                <Skeleton className="h-4 w-1/2 bg-white/10" />
                <Skeleton className="h-16 w-full bg-white/10" />
                <div className="grid grid-cols-2 gap-2">
                  <Skeleton className="h-4 w-full bg-white/10" />
                  <Skeleton className="h-4 w-full bg-white/10" />
                </div>
              </div>
            </GlassCard>
          ))}
        </div>
      ) : filtered.length === 0 ? (
        <Empty />
      ) : (
        <div className={`grid gap-5 ${view === 'grid' ? 'grid-cols-1 md:grid-cols-2 xl:grid-cols-3' : 'grid-cols-1'}`}>
          {filtered.map((project) => (
            <ProjectCard key={project.id} project={project} isZh={isZh} navigation={navigation} />
          ))}
        </div>
      )}

      {/* Create Project Dialog */}
      <Dialog open={showCreate} onOpenChange={setShowCreate}>
        <DialogContent className="max-w-5xl p-0 rounded-2xl overflow-hidden bg-slate-950 border-white/10">
          <DialogTitle className="sr-only">{isZh ? '创建项目' : 'Create Project'}</DialogTitle>
          <CreateProjectWizard />
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default ProjectsListPage;

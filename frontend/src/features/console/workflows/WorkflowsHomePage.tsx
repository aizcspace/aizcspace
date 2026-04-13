import { useMemo, useState, useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Card } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { Badge } from '../../../components/ui/badge';
import { useToast } from '../../../hooks/use-toast';
import { motion } from 'framer-motion';
import { Plus, Search, Rocket, Users, Bookmark, ExternalLink, Star, Workflow as WorkflowIcon, Play, Heart, ShoppingCart, TrendingUp, Clock, CheckCircle, Filter, Grid, Zap, Brain, Database, BarChart3, Target, Edit, RefreshCw, Download, Sparkles } from 'lucide-react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useLanguage } from '../../../context/LanguageContext';
import { PLATFORM_TOKEN_SYMBOL } from '../../../config/platform';
import { apiClient } from '@/services/api';
import { installWorkflowRelease, listWorkflowReleases } from '../../../services/workflows';
import { useWorkflowStore } from '../../../stores/workflowStore';
import { WorkflowCardSkeleton } from './components/WorkflowCardSkeleton';
import { useKeyboardShortcuts } from '../../../hooks/useKeyboardShortcuts';

import type { Workflow } from '../../../stores/workflowStore';

type WorkflowItem = Workflow & {
  releaseId?: string;
  sourceWorkflowId?: string;
  desc?: string;
  descEn?: string;
};

// Animation variants
const fadeIn = {
  hidden: { opacity: 0, y: 20 },
  visible: { opacity: 1, y: 0, transition: { duration: 0.5 } },
};

const staggerContainer = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: {
      staggerChildren: 0.1,
    },
  },
};

// Glass Card Component
const GlassCard = ({ children, className = '' }: { children: React.ReactNode; className?: string }) => (
  <div className={`relative overflow-hidden rounded-2xl bg-gray-900/50 backdrop-blur-xl border border-white/10 shadow-2xl ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 pointer-events-none" />
    {children}
  </div>
);

// Fade In Component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay }}
  >
    {children}
  </motion.div>
);

// KPI Card Component
const KpiCard = ({ icon: Icon, label, value, color }: { icon: any; label: string; value: string; color: string }) => (
  <GlassCard className="p-4 group hover:border-white/20 transition-all duration-300">
    <div className="flex items-center gap-3">
      <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${color} flex items-center justify-center shadow-lg group-hover:shadow-xl transition-shadow`}>
        <Icon className="w-5 h-5 text-white" />
      </div>
      <div>
        <p className="text-gray-400 text-xs">{label}</p>
        <p className="text-white font-bold text-lg">{value}</p>
      </div>
    </div>
  </GlassCard>
);

// Status Badge with pulse animation
const StatusBadge = ({ status }: { status: string }) => {
  const styles: Record<string, string> = {
    running: 'bg-blue-500/20 text-blue-400 border-blue-500/30',
    pending: 'bg-amber-500/20 text-amber-400 border-amber-500/30',
    completed: 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30',
    failed: 'bg-red-500/20 text-red-400 border-red-500/30',
    system: 'bg-cyan-500/20 text-cyan-400 border-cyan-500/30',
    public: 'bg-purple-500/20 text-purple-400 border-purple-500/30',
    me: 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30',
  };
  const labels: Record<string, { zh: string; en: string }> = {
    running: { zh: '运行中', en: 'Running' },
    pending: { zh: '等待中', en: 'Pending' },
    completed: { zh: '已完成', en: 'Completed' },
    failed: { zh: '失败', en: 'Failed' },
    system: { zh: '系统', en: 'System' },
    public: { zh: '市场', en: 'Market' },
    me: { zh: '我的', en: 'Mine' },
  };

  return (
    <span className={`px-3 py-1 rounded-full text-xs font-medium border ${styles[status] || 'bg-gray-500/20 text-gray-400 border-gray-500/30'} flex items-center gap-1.5`}>
      {status === 'running' && <span className="w-1.5 h-1.5 rounded-full bg-blue-400 animate-pulse" />}
      {labels[status]?.zh || status}
    </span>
  );
};

export default function WorkflowsHomePage() {
  const { isZh } = useLanguage();
  const [q, setQ] = useState('');
  const [tab, setTab] = useState<'all'|'system'|'me'|'public'|'fav'|'market'>('market');
  const [marketCategory, setMarketCategory] = useState<string>('all');
  const [marketSort, setMarketSort] = useState<'hot'|'latest'|'rate'>('hot');
  const [guideCollapsed, setGuideCollapsed] = useState<boolean>(false);
  const { favorites, toggleFavorite: toggleFav } = useWorkflowStore();
  const navigation = useNavigationAdapter();

  useKeyboardShortcuts([
    { key: 'n', ctrl: true, handler: () => navigation.push('/console/workflows/edit/new?fs=1'), description: 'New workflow' },
    { key: 'r', ctrl: true, handler: () => refetchWorkflows(), description: 'Refresh' },
    { key: 'f', ctrl: true, handler: () => document.querySelector<HTMLInputElement>('input[type="text"]')?.focus(), description: 'Focus search' },
  ]);

  // 获取工作流列表（草稿/我的/系统/公开） 或 市场（Releases）
  const { toast } = useToast();
  const { data: workflowsData, isLoading: workflowsLoading, isFetching: workflowsFetching, refetch: refetchWorkflows, error: workflowsError } = useQuery({
    queryKey: ['workflows-list', tab, q, marketCategory],
    queryFn: async () => {
      try {
        if (tab === 'market') {
          const releases = await listWorkflowReleases({
            page: 1,
            limit: 100,
            status: 'published',
            ...(marketCategory !== 'all' ? { category: marketCategory } : {}),
            ...(q ? { search: q } : {}),
          });
          return Array.isArray(releases) ? releases : [];
        }

        const res = await apiClient.get('/v2/workflows', {
          params: {
            page: 1,
            limit: 100,
            ...(tab === 'system' && { visibility: 'system' }),
            ...(tab === 'me' && { owner: 'me' }),
            ...(tab === 'public' && { visibility: 'public' }),
            ...(q && { search: q }),
          },
        });
        return res.data?.items || [];
      } catch (error: any) {
        const errorMsg = error?.response?.data?.message || error?.message || (isZh ? '无法加载工作流列表' : 'Failed to load workflows');
        console.error('[WorkflowsHomePage] Failed to fetch workflows:', { error, tab, q });
        toast({
          title: isZh ? '加载失败' : 'Load Failed',
          description: errorMsg,
          variant: 'destructive',
        });
        return [];
      }
    },
    retry: 2,
    retryDelay: 1000,
  });

  // 获取工作流运行统计
  const { data: runsStats } = useQuery({
    queryKey: ['workflows-runs-stats'],
    queryFn: async () => {
      try {
        const res = await apiClient.get('/v2/workflows/runs', {
          params: { page: 1, limit: 1000 },
        });
        const runs = res.data?.items || [];
        const stats: Record<string, { runs: number; success: number }> = {};
        runs.forEach((run: any) => {
          const wfId = run.workflowId;
          if (!wfId) return;
          if (!stats[wfId]) {
            stats[wfId] = { runs: 0, success: 0 };
          }
          stats[wfId].runs++;
          if (run.status === 'COMPLETED' || run.status === 'SUCCEEDED') {
            stats[wfId].success++;
          }
        });
        return stats;
      } catch {
        return {};
      }
    },
  });

  useEffect(()=>{
    const params = new URLSearchParams(window.location.search);
    const t = params.get('tab') as any;
    if (t && ['all','system','me','public','fav','market'].includes(t)) setTab(t);
  },[]);


  // 转换API数据为WorkflowItem格式
  const workflowsList = useMemo((): WorkflowItem[] => {
    if (!workflowsData) return [];
    return workflowsData.map((w: Record<string, any>): WorkflowItem => {
      // market release mapping
      if (tab === 'market') {
        const releaseId = String(w.id || w.release_id || w.releaseId || '');
        const wfId = String(w.workflowId || w.workflow_id || '');
        return {
          id: releaseId || wfId || '-',
          releaseId: releaseId || undefined,
          sourceWorkflowId: wfId || undefined,
          name: w.title || w.name || '-',
          nameEn: w.titleEn || w.title_en || w.nameEn || w.name_en,
          desc: w.description || w.desc,
          descEn: w.descriptionEn || w.description_en,
          tags: w.tags || [],
          owner: 'other',
          visibility: 'public',
          runs: 0,
          successRate: 0,
          updatedAt: w.updatedAt || w.updated_at || w.createdAt || w.created_at,
          likes: w.likes || 0,
          category: w.category || 'knowledge',
          priceAIZC: w.priceAIZC || w.price_aizc || 0,
        } as WorkflowItem;
      }

      const stats = runsStats?.[w.id || w.workflow_id] || { runs: 0, success: 0 };
      const successRate = stats.runs > 0 ? stats.success / stats.runs : 0;
      return {
        id: w.id || w.workflow_id || String(w.templateId || w.template_id),
        name: w.name || w.title || '-',
        nameEn: w.nameEn || w.name_en,
        desc: w.description || w.desc,
        descEn: w.descriptionEn || w.description_en,
        tags: w.tags || [],
        owner: w.owner === 'me' || w.visibility === 'private' ? 'me' :
               w.visibility === 'system' ? 'system' : 'other',
        visibility: w.visibility || 'public',
        runs: stats.runs || w.runs || 0,
        successRate,
        updatedAt: w.updatedAt || w.updated_at || w.updatedAt,
        likes: w.likes || 0,
        category: w.category || 'knowledge',
        priceAIZC: w.priceAIZC || w.price_aizc,
      } as WorkflowItem;
    });
  }, [workflowsData, runsStats]);

  const listBase = useMemo((): WorkflowItem[] => {
    const s = q.trim().toLowerCase();
    return workflowsList.filter((w) => {
      if (tab === 'system' && w.visibility !== 'system') return false;
      if (tab === 'me' && w.owner !== 'me') return false;
      if (tab === 'public' && w.visibility !== 'public') return false;
      if (tab === 'fav' && !favorites.includes(w.id)) return false;
      if (tab === 'market') return true;
      if (!s) return true;
      const name = `${w.name} ${w.nameEn||''}`.toLowerCase();
      const desc = `${w.desc||''} ${w.descEn||''}`.toLowerCase();
      return name.includes(s) || desc.includes(s) || (w.tags||[]).some((t: string) => t.toLowerCase().includes(s));
    });
  }, [workflowsList, q, tab, favorites]);

  const marketList = useMemo((): WorkflowItem[] => {
    let arr = listBase;
    if (tab !== 'public' && tab !== 'market') return arr;
    if (marketCategory !== 'all') arr = arr.filter((w) => w.category === marketCategory);
    if (marketSort === 'hot') arr = [...arr].sort((a, b) => (b.likes || 0) - (a.likes || 0));
    if (marketSort === 'latest') arr = [...arr].sort((a, b) => (b.updatedAt || '').localeCompare(a.updatedAt || ''));
    if (marketSort === 'rate') arr = [...arr].sort((a, b) => (b.successRate || 0) - (a.successRate || 0));
    return arr;
  }, [listBase, tab, marketCategory, marketSort]);

  const handleInstall = async (w: WorkflowItem) => {
    const releaseId = w.releaseId || w.id;
    if (!releaseId) {
      toast({
        title: isZh ? '安装失败' : 'Install Failed',
        description: isZh ? '工作流ID无效' : 'Invalid workflow ID',
        variant: 'destructive',
      });
      return;
    }
    try {
      const r = await installWorkflowRelease(String(releaseId));
      const newWfId = r?.workflowId;
      if (newWfId) {
        toast({
          title: isZh ? '安装成功' : 'Installed Successfully',
          description: isZh ? '工作流已添加到您的工作区' : 'Workflow added to your workspace',
        });
        navigation.push(`/console/workflows/edit/${encodeURIComponent(String(newWfId))}`);
      } else {
        console.error('[WorkflowsHomePage] Install succeeded but no workflow ID returned:', r);
        toast({
          title: isZh ? '安装异常' : 'Installation Issue',
          description: isZh ? '工作流已安装但无法跳转编辑器' : 'Workflow installed but cannot navigate to editor',
          variant: 'destructive',
        });
      }
    } catch (e: any) {
      const errorMsg = e?.response?.data?.message || e?.message || (isZh ? '未知错误' : 'Unknown error');
      console.error('[WorkflowsHomePage] Failed to install workflow:', { releaseId, error: e });
      toast({
        title: isZh ? '安装失败' : 'Install Failed',
        description: errorMsg,
        variant: 'destructive',
      });
    }
  };

  // 刷新数据
  const handleRefresh = () => {
    refetchWorkflows();
  };

  const MARKET_CATEGORIES = [
    { id: 'all', zh: '全部', en: 'All' },
    { id: 'knowledge', zh: '运营', en: 'Operations' },
    { id: 'devops', zh: '运维', en: 'Maintenance' },
    { id: 'automation', zh: '营销', en: 'Marketing' },
    { id: 'development', zh: '开发', en: 'Development' },
  ] as const;
  const MARKET_SORTS = [
    { id: 'hot', zh: '最热', en: 'Hot' },
    { id: 'latest', zh: '最新', en: 'Latest' },
    { id: 'rate', zh: '成功率', en: 'Success' },
  ] as const;

  const CardItem = ({ w }: { w: WorkflowItem }) => (
    <GlassCard className="group p-6 hover:border-white/20 transition-all duration-300 hover:scale-[1.02] hover:shadow-blue-500/10">
      <div className="flex items-start justify-between mb-4">
        <div className="flex items-center gap-3">
          <div className="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 text-white flex items-center justify-center shadow-lg group-hover:shadow-xl transition-shadow">
            <WorkflowIcon className="w-6 h-6" />
          </div>
          <div className="flex-1 min-w-0">
            <h3 className="font-semibold text-white text-lg mb-1">{isZh ? w.name : (w.nameEn || w.name)}</h3>
            <p className="text-sm text-gray-400 leading-relaxed line-clamp-2">{isZh ? w.desc : (w.descEn || w.desc)}</p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          {w.visibility==='system' && <StatusBadge status="system" />}
          {w.owner==='me' && <StatusBadge status="me" />}
          {w.visibility==='public' && <StatusBadge status="public" />}
        </div>
      </div>

      {/* 标签 */}
      <div className="flex items-center gap-2 mb-4">
        {(w.tags||[]).slice(0,4).map(t => (
          <Badge key={t} variant="secondary" className="text-xs px-2 py-1 bg-gray-800/50 text-gray-300 border-gray-700/50">
            {t}
          </Badge>
        ))}
        {(w.tags||[]).length > 4 && (
          <Badge variant="outline" className="text-xs px-2 py-1 border-gray-700/50 text-gray-400">
            +{(w.tags||[]).length - 4}
          </Badge>
        )}
      </div>

      {/* 统计信息 */}
      <div className="grid grid-cols-3 gap-4 p-4 bg-gray-950/30 rounded-xl mb-4 border border-white/5">
        <div className="text-center">
          <div className="flex items-center justify-center gap-1 text-gray-400 mb-1">
            <Clock className="w-4 h-4" />
            <span className="text-xs font-medium">{isZh ? '最近更新' : 'Updated'}</span>
          </div>
          <div className="text-sm font-semibold text-gray-200">{w.updatedAt||'-'}</div>
        </div>
        <div className="text-center">
          <div className="flex items-center justify-center gap-1 text-gray-400 mb-1">
            <Play className="w-4 h-4" />
            <span className="text-xs font-medium">{isZh ? '运行次数' : 'Runs'}</span>
          </div>
          <div className="text-sm font-semibold text-gray-200">{w.runs||0}</div>
        </div>
        <div className="text-center">
          <div className="flex items-center justify-center gap-1 text-gray-400 mb-1">
            <CheckCircle className="w-4 h-4" />
            <span className="text-xs font-medium">{isZh ? '成功率' : 'Success'}</span>
          </div>
          <div className="text-sm font-semibold text-gray-200">{Math.round((w.successRate||0)*100)}%</div>
        </div>
      </div>

      {/* 操作按钮 */}
      <div className="flex items-center gap-2">
        <Button
          size="sm"
          variant="outline"
          onClick={()=>navigation.push(`/console/workflows/edit/${w.id}?fs=1`)}
          className="flex-1 h-9 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white hover:border-white/20"
        >
          <Edit className="w-4 h-4 mr-2" />
          {isZh ? '编辑' : 'Edit'}
        </Button>
        <Button
          size="sm"
          variant="outline"
          className="flex-1 h-9 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white hover:border-white/20"
        >
          <Play className="w-4 h-4 mr-2" />
          {isZh ? '试用' : 'Try'}
        </Button>
        <Button
          size="sm"
          variant={favorites.includes(w.id)?'default':'outline'}
          onClick={()=>toggleFav(w.id)}
          className={`h-9 px-3 ${favorites.includes(w.id) ? 'bg-gradient-to-r from-pink-500 to-rose-500 border-0' : 'border-white/10 text-gray-300 hover:bg-white/10'}`}
        >
          <Heart className={`w-4 h-4 ${favorites.includes(w.id) ? 'fill-current' : ''}`} />
        </Button>
        <Button
          size="sm"
          variant="outline"
          className="h-9 px-3 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white hover:border-white/20"
        >
          <ExternalLink className="w-4 h-4" />
        </Button>
      </div>
    </GlassCard>
  );

  const MarketCard = ({ w }: { w: WorkflowItem }) => (
    <GlassCard className="group p-6 hover:border-white/20 transition-all duration-300 hover:scale-[1.02] hover:shadow-purple-500/10">
      <div className="flex items-start justify-between mb-4">
        <div className="flex items-center gap-4">
          <div className="w-14 h-14 rounded-2xl bg-gradient-to-br from-purple-500 via-pink-500 to-rose-500 text-white flex items-center justify-center shadow-lg group-hover:shadow-xl transition-shadow">
            <WorkflowIcon className="w-7 h-7" />
          </div>
          <div className="flex-1 min-w-0">
            <h3 className="font-bold text-white text-xl mb-2">{isZh ? w.name : (w.nameEn || w.name)}</h3>
            <p className="text-sm text-gray-400 leading-relaxed mb-3 line-clamp-2">{isZh ? w.desc : (w.descEn || w.desc)}</p>

            {/* 标签 */}
            <div className="flex items-center gap-2 mb-3">
              {(w.tags||[]).slice(0,5).map(t => (
                <Badge key={t} variant="secondary" className="text-xs px-2 py-1 bg-gray-800/50 text-gray-300 border-gray-700/50">
                  {t}
                </Badge>
              ))}
              {(w.tags||[]).length > 5 && (
                <Badge variant="outline" className="text-xs px-2 py-1 border-gray-700/50 text-gray-400">
                  +{(w.tags||[]).length - 5}
                </Badge>
              )}
            </div>

            {/* 统计信息 */}
            <div className="flex items-center gap-4 text-sm text-gray-400">
              <div className="flex items-center gap-1">
                <Play className="w-4 h-4" />
                <span>{isZh ? '运行' : 'Runs'} {w.runs||0}</span>
              </div>
              <div className="flex items-center gap-1">
                <CheckCircle className="w-4 h-4" />
                <span>{isZh ? '成功率' : 'Success'} {Math.round((w.successRate||0)*100)}%</span>
              </div>
              <div className="flex items-center gap-1">
                <Clock className="w-4 h-4" />
                <span>{isZh ? '最近' : 'Updated'} {w.updatedAt||'-'}</span>
              </div>
            </div>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <div className="flex items-center gap-1 bg-amber-500/20 text-amber-400 px-3 py-1.5 rounded-full border border-amber-500/30">
            <Star className="w-4 h-4 fill-current" />
            <span className="font-semibold">{w.likes||0}</span>
          </div>
          {w.priceAIZC && (
            <div className="flex items-center gap-1 bg-emerald-500/20 text-emerald-400 px-3 py-1.5 rounded-full border border-emerald-500/30">
              <span className="font-semibold">{w.priceAIZC} {PLATFORM_TOKEN_SYMBOL}</span>
            </div>
          )}
        </div>
      </div>

      {/* 操作按钮 */}
      <div className="flex items-center gap-3 pt-4 border-t border-white/10">
        <Button
          size="sm"
          onClick={()=>handleInstall(w)}
          className="flex-1 h-10 bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white border-0"
        >
          <Download className="w-4 h-4 mr-2" />
          {isZh ? '安装到我的工作流' : 'Install to my workflows'}
        </Button>

        <Button
          size="sm"
          variant="outline"
          onClick={()=>toggleFav(w.id)}
          className="h-10 px-4 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white hover:border-white/20"
        >
          <Heart className={`w-4 h-4 mr-2 ${favorites.includes(w.id) ? 'fill-current text-pink-500' : ''}`} />
          {isZh ? '收藏' : 'Favorite'}
        </Button>

        <Button size="sm" variant="outline" className="h-10 px-3 border-white/10 text-gray-300 hover:bg-white/10" onClick={()=>{}}>
          <ExternalLink className="w-4 h-4" />
        </Button>
      </div>
    </GlassCard>
  );

  return (
    <div className="min-h-screen bg-slate-950 p-0 w-full">
      {/* Background gradient */}
      <div className="fixed inset-0 bg-gradient-to-br from-gray-950 via-gray-900 to-gray-950 pointer-events-none" />
      <div className="fixed inset-0 bg-[radial-gradient(ellipse_at_top,rgba(59,130,246,0.1),transparent_50%)] pointer-events-none" />

      <div className="w-full space-y-6 p-6 relative max-w-none">
        {/* 页面标题 */}
        <FadeIn>
          <div className="flex justify-between items-center">
            <div>
              <h1 className="text-3xl font-bold text-white">{isZh ? '工作流管理' : 'Workflow Management'}</h1>
              <p className="text-gray-400 mt-2">{isZh ? '创建和管理自动化工作流，提升工作效率' : 'Create and manage automated workflows to improve efficiency'}</p>
            </div>
            <div className="flex items-center gap-3">
              <Button
                variant="outline"
                onClick={handleRefresh}
                disabled={workflowsLoading}
                className="h-12 px-6 flex items-center gap-2 border-white/10 text-gray-300 hover:bg-white/10 hover:text-white"
              >
                <RefreshCw className={`w-5 h-5 ${workflowsLoading ? 'animate-spin' : ''}`} />
                {isZh ? '刷新' : 'Refresh'}
              </Button>
              <Button
                className="h-12 px-6 flex items-center gap-2 bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg hover:shadow-xl transition-all duration-300"
                onClick={()=>navigation.push('/console/workflows/edit/new?fs=1')}
              >
                <Plus className="w-5 h-5" />
                {isZh ? '新建工作流' : 'New Workflow'}
              </Button>
            </div>
          </div>
        </FadeIn>

        {/* 搜索和筛选 */}
        <FadeIn delay={0.1}>
          <GlassCard className="p-6">
            <div className="flex items-center gap-4">
              <div className="relative flex-1 max-w-md">
                <Search className="w-5 h-5 text-gray-400 absolute left-3 top-1/2 transform -translate-y-1/2"/>
                <Input
                  className="pl-10 h-12 text-base bg-gray-950/50 border-white/10 text-white placeholder:text-gray-500 focus:border-blue-500/50 focus:ring-blue-500/20"
                  placeholder={isZh ? '搜索工作流（名称/标签/说明）' : 'Search workflows (name/tags/desc)'}
                  value={q}
                  onChange={(e)=>setQ(e.target.value)}
                />
              </div>
              <div className="flex items-center gap-2 text-gray-400">
                <Filter className="w-5 h-5" />
                <span className="text-sm font-medium">{isZh ? '筛选' : 'Filter'}</span>
              </div>
            </div>
          </GlassCard>
        </FadeIn>

        {/* 工作流指导 */}
        <FadeIn delay={0.2}>
          <GlassCard className="overflow-hidden">
            <div className="p-6">
              <div className="flex items-start justify-between gap-4">
                <div className="flex items-center gap-3">
                  <div className="h-10 w-10 rounded-xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 text-white flex items-center justify-center shadow-lg">
                    <Sparkles className="w-5 h-5" />
                  </div>
                  <div>
                    <h2 className="text-lg font-semibold text-white">{isZh ? '工作流指导' : 'Workflow Guide'}</h2>
                    <p className="text-sm text-gray-400">{isZh ? '了解如何创建和管理自动化工作流' : 'Learn how to create and manage automated workflows'}</p>
                  </div>
                </div>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={()=>setGuideCollapsed(!guideCollapsed)}
                  className="border-white/10 text-gray-300 hover:bg-white/10 hover:text-white"
                >
                  {guideCollapsed ? (isZh ? '展开指导' : 'Expand') : (isZh ? '最小化' : 'Minimize')}
                </Button>
              </div>

              {!guideCollapsed && (
                <motion.div
                  initial={{ opacity: 0, height: 0 }}
                  animate={{ opacity: 1, height: 'auto' }}
                  exit={{ opacity: 0, height: 0 }}
                  className="mt-6 space-y-4"
                >
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <div className="space-y-3">
                      <div className="flex items-center gap-2">
                        <Zap className="w-5 h-5 text-blue-400" />
                        <span className="font-medium text-gray-200">{isZh ? '能做什么' : 'What it does'}</span>
                      </div>
                      <p className="text-sm text-gray-400 leading-relaxed">
                        {isZh ? '自动化数据摄取/索引、RAG问答、PR评审与CI、定时报表、通知联动、代理协作等。' : 'Automate ingest/index, RAG Q&A, PR review & CI, scheduled reports, notifications and agent collaboration.'}
                      </p>
                    </div>

                    <div className="space-y-3">
                      <div className="flex items-center gap-2">
                        <Target className="w-5 h-5 text-emerald-400" />
                        <span className="font-medium text-gray-200">{isZh ? '主流程' : 'Main flow'}</span>
                      </div>
                      <p className="text-sm text-gray-400 leading-relaxed">
                        {isZh ? '触发器（手动/定时/Webhook/Git）→ 数据/AIZC → 控制（分支/循环/错误处理）→ OpenHands 执行 → 产出与通知。' : 'Triggers (manual/cron/webhook/git) → Data/AIZC → Control (branch/loop/error) → OpenHands execution → Outputs & notifications.'}
                      </p>
                    </div>
                  </div>

                  <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                    <GlassCard className="p-4 border-blue-500/20">
                      <div className="flex items-center gap-2 mb-2">
                        <Database className="w-4 h-4 text-blue-400" />
                        <span className="text-sm font-medium text-gray-200">{isZh ? 'PR 智能评审' : 'PR Smart Review'}</span>
                      </div>
                      <p className="text-xs text-gray-400">{isZh ? 'PR触发→临时索引→RAG代码审查→OpenHands跑用例→报告' : 'PR trigger → temp index → RAG code review → OpenHands tests → report'}</p>
                    </GlassCard>

                    <GlassCard className="p-4 border-emerald-500/20">
                      <div className="flex items-center gap-2 mb-2">
                        <BarChart3 className="w-4 h-4 text-emerald-400" />
                        <span className="text-sm font-medium text-gray-200">{isZh ? '日更洞察日报' : 'Daily Insight'}</span>
                      </div>
                      <p className="text-xs text-gray-400">{isZh ? '定时摄取→变化检测→洞察摘要→通知推送' : 'Cron ingest → change detection → insight summary → notify'}</p>
                    </GlassCard>

                    <GlassCard className="p-4 border-purple-500/20">
                      <div className="flex items-center gap-2 mb-2">
                        <Brain className="w-4 h-4 text-purple-400" />
                        <span className="text-sm font-medium text-gray-200">{isZh ? '项目初始化知识库' : 'Onboarding KB'}</span>
                      </div>
                      <p className="text-xs text-gray-400">{isZh ? '文档种子→索引→RAG知识卡' : 'Seed docs → index → RAG cards'}</p>
                    </GlassCard>
                  </div>
                </motion.div>
              )}
            </div>
          </GlassCard>
        </FadeIn>

        {/* 标签页导航 */}
        <FadeIn delay={0.3}>
          <GlassCard className="p-3">
            <div className="flex items-center gap-2">
              <TabButton
                active={tab === 'market'}
                onClick={()=>setTab('market')}
                icon={ShoppingCart}
                label={isZh ? '工作流市场' : 'Workflow Market'}
              />
              <TabButton
                active={tab === 'system'}
                onClick={()=>setTab('system')}
                icon={Rocket}
                label={isZh ? '平台系统' : 'Platform System'}
              />
              <TabButton
                active={tab === 'me'}
                onClick={()=>setTab('me')}
                icon={Users}
                label={isZh ? '我的' : 'Mine'}
              />
              <TabButton
                active={tab === 'fav'}
                onClick={()=>setTab('fav')}
                icon={Heart}
                label={isZh ? '收藏' : 'Favorites'}
              />
              <TabButton
                active={tab === 'all'}
                onClick={()=>setTab('all')}
                icon={Grid}
                label={isZh ? '全部' : 'All'}
              />
            </div>
          </GlassCard>
        </FadeIn>

        {/* 内容区域 */}
        <FadeIn delay={0.4}>
          <GlassCard className="overflow-hidden">
            {/* 内容标题栏 */}
            <div className="px-6 py-4 border-b border-white/10">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="h-8 w-8 rounded-lg bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 text-white flex items-center justify-center shadow-lg">
                    <WorkflowIcon className="w-5 h-5" />
                  </div>
                  <div>
                    <h2 className="text-lg font-semibold text-white">
                      {tab === 'market' && (isZh ? '工作流市场' : 'Workflow Market')}
                      {tab === 'system' && (isZh ? '平台系统工作流' : 'Platform System Workflows')}
                      {tab === 'me' && (isZh ? '我的工作流' : 'My Workflows')}
                      {tab === 'fav' && (isZh ? '收藏的工作流' : 'Favorite Workflows')}
                      {tab === 'all' && (isZh ? '所有工作流' : 'All Workflows')}
                    </h2>
                    <p className="text-sm text-gray-400">
                      {tab === 'market' && (isZh ? '发现、安装和复用平台工作流' : 'Discover, install and reuse platform workflows')}
                      {tab === 'system' && (isZh ? '平台提供的系统工作流' : 'Platform-provided system workflows')}
                      {tab === 'me' && (isZh ? '您创建的工作流' : 'Workflows you created')}
                      {tab === 'fav' && (isZh ? '您收藏的工作流' : 'Workflows you favorited')}
                      {tab === 'all' && (isZh ? '所有可用的工作流' : 'All available workflows')}
                    </p>
                  </div>
                </div>

                {tab === 'market' && (
                  <div className="flex items-center gap-2 text-sm text-gray-400">
                    <span>{isZh ? '平台代币：' : 'Token: '}</span>
                    <span className="px-2 py-1 bg-gradient-to-r from-blue-500/20 to-purple-500/20 text-blue-400 rounded-full font-medium border border-blue-500/30">{PLATFORM_TOKEN_SYMBOL}</span>
                  </div>
                )}
              </div>
            </div>

            {/* 内容区 */}
            <div className="p-6">
              {workflowsLoading ? (
                <motion.div
                  variants={staggerContainer}
                  initial="hidden"
                  animate="visible"
                  className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-6"
                >
                  {Array.from({ length: 6 }).map((_, i) => (
                    <WorkflowCardSkeleton key={i} />
                  ))}
                </motion.div>
              ) : workflowsError ? (
                <div className="h-64 flex items-center justify-center">
                  <div className="text-center">
                    <div className="w-16 h-16 rounded-full bg-red-500/20 flex items-center justify-center mx-auto mb-4 border border-red-500/30">
                      <ExternalLink className="w-8 h-8 text-red-400" />
                    </div>
                    <p className="text-white font-semibold mb-2">{isZh ? '加载失败' : 'Load Failed'}</p>
                    <p className="text-gray-400 text-sm mb-4">{isZh ? '无法连接到服务器' : 'Cannot connect to server'}</p>
                    <Button onClick={() => refetchWorkflows()} variant="outline" className="border-white/10 text-gray-300 hover:bg-white/10">
                      <RefreshCw className="w-4 h-4 mr-2" />
                      {isZh ? '重试' : 'Retry'}
                    </Button>
                  </div>
                </div>
              ) : listBase.length === 0 ? (
                <div className="h-64 flex items-center justify-center">
                  <div className="text-center">
                    <WorkflowIcon className="w-16 h-16 text-gray-600 mx-auto mb-4" />
                    <p className="text-gray-300 text-lg">{isZh ? '暂无工作流' : 'No workflows'}</p>
                    <p className="text-gray-500 text-sm mt-2">{isZh ? '点击"新建工作流"开始创建' : 'Click "New Workflow" to get started'}</p>
                  </div>
                </div>
              ) : tab === 'market' ? (
                <div className="space-y-6">
                  {/* 筛选器 */}
                  <div className="flex items-center gap-6">
                    <div className="flex items-center gap-3">
                      <Filter className="w-5 h-5 text-gray-400" />
                      <span className="text-sm font-medium text-gray-300">{isZh ? '类别' : 'Category'}</span>
                      <div className="flex items-center gap-2">
                        {MARKET_CATEGORIES.map(c => (
                          <FilterButton
                            key={c.id}
                            active={marketCategory === c.id}
                            onClick={()=>setMarketCategory(c.id as any)}
                            label={isZh ? c.zh : c.en}
                          />
                        ))}
                      </div>
                    </div>

                    <div className="flex items-center gap-3">
                      <TrendingUp className="w-5 h-5 text-gray-400" />
                      <span className="text-sm font-medium text-gray-300">{isZh ? '排序' : 'Sort'}</span>
                      <div className="flex items-center gap-2">
                        {MARKET_SORTS.map(s => (
                          <FilterButton
                            key={s.id}
                            active={marketSort === s.id}
                            onClick={()=>setMarketSort(s.id as any)}
                            label={isZh ? s.zh : s.en}
                            variant="green"
                          />
                        ))}
                      </div>
                    </div>
                  </div>

                  {/* 市场工作流列表 */}
                  <motion.div
                    variants={staggerContainer}
                    initial="hidden"
                    animate="visible"
                    className="grid grid-cols-1 lg:grid-cols-2 gap-6"
                  >
                    {marketList.map((w: any) => <MarketCard key={w.id} w={w} />)}
                  </motion.div>
                </div>
              ) : (
                <motion.div
                  variants={staggerContainer}
                  initial="hidden"
                  animate="visible"
                  className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4 md:gap-6"
                >
                  {listBase.map((w) => <CardItem key={w.id} w={w} />)}
                </motion.div>
              )}
            </div>
          </GlassCard>
        </FadeIn>
      </div>
    </div>
  );
}

// Tab Button Component
const TabButton = ({ active, onClick, icon: Icon, label }: { active: boolean; onClick: () => void; icon: any; label: string }) => (
  <button
    onClick={onClick}
    className={`flex items-center gap-2 h-12 px-4 rounded-xl transition-all duration-300 hover:scale-105 ${
      active
        ? 'bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 text-white shadow-lg'
        : 'text-gray-400 hover:bg-white/5 hover:text-white'
    }`}
  >
    <Icon className="w-5 h-5" />
    <span className="font-medium">{label}</span>
  </button>
);

// Filter Button Component
const FilterButton = ({ active, onClick, label, variant = 'blue' }: { active: boolean; onClick: () => void; label: string; variant?: 'blue' | 'green' }) => {
  const activeClasses = variant === 'blue'
    ? 'bg-blue-500 text-white shadow-lg shadow-blue-500/25'
    : 'bg-emerald-500 text-white shadow-lg shadow-emerald-500/25';

  return (
    <button
      onClick={onClick}
      className={`px-3 py-1.5 rounded-lg text-sm font-medium transition-all duration-200 ${
        active
          ? activeClasses
          : 'bg-gray-800/50 text-gray-400 hover:bg-gray-700/50 hover:text-gray-300'
      }`}
    >
      {label}
    </button>
  );
};

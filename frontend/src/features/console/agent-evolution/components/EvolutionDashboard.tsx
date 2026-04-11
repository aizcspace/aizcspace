/**
 * EvolutionDashboard — Agent 进化监控面板主组件
 *
 * 布局:
 *   ┌─────────────────────────────────────────────────────┐
 *   │  Agent 进化中心  [触发进化] [策略: balanced ▼]      │
 *   ├──────────┬──────────┬──────────┬────────────────────┤
 *   │ 进化次数  │ 成功率   │ 活跃基因  │ 最近进化            │
 *   ├──────────┴──────────┴──────────┴────────────────────┤
 *   │ [进化日志] [基因库] [记忆图谱] [固化胶囊] [反思]     │
 *   ├─────────────────────────────────────────────────────┤
 *   │                  选中 Tab 的内容                      │
 *   └─────────────────────────────────────────────────────┘
 */

import React, { lazy, Suspense, useEffect } from 'react';
import { motion } from 'framer-motion';
import { Button } from '@/components/ui/button';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import {
  Zap,
  GitBranch,
  Activity,
  Clock,
  CheckCircle2,
  XCircle,
  RefreshCw,
  Code2,
  ScrollText,
  Dna,
  BrainCircuit,
  Package,
  Lightbulb,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { useEvolutionStore } from '../store';
import { useEvolutionStatus, useTriggerEvolve, useUpdateStrategy } from '../api';
import type { EvolveStrategy } from '../types';

// Lazy-load heavy sub-panels
const EvolutionTimeline = lazy(() => import('./EvolutionTimeline'));
const GenePool = lazy(() => import('./GenePool'));
const MemoryGraphView = lazy(() => import('./MemoryGraphView'));
const CapsuleList = lazy(() => import('./CapsuleList'));
const EvoStrategySelector = lazy(() => import('./EvoStrategySelector'));

// ── Stat Card ─────────────────────────────────────────────

interface StatCardProps {
  label: string;
  value: string | number;
  icon: React.ReactNode;
  sub?: string;
  highlight?: boolean;
}

function StatCard({ label, value, icon, sub, highlight }: StatCardProps) {
  return (
    <div
      className={cn(
        'bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-xl p-4 hover:border-white/20 transition-all',
        highlight && 'border-blue-500/30',
      )}
    >
      <div className="flex items-start justify-between">
        <div>
          <p className="text-xs text-gray-400">{label}</p>
          <p className="text-2xl font-bold mt-0.5 leading-none text-white">{value}</p>
          {sub && <p className="text-xs text-gray-400 mt-1">{sub}</p>}
        </div>
        <div className="text-gray-400 mt-0.5">{icon}</div>
      </div>
    </div>
  );
}

// ── Trigger Dialog ─────────────────────────────────────────

interface TriggerDialogProps {
  agentId: string;
  open: boolean;
  onOpenChange: (v: boolean) => void;
}

function TriggerDialog({ agentId, open, onOpenChange }: TriggerDialogProps) {
  const { pendingStrategy, setPendingStrategy } = useEvolutionStore();
  const trigger = useTriggerEvolve(agentId);

  async function handleConfirm() {
    await trigger.mutateAsync({ strategy: pendingStrategy, mode: 'once' });
    onOpenChange(false);
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-sm bg-slate-900 border border-white/10 text-white">
        <DialogHeader>
          <DialogTitle className="text-white">触发进化循环</DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <p className="text-sm text-gray-400">
            选择此次进化策略，系统将立即提取信号并生成进化提示词。
          </p>
          <Suspense fallback={<Skeleton className="h-16 w-full" />}>
            <EvoStrategySelector
              value={pendingStrategy}
              onChange={setPendingStrategy}
            />
          </Suspense>
        </div>
        <DialogFooter>
          <Button
            variant="outline"
            onClick={() => onOpenChange(false)}
            className="border border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
          >
            取消
          </Button>
          <Button
            onClick={handleConfirm}
            disabled={trigger.isPending}
            className="gap-1.5 bg-gradient-to-r from-blue-600 to-cyan-600 hover:from-blue-700 hover:to-cyan-700 text-white border-0"
          >
            {trigger.isPending ? (
              <RefreshCw className="w-4 h-4 animate-spin" />
            ) : (
              <Zap className="w-4 h-4" />
            )}
            触发进化
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

// ── GEP Prompt Dialog ──────────────────────────────────────

function PromptDialog() {
  const { promptDialogOpen, promptContent, closePromptDialog } = useEvolutionStore();

  return (
    <Dialog open={promptDialogOpen} onOpenChange={(v) => !v && closePromptDialog()}>
      <DialogContent className="max-w-2xl max-h-[80vh] bg-slate-900 border border-white/10 text-white">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2 text-white">
            <Code2 className="w-4 h-4" />
            GEP Evolution Prompt
          </DialogTitle>
        </DialogHeader>
        <div className="overflow-auto">
          <pre className="text-xs font-mono bg-white/5 rounded-md p-4 whitespace-pre-wrap leading-relaxed max-h-[60vh] overflow-auto text-gray-300">
            {promptContent}
          </pre>
        </div>
        <DialogFooter>
          <Button
            variant="outline"
            onClick={closePromptDialog}
            className="border border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
          >
            关闭
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

// ── Panel Skeleton ─────────────────────────────────────────

function PanelSkeleton() {
  return (
    <div className="space-y-3">
      {Array.from({ length: 4 }).map((_, i) => (
        <Skeleton key={i} className="h-16 w-full rounded-lg" />
      ))}
    </div>
  );
}

// ── Main Dashboard ─────────────────────────────────────────

interface EvolutionDashboardProps {
  agentId: string;
  className?: string;
}

const EvolutionDashboard: React.FC<EvolutionDashboardProps> = ({
  agentId,
  className,
}) => {
  const {
    activeTab,
    setActiveTab,
    pendingStrategy,
    setPendingStrategy,
    triggerDialogOpen,
    openTriggerDialog,
    closeTriggerDialog,
    setAgentId,
  } = useEvolutionStore();

  const { data: status, isLoading: statusLoading } = useEvolutionStatus(agentId);
  const updateStrategy = useUpdateStrategy(agentId);

  // Sync agentId into store
  useEffect(() => {
    setAgentId(agentId);
  }, [agentId, setAgentId]);

  // Sync strategy from server → local
  useEffect(() => {
    if (status?.strategy) {
      setPendingStrategy(status.strategy);
    }
  }, [status?.strategy, setPendingStrategy]);

  async function handleStrategyChange(s: EvolveStrategy) {
    setPendingStrategy(s);
    await updateStrategy.mutateAsync(s);
  }

  // Format relative time
  function lastEvoTime(): string {
    if (!status?.last_cycle_at) return '—';
    const diff = Date.now() - new Date(status.last_cycle_at).getTime();
    const mins = Math.floor(diff / 60_000);
    if (mins < 1) return '刚刚';
    if (mins < 60) return `${mins} 分钟前`;
    return `${Math.floor(mins / 60)} 小时前`;
  }

  const successPct = status
    ? `${(status.success_rate * 100).toFixed(1)}%`
    : '—';

  return (
    <div className={cn('space-y-5', className)}>
      {/* ── Header ─────────────────────────────────────────── */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <Dna className="w-5 h-5 text-blue-400" />
          <h2 className="text-lg font-semibold text-white">Agent 进化中心</h2>
          {status?.is_running && (
            <span className="inline-flex items-center gap-1 bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-xs px-2 py-0.5 rounded-full animate-pulse">
              <Activity className="w-3 h-3" />
              运行中
            </span>
          )}
        </div>

        <div className="flex items-center gap-3">
          {/* Strategy selector */}
          <Suspense fallback={<Skeleton className="h-9 w-36" />}>
            <EvoStrategySelector
              value={pendingStrategy}
              onChange={handleStrategyChange}
              disabled={updateStrategy.isPending}
            />
          </Suspense>

          {/* Trigger button */}
          <Button
            className="gap-1.5 bg-gradient-to-r from-blue-600 to-cyan-600 hover:from-blue-700 hover:to-cyan-700 text-white border-0"
            onClick={openTriggerDialog}
          >
            <Zap className="w-4 h-4" />
            触发进化
          </Button>
        </div>
      </div>

      {/* ── Stats Row ───────────────────────────────────────── */}
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
        {statusLoading ? (
          Array.from({ length: 4 }).map((_, i) => (
            <Skeleton key={i} className="h-[88px] rounded-lg" />
          ))
        ) : (
          <>
            <StatCard
              label="进化次数"
              value={status?.cycle_count ?? 0}
              icon={<GitBranch className="w-5 h-5" />}
            />
            <StatCard
              label="成功率"
              value={successPct}
              icon={<CheckCircle2 className="w-5 h-5 text-emerald-400" />}
              highlight={(status?.success_rate ?? 0) >= 0.8}
            />
            <StatCard
              label="活跃基因"
              value={status?.active_gene_count ?? 0}
              icon={<Dna className="w-5 h-5 text-purple-400" />}
              sub={`共 ${status?.total_mutations ?? 0} 次变异`}
            />
            <StatCard
              label="最近进化"
              value={lastEvoTime()}
              icon={<Clock className="w-5 h-5" />}
            />
          </>
        )}
      </div>

      {/* ── Tabs ────────────────────────────────────────────── */}
      <Tabs
        value={activeTab}
        onValueChange={(v) => setActiveTab(v as typeof activeTab)}
      >
        <TabsList className="w-full justify-start overflow-x-auto bg-transparent border-b border-white/10 rounded-none h-auto p-0 gap-1">
          <TabsTrigger value="timeline" className="gap-1.5 data-[state=active]:bg-white/10 data-[state=active]:text-white text-gray-400 hover:text-gray-200 rounded-md mb-1">
            <ScrollText className="w-4 h-4" />
            进化日志
          </TabsTrigger>
          <TabsTrigger value="genes" className="gap-1.5 data-[state=active]:bg-white/10 data-[state=active]:text-white text-gray-400 hover:text-gray-200 rounded-md mb-1">
            <Dna className="w-4 h-4" />
            基因库
          </TabsTrigger>
          <TabsTrigger value="memory" className="gap-1.5 data-[state=active]:bg-white/10 data-[state=active]:text-white text-gray-400 hover:text-gray-200 rounded-md mb-1">
            <BrainCircuit className="w-4 h-4" />
            记忆图谱
          </TabsTrigger>
          <TabsTrigger value="capsules" className="gap-1.5 data-[state=active]:bg-white/10 data-[state=active]:text-white text-gray-400 hover:text-gray-200 rounded-md mb-1">
            <Package className="w-4 h-4" />
            固化胶囊
          </TabsTrigger>
          <TabsTrigger value="reflections" className="gap-1.5 data-[state=active]:bg-white/10 data-[state=active]:text-white text-gray-400 hover:text-gray-200 rounded-md mb-1">
            <Lightbulb className="w-4 h-4" />
            反思报告
          </TabsTrigger>
        </TabsList>

        <div className="mt-4">
          <TabsContent value="timeline" forceMount>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: activeTab === 'timeline' ? 1 : 0 }}
              className={activeTab !== 'timeline' ? 'hidden' : undefined}
            >
              <Suspense fallback={<PanelSkeleton />}>
                <EvolutionTimeline agentId={agentId} />
              </Suspense>
            </motion.div>
          </TabsContent>

          <TabsContent value="genes" forceMount>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: activeTab === 'genes' ? 1 : 0 }}
              className={activeTab !== 'genes' ? 'hidden' : undefined}
            >
              <Suspense fallback={<PanelSkeleton />}>
                <GenePool agentId={agentId} />
              </Suspense>
            </motion.div>
          </TabsContent>

          <TabsContent value="memory" forceMount>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: activeTab === 'memory' ? 1 : 0 }}
              className={activeTab !== 'memory' ? 'hidden' : undefined}
            >
              <Suspense fallback={<Skeleton className="h-[520px] w-full rounded-lg" />}>
                <MemoryGraphView agentId={agentId} />
              </Suspense>
            </motion.div>
          </TabsContent>

          <TabsContent value="capsules" forceMount>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: activeTab === 'capsules' ? 1 : 0 }}
              className={activeTab !== 'capsules' ? 'hidden' : undefined}
            >
              <Suspense fallback={<PanelSkeleton />}>
                <CapsuleList agentId={agentId} />
              </Suspense>
            </motion.div>
          </TabsContent>

          <TabsContent value="reflections" forceMount>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: activeTab === 'reflections' ? 1 : 0 }}
              className={activeTab !== 'reflections' ? 'hidden' : undefined}
            >
              <ReflectionPlaceholder />
            </motion.div>
          </TabsContent>
        </div>
      </Tabs>

      {/* ── Dialogs ─────────────────────────────────────────── */}
      <TriggerDialog
        agentId={agentId}
        open={triggerDialogOpen}
        onOpenChange={(v) => (v ? openTriggerDialog() : closeTriggerDialog())}
      />
      <PromptDialog />
    </div>
  );
};

/** 反思报告占位（可在后续 Sprint 实现） */
function ReflectionPlaceholder() {
  return (
    <div className="bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-xl">
      <div className="py-16 text-center space-y-2">
        <Lightbulb className="w-10 h-10 text-gray-400 mx-auto" />
        <p className="text-sm text-gray-400">
          反思报告每小时自动生成，展示进化效果与策略建议
        </p>
        <p className="text-xs text-gray-500">（详细图表即将上线）</p>
      </div>
    </div>
  );
}

export default EvolutionDashboard;

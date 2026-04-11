/**
 * GenePool — 基因库面板
 * 卡片式展示 Gene，包含成功率、使用次数、信号匹配；
 * 支持关键词搜索和新增基因（JSON 输入）
 */

import React, { useState, useMemo } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Progress } from '@/components/ui/progress';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Textarea } from '@/components/ui/textarea';
import {
  Search,
  Plus,
  Shield,
  Zap,
  Lightbulb,
  TrendingUp,
  Activity,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { useEvolutionGenes } from '../api';
import { useEvolutionStore } from '../store';
import type { Gene, MutationCategory } from '../types';
import { MUTATION_CATEGORY_LABELS } from '../types';

// ── Helpers ───────────────────────────────────────────────

const CATEGORY_COLOR: Record<MutationCategory, string> = {
  repair: 'border-red-500/30',
  optimize: 'border-blue-500/30',
  innovate: 'border-emerald-500/30',
};

const CATEGORY_BADGE: Record<MutationCategory, string> = {
  repair: 'bg-red-500/10 text-red-400 border border-red-500/20',
  optimize: 'bg-blue-500/10 text-blue-400 border border-blue-500/20',
  innovate: 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20',
};

const CATEGORY_ICON: Record<MutationCategory, React.ReactNode> = {
  repair: <Shield className="w-3.5 h-3.5" />,
  optimize: <Zap className="w-3.5 h-3.5" />,
  innovate: <Lightbulb className="w-3.5 h-3.5" />,
};

function successRateColor(rate: number): string {
  if (rate >= 0.8) return 'text-emerald-400';
  if (rate >= 0.6) return 'text-yellow-400';
  return 'text-red-400';
}

// ── GeneCard ──────────────────────────────────────────────

interface GeneCardProps {
  gene: Gene;
}

function GeneCard({ gene }: GeneCardProps) {
  return (
    <div className={cn('bg-slate-900/50 backdrop-blur-xl border-white/10 border border-l-4 rounded-xl hover:border-white/20 transition-all', CATEGORY_COLOR[gene.category])}>
      <div className="pb-2 pt-4 px-4">
        <div className="flex items-start justify-between gap-2">
          <div className="flex-1 min-w-0">
            <p className="text-sm font-semibold leading-tight truncate text-white">
              {gene.name}
            </p>
            {gene.description && (
              <p className="text-xs text-gray-400 mt-0.5 line-clamp-2">
                {gene.description}
              </p>
            )}
          </div>
          <span
            className={cn(
              'inline-flex items-center gap-1 text-xs font-medium px-2 py-0.5 rounded-full shrink-0',
              CATEGORY_BADGE[gene.category],
            )}
          >
            {CATEGORY_ICON[gene.category]}
            {MUTATION_CATEGORY_LABELS[gene.category]}
          </span>
        </div>
      </div>

      <div className="px-4 pb-4 space-y-3">
        {/* Stats row */}
        <div className="flex items-center gap-4 text-xs">
          <span className="flex items-center gap-1 text-gray-400">
            <TrendingUp className="w-3.5 h-3.5" />
            成功率
            <span className={cn('font-mono font-semibold ml-0.5', successRateColor(gene.success_rate))}>
              {(gene.success_rate * 100).toFixed(1)}%
            </span>
          </span>
          <span className="flex items-center gap-1 text-gray-400">
            <Activity className="w-3.5 h-3.5" />
            使用
            <span className="font-mono font-semibold text-white ml-0.5">
              {gene.usage_count}
            </span>
            次
          </span>
          <span className="text-gray-400">v{gene.version}</span>
        </div>

        {/* Success rate bar */}
        <Progress value={gene.success_rate * 100} className="h-1.5" />

        {/* Signal match tags */}
        {gene.signals_match.length > 0 && (
          <div>
            <p className="text-[10px] text-gray-500 mb-1">匹配信号</p>
            <div className="flex flex-wrap gap-1">
              {gene.signals_match.slice(0, 5).map((sig) => (
                <Badge
                  key={sig}
                  variant="outline"
                  className="text-[10px] px-1.5 py-0 h-4 font-mono border-white/10 text-gray-400"
                >
                  {sig}
                </Badge>
              ))}
              {gene.signals_match.length > 5 && (
                <Badge variant="outline" className="text-[10px] px-1.5 py-0 h-4 border-white/10 text-gray-400">
                  +{gene.signals_match.length - 5}
                </Badge>
              )}
            </div>
          </div>
        )}

        {/* Epigenetic marks */}
        {gene.epigenetic_marks.length > 0 && (
          <div className="flex flex-wrap gap-1">
            {gene.epigenetic_marks.map((mark) => (
              <span
                key={mark}
                className="text-[10px] px-1.5 py-0.5 rounded bg-slate-800 text-gray-400"
              >
                {mark}
              </span>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

// ── Add Gene Dialog ───────────────────────────────────────

interface AddGeneDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

function AddGeneDialog({ open, onOpenChange }: AddGeneDialogProps) {
  const [jsonValue, setJsonValue] = useState('');
  const [error, setError] = useState('');

  function handleSubmit() {
    try {
      JSON.parse(jsonValue);
      // TODO: call create gene API
      setError('');
      onOpenChange(false);
      setJsonValue('');
    } catch {
      setError('JSON 格式有误，请检查后重试');
    }
  }

  const exampleGene = JSON.stringify(
    {
      name: '重试指数退避',
      category: 'repair',
      description: '为超时错误添加指数退避重试逻辑',
      signals_match: ['recurring_error', 'errsig:connection_timeout'],
      strategy: ['分析根因', '添加带指数退避的重试逻辑', '设置最大重试次数'],
      validation: ['错误率下降至 1% 以下', '单元测试通过'],
    },
    null,
    2,
  );

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-lg bg-slate-900 border border-white/10 text-white">
        <DialogHeader>
          <DialogTitle className="text-white">安装新基因</DialogTitle>
        </DialogHeader>

        <div className="space-y-3">
          <p className="text-sm text-gray-400">
            粘贴 JSON 格式的 Gene 定义，或从 Hub 搜索社区基因
          </p>

          <Textarea
            value={jsonValue}
            onChange={(e) => setJsonValue(e.target.value)}
            placeholder={exampleGene}
            className="font-mono text-xs min-h-[200px] resize-y bg-white/5 border-white/10 text-white placeholder:text-gray-500"
          />

          {error && <p className="text-xs text-red-400">{error}</p>}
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
            onClick={handleSubmit}
            disabled={!jsonValue.trim()}
            className="bg-gradient-to-r from-blue-600 to-cyan-600 hover:from-blue-700 hover:to-cyan-700 text-white border-0"
          >
            安装基因
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

// ── Skeleton ─────────────────────────────────────────────

function GenePoolSkeleton() {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {Array.from({ length: 6 }).map((_, i) => (
        <Skeleton key={i} className="h-44 w-full rounded-lg" />
      ))}
    </div>
  );
}

// ── Main Component ────────────────────────────────────────

interface GenePoolProps {
  agentId: string;
}

const GenePool: React.FC<GenePoolProps> = ({ agentId }) => {
  const { geneSearchQuery, setGeneSearchQuery } = useEvolutionStore();
  const [addDialogOpen, setAddDialogOpen] = useState(false);

  const { data: genes = [], isLoading, isError } = useEvolutionGenes(agentId);

  const filtered = useMemo(() => {
    if (!geneSearchQuery.trim()) return genes;
    const q = geneSearchQuery.toLowerCase();
    return genes.filter(
      (g) =>
        g.name.toLowerCase().includes(q) ||
        g.description?.toLowerCase().includes(q) ||
        g.signals_match.some((s) => s.toLowerCase().includes(q)),
    );
  }, [genes, geneSearchQuery]);

  return (
    <div className="space-y-4">
      {/* Toolbar */}
      <div className="flex items-center gap-3">
        <div className="relative flex-1 max-w-xs">
          <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
          <Input
            value={geneSearchQuery}
            onChange={(e) => setGeneSearchQuery(e.target.value)}
            placeholder="搜索基因..."
            className="pl-8 h-9 bg-white/5 border-white/10 text-white placeholder:text-gray-500"
          />
        </div>
        <Button
          size="sm"
          className="gap-1.5 bg-gradient-to-r from-blue-600 to-cyan-600 hover:from-blue-700 hover:to-cyan-700 text-white border-0"
          onClick={() => setAddDialogOpen(true)}
        >
          <Plus className="w-4 h-4" />
          安装基因
        </Button>
      </div>

      {/* Content */}
      {isLoading && <GenePoolSkeleton />}

      {isError && (
        <div className="bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-xl">
          <div className="py-8 text-center text-gray-400 text-sm">
            加载失败，请稍后重试
          </div>
        </div>
      )}

      {!isLoading && !isError && filtered.length === 0 && (
        <div className="bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-xl">
          <div className="py-8 text-center text-gray-400 text-sm">
            {geneSearchQuery ? '没有匹配的基因' : '基因库为空，请安装基因'}
          </div>
        </div>
      )}

      {!isLoading && !isError && filtered.length > 0 && (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {filtered.map((gene) => (
            <GeneCard key={gene.id} gene={gene} />
          ))}
        </div>
      )}

      <AddGeneDialog open={addDialogOpen} onOpenChange={setAddDialogOpen} />
    </div>
  );
};

export default GenePool;

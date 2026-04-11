/**
 * StrategySelector — 进化策略卡片选择器
 *
 * 四张策略卡片：balanced / innovate / harden / repair-only
 * 每张展示描述、风险等级和图标；选中时高亮边框。
 * 点击后调用 useUpdateStrategy 将策略同步到后端。
 */

import React from 'react';
import { Card, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Scale,
  Lightbulb,
  Shield,
  Wrench,
  RefreshCw,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { useUpdateStrategy } from '../api';
import { useEvolutionStore } from '../store';
import type { EvolveStrategy } from '../types';
import { STRATEGY_OPTIONS } from '../types';

// ── Icon map ──────────────────────────────────────────────

const STRATEGY_ICON: Record<EvolveStrategy, React.ReactNode> = {
  balanced: <Scale className="w-5 h-5" />,
  innovate: <Lightbulb className="w-5 h-5" />,
  harden: <Shield className="w-5 h-5" />,
  'repair-only': <Wrench className="w-5 h-5" />,
};

const RISK_STYLE: Record<string, string> = {
  low: 'bg-green-100 text-green-700 dark:bg-green-950 dark:text-green-300',
  medium: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-950 dark:text-yellow-300',
  high: 'bg-red-100 text-red-700 dark:bg-red-950 dark:text-red-300',
};

const RISK_LABEL: Record<string, string> = {
  low: '低风险',
  medium: '中风险',
  high: '高风险',
};

// ── Props ─────────────────────────────────────────────────

interface StrategySelectorProps {
  /** Agent ID — used to call useUpdateStrategy */
  agentId: string;
  className?: string;
}

// ── Component ─────────────────────────────────────────────

const StrategySelector: React.FC<StrategySelectorProps> = ({ agentId, className }) => {
  const { pendingStrategy, setPendingStrategy } = useEvolutionStore();
  const updateStrategy = useUpdateStrategy(agentId);

  async function handleSelect(value: EvolveStrategy) {
    if (value === pendingStrategy) return;
    setPendingStrategy(value);
    await updateStrategy.mutateAsync(value);
  }

  return (
    <div className={cn('space-y-3', className)}>
      <div className="flex items-center justify-between">
        <p className="text-sm font-medium">进化策略</p>
        {updateStrategy.isPending && (
          <span className="flex items-center gap-1 text-xs text-muted-foreground">
            <RefreshCw className="w-3 h-3 animate-spin" />
            保存中…
          </span>
        )}
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
        {STRATEGY_OPTIONS.map((opt) => {
          const isSelected = pendingStrategy === opt.value;
          return (
            <Card
              key={opt.value}
              role="button"
              tabIndex={0}
              aria-pressed={isSelected}
              onClick={() => handleSelect(opt.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  handleSelect(opt.value);
                }
              }}
              className={cn(
                'cursor-pointer transition-all select-none',
                isSelected
                  ? 'border-primary ring-2 ring-primary/30 bg-primary/5 dark:bg-primary/10'
                  : 'hover:border-muted-foreground/40 hover:bg-muted/40',
                updateStrategy.isPending && 'pointer-events-none opacity-60',
              )}
            >
              <CardContent className="p-4 space-y-2">
                {/* Header */}
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <span
                      className={cn(
                        'transition-colors',
                        isSelected ? 'text-primary' : 'text-muted-foreground',
                      )}
                    >
                      {STRATEGY_ICON[opt.value]}
                    </span>
                    <span className="font-semibold text-sm">{opt.label}</span>
                  </div>
                  <Badge
                    className={cn(
                      'text-[10px] px-1.5 py-0 h-4 border-0',
                      RISK_STYLE[opt.risk],
                    )}
                  >
                    {RISK_LABEL[opt.risk]}
                  </Badge>
                </div>

                {/* Description */}
                <p className="text-xs text-muted-foreground leading-relaxed">
                  {opt.description}
                </p>

                {/* Recommended tag */}
                {opt.value === 'balanced' && (
                  <span className="inline-block text-[10px] px-1.5 py-0.5 rounded bg-primary/10 text-primary font-medium">
                    推荐
                  </span>
                )}
              </CardContent>
            </Card>
          );
        })}
      </div>
    </div>
  );
};

export default StrategySelector;

// ── Skeleton export ───────────────────────────────────────

export function StrategySelectorSkeleton() {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
      {Array.from({ length: 4 }).map((_, i) => (
        <Skeleton key={i} className="h-[90px] w-full rounded-lg" />
      ))}
    </div>
  );
}

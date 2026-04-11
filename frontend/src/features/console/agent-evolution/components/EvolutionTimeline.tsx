/**
 * EvolutionTimeline — 进化事件时间线
 * 列出 EvolutionEvent，支持按 category 筛选，点击展开 GEP Prompt
 */

import React, { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import {
  ChevronDown,
  ChevronRight,
  CheckCircle2,
  XCircle,
  Clock,
  Zap,
  Shield,
  Lightbulb,
  Code2,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { useEvolutionStore } from '../store';
import { useEvolutionEvents } from '../api';
import type { EvolutionEvent, MutationCategory } from '../types';
import { MUTATION_CATEGORY_LABELS } from '../types';

// ── 辅助工具 ──────────────────────────────────────────────

const CATEGORY_COLOR: Record<MutationCategory, string> = {
  repair: 'bg-red-500/10 text-red-400 border border-red-500/20',
  optimize: 'bg-blue-500/10 text-blue-400 border border-blue-500/20',
  innovate: 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20',
};

const CATEGORY_ICON: Record<MutationCategory, React.ReactNode> = {
  repair: <Shield className="w-3.5 h-3.5" />,
  optimize: <Zap className="w-3.5 h-3.5" />,
  innovate: <Lightbulb className="w-3.5 h-3.5" />,
};

const FILTER_OPTIONS: { value: MutationCategory | 'all'; label: string }[] = [
  { value: 'all', label: '全部' },
  { value: 'repair', label: '修复' },
  { value: 'optimize', label: '优化' },
  { value: 'innovate', label: '创新' },
];

function formatRelativeTime(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const mins = Math.floor(diff / 60_000);
  if (mins < 1) return '刚刚';
  if (mins < 60) return `${mins}分钟前`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours}小时前`;
  return `${Math.floor(hours / 24)}天前`;
}

// ── EventCard ─────────────────────────────────────────────

interface EventCardProps {
  event: EvolutionEvent;
  onViewPrompt: (prompt: string) => void;
}

function EventCard({ event, onViewPrompt }: EventCardProps) {
  const [expanded, setExpanded] = useState(false);
  const category = event.intent ?? event.mutation?.category;
  const hasPrompt = Boolean(event.gep_prompt || event.mutation?.prompt);
  const isAccepted = event.accepted ?? event.outcome?.accepted;

  return (
    <div className="border border-white/10 rounded-lg overflow-hidden bg-slate-900/50">
      {/* Header row */}
      <button
        className="w-full flex items-center gap-3 px-4 py-3 hover:bg-white/5 transition-colors text-left"
        onClick={() => setExpanded((p) => !p)}
      >
        {/* expand icon */}
        <span className="text-gray-400 shrink-0">
          {expanded ? (
            <ChevronDown className="w-4 h-4" />
          ) : (
            <ChevronRight className="w-4 h-4" />
          )}
        </span>

        {/* category badge */}
        {category && (
          <span
            className={cn(
              'inline-flex items-center gap-1 text-xs font-medium px-2 py-0.5 rounded-full shrink-0',
              CATEGORY_COLOR[category],
            )}
          >
            {CATEGORY_ICON[category]}
            {MUTATION_CATEGORY_LABELS[category]}
          </span>
        )}

        {/* signals */}
        <div className="flex flex-wrap gap-1 flex-1 min-w-0">
          {(event.signals ?? []).slice(0, 4).map((sig, i) => (
            <Badge key={i} variant="outline" className="text-[10px] px-1.5 py-0 h-5 border-white/10 text-gray-400">
              {sig.name}
            </Badge>
          ))}
          {(event.signals?.length ?? 0) > 4 && (
            <Badge variant="outline" className="text-[10px] px-1.5 py-0 h-5 border-white/10 text-gray-400">
              +{event.signals!.length - 4}
            </Badge>
          )}
        </div>

        {/* outcome icon */}
        <span className="shrink-0">
          {isAccepted === true && (
            <CheckCircle2 className="w-4 h-4 text-emerald-400" />
          )}
          {isAccepted === false && (
            <XCircle className="w-4 h-4 text-red-400" />
          )}
          {isAccepted === undefined && (
            <Clock className="w-4 h-4 text-gray-400" />
          )}
        </span>

        {/* Gene name */}
        {event.selected_gene && (
          <span className="text-xs text-gray-400 shrink-0 hidden sm:block">
            {event.selected_gene.name}
          </span>
        )}

        {/* time */}
        <span className="text-xs text-gray-400 shrink-0">
          {formatRelativeTime(event.created_at)}
        </span>
      </button>

      {/* Expanded detail */}
      <AnimatePresence>
        {expanded && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: 'auto', opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            transition={{ duration: 0.2 }}
          >
            <div className="px-4 pb-4 pt-1 border-t border-white/10 bg-white/5 space-y-3">
              {/* Gene strategy */}
              {event.selected_gene && (
                <div>
                  <p className="text-xs font-medium text-gray-400 mb-1">
                    应用基因 · {event.selected_gene.name}
                  </p>
                  <ul className="text-xs space-y-0.5 text-gray-300">
                    {event.selected_gene.strategy.map((step, i) => (
                      <li key={i} className="flex gap-1.5">
                        <span className="text-gray-500">{i + 1}.</span>
                        {step}
                      </li>
                    ))}
                  </ul>
                </div>
              )}

              {/* Outcome scores */}
              {event.outcome && (
                <div className="flex gap-4 text-xs">
                  <span className="text-gray-300">
                    分数变化：
                    <span className="font-mono text-gray-300">
                      {event.outcome.score_before.toFixed(2)}
                    </span>
                    {' → '}
                    <span
                      className={cn(
                        'font-mono font-medium',
                        event.outcome.score_delta >= 0
                          ? 'text-emerald-400'
                          : 'text-red-400',
                      )}
                    >
                      {event.outcome.score_after.toFixed(2)}
                    </span>
                    {' ('}
                    {event.outcome.score_delta >= 0 ? '+' : ''}
                    {event.outcome.score_delta.toFixed(2)}
                    {')'}
                  </span>
                </div>
              )}

              {/* View prompt button */}
              {hasPrompt && (
                <Button
                  size="sm"
                  variant="outline"
                  className="h-7 text-xs gap-1.5 border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
                  onClick={() =>
                    onViewPrompt(
                      event.gep_prompt ?? event.mutation?.prompt ?? '',
                    )
                  }
                >
                  <Code2 className="w-3.5 h-3.5" />
                  查看 GEP Prompt
                </Button>
              )}
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

// ── Skeleton ─────────────────────────────────────────────

function TimelineSkeleton() {
  return (
    <div className="space-y-3">
      {Array.from({ length: 5 }).map((_, i) => (
        <Skeleton key={i} className="h-14 w-full rounded-lg" />
      ))}
    </div>
  );
}

// ── Main Component ────────────────────────────────────────

interface EvolutionTimelineProps {
  agentId: string;
}

const EvolutionTimeline: React.FC<EvolutionTimelineProps> = ({ agentId }) => {
  const { timelineFilter, setTimelineFilter, timelinePage } = useEvolutionStore();
  const { openPromptDialog } = useEvolutionStore();
  const { data, isLoading, isError } = useEvolutionEvents(agentId, timelinePage);

  const events = data?.items ?? [];
  const filtered =
    timelineFilter === 'all'
      ? events
      : events.filter(
          (e) =>
            e.intent === timelineFilter || e.mutation?.category === timelineFilter,
        );

  return (
    <div className="space-y-4">
      {/* Filter tabs */}
      <div className="flex gap-2">
        {FILTER_OPTIONS.map((opt) => (
          <button
            key={opt.value}
            onClick={() => setTimelineFilter(opt.value)}
            className={cn(
              'text-sm px-3 py-1 rounded-md transition-colors',
              timelineFilter === opt.value
                ? 'bg-white/10 text-white'
                : 'text-gray-400 hover:text-gray-200',
            )}
          >
            {opt.label}
          </button>
        ))}
      </div>

      {/* Content */}
      {isLoading && <TimelineSkeleton />}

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
            暂无进化记录
          </div>
        </div>
      )}

      {!isLoading && !isError && (
        <div className="space-y-2">
          {filtered.map((event) => (
            <EventCard
              key={event.id}
              event={event}
              onViewPrompt={openPromptDialog}
            />
          ))}
        </div>
      )}
    </div>
  );
};

export default EvolutionTimeline;

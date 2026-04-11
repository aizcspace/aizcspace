/**
 * CapsuleList — 固化胶囊列表
 * 展示已固化的 Capsule，支持发布到 Hub
 */

import React from 'react';
import { motion } from 'framer-motion';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { Progress } from '@/components/ui/progress';
import {
  Package,
  Globe,
  Lock,
  Download,
  TrendingUp,
  Share2,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { useEvolutionCapsules } from '../api';
import type { Capsule, MutationCategory } from '../types';
import { MUTATION_CATEGORY_LABELS } from '../types';

// ── Helpers ───────────────────────────────────────────────

const CATEGORY_BADGE: Record<MutationCategory, string> = {
  repair: 'bg-red-500/10 text-red-400 border border-red-500/20',
  optimize: 'bg-blue-500/10 text-blue-400 border border-blue-500/20',
  innovate: 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20',
};

// ── CapsuleCard ───────────────────────────────────────────

interface CapsuleCardProps {
  capsule: Capsule;
  onPublish?: (id: string) => void;
}

function CapsuleCard({ capsule, onPublish }: CapsuleCardProps) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.2 }}
    >
      <div className="bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-xl hover:border-white/20 transition-all">
        <div className="pb-2 pt-4 px-4">
          <div className="flex items-start justify-between gap-2">
            <div className="flex items-center gap-2 min-w-0">
              <Package className="w-4 h-4 text-gray-400 shrink-0" />
              <p className="text-sm font-semibold truncate text-white">
                {capsule.name}
              </p>
            </div>
            <div className="flex items-center gap-1.5 shrink-0">
              {capsule.is_public ? (
                <Globe className="w-3.5 h-3.5 text-emerald-400" />
              ) : (
                <Lock className="w-3.5 h-3.5 text-gray-400" />
              )}
              <span
                className={cn(
                  'text-xs font-medium px-2 py-0.5 rounded-full',
                  CATEGORY_BADGE[capsule.category],
                )}
              >
                {MUTATION_CATEGORY_LABELS[capsule.category]}
              </span>
            </div>
          </div>
          {capsule.description && (
            <p className="text-xs text-gray-400 mt-1 line-clamp-2 px-0">
              {capsule.description}
            </p>
          )}
        </div>

        <div className="px-4 pb-4 space-y-3">
          {/* Stats */}
          <div className="flex items-center gap-4 text-xs text-gray-400">
            <span className="flex items-center gap-1">
              <TrendingUp className="w-3.5 h-3.5" />
              成功率
              <span className="font-mono font-semibold text-white ml-0.5">
                {(capsule.success_rate * 100).toFixed(1)}%
              </span>
            </span>
            <span className="flex items-center gap-1">
              <Download className="w-3.5 h-3.5" />
              <span className="font-mono font-semibold text-white">
                {capsule.downloads}
              </span>
              次下载
            </span>
            <span>
              应用
              <span className="font-mono font-semibold text-white ml-1">
                {capsule.apply_count}
              </span>
              次
            </span>
          </div>

          {/* Success rate bar */}
          <Progress value={capsule.success_rate * 100} className="h-1" />

          {/* Hub asset */}
          {capsule.hub_asset_id && (
            <Badge variant="secondary" className="text-[10px] font-mono bg-white/10 text-gray-400 border-white/10">
              Hub: {capsule.hub_asset_id}
            </Badge>
          )}

          {/* Publish button (only if not yet public) */}
          {!capsule.is_public && onPublish && (
            <Button
              size="sm"
              variant="outline"
              className="h-7 text-xs gap-1.5 w-full border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
              onClick={() => onPublish(capsule.id)}
            >
              <Share2 className="w-3.5 h-3.5" />
              发布到 Hub
            </Button>
          )}

          <p className="text-[10px] text-gray-500">
            {new Date(capsule.created_at).toLocaleDateString('zh-CN')}
          </p>
        </div>
      </div>
    </motion.div>
  );
}

// ── Skeleton ─────────────────────────────────────────────

function CapsuleListSkeleton() {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {Array.from({ length: 4 }).map((_, i) => (
        <Skeleton key={i} className="h-48 w-full rounded-lg" />
      ))}
    </div>
  );
}

// ── Main Component ────────────────────────────────────────

interface CapsuleListProps {
  agentId: string;
}

const CapsuleList: React.FC<CapsuleListProps> = ({ agentId }) => {
  const { data: capsules = [], isLoading, isError } = useEvolutionCapsules(agentId);

  function handlePublish(id: string) {
    // TODO: call publish API
    console.info('publish capsule', id);
  }

  if (isLoading) return <CapsuleListSkeleton />;

  if (isError) {
    return (
      <div className="bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-xl">
        <div className="py-8 text-center text-gray-400 text-sm">
          加载失败，请稍后重试
        </div>
      </div>
    );
  }

  if (capsules.length === 0) {
    return (
      <div className="bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-xl">
        <div className="py-16 text-center space-y-2">
          <Package className="w-10 h-10 text-gray-400 mx-auto" />
          <p className="text-sm text-gray-400">
            暂无固化胶囊。成功率超过 85% 且应用 10 次后将自动固化。
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {capsules.map((capsule) => (
        <CapsuleCard key={capsule.id} capsule={capsule} onPublish={handlePublish} />
      ))}
    </div>
  );
};

export default CapsuleList;

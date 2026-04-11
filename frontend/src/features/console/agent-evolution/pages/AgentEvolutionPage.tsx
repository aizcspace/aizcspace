/**
 * Agent Evolution 页面入口
 * 路由: /console/agent-evolution/:agentId?
 */

import { Suspense } from 'react';
import { useParams } from 'react-router-dom';
import { Skeleton } from '@/components/ui/skeleton';
import { EvolutionDashboard } from '../components/EvolutionDashboard';

const DEFAULT_AGENT_ID = import.meta.env.VITE_DEFAULT_AGENT_ID || 'default';

function DashboardSkeleton() {
  return (
    <div className="p-6 space-y-4">
      <Skeleton className="h-10 w-64" />
      <div className="grid grid-cols-4 gap-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton key={i} className="h-24 rounded-xl" />
        ))}
      </div>
      <Skeleton className="h-96 rounded-xl" />
    </div>
  );
}

export default function AgentEvolutionPage() {
  const { agentId } = useParams<{ agentId?: string }>();
  const resolvedAgentId = agentId || DEFAULT_AGENT_ID;

  return (
    <div className="h-full overflow-auto">
      <Suspense fallback={<DashboardSkeleton />}>
        <EvolutionDashboard agentId={resolvedAgentId} />
      </Suspense>
    </div>
  );
}

import { useState } from 'react';
import {
  Play,
  RotateCcw,
  X,
  CheckCircle,
  XCircle,
  Clock,
  Loader2,
  ChevronRight,
  ChevronDown,
  Terminal,
  History,
  Rocket,
  Settings,
  MoreHorizontal,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useDevWorkbenchStore } from '../../stores/devWorkbenchStore';
import type { CIPipeline, CIStage, Deployment } from '../../types';

// Mock CI/CD data (will be replaced by TanStack Query hooks later)
const mockPipelines: CIPipeline[] = [
  {
    id: '1',
    name: 'Build & Test',
    status: 'success',
    branch: 'main',
    commit: 'abc123def456',
    commitMessage: 'feat: add authentication system',
    author: 'John Doe',
    startedAt: new Date('2024-03-20T10:00:00'),
    finishedAt: new Date('2024-03-20T10:05:30'),
    duration: 330,
    stages: [
      {
        id: '1',
        name: 'Build',
        status: 'success',
        startedAt: new Date('2024-03-20T10:00:00'),
        finishedAt: new Date('2024-03-20T10:02:00'),
        duration: 120,
        jobs: [
          { id: '1', name: 'Compile', status: 'success', log: 'Compiling...\nSuccess!' },
        ],
      },
      {
        id: '2',
        name: 'Test',
        status: 'success',
        startedAt: new Date('2024-03-20T10:02:00'),
        finishedAt: new Date('2024-03-20T10:05:00'),
        duration: 180,
        jobs: [
          { id: '2', name: 'Unit Tests', status: 'success', log: 'Running tests...\nAll passed!' },
        ],
      },
    ],
  },
];

const mockDeployments: Deployment[] = [
  {
    id: '1',
    name: 'Production',
    environment: 'production',
    status: 'success',
    version: 'v1.2.3',
    pipelineId: '1',
    deployedAt: new Date('2024-03-20T11:00:00'),
    url: 'https://gaas-platform.com',
  },
];

export function CICDPanel() {
  const [expandedStages, setExpandedStages] = useState<Set<string>>(new Set());
  const [selectedJob, setSelectedJob] = useState<string | null>(null);
  const [pipelines] = useState<CIPipeline[]>(mockPipelines);
  const [deployments] = useState<Deployment[]>(mockDeployments);

  const {
    selectedPipelineId,
    selectPipeline,
    runPipeline,
    cancelPipeline,
    retryPipeline,
    deploy,
    rollback,
  } = useDevWorkbenchStore();

  const toggleStage = (stageId: string) => {
    setExpandedStages((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(stageId)) {
        newSet.delete(stageId);
      } else {
        newSet.add(stageId);
      }
      return newSet;
    });
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'success':
        return <CheckCircle className="w-4 h-4 text-green-400" />;
      case 'failed':
        return <XCircle className="w-4 h-4 text-red-400" />;
      case 'running':
        return <Loader2 className="w-4 h-4 text-blue-400 animate-spin" />;
      case 'pending':
        return <Clock className="w-4 h-4 text-yellow-400" />;
      case 'cancelled':
        return <X className="w-4 h-4 text-slate-400" />;
      case 'skipped':
        return <div className="w-4 h-4 rounded-full border-2 border-slate-600" />;
      default:
        return null;
    }
  };

  const getStatusBadge = (status: string) => {
    const styles: Record<string, string> = {
      success: 'bg-green-500/20 text-green-400 border-green-500/30',
      failed: 'bg-red-500/20 text-red-400 border-red-500/30',
      running: 'bg-blue-500/20 text-blue-400 border-blue-500/30',
      pending: 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
      cancelled: 'bg-slate-500/20 text-slate-400 border-slate-500/30',
      skipped: 'bg-slate-500/10 text-slate-500 border-slate-500/20',
    };
    return (
      <Badge variant="outline" className={`text-xs ${styles[status] || styles.pending}`}>
        {status}
      </Badge>
    );
  };

  const formatDuration = (seconds?: number) => {
    if (!seconds) return '--:--';
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  const PipelineCard = ({ pipeline }: { pipeline: CIPipeline }) => (
    <div
      className={`p-4 rounded-lg border cursor-pointer transition-colors ${
        selectedPipelineId === pipeline.id
          ? 'bg-blue-500/10 border-blue-500/30'
          : 'bg-slate-800/50 border-slate-700 hover:border-slate-600'
      }`}
      onClick={() => selectPipeline(pipeline.id)}
    >
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          {getStatusIcon(pipeline.status)}
          <div>
            <h4 className="font-medium text-slate-200">{pipeline.name}</h4>
            <div className="flex items-center gap-2 text-xs text-slate-500 mt-1">
              <span className="font-mono">{pipeline.commit.slice(0, 7)}</span>
              <span>•</span>
              <span>{pipeline.branch}</span>
              <span>•</span>
              <span>{pipeline.author}</span>
            </div>
          </div>
        </div>
        <div className="flex items-center gap-2">
          {getStatusBadge(pipeline.status)}
          {pipeline.status === 'running' ? (
            <Button
              variant="ghost"
              size="sm"
              className="h-7 w-7 p-0"
              onClick={(e) => {
                e.stopPropagation();
                cancelPipeline(pipeline.id);
              }}
            >
              <X className="w-4 h-4" />
            </Button>
          ) : pipeline.status === 'failed' ? (
            <Button
              variant="ghost"
              size="sm"
              className="h-7 w-7 p-0"
              onClick={(e) => {
                e.stopPropagation();
                retryPipeline(pipeline.id);
              }}
            >
              <RotateCcw className="w-4 h-4" />
            </Button>
          ) : (
            <Button
              variant="ghost"
              size="sm"
              className="h-7 w-7 p-0"
              onClick={(e) => {
                e.stopPropagation();
                runPipeline(pipeline.id);
              }}
            >
              <Play className="w-4 h-4" />
            </Button>
          )}
        </div>
      </div>
      <div className="flex items-center gap-4 mt-3 text-xs text-slate-500">
        <span>{new Date(pipeline.startedAt).toLocaleString()}</span>
        <span>•</span>
        <span>{formatDuration(pipeline.duration)}</span>
      </div>
    </div>
  );

  const StageCard = ({ stage }: { stage: CIStage }) => (
    <div className="border border-slate-700 rounded-lg overflow-hidden">
      <button
        className="w-full flex items-center gap-2 p-3 bg-slate-800/50 hover:bg-slate-800"
        onClick={() => toggleStage(stage.id)}
      >
        {expandedStages.has(stage.id) ? (
          <ChevronDown className="w-4 h-4" />
        ) : (
          <ChevronRight className="w-4 h-4" />
        )}
        {getStatusIcon(stage.status)}
        <span className="flex-1 text-left font-medium text-slate-200">{stage.name}</span>
        {getStatusBadge(stage.status)}
        <span className="text-xs text-slate-500">{formatDuration(stage.duration)}</span>
      </button>
      {expandedStages.has(stage.id) && (
        <div className="p-3 space-y-2">
          {stage.jobs.map((job) => (
            <div
              key={job.id}
              className={`flex items-center gap-2 p-2 rounded cursor-pointer ${
                selectedJob === job.id ? 'bg-blue-500/20' : 'hover:bg-slate-800/50'
              }`}
              onClick={() => setSelectedJob(job.id)}
            >
              {getStatusIcon(job.status)}
              <span className="flex-1 text-sm text-slate-300">{job.name}</span>
              <span className="text-xs text-slate-500">{formatDuration(job.duration)}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );

  const DeploymentCard = ({ deployment }: { deployment: Deployment }) => (
    <div className="p-4 rounded-lg bg-slate-800/50 border border-slate-700">
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <Rocket className="w-4 h-4 text-purple-400" />
          <div>
            <h4 className="font-medium text-slate-200">{deployment.name}</h4>
            <div className="flex items-center gap-2 text-xs text-slate-500 mt-1">
              <Badge variant="outline" className="text-xs">
                {deployment.environment}
              </Badge>
              <span className="font-mono">{deployment.version}</span>
            </div>
          </div>
        </div>
        <div className="flex items-center gap-2">
          {getStatusBadge(deployment.status)}
          {deployment.status === 'success' && (
            <Button
              variant="ghost"
              size="sm"
              className="h-7 text-xs"
              onClick={() => rollback(deployment.id)}
            >
              Rollback
            </Button>
          )}
        </div>
      </div>
      <div className="flex items-center gap-4 mt-3 text-xs text-slate-500">
        <span>{new Date(deployment.deployedAt).toLocaleString()}</span>
        {deployment.url && (
          <>
            <span>•</span>
            <a
              href={deployment.url}
              target="_blank"
              rel="noopener noreferrer"
              className="text-blue-400 hover:underline"
            >
              {deployment.url}
            </a>
          </>
        )}
      </div>
    </div>
  );

  const selectedPipeline = pipelines.find((p) => p.id === selectedPipelineId);

  return (
    <div className="h-full flex flex-col bg-slate-900 border-l border-slate-800">
      <Tabs defaultValue="pipelines" className="flex-1 flex flex-col">
        <TabsList className="w-full justify-start rounded-none border-b border-slate-800 bg-slate-900/50 p-0 h-10">
          <TabsTrigger value="pipelines" className="rounded-none data-[state=active]:bg-slate-800">
            Pipelines
          </TabsTrigger>
          <TabsTrigger value="deployments" className="rounded-none data-[state=active]:bg-slate-800">
            Deployments
          </TabsTrigger>
        </TabsList>

        <TabsContent value="pipelines" className="flex-1 flex m-0 p-0">
          <div className="w-80 border-r border-slate-800">
            <ScrollArea className="h-full">
              <div className="p-3 space-y-3">
                {pipelines.map((pipeline) => (
                  <PipelineCard key={pipeline.id} pipeline={pipeline} />
                ))}
              </div>
            </ScrollArea>
          </div>

          <div className="flex-1 flex flex-col">
            {selectedPipeline ? (
              <>
                <div className="p-4 border-b border-slate-800">
                  <div className="flex items-center justify-between">
                    <div>
                      <h3 className="font-semibold text-slate-200">{selectedPipeline.name}</h3>
                      <p className="text-sm text-slate-500">{selectedPipeline.commitMessage}</p>
                    </div>
                    <div className="flex items-center gap-2">
                      {selectedPipeline.status === 'running' ? (
                        <Button variant="destructive" size="sm" onClick={() => cancelPipeline(selectedPipeline.id)}>
                          <X className="w-4 h-4 mr-2" />
                          Cancel
                        </Button>
                      ) : (
                        <Button size="sm" onClick={() => runPipeline(selectedPipeline.id)}>
                          <Play className="w-4 h-4 mr-2" />
                          Run
                        </Button>
                      )}
                    </div>
                  </div>
                </div>
                <ScrollArea className="flex-1 p-4">
                  <div className="space-y-3">
                    {selectedPipeline.stages.map((stage) => (
                      <StageCard key={stage.id} stage={stage} />
                    ))}
                  </div>
                </ScrollArea>
              </>
            ) : (
              <div className="flex-1 flex items-center justify-center text-slate-500">
                <div className="text-center">
                  <History className="w-12 h-12 mx-auto mb-4 opacity-50" />
                  <p>Select a pipeline to view details</p>
                </div>
              </div>
            )}
          </div>
        </TabsContent>

        <TabsContent value="deployments" className="flex-1 m-0 p-0">
          <ScrollArea className="h-full">
            <div className="p-4 space-y-4">
              {deployments.map((deployment) => (
                <DeploymentCard key={deployment.id} deployment={deployment} />
              ))}
            </div>
          </ScrollArea>
        </TabsContent>
      </Tabs>
    </div>
  );
}

export default CICDPanel;

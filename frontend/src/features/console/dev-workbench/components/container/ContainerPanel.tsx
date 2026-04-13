import { useState } from 'react';
import {
  Box,
  Play,
  Square,
  RotateCcw,
  Trash2,
  Terminal,
  Activity,
  Server,
  Layers,
  ChevronRight,
  ChevronDown,
  MoreHorizontal,
  Plus,
  RefreshCw,
  Copy,
  Settings,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useDevWorkbenchStore } from '../../stores/devWorkbenchStore';
import type { Container, KubernetesCluster, K8sPod } from '../../types';

// Mock container data (will be replaced by TanStack Query hooks later)
const mockContainers: Container[] = [
  {
    id: '1',
    name: 'gaas-frontend',
    image: 'gaas/frontend:latest',
    status: 'running',
    ports: [{ hostPort: 3000, containerPort: 3000, protocol: 'tcp' }],
    volumes: [{ source: './src', target: '/app/src', type: 'bind' }],
    environment: { NODE_ENV: 'development' },
    cpu: 12.5,
    memory: 256 * 1024 * 1024,
    createdAt: new Date('2024-03-20'),
    startedAt: new Date('2024-03-20'),
  },
];

const mockClusters: KubernetesCluster[] = [
  {
    id: '1',
    name: 'gaas-cluster',
    status: 'active',
    version: '1.28',
    nodes: [
      {
        name: 'node-1',
        status: 'Ready',
        cpu: { used: 4, total: 8 },
        memory: { used: 16, total: 32 },
        pods: 12,
      },
    ],
    namespaces: [
      {
        name: 'default',
        status: 'Active',
        pods: [
          {
            name: 'gaas-frontend-abc123',
            namespace: 'default',
            status: 'Running',
            restarts: 0,
            age: '2d',
            containers: [
              { name: 'frontend', image: 'gaas/frontend:latest', ready: true, restartCount: 0, state: 'Running' },
            ],
          },
        ],
      },
    ],
  },
];

export function ContainerPanel() {
  const [expandedClusters, setExpandedClusters] = useState<Set<string>>(new Set());
  const [expandedNamespaces, setExpandedNamespaces] = useState<Set<string>>(new Set());
  const [containers] = useState<Container[]>(mockContainers);
  const [clusters] = useState<KubernetesCluster[]>(mockClusters);

  const {
    selectedContainerId,
    selectedClusterId,
    selectContainer,
    startContainer,
    stopContainer,
    restartContainer,
    removeContainer,
    viewContainerLogs,
    selectCluster,
    viewPodLogs,
  } = useDevWorkbenchStore();

  const toggleCluster = (clusterId: string) => {
    setExpandedClusters((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(clusterId)) {
        newSet.delete(clusterId);
      } else {
        newSet.add(clusterId);
      }
      return newSet;
    });
  };

  const toggleNamespace = (namespace: string) => {
    setExpandedNamespaces((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(namespace)) {
        newSet.delete(namespace);
      } else {
        newSet.add(namespace);
      }
      return newSet;
    });
  };

  const getStatusBadge = (status: string) => {
    const styles: Record<string, string> = {
      running: 'bg-green-500/20 text-green-400 border-green-500/30',
      stopped: 'bg-slate-500/20 text-slate-400 border-slate-500/30',
      paused: 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
      restarting: 'bg-blue-500/20 text-blue-400 border-blue-500/30',
      removing: 'bg-red-500/20 text-red-400 border-red-500/30',
      Ready: 'bg-green-500/20 text-green-400 border-green-500/30',
      NotReady: 'bg-red-500/20 text-red-400 border-red-500/30',
      Unknown: 'bg-slate-500/20 text-slate-400 border-slate-500/30',
    };
    return (
      <Badge variant="outline" className={`text-xs ${styles[status] || styles.stopped}`}>
        {status}
      </Badge>
    );
  };

  const ContainerCard = ({ container }: { container: Container }) => (
    <div
      className={`p-3 rounded-lg border cursor-pointer transition-colors ${
        selectedContainerId === container.id
          ? 'bg-blue-500/10 border-blue-500/30'
          : 'bg-slate-800/50 border-slate-700 hover:border-slate-600'
      }`}
      onClick={() => selectContainer(container.id)}
    >
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <Box className="w-5 h-5 text-blue-400" />
          <div>
            <h4 className="font-medium text-slate-200 text-sm">{container.name}</h4>
            <p className="text-xs text-slate-500 mt-0.5 truncate max-w-[200px]">{container.image}</p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          {getStatusBadge(container.status)}
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="sm" className="h-7 w-7 p-0">
                <MoreHorizontal className="w-4 h-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {container.status === 'running' ? (
                <>
                  <DropdownMenuItem onClick={() => stopContainer(container.id)}>
                    <Square className="w-4 h-4 mr-2" />
                    Stop
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => restartContainer(container.id)}>
                    <RotateCcw className="w-4 h-4 mr-2" />
                    Restart
                  </DropdownMenuItem>
                </>
              ) : (
                <DropdownMenuItem onClick={() => startContainer(container.id)}>
                  <Play className="w-4 h-4 mr-2" />
                  Start
                </DropdownMenuItem>
              )}
              <DropdownMenuItem onClick={() => viewContainerLogs(container.id)}>
                <Terminal className="w-4 h-4 mr-2" />
                Logs
              </DropdownMenuItem>
              <DropdownMenuItem
                className="text-red-400"
                onClick={() => removeContainer(container.id)}
              >
                <Trash2 className="w-4 h-4 mr-2" />
                Remove
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
      <div className="flex items-center gap-4 mt-2 text-xs text-slate-500">
        <span className="flex items-center gap-1">
          <Activity className="w-3 h-3" />
          CPU: {container.cpu}%
        </span>
        <span className="flex items-center gap-1">
          <Server className="w-3 h-3" />
          Memory: {Math.round(container.memory / 1024 / 1024)}MB
        </span>
      </div>
      {container.ports.length > 0 && (
        <div className="flex flex-wrap gap-1 mt-2">
          {container.ports.map((port, idx) => (
            <Badge key={idx} variant="outline" className="text-xs">
              {port.hostPort}:{port.containerPort}/{port.protocol}
            </Badge>
          ))}
        </div>
      )}
    </div>
  );

  const ClusterCard = ({ cluster }: { cluster: KubernetesCluster }) => (
    <div className="border border-slate-700 rounded-lg overflow-hidden">
      <button
        className="w-full flex items-center gap-2 p-3 bg-slate-800/50 hover:bg-slate-800"
        onClick={() => toggleCluster(cluster.id)}
      >
        {expandedClusters.has(cluster.id) ? (
          <ChevronDown className="w-4 h-4" />
        ) : (
          <ChevronRight className="w-4 h-4" />
        )}
        <Layers className="w-5 h-5 text-purple-400" />
        <span className="flex-1 text-left font-medium text-slate-200">{cluster.name}</span>
        {getStatusBadge(cluster.status === 'active' ? 'running' : 'stopped')}
        <span className="text-xs text-slate-500">v{cluster.version}</span>
      </button>
      {expandedClusters.has(cluster.id) && (
        <div className="p-3 space-y-3">
          {/* Nodes */}
          <div className="space-y-2">
            <h5 className="text-xs font-medium text-slate-500 uppercase">Nodes</h5>
            {cluster.nodes.map((node) => (
              <div key={node.name} className="p-2 rounded bg-slate-800/50">
                <div className="flex items-center justify-between">
                  <span className="text-sm text-slate-300">{node.name}</span>
                  {getStatusBadge(node.status)}
                </div>
                <div className="grid grid-cols-2 gap-2 mt-2 text-xs text-slate-500">
                  <span>CPU: {Math.round((node.cpu.used / node.cpu.total) * 100)}%</span>
                  <span>Memory: {Math.round((node.memory.used / node.memory.total) * 100)}%</span>
                </div>
              </div>
            ))}
          </div>

          {/* Namespaces & Pods */}
          <div className="space-y-2">
            <h5 className="text-xs font-medium text-slate-500 uppercase">Namespaces</h5>
            {cluster.namespaces.map((ns) => (
              <div key={ns.name} className="border border-slate-700 rounded overflow-hidden">
                <button
                  className="w-full flex items-center gap-2 p-2 bg-slate-800/30 hover:bg-slate-800/50"
                  onClick={() => toggleNamespace(`${cluster.id}-${ns.name}`)}
                >
                  {expandedNamespaces.has(`${cluster.id}-${ns.name}`) ? (
                    <ChevronDown className="w-3 h-3" />
                  ) : (
                    <ChevronRight className="w-3 h-3" />
                  )}
                  <span className="text-sm text-slate-300">{ns.name}</span>
                  <Badge variant="outline" className="text-xs ml-auto">
                    {ns.pods.length} pods
                  </Badge>
                </button>
                {expandedNamespaces.has(`${cluster.id}-${ns.name}`) && (
                  <div className="p-2 space-y-1">
                    {ns.pods.map((pod) => (
                      <PodRow
                        key={pod.name}
                        pod={pod}
                        clusterId={cluster.id}
                        namespace={ns.name}
                      />
                    ))}
                  </div>
                )}
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );

  const PodRow = ({ pod, clusterId, namespace }: { pod: K8sPod; clusterId: string; namespace: string }) => (
    <div className="flex items-center gap-2 p-2 rounded hover:bg-slate-800/50">
      <Box className="w-4 h-4 text-slate-400" />
      <span className="flex-1 text-xs text-slate-300 truncate">{pod.name}</span>
      {getStatusBadge(pod.status === 'Running' ? 'running' : 'stopped')}
      <Button
        variant="ghost"
        size="sm"
        className="h-6 w-6 p-0"
        onClick={() => viewPodLogs(clusterId, namespace, pod.name)}
      >
        <Terminal className="w-3 h-3" />
      </Button>
    </div>
  );

  return (
    <div className="h-full flex flex-col bg-slate-900 border-l border-slate-800">
      <Tabs defaultValue="docker" className="flex-1 flex flex-col">
        <TabsList className="w-full justify-start rounded-none border-b border-slate-800 bg-slate-900/50 p-0 h-10">
          <TabsTrigger value="docker" className="rounded-none data-[state=active]:bg-slate-800">
            Docker
          </TabsTrigger>
          <TabsTrigger value="kubernetes" className="rounded-none data-[state=active]:bg-slate-800">
            Kubernetes
          </TabsTrigger>
        </TabsList>

        <TabsContent value="docker" className="flex-1 m-0 p-0">
          <div className="flex items-center justify-between p-3 border-b border-slate-800">
            <h3 className="font-medium text-slate-200">Containers</h3>
            <div className="flex items-center gap-2">
              <Button variant="ghost" size="sm" className="h-8 w-8 p-0">
                <RefreshCw className="w-4 h-4" />
              </Button>
              <Button variant="ghost" size="sm" className="h-8 w-8 p-0">
                <Plus className="w-4 h-4" />
              </Button>
            </div>
          </div>
          <ScrollArea className="flex-1 h-[calc(100%-60px)]">
            <div className="p-3 space-y-3">
              {containers.map((container) => (
                <ContainerCard key={container.id} container={container} />
              ))}
            </div>
          </ScrollArea>
        </TabsContent>

        <TabsContent value="kubernetes" className="flex-1 m-0 p-0">
          <div className="flex items-center justify-between p-3 border-b border-slate-800">
            <h3 className="font-medium text-slate-200">Clusters</h3>
            <div className="flex items-center gap-2">
              <Button variant="ghost" size="sm" className="h-8 w-8 p-0">
                <RefreshCw className="w-4 h-4" />
              </Button>
              <Button variant="ghost" size="sm" className="h-8 w-8 p-0">
                <Plus className="w-4 h-4" />
              </Button>
            </div>
          </div>
          <ScrollArea className="flex-1 h-[calc(100%-60px)]">
            <div className="p-3 space-y-3">
              {clusters.map((cluster) => (
                <ClusterCard key={cluster.id} cluster={cluster} />
              ))}
            </div>
          </ScrollArea>
        </TabsContent>
      </Tabs>
    </div>
  );
}

export default ContainerPanel;

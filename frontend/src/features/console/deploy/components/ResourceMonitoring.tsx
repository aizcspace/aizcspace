import React, { useState, useEffect } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { 
  Cpu, 
  HardDrive, 
  Network, 
  AlertTriangle,
  CheckCircle,
  Clock,
  RefreshCw
} from 'lucide-react';
import { useLanguage } from '@/hooks/useLanguage';

// 监控数据接口
interface ResourceMetrics {
  clusterId: string;
  timestamp: Date;
  cpu: {
    usage: number;
    requests: number;
    limits: number;
    available: number;
  };
  memory: {
    usage: number;
    requests: number;
    limits: number;
    available: number;
  };
  storage: {
    usage: number;
    capacity: number;
    available: number;
  };
  network: {
    ingress: number;
    egress: number;
    connections: number;
  };
}

interface Alert {
  id: string;
  name: string;
  severity: 'info' | 'warning' | 'critical';
  status: 'firing' | 'resolved';
  message: string;
  createdAt: Date;
  resolvedAt?: Date;
}

interface ClusterNode {
  id: string;
  name: string;
  role: 'master' | 'worker';
  status: 'ready' | 'not_ready' | 'unknown';
  resources: {
    cpu: string;
    memory: string;
    storage: string;
  };
  metrics: {
    cpuUsage: number;
    memoryUsage: number;
    storageUsage: number;
  };
  labels: Record<string, string>;
}

const ResourceMonitoring: React.FC = () => {
  const { isZh } = useLanguage();
  const [selectedCluster, setSelectedCluster] = useState<string>('all');
  const [metrics, setMetrics] = useState<ResourceMetrics | null>(null);
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const [nodes, setNodes] = useState<ClusterNode[]>([]);
  const [timeRange, setTimeRange] = useState<string>('1h');

  // 模拟数据
  useEffect(() => {
    setMetrics({
      clusterId: '1',
      timestamp: new Date(),
      cpu: {
        usage: 65,
        requests: 80,
        limits: 100,
        available: 20
      },
      memory: {
        usage: 78,
        requests: 85,
        limits: 100,
        available: 15
      },
      storage: {
        usage: 45,
        capacity: 100,
        available: 55
      },
      network: {
        ingress: 1250,
        egress: 980,
        connections: 156
      }
    });

    setAlerts([
      {
        id: '1',
        name: 'High CPU Usage',
        severity: 'warning',
        status: 'firing',
        message: 'CPU usage is above 80% on worker-1',
        createdAt: new Date('2024-01-22T10:30:00')
      },
      {
        id: '2',
        name: 'Memory Pressure',
        severity: 'critical',
        status: 'firing',
        message: 'Memory usage is above 90% on master-1',
        createdAt: new Date('2024-01-22T11:15:00')
      },
      {
        id: '3',
        name: 'Disk Space Low',
        severity: 'info',
        status: 'resolved',
        message: 'Disk space was low on worker-2',
        createdAt: new Date('2024-01-22T09:00:00'),
        resolvedAt: new Date('2024-01-22T09:30:00')
      }
    ]);

    setNodes([
      {
        id: '1',
        name: 'master-1',
        role: 'master',
        status: 'ready',
        resources: { cpu: '4', memory: '8Gi', storage: '100Gi' },
        metrics: { cpuUsage: 45, memoryUsage: 60, storageUsage: 30 },
        labels: { 'node-role.kubernetes.io/master': 'true' }
      },
      {
        id: '2',
        name: 'worker-1',
        role: 'worker',
        status: 'ready',
        resources: { cpu: '8', memory: '16Gi', storage: '200Gi' },
        metrics: { cpuUsage: 85, memoryUsage: 75, storageUsage: 50 },
        labels: { 'node-role.kubernetes.io/worker': 'true' }
      },
      {
        id: '3',
        name: 'worker-2',
        role: 'worker',
        status: 'not_ready',
        resources: { cpu: '8', memory: '16Gi', storage: '200Gi' },
        metrics: { cpuUsage: 0, memoryUsage: 0, storageUsage: 0 },
        labels: { 'node-role.kubernetes.io/worker': 'true' }
      }
    ]);
  }, []);

  const TEXT = {
    title: { zh: '资源监控', en: 'Resource Monitoring' },
    subtitle: { zh: '实时监控集群和应用资源使用情况', en: 'Real-time monitoring of cluster and application resource usage' },
    selectCluster: { zh: '选择集群', en: 'Select Cluster' },
    allClusters: { zh: '所有集群', en: 'All Clusters' },
    timeRange: { zh: '时间范围', en: 'Time Range' },
    lastHour: { zh: '最近1小时', en: 'Last 1 Hour' },
    last6Hours: { zh: '最近6小时', en: 'Last 6 Hours' },
    last24Hours: { zh: '最近24小时', en: 'Last 24 Hours' },
    last7Days: { zh: '最近7天', en: 'Last 7 Days' },
    refresh: { zh: '刷新', en: 'Refresh' },
    cpuUsage: { zh: 'CPU使用率', en: 'CPU Usage' },
    memoryUsage: { zh: '内存使用率', en: 'Memory Usage' },
    storageUsage: { zh: '存储使用率', en: 'Storage Usage' },
    networkTraffic: { zh: '网络流量', en: 'Network Traffic' },
    clusterNodes: { zh: '集群节点', en: 'Cluster Nodes' },
    nodeStatus: { zh: '节点状态', en: 'Node Status' },
    systemAlerts: { zh: '系统告警', en: 'System Alerts' },
    noAlerts: { zh: '暂无告警', en: 'No Alerts' },
    ready: { zh: '就绪', en: 'Ready' },
    notReady: { zh: '未就绪', en: 'Not Ready' },
    unknown: { zh: '未知', en: 'Unknown' },
    master: { zh: '主节点', en: 'Master' },
    worker: { zh: '工作节点', en: 'Worker' },
    info: { zh: '信息', en: 'Info' },
    warning: { zh: '警告', en: 'Warning' },
    critical: { zh: '严重', en: 'Critical' },
    firing: { zh: '触发中', en: 'Firing' },
    resolved: { zh: '已解决', en: 'Resolved' },
    usage: { zh: '使用率', en: 'Usage' },
    requests: { zh: '请求', en: 'Requests' },
    limits: { zh: '限制', en: 'Limits' },
    available: { zh: '可用', en: 'Available' },
    capacity: { zh: '容量', en: 'Capacity' },
    ingress: { zh: '入站', en: 'Ingress' },
    egress: { zh: '出站', en: 'Egress' },
    connections: { zh: '连接数', en: 'Connections' },
    mbps: { zh: 'Mbps', en: 'Mbps' },
    gb: { zh: 'GB', en: 'GB' },
    percent: { zh: '%', en: '%' }
  };

  const getSeverityVariant = (severity: string) => {
    switch (severity) {
      case 'critical': return 'destructive';
      case 'warning': return 'default';
      case 'info': return 'secondary';
      default: return 'secondary';
    }
  };

  const getStatusVariant = (status: string) => {
    switch (status) {
      case 'ready': return 'default';
      case 'not_ready': return 'destructive';
      case 'unknown': return 'secondary';
      default: return 'secondary';
    }
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'ready': return <CheckCircle className="h-4 w-4 text-green-600" />;
      case 'not_ready': return <AlertTriangle className="h-4 w-4 text-red-600" />;
      case 'unknown': return <Clock className="h-4 w-4 text-gray-600" />;
      default: return <AlertTriangle className="h-4 w-4 text-gray-600" />;
    }
  };

  const getUsageColor = (usage: number) => {
    if (usage >= 90) return 'text-red-600';
    if (usage >= 70) return 'text-orange-600';
    if (usage >= 50) return 'text-yellow-600';
    return 'text-green-600';
  };

  const getUsageBarColor = (usage: number) => {
    if (usage >= 90) return 'bg-red-500';
    if (usage >= 70) return 'bg-orange-500';
    if (usage >= 50) return 'bg-yellow-500';
    return 'bg-green-500';
  };

  return (
    <div className="space-y-3">
      {/* 控制面板 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <CardTitle className="text-base font-semibold">{TEXT.title[isZh ? 'zh' : 'en']}</CardTitle>
              <CardDescription className="text-xs text-gray-600">{TEXT.subtitle[isZh ? 'zh' : 'en']}</CardDescription>
            </div>
            <div className="flex items-center space-x-4">
              <Select value={selectedCluster} onValueChange={setSelectedCluster}>
                <SelectTrigger className="w-40">
                  <SelectValue placeholder={TEXT.selectCluster[isZh ? 'zh' : 'en']} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{TEXT.allClusters[isZh ? 'zh' : 'en']}</SelectItem>
                  <SelectItem value="1">production-cluster</SelectItem>
                  <SelectItem value="2">staging-cluster</SelectItem>
                </SelectContent>
              </Select>
              
              <Select value={timeRange} onValueChange={setTimeRange}>
                <SelectTrigger className="w-40">
                  <SelectValue placeholder={TEXT.timeRange[isZh ? 'zh' : 'en']} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="1h">{TEXT.lastHour[isZh ? 'zh' : 'en']}</SelectItem>
                  <SelectItem value="6h">{TEXT.last6Hours[isZh ? 'zh' : 'en']}</SelectItem>
                  <SelectItem value="24h">{TEXT.last24Hours[isZh ? 'zh' : 'en']}</SelectItem>
                  <SelectItem value="7d">{TEXT.last7Days[isZh ? 'zh' : 'en']}</SelectItem>
                </SelectContent>
              </Select>
              
              <Button variant="outline" size="sm">
                <RefreshCw className="h-4 w-4 mr-2" />
                {TEXT.refresh[isZh ? 'zh' : 'en']}
              </Button>
            </div>
          </div>
        </CardHeader>
      </Card>

      {/* 实时监控仪表板 */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* CPU使用率 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Cpu className="h-5 w-5" />
              {TEXT.cpuUsage[isZh ? 'zh' : 'en']}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <div className="text-3xl font-bold text-center">
                <span className={getUsageColor(metrics?.cpu.usage || 0)}>
                  {metrics?.cpu.usage || 0}%
                </span>
              </div>
              <div className="w-full bg-gray-200 rounded-full h-3">
                <div 
                  className={`h-3 rounded-full ${getUsageBarColor(metrics?.cpu.usage || 0)}`}
                  style={{ width: `${metrics?.cpu.usage || 0}%` }}
                />
              </div>
              <div className="grid grid-cols-3 gap-4 text-sm">
                <div className="text-center">
                  <div className="text-gray-600">{TEXT.usage[isZh ? 'zh' : 'en']}</div>
                  <div className="font-semibold">{metrics?.cpu.usage || 0}%</div>
                </div>
                <div className="text-center">
                  <div className="text-gray-600">{TEXT.requests[isZh ? 'zh' : 'en']}</div>
                  <div className="font-semibold">{metrics?.cpu.requests || 0}%</div>
                </div>
                <div className="text-center">
                  <div className="text-gray-600">{TEXT.available[isZh ? 'zh' : 'en']}</div>
                  <div className="font-semibold">{metrics?.cpu.available || 0}%</div>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 内存使用率 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <HardDrive className="h-5 w-5" />
              {TEXT.memoryUsage[isZh ? 'zh' : 'en']}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <div className="text-3xl font-bold text-center">
                <span className={getUsageColor(metrics?.memory.usage || 0)}>
                  {metrics?.memory.usage || 0}%
                </span>
              </div>
              <div className="w-full bg-gray-200 rounded-full h-3">
                <div 
                  className={`h-3 rounded-full ${getUsageBarColor(metrics?.memory.usage || 0)}`}
                  style={{ width: `${metrics?.memory.usage || 0}%` }}
                />
              </div>
              <div className="grid grid-cols-3 gap-4 text-sm">
                <div className="text-center">
                  <div className="text-gray-600">{TEXT.usage[isZh ? 'zh' : 'en']}</div>
                  <div className="font-semibold">{metrics?.memory.usage || 0}%</div>
                </div>
                <div className="text-center">
                  <div className="text-gray-600">{TEXT.requests[isZh ? 'zh' : 'en']}</div>
                  <div className="font-semibold">{metrics?.memory.requests || 0}%</div>
                </div>
                <div className="text-center">
                  <div className="text-gray-600">{TEXT.available[isZh ? 'zh' : 'en']}</div>
                  <div className="font-semibold">{metrics?.memory.available || 0}%</div>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 存储使用率 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <HardDrive className="h-5 w-5" />
              {TEXT.storageUsage[isZh ? 'zh' : 'en']}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <div className="text-3xl font-bold text-center">
                <span className={getUsageColor(metrics?.storage.usage || 0)}>
                  {metrics?.storage.usage || 0}%
                </span>
              </div>
              <div className="w-full bg-gray-200 rounded-full h-3">
                <div 
                  className={`h-3 rounded-full ${getUsageBarColor(metrics?.storage.usage || 0)}`}
                  style={{ width: `${metrics?.storage.usage || 0}%` }}
                />
              </div>
              <div className="grid grid-cols-2 gap-4 text-sm">
                <div className="text-center">
                  <div className="text-gray-600">{TEXT.usage[isZh ? 'zh' : 'en']}</div>
                  <div className="font-semibold">{metrics?.storage.usage || 0}%</div>
                </div>
                <div className="text-center">
                  <div className="text-gray-600">{TEXT.available[isZh ? 'zh' : 'en']}</div>
                  <div className="font-semibold">{metrics?.storage.available || 0}%</div>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 网络流量 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Network className="h-5 w-5" />
              {TEXT.networkTraffic[isZh ? 'zh' : 'en']}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div className="text-center">
                  <div className="text-2xl font-bold text-blue-600">
                    {metrics?.network.ingress || 0}
                  </div>
                  <div className="text-sm text-gray-600">{TEXT.ingress[isZh ? 'zh' : 'en']} (Mbps)</div>
                </div>
                <div className="text-center">
                  <div className="text-2xl font-bold text-green-600">
                    {metrics?.network.egress || 0}
                  </div>
                  <div className="text-sm text-gray-600">{TEXT.egress[isZh ? 'zh' : 'en']} (Mbps)</div>
                </div>
              </div>
              <div className="text-center">
                <div className="text-lg font-semibold">
                  {metrics?.network.connections || 0}
                </div>
                <div className="text-sm text-gray-600">{TEXT.connections[isZh ? 'zh' : 'en']}</div>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 集群节点状态 */}
      <Card>
        <CardHeader>
          <CardTitle>{TEXT.clusterNodes[isZh ? 'zh' : 'en']}</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="max-h-[500px] overflow-y-auto hide-scrollbar space-y-4">
            {nodes.map(node => (
              <div key={node.id} className="flex items-center justify-between p-4 border rounded-lg">
                <div className="flex items-center space-x-4">
                  <div className="flex items-center gap-2">
                    {getStatusIcon(node.status)}
                    <span className="font-semibold">{node.name}</span>
                  </div>
                  <Badge variant={getStatusVariant(node.status)}>
                    {node.status === 'ready' ? TEXT.ready[isZh ? 'zh' : 'en'] : 
                     node.status === 'not_ready' ? TEXT.notReady[isZh ? 'zh' : 'en'] : 
                     TEXT.unknown[isZh ? 'zh' : 'en']}
                  </Badge>
                  <Badge variant="outline">
                    {node.role === 'master' ? TEXT.master[isZh ? 'zh' : 'en'] : TEXT.worker[isZh ? 'zh' : 'en']}
                  </Badge>
                </div>
                
                <div className="flex items-center space-x-6">
                  <div className="text-center">
                    <div className="text-sm text-gray-600">CPU</div>
                    <div className={`font-semibold ${getUsageColor(node.metrics.cpuUsage)}`}>
                      {node.metrics.cpuUsage}%
                    </div>
                  </div>
                  <div className="text-center">
                    <div className="text-sm text-gray-600">Memory</div>
                    <div className={`font-semibold ${getUsageColor(node.metrics.memoryUsage)}`}>
                      {node.metrics.memoryUsage}%
                    </div>
                  </div>
                  <div className="text-center">
                    <div className="text-sm text-gray-600">Storage</div>
                    <div className={`font-semibold ${getUsageColor(node.metrics.storageUsage)}`}>
                      {node.metrics.storageUsage}%
                    </div>
                  </div>
                  <div className="text-sm text-gray-500">
                    {node.resources.cpu} CPU, {node.resources.memory} RAM
                  </div>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      {/* 系统告警 */}
      <Card>
        <CardHeader>
          <CardTitle>{TEXT.systemAlerts[isZh ? 'zh' : 'en']}</CardTitle>
        </CardHeader>
        <CardContent>
          {alerts.length === 0 ? (
            <div className="text-center py-8 text-gray-500">
              <AlertTriangle className="h-12 w-12 mx-auto mb-4 text-gray-400" />
              <p>{TEXT.noAlerts[isZh ? 'zh' : 'en']}</p>
            </div>
          ) : (
            <div className="max-h-[500px] overflow-y-auto hide-scrollbar space-y-4">
              {alerts.map(alert => (
                <div key={alert.id} className="flex items-start space-x-4 p-4 border rounded-lg">
                  <div className="flex-shrink-0">
                    <AlertTriangle className={`h-5 w-5 ${
                      alert.severity === 'critical' ? 'text-red-600' :
                      alert.severity === 'warning' ? 'text-orange-600' :
                      'text-blue-600'
                    }`} />
                  </div>
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center justify-between">
                      <h4 className="text-sm font-semibold">{alert.name}</h4>
                      <div className="flex items-center space-x-2">
                        <Badge variant={getSeverityVariant(alert.severity)}>
                          {alert.severity === 'critical' ? TEXT.critical[isZh ? 'zh' : 'en'] :
                           alert.severity === 'warning' ? TEXT.warning[isZh ? 'zh' : 'en'] :
                           TEXT.info[isZh ? 'zh' : 'en']}
                        </Badge>
                        <Badge variant={alert.status === 'firing' ? 'destructive' : 'secondary'}>
                          {alert.status === 'firing' ? TEXT.firing[isZh ? 'zh' : 'en'] : TEXT.resolved[isZh ? 'zh' : 'en']}
                        </Badge>
                      </div>
                    </div>
                    <p className="text-sm text-gray-600 mt-1">{alert.message}</p>
                    <div className="text-xs text-gray-500 mt-2">
                      {isZh ? '创建时间' : 'Created'}: {alert.createdAt.toLocaleString()}
                      {alert.resolvedAt && (
                        <span className="ml-4">
                          {isZh ? '解决时间' : 'Resolved'}: {alert.resolvedAt.toLocaleString()}
                        </span>
                      )}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
};

export default ResourceMonitoring;

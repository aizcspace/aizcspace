import { useEffect, useState } from 'react';
import { Card } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { apiClient } from '@/services/api';
import { Activity, TrendingUp, TrendingDown, Minus, Zap, Server, Gauge } from 'lucide-react';

interface ProviderMetrics {
  provider_id: string;
  avg_latency: number;
  p50_latency: number;
  p95_latency: number;
  p99_latency: number;
  success_rate: number;
  qps: number;
  latency_trend: 'improving' | 'stable' | 'degrading';
  is_healthy: boolean;
  last_update: string;
}

// 模拟数据
const mockMetrics: ProviderMetrics[] = [
  {
    provider_id: 'openai-gpt4-001',
    avg_latency: 145,
    p50_latency: 120,
    p95_latency: 280,
    p99_latency: 450,
    success_rate: 0.995,
    qps: 42.5,
    latency_trend: 'stable',
    is_healthy: true,
    last_update: new Date().toISOString(),
  },
  {
    provider_id: 'anthropic-claude-002',
    avg_latency: 98,
    p50_latency: 85,
    p95_latency: 150,
    p99_latency: 220,
    success_rate: 0.998,
    qps: 68.3,
    latency_trend: 'improving',
    is_healthy: true,
    last_update: new Date().toISOString(),
  },
  {
    provider_id: 'local-llm-003',
    avg_latency: 45,
    p50_latency: 38,
    p95_latency: 85,
    p99_latency: 120,
    success_rate: 0.999,
    qps: 125.7,
    latency_trend: 'stable',
    is_healthy: true,
    last_update: new Date().toISOString(),
  },
];

export function RealtimeMonitoringPanel() {
  const [metrics, setMetrics] = useState<ProviderMetrics[]>(mockMetrics);
  const [summary, setSummary] = useState({
    total: 12,
    healthy: 11,
    avgP95: 145,
    avgSuccessRate: 0.992,
  });

  useEffect(() => {
    // 模拟加载数据
    const loadMetrics = async () => {
      try {
        // 如果有API，调用真实API
        // const res = await apiClient.get('/v1/monitoring/realtime');
        // setMetrics(res.data.metrics || []);
        setMetrics(mockMetrics);
      } catch (err) {
        console.error('Failed to load metrics:', err);
      }
    };

    loadMetrics();

    // 每 5 秒刷新数据（模拟）
    const interval = setInterval(() => {
      setMetrics(prev => prev.map(m => ({
        ...m,
        qps: m.qps + (Math.random() - 0.5) * 10,
        last_update: new Date().toISOString(),
      })));
    }, 5000);

    return () => {
      clearInterval(interval);
    };
  }, []);

  const getTrendIcon = (trend: string) => {
    switch (trend) {
      case 'improving':
        return <TrendingUp className="w-4 h-4 text-emerald-400" />;
      case 'degrading':
        return <TrendingDown className="w-4 h-4 text-red-400" />;
      default:
        return <Minus className="w-4 h-4 text-gray-400" />;
    }
  };

  const getLatencyColor = (p95: number) => {
    if (p95 < 100) return 'text-emerald-400';
    if (p95 < 300) return 'text-amber-400';
    return 'text-red-400';
  };

  const getLatencyBg = (p95: number) => {
    if (p95 < 100) return 'bg-emerald-500/20';
    if (p95 < 300) return 'bg-amber-500/20';
    return 'bg-red-500/20';
  };

  return (
    <div className="space-y-6">
      {/* 汇总卡片 - Dark theme with glassmorphism */}
      <div className="grid grid-cols-4 gap-4">
        <Card className="p-4 bg-slate-900/50 border-white/10 backdrop-blur-sm overflow-hidden group hover:bg-slate-800/50 transition-all duration-300">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">总提供商</p>
              <p className="text-2xl font-bold text-white">{summary.total}</p>
            </div>
            <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-blue-500/20 to-cyan-500/20 flex items-center justify-center">
              <Activity className="w-5 h-5 text-blue-400" />
            </div>
          </div>
        </Card>

        <Card className="p-4 bg-slate-900/50 border-white/10 backdrop-blur-sm overflow-hidden group hover:bg-slate-800/50 transition-all duration-300">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">健康提供商</p>
              <p className="text-2xl font-bold text-emerald-400">{summary.healthy}</p>
            </div>
            <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-emerald-500/20 to-green-500/20 flex items-center justify-center">
              <Zap className="w-5 h-5 text-emerald-400" />
            </div>
          </div>
        </Card>

        <Card className="p-4 bg-slate-900/50 border-white/10 backdrop-blur-sm overflow-hidden group hover:bg-slate-800/50 transition-all duration-300">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">平均 P95 延迟</p>
              <p className={`text-2xl font-bold ${getLatencyColor(summary.avgP95)}`}>
                {summary.avgP95}ms
              </p>
            </div>
            <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-amber-500/20 to-orange-500/20 flex items-center justify-center">
              <Gauge className="w-5 h-5 text-amber-400" />
            </div>
          </div>
        </Card>

        <Card className="p-4 bg-slate-900/50 border-white/10 backdrop-blur-sm overflow-hidden group hover:bg-slate-800/50 transition-all duration-300">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-400">平均成功率</p>
              <p className="text-2xl font-bold text-blue-400">
                {(summary.avgSuccessRate * 100).toFixed(1)}%
              </p>
            </div>
            <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-blue-500/20 to-purple-500/20 flex items-center justify-center">
              <Server className="w-5 h-5 text-blue-400" />
            </div>
          </div>
        </Card>
      </div>

      {/* 提供商列表 - Dark theme */}
      <Card className="p-6 bg-slate-900/50 border-white/10 backdrop-blur-sm">
        <h3 className="text-lg font-semibold mb-4 text-white flex items-center gap-2">
          <Activity className="w-5 h-5 text-blue-400" />
          实时性能监控
        </h3>
        <div className="space-y-3">
          {metrics.map((m) => (
            <div
              key={m.provider_id}
              className="flex items-center justify-between p-4 bg-slate-950/30 rounded-xl border border-white/5 hover:bg-slate-800/50 transition-colors"
            >
              <div className="flex items-center gap-4 flex-1">
                <div className="flex items-center gap-2">
                  {getTrendIcon(m.latency_trend)}
                  <span className="font-mono text-sm text-white">{m.provider_id.slice(0, 8)}</span>
                </div>

                <Badge variant={m.is_healthy ? 'default' : 'destructive'} className={
                  m.is_healthy ? 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30' : 'bg-red-500/20 text-red-400 border-red-500/30'
                }>
                  {m.is_healthy ? '健康' : '异常'}
                </Badge>
              </div>

              <div className="flex items-center gap-6 text-sm">
                <div>
                  <span className="text-gray-500">P50: </span>
                  <span className="font-semibold text-gray-300">{m.p50_latency}ms</span>
                </div>
                <div>
                  <span className="text-gray-500">P95: </span>
                  <span className={`font-semibold ${getLatencyColor(m.p95_latency)}`}>
                    {m.p95_latency}ms
                  </span>
                </div>
                <div>
                  <span className="text-gray-500">P99: </span>
                  <span className="font-semibold text-gray-300">{m.p99_latency}ms</span>
                </div>
                <div>
                  <span className="text-gray-500">成功率: </span>
                  <span className="font-semibold text-emerald-400">
                    {(m.success_rate * 100).toFixed(1)}%
                  </span>
                </div>
                <div>
                  <span className="text-gray-500">QPS: </span>
                  <span className="font-semibold text-blue-400">{m.qps.toFixed(1)}</span>
                </div>
              </div>
            </div>
          ))}
        </div>
      </Card>
    </div>
  );
}

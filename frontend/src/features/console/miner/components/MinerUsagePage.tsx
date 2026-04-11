import { useState, useMemo, useEffect } from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Title,
  Tooltip,
  Legend,
  Filler
} from 'chart.js';
import { Line } from 'react-chartjs-2';
import { RefreshCw, Download, Upload } from 'lucide-react';

// Register Chart.js components
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Title,
  Tooltip,
  Legend,
  Filler
);

interface UsageData {
  timestamp: string;
  requests: number;
  tokens: number;
  model: string;
  apiKey: string;
  cost?: number;
}

interface ModelStats {
  model: string;
  requests: number;
  tokens: number;
  avgLatency: number;
  totalCost: number;
}

export function MinerUsagePage() {
  const { isZh } = useLanguage();
  const [loading, setLoading] = useState(false);
  const [usageData, setUsageData] = useState<UsageData[]>([]);
  const [period, setPeriod] = useState<'24h' | '7d' | '30d'>('7d');
  const [selectedModels, setSelectedModels] = useState<string[]>(['all']);

  useEffect(() => {
    loadUsage();
  }, [period]);

  const loadUsage = async () => {
    setLoading(true);
    try {
      const response = await fetch('/api/cliproxy/usage');
      if (response.ok) {
        const data = await response.json();
        setUsageData(data.usage || []);
      }
    } catch (error) {
      console.error('Failed to load usage data:', error);
    } finally {
      setLoading(false);
    }
  };

  // 计算统计数据
  const stats = useMemo(() => {
    const totalRequests = usageData.reduce((sum, item) => sum + item.requests, 0);
    const totalTokens = usageData.reduce((sum, item) => sum + item.tokens, 0);
    const totalCost = usageData.reduce((sum, item) => sum + (item.cost || 0), 0);
    const avgRPM = totalRequests / (parseInt(period) || 24) / 60;

    return {
      totalRequests,
      totalTokens,
      totalCost,
      avgRPM
    };
  }, [usageData, period]);

  // 模型统计
  const modelStats = useMemo(() => {
    const stats = new Map<string, ModelStats>();
    
    usageData.forEach(item => {
      if (!stats.has(item.model)) {
        stats.set(item.model, {
          model: item.model,
          requests: 0,
          tokens: 0,
          avgLatency: 0,
          totalCost: 0
        });
      }
      const stat = stats.get(item.model)!;
      stat.requests += item.requests;
      stat.tokens += item.tokens;
      stat.totalCost += item.cost || 0;
    });

    return Array.from(stats.values());
  }, [usageData]);

  // 图表数据
  const chartData = useMemo(() => {
    const groupedData = new Map<string, { requests: number; tokens: number }>();
    
    usageData.forEach(item => {
      const key = new Date(item.timestamp).toLocaleDateString();
      if (!groupedData.has(key)) {
        groupedData.set(key, { requests: 0, tokens: 0 });
      }
      const data = groupedData.get(key)!;
      data.requests += item.requests;
      data.tokens += item.tokens;
    });

    const labels = Array.from(groupedData.keys());
    const requests = Array.from(groupedData.values()).map(v => v.requests);
    const tokens = Array.from(groupedData.values()).map(v => v.tokens);

    return {
      labels,
      datasets: [
        {
          label: isZh ? '请求数' : 'Requests',
          data: requests,
          borderColor: 'rgb(59, 130, 246)',
          backgroundColor: 'rgba(59, 130, 246, 0.1)',
          fill: true,
          tension: 0.3
        },
        {
          label: isZh ? 'Token数 (÷1000)' : 'Tokens (÷1000)',
          data: tokens.map(t => t / 1000),
          borderColor: 'rgb(168, 85, 247)',
          backgroundColor: 'rgba(168, 85, 247, 0.1)',
          fill: true,
          tension: 0.3
        }
      ]
    };
  }, [usageData, isZh]);

  const chartOptions = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: {
        position: 'top' as const
      },
      tooltip: {
        mode: 'index' as const,
        intersect: false
      }
    },
    scales: {
      y: {
        beginAtZero: true
      }
    }
  };

  const handleExport = () => {
    const dataStr = JSON.stringify(usageData, null, 2);
    const blob = new Blob([dataStr], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `usage-export-${new Date().toISOString().split('T')[0]}.json`;
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="w-full space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">
            {isZh ? '使用统计' : 'Usage Statistics'}
          </h1>
          <p className="text-sm text-slate-500 mt-1">
            {isZh ? '查看您的API使用情况、请求量和费用统计' : 'View your API usage, request volume and cost statistics'}
          </p>
        </div>
        <div className="flex items-center gap-3">
          <select
            value={period}
            onChange={(e) => setPeriod(e.target.value as any)}
            className="px-3 py-2 border border-slate-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
          >
            <option value="24h">{isZh ? '最近24小时' : 'Last 24 Hours'}</option>
            <option value="7d">{isZh ? '最近7天' : 'Last 7 Days'}</option>
            <option value="30d">{isZh ? '最近30天' : 'Last 30 Days'}</option>
          </select>
          <button
            onClick={loadUsage}
            disabled={loading}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 flex items-center gap-2"
          >
            <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
            {isZh ? '刷新' : 'Refresh'}
          </button>
          <button
            onClick={handleExport}
            className="px-4 py-2 bg-slate-100 text-slate-700 rounded-lg hover:bg-slate-200 flex items-center gap-2"
          >
            <Download className="w-4 h-4" />
            {isZh ? '导出' : 'Export'}
          </button>
        </div>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <div className="bg-white p-6 rounded-lg border border-slate-200">
          <div className="text-sm font-medium text-slate-500">
            {isZh ? '总请求数' : 'Total Requests'}
          </div>
          <div className="text-3xl font-bold text-slate-900 mt-2">
            {stats.totalRequests.toLocaleString()}
          </div>
        </div>
        <div className="bg-white p-6 rounded-lg border border-slate-200">
          <div className="text-sm font-medium text-slate-500">
            {isZh ? '总Token数' : 'Total Tokens'}
          </div>
          <div className="text-3xl font-bold text-slate-900 mt-2">
            {(stats.totalTokens / 1000).toFixed(1)}K
          </div>
        </div>
        <div className="bg-white p-6 rounded-lg border border-slate-200">
          <div className="text-sm font-medium text-slate-500">
            {isZh ? '总费用' : 'Total Cost'}
          </div>
          <div className="text-3xl font-bold text-slate-900 mt-2">
            ${stats.totalCost.toFixed(2)}
          </div>
        </div>
        <div className="bg-white p-6 rounded-lg border border-slate-200">
          <div className="text-sm font-medium text-slate-500">
            {isZh ? '平均RPM' : 'Avg RPM'}
          </div>
          <div className="text-3xl font-bold text-slate-900 mt-2">
            {stats.avgRPM.toFixed(1)}
          </div>
        </div>
      </div>

      {/* Chart */}
      <div className="bg-white p-6 rounded-lg border border-slate-200">
        <h2 className="text-lg font-semibold text-slate-900 mb-4">
          {isZh ? '使用趋势' : 'Usage Trend'}
        </h2>
        <div style={{ height: '400px' }}>
          <Line data={chartData} options={chartOptions} />
        </div>
      </div>

      {/* Model Stats Table */}
      <div className="bg-white rounded-lg border border-slate-200 overflow-hidden">
        <div className="px-6 py-4 border-b border-slate-200">
          <h2 className="text-lg font-semibold text-slate-900">
            {isZh ? '模型统计' : 'Model Statistics'}
          </h2>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead className="bg-slate-50">
              <tr>
                <th className="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">
                  {isZh ? '模型' : 'Model'}
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">
                  {isZh ? '请求数' : 'Requests'}
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">
                  {isZh ? 'Tokens' : 'Tokens'}
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase">
                  {isZh ? '费用' : 'Cost'}
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-200">
              {modelStats.length > 0 ? (
                modelStats.map((stat) => (
                  <tr key={stat.model} className="hover:bg-slate-50">
                    <td className="px-6 py-4 text-sm font-medium text-slate-900">
                      {stat.model}
                    </td>
                    <td className="px-6 py-4 text-sm text-slate-600">
                      {stat.requests.toLocaleString()}
                    </td>
                    <td className="px-6 py-4 text-sm text-slate-600">
                      {(stat.tokens / 1000).toFixed(1)}K
                    </td>
                    <td className="px-6 py-4 text-sm text-slate-600">
                      ${stat.totalCost.toFixed(2)}
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td colSpan={4} className="px-6 py-8 text-center text-sm text-slate-500">
                    {isZh ? '暂无数据' : 'No data available'}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

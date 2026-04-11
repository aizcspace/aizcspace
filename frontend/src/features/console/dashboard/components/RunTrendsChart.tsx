/**
 * RunTrendsChart.tsx - 运行趋势图表组件
 * 使用 Recharts 实现 14 天工作流执行趋势
 */

import { useMemo } from 'react';
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from 'recharts';
import { useLanguage } from '@/context/LanguageContext';

// 模拟运行趋势数据
const MOCK_RUN_DATA = [
  { date: '03/09', executions: 245, success: 238, failed: 7 },
  { date: '03/10', executions: 267, success: 260, failed: 7 },
  { date: '03/11', executions: 289, success: 280, failed: 9 },
  { date: '03/12', executions: 312, success: 305, failed: 7 },
  { date: '03/13', executions: 298, success: 290, failed: 8 },
  { date: '03/14', executions: 334, success: 328, failed: 6 },
  { date: '03/15', executions: 356, success: 350, failed: 6 },
  { date: '03/16', executions: 378, success: 370, failed: 8 },
  { date: '03/17', executions: 345, success: 340, failed: 5 },
  { date: '03/18', executions: 389, success: 382, failed: 7 },
  { date: '03/19', executions: 401, success: 395, failed: 6 },
  { date: '03/20', executions: 423, success: 415, failed: 8 },
  { date: '03/21', executions: 445, success: 438, failed: 7 },
  { date: '03/22', executions: 412, success: 405, failed: 7 },
];

interface RunTrendsChartProps {
  data?: typeof MOCK_RUN_DATA;
  height?: number;
}

export default function RunTrendsChart({ data = MOCK_RUN_DATA, height = 250 }: RunTrendsChartProps) {
  const { isZh } = useLanguage();

  const chartData = useMemo(() => {
    return data.map(item => ({
      ...item,
      successRate: ((item.success / item.executions) * 100).toFixed(1),
    }));
  }, [data]);

  const CustomTooltip = ({ active, payload, label }: any) => {
    if (active && payload && payload.length) {
      const data = payload[0].payload;
      return (
        <div className="bg-slate-900 border border-white/20 rounded-xl p-3 shadow-xl">
          <p className="text-white font-medium mb-2">{label}</p>
          <div className="space-y-1">
            <p className="text-blue-400 text-sm">
              {isZh ? '执行' : 'Executions'}: {data.executions}
            </p>
            <p className="text-emerald-400 text-sm">
              {isZh ? '成功' : 'Success'}: {data.success}
            </p>
            <p className="text-red-400 text-sm">
              {isZh ? '失败' : 'Failed'}: {data.failed}
            </p>
            <p className="text-gray-400 text-sm">
              {isZh ? '成功率' : 'Rate'}: {data.successRate}%
            </p>
          </div>
        </div>
      );
    }
    return null;
  };

  return (
    <ResponsiveContainer width="100%" height={height}>
      <AreaChart data={chartData} margin={{ top: 10, right: 10, left: -20, bottom: 0 }}>
        <defs>
          <linearGradient id="colorExecutions" x1="0" y1="0" x2="0" y2="1">
            <stop offset="5%" stopColor="#3B82F6" stopOpacity={0.3} />
            <stop offset="95%" stopColor="#3B82F6" stopOpacity={0} />
          </linearGradient>
          <linearGradient id="colorSuccess" x1="0" y1="0" x2="0" y2="1">
            <stop offset="5%" stopColor="#10B981" stopOpacity={0.3} />
            <stop offset="95%" stopColor="#10B981" stopOpacity={0} />
          </linearGradient>
        </defs>
        <CartesianGrid strokeDasharray="3 3" stroke="rgba(255,255,255,0.1)" vertical={false} />
        <XAxis
          dataKey="date"
          stroke="rgba(255,255,255,0.3)"
          tick={{ fill: '#9CA3AF', fontSize: 12 }}
          tickLine={false}
          axisLine={false}
        />
        <YAxis
          stroke="rgba(255,255,255,0.3)"
          tick={{ fill: '#9CA3AF', fontSize: 12 }}
          tickLine={false}
          axisLine={false}
        />
        <Tooltip content={<CustomTooltip />} />
        <Area
          type="monotone"
          dataKey="executions"
          stroke="#3B82F6"
          strokeWidth={2}
          fillOpacity={1}
          fill="url(#colorExecutions)"
          name={isZh ? '执行' : 'Executions'}
        />
        <Area
          type="monotone"
          dataKey="success"
          stroke="#10B981"
          strokeWidth={2}
          fillOpacity={1}
          fill="url(#colorSuccess)"
          name={isZh ? '成功' : 'Success'}
        />
      </AreaChart>
    </ResponsiveContainer>
  );
}

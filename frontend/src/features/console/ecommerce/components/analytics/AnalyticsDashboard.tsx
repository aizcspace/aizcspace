import { useEffect, useRef } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useSalesReport, useCustomerAnalytics, useConversionFunnel, useRealtimeData } from '../../hooks/useAnalytics';
import {
  TrendingUp,
  TrendingDown,
  Users,
  ShoppingCart,
  DollarSign,
  Activity,
  ArrowUpRight,
  ArrowDownRight,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { Badge } from '@/components/ui/badge';

// ECharts will be dynamically imported
let echarts: any = null;

export function AnalyticsDashboard() {
  const { isZh } = useLanguage();
  const { data: salesReport, isLoading: salesLoading } = useSalesReport('30d');
  const { data: customerAnalytics, isLoading: customerLoading } = useCustomerAnalytics();
  const { data: conversionFunnel, isLoading: funnelLoading } = useConversionFunnel();
  const { data: realtimeData } = useRealtimeData(30000);

  const salesChartRef = useRef<HTMLDivElement>(null);
  const categoryChartRef = useRef<HTMLDivElement>(null);
  const customerChartRef = useRef<HTMLDivElement>(null);
  const funnelChartRef = useRef<HTMLDivElement>(null);

  const chartsRef = useRef<any[]>([]);

  useEffect(() => {
    // Dynamic import ECharts
    import('echarts').then((module) => {
      echarts = module;
      initCharts();
    });

    return () => {
      chartsRef.current.forEach((chart) => chart?.dispose());
    };
  }, []);

  useEffect(() => {
    if (echarts && salesReport) {
      updateSalesChart();
    }
  }, [salesReport]);

  useEffect(() => {
    if (echarts && salesReport) {
      updateCategoryChart();
    }
  }, [salesReport]);

  useEffect(() => {
    if (echarts && customerAnalytics) {
      updateCustomerChart();
    }
  }, [customerAnalytics]);

  useEffect(() => {
    if (echarts && conversionFunnel) {
      updateFunnelChart();
    }
  }, [conversionFunnel]);

  const initCharts = () => {
    if (salesChartRef.current) {
      const chart = echarts.init(salesChartRef.current);
      chartsRef.current.push(chart);
    }
    if (categoryChartRef.current) {
      const chart = echarts.init(categoryChartRef.current);
      chartsRef.current.push(chart);
    }
    if (customerChartRef.current) {
      const chart = echarts.init(customerChartRef.current);
      chartsRef.current.push(chart);
    }
    if (funnelChartRef.current) {
      const chart = echarts.init(funnelChartRef.current);
      chartsRef.current.push(chart);
    }
  };

  const updateSalesChart = () => {
    const chart = chartsRef.current[0];
    if (!chart || !salesReport) return;

    const option = {
      backgroundColor: 'transparent',
      tooltip: {
        trigger: 'axis',
        backgroundColor: '#1e293b',
        borderColor: '#334155',
        textStyle: { color: '#fff' },
      },
      legend: {
        data: [isZh ? '销售额' : 'Sales', isZh ? '订单数' : 'Orders'],
        textStyle: { color: '#94a3b8' },
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
      },
      xAxis: {
        type: 'category',
        boundaryGap: false,
        data: salesReport.dailyData.map((d) => d.date.slice(5)),
        axisLine: { lineStyle: { color: '#334155' } },
        axisLabel: { color: '#94a3b8' },
      },
      yAxis: [
        {
          type: 'value',
          name: isZh ? '销售额' : 'Sales',
          axisLine: { lineStyle: { color: '#334155' } },
          axisLabel: { color: '#94a3b8' },
          splitLine: { lineStyle: { color: '#334155', type: 'dashed' } },
        },
        {
          type: 'value',
          name: isZh ? '订单数' : 'Orders',
          axisLine: { lineStyle: { color: '#334155' } },
          axisLabel: { color: '#94a3b8' },
          splitLine: { show: false },
        },
      ],
      series: [
        {
          name: isZh ? '销售额' : 'Sales',
          type: 'line',
          smooth: true,
          data: salesReport.dailyData.map((d) => d.sales),
          itemStyle: { color: '#f97316' },
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: 'rgba(249, 115, 22, 0.3)' },
              { offset: 1, color: 'rgba(249, 115, 22, 0)' },
            ]),
          },
        },
        {
          name: isZh ? '订单数' : 'Orders',
          type: 'line',
          smooth: true,
          yAxisIndex: 1,
          data: salesReport.dailyData.map((d) => d.orders),
          itemStyle: { color: '#3b82f6' },
        },
      ],
    };

    chart.setOption(option);
  };

  const updateCategoryChart = () => {
    const chart = chartsRef.current[1];
    if (!chart || !salesReport) return;

    const option = {
      backgroundColor: 'transparent',
      tooltip: {
        trigger: 'item',
        backgroundColor: '#1e293b',
        borderColor: '#334155',
        textStyle: { color: '#fff' },
      },
      legend: {
        orient: 'vertical',
        right: '10%',
        top: 'center',
        textStyle: { color: '#94a3b8' },
      },
      series: [
        {
          name: isZh ? '销售额' : 'Sales',
          type: 'pie',
          radius: ['40%', '70%'],
          center: ['40%', '50%'],
          avoidLabelOverlap: false,
          itemStyle: {
            borderRadius: 10,
            borderColor: '#1e293b',
            borderWidth: 2,
          },
          label: { show: false },
          emphasis: {
            label: {
              show: true,
              fontSize: 14,
              fontWeight: 'bold',
              color: '#fff',
            },
          },
          data: salesReport.topCategories.map((cat) => ({
            value: cat.sales,
            name: cat.categoryName,
          })),
          color: ['#f97316', '#3b82f6', '#10b981', '#f59e0b', '#8b5cf6'],
        },
      ],
    };

    chart.setOption(option);
  };

  const updateCustomerChart = () => {
    const chart = chartsRef.current[2];
    if (!chart || !customerAnalytics) return;

    const option = {
      backgroundColor: 'transparent',
      tooltip: {
        trigger: 'axis',
        backgroundColor: '#1e293b',
        borderColor: '#334155',
        textStyle: { color: '#fff' },
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
      },
      xAxis: {
        type: 'category',
        data: customerAnalytics.segments.map((s) => s.name),
        axisLine: { lineStyle: { color: '#334155' } },
        axisLabel: { color: '#94a3b8' },
      },
      yAxis: {
        type: 'value',
        axisLine: { lineStyle: { color: '#334155' } },
        axisLabel: { color: '#94a3b8' },
        splitLine: { lineStyle: { color: '#334155', type: 'dashed' } },
      },
      series: [
        {
          data: customerAnalytics.segments.map((s) => s.count),
          type: 'bar',
          itemStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: '#3b82f6' },
              { offset: 1, color: '#1d4ed8' },
            ]),
            borderRadius: [4, 4, 0, 0],
          },
        },
      ],
    };

    chart.setOption(option);
  };

  const updateFunnelChart = () => {
    const chart = chartsRef.current[3];
    if (!chart || !conversionFunnel) return;

    const option = {
      backgroundColor: 'transparent',
      tooltip: {
        trigger: 'item',
        formatter: '{b} : {c}%',
        backgroundColor: '#1e293b',
        borderColor: '#334155',
        textStyle: { color: '#fff' },
      },
      series: [
        {
          name: 'Funnel',
          type: 'funnel',
          left: '10%',
          top: 20,
          bottom: 20,
          width: '80%',
          min: 0,
          max: 100,
          minSize: '0%',
          maxSize: '100%',
          sort: 'descending',
          gap: 2,
          label: {
            show: true,
            position: 'inside',
            formatter: '{b}: {c}%',
            color: '#fff',
          },
          labelLine: { show: false },
          itemStyle: { borderColor: '#1e293b', borderWidth: 1 },
          emphasis: {
            label: { fontSize: 14 },
          },
          data: conversionFunnel.stages.map((stage, index) => ({
            value: stage.conversionRate,
            name: stage.name,
            itemStyle: {
              color: ['#f97316', '#f59e0b', '#eab308', '#84cc16', '#22c55e'][index],
            },
          })),
        },
      ],
    };

    chart.setOption(option);
  };

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'CNY',
      maximumFractionDigits: 0,
    }).format(value);
  };

  const formatNumber = (value: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US').format(value);
  };

  const StatCard = ({
    title,
    value,
    change,
    icon: Icon,
    loading,
  }: {
    title: string;
    value: string;
    change?: { value: number; positive: boolean };
    icon: React.ElementType;
    loading: boolean;
  }) => (
    <Card className="bg-slate-800/50 border-white/5">
      <CardHeader className="flex flex-row items-center justify-between pb-2">
        <CardTitle className="text-sm font-medium text-gray-400">{title}</CardTitle>
        <Icon className="w-4 h-4 text-gray-400" />
      </CardHeader>
      <CardContent>
        {loading ? (
          <Skeleton className="h-8 w-32" />
        ) : (
          <>
            <div className="text-2xl font-bold text-white">{value}</div>
            {change && (
              <div className="flex items-center mt-1">
                {change.positive ? (
                  <ArrowUpRight className="w-4 h-4 text-green-400 mr-1" />
                ) : (
                  <ArrowDownRight className="w-4 h-4 text-red-400 mr-1" />
                )}
                <span className={change.positive ? 'text-green-400' : 'text-red-400'}>
                  {change.value > 0 ? '+' : ''}{change.value}%
                </span>
                <span className="text-gray-500 text-sm ml-2">
                  {isZh ? 'vs 上月' : 'vs last month'}
                </span>
              </div>
            )}
          </>
        )}
      </CardContent>
    </Card>
  );

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h2 className="text-2xl font-bold text-white">
          {isZh ? '数据分析' : 'Analytics'}
        </h2>
        <p className="text-gray-400 text-sm mt-1">
          {isZh ? '实时监控店铺运营数据' : 'Real-time monitoring of store performance'}
        </p>
      </div>

      {/* Realtime Stats */}
      {realtimeData && (
        <div className="grid grid-cols-5 gap-4">
          <div className="bg-slate-800/50 rounded-lg p-4 border border-white/5">
            <div className="flex items-center justify-between">
              <span className="text-gray-400 text-sm">{isZh ? '在线访客' : 'Active Visitors'}</span>
              <Activity className="w-4 h-4 text-green-400" />
            </div>
            <p className="text-2xl font-bold text-white mt-2">{realtimeData.activeVisitors}</p>
          </div>
          <div className="bg-slate-800/50 rounded-lg p-4 border border-white/5">
            <div className="flex items-center justify-between">
              <span className="text-gray-400 text-sm">{isZh ? '活跃购物车' : 'Active Carts'}</span>
              <ShoppingCart className="w-4 h-4 text-amber-400" />
            </div>
            <p className="text-2xl font-bold text-white mt-2">{realtimeData.activeCarts}</p>
          </div>
          <div className="bg-slate-800/50 rounded-lg p-4 border border-white/5">
            <div className="flex items-center justify-between">
              <span className="text-gray-400 text-sm">{isZh ? '今日销售' : 'Today Sales'}</span>
              <DollarSign className="w-4 h-4 text-blue-400" />
            </div>
            <p className="text-2xl font-bold text-white mt-2">
              {formatCurrency(realtimeData.todaySales)}
            </p>
          </div>
          <div className="bg-slate-800/50 rounded-lg p-4 border border-white/5">
            <div className="flex items-center justify-between">
              <span className="text-gray-400 text-sm">{isZh ? '今日订单' : 'Today Orders'}</span>
              <ShoppingCart className="w-4 h-4 text-purple-400" />
            </div>
            <p className="text-2xl font-bold text-white mt-2">{realtimeData.todayOrders}</p>
          </div>
          <div className="bg-slate-800/50 rounded-lg p-4 border border-white/5">
            <div className="flex items-center justify-between">
              <span className="text-gray-400 text-sm">{isZh ? '转化率' : 'Conversion'}</span>
              <TrendingUp className="w-4 h-4 text-green-400" />
            </div>
            <p className="text-2xl font-bold text-white mt-2">
              {salesReport?.conversionRate.toFixed(1)}%
            </p>
          </div>
        </div>
      )}

      {/* Key Metrics */}
      <div className="grid grid-cols-4 gap-4">
        <StatCard
          title={isZh ? '总销售额' : 'Total Sales'}
          value={salesReport ? formatCurrency(salesReport.totalSales) : '-'}
          change={salesReport?.comparison.salesChange
            ? { value: salesReport.comparison.salesChange, positive: salesReport.comparison.salesChange > 0 }
            : undefined}
          icon={DollarSign}
          loading={salesLoading}
        />
        <StatCard
          title={isZh ? '总订单数' : 'Total Orders'}
          value={salesReport ? formatNumber(salesReport.totalOrders) : '-'}
          change={salesReport?.comparison.ordersChange
            ? { value: salesReport.comparison.ordersChange, positive: salesReport.comparison.ordersChange > 0 }
            : undefined}
          icon={ShoppingCart}
          loading={salesLoading}
        />
        <StatCard
          title={isZh ? '总客户数' : 'Total Customers'}
          value={customerAnalytics ? formatNumber(customerAnalytics.totalCustomers) : '-'}
          change={salesReport?.comparison.customersChange
            ? { value: salesReport.comparison.customersChange, positive: salesReport.comparison.customersChange > 0 }
            : undefined}
          icon={Users}
          loading={customerLoading}
        />
        <StatCard
          title={isZh ? '平均客单价' : 'Average Order Value'}
          value={salesReport ? formatCurrency(salesReport.averageOrderValue) : '-'}
          change={salesReport?.comparison.aovChange
            ? { value: salesReport.comparison.aovChange, positive: salesReport.comparison.aovChange > 0 }
            : undefined}
          icon={Activity}
          loading={salesLoading}
        />
      </div>

      {/* Charts */}
      <div className="grid grid-cols-2 gap-6">
        {/* Sales Trend Chart */}
        <Card className="bg-slate-800/50 border-white/5">
          <CardHeader>
            <CardTitle className="text-white">{isZh ? '销售趋势' : 'Sales Trend'}</CardTitle>
          </CardHeader>
          <CardContent>
            {salesLoading ? (
              <Skeleton className="h-80 w-full" />
            ) : (
              <div ref={salesChartRef} className="h-80" />
            )}
          </CardContent>
        </Card>

        {/* Category Distribution Chart */}
        <Card className="bg-slate-800/50 border-white/5">
          <CardHeader>
            <CardTitle className="text-white">{isZh ? '品类销售分布' : 'Sales by Category'}</CardTitle>
          </CardHeader>
          <CardContent>
            {salesLoading ? (
              <Skeleton className="h-80 w-full" />
            ) : (
              <div ref={categoryChartRef} className="h-80" />
            )}
          </CardContent>
        </Card>

        {/* Customer Segments Chart */}
        <Card className="bg-slate-800/50 border-white/5">
          <CardHeader>
            <CardTitle className="text-white">{isZh ? '客户分布' : 'Customer Segments'}</CardTitle>
          </CardHeader>
          <CardContent>
            {customerLoading ? (
              <Skeleton className="h-80 w-full" />
            ) : (
              <div ref={customerChartRef} className="h-80" />
            )}
          </CardContent>
        </Card>

        {/* Conversion Funnel Chart */}
        <Card className="bg-slate-800/50 border-white/5">
          <CardHeader>
            <CardTitle className="text-white">{isZh ? '转化漏斗' : 'Conversion Funnel'}</CardTitle>
          </CardHeader>
          <CardContent>
            {funnelLoading ? (
              <Skeleton className="h-80 w-full" />
            ) : (
              <div ref={funnelChartRef} className="h-80" />
            )}
          </CardContent>
        </Card>
      </div>

      {/* Top Products */}
      <Card className="bg-slate-800/50 border-white/5">
        <CardHeader>
          <CardTitle className="text-white">{isZh ? '热销商品' : 'Top Products'}</CardTitle>
        </CardHeader>
        <CardContent>
          {salesLoading ? (
            <Skeleton className="h-48 w-full" />
          ) : (
            <div className="space-y-4">
              {salesReport?.topProducts.slice(0, 5).map((product, index) => (
                <div
                  key={product.productId}
                  className="flex items-center justify-between p-3 rounded-lg bg-slate-700/30"
                >
                  <div className="flex items-center gap-4">
                    <Badge variant="secondary" className="w-8 h-8 flex items-center justify-center">
                      {index + 1}
                    </Badge>
                    <div>
                      <p className="font-medium text-white">{product.productName}</p>
                      <p className="text-sm text-gray-400">
                        {isZh ? '销量' : 'Sales'}: {formatNumber(product.sales)} | {isZh ? '数量' : 'Qty'}: {formatNumber(product.quantity)}
                      </p>
                    </div>
                  </div>
                  <p className="font-bold text-white">
                    {formatCurrency(product.revenue)}
                  </p>
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

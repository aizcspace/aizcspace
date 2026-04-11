/**
 * 商家仪表板
 * Merchant Dashboard
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useEcommerceStore } from '../../stores';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  TrendingUp,
  TrendingDown,
  DollarSign,
  ShoppingBag,
  Users,
  Package,
  Star,
  ArrowUpRight,
  ArrowDownRight,
  Calendar,
  MoreHorizontal,
  Store,
  Eye,
  MousePointer,
  ShoppingCart,
} from 'lucide-react';
import { motion } from 'framer-motion';
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  BarChart,
  Bar,
  PieChart,
  Pie,
  Cell,
} from 'recharts';

const salesData = [
  { date: '03/23', sales: 4200, orders: 12 },
  { date: '03/24', sales: 3800, orders: 10 },
  { date: '03/25', sales: 5100, orders: 15 },
  { date: '03/26', sales: 4600, orders: 13 },
  { date: '03/27', sales: 6200, orders: 18 },
  { date: '03/28', sales: 5800, orders: 16 },
  { date: '03/29', sales: 7400, orders: 22 },
];

const categoryData = [
  { name: 'AI工具', value: 35, color: '#f97316' },
  { name: '开发工具', value: 25, color: '#3b82f6' },
  { name: '数据分析', value: 20, color: '#8b5cf6' },
  { name: '设计资源', value: 15, color: '#10b981' },
  { name: '其他', value: 5, color: '#64748b' },
];

const recentOrders = [
  { id: 'ORD-001', customer: '张三', amount: 299, status: 'completed', time: '10分钟前' },
  { id: 'ORD-002', customer: '李四', amount: 599, status: 'processing', time: '25分钟前' },
  { id: 'ORD-003', customer: '王五', amount: 199, status: 'pending', time: '1小时前' },
  { id: 'ORD-004', customer: '赵六', amount: 899, status: 'completed', time: '2小时前' },
  { id: 'ORD-005', customer: '钱七', amount: 399, status: 'processing', time: '3小时前' },
];

const topProducts = [
  { name: 'AI 智能助手 Pro', sales: 156, revenue: 46644, rating: 4.8 },
  { name: '代码生成器 Enterprise', sales: 89, revenue: 88911, rating: 4.9 },
  { name: '数据分析套件 Premium', sales: 67, revenue: 26733, rating: 4.7 },
];

export function MerchantDashboard() {
  const { isZh } = useLanguage();
  const [timeRange, setTimeRange] = useState('7d');

  const StatCard = ({
    title,
    value,
    change,
    changeType,
    icon: Icon,
    color,
  }: {
    title: string;
    value: string;
    change: string;
    changeType: 'up' | 'down';
    icon: React.ElementType;
    color: string;
  }) => (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.3 }}
    >
      <Card className="bg-slate-800/50 border-white/5 hover:border-white/10 transition-colors">
        <CardContent className="p-6">
          <div className="flex items-start justify-between">
            <div className="w-12 h-12 rounded-lg bg-slate-700 flex items-center justify-center">
              <Icon className={`w-6 h-6 ${color}`} />
            </div>
            <Badge
              variant="secondary"
              className={`${
                changeType === 'up'
                  ? 'bg-green-500/20 text-green-400'
                  : 'bg-red-500/20 text-red-400'
              }`}
            >
              {changeType === 'up' ? (
                <ArrowUpRight className="w-3 h-3 mr-1" />
              ) : (
                <ArrowDownRight className="w-3 h-3 mr-1" />
              )}
              {change}
            </Badge>
          </div>
          <div className="mt-4">
            <p className="text-slate-400 text-sm">{title}</p>
            <p className="text-2xl font-bold text-white mt-1">{value}</p>
          </div>
        </CardContent>
      </Card>
    </motion.div>
  );

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-white mb-2 flex items-center gap-3">
            <Store className="w-8 h-8 text-orange-400" />
            {isZh ? '商家仪表板' : 'Merchant Dashboard'}
          </h1>
          <p className="text-slate-400">
            {isZh ? '查看您的店铺业绩和关键指标' : 'View your store performance and key metrics'}
          </p>
        </div>
        <div className="flex items-center gap-2">
          {['24h', '7d', '30d', '90d'].map((range) => (
            <Button
              key={range}
              variant={timeRange === range ? 'default' : 'outline'}
              size="sm"
              onClick={() => setTimeRange(range)}
              className={
                timeRange === range
                  ? 'bg-orange-500 hover:bg-orange-600'
                  : 'border-white/10 text-white hover:bg-white/10'
              }
            >
              {range === '24h' && (isZh ? '今日' : 'Today')}
              {range === '7d' && (isZh ? '7天' : '7 Days')}
              {range === '30d' && (isZh ? '30天' : '30 Days')}
              {range === '90d' && (isZh ? '90天' : '90 Days')}
            </Button>
          ))}
        </div>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title={isZh ? '总销售额' : 'Total Sales'}
          value="¥37,100"
          change="+12.5%"
          changeType="up"
          icon={DollarSign}
          color="text-green-400"
        />
        <StatCard
          title={isZh ? '订单数' : 'Orders'}
          value="106"
          change="+8.2%"
          changeType="up"
          icon={ShoppingBag}
          color="text-blue-400"
        />
        <StatCard
          title={isZh ? '访客数' : 'Visitors'}
          value="2,847"
          change="+15.3%"
          changeType="up"
          icon={Users}
          color="text-purple-400"
        />
        <StatCard
          title={isZh ? '转化率' : 'Conversion'}
          value="3.72%"
          change="-2.1%"
          changeType="down"
          icon={TrendingUp}
          color="text-orange-400"
        />
      </div>

      {/* Charts Section */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Sales Chart */}
        <Card className="lg:col-span-2 bg-slate-800/50 border-white/5">
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle className="text-white flex items-center gap-2">
              <TrendingUp className="w-5 h-5 text-orange-400" />
              {isZh ? '销售趋势' : 'Sales Trend'}
            </CardTitle>
            <Button variant="ghost" size="sm" className="text-slate-400 hover:text-white">
              <MoreHorizontal className="w-4 h-4" />
            </Button>
          </CardHeader>
          <CardContent>
            <div className="h-[300px]">
              <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={salesData}>
                  <defs>
                    <linearGradient id="colorSales" x1="0" y1="0" x2="0" y2="1">
                      <stop offset="5%" stopColor="#f97316" stopOpacity={0.3} />
                      <stop offset="95%" stopColor="#f97316" stopOpacity={0} />
                    </linearGradient>
                  </defs>
                  <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                  <XAxis dataKey="date" stroke="#64748b" fontSize={12} />
                  <YAxis stroke="#64748b" fontSize={12} />
                  <Tooltip
                    contentStyle={{
                      backgroundColor: '#1e293b',
                      border: '1px solid #334155',
                      borderRadius: '8px',
                    }}
                    labelStyle={{ color: '#94a3b8' }}
                  />
                  <Area
                    type="monotone"
                    dataKey="sales"
                    stroke="#f97316"
                    strokeWidth={2}
                    fillOpacity={1}
                    fill="url(#colorSales)"
                  />
                </AreaChart>
              </ResponsiveContainer>
            </div>
          </CardContent>
        </Card>

        {/* Category Distribution */}
        <Card className="bg-slate-800/50 border-white/5">
          <CardHeader>
            <CardTitle className="text-white flex items-center gap-2">
              <Package className="w-5 h-5 text-orange-400" />
              {isZh ? '分类占比' : 'Category Distribution'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <div className="h-[250px]">
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie
                    data={categoryData}
                    cx="50%"
                    cy="50%"
                    innerRadius={60}
                    outerRadius={80}
                    paddingAngle={5}
                    dataKey="value"
                  >
                    {categoryData.map((entry, index) => (
                      <Cell key={`cell-${index}`} fill={entry.color} />
                    ))}
                  </Pie>
                  <Tooltip
                    contentStyle={{
                      backgroundColor: '#1e293b',
                      border: '1px solid #334155',
                      borderRadius: '8px',
                    }}
                  />
                </PieChart>
              </ResponsiveContainer>
            </div>
            <div className="space-y-2 mt-4">
              {categoryData.map((category) => (
                <div key={category.name} className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <div
                      className="w-3 h-3 rounded-full"
                      style={{ backgroundColor: category.color }}
                    />
                    <span className="text-sm text-slate-400">{category.name}</span>
                  </div>
                  <span className="text-sm text-white">{category.value}%</span>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Bottom Section */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Recent Orders */}
        <Card className="bg-slate-800/50 border-white/5">
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle className="text-white flex items-center gap-2">
              <ShoppingCart className="w-5 h-5 text-orange-400" />
              {isZh ? '最近订单' : 'Recent Orders'}
            </CardTitle>
            <Button variant="ghost" size="sm" className="text-orange-400 hover:text-orange-300">
              {isZh ? '查看全部' : 'View All'}
            </Button>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {recentOrders.map((order) => (
                <div
                  key={order.id}
                  className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg"
                >
                  <div>
                    <p className="font-medium text-white">{order.id}</p>
                    <p className="text-sm text-slate-400">{order.customer}</p>
                  </div>
                  <div className="text-right">
                    <p className="font-medium text-white">{order.amount} AIZC</p>
                    <p className="text-xs text-slate-500">{order.time}</p>
                  </div>
                  <Badge
                    variant="secondary"
                    className={
                      order.status === 'completed'
                        ? 'bg-green-500/20 text-green-400'
                        : order.status === 'processing'
                        ? 'bg-blue-500/20 text-blue-400'
                        : 'bg-amber-500/20 text-amber-400'
                    }
                  >
                    {order.status === 'completed' && (isZh ? '已完成' : 'Completed')}
                    {order.status === 'processing' && (isZh ? '处理中' : 'Processing')}
                    {order.status === 'pending' && (isZh ? '待处理' : 'Pending')}
                  </Badge>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>

        {/* Top Products */}
        <Card className="bg-slate-800/50 border-white/5">
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle className="text-white flex items-center gap-2">
              <Star className="w-5 h-5 text-orange-400" />
              {isZh ? '热销商品' : 'Top Products'}
            </CardTitle>
            <Button variant="ghost" size="sm" className="text-orange-400 hover:text-orange-300">
              {isZh ? '查看全部' : 'View All'}
            </Button>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              {topProducts.map((product, index) => (
                <div
                  key={product.name}
                  className="flex items-center gap-4 p-3 bg-slate-700/30 rounded-lg"
                >
                  <div
                    className={`w-8 h-8 rounded-full flex items-center justify-center font-bold text-sm ${
                      index === 0
                        ? 'bg-yellow-500/20 text-yellow-400'
                        : index === 1
                        ? 'bg-slate-500/20 text-slate-400'
                        : 'bg-orange-500/20 text-orange-400'
                    }`}
                  >
                    {index + 1}
                  </div>
                  <div className="flex-1">
                    <p className="font-medium text-white">{product.name}</p>
                    <div className="flex items-center gap-2 text-sm text-slate-400">
                      <span className="flex items-center gap-1">
                        <Star className="w-3 h-3 text-yellow-400" />
                        {product.rating}
                      </span>
                      <span>|</span>
                      <span>{product.sales} {isZh ? '销量' : 'sold'}</span>
                    </div>
                  </div>
                  <div className="text-right">
                    <p className="font-medium text-white">{product.revenue} AIZC</p>
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

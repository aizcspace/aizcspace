import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState } from 'react';
import { useTokenEconomyMining } from '@/hooks/useTokenEconomyMining';
import { 
  Coins,
  Zap,
  Users,
  TrendingUp,
  Activity,
  Award,
  Target,
  Clock,
  BarChart3,
  ArrowUpRight,
  Settings,
  ChevronRight,
  Star,
  Shield,
  Lock,
  Unlock,
  Plus,
  Gift,
  ListTodo,
  Crown,
  DollarSign,
  CheckCircle,
  PieChart,
  Pickaxe
} from 'lucide-react';
import { Button } from '../components/ui/button';
import { Badge } from '../components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../components/ui/tabs';
import { Progress } from '../components/ui/progress';
import { useLanguage } from '../context/LanguageContext';

// 收益趋势图表组件 - 使用真实数据
const EarningsChart: React.FC = () => {
  return (
    <div className="w-full h-full flex items-center justify-center text-gray-400">
      <p>暂无收益趋势数据</p>
    </div>
  );
};

// 代币经济机制数据

export function TokenEconomyMiningPage() {
  const { mechanisms, userStats, tasks, leaderboard, currentUser, isLoading, errors } = useTokenEconomyMining();
  const { isZh } = useLanguage();
  const [selectedTab, setSelectedTab] = useState('overview');

  // 加载状态处理
  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-center">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto mb-4"></div>
          <p className="text-gray-600">{isZh ? '加载中...' : 'Loading...'}</p>
        </div>
      </div>
    );
  }

  // 直接使用真实数据
  const displayMechanisms = mechanisms || [];
  const displayStats = userStats;
  const displayTasks = tasks || [];
  const displayLeaderboard = leaderboard || [];

  const getDifficultyColor = (difficulty: string) => {
    switch (difficulty) {
      case 'easy': return 'bg-green-100 text-green-700 border-green-200';
      case 'medium': return 'bg-yellow-100 text-yellow-700 border-yellow-200';
      case 'hard': return 'bg-red-100 text-red-700 border-red-200';
      default: return 'bg-gray-100 text-gray-700 border-gray-200';
    }
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'active': return 'bg-green-100 text-green-700';
      case 'locked': return 'bg-orange-100 text-orange-700';
      case 'completed': return 'bg-blue-100 text-blue-700';
      case 'in_progress': return 'bg-purple-100 text-purple-700';
      case 'available': return 'bg-gray-100 text-gray-700';
      default: return 'bg-gray-100 text-gray-700';
    }
  };

  return (
    <div className="min-h-screen bg-gray-50">
      {/* 头部区域 */}
      <div className="bg-gradient-to-br from-yellow-900 via-orange-900 to-red-800 text-white py-12 relative overflow-hidden">
        {/* 简化背景装饰 */}
        <div className="absolute inset-0 opacity-20">
          <div className="absolute top-0 left-1/4 w-96 h-96 bg-yellow-500/30 rounded-full blur-3xl"></div>
          <div className="absolute bottom-0 right-1/4 w-80 h-80 bg-orange-500/30 rounded-full blur-3xl"></div>
        </div>
        
        <div className="relative z-10 container mx-auto px-6">
          <div className="text-center">
            <div className="flex items-center justify-center mb-4">
              <div className="w-16 h-16 bg-gradient-to-br from-yellow-500 to-orange-600 rounded-xl flex items-center justify-center shadow-lg">
                <Pickaxe className="w-8 h-8 text-white" />
              </div>
              <div className="ml-4">
                <h1 className="text-4xl font-bold text-white">
                  {isZh ? '代币经济挖矿' : 'Token Economy Mining'}
                </h1>
                <p className="text-lg text-yellow-100 mt-1">
                  {isZh ? '多维度挖矿，构建生态价值' : 'Multi-dimensional Mining, Building Ecosystem Value'}
                </p>
              </div>
            </div>

            {/* 实时统计 */}
            <div className="flex items-center justify-center gap-6 text-yellow-100 text-sm">
              <div className="flex items-center gap-2">
                <div className="w-2 h-2 bg-yellow-400 rounded-full"></div>
                <span>${displayStats.totalEarned.toLocaleString()} {isZh ? '总收益' : 'Total Earnings'}</span>
              </div>
              <div className="flex items-center gap-2">
                <div className="w-2 h-2 bg-orange-400 rounded-full"></div>
                <span>{displayStats.totalStaked.toLocaleString()} AIZC {isZh ? '质押中' : 'Staked'}</span>
              </div>
              <div className="flex items-center gap-2">
                <div className="w-2 h-2 bg-red-400 rounded-full"></div>
                <span>#{displayStats.currentRank} {isZh ? '排名' : 'Ranking'}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div className="max-w-full mx-auto px-4 py-6">
        {/* 代币发行情况 */}
        <Card className="mb-8 border-0 shadow-xl bg-white -mt-8 relative z-10">
          <CardContent className="p-6">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <div className="bg-gradient-to-r from-green-50 to-emerald-50 rounded-xl p-6 border border-green-200">
                <div className="flex items-center justify-between mb-3">
                  <span className="text-sm font-semibold text-gray-600">
                    {isZh ? '总供应量' : 'Total Supply'}
                  </span>
                  <TrendingUp className="w-5 h-5 text-green-500" />
                </div>
                <div className="text-3xl font-black text-gray-900 mb-1">1,000,000,000</div>
                <div className="text-sm text-gray-500 font-medium">AIZC</div>
              </div>
              
              <div className="bg-gradient-to-r from-orange-50 to-amber-50 rounded-xl p-6 border border-orange-200">
                <div className="flex items-center justify-between mb-3">
                  <span className="text-sm font-semibold text-gray-600">
                    {isZh ? '已分配' : 'Allocated'}
                  </span>
                  <Activity className="w-5 h-5 text-orange-500" />
                </div>
                <div className="text-3xl font-black text-gray-900 mb-1">280,150,000</div>
                <div className="text-sm text-gray-500 font-medium">AIZC (28.02%)</div>
              </div>
              
              <div className="bg-gradient-to-r from-purple-50 to-pink-50 rounded-xl p-6 border border-purple-200">
                <div className="flex items-center justify-between mb-3">
                  <span className="text-sm font-semibold text-gray-600">
                    {isZh ? '流通供应' : 'Circulating Supply'}
                  </span>
                  <Award className="w-5 h-5 text-purple-500" />
                </div>
                <div className="text-3xl font-black text-gray-900 mb-1">150,000,000</div>
                <div className="text-sm text-gray-500 font-medium">AIZC (15%)</div>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 统计卡片 */}
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
          <Card className="border-0 shadow-lg bg-white hover:shadow-xl transition-shadow duration-200">
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <div className="flex items-center space-x-2 mb-2">
                    <DollarSign className="w-5 h-5 text-green-600" />
                    <p className="text-sm font-semibold text-gray-600">
                      {isZh ? '总收益' : 'Total Earnings'}
                    </p>
                  </div>
                  <p className="text-3xl font-black text-green-600 mb-1">
                    ${displayStats.totalEarned.toLocaleString()}
                  </p>
                  <p className="text-xs text-gray-500 font-medium">
                    {isZh ? '累计挖矿收益' : 'Cumulative Mining Earnings'}
                  </p>
                </div>
                <div className="w-16 h-16 bg-gradient-to-br from-green-100 to-green-200 rounded-2xl flex items-center justify-center shadow-lg">
                  <TrendingUp className="w-8 h-8 text-green-600" />
                </div>
              </div>
              <div className="mt-4 flex items-center text-sm text-green-600">
                <ArrowUpRight className="w-4 h-4 mr-1" />
                +12.5% {isZh ? '本月' : 'this month'}
              </div>
            </CardContent>
          </Card>

          <Card className="border-0 shadow-lg bg-white hover:shadow-xl transition-shadow duration-200">
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <div className="flex items-center space-x-2 mb-2">
                    <Lock className="w-5 h-5 text-blue-600" />
                    <p className="text-sm font-semibold text-gray-600">
                      {isZh ? '质押代币' : 'Staked Tokens'}
                    </p>
                  </div>
                  <p className="text-3xl font-black text-blue-600 mb-1">
                    {displayStats.totalStaked.toLocaleString()} AIZC
                  </p>
                  <p className="text-xs text-gray-500 font-medium">
                    {isZh ? '锁定挖矿代币' : 'Locked Mining Tokens'}
                  </p>
                </div>
                <div className="w-16 h-16 bg-gradient-to-br from-blue-100 to-blue-200 rounded-2xl flex items-center justify-center shadow-lg">
                  <Lock className="w-8 h-8 text-blue-600" />
                </div>
              </div>
              <div className="mt-4 flex items-center text-sm text-blue-600">
                <Activity className="w-4 h-4 mr-1" />
                {isZh ? '年化收益 8.5%' : '8.5% APY'}
              </div>
            </CardContent>
          </Card>

          <Card className="border-0 shadow-lg bg-white hover:shadow-xl transition-shadow duration-200">
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <div className="flex items-center space-x-2 mb-2">
                    <Star className="w-5 h-5 text-purple-600" />
                    <p className="text-sm font-semibold text-gray-600">
                      {isZh ? '活跃奖励' : 'Active Rewards'}
                    </p>
                  </div>
                  <p className="text-3xl font-black text-purple-600 mb-1">
                    {displayStats.activeRewards}
                  </p>
                  <p className="text-xs text-gray-500 font-medium">
                    {isZh ? '进行中奖励' : 'Active Rewards'}
                  </p>
                </div>
                <div className="w-16 h-16 bg-gradient-to-br from-purple-100 to-purple-200 rounded-2xl flex items-center justify-center shadow-lg">
                  <Award className="w-8 h-8 text-purple-600" />
                </div>
              </div>
              <div className="mt-4 flex items-center text-sm text-purple-600">
                <Star className="w-4 h-4 mr-1" />
                {isZh ? '排名 #' : 'Rank #'}{displayStats.currentRank}
              </div>
            </CardContent>
          </Card>

          <Card className="border-0 shadow-lg bg-white hover:shadow-xl transition-shadow duration-200">
            <CardContent className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <div className="flex items-center space-x-2 mb-2">
                    <CheckCircle className="w-5 h-5 text-orange-600" />
                    <p className="text-sm font-semibold text-gray-600">
                      {isZh ? '完成任务' : 'Completed Tasks'}
                    </p>
                  </div>
                  <p className="text-3xl font-black text-orange-600 mb-1">
                    {displayStats.completedTasks}
                  </p>
                  <p className="text-xs text-gray-500 font-medium">
                    {isZh ? '已完成任务数' : 'Completed Tasks'}
                  </p>
                </div>
                <div className="w-16 h-16 bg-gradient-to-br from-orange-100 to-orange-200 rounded-2xl flex items-center justify-center shadow-lg">
                  <Target className="w-8 h-8 text-orange-600" />
                </div>
              </div>
              <div className="mt-4 flex items-center text-sm text-orange-600">
                <BarChart3 className="w-4 h-4 mr-1" />
                {isZh ? '完成率 85%' : '85% completion rate'}
              </div>
            </CardContent>
          </Card>
        </div>

        {/* 主要内容区域 */}
        <Tabs value={selectedTab} onValueChange={setSelectedTab} className="space-y-6">
          <TabsList className="grid w-full grid-cols-4 bg-white shadow-lg rounded-2xl p-1">
            <TabsTrigger 
              value="overview" 
              className="flex items-center gap-2 px-6 py-3 rounded-xl data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-indigo-600 data-[state=active]:text-white data-[state=active]:shadow-lg"
            >
              <BarChart3 className="w-4 h-4" />
              {isZh ? '概览' : 'Overview'}
            </TabsTrigger>
            <TabsTrigger 
              value="mechanisms" 
              className="flex items-center gap-2 px-6 py-3 rounded-xl data-[state=active]:bg-gradient-to-r data-[state=active]:from-green-500 data-[state=active]:to-emerald-600 data-[state=active]:text-white data-[state=active]:shadow-lg"
            >
              <Gift className="w-4 h-4" />
              {isZh ? '奖励机制' : 'Reward Mechanisms'}
            </TabsTrigger>
            <TabsTrigger 
              value="tasks" 
              className="flex items-center gap-2 px-6 py-3 rounded-xl data-[state=active]:bg-gradient-to-r data-[state=active]:from-orange-500 data-[state=active]:to-red-600 data-[state=active]:text-white data-[state=active]:shadow-lg"
            >
              <ListTodo className="w-4 h-4" />
              {isZh ? '任务中心' : 'Task Center'}
            </TabsTrigger>
            <TabsTrigger 
              value="leaderboard" 
              className="flex items-center gap-2 px-6 py-3 rounded-xl data-[state=active]:bg-gradient-to-r data-[state=active]:from-purple-500 data-[state=active]:to-pink-600 data-[state=active]:text-white data-[state=active]:shadow-lg"
            >
              <Crown className="w-4 h-4" />
              {isZh ? '排行榜' : 'Leaderboard'}
            </TabsTrigger>
          </TabsList>

          {/* 概览标签页 */}
          <TabsContent value="overview" className="space-y-6">
            <div className="grid grid-cols-1 xl:grid-cols-3 gap-6">
              {/* 左侧：奖励机制概览 */}
              <div className="xl:col-span-2">
                <Card>
                  <CardContent className="pt-6">
                    <div className="mb-4">
                      <div className="flex items-center space-x-2 mb-2">
                        <Gift className="w-5 h-5 text-blue-600" />
                        <h3 className="text-lg font-semibold text-gray-900">
                          {isZh ? '奖励机制概览' : 'Reward Mechanisms Overview'}
                        </h3>
                      </div>
                      <p className="text-sm text-gray-600">
                        {isZh ? '各机制的收益分布' : 'Earnings distribution by mechanism'}
                      </p>
                    </div>
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                    {displayMechanisms.map((mechanism) => {
                      const Icon = mechanism.icon;
                      return (
                        <div key={mechanism.id} className="group relative overflow-hidden bg-white border-0 shadow-lg rounded-2xl p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300">
                          {/* 渐变背景条 */}
                          <div className={`absolute top-0 left-0 right-0 h-2 bg-gradient-to-r ${mechanism.color} rounded-t-2xl`} />
                          
                          <div className="flex items-start justify-between">
                            <div className="flex items-start space-x-4 flex-1">
                              <div className={`w-16 h-16 rounded-2xl bg-gradient-to-r ${mechanism.color} flex items-center justify-center shadow-xl group-hover:scale-110 transition-transform duration-300`}>
                                <Icon className="w-8 h-8 text-white" />
                              </div>
                              <div className="flex-1 min-w-0">
                                <h3 className="font-bold text-gray-900 text-lg mb-2 group-hover:text-blue-600 transition-colors">
                                  {isZh ? mechanism.title : mechanism.titleEn}
                                </h3>
                                <p className="text-sm text-gray-600 mb-3 line-clamp-2 leading-relaxed">
                                  {isZh ? mechanism.description : mechanism.descriptionEn}
                                </p>
                                <div className="flex items-center space-x-3">
                                  <span className="inline-flex items-center px-3 py-1 rounded-full text-xs font-bold bg-gradient-to-r from-blue-100 to-indigo-100 text-blue-800 shadow-md">
                                    {mechanism.percentage}% {isZh ? '分配' : 'allocation'}
                                  </span>
                                  <span className="inline-flex items-center px-3 py-1 rounded-full text-xs font-bold bg-gradient-to-r from-green-100 to-emerald-100 text-green-800 shadow-md">
                                    {isZh ? '活跃' : 'Active'}
                                  </span>
                                </div>
                              </div>
                            </div>
                            
                            <div className="text-right ml-4">
                              <div className="text-2xl font-black text-gray-900 mb-1">
                                ${(mechanism.currentReward || 0).toLocaleString()}
                              </div>
                              <div className="text-sm text-gray-500 mb-3 font-medium">
                                {isZh ? '已获得' : 'earned'}
                              </div>
                              <div className="w-20 bg-gray-200 rounded-full h-3 mb-2">
                                <div
                                  className={`h-3 rounded-full bg-gradient-to-r ${mechanism.color} shadow-lg`}
                                  style={{
                                    width: `${((mechanism.currentReward || 0) / (mechanism.totalReward || 1)) * 100}%`
                                  }}
                                />
                              </div>
                              <div className="text-xs text-gray-500 font-medium">
                                ${(mechanism.totalReward || 0).toLocaleString()} {isZh ? '总计' : 'total'}
                              </div>
                            </div>
                          </div>
                        </div>
                      );
                    })}
                    </div>
                  </CardContent>
                </Card>
              </div>

              {/* 右侧：收益趋势和最近活动 */}
              <div className="xl:col-span-1 space-y-6">
                {/* 收益趋势图 */}
                <Card>
                  <CardContent className="pt-6">
                    <div className="mb-4">
                      <div className="flex items-center space-x-2 mb-2">
                        <BarChart3 className="w-5 h-5 text-green-600" />
                        <h3 className="text-lg font-semibold text-gray-900">
                          {isZh ? '收益趋势' : 'Earnings Trend'}
                        </h3>
                      </div>
                      <p className="text-sm text-gray-600">
                        {isZh ? '过去30天的收益变化' : 'Earnings changes over the past 30 days'}
                      </p>
                    </div>
                    <div className="h-48 bg-gradient-to-br from-blue-50 to-purple-50 rounded-lg p-3">
                      <EarningsChart />
                    </div>
                  </CardContent>
                </Card>

                {/* 最近活动 */}
                <Card>
                  <CardContent className="pt-6">
                    <div className="mb-4">
                      <div className="flex items-center space-x-2 mb-2">
                        <Activity className="w-5 h-5 text-purple-600" />
                        <h3 className="text-lg font-semibold text-gray-900">
                          {isZh ? '最近活动' : 'Recent Activity'}
                        </h3>
                      </div>
                      <p className="text-sm text-gray-600">
                        {isZh ? '您的最近操作记录' : 'Your recent activity records'}
                      </p>
                    </div>
                    <div className="space-y-3">
                      {[
                        { action: 'completed_task', task: '智能合约开发', reward: 500, time: '2小时前' },
                        { action: 'staked_tokens', amount: 1000, time: '5小时前' },
                        { action: 'earned_reward', mechanism: '协作贡献', reward: 200, time: '1天前' },
                        { action: 'level_up', level: 5, time: '2天前' }
                      ].map((activity, index) => (
                        <div key={index} className="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg hover:bg-gray-100 transition-colors">
                          <div className="w-8 h-8 bg-blue-100 rounded-full flex items-center justify-center">
                            <Award className="w-4 h-4 text-blue-600" />
                          </div>
                          <div className="flex-1 min-w-0">
                            <p className="text-sm font-medium text-gray-900 truncate">
                              {activity.action === 'completed_task' && (isZh ? `完成任务: ${activity.task}` : `Completed task: ${activity.task}`)}
                              {activity.action === 'staked_tokens' && (isZh ? `质押 ${activity.amount} AIZC代币` : `Staked ${activity.amount} AIZC tokens`)}
                              {activity.action === 'earned_reward' && (isZh ? `获得${activity.mechanism}奖励` : `Earned ${activity.mechanism} reward`)}
                              {activity.action === 'level_up' && (isZh ? `升级到等级 ${activity.level}` : `Level up to ${activity.level}`)}
                            </p>
                            <p className="text-xs text-gray-500">{activity.time}</p>
                          </div>
                          {activity.reward && (
                            <div className="text-sm font-semibold text-green-600">
                              +${activity.reward}
                            </div>
                          )}
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </Card>
              </div>
            </div>
          </TabsContent>

          {/* 奖励机制标签页 */}
          <TabsContent value="mechanisms" className="space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
              {displayMechanisms.map((mechanism) => {
                const Icon = mechanism.icon;
                return (
                  <Card key={mechanism.id} className="relative overflow-hidden">
                    <div className={`absolute top-0 left-0 right-0 h-1 bg-gradient-to-r ${mechanism.color}`} />
                    <CardContent className="pt-6">
                      <div className="flex items-center justify-between mb-4">
                        <div className="flex items-center space-x-3">
                          <div className={`w-12 h-12 rounded-lg bg-gradient-to-r ${mechanism.color} flex items-center justify-center`}>
                            <Icon className="w-6 h-6 text-white" />
                          </div>
                          <div>
                            <h3 className="text-lg font-semibold">
                              {isZh ? mechanism.title : mechanism.titleEn}
                            </h3>
                            <p className="text-sm text-gray-600">
                              {mechanism.percentage}% {isZh ? '分配' : 'allocation'}
                            </p>
                          </div>
                        </div>
                        <Badge className={getStatusColor(mechanism.status)}>
                          {mechanism.status === 'active' && (isZh ? '活跃' : 'Active')}
                          {mechanism.status === 'locked' && (isZh ? '锁定' : 'Locked')}
                        </Badge>
                      </div>
                      <p className="text-gray-600 mb-4">
                        {isZh ? mechanism.description : mechanism.descriptionEn}
                      </p>
                      
                      <div className="space-y-4">
                        <div>
                          <div className="flex justify-between text-sm mb-2">
                            <span className="text-gray-600">
                              {isZh ? '当前收益' : 'Current Earnings'}
                            </span>
                            <span className="font-semibold">
                              ${(mechanism.currentReward || 0).toLocaleString()} / ${(mechanism.totalReward || 0).toLocaleString()}
                            </span>
                          </div>
                          <Progress
                            value={mechanism.totalReward ? ((mechanism.currentReward || 0) / mechanism.totalReward) * 100 : 0}
                            className="h-2"
                          />
                        </div>

                        <div>
                          <h4 className="font-medium text-gray-900 mb-2">
                            {isZh ? '获得条件' : 'Requirements'}
                          </h4>
                          <ul className="space-y-1">
                            {(isZh ? mechanism.requirements : mechanism.requirementsEn).map((req, index) => (
                              <li key={index} className="flex items-center text-sm text-gray-600">
                                <ChevronRight className="w-4 h-4 mr-2 text-gray-400" />
                                {req}
                              </li>
                            ))}
                          </ul>
                        </div>

                        <Button 
                          className={`w-full bg-gradient-to-r ${mechanism.color} hover:opacity-90`}
                          disabled={mechanism.status === 'locked'}
                        >
                          {mechanism.status === 'locked' ? (
                            <>
                              <Lock className="w-4 h-4 mr-2" />
                              {isZh ? '需要解锁' : 'Requires Unlock'}
                            </>
                          ) : (
                            <>
                              <Zap className="w-4 h-4 mr-2" />
                              {isZh ? '开始挖矿' : 'Start Mining'}
                            </>
                          )}
                        </Button>
                      </div>
                    </CardContent>
                  </Card>
                );
              })}
            </div>
          </TabsContent>

          {/* 任务中心标签页 */}
          <TabsContent value="tasks" className="space-y-6">
            <div className="mb-6">
              <div className="flex items-center space-x-2 mb-2">
                <ListTodo className="w-6 h-6 text-orange-600" />
                <h2 className="text-xl font-bold text-gray-900">
                  {isZh ? '任务中心' : 'Task Center'}
                </h2>
              </div>
              <p className="text-gray-600">
                {isZh ? '完成各种任务获得代币奖励' : 'Complete various tasks to earn token rewards'}
              </p>
            </div>
            <div className="grid grid-cols-1 xl:grid-cols-4 gap-6">
              <div className="xl:col-span-3">
                <Card>
                  <CardContent className="pt-6">
                    <div className="space-y-4">
                      {displayTasks.map((task) => (
                        <div key={task.id} className="border-0 shadow-lg rounded-2xl p-6 hover:shadow-2xl hover:scale-105 transition-all duration-300 bg-white group">
                          <div className="flex items-start justify-between mb-4">
                            <div className="flex-1">
                              <h3 className="font-bold text-gray-900 text-lg mb-2 group-hover:text-blue-600 transition-colors">
                                {isZh ? task.title : task.titleEn}
                              </h3>
                              <p className="text-sm text-gray-600 mb-3 leading-relaxed">
                                {isZh ? task.description : task.descriptionEn}
                              </p>
                              <div className="flex items-center space-x-3">
                                <Badge className={`${getDifficultyColor(task.difficulty)} px-3 py-1 rounded-full font-bold shadow-md`}>
                                  {task.difficulty === 'easy' && (isZh ? '简单' : 'Easy')}
                                  {task.difficulty === 'medium' && (isZh ? '中等' : 'Medium')}
                                  {task.difficulty === 'hard' && (isZh ? '困难' : 'Hard')}
                                </Badge>
                                <Badge className={`${getStatusColor(task.status)} px-3 py-1 rounded-full font-bold shadow-md`}>
                                  {task.status === 'in_progress' && (isZh ? '进行中' : 'In Progress')}
                                  {task.status === 'available' && (isZh ? '可用' : 'Available')}
                                  {task.status === 'completed' && (isZh ? '已完成' : 'Completed')}
                                </Badge>
                              </div>
                            </div>
                            <div className="text-right ml-4">
                              <p className="text-2xl font-black text-green-600 mb-1">
                                +${task.reward}
                              </p>
                              <p className="text-xs text-gray-500 font-medium">
                                {isZh ? '奖励' : 'Reward'}
                              </p>
                            </div>
                          </div>
                          
                          {task.status === 'in_progress' && (
                            <div className="mb-4 p-4 bg-blue-50 rounded-xl">
                              <div className="flex justify-between text-sm mb-2">
                                <span className="text-gray-600 font-medium">
                                  {isZh ? '进度' : 'Progress'}
                                </span>
                                <span className="font-bold text-blue-600">{task.progress}%</span>
                              </div>
                              <Progress value={task.progress} className="h-3" />
                            </div>
                          )}

                          <div className="flex items-center justify-between">
                            <div className="flex items-center text-sm text-gray-500">
                              <Clock className="w-4 h-4 mr-2" />
                              <span className="font-medium">{isZh ? '截止' : 'Deadline'}: {task.deadline}</span>
                            </div>
                            <Button 
                              size="sm" 
                              disabled={task.status === 'completed'}
                              className="ml-2 px-6 py-2 rounded-xl font-bold shadow-lg hover:shadow-xl transition-all duration-200"
                            >
                              {task.status === 'completed' && (isZh ? '已完成' : 'Completed')}
                              {task.status === 'in_progress' && (isZh ? '继续' : 'Continue')}
                              {task.status === 'available' && (isZh ? '开始' : 'Start')}
                            </Button>
                          </div>
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </Card>
              </div>

              <div className="space-y-6">
                {/* 任务统计 */}
                <Card>
                  <CardHeader>
                    <CardTitle className="text-lg">
                      {isZh ? '任务统计' : 'Task Statistics'}
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-4">
                      <div className="flex justify-between">
                        <span className="text-gray-600">
                          {isZh ? '总任务' : 'Total Tasks'}
                        </span>
                        <span className="font-semibold">24</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-gray-600">
                          {isZh ? '已完成' : 'Completed'}
                        </span>
                        <span className="font-semibold text-green-600">18</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-gray-600">
                          {isZh ? '进行中' : 'In Progress'}
                        </span>
                        <span className="font-semibold text-blue-600">3</span>
                      </div>
                      <div className="flex justify-between">
                        <span className="text-gray-600">
                          {isZh ? '可用' : 'Available'}
                        </span>
                        <span className="font-semibold text-gray-600">3</span>
                      </div>
                    </div>
                  </CardContent>
                </Card>

                {/* 快速操作 */}
                <Card>
                  <CardHeader>
                    <CardTitle className="text-lg">
                      {isZh ? '快速操作' : 'Quick Actions'}
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-3">
                      <Button className="w-full justify-start" variant="outline">
                        <Target className="w-4 h-4 mr-2" />
                        {isZh ? '查看所有任务' : 'View All Tasks'}
                      </Button>
                      <Button className="w-full justify-start" variant="outline">
                        <Award className="w-4 h-4 mr-2" />
                        {isZh ? '领取奖励' : 'Claim Rewards'}
                      </Button>
                      <Button className="w-full justify-start" variant="outline">
                        <Settings className="w-4 h-4 mr-2" />
                        {isZh ? '任务设置' : 'Task Settings'}
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              </div>
            </div>
          </TabsContent>

          {/* 排行榜标签页 */}
          <TabsContent value="leaderboard" className="space-y-6">
            <div className="mb-6">
              <div className="flex items-center space-x-2 mb-2">
                <Crown className="w-6 h-6 text-yellow-600" />
                <h2 className="text-xl font-bold text-gray-900">
                  {isZh ? '排行榜' : 'Leaderboard'}
                </h2>
              </div>
              <p className="text-gray-600">
                {isZh ? '查看挖矿收益排行榜' : 'View mining earnings leaderboard'}
              </p>
            </div>
            <div className="grid grid-cols-1 xl:grid-cols-4 gap-6">
              <div className="xl:col-span-3">
                <Card>
                  <CardContent className="pt-6">
                    <div className="space-y-4">
                      {displayLeaderboard.map((user) => (
                        <div 
                          key={user.rank} 
                          className={`flex items-center justify-between p-6 rounded-2xl border-0 shadow-lg hover:shadow-2xl hover:scale-105 transition-all duration-300 ${
                            user.isCurrentUser ? 'bg-gradient-to-r from-blue-50 to-indigo-50 border-2 border-blue-200' : 'bg-white'
                          }`}
                        >
                          <div className="flex items-center space-x-4">
                            <div className={`w-12 h-12 rounded-2xl flex items-center justify-center font-black text-lg shadow-lg ${
                              user.rank <= 3 ? 'bg-gradient-to-r from-yellow-400 to-orange-500 text-white' : 'bg-gradient-to-r from-gray-200 to-gray-300 text-gray-700'
                            }`}>
                              {user.rank <= 3 ? '🏆' : user.rank}
                            </div>
                            <div className="flex items-center space-x-4">
                              <div className="text-3xl">{user.avatar}</div>
                              <div>
                                <p className={`font-bold text-lg ${user.isCurrentUser ? 'text-blue-900' : 'text-gray-900'}`}>
                                  {user.username}
                                  {user.isCurrentUser && (
                                    <Badge className="ml-3 bg-gradient-to-r from-blue-100 to-indigo-100 text-blue-800 px-3 py-1 rounded-full font-bold shadow-md">
                                      {isZh ? '你' : 'You'}
                                    </Badge>
                                  )}
                                </p>
                                <p className="text-sm text-gray-600 font-medium">
                                  {isZh ? '总收益' : 'Total Earnings'}: ${user.earnings.toLocaleString()}
                                </p>
                              </div>
                            </div>
                          </div>
                          <div className="text-right">
                            <p className="text-2xl font-black text-green-600 mb-2">
                              ${user.earnings.toLocaleString()}
                            </p>
                            {user.rank <= 3 && (
                              <Badge className="bg-gradient-to-r from-yellow-100 to-orange-100 text-orange-800 px-3 py-1 rounded-full font-bold shadow-md">
                                {isZh ? '顶级矿工' : 'Top Miner'}
                              </Badge>
                            )}
                          </div>
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </Card>
              </div>

              <div className="space-y-6">
                {/* 我的排名 */}
                <Card>
                  <CardHeader>
                    <CardTitle className="text-lg">
                      {isZh ? '我的排名' : 'My Ranking'}
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="text-center">
                      <div className="text-4xl font-bold text-blue-600 mb-2">
                        #{displayStats.currentRank}
                      </div>
                      <p className="text-gray-600 mb-4">
                        {isZh ? '在' : 'Out of'} {displayStats.totalUsers} {isZh ? '名用户中' : 'users'}
                      </p>
                      <div className="space-y-2">
                        <div className="flex justify-between text-sm">
                          <span className="text-gray-600">
                            {isZh ? '总收益' : 'Total Earnings'}
                          </span>
                          <span className="font-semibold">
                            ${displayStats.totalEarned.toLocaleString()}
                          </span>
                        </div>
                        <div className="flex justify-between text-sm">
                          <span className="text-gray-600">
                            {isZh ? '本周收益' : 'This Week'}
                          </span>
                          <span className="font-semibold text-green-600">
                            +${displayStats.weeklyEarnings.toLocaleString()}
                          </span>
                        </div>
                      </div>
                    </div>
                  </CardContent>
                </Card>

                {/* 成就系统 */}
                <Card>
                  <CardHeader>
                    <CardTitle className="text-lg">
                      {isZh ? '成就徽章' : 'Achievement Badges'}
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="grid grid-cols-2 gap-3">
                      {[
                        { name: '新手矿工', nameEn: 'Novice Miner', icon: '🥉', earned: true },
                        { name: '活跃用户', nameEn: 'Active User', icon: '⚡', earned: true },
                        { name: '任务大师', nameEn: 'Task Master', icon: '🎯', earned: true },
                        { name: '顶级矿工', nameEn: 'Top Miner', icon: '👑', earned: false },
                        { name: '协作专家', nameEn: 'Collaboration Expert', icon: '🤝', earned: false },
                        { name: '质押达人', nameEn: 'Staking Master', icon: '🔒', earned: false }
                      ].map((badge, index) => (
                        <div 
                          key={index} 
                          className={`p-3 rounded-lg text-center ${
                            badge.earned ? 'bg-green-50 border border-green-200' : 'bg-gray-50 border border-gray-200'
                          }`}
                        >
                          <div className="text-2xl mb-2">{badge.icon}</div>
                          <p className={`text-xs font-medium ${
                            badge.earned ? 'text-green-700' : 'text-gray-500'
                          }`}>
                            {isZh ? badge.name : badge.nameEn}
                          </p>
                          {badge.earned && (
                            <Badge className="mt-1 bg-green-100 text-green-700 text-xs">
                              {isZh ? '已获得' : 'Earned'}
                            </Badge>
                          )}
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </Card>

                {/* 质押管理 */}
                <Card>
                  <CardHeader>
                    <CardTitle className="text-lg">
                      {isZh ? '质押管理' : 'Staking Management'}
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-4">
                      <div className="flex justify-between items-center">
                        <span className="text-sm text-gray-600">
                          {isZh ? '当前质押' : 'Current Stake'}
                        </span>
                        <span className="font-semibold">
                          {displayStats.totalStaked.toLocaleString()} AIZC
                        </span>
                      </div>
                      <div className="flex justify-between items-center">
                        <span className="text-sm text-gray-600">
                          {isZh ? '年化收益' : 'APY'}
                        </span>
                        <span className="font-semibold text-green-600">8.5%</span>
                      </div>
                      <div className="flex justify-between items-center">
                        <span className="text-sm text-gray-600">
                          {isZh ? '解锁时间' : 'Unlock Time'}
                        </span>
                        <span className="font-semibold text-orange-600">15天</span>
                      </div>
                      <div className="space-y-2">
                        <Button className="w-full" size="sm">
                          <Plus className="w-4 h-4 mr-2" />
                          {isZh ? '增加质押' : 'Add Stake'}
                        </Button>
                        <Button className="w-full" variant="outline" size="sm" disabled>
                          <Unlock className="w-4 h-4 mr-2" />
                          {isZh ? '解锁质押' : 'Unlock Stake'}
                        </Button>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              </div>
            </div>
          </TabsContent>
        </Tabs>

        {/* 底部信息 */}
        <div className="mt-12 bg-white rounded-lg p-6 border">
          <div className="text-center">
            <div className="flex items-center justify-center space-x-2 mb-2">
              <PieChart className="w-5 h-5 text-blue-600" />
              <h3 className="text-lg font-semibold text-gray-900">
                {isZh ? '代币经济生态' : 'Token Economy Ecosystem'}
              </h3>
            </div>
            <p className="text-gray-600 mb-4">
              {isZh 
                ? '通过多种机制获得代币奖励，参与平台治理，享受生态红利' 
                : 'Earn token rewards through multiple mechanisms, participate in platform governance, and enjoy ecosystem benefits'
              }
            </p>
            <div className="flex justify-center space-x-6 text-sm text-gray-500">
              <div className="flex items-center">
                <Shield className="w-4 h-4 mr-1" />
                {isZh ? '安全透明' : 'Secure & Transparent'}
              </div>
              <div className="flex items-center">
                <Activity className="w-4 h-4 mr-1" />
                {isZh ? '实时更新' : 'Real-time Updates'}
              </div>
              <div className="flex items-center">
                <Award className="w-4 h-4 mr-1" />
                {isZh ? '公平奖励' : 'Fair Rewards'}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
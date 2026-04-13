import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useNavigationAdapter } from '@/packages/core/platform';
import { Trophy, TrendingUp, Clock, DollarSign, Star, Search, ChevronLeft, ChevronRight } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import { usePageVisible } from '../../../../hooks/usePageVisible';
import { getMinerLeaderboard, LeaderboardEntry } from '../api/minerReputationApi';

export function MinerLeaderboardPage() {
  const { isZh } = useLanguage();
  const isVisible = usePageVisible();
  const navigation = useNavigationAdapter();
  const [searchTerm, setSearchTerm] = useState('');
  const [currentPage, setCurrentPage] = useState(1);
  const [sortBy, setSortBy] = useState<'reputationScore' | 'successRate' | 'totalEarnings' | 'avgResponseTime'>('reputationScore');
  const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc');
  const itemsPerPage = 20;

  // 获取排行榜数据
  const { data: leaderboard = [], isLoading } = useQuery({
    queryKey: ['miner-leaderboard', currentPage],
    queryFn: () => getMinerLeaderboard({
      limit: 100, // 获取更多数据用于前端排序和筛选
      offset: 0
    }),
    enabled: isVisible,
    staleTime: 0, // 实时数据
    refetchInterval: 5000, // 每5秒自动刷新
  });

  // 筛选和排序
  const filteredAndSortedLeaderboard = leaderboard
    .filter(entry =>
      entry.walletAddress.toLowerCase().includes(searchTerm.toLowerCase()) ||
      entry.minerId.toLowerCase().includes(searchTerm.toLowerCase())
    )
    .sort((a, b) => {
      const multiplier = sortOrder === 'asc' ? 1 : -1;
      return (a[sortBy] - b[sortBy]) * multiplier;
    });

  // 分页
  const totalPages = Math.ceil(filteredAndSortedLeaderboard.length / itemsPerPage);
  const paginatedLeaderboard = filteredAndSortedLeaderboard.slice(
    (currentPage - 1) * itemsPerPage,
    currentPage * itemsPerPage
  );

  // 切换排序
  const handleSort = (field: typeof sortBy) => {
    if (sortBy === field) {
      setSortOrder(sortOrder === 'asc' ? 'desc' : 'asc');
    } else {
      setSortBy(field);
      setSortOrder('desc');
    }
  };

  // 获取排名徽章颜色
  const getRankBadgeColor = (rank: number) => {
    if (rank === 1) return 'bg-gradient-to-r from-yellow-400 to-yellow-600 text-white';
    if (rank === 2) return 'bg-gradient-to-r from-gray-300 to-gray-400 text-white';
    if (rank === 3) return 'bg-gradient-to-r from-orange-400 to-orange-600 text-white';
    return 'bg-slate-200 text-slate-700';
  };

  // 查看矿工详情
  const viewMinerDetails = (minerId: string) => {
    navigation.push(`/console/miner/reputation/${minerId}`);
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto mb-4"></div>
          <p className="text-slate-600">{isZh ? '加载中...' : 'Loading...'}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="w-full p-6 space-y-6">
      {/* 页面标题 */}
      <div>
        <h1 className="text-3xl font-bold text-slate-900 mb-2">
          {isZh ? '矿工排行榜' : 'Miner Leaderboard'}
        </h1>
        <p className="text-slate-600">
          {isZh ? '查看表现最佳的矿工排名' : 'View top performing miners'}
        </p>
      </div>

      {/* 统计概览 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <Card className="bg-gradient-to-br from-yellow-500 to-yellow-600 text-white">
          <CardContent className="p-6">
            <div className="flex items-center justify-between mb-2">
              <Trophy className="w-8 h-8 opacity-80" />
              <Badge variant="secondary" className="bg-white/20 text-white">
                {isZh ? '顶级矿工' : 'Top Miner'}
              </Badge>
            </div>
            <div className="text-2xl font-bold truncate">
              {leaderboard[0]?.walletAddress.substring(0, 10)}...
            </div>
            <div className="text-sm opacity-90">
              {isZh ? '声誉分数' : 'Reputation'}: {leaderboard[0]?.reputationScore.toFixed(1)}
            </div>
          </CardContent>
        </Card>

        <Card className="bg-gradient-to-br from-blue-500 to-blue-600 text-white">
          <CardContent className="p-6">
            <div className="flex items-center justify-between mb-2">
              <TrendingUp className="w-8 h-8 opacity-80" />
              <Badge variant="secondary" className="bg-white/20 text-white">
                {isZh ? '平均成功率' : 'Avg Success Rate'}
              </Badge>
            </div>
            <div className="text-3xl font-bold">
              {leaderboard.length > 0
                ? (leaderboard.reduce((acc, m) => acc + m.successRate, 0) / leaderboard.length).toFixed(1)
                : 0}%
            </div>
            <div className="text-sm opacity-90">{isZh ? '所有矿工' : 'All Miners'}</div>
          </CardContent>
        </Card>

        <Card className="bg-gradient-to-br from-green-500 to-green-600 text-white">
          <CardContent className="p-6">
            <div className="flex items-center justify-between mb-2">
              <DollarSign className="w-8 h-8 opacity-80" />
              <Badge variant="secondary" className="bg-white/20 text-white">
                {isZh ? '总收益' : 'Total Earnings'}
              </Badge>
            </div>
            <div className="text-3xl font-bold">
              ${leaderboard.length > 0
                ? (leaderboard.reduce((acc, m) => acc + m.totalEarnings, 0) / 1000).toFixed(1)
                : 0}K
            </div>
            <div className="text-sm opacity-90">{isZh ? '全网收益' : 'Network Total'}</div>
          </CardContent>
        </Card>

        <Card className="bg-gradient-to-br from-purple-500 to-purple-600 text-white">
          <CardContent className="p-6">
            <div className="flex items-center justify-between mb-2">
              <Clock className="w-8 h-8 opacity-80" />
              <Badge variant="secondary" className="bg-white/20 text-white">
                {isZh ? '平均响应' : 'Avg Response'}
              </Badge>
            </div>
            <div className="text-3xl font-bold">
              {leaderboard.length > 0
                ? (leaderboard.reduce((acc, m) => acc + m.avgResponseTime, 0) / leaderboard.length).toFixed(0)
                : 0}ms
            </div>
            <div className="text-sm opacity-90">{isZh ? '所有矿工' : 'All Miners'}</div>
          </CardContent>
        </Card>
      </div>

      {/* 搜索和筛选 */}
      <Card>
        <CardContent className="p-6">
          <div className="flex items-center gap-4">
            <div className="flex-1 relative">
              <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-400 w-5 h-5" />
              <input
                type="text"
                placeholder={isZh ? '搜索矿工ID或钱包地址...' : 'Search by miner ID or wallet address...'}
                value={searchTerm}
                onChange={(e) => {
                  setSearchTerm(e.target.value);
                  setCurrentPage(1); // 重置到第一页
                }}
                className="w-full pl-10 pr-4 py-2 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div className="flex items-center gap-2">
              <span className="text-sm text-slate-600">{isZh ? '排序方式' : 'Sort by'}:</span>
              <Button
                size="sm"
                variant={sortBy === 'reputationScore' ? 'default' : 'outline'}
                onClick={() => handleSort('reputationScore')}
              >
                {isZh ? '声誉' : 'Reputation'}
              </Button>
              <Button
                size="sm"
                variant={sortBy === 'successRate' ? 'default' : 'outline'}
                onClick={() => handleSort('successRate')}
              >
                {isZh ? '成功率' : 'Success Rate'}
              </Button>
              <Button
                size="sm"
                variant={sortBy === 'totalEarnings' ? 'default' : 'outline'}
                onClick={() => handleSort('totalEarnings')}
              >
                {isZh ? '收益' : 'Earnings'}
              </Button>
              <Button
                size="sm"
                variant={sortBy === 'avgResponseTime' ? 'default' : 'outline'}
                onClick={() => handleSort('avgResponseTime')}
              >
                {isZh ? '响应' : 'Response'}
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 排行榜表格 */}
      <Card>
        <CardHeader>
          <CardTitle>
            {isZh ? '矿工排名' : 'Miner Rankings'} ({filteredAndSortedLeaderboard.length})
          </CardTitle>
        </CardHeader>
        <CardContent>
          {paginatedLeaderboard.length === 0 ? (
            <div className="text-center py-12">
              <p className="text-slate-600">{isZh ? '未找到矿工' : 'No miners found'}</p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-slate-200">
                    <th className="text-left py-3 px-4 text-sm font-semibold text-slate-600">
                      {isZh ? '排名' : 'Rank'}
                    </th>
                    <th className="text-left py-3 px-4 text-sm font-semibold text-slate-600">
                      {isZh ? '矿工' : 'Miner'}
                    </th>
                    <th className="text-center py-3 px-4 text-sm font-semibold text-slate-600">
                      {isZh ? '声誉分数' : 'Reputation'}
                    </th>
                    <th className="text-center py-3 px-4 text-sm font-semibold text-slate-600">
                      {isZh ? '成功率' : 'Success Rate'}
                    </th>
                    <th className="text-center py-3 px-4 text-sm font-semibold text-slate-600">
                      {isZh ? '响应时间' : 'Response Time'}
                    </th>
                    <th className="text-center py-3 px-4 text-sm font-semibold text-slate-600">
                      {isZh ? '在线率' : 'Uptime'}
                    </th>
                    <th className="text-center py-3 px-4 text-sm font-semibold text-slate-600">
                      {isZh ? '总收益' : 'Earnings'}
                    </th>
                    <th className="text-center py-3 px-4 text-sm font-semibold text-slate-600">
                      {isZh ? '评分' : 'Rating'}
                    </th>
                    <th className="text-center py-3 px-4 text-sm font-semibold text-slate-600">
                      {isZh ? '操作' : 'Actions'}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {paginatedLeaderboard.map((entry, index) => (
                    <tr
                      key={entry.minerId}
                      className="border-b border-slate-100 hover:bg-slate-50 transition-colors cursor-pointer"
                      onClick={() => viewMinerDetails(entry.minerId)}
                    >
                      <td className="py-4 px-4">
                        <Badge className={getRankBadgeColor(entry.rank)}>
                          {entry.rank <= 3 && <Trophy className="w-3 h-3 mr-1" />}
                          #{entry.rank}
                        </Badge>
                      </td>
                      <td className="py-4 px-4">
                        <div>
                          <div className="font-mono text-sm font-semibold text-slate-900">
                            {entry.walletAddress.substring(0, 12)}...
                          </div>
                          <div className="text-xs text-slate-600">
                            ID: {entry.minerId}
                          </div>
                        </div>
                      </td>
                      <td className="py-4 px-4 text-center">
                        <div className="font-bold text-blue-600">{entry.reputationScore.toFixed(1)}</div>
                        <div className="text-xs text-slate-600">{isZh ? '总分100' : 'out of 100'}</div>
                      </td>
                      <td className="py-4 px-4 text-center">
                        <div className="font-semibold text-green-600">{entry.successRate.toFixed(1)}%</div>
                        <div className="text-xs text-slate-600">
                          {entry.totalRequests.toLocaleString()} {isZh ? '请求' : 'requests'}
                        </div>
                      </td>
                      <td className="py-4 px-4 text-center">
                        <div className="font-semibold text-slate-900">{entry.avgResponseTime.toFixed(0)}ms</div>
                      </td>
                      <td className="py-4 px-4 text-center">
                        <div className="font-semibold text-slate-900">{entry.uptimePercentage.toFixed(1)}%</div>
                      </td>
                      <td className="py-4 px-4 text-center">
                        <div className="font-semibold text-slate-900">${entry.totalEarnings.toFixed(2)}</div>
                      </td>
                      <td className="py-4 px-4 text-center">
                        <div className="flex items-center justify-center gap-1">
                          <Star className="w-4 h-4 fill-yellow-400 text-yellow-400" />
                          <span className="font-semibold text-slate-900">{entry.avgRating.toFixed(1)}</span>
                          <span className="text-xs text-slate-600">({entry.reviewCount})</span>
                        </div>
                      </td>
                      <td className="py-4 px-4 text-center">
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={(e) => {
                            e.stopPropagation();
                            viewMinerDetails(entry.minerId);
                          }}
                        >
                          {isZh ? '查看' : 'View'}
                        </Button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>

      {/* 分页控制 */}
      {totalPages > 1 && (
        <div className="flex items-center justify-center gap-2">
          <Button
            size="sm"
            variant="outline"
            onClick={() => setCurrentPage(Math.max(1, currentPage - 1))}
            disabled={currentPage === 1}
          >
            <ChevronLeft className="w-4 h-4 mr-1" />
            {isZh ? '上一页' : 'Previous'}
          </Button>
          <div className="flex items-center gap-1">
            {Array.from({ length: Math.min(5, totalPages) }, (_, i) => {
              let pageNum;
              if (totalPages <= 5) {
                pageNum = i + 1;
              } else if (currentPage <= 3) {
                pageNum = i + 1;
              } else if (currentPage >= totalPages - 2) {
                pageNum = totalPages - 4 + i;
              } else {
                pageNum = currentPage - 2 + i;
              }
              return (
                <Button
                  key={pageNum}
                  size="sm"
                  variant={currentPage === pageNum ? 'default' : 'outline'}
                  onClick={() => setCurrentPage(pageNum)}
                >
                  {pageNum}
                </Button>
              );
            })}
          </div>
          <Button
            size="sm"
            variant="outline"
            onClick={() => setCurrentPage(Math.min(totalPages, currentPage + 1))}
            disabled={currentPage === totalPages}
          >
            {isZh ? '下一页' : 'Next'}
            <ChevronRight className="w-4 h-4 ml-1" />
          </Button>
        </div>
      )}
    </div>
  );
}

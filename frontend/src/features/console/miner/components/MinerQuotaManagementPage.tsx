import { useQuery } from '@tanstack/react-query';
import { useLanguage } from '../../../../context/LanguageContext';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Badge } from '../../../../components/ui/badge';
import {
  Zap,
  TrendingUp,
  AlertTriangle,
  CheckCircle,
  Clock,
  BarChart3
} from 'lucide-react';
import { getQuotaInfo, getQuotaUsage, QuotaInfo } from '../api/minerConfigApi';
import { getUserInfo } from '../api/cliproxyApiClient';

export function MinerQuotaManagementPage() {
  const { isZh } = useLanguage();

  const { data: quotaInfo } = useQuery({
    queryKey: ['miner-quota'],
    queryFn: getQuotaInfo,
  });

  const { data: userInfo } = useQuery({
    queryKey: ['cliproxy-user-info'],
    queryFn: getUserInfo,
  });

  const { data: usageHistory = [] } = useQuery({
    queryKey: ['quota-usage', 7],
    queryFn: () => getQuotaUsage(7),
  });

  const quota: QuotaInfo = quotaInfo || {
    total: userInfo?.user?.quota || 0,
    used: userInfo?.user?.usedQuota || 0,
    remaining: (userInfo?.user?.quota || 0) - (userInfo?.user?.usedQuota || 0),
    percentage: userInfo?.user?.quota ? ((userInfo.user.usedQuota / userInfo.user.quota) * 100) : 0,
  };

  const getStatusColor = (percentage: number) => {
    if (percentage >= 90) return 'text-red-600 bg-red-50 border-red-200';
    if (percentage >= 70) return 'text-yellow-600 bg-yellow-50 border-yellow-200';
    return 'text-green-600 bg-green-50 border-green-200';
  };

  const getStatusIcon = (percentage: number) => {
    if (percentage >= 90) return <AlertTriangle className="w-5 h-5" />;
    if (percentage >= 70) return <Clock className="w-5 h-5" />;
    return <CheckCircle className="w-5 h-5" />;
  };

  const getStatusText = (percentage: number) => {
    if (percentage >= 90) return isZh ? '配额即将耗尽' : 'Quota Almost Depleted';
    if (percentage >= 70) return isZh ? '配额使用较高' : 'High Usage';
    return isZh ? '配额充足' : 'Quota Available';
  };

  return (
    <div className="w-full min-h-screen bg-gradient-to-br from-slate-50 via-purple-50 to-pink-50 dark:from-slate-950 dark:via-slate-900 dark:to-slate-950 p-6">
      <div className="w-full">
        {/* 页头 */}
        <div className="mb-8">
          <div className="flex items-center gap-3 mb-6">
            <div className="w-12 h-12 bg-gradient-to-br from-purple-600 to-pink-600 rounded-xl flex items-center justify-center shadow-lg">
              <Zap className="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 className="text-4xl font-bold bg-gradient-to-r from-slate-900 via-purple-900 to-pink-900 bg-clip-text text-transparent">
                {isZh ? '配额管理' : 'Quota Management'}
              </h1>
              <p className="text-slate-600 mt-1">
                {isZh ? '监控配额使用情况，达到上限自动停止服务' : 'Monitor quota usage, auto-stop when limit reached'}
              </p>
            </div>
          </div>

          {/* 配额状态卡片 */}
          <Card className={`border-2 ${getStatusColor(quota.percentage)}`}>
            <CardContent className="p-6">
              <div className="flex items-center justify-between mb-4">
                <div className="flex items-center gap-3">
                  {getStatusIcon(quota.percentage)}
                  <div>
                    <h3 className="font-semibold text-lg">{getStatusText(quota.percentage)}</h3>
                    <p className="text-sm opacity-80">
                      {isZh ? '当前配额使用率' : 'Current quota usage'}: {quota.percentage.toFixed(1)}%
                    </p>
                  </div>
                </div>
                <Badge className={quota.percentage >= 90 ? 'bg-red-500' : quota.percentage >= 70 ? 'bg-yellow-500' : 'bg-green-500'}>
                  {quota.percentage.toFixed(0)}%
                </Badge>
              </div>

              {/* 进度条 */}
              <div className="w-full bg-slate-200 rounded-full h-4 mb-4">
                <div
                  className={`h-4 rounded-full transition-all ${
                    quota.percentage >= 90 ? 'bg-gradient-to-r from-red-500 to-rose-500' :
                    quota.percentage >= 70 ? 'bg-gradient-to-r from-yellow-500 to-amber-500' :
                    'bg-gradient-to-r from-green-500 to-emerald-500'
                  }`}
                  style={{ width: `${Math.min(quota.percentage, 100)}%` }}
                />
              </div>

              {/* 配额详情 */}
              <div className="grid grid-cols-3 gap-4">
                <div className="text-center">
                  <p className="text-sm opacity-80 mb-1">{isZh ? '总配额' : 'Total'}</p>
                  <p className="text-2xl font-bold">{quota.total.toLocaleString()}</p>
                </div>
                <div className="text-center">
                  <p className="text-sm opacity-80 mb-1">{isZh ? '已使用' : 'Used'}</p>
                  <p className="text-2xl font-bold">{quota.used.toLocaleString()}</p>
                </div>
                <div className="text-center">
                  <p className="text-sm opacity-80 mb-1">{isZh ? '剩余' : 'Remaining'}</p>
                  <p className="text-2xl font-bold">{quota.remaining.toLocaleString()}</p>
                </div>
              </div>

              {quota.reset_at && (
                <div className="mt-4 pt-4 border-t border-current/20">
                  <p className="text-sm opacity-80">
                    {isZh ? '配额重置时间' : 'Quota resets at'}: {new Date(quota.reset_at).toLocaleString()}
                  </p>
                </div>
              )}
            </CardContent>
          </Card>
        </div>

        {/* 使用趋势 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <BarChart3 className="w-5 h-5 text-purple-600" />
              {isZh ? '7天使用趋势' : '7-Day Usage Trend'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            {usageHistory.length > 0 ? (
              <div className="space-y-3">
                {usageHistory.map((item, index) => {
                  const maxUsed = Math.max(...usageHistory.map(h => h.used));
                  const percentage = maxUsed > 0 ? (item.used / maxUsed) * 100 : 0;

                  return (
                    <div key={index} className="flex items-center gap-4">
                      <div className="w-24 text-sm text-slate-600">
                        {new Date(item.date).toLocaleDateString()}
                      </div>
                      <div className="flex-1">
                        <div className="w-full bg-slate-100 rounded-full h-8 relative">
                          <div
                            className="bg-gradient-to-r from-purple-500 to-pink-500 h-8 rounded-full flex items-center justify-end pr-3 transition-all"
                            style={{ width: `${percentage}%` }}
                          >
                            <span className="text-white text-sm font-semibold">
                              {item.used.toLocaleString()}
                            </span>
                          </div>
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            ) : (
              <div className="text-center py-8 text-slate-500">
                {isZh ? '暂无使用数据' : 'No usage data'}
              </div>
            )}
          </CardContent>
        </Card>

        {/* 配额告警说明 */}
        <Card className="mt-6 bg-gradient-to-br from-blue-50 to-indigo-50 border-blue-200">
          <CardContent className="p-6">
            <div className="flex items-start gap-3">
              <TrendingUp className="w-6 h-6 text-blue-600 mt-1" />
              <div>
                <h3 className="font-semibold text-slate-900 mb-2">
                  {isZh ? '配额保护机制' : 'Quota Protection'}
                </h3>
                <ul className="space-y-2 text-sm text-slate-700">
                  <li className="flex items-start gap-2">
                    <span className="text-green-600 mt-0.5">✓</span>
                    <span>{isZh ? '配额充足时（<70%）：正常提供服务' : 'Normal service when quota < 70%'}</span>
                  </li>
                  <li className="flex items-start gap-2">
                    <span className="text-yellow-600 mt-0.5">⚠</span>
                    <span>{isZh ? '配额较高时（70-90%）：发送告警通知' : 'Warning alerts when quota 70-90%'}</span>
                  </li>
                  <li className="flex items-start gap-2">
                    <span className="text-red-600 mt-0.5">✗</span>
                    <span>{isZh ? '配额耗尽时（≥90%）：自动停止服务，防止超额' : 'Auto-stop service when quota ≥ 90%'}</span>
                  </li>
                </ul>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

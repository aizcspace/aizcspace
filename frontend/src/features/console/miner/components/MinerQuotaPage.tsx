/**
 * 配额管理页面 - 简化版本，使用当前项目的API
 */

import { useState, useEffect } from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Progress } from '../../../../components/ui/progress';
import { Zap, TrendingUp, AlertTriangle, CheckCircle, RefreshCw, Info } from 'lucide-react';
import { getUserInfo } from '../api/cliproxyApiClient';

interface QuotaInfo {
  total: number;
  used: number;
  remaining: number;
  percentage: number;
  status: 'normal' | 'warning' | 'critical';
}

export function MinerQuotaPage() {
  const { isZh } = useLanguage();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [quotaInfo, setQuotaInfo] = useState<QuotaInfo>({
    total: 0,
    used: 0,
    remaining: 0,
    percentage: 0,
    status: 'normal'
  });

  const loadQuota = async () => {
    setLoading(true);
    setError('');
    try {
      const userInfo = await getUserInfo();
      const total = userInfo.user.quota || 0;
      const used = userInfo.user.usedQuota || 0;
      const remaining = total - used;
      const percentage = total > 0 ? (used / total) * 100 : 0;

      let status: 'normal' | 'warning' | 'critical' = 'normal';
      if (percentage >= 90) status = 'critical';
      else if (percentage >= 70) status = 'warning';

      setQuotaInfo({
        total,
        used,
        remaining,
        percentage,
        status
      });
    } catch (err: any) {
      setError(err?.message || (isZh ? '加载配额信息失败' : 'Failed to load quota info'));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadQuota();
  }, []);

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'critical':
        return 'bg-red-500';
      case 'warning':
        return 'bg-yellow-500';
      default:
        return 'bg-green-500';
    }
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'critical':
        return (
          <Badge className="bg-red-100 text-red-700 border-red-200">
            <AlertTriangle className="w-3 h-3 mr-1" />
            {isZh ? '配额即将耗尽' : 'Quota Critical'}
          </Badge>
        );
      case 'warning':
        return (
          <Badge className="bg-yellow-100 text-yellow-700 border-yellow-200">
            <AlertTriangle className="w-3 h-3 mr-1" />
            {isZh ? '配额较高' : 'Quota Warning'}
          </Badge>
        );
      default:
        return (
          <Badge className="bg-green-100 text-green-700 border-green-200">
            <CheckCircle className="w-3 h-3 mr-1" />
            {isZh ? '配额充足' : 'Quota Normal'}
          </Badge>
        );
    }
  };

  return (
    <div className="w-full space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">
            {isZh ? '配额管理' : 'Quota Management'}
          </h1>
          <p className="text-sm text-slate-500 mt-1">
            {isZh ? '监控和管理您的API配额使用情况' : 'Monitor and manage your API quota usage'}
          </p>
        </div>
        <Button
          onClick={loadQuota}
          disabled={loading}
          variant="outline"
        >
          <RefreshCw className={`w-4 h-4 mr-2 ${loading ? 'animate-spin' : ''}`} />
          {isZh ? '刷新' : 'Refresh'}
        </Button>
      </div>

      {/* Error Alert */}
      {error && (
        <Card className="border-red-200 bg-red-50">
          <CardContent className="p-4">
            <div className="flex items-start gap-3">
              <AlertTriangle className="w-5 h-5 text-red-600 shrink-0 mt-0.5" />
              <div>
                <h3 className="text-sm font-semibold text-red-800">
                  {isZh ? '错误' : 'Error'}
                </h3>
                <p className="text-sm text-red-700 mt-1">{error}</p>
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Quota Overview */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Zap className="w-5 h-5 text-blue-600" />
              <span>{isZh ? '配额总览' : 'Quota Overview'}</span>
            </div>
            {getStatusBadge(quotaInfo.status)}
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-6">
          {/* Progress Bar */}
          <div className="space-y-2">
            <div className="flex justify-between text-sm">
              <span className="text-slate-600">
                {isZh ? '已使用' : 'Used'}: {quotaInfo.used.toLocaleString()}
              </span>
              <span className="text-slate-600">
                {isZh ? '总配额' : 'Total'}: {quotaInfo.total.toLocaleString()}
              </span>
            </div>
            <Progress
              value={quotaInfo.percentage}
              className="h-3"
            />
            <div className="flex justify-between text-xs text-slate-500">
              <span>{quotaInfo.percentage.toFixed(1)}% {isZh ? '已使用' : 'used'}</span>
              <span>{isZh ? '剩余' : 'Remaining'}: {quotaInfo.remaining.toLocaleString()}</span>
            </div>
          </div>

          {/* Stats Grid */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div className="bg-blue-50 rounded-lg p-4">
              <div className="flex items-center gap-2 mb-2">
                <Zap className="w-4 h-4 text-blue-600" />
                <span className="text-sm font-medium text-blue-900">
                  {isZh ? '总配额' : 'Total Quota'}
                </span>
              </div>
              <div className="text-2xl font-bold text-blue-900">
                {quotaInfo.total.toLocaleString()}
              </div>
            </div>

            <div className="bg-orange-50 rounded-lg p-4">
              <div className="flex items-center gap-2 mb-2">
                <TrendingUp className="w-4 h-4 text-orange-600" />
                <span className="text-sm font-medium text-orange-900">
                  {isZh ? '已使用' : 'Used'}
                </span>
              </div>
              <div className="text-2xl font-bold text-orange-900">
                {quotaInfo.used.toLocaleString()}
              </div>
            </div>

            <div className="bg-green-50 rounded-lg p-4">
              <div className="flex items-center gap-2 mb-2">
                <CheckCircle className="w-4 h-4 text-green-600" />
                <span className="text-sm font-medium text-green-900">
                  {isZh ? '剩余' : 'Remaining'}
                </span>
              </div>
              <div className="text-2xl font-bold text-green-900">
                {quotaInfo.remaining.toLocaleString()}
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Quota Protection Info */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Info className="w-5 h-5 text-blue-600" />
            <span>{isZh ? '配额保护机制' : 'Quota Protection'}</span>
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-3 text-sm">
            <div className="flex items-start gap-3">
              <CheckCircle className="w-5 h-5 text-green-600 shrink-0 mt-0.5" />
              <div>
                <div className="font-medium text-slate-900">
                  {isZh ? '配额充足（<70%）' : 'Normal (<70%)'}
                </div>
                <div className="text-slate-600">
                  {isZh ? '正常提供服务，无限制' : 'Service running normally without restrictions'}
                </div>
              </div>
            </div>

            <div className="flex items-start gap-3">
              <AlertTriangle className="w-5 h-5 text-yellow-600 shrink-0 mt-0.5" />
              <div>
                <div className="font-medium text-slate-900">
                  {isZh ? '配额较高（70-90%）' : 'Warning (70-90%)'}
                </div>
                <div className="text-slate-600">
                  {isZh ? '发送告警通知，建议充值' : 'Alert notification sent, recharge recommended'}
                </div>
              </div>
            </div>

            <div className="flex items-start gap-3">
              <AlertTriangle className="w-5 h-5 text-red-600 shrink-0 mt-0.5" />
              <div>
                <div className="font-medium text-slate-900">
                  {isZh ? '配额即将耗尽（≥90%）' : 'Critical (≥90%)'}
                </div>
                <div className="text-slate-600">
                  {isZh ? '自动停止服务，防止超额使用' : 'Service automatically stopped to prevent overuse'}
                </div>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

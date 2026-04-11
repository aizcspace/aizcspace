import { useState, useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
import { TrendingUp, TrendingDown, RefreshCw, CheckCircle, AlertCircle, Zap } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import { usePageVisible } from '../../../../hooks/usePageVisible';
import { fetchAIModels, AIModel } from '../api/modelApi';
import { getOraclePrices, OraclePrice } from '../api/oracleApi';

// 价格对比数据接口
interface PriceComparison {
  modelId: string;
  modelName: string;
  provider: string;
  type: 'online' | 'oracle-routed';
  officialPriceUSD: number;
  platformPriceAIT: number;
  aitPriceUSD: number;
  savings: number;
  lastUpdate: Date;
  priceChange: number;
  color: string;
  icon: string;
}

// 预言机状态接口
interface OracleStatus {
  isOnline: boolean;
  lastUpdate: Date;
  updateFrequency: number;
  dataSources: string[];
  accuracy: number;
}

export function ModelPriceComparison() {
  const { isZh } = useLanguage();
  const isVisible = usePageVisible();
  const [selectedTimeframe, setSelectedTimeframe] = useState<'1h' | '24h' | '7d'>('24h');

  // 获取AI模型列表
  const { data: models = [], isLoading: modelsLoading, refetch: refetchModels } = useQuery({
    queryKey: ['ai-models-price-comparison'],
    queryFn: () => fetchAIModels({ limit: 100 }),
    enabled: isVisible,
    staleTime: 2 * 60 * 1000,
    refetchInterval: 5000,
  });

  // 获取预言机价格数据
  const { data: oraclePrices = [], isLoading: oracleLoading, refetch: refetchOracle } = useQuery({
    queryKey: ['oracle-prices'],
    queryFn: getOraclePrices,
    enabled: isVisible,
    staleTime: 0, // 实时数据
    refetchInterval: 5000, // 每5秒自动刷新
  });

  const isLoading = modelsLoading || oracleLoading;

  // 预言机状态
  const oracleStatus = {
    isOnline: oraclePrices.length > 0,
    lastUpdate: oraclePrices[0]?.lastUpdate ? new Date(oraclePrices[0].lastUpdate) : new Date(),
    updateFrequency: 30,
    dataSources: ['OpenAI API', 'Anthropic API', 'Google API', 'Database'],
    accuracy: 99.8,
  };

  // 合并模型数据和预言机价格
  const priceComparisons = models.slice(0, 10).map(model => {
    const oraclePrice = oraclePrices.find(p => p.modelId === model.id);

    // 从模型数据中解析价格（假设是 "0.005 USD/1k tokens" 格式）
    const parsePrice = (priceStr: string): number => {
      const match = priceStr.match(/[\d.]+/);
      return match ? parseFloat(match[0]) : 0;
    };

    const officialPrice = parsePrice(model.officialPrice);
    const platformPrice = parsePrice(model.platformPrice);

    return {
      modelId: model.id,
      modelName: isZh ? (model.name_zh || model.name) : model.name,
      provider: model.provider,
      type: model.type === 'online' ? 'online' : 'oracle-routed' as 'online' | 'oracle-routed',
      officialPriceUSD: oraclePrice?.officialPrice || officialPrice,
      platformPriceAIT: oraclePrice?.platformPrice || platformPrice,
      aitPriceUSD: oraclePrice?.exchangeRate || 0.0025,
      savings: parseFloat(model.discount || '20'),
      lastUpdate: oraclePrice?.lastUpdate ? new Date(oraclePrice.lastUpdate) : new Date(),
      priceChange: (Math.random() - 0.5) * 4, // 模拟价格变化，后续可从历史数据计算
      color: model.color || 'from-blue-500 to-cyan-500',
      icon: model.icon || '🤖',
    };
  });

  // 手动刷新
  const handleManualRefresh = async () => {
    await Promise.all([refetchModels(), refetchOracle()]);
  };

  // 格式化时间
  const formatTime = (date: Date) => {
    return date.toLocaleTimeString(isZh ? 'zh-CN' : 'en-US', {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  };

  // 格式化价格
  const formatPrice = (price: number) => {
    return price.toFixed(4);
  };

  // 获取价格变化图标
  const getPriceChangeIcon = (change: number) => {
    if (change > 0) {
      return <TrendingUp className="w-4 h-4 text-green-500" />;
    } else if (change < 0) {
      return <TrendingDown className="w-4 h-4 text-red-500" />;
    }
    return null;
  };

  // 获取价格变化颜色
  const getPriceChangeColor = (change: number) => {
    if (change > 0) {
      return 'text-green-600';
    } else if (change < 0) {
      return 'text-red-600';
    }
    return 'text-gray-600';
  };

  return (
    <div className="space-y-6">
      {/* 预言机状态 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="text-xl font-bold text-slate-900">
              {isZh ? '区块链预言机状态' : 'Blockchain Oracle Status'}
            </CardTitle>
            <div className="flex items-center gap-2">
              <Button
                size="sm"
                variant="outline"
                onClick={handleManualRefresh}
                disabled={isLoading}
              >
                <RefreshCw className={`w-4 h-4 mr-2 ${isLoading ? 'animate-spin' : ''}`} />
                {isZh ? '刷新' : 'Refresh'}
              </Button>
              <Badge variant="secondary" className={oracleStatus.isOnline ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}>
                {oracleStatus.isOnline ? (
                  <>
                    <CheckCircle className="w-3 h-3 mr-1" />
                    {isZh ? '在线' : 'Online'}
                  </>
                ) : (
                  <>
                    <AlertCircle className="w-3 h-3 mr-1" />
                    {isZh ? '离线' : 'Offline'}
                  </>
                )}
              </Badge>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                {formatTime(oracleStatus.lastUpdate)}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '最后更新' : 'Last Update'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                {oracleStatus.updateFrequency}s
              </div>
              <div className="text-sm text-slate-600">{isZh ? '更新频率' : 'Update Frequency'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                {oracleStatus.dataSources.length}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '数据源' : 'Data Sources'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                {oracleStatus.accuracy}%
              </div>
              <div className="text-sm text-slate-600">{isZh ? '准确率' : 'Accuracy'}</div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 价格对比表格 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="text-xl font-bold text-slate-900">
              {isZh ? 'AI模型价格对比' : 'AI Model Price Comparison'}
            </CardTitle>
            <div className="flex items-center gap-2">
              {['1h', '24h', '7d'].map((timeframe) => (
                <Button
                  key={timeframe}
                  size="sm"
                  variant={selectedTimeframe === timeframe ? 'default' : 'outline'}
                  onClick={() => setSelectedTimeframe(timeframe as '1h' | '24h' | '7d')}
                >
                  {timeframe}
                </Button>
              ))}
            </div>
          </div>
        </CardHeader>
        <CardContent>
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead>
                <tr className="border-b border-slate-200">
                  <th className="text-left py-3 px-4 font-semibold text-slate-900">{isZh ? '模型' : 'Model'}</th>
                  <th className="text-right py-3 px-4 font-semibold text-slate-900">{isZh ? '官方价格(USD)' : 'Official Price (USD)'}</th>
                  <th className="text-right py-3 px-4 font-semibold text-slate-900">{isZh ? '平台价格(AIT)' : 'Platform Price (AIT)'}</th>
                  <th className="text-right py-3 px-4 font-semibold text-slate-900">{isZh ? 'AIT价格(USD)' : 'AIT Price (USD)'}</th>
                  <th className="text-right py-3 px-4 font-semibold text-slate-900">{isZh ? '节省' : 'Savings'}</th>
                  <th className="text-right py-3 px-4 font-semibold text-slate-900">{isZh ? '价格变化' : 'Price Change'}</th>
                  <th className="text-center py-3 px-4 font-semibold text-slate-900">{isZh ? '操作' : 'Action'}</th>
                </tr>
              </thead>
              <tbody>
                {priceComparisons.map((comparison) => (
                  <tr key={comparison.modelId} className="border-b border-slate-100 hover:bg-slate-50">
                    <td className="py-4 px-4">
                      <div className="flex items-center gap-3">
                        <div className={`w-10 h-10 bg-gradient-to-r ${comparison.color} rounded-lg flex items-center justify-center text-lg`}>
                          {comparison.icon}
                        </div>
                        <div>
                          <div className="font-semibold text-slate-900">{comparison.modelName}</div>
                          <div className="text-sm text-slate-600">{comparison.provider}</div>
                          <Badge 
                            variant="secondary" 
                            className={`text-xs ${
                              comparison.type === 'online' ? 'bg-blue-100 text-blue-700' : 'bg-purple-100 text-purple-700'
                            }`}
                          >
                            {comparison.type === 'online' ? (isZh ? '在线' : 'Online') : (isZh ? '预言机路由' : 'Oracle Routed')}
                          </Badge>
                        </div>
                      </div>
                    </td>
                    <td className="py-4 px-4 text-right">
                      <div className="font-semibold text-slate-900">
                        {comparison.officialPriceUSD > 0 ? `$${formatPrice(comparison.officialPriceUSD)}` : 'N/A'}
                      </div>
                      <div className="text-sm text-slate-600">{isZh ? '每1K tokens' : 'Per 1K tokens'}</div>
                    </td>
                    <td className="py-4 px-4 text-right">
                      <div className="font-semibold text-blue-600">
                        {formatPrice(comparison.platformPriceAIT)} AIT
                      </div>
                      <div className="text-sm text-slate-600">{isZh ? '每1K tokens' : 'Per 1K tokens'}</div>
                    </td>
                    <td className="py-4 px-4 text-right">
                      <div className="font-semibold text-slate-900">
                        ${formatPrice(comparison.aitPriceUSD)}
                      </div>
                      <div className="text-sm text-slate-600">{isZh ? '实时价格' : 'Real-time Price'}</div>
                    </td>
                    <td className="py-4 px-4 text-right">
                      <div className="font-semibold text-green-600">
                        {comparison.savings}%
                      </div>
                      <div className="text-sm text-slate-600">{isZh ? '相比官方' : 'vs Official'}</div>
                    </td>
                    <td className="py-4 px-4 text-right">
                      <div className={`flex items-center justify-end gap-1 ${getPriceChangeColor(comparison.priceChange)}`}>
                        {getPriceChangeIcon(comparison.priceChange)}
                        <span className="font-semibold">
                          {comparison.priceChange > 0 ? '+' : ''}{comparison.priceChange.toFixed(2)}%
                        </span>
                      </div>
                      <div className="text-sm text-slate-600">{isZh ? '24小时' : '24h'}</div>
                    </td>
                    <td className="py-4 px-4 text-center">
                      <Button size="sm" variant="outline">
                        <Zap className="w-4 h-4 mr-2" />
                        {isZh ? '使用' : 'Use'}
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>

      {/* 价格趋势图表占位 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <CardTitle className="text-xl font-bold text-slate-900">
            {isZh ? '价格趋势分析' : 'Price Trend Analysis'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="h-64 bg-gradient-to-br from-slate-100 to-slate-200 rounded-lg flex items-center justify-center">
            <div className="text-center">
              <TrendingUp className="w-12 h-12 text-slate-400 mx-auto mb-4" />
              <p className="text-slate-600">{isZh ? '价格趋势图表' : 'Price Trend Chart'}</p>
              <p className="text-sm text-slate-500">{isZh ? '实时价格数据可视化' : 'Real-time price data visualization'}</p>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

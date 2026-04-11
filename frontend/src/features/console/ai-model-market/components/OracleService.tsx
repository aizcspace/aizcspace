import { useState, useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
import { CheckCircle, AlertCircle, RefreshCw, Database, Shield, Zap } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import { usePageVisible } from '../../../../hooks/usePageVisible';
import {
  getOracleConfig,
  getOracleDataSources,
  getOracleSyncHistory,
  OracleConfig,
  OracleDataSource,
  OracleSyncRecord
} from '../api/oracleApi';
import { getAITPrice, TokenPrice } from '../api/tokenApi';

export function OracleService() {
  const { isZh } = useLanguage();
  const isVisible = usePageVisible();
  const [isRunning, setIsRunning] = useState(true);

  // 获取预言机配置
  const { data: configData, refetch: refetchConfig } = useQuery({
    queryKey: ['oracle-config'],
    queryFn: getOracleConfig,
    enabled: isVisible,
    staleTime: 5 * 60 * 1000, // 5分钟
  });

  // 获取预言机数据源状态
  const { data: dataSources = [], isLoading: sourcesLoading, refetch: refetchSources } = useQuery({
    queryKey: ['oracle-sources'],
    queryFn: getOracleDataSources,
    enabled: isVisible && isRunning,
    staleTime: 0, // 实时数据
    refetchInterval: isRunning ? 5000 : false, // 运行中时每5秒自动刷新
  });

  // 获取AIT代币价格
  const { data: aitPriceData, refetch: refetchPrice } = useQuery({
    queryKey: ['ait-price-oracle'],
    queryFn: getAITPrice,
    enabled: isVisible && isRunning,
    staleTime: 0, // 实时数据
    refetchInterval: isRunning ? 5000 : false, // 运行中时每5秒自动刷新
  });

  // 获取同步历史
  const { data: syncHistory = [] } = useQuery({
    queryKey: ['oracle-sync-history'],
    queryFn: () => getOracleSyncHistory({ limit: 10 }),
    staleTime: 60 * 1000, // 1分钟
  });

  // 使用配置数据或默认值
  const oracleConfig: OracleConfig = configData || {
    updateInterval: 30,
    maxRetries: 3,
    timeout: 5000,
    blockchainNetwork: 'Arbitrum Sepolia',
    contractAddress: '0x...',
  };

  // 使用价格数据或默认值
  const aitPrice: TokenPrice = aitPriceData || {
    price: 0.0025,
    change24h: 0,
    volume24h: 0,
    marketCap: 0,
    lastUpdate: new Date().toISOString(),
  };

  // 最后同步时间（从同步历史或数据源中获取）
  const lastSync = syncHistory.length > 0
    ? new Date(syncHistory[0].timestamp)
    : dataSources.length > 0
    ? new Date(dataSources[0].lastUpdate)
    : new Date();

  // 同步状态
  const syncStatus = syncHistory.length > 0 ? syncHistory[0].status : 'success';

  // 手动同步
  const handleManualSync = async () => {
    await Promise.all([refetchSources(), refetchPrice(), refetchConfig()]);
  };

  // 切换自动同步
  const toggleAutoSync = () => {
    setIsRunning(!isRunning);
  };

  // 格式化时间
  const formatTime = (dateInput: Date | string) => {
    const date = dateInput instanceof Date ? dateInput : new Date(dateInput);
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

  return (
    <div className="space-y-6">
      {/* 预言机状态概览 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="text-xl font-bold text-slate-900">
              {isZh ? '区块链预言机服务' : 'Blockchain Oracle Service'}
            </CardTitle>
            <div className="flex items-center gap-2">
              <Button
                size="sm"
                variant="outline"
                onClick={handleManualSync}
                disabled={sourcesLoading}
              >
                <RefreshCw className={`w-4 h-4 mr-2 ${sourcesLoading ? 'animate-spin' : ''}`} />
                {isZh ? '同步价格' : 'Sync Prices'}
              </Button>
              <Button
                size="sm"
                variant={isRunning ? 'default' : 'outline'}
                onClick={toggleAutoSync}
              >
                <Zap className="w-4 h-4 mr-2" />
                {isRunning ? (isZh ? '运行中' : 'Running') : (isZh ? '已停止' : 'Stopped')}
              </Button>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                {formatTime(lastSync)}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '最后同步' : 'Last Sync'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                {oracleConfig.updateInterval}s
              </div>
              <div className="text-sm text-slate-600">{isZh ? '同步间隔' : 'Sync Interval'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                {dataSources.filter(s => s.status === 'online').length}/{dataSources.length}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '在线数据源' : 'Online Sources'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                {dataSources.length > 0 ? (dataSources.reduce((acc, source) => acc + source.accuracy, 0) / dataSources.length).toFixed(1) : 0}%
              </div>
              <div className="text-sm text-slate-600">{isZh ? '平均准确率' : 'Avg Accuracy'}</div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* AIT代币价格 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <CardTitle className="text-xl font-bold text-slate-900">
            {isZh ? 'AIT代币实时价格' : 'AIT Token Real-time Price'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div className="text-center">
              <div className="text-3xl font-bold text-blue-600 mb-1">
                ${formatPrice(aitPrice.price)}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '当前价格' : 'Current Price'}</div>
            </div>
            <div className="text-center">
              <div className={`text-2xl font-bold mb-1 ${aitPrice.change24h >= 0 ? 'text-green-600' : 'text-red-600'}`}>
                {aitPrice.change24h >= 0 ? '+' : ''}{aitPrice.change24h.toFixed(2)}%
              </div>
              <div className="text-sm text-slate-600">{isZh ? '24小时变化' : '24h Change'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                ${formatPrice(aitPrice.volume24h)}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '24小时交易量' : '24h Volume'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                {formatTime(aitPrice.lastUpdate)}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '最后更新' : 'Last Update'}</div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 数据源状态 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <CardTitle className="text-xl font-bold text-slate-900">
            {isZh ? '数据源状态' : 'Data Source Status'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            {dataSources.map((source) => (
              <div key={source.id} className="flex items-center justify-between p-4 bg-slate-50 rounded-lg">
                <div className="flex items-center gap-4">
                  <div className={`w-3 h-3 rounded-full ${
                    source.status === 'online' ? 'bg-green-500' :
                    source.status === 'offline' ? 'bg-red-500' : 'bg-yellow-500'
                  }`} />
                  <div>
                    <div className="font-semibold text-slate-900">{source.name}</div>
                    <div className="text-sm text-slate-600">{source.url}</div>
                  </div>
                </div>
                <div className="flex items-center gap-4">
                  <div className="text-right">
                    <div className="text-sm font-semibold text-slate-900">{source.responseTime}ms</div>
                    <div className="text-xs text-slate-600">{isZh ? '响应时间' : 'Response Time'}</div>
                  </div>
                  <div className="text-right">
                    <div className="text-sm font-semibold text-slate-900">{source.accuracy}%</div>
                    <div className="text-xs text-slate-600">{isZh ? '准确率' : 'Accuracy'}</div>
                  </div>
                  <div className="text-right">
                    <div className="text-sm font-semibold text-slate-900">{formatTime(source.lastUpdate)}</div>
                    <div className="text-xs text-slate-600">{isZh ? '最后更新' : 'Last Update'}</div>
                  </div>
                  <Badge variant="secondary" className={
                    source.status === 'online' ? 'bg-green-100 text-green-700' :
                    source.status === 'offline' ? 'bg-red-100 text-red-700' : 'bg-yellow-100 text-yellow-700'
                  }>
                    {source.status === 'online' ? (
                      <>
                        <CheckCircle className="w-3 h-3 mr-1" />
                        {isZh ? '在线' : 'Online'}
                      </>
                    ) : source.status === 'offline' ? (
                      <>
                        <AlertCircle className="w-3 h-3 mr-1" />
                        {isZh ? '离线' : 'Offline'}
                      </>
                    ) : (
                      <>
                        <AlertCircle className="w-3 h-3 mr-1" />
                        {isZh ? '错误' : 'Error'}
                      </>
                    )}
                  </Badge>
                </div>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      {/* 区块链网络信息 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <CardTitle className="text-xl font-bold text-slate-900">
            {isZh ? '区块链网络信息' : 'Blockchain Network Info'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 bg-gradient-to-r from-blue-500 to-purple-500 rounded-lg flex items-center justify-center">
                <Database className="w-6 h-6 text-white" />
              </div>
              <div>
                <div className="font-semibold text-slate-900">{oracleConfig.blockchainNetwork}</div>
                <div className="text-sm text-slate-600">{isZh ? '测试网络' : 'Test Network'}</div>
              </div>
            </div>
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 bg-gradient-to-r from-green-500 to-emerald-500 rounded-lg flex items-center justify-center">
                <Shield className="w-6 h-6 text-white" />
              </div>
              <div>
                <div className="font-semibold text-slate-900">{oracleConfig.contractAddress}</div>
                <div className="text-sm text-slate-600">{isZh ? '预言机合约地址' : 'Oracle Contract Address'}</div>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

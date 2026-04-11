import { useState, useEffect, useRef } from 'react';
import { useQuery } from '@tanstack/react-query';
import { TrendingUp, TrendingDown, RefreshCw, Activity } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import { usePageVisible } from '../../../../hooks/usePageVisible';
import { getAITKlineData, getAITPrice, KlineData, TokenPrice } from '../api/tokenApi';

// 价格历史数据接口
// interface PriceHistory {
//   timestamp: number;
//   price: number;
// }

export function AIZCKlineChart() {
  const { isZh } = useLanguage();
  const isVisible = usePageVisible();
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [selectedTimeframe, setSelectedTimeframe] = useState<'1h' | '4h' | '1d' | '1w'>('1d');

  // 获取K线数据
  const { data: klineData = [], isLoading: klineLoading, refetch: refetchKline } = useQuery({
    queryKey: ['ait-kline', selectedTimeframe],
    queryFn: () => getAITKlineData({ timeframe: selectedTimeframe, limit: 100 }),
    enabled: isVisible,
    staleTime: 0, // 实时数据
    refetchInterval: 5000, // 每5秒自动刷新
  });

  // 获取实时价格
  const { data: priceData, isLoading: priceLoading, refetch: refetchPrice } = useQuery({
    queryKey: ['ait-price'],
    queryFn: getAITPrice,
    enabled: isVisible,
    staleTime: 0, // 实时数据
    refetchInterval: 5000, // 每5秒自动刷新
  });

  const isLoading = klineLoading || priceLoading;

  // 实时价格数据（使用从API获取的数据或默认值）
  const realtimePrice = priceData || {
    price: 0.0025,
    change24h: 0,
    volume24h: 0,
    marketCap: 0,
    lastUpdate: new Date().toISOString(),
  };

  // 生成价格历史数据
  // const generatePriceHistory = (timeframe: string, count: number = 200): PriceHistory[] => {
  //   const data: PriceHistory[] = [];
  //   const now = Date.now();
  //   const interval = timeframe === '1h' ? 180000 : timeframe === '4h' ? 720000 : timeframe === '1d' ? 3600000 : 86400000;

  //   let basePrice = 0.0025;

  //   for (let i = count; i >= 0; i--) {
  //     const timestamp = now - (i * interval);
  //     const volatility = 0.01;
  //     const change = (Math.random() - 0.5) * volatility;

  //     basePrice = basePrice * (1 + change);

  //     data.push({
  //       timestamp,
  //       price: basePrice,
  //     });
  //   }

  //   return data;
  // };

  // 绘制K线图
  useEffect(() => {
    if (!canvasRef.current || klineData.length === 0) return;
    
    const canvas = canvasRef.current;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    
    const width = canvas.width;
    const height = canvas.height;
    
    // 清除画布
    ctx.clearRect(0, 0, width, height);
    
    // 计算价格范围
    const prices = klineData.map(d => [d.high, d.low]).flat();
    const minPrice = Math.min(...prices);
    const maxPrice = Math.max(...prices);
    const priceRange = maxPrice - minPrice;
    
    // 绘制网格
    ctx.strokeStyle = '#e5e7eb';
    ctx.lineWidth = 1;
    
    // 水平网格线
    for (let i = 0; i <= 5; i++) {
      const y = (height / 5) * i;
      ctx.beginPath();
      ctx.moveTo(0, y);
      ctx.lineTo(width, y);
      ctx.stroke();
    }
    
    // 垂直网格线
    for (let i = 0; i <= 10; i++) {
      const x = (width / 10) * i;
      ctx.beginPath();
      ctx.moveTo(x, 0);
      ctx.lineTo(x, height);
      ctx.stroke();
    }
    
    // 绘制K线
    const candleWidth = width / klineData.length * 0.8;
    const candleSpacing = width / klineData.length;
    
    klineData.forEach((candle, index) => {
      const x = index * candleSpacing + candleSpacing * 0.1;
      const isGreen = candle.close >= candle.open;
      
      // 绘制影线
      ctx.strokeStyle = isGreen ? '#10b981' : '#ef4444';
      ctx.lineWidth = 1;
      ctx.beginPath();
      ctx.moveTo(x + candleWidth / 2, height - ((candle.high - minPrice) / priceRange) * height);
      ctx.lineTo(x + candleWidth / 2, height - ((candle.low - minPrice) / priceRange) * height);
      ctx.stroke();
      
      // 绘制实体
      const openY = height - ((candle.open - minPrice) / priceRange) * height;
      const closeY = height - ((candle.close - minPrice) / priceRange) * height;
      const candleHeight = Math.abs(closeY - openY) || 1;
      
      ctx.fillStyle = isGreen ? '#10b981' : '#ef4444';
      ctx.fillRect(x, Math.min(openY, closeY), candleWidth, candleHeight);
      
      // 绘制边框
      ctx.strokeStyle = isGreen ? '#059669' : '#dc2626';
      ctx.strokeRect(x, Math.min(openY, closeY), candleWidth, candleHeight);
    });
    
    // 绘制价格标签
    ctx.fillStyle = '#374151';
    ctx.font = '12px Arial';
    ctx.textAlign = 'right';
    
    for (let i = 0; i <= 5; i++) {
      const price = minPrice + (priceRange / 5) * (5 - i);
      const y = (height / 5) * i + 4;
      ctx.fillText(`$${price.toFixed(4)}`, width - 5, y);
    }
  }, [klineData]);

  // 刷新数据
  const refreshData = async () => {
    await Promise.all([refetchKline(), refetchPrice()]);
  };

  // 格式化时间
  const formatTime = (dateStr: string) => {
    const date = new Date(dateStr);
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

  // 格式化数字
  const formatNumber = (num: number) => {
    if (num >= 1000000) {
      return `${(num / 1000000).toFixed(1)}M`;
    } else if (num >= 1000) {
      return `${(num / 1000).toFixed(1)}K`;
    }
    return num.toString();
  };

  return (
    <div className="space-y-6">
      {/* 实时价格概览 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="text-xl font-bold text-slate-900">
              {isZh ? 'AIT代币实时价格' : 'AIT Token Real-time Price'}
            </CardTitle>
            <div className="flex items-center gap-2">
              <Button
                size="sm"
                variant="outline"
                onClick={refreshData}
                disabled={isLoading}
              >
                <RefreshCw className={`w-4 h-4 mr-2 ${isLoading ? 'animate-spin' : ''}`} />
                {isZh ? '刷新' : 'Refresh'}
              </Button>
              <Badge variant="secondary" className="bg-green-100 text-green-700">
                <Activity className="w-3 h-3 mr-1" />
                {isZh ? '实时' : 'Live'}
              </Badge>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div className="text-center">
              <div className="text-3xl font-bold text-blue-600 mb-1">
                ${formatPrice(realtimePrice.price)}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '当前价格' : 'Current Price'}</div>
            </div>
            <div className="text-center">
              <div className={`text-2xl font-bold mb-1 flex items-center justify-center gap-1 ${
                realtimePrice.change24h >= 0 ? 'text-green-600' : 'text-red-600'
              }`}>
                {realtimePrice.change24h >= 0 ? (
                  <TrendingUp className="w-5 h-5" />
                ) : (
                  <TrendingDown className="w-5 h-5" />
                )}
                {realtimePrice.change24h >= 0 ? '+' : ''}{realtimePrice.change24h.toFixed(2)}%
              </div>
              <div className="text-sm text-slate-600">{isZh ? '24小时变化' : '24h Change'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                ${formatNumber(realtimePrice.volume24h)}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '24小时交易量' : '24h Volume'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                ${formatNumber(realtimePrice.marketCap)}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '市值' : 'Market Cap'}</div>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* K线图 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="text-xl font-bold text-slate-900">
              {isZh ? 'AIT价格K线图' : 'AIT Price K-line Chart'}
            </CardTitle>
            <div className="flex items-center gap-2">
              {['1h', '4h', '1d', '1w'].map((timeframe) => (
                <Button
                  key={timeframe}
                  size="sm"
                  variant={selectedTimeframe === timeframe ? 'default' : 'outline'}
                  onClick={() => setSelectedTimeframe(timeframe as '1h' | '4h' | '1d' | '1w')}
                >
                  {timeframe}
                </Button>
              ))}
            </div>
          </div>
        </CardHeader>
        <CardContent>
          <div className="relative">
            <canvas
              ref={canvasRef}
              width={800}
              height={400}
              className="w-full h-96 border border-slate-200 rounded-lg"
            />
            <div className="absolute top-4 left-4 text-sm text-slate-600">
              {isZh ? '最后更新' : 'Last Update'}: {formatTime(realtimePrice.lastUpdate)}
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 价格统计 */}
      <Card className="bg-white/80 backdrop-blur-sm border-0 shadow-xl">
        <CardHeader>
          <CardTitle className="text-xl font-bold text-slate-900">
            {isZh ? '价格统计' : 'Price Statistics'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                ${formatPrice(Math.max(...klineData.map(d => d.high)))}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '24小时最高' : '24h High'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                ${formatPrice(Math.min(...klineData.map(d => d.low)))}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '24小时最低' : '24h Low'}</div>
            </div>
            <div className="text-center">
              <div className="text-2xl font-bold text-slate-900 mb-1">
                ${formatNumber(klineData.reduce((sum, d) => sum + d.volume, 0))}
              </div>
              <div className="text-sm text-slate-600">{isZh ? '总交易量' : 'Total Volume'}</div>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

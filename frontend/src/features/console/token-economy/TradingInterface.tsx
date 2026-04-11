import { useState, useEffect } from 'react';
import { 
  TrendingUp, 
  TrendingDown, 
  RefreshCw,
  Settings,
  Bell,
  Search,
  Filter,
  Wifi,
  WifiOff
} from 'lucide-react';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { Badge } from '../../../components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../../components/ui/tabs';
import { useLanguage } from '../../../context/LanguageContext';
import { useTradingData } from '../../../hooks/useTradingData';
import { PriceChart } from './PriceChart';

// 钱包余额数据
const walletBalances = {
  USDT: 1250.50,
  AIZC: 5000.00,
  PROJ: 1200.00,
  EQUITY: 50.00
};

export function TradingInterface() {
  const { isZh } = useLanguage();
  const { data, isConnected, submitOrder } = useTradingData();
  const [selectedPair, setSelectedPair] = useState('AIZC/USDT');
  const [orderType, setOrderType] = useState<'market' | 'limit'>('market');
  const [side, setSide] = useState<'buy' | 'sell'>('buy');
  const [price, setPrice] = useState('');
  const [amount, setAmount] = useState('');
  const [total, setTotal] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  const currentData = data.marketData[selectedPair];
  const currentOrderBook = data.orderBooks[selectedPair];
  const currentTrades = data.recentTrades[selectedPair] || [];

  useEffect(() => {
    if (price && amount) {
      setTotal((parseFloat(price) * parseFloat(amount)).toFixed(2));
    }
  }, [price, amount]);

  const handleOrderSubmit = async () => {
    if (!amount || (orderType === 'limit' && !price)) {
      return;
    }

    setIsSubmitting(true);
    try {
      const order = {
        pair: selectedPair,
        type: orderType,
        side,
        price: orderType === 'limit' ? parseFloat(price) : undefined,
        amount: parseFloat(amount)
      };

      const result = await submitOrder(order);
      
      if (result.success) {
        // 清空表单
        setPrice('');
        setAmount('');
        setTotal('');
        console.log('Order submitted successfully:', result.orderId);
      }
    } catch (error) {
      console.error('Order submission failed:', error);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="h-screen bg-gray-50 flex flex-col">
      {/* 顶部工具栏 */}
      <div className="bg-white border-b border-gray-200 px-4 py-3">
        <div className="flex items-center justify-between">
          <div className="flex items-center space-x-4">
            <h1 className="text-xl font-bold text-gray-900">
              {isZh ? '代币交易' : 'Token Trading'}
            </h1>
            <div className="flex items-center space-x-2">
              <Button variant="outline" size="sm">
                <Search className="w-4 h-4 mr-2" />
                {isZh ? '搜索' : 'Search'}
              </Button>
              <Button variant="outline" size="sm">
                <Filter className="w-4 h-4 mr-2" />
                {isZh ? '筛选' : 'Filter'}
              </Button>
            </div>
          </div>
          <div className="flex items-center space-x-2">
            <div className="flex items-center space-x-2 text-sm text-gray-600">
              {isConnected ? (
                <>
                  <Wifi className="w-4 h-4 text-green-500" />
                  <span>{isZh ? '实时连接' : 'Live'}</span>
                </>
              ) : (
                <>
                  <WifiOff className="w-4 h-4 text-red-500" />
                  <span>{isZh ? '连接断开' : 'Disconnected'}</span>
                </>
              )}
            </div>
            <Button variant="outline" size="sm">
              <RefreshCw className="w-4 h-4 mr-2" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
            <Button variant="outline" size="sm">
              <Settings className="w-4 h-4 mr-2" />
              {isZh ? '设置' : 'Settings'}
            </Button>
            <Button variant="outline" size="sm">
              <Bell className="w-4 h-4" />
            </Button>
          </div>
        </div>
      </div>

      <div className="flex-1 flex overflow-hidden">
        {/* 左侧市场列表 */}
        <div className="w-80 bg-white border-r border-gray-200 flex flex-col">
          <div className="p-4 border-b border-gray-200">
            <h2 className="text-lg font-semibold text-gray-900 mb-3">
              {isZh ? '市场' : 'Markets'}
            </h2>
            <div className="space-y-2">
              {Object.entries(data.marketData).map(([pair, marketData]) => (
                <div
                  key={pair}
                  className={`p-3 rounded-lg cursor-pointer transition-colors ${
                    selectedPair === pair ? 'bg-blue-50 border border-blue-200' : 'hover:bg-gray-50'
                  }`}
                  onClick={() => setSelectedPair(pair)}
                >
                  <div className="flex items-center justify-between">
                    <div>
                      <div className="font-medium text-gray-900">{pair}</div>
                      <div className="text-sm text-gray-500">
                        Vol: ${(marketData.volume / 1000).toFixed(0)}K
                      </div>
                    </div>
                    <div className="text-right">
                      <div className="font-medium text-gray-900">${marketData.price.toFixed(4)}</div>
                      <div className={`text-sm flex items-center ${
                        marketData.change >= 0 ? 'text-green-600' : 'text-red-600'
                      }`}>
                        {marketData.change >= 0 ? <TrendingUp className="w-3 h-3 mr-1" /> : <TrendingDown className="w-3 h-3 mr-1" />}
                        {marketData.change > 0 ? '+' : ''}{marketData.change.toFixed(2)}%
                      </div>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* 钱包余额 */}
          <div className="p-4 border-b border-gray-200">
            <h3 className="text-lg font-semibold text-gray-900 mb-3">
              {isZh ? '钱包余额' : 'Wallet Balance'}
            </h3>
            <div className="space-y-2">
              {Object.entries(walletBalances).map(([currency, balance]) => (
                <div key={currency} className="flex justify-between items-center">
                  <span className="text-gray-600">{currency}</span>
                  <span className="font-medium">{balance.toLocaleString()}</span>
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* 中间交易区域 */}
        <div className="flex-1 flex flex-col">
          {/* 价格信息栏 */}
          <div className="bg-white border-b border-gray-200 p-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-4">
                <h2 className="text-2xl font-bold text-gray-900">{selectedPair}</h2>
                <Badge variant={currentData?.change >= 0 ? 'default' : 'destructive'} className="bg-green-100 text-green-800">
                  {currentData?.change > 0 ? '+' : ''}{currentData?.change.toFixed(2)}%
                </Badge>
              </div>
              <div className="flex items-center space-x-6 text-sm text-gray-600">
                <div>
                  <span className="text-gray-500">{isZh ? '24h高' : '24h High'}: </span>
                  <span className="font-medium">${currentData?.high.toFixed(4)}</span>
                </div>
                <div>
                  <span className="text-gray-500">{isZh ? '24h低' : '24h Low'}: </span>
                  <span className="font-medium">${currentData?.low.toFixed(4)}</span>
                </div>
                <div>
                  <span className="text-gray-500">{isZh ? '24h量' : '24h Vol'}: </span>
                  <span className="font-medium">${(currentData?.volume / 1000).toFixed(0)}K</span>
                </div>
              </div>
            </div>
            <div className="mt-2">
              <span className="text-4xl font-bold text-gray-900">${currentData?.price.toFixed(4)}</span>
            </div>
          </div>

          <div className="flex-1 flex">
            {/* 左侧：K线图和订单簿 */}
            <div className="flex-1 flex flex-col">
              {/* K线图区域 */}
              <div className="flex-1 bg-white border-r border-gray-200 p-4">
                <div className="h-full bg-gray-50 rounded-lg overflow-hidden">
                  <PriceChart pair={selectedPair} />
                </div>
              </div>

              {/* 订单簿 */}
              <div className="h-80 bg-white border-r border-gray-200 p-4">
                <h3 className="text-lg font-semibold text-gray-900 mb-4">
                  {isZh ? '订单簿' : 'Order Book'}
                </h3>
                <div className="grid grid-cols-3 gap-4 text-sm">
                  <div>
                    <div className="text-gray-500 mb-2">{isZh ? '价格' : 'Price'}</div>
                    {currentOrderBook?.asks.slice().reverse().map((order, index) => (
                      <div key={index} className="text-red-600 py-1">
                        {order.price.toFixed(4)}
                      </div>
                    ))}
                  </div>
                  <div>
                    <div className="text-gray-500 mb-2">{isZh ? '数量' : 'Amount'}</div>
                    {currentOrderBook?.asks.slice().reverse().map((order, index) => (
                      <div key={index} className="text-gray-900 py-1">
                        {order.amount.toLocaleString()}
                      </div>
                    ))}
                  </div>
                  <div>
                    <div className="text-gray-500 mb-2">{isZh ? '总计' : 'Total'}</div>
                    {currentOrderBook?.asks.slice().reverse().map((order, index) => (
                      <div key={index} className="text-gray-900 py-1">
                        {order.total.toFixed(2)}
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </div>

            {/* 右侧：交易表单和最近交易 */}
            <div className="w-80 bg-white flex flex-col">
              {/* 交易表单 */}
              <div className="flex-1 p-4 border-b border-gray-200">
                <Tabs value={orderType} onValueChange={(value) => setOrderType(value as 'market' | 'limit')}>
                  <TabsList className="grid w-full grid-cols-2">
                    <TabsTrigger value="market">{isZh ? '市价' : 'Market'}</TabsTrigger>
                    <TabsTrigger value="limit">{isZh ? '限价' : 'Limit'}</TabsTrigger>
                  </TabsList>
                  
                  <TabsContent value="market" className="mt-4">
                    <div className="space-y-4">
                      <div className="flex space-x-2">
                        <Button
                          variant={side === 'buy' ? 'default' : 'outline'}
                          className="flex-1"
                          onClick={() => setSide('buy')}
                        >
                          {isZh ? '买入' : 'Buy'}
                        </Button>
                        <Button
                          variant={side === 'sell' ? 'default' : 'outline'}
                          className="flex-1"
                          onClick={() => setSide('sell')}
                        >
                          {isZh ? '卖出' : 'Sell'}
                        </Button>
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          {isZh ? '数量' : 'Amount'}
                        </label>
                        <Input
                          type="number"
                          placeholder="0.00"
                          value={amount}
                          onChange={(e) => setAmount(e.target.value)}
                        />
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          {isZh ? '总计' : 'Total'}
                        </label>
                        <Input
                          type="number"
                          placeholder="0.00"
                          value={total}
                          readOnly
                        />
                      </div>
                      
                      <Button 
                        className="w-full" 
                        size="lg"
                        onClick={handleOrderSubmit}
                        disabled={isSubmitting || !amount || (orderType === 'limit' && !price)}
                      >
                        {isSubmitting ? (
                          isZh ? '提交中...' : 'Submitting...'
                        ) : (
                          `${side === 'buy' ? (isZh ? '买入' : 'Buy') : (isZh ? '卖出' : 'Sell')} ${selectedPair}`
                        )}
                      </Button>
                    </div>
                  </TabsContent>
                  
                  <TabsContent value="limit" className="mt-4">
                    <div className="space-y-4">
                      <div className="flex space-x-2">
                        <Button
                          variant={side === 'buy' ? 'default' : 'outline'}
                          className="flex-1"
                          onClick={() => setSide('buy')}
                        >
                          {isZh ? '买入' : 'Buy'}
                        </Button>
                        <Button
                          variant={side === 'sell' ? 'default' : 'outline'}
                          className="flex-1"
                          onClick={() => setSide('sell')}
                        >
                          {isZh ? '卖出' : 'Sell'}
                        </Button>
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          {isZh ? '价格' : 'Price'}
                        </label>
                        <Input
                          type="number"
                          placeholder="0.00"
                          value={price}
                          onChange={(e) => setPrice(e.target.value)}
                        />
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          {isZh ? '数量' : 'Amount'}
                        </label>
                        <Input
                          type="number"
                          placeholder="0.00"
                          value={amount}
                          onChange={(e) => setAmount(e.target.value)}
                        />
                      </div>
                      
                      <div>
                        <label className="block text-sm font-medium text-gray-700 mb-2">
                          {isZh ? '总计' : 'Total'}
                        </label>
                        <Input
                          type="number"
                          placeholder="0.00"
                          value={total}
                          readOnly
                        />
                      </div>
                      
                      <Button 
                        className="w-full" 
                        size="lg"
                        onClick={handleOrderSubmit}
                        disabled={isSubmitting || !amount || (orderType === 'limit' && !price)}
                      >
                        {isSubmitting ? (
                          isZh ? '提交中...' : 'Submitting...'
                        ) : (
                          `${side === 'buy' ? (isZh ? '买入' : 'Buy') : (isZh ? '卖出' : 'Sell')} ${selectedPair}`
                        )}
                      </Button>
                    </div>
                  </TabsContent>
                </Tabs>
              </div>

              {/* 最近交易 */}
              <div className="p-4">
                <h3 className="text-lg font-semibold text-gray-900 mb-4">
                  {isZh ? '最近交易' : 'Recent Trades'}
                </h3>
                <div className="space-y-2">
                  {currentTrades.map((trade) => (
                    <div key={trade.id} className="flex justify-between items-center text-sm">
                      <span className={`font-medium ${
                        trade.type === 'buy' ? 'text-green-600' : 'text-red-600'
                      }`}>
                        ${trade.price.toFixed(4)}
                      </span>
                      <span className="text-gray-600">{trade.amount.toLocaleString()}</span>
                      <span className="text-gray-500">{trade.time}</span>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

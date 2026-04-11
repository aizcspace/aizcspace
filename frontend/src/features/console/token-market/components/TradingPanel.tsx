import React, { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Wallet, ArrowUpRight, ArrowDownRight, Zap
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { useToast } from '@/hooks/use-toast';
import type { TradingPair } from '../data';

interface TradingPanelProps {
  pair: TradingPair;
  userBalances: Record<string, number>;
  onOrderSuccess: () => void;
  formatNumber: (num: number, decimals?: number) => string;
  formatPrice: (price: number, decimals?: number) => string;
}

export const TradingPanel: React.FC<TradingPanelProps> = ({
  pair,
  userBalances,
  onOrderSuccess,
  formatNumber,
  formatPrice
}) => {
  const { toast } = useToast();
  const [side, setSide] = useState<'buy' | 'sell'>('buy');
  const [orderType, setOrderType] = useState<'market' | 'limit'>('market');
  const [amount, setAmount] = useState('');
  const [price, setPrice] = useState(pair.price.toString());
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [activeTab, setActiveTab] = useState('order');

  const baseBalance = userBalances[pair.baseToken] || 0;
  const quoteBalance = userBalances[pair.quoteToken] || 0;

  const handleAmountChange = (value: string) => {
    setAmount(value);
  };

  const handlePriceChange = (value: string) => {
    setPrice(value);
  };

  const calculateTotal = () => {
    const amt = parseFloat(amount) || 0;
    const prc = parseFloat(price) || pair.price;
    return amt * prc;
  };

  const setPercentage = (percentage: number) => {
    const balance = side === 'buy' ? quoteBalance : baseBalance;
    const priceValue = parseFloat(price) || pair.price;
    const maxAmount = side === 'buy' ? balance / priceValue : balance;
    setAmount((maxAmount * percentage).toFixed(4));
  };

  const handleSubmit = async () => {
    if (!amount || parseFloat(amount) <= 0) {
      toast({ title: '请输入有效的数量', variant: 'destructive' });
      return;
    }

    if (orderType === 'limit' && (!price || parseFloat(price) <= 0)) {
      toast({ title: '请输入有效的价格', variant: 'destructive' });
      return;
    }

    const total = calculateTotal();
    if (side === 'buy' && total > quoteBalance) {
      toast({ title: '余额不足', description: `需要 ${formatNumber(total)} ${pair.quoteToken}`, variant: 'destructive' });
      return;
    }

    if (side === 'sell' && parseFloat(amount) > baseBalance) {
      toast({ title: '余额不足', description: `需要 ${amount} ${pair.baseToken}`, variant: 'destructive' });
      return;
    }

    setIsSubmitting(true);
    try {
      await new Promise(resolve => setTimeout(resolve, 1000));
      toast({
        title: `${side === 'buy' ? '买入' : '卖出'}订单提交成功`,
        description: `${amount} ${pair.baseToken} @ ${orderType === 'limit' ? price : '市价'}`,
      });
      setAmount('');
      onOrderSuccess();
    } catch (error) {
      toast({ title: '订单提交失败', variant: 'destructive' });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
            <Wallet className="w-5 h-5 text-white" />
          </div>
          <div>
            <h3 className="text-lg font-semibold text-white">交易面板</h3>
            <p className="text-sm text-gray-500">{pair.symbol}</p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Badge variant="outline" className="border-white/10 text-gray-400">
            24h: {pair.priceChange24h >= 0 ? '+' : ''}{pair.priceChange24h.toFixed(2)}%
          </Badge>
          <Badge variant="outline" className="border-white/10 text-gray-400">
            费率: {(pair.fee * 100).toFixed(2)}%
          </Badge>
        </div>
      </div>

      <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
        <TabsList className="bg-slate-800/50 p-1 rounded-xl border border-white/10 w-full">
          <TabsTrigger value="order" className="flex-1 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
            下单
          </TabsTrigger>
          <TabsTrigger value="orders" className="flex-1 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
            当前委托
          </TabsTrigger>
          <TabsTrigger value="positions" className="flex-1 rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-cyan-500 data-[state=active]:text-white">
            持仓
          </TabsTrigger>
        </TabsList>

        <TabsContent value="order" className="mt-4 space-y-4">
          {/* Buy/Sell Toggle */}
          <div className="grid grid-cols-2 gap-3">
            <Button
              variant={side === 'buy' ? 'default' : 'outline'}
              onClick={() => setSide('buy')}
              className={`h-12 rounded-xl font-medium ${
                side === 'buy'
                  ? 'bg-gradient-to-r from-emerald-500 to-teal-500 hover:from-emerald-600 hover:to-teal-600 text-white'
                  : 'border-white/10 bg-white/5 hover:bg-white/10 text-gray-300'
              }`}
            >
              <ArrowDownRight className="w-4 h-4 mr-2" />
              买入
            </Button>
            <Button
              variant={side === 'sell' ? 'default' : 'outline'}
              onClick={() => setSide('sell')}
              className={`h-12 rounded-xl font-medium ${
                side === 'sell'
                  ? 'bg-gradient-to-r from-red-500 to-rose-500 hover:from-red-600 hover:to-rose-600 text-white'
                  : 'border-white/10 bg-white/5 hover:bg-white/10 text-gray-300'
              }`}
            >
              <ArrowUpRight className="w-4 h-4 mr-2" />
              卖出
            </Button>
          </div>

          {/* Order Type */}
          <div>
            <label className="text-sm text-gray-400 mb-2 block">订单类型</label>
            <Select value={orderType} onValueChange={(value: 'market' | 'limit') => setOrderType(value)}>
              <SelectTrigger className="h-11 rounded-xl border-white/10 bg-slate-900/50 text-white">
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="bg-slate-900 border-white/10">
                <SelectItem value="market">市价单</SelectItem>
                <SelectItem value="limit">限价单</SelectItem>
              </SelectContent>
            </Select>
          </div>

          {/* Price Input (for limit orders) */}
          {orderType === 'limit' && (
            <div>
              <label className="text-sm text-gray-400 mb-2 block">
                价格 ({pair.quoteToken})
              </label>
              <div className="relative">
                <Input
                  type="number"
                  placeholder="0.00"
                  value={price}
                  onChange={(e) => handlePriceChange(e.target.value)}
                  className="h-11 rounded-xl border-white/10 bg-slate-900/50 text-white placeholder:text-gray-500"
                />
                <span className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 text-sm">
                  {pair.quoteToken}
                </span>
              </div>
              <div className="flex gap-2 mt-2">
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => handlePriceChange((pair.price * 0.99).toFixed(pair.price < 1 ? 6 : 4))}
                  className="flex-1 text-xs rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white"
                >
                  -1%
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => handlePriceChange(pair.price.toFixed(pair.price < 1 ? 6 : 4))}
                  className="flex-1 text-xs rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white"
                >
                  当前价
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => handlePriceChange((pair.price * 1.01).toFixed(pair.price < 1 ? 6 : 4))}
                  className="flex-1 text-xs rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white"
                >
                  +1%
                </Button>
              </div>
            </div>
          )}

          {/* Amount Input */}
          <div>
            <label className="text-sm text-gray-400 mb-2 block">
              数量 ({pair.baseToken})
            </label>
            <div className="relative">
              <Input
                type="number"
                placeholder="0.00"
                value={amount}
                onChange={(e) => handleAmountChange(e.target.value)}
                className="h-11 rounded-xl border-white/10 bg-slate-900/50 text-white placeholder:text-gray-500"
              />
              <span className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 text-sm">
                {pair.baseToken}
              </span>
            </div>
            <div className="flex gap-2 mt-2">
              {['25%', '50%', '75%', '100%'].map((pct) => (
                <Button
                  key={pct}
                  size="sm"
                  variant="outline"
                  onClick={() => setPercentage(parseInt(pct) / 100)}
                  className="flex-1 text-xs rounded-lg border-white/10 bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white"
                >
                  {pct}
                </Button>
              ))}
            </div>
          </div>

          {/* Total */}
          <div className="p-4 rounded-xl bg-white/5 border border-white/10">
            <div className="flex justify-between text-sm mb-2">
              <span className="text-gray-400">预估金额</span>
              <span className="text-white font-medium">{formatNumber(calculateTotal())} {pair.quoteToken}</span>
            </div>
            <div className="flex justify-between text-sm mb-2">
              <span className="text-gray-400">手续费 ({(pair.fee * 100).toFixed(2)}%)</span>
              <span className="text-white font-medium">{formatNumber(calculateTotal() * pair.fee)} {pair.quoteToken}</span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-gray-400">实付金额</span>
              <span className="text-white font-medium">{formatNumber(calculateTotal() * (1 + pair.fee))} {pair.quoteToken}</span>
            </div>
          </div>

          {/* Submit Button */}
          <Button
            onClick={handleSubmit}
            disabled={isSubmitting}
            className={`w-full h-12 rounded-xl text-white font-medium shadow-lg transition-all duration-300 ${
              side === 'buy'
                ? 'bg-gradient-to-r from-emerald-500 to-teal-500 hover:from-emerald-600 hover:to-teal-600 shadow-emerald-500/25'
                : 'bg-gradient-to-r from-red-500 to-rose-500 hover:from-red-600 hover:to-rose-600 shadow-red-500/25'
            }`}
          >
            {isSubmitting ? '处理中...' : `${side === 'buy' ? '买入' : '卖出'} ${pair.baseToken}`}
          </Button>

          {/* Balance Info */}
          <div className="pt-4 border-t border-white/10 space-y-2">
            <div className="flex justify-between items-center">
              <span className="text-sm text-gray-400">可用 {pair.quoteToken}</span>
              <span className="text-white font-medium">{quoteBalance.toLocaleString()} {pair.quoteToken}</span>
            </div>
            <div className="flex justify-between items-center">
              <span className="text-sm text-gray-400">可用 {pair.baseToken}</span>
              <span className="text-white font-medium">{baseBalance.toLocaleString()} {pair.baseToken}</span>
            </div>
          </div>
        </TabsContent>

        <TabsContent value="orders" className="mt-4">
          <div className="text-center py-12">
            <Zap className="w-12 h-12 text-gray-600 mx-auto mb-4" />
            <p className="text-gray-500">暂无当前委托</p>
            <p className="text-sm text-gray-600 mt-1">您可以在下单后在这里查看委托</p>
          </div>
        </TabsContent>

        <TabsContent value="positions" className="mt-4">
          <div className="text-center py-12">
            <Zap className="w-12 h-12 text-gray-600 mx-auto mb-4" />
            <p className="text-gray-500">暂无持仓</p>
            <p className="text-sm text-gray-600 mt-1">交易后将显示您的持仓信息</p>
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
};

export default TradingPanel;

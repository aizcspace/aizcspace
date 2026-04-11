import React, { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useLanguage } from '@/context/LanguageContext';

interface TradeFormData {
  pair: string;
  side: 'buy' | 'sell';
  type: 'market' | 'limit';
  amount: number;
  price?: number;
  stopPrice?: number;
  leverage?: number;
}

interface TradingFormProps {
  selectedPair: string;
  currentPrice: number;
  onTrade: (formData: TradeFormData) => void;
}

export const TradingForm: React.FC<TradingFormProps> = ({
  selectedPair,
  currentPrice,
  onTrade
}) => {
  const { isZh } = useLanguage();
  
  const [formData, setFormData] = useState<TradeFormData>({
    pair: selectedPair,
    side: 'buy',
    type: 'market',
    amount: 0,
    price: currentPrice,
    leverage: 1
  });

  const handleInputChange = (field: keyof TradeFormData, value: string | number) => {
    setFormData(prev => ({
      ...prev,
      [field]: value
    }));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onTrade(formData);
  };

  const formatPrice = (price: number) => {
    return selectedPair.includes('BTC') ? price.toFixed(2) : price.toFixed(4);
  };

  const calculateTotal = () => {
    if (formData.type === 'market') {
      return (formData.amount * currentPrice).toFixed(2);
    }
    return (formData.amount * (formData.price || 0)).toFixed(2);
  };

  return (
    <div className="p-4 border-b border-gray-200">
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-bold text-gray-900">
          {isZh ? '交易' : 'Trade'}
        </h3>
        <Badge className="bg-gradient-to-r from-blue-100 to-purple-100 text-blue-700 border-blue-200 px-2 py-1 rounded-full font-bold text-xs shadow-md">
          {selectedPair}
        </Badge>
      </div>
      
      <Tabs defaultValue="buy" className="w-full">
        <TabsList className="grid grid-cols-2 w-full mb-4">
          <TabsTrigger 
            value="buy" 
            className="rounded-lg font-bold text-sm py-2"
            onClick={() => handleInputChange('side', 'buy')}
          >
            {isZh ? '买入' : 'Buy'}
          </TabsTrigger>
          <TabsTrigger 
            value="sell" 
            className="rounded-lg font-bold text-sm py-2"
            onClick={() => handleInputChange('side', 'sell')}
          >
            {isZh ? '卖出' : 'Sell'}
          </TabsTrigger>
        </TabsList>
        
        <TabsContent value="buy" className="space-y-4">
          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                {isZh ? '订单类型' : 'Order Type'}
              </label>
              <Tabs defaultValue="market" className="w-full">
                <TabsList className="grid grid-cols-2 w-full">
                  <TabsTrigger 
                    value="market" 
                    className="text-xs"
                    onClick={() => handleInputChange('type', 'market')}
                  >
                    {isZh ? '市价' : 'Market'}
                  </TabsTrigger>
                  <TabsTrigger 
                    value="limit" 
                    className="text-xs"
                    onClick={() => handleInputChange('type', 'limit')}
                  >
                    {isZh ? '限价' : 'Limit'}
                  </TabsTrigger>
                </TabsList>
              </Tabs>
            </div>
            
            {formData.type === 'limit' && (
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  {isZh ? '限价' : 'Limit Price'}
                </label>
                <Input
                  type="number"
                  step="0.0001"
                  value={formData.price || ''}
                  onChange={(e) => handleInputChange('price', parseFloat(e.target.value) || 0)}
                  placeholder={formatPrice(currentPrice)}
                  className="w-full"
                />
              </div>
            )}
            
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                {isZh ? '数量' : 'Amount'}
              </label>
              <Input
                type="number"
                step="0.01"
                value={formData.amount || ''}
                onChange={(e) => handleInputChange('amount', parseFloat(e.target.value) || 0)}
                placeholder="0.00"
                className="w-full"
              />
            </div>
            
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                {isZh ? '杠杆' : 'Leverage'}
              </label>
              <Input
                type="number"
                min="1"
                max="100"
                value={formData.leverage || 1}
                onChange={(e) => handleInputChange('leverage', parseInt(e.target.value) || 1)}
                className="w-full"
              />
            </div>
            
            <div className="p-3 bg-gray-50 rounded-lg">
              <div className="flex justify-between text-sm">
                <span className="text-gray-600">{isZh ? '总计' : 'Total'}</span>
                <span className="font-mono font-bold">${calculateTotal()}</span>
              </div>
            </div>
            
            <Button 
              type="submit" 
              className="w-full bg-gradient-to-r from-green-500 to-emerald-600 hover:from-green-600 hover:to-emerald-700 text-white font-bold py-3 rounded-xl shadow-lg hover:shadow-xl transition-all duration-200"
            >
              {isZh ? '买入' : 'Buy'} {selectedPair}
            </Button>
          </form>
        </TabsContent>
        
        <TabsContent value="sell" className="space-y-4">
          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                {isZh ? '订单类型' : 'Order Type'}
              </label>
              <Tabs defaultValue="market" className="w-full">
                <TabsList className="grid grid-cols-2 w-full">
                  <TabsTrigger 
                    value="market" 
                    className="text-xs"
                    onClick={() => handleInputChange('type', 'market')}
                  >
                    {isZh ? '市价' : 'Market'}
                  </TabsTrigger>
                  <TabsTrigger 
                    value="limit" 
                    className="text-xs"
                    onClick={() => handleInputChange('type', 'limit')}
                  >
                    {isZh ? '限价' : 'Limit'}
                  </TabsTrigger>
                </TabsList>
              </Tabs>
            </div>
            
            {formData.type === 'limit' && (
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  {isZh ? '限价' : 'Limit Price'}
                </label>
                <Input
                  type="number"
                  step="0.0001"
                  value={formData.price || ''}
                  onChange={(e) => handleInputChange('price', parseFloat(e.target.value) || 0)}
                  placeholder={formatPrice(currentPrice)}
                  className="w-full"
                />
              </div>
            )}
            
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                {isZh ? '数量' : 'Amount'}
              </label>
              <Input
                type="number"
                step="0.01"
                value={formData.amount || ''}
                onChange={(e) => handleInputChange('amount', parseFloat(e.target.value) || 0)}
                placeholder="0.00"
                className="w-full"
              />
            </div>
            
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                {isZh ? '杠杆' : 'Leverage'}
              </label>
              <Input
                type="number"
                min="1"
                max="100"
                value={formData.leverage || 1}
                onChange={(e) => handleInputChange('leverage', parseInt(e.target.value) || 1)}
                className="w-full"
              />
            </div>
            
            <div className="p-3 bg-gray-50 rounded-lg">
              <div className="flex justify-between text-sm">
                <span className="text-gray-600">{isZh ? '总计' : 'Total'}</span>
                <span className="font-mono font-bold">${calculateTotal()}</span>
              </div>
            </div>
            
            <Button 
              type="submit" 
              className="w-full bg-gradient-to-r from-red-500 to-pink-600 hover:from-red-600 hover:to-pink-700 text-white font-bold py-3 rounded-xl shadow-lg hover:shadow-xl transition-all duration-200"
            >
              {isZh ? '卖出' : 'Sell'} {selectedPair}
            </Button>
          </form>
        </TabsContent>
      </Tabs>
    </div>
  );
};
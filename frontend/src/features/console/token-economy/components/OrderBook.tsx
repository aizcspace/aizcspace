import React from 'react';
import { BarChart3 } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useLanguage } from '@/context/LanguageContext';

interface Order {
  price: number;
  amount: number;
  total: number;
}

interface OrderBookData {
  bids: Order[];
  asks: Order[];
}

interface OrderBookProps {
  orderBook: OrderBookData | null;
  selectedPair: string;
}

export const OrderBook: React.FC<OrderBookProps> = ({
  orderBook,
  selectedPair
}) => {
  const { isZh } = useLanguage();

  const scrollbarHide = {
    scrollbarWidth: 'none' as const,
    msOverflowStyle: 'none' as const,
    '&::-webkit-scrollbar': {
      display: 'none'
    }
  };

  const formatPrice = (price: number) => {
    return selectedPair.includes('BTC') ? price.toFixed(2) : price.toFixed(4);
  };

  return (
    <div className="p-4 border-t border-gray-200 flex flex-col" style={{ height: '40%' }}>
      <div className="flex items-center justify-between mb-3">
        <h3 className="text-base font-bold text-gray-900 flex items-center">
          <BarChart3 className="w-4 h-4 mr-2 text-orange-600" />
          {isZh ? '订单簿' : 'Order Book'}
        </h3>
        <Badge className="bg-gradient-to-r from-orange-100 to-red-100 text-orange-700 border-orange-200 px-2 py-1 rounded-full font-bold text-xs shadow-sm">
          {selectedPair}
        </Badge>
      </div>
      
      <Tabs defaultValue="asks" className="flex-1 flex flex-col min-h-0">
        <TabsList className="grid grid-cols-2 w-full mb-2">
          <TabsTrigger value="asks" className="rounded-md font-bold text-sm py-1.5">
            {isZh ? '卖盘' : 'Asks'}
          </TabsTrigger>
          <TabsTrigger value="bids" className="rounded-md font-bold text-sm py-1.5">
            {isZh ? '买盘' : 'Bids'}
          </TabsTrigger>
        </TabsList>
        
        <TabsContent value="asks" className="mt-2 flex-1 flex flex-col min-h-0">
          <div className="flex-1 flex flex-col min-h-0">
            <div className="grid grid-cols-[1fr_1fr_1fr] gap-2 text-xs text-gray-600 font-bold mb-2 px-2 py-1.5 bg-gradient-to-r from-red-50 to-pink-50 rounded-lg">
              <div className="text-left">{isZh ? '价格' : 'Price'}</div>
              <div className="text-center">{isZh ? '数量' : 'Amount'}</div>
              <div className="text-right">{isZh ? '总计' : 'Total'}</div>
            </div>
            <div className="space-y-0.5 flex-1 overflow-y-auto min-h-0" style={scrollbarHide}>
              {orderBook?.asks.slice().reverse().slice(0, 20).map((order: Order, index: number) => (
                <div key={`ask-${index}`} className="grid grid-cols-[1fr_1fr_1fr] gap-2 text-xs py-1.5 px-2 rounded cursor-pointer hover:bg-red-50">
                  <div className="text-left text-red-600 font-mono font-bold">
                    ${formatPrice(order.price)}
                  </div>
                  <div className="text-center text-gray-900 font-mono font-medium">
                    {order.amount.toLocaleString()}
                  </div>
                  <div className="text-right text-gray-900 font-mono font-medium">
                    ${order.total.toFixed(2)}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </TabsContent>

        <TabsContent value="bids" className="mt-2 flex-1 flex flex-col min-h-0">
          <div className="flex-1 flex flex-col min-h-0">
            <div className="grid grid-cols-[1fr_1fr_1fr] gap-2 text-xs text-gray-600 font-bold mb-2 px-2 py-1.5 bg-gradient-to-r from-green-50 to-emerald-50 rounded-lg">
              <div className="text-left">{isZh ? '价格' : 'Price'}</div>
              <div className="text-center">{isZh ? '数量' : 'Amount'}</div>
              <div className="text-right">{isZh ? '总计' : 'Total'}</div>
            </div>
            <div className="space-y-0.5 flex-1 overflow-y-auto min-h-0" style={scrollbarHide}>
              {orderBook?.bids.slice().reverse().slice(0, 20).map((order: Order, index: number) => (
                <div key={`bid-${index}`} className="grid grid-cols-[1fr_1fr_1fr] gap-2 text-xs py-1.5 px-2 rounded cursor-pointer hover:bg-green-50">
                  <div className="text-left text-green-600 font-mono font-bold">
                    ${formatPrice(order.price)}
                  </div>
                  <div className="text-center text-gray-900 font-mono font-medium">
                    {order.amount.toLocaleString()}
                  </div>
                  <div className="text-right text-gray-900 font-mono font-medium">
                    ${order.total.toFixed(2)}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
};
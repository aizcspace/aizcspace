import React from 'react';
import { Wallet } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';

interface WalletBalance {
  [currency: string]: number;
}

interface WalletBalanceProps {
  balances: WalletBalance;
  totalValue: number;
}

export const WalletBalance: React.FC<WalletBalanceProps> = ({
  balances,
  totalValue
}) => {
  const { isZh } = useLanguage();

  const formatBalance = (balance: number) => {
    if (balance >= 1000000) return `${(balance / 1000000).toFixed(1)}M`;
    if (balance >= 1000) return `${(balance / 1000).toFixed(1)}K`;
    return balance.toFixed(2);
  };

  const getCurrencyIcon = (currency: string) => {
    const icons: { [key: string]: string } = {
      'USDT': '💵',
      'AIZC': '🚀',
      'PROJ': '📈',
      'EQUITY': '🏛️',
      'BTC': '₿',
      'ETH': 'Ξ',
      'SOL': '◎',
      'ADA': '₳',
      'DOT': '●',
      'MATIC': '⬟',
      'AVAX': '🔺',
      'LINK': '🔗',
      'UNI': '🦄',
      'AAVE': '👻',
      'COMP': '🏦',
      'MKR': '🏭',
      'SNX': '⚡',
      'YFI': '💰',
      'CRV': '🌊',
      'BAL': '⚖️',
      'LTC': 'Ł',
      'BCH': '₿',
      'XRP': '✕',
      'DOGE': 'Ð',
      'SHIB': '🐕',
      'PEPE': '🐸',
      'FLOKI': '🐕',
      'BONK': '🦴',
      'WIF': '🐕'
    };
    return icons[currency] || '💰';
  };

  return (
    <div className="p-4 border-b border-gray-200">
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-bold text-gray-900 flex items-center">
          <Wallet className="w-5 h-5 mr-2 text-green-600" />
          {isZh ? '钱包余额' : 'Wallet Balance'}
        </h3>
        <Badge className="bg-gradient-to-r from-green-100 to-emerald-100 text-green-700 border-green-200 px-2 py-1 rounded-full font-bold text-xs shadow-md">
          <div className="w-2 h-2 bg-green-500 rounded-full mr-1 animate-pulse"></div>
          {isZh ? '已连接' : 'Connected'}
        </Badge>
      </div>
      
      <div className="mb-4 p-4 bg-gradient-to-r from-green-50 to-emerald-50 rounded-xl border border-green-200">
        <div className="text-sm text-gray-600 mb-1">{isZh ? '总价值' : 'Total Value'}</div>
        <div className="text-2xl font-bold text-green-700">${totalValue.toLocaleString()}</div>
      </div>
      
      <div className="space-y-2 max-h-64 overflow-y-auto" style={{ scrollbarWidth: 'none', msOverflowStyle: 'none' } as any}>
        {Object.entries(balances).map(([currency, balance]) => (
          <div key={currency} className="flex justify-between items-center p-3 bg-gradient-to-r from-gray-50 to-blue-50 rounded-xl border-0 shadow-lg hover:shadow-xl hover:scale-105 transition-all duration-300 group">
            <div className="flex items-center">
              <div className="w-8 h-8 bg-gradient-to-br from-blue-500 to-purple-600 rounded-xl flex items-center justify-center text-white text-sm font-bold mr-3 shadow-lg group-hover:scale-110 transition-transform duration-300">
                {getCurrencyIcon(currency)}
              </div>
              <div>
                <div className="font-bold text-gray-900 text-sm">{currency}</div>
                <div className="text-xs text-gray-500">{isZh ? '余额' : 'Balance'}</div>
              </div>
            </div>
            <div className="text-right">
              <div className="font-mono font-bold text-sm text-gray-900">
                {formatBalance(balance)}
              </div>
              <div className="text-xs text-gray-500">
                ${(balance * (currency === 'USDT' ? 1 : Math.random() * 100)).toFixed(2)}
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
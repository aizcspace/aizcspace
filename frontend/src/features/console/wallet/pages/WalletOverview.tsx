import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Wallet,
  ArrowUpRight,
  ArrowDownLeft,
  Copy,
  QrCode,
  RefreshCw,
  Plus,
  Eye,
  EyeOff,
  TrendingUp,
  TrendingDown,
  DollarSign,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';
import { cn } from '@/lib/utils';

// Animation component
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// GlassCard component
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={cn(
    'relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl',
    hover && 'group hover:border-white/20 transition-all duration-500',
    className
  )}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

interface WalletData {
  id: string;
  name: string;
  address: string;
  balance: number;
  change24h: number;
  tokens: Array<{
    symbol: string;
    name: string;
    balance: number;
    price: number;
    change24h: number;
  }>;
}

interface WalletOverviewProps {
  wallets?: WalletData[];
}

export function WalletOverview({
  wallets = [
    {
      id: '1',
      name: 'Main Wallet',
      address: '0x1234...5678',
      balance: 12500.50,
      change24h: 5.2,
      tokens: [
        { symbol: 'ETH', name: 'Ethereum', balance: 2.5, price: 3500, change24h: 3.2 },
        { symbol: 'USDC', name: 'USD Coin', balance: 3750, price: 1, change24h: 0 },
        { symbol: 'GAAS', name: 'GAAS Token', balance: 5000, price: 0.75, change24h: 8.5 },
      ],
    },
    {
      id: '2',
      name: 'Trading Wallet',
      address: '0xabcd...efgh',
      balance: 3500.00,
      change24h: -2.1,
      tokens: [
        { symbol: 'ETH', name: 'Ethereum', balance: 0.5, price: 3500, change24h: 3.2 },
        { symbol: 'USDT', name: 'Tether', balance: 1750, price: 1, change24h: 0 },
      ],
    },
  ],
}: WalletOverviewProps) {
  const { isZh } = useLanguage();
  const [selectedWallet, setSelectedWallet] = useState<string>(wallets[0]?.id || '');
  const [showBalance, setShowBalance] = useState(true);

  const currentWallet = wallets.find(w => w.id === selectedWallet) || wallets[0];
  const totalBalance = wallets.reduce((sum, w) => sum + w.balance, 0);

  const copyAddress = (address: string) => {
    navigator.clipboard.writeText(address);
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">
              {isZh ? '钱包概览' : 'Wallet Overview'}
            </h1>
            <p className="text-slate-400 mt-1">
              {isZh ? '管理您的加密资产和钱包' : 'Manage your crypto assets and wallets'}
            </p>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" className="border-slate-700 text-slate-300">
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '添加钱包' : 'Add Wallet'}
            </Button>
          </div>
        </div>
      </FadeIn>

      {/* Total Balance */}
      <FadeIn delay={0.1}>
        <GlassCard className="p-6">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-2">
              <Wallet className="w-5 h-5 text-slate-400" />
              <span className="text-slate-400">{isZh ? '总资产' : 'Total Balance'}</span>
            </div>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setShowBalance(!showBalance)}
              className="text-slate-400"
            >
              {showBalance ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
            </Button>
          </div>
          <div className="flex items-baseline gap-3">
            <span className="text-4xl font-bold text-white">
              {showBalance ? `$${totalBalance.toLocaleString('en-US', { minimumFractionDigits: 2 })}` : '****'}
            </span>
            <Badge className="bg-emerald-500/10 text-emerald-400">
              <TrendingUp className="w-3 h-3 mr-1" />
              +5.2%
            </Badge>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Wallet Selector */}
      <FadeIn delay={0.2}>
        <div className="flex gap-2 overflow-x-auto pb-2">
          {wallets.map((wallet) => (
            <Button
              key={wallet.id}
              variant={selectedWallet === wallet.id ? 'default' : 'outline'}
              onClick={() => setSelectedWallet(wallet.id)}
              className={cn(
                selectedWallet === wallet.id
                  ? 'bg-gradient-to-r from-blue-500 to-purple-500'
                  : 'border-slate-700 text-slate-300 hover:bg-slate-800'
              )}
            >
              <Wallet className="w-4 h-4 mr-2" />
              {wallet.name}
            </Button>
          ))}
        </div>
      </FadeIn>

      {/* Current Wallet Details */}
      {currentWallet && (
        <FadeIn delay={0.3}>
          <GlassCard className="p-6">
            <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-4 mb-6">
              <div>
                <h2 className="text-xl font-semibold text-white">{currentWallet.name}</h2>
                <div className="flex items-center gap-2 mt-1">
                  <span className="text-slate-400 text-sm">{currentWallet.address}</span>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => copyAddress(currentWallet.address)}
                    className="h-auto p-1 text-slate-400 hover:text-white"
                  >
                    <Copy className="w-4 h-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-auto p-1 text-slate-400 hover:text-white"
                  >
                    <QrCode className="w-4 h-4" />
                  </Button>
                </div>
              </div>
              <div className="flex gap-2">
                <Button className="bg-gradient-to-r from-emerald-500 to-teal-500">
                  <ArrowDownLeft className="w-4 h-4 mr-2" />
                  {isZh ? '接收' : 'Receive'}
                </Button>
                <Button className="bg-gradient-to-r from-blue-500 to-cyan-500">
                  <ArrowUpRight className="w-4 h-4 mr-2" />
                  {isZh ? '发送' : 'Send'}
                </Button>
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
              <div className="bg-slate-800/50 rounded-xl p-4">
                <p className="text-slate-400 text-sm">{isZh ? '余额' : 'Balance'}</p>
                <p className="text-2xl font-bold text-white">
                  ${currentWallet.balance.toLocaleString('en-US', { minimumFractionDigits: 2 })}
                </p>
              </div>
              <div className="bg-slate-800/50 rounded-xl p-4">
                <p className="text-slate-400 text-sm">{isZh ? '24H 变化' : '24H Change'}</p>
                <div className={cn(
                  'flex items-center text-xl font-semibold',
                  currentWallet.change24h >= 0 ? 'text-emerald-400' : 'text-red-400'
                )}>
                  {currentWallet.change24h >= 0 ? (
                    <TrendingUp className="w-5 h-5 mr-1" />
                  ) : (
                    <TrendingDown className="w-5 h-5 mr-1" />
                  )}
                  {Math.abs(currentWallet.change24h)}%
                </div>
              </div>
              <div className="bg-slate-800/50 rounded-xl p-4">
                <p className="text-slate-400 text-sm">{isZh ? '代币数量' : 'Token Count'}</p>
                <p className="text-2xl font-bold text-white">{currentWallet.tokens.length}</p>
              </div>
            </div>
          </GlassCard>
        </FadeIn>
      )}

      {/* Token List */}
      <FadeIn delay={0.4}>
        <h2 className="text-lg font-semibold text-white mb-4">
          {isZh ? '代币资产' : 'Token Assets'}
        </h2>
        <div className="space-y-3">
          {currentWallet?.tokens.map((token, index) => {
            const value = token.balance * token.price;
            return (
              <GlassCard key={token.symbol} className="p-4">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-4">
                    <div className="w-10 h-10 rounded-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                      <span className="text-white font-bold text-sm">{token.symbol.slice(0, 2)}</span>
                    </div>
                    <div>
                      <p className="text-white font-medium">{token.name}</p>
                      <p className="text-slate-400 text-sm">{token.balance} {token.symbol}</p>
                    </div>
                  </div>
                  <div className="text-right">
                    <p className="text-white font-medium">
                      ${value.toLocaleString('en-US', { minimumFractionDigits: 2 })}
                    </p>
                    <div className={cn(
                      'flex items-center justify-end text-sm',
                      token.change24h >= 0 ? 'text-emerald-400' : 'text-red-400'
                    )}>
                      {token.change24h >= 0 ? '+' : ''}{token.change24h}%
                    </div>
                  </div>
                </div>
              </GlassCard>
            );
          })}
        </div>
      </FadeIn>
    </div>
  );
}

export default WalletOverview;

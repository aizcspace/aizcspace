import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  ArrowRight,
  ArrowLeftRight,
  Wallet,
  Clock,
  CheckCircle,
  AlertCircle,
  ChevronDown,
  ExternalLink,
  RefreshCw,
  Shield,
  Zap,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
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

interface BridgeTransaction {
  id: string;
  date: string;
  fromChain: string;
  toChain: string;
  token: string;
  amount: number;
  status: 'pending' | 'completed' | 'failed';
  txHash: string;
}

interface BridgePageProps {
  recentTransactions?: BridgeTransaction[];
}

export function BridgePage({
  recentTransactions = [
    { id: '1', date: '2026-03-30 14:30', fromChain: 'Ethereum', toChain: 'Aptos', token: 'USDC', amount: 1000, status: 'completed', txHash: '0xabc...' },
    { id: '2', date: '2026-03-29 10:15', fromChain: 'BSC', toChain: 'Ethereum', token: 'USDT', amount: 500, status: 'completed', txHash: '0xdef...' },
    { id: '3', date: '2026-03-28 16:45', fromChain: 'Ethereum', toChain: 'Aptos', token: 'ETH', amount: 0.5, status: 'pending', txHash: '0xghi...' },
  ],
}: BridgePageProps) {
  const { isZh } = useLanguage();
  const [fromChain, setFromChain] = useState('ethereum');
  const [toChain, setToChain] = useState('aptos');
  const [selectedToken, setSelectedToken] = useState('USDC');
  const [amount, setAmount] = useState('');

  const chains = [
    { id: 'ethereum', name: 'Ethereum', icon: 'ETH', color: 'from-blue-500 to-cyan-500' },
    { id: 'aptos', name: 'Aptos', icon: 'APT', color: 'from-emerald-500 to-teal-500' },
    { id: 'bsc', name: 'BSC', icon: 'BNB', color: 'from-amber-500 to-orange-500' },
    { id: 'arbitrum', name: 'Arbitrum', icon: 'ARB', color: 'from-purple-500 to-pink-500' },
  ];

  const tokens = ['USDC', 'USDT', 'ETH', 'WBTC'];

  const handleSwapChains = () => {
    const temp = fromChain;
    setFromChain(toChain);
    setToChain(temp);
  };

  const fromChainData = chains.find(c => c.id === fromChain);
  const toChainData = chains.find(c => c.id === toChain);

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">
              {isZh ? '跨链桥' : 'Cross-Chain Bridge'}
            </h1>
            <p className="text-slate-400 mt-1">
              {isZh ? '在不同区块链之间安全转移资产' : 'Securely transfer assets between different blockchains'}
            </p>
          </div>
          <div className="flex gap-2">
            <Button variant="outline" className="border-slate-700 text-slate-300">
              <RefreshCw className="w-4 h-4 mr-2" />
              {isZh ? '刷新' : 'Refresh'}
            </Button>
          </div>
        </div>
      </FadeIn>

      {/* Bridge Card */}
      <FadeIn delay={0.1}>
        <GlassCard className="p-6 max-w-2xl mx-auto">
          {/* From Chain */}
          <div className="space-y-4">
            <div className="flex items-center justify-between">
              <Label className="text-slate-300">{isZh ? '从' : 'From'}</Label>
              <Badge variant="secondary" className="bg-slate-800 text-slate-400">
                <Wallet className="w-3 h-3 mr-1" />
                {isZh ? '余额' : 'Balance'}: 1,000 USDC
              </Badge>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <Select value={fromChain} onValueChange={setFromChain}>
                <SelectTrigger className="bg-slate-800/50 border-slate-700 text-white">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-slate-700">
                  {chains.map((chain) => (
                    <SelectItem key={chain.id} value={chain.id} className="text-white">
                      <div className="flex items-center gap-2">
                        <div className={cn(
                          'w-6 h-6 rounded-full bg-gradient-to-br flex items-center justify-center text-xs',
                          chain.color
                        )}>
                          {chain.icon.slice(0, 2)}
                        </div>
                        {chain.name}
                      </div>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <Select value={selectedToken} onValueChange={setSelectedToken}>
                <SelectTrigger className="bg-slate-800/50 border-slate-700 text-white">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-slate-700">
                  {tokens.map((token) => (
                    <SelectItem key={token} value={token} className="text-white">
                      {token}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <Input
              type="number"
              placeholder="0.00"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              className="bg-slate-800/50 border-slate-700 text-white text-2xl h-16"
            />
          </div>

          {/* Swap Button */}
          <div className="flex justify-center -my-2 relative z-10">
            <Button
              variant="outline"
              size="icon"
              onClick={handleSwapChains}
              className="rounded-full border-slate-600 bg-slate-800 hover:bg-slate-700"
            >
              <ArrowLeftRight className="w-5 h-5 text-slate-400" />
            </Button>
          </div>

          {/* To Chain */}
          <div className="space-y-4">
            <Label className="text-slate-300">{isZh ? '到' : 'To'}</Label>
            <div className="grid grid-cols-2 gap-4">
              <Select value={toChain} onValueChange={setToChain}>
                <SelectTrigger className="bg-slate-800/50 border-slate-700 text-white">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent className="bg-slate-800 border-slate-700">
                  {chains.filter(c => c.id !== fromChain).map((chain) => (
                    <SelectItem key={chain.id} value={chain.id} className="text-white">
                      <div className="flex items-center gap-2">
                        <div className={cn(
                          'w-6 h-6 rounded-full bg-gradient-to-br flex items-center justify-center text-xs',
                          chain.color
                        )}>
                          {chain.icon.slice(0, 2)}
                        </div>
                        {chain.name}
                      </div>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <div className="bg-slate-800/50 border border-slate-700 rounded-md flex items-center px-3 text-white">
                {selectedToken}
              </div>
            </div>
            <div className="bg-slate-800/30 rounded-lg p-4">
              <p className="text-slate-400 text-sm">
                {isZh ? '预计接收' : 'Estimated Received'}
              </p>
              <p className="text-2xl font-bold text-white">
                {amount || '0'} {selectedToken}
              </p>
            </div>
          </div>

          {/* Bridge Info */}
          <div className="mt-6 bg-slate-800/30 rounded-lg p-4 space-y-2">
            <div className="flex items-center justify-between text-sm">
              <span className="text-slate-400">{isZh ? '桥接费用' : 'Bridge Fee'}</span>
              <span className="text-white">0.1%</span>
            </div>
            <div className="flex items-center justify-between text-sm">
              <span className="text-slate-400">{isZh ? '网络费用' : 'Network Fee'}</span>
              <span className="text-white">~$2.50</span>
            </div>
            <div className="flex items-center justify-between text-sm">
              <span className="text-slate-400">{isZh ? '预计时间' : 'Estimated Time'}</span>
              <span className="text-white">~10-30 {isZh ? '分钟' : 'minutes'}</span>
            </div>
          </div>

          {/* Bridge Button */}
          <Button
            className="w-full mt-6 bg-gradient-to-r from-blue-500 to-purple-500 h-12"
            disabled={!amount || parseFloat(amount) <= 0}
          >
            <ArrowRight className="w-5 h-5 mr-2" />
            {isZh ? '确认桥接' : 'Confirm Bridge'}
          </Button>

          {/* Security Note */}
          <div className="mt-4 flex items-center justify-center gap-2 text-slate-400 text-sm">
            <Shield className="w-4 h-4" />
            <span>{isZh ? '安全跨链桥接，由 GAAS 提供支持' : 'Secure cross-chain bridging powered by GAAS'}</span>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Supported Chains */}
      <FadeIn delay={0.2}>
        <h2 className="text-lg font-semibold text-white mb-4">
          {isZh ? '支持的链' : 'Supported Chains'}
        </h2>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          {chains.map((chain) => (
            <GlassCard key={chain.id} className="p-4">
              <div className="flex items-center gap-3">
                <div className={cn(
                  'w-10 h-10 rounded-full bg-gradient-to-br flex items-center justify-center',
                  chain.color
                )}>
                  <span className="text-white font-bold text-sm">{chain.icon}</span>
                </div>
                <div>
                  <p className="text-white font-medium">{chain.name}</p>
                  <div className="flex items-center gap-1 text-emerald-400 text-sm">
                    <Zap className="w-3 h-3" />
                    <span>{isZh ? '活跃' : 'Active'}</span>
                  </div>
                </div>
              </div>
            </GlassCard>
          ))}
        </div>
      </FadeIn>
    </div>
  );
}

export default BridgePage;

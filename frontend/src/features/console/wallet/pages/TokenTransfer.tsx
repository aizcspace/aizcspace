import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  ArrowUpRight,
  ArrowDownLeft,
  Wallet,
  Copy,
  Check,
  AlertCircle,
  ChevronDown,
  Scan,
  Clock,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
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

interface Token {
  symbol: string;
  name: string;
  balance: number;
  price: number;
  icon: string;
}

interface TokenTransferProps {
  tokens?: Token[];
}

export function TokenTransfer({
  tokens = [
    { symbol: 'ETH', name: 'Ethereum', balance: 2.5, price: 3500, icon: 'ETH' },
    { symbol: 'USDC', name: 'USD Coin', balance: 3750, price: 1, icon: 'USDC' },
    { symbol: 'GAAS', name: 'GAAS Token', balance: 5000, price: 0.75, icon: 'GAAS' },
    { symbol: 'USDT', name: 'Tether', balance: 2000, price: 1, icon: 'USDT' },
  ],
}: TokenTransferProps) {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState('send');
  const [selectedToken, setSelectedToken] = useState(tokens[0]?.symbol || '');
  const [recipient, setRecipient] = useState('');
  const [amount, setAmount] = useState('');
  const [copied, setCopied] = useState(false);

  const currentToken = tokens.find(t => t.symbol === selectedToken) || tokens[0];
  const receiveAddress = '0x1234567890abcdef1234567890abcdef12345678';

  const copyAddress = () => {
    navigator.clipboard.writeText(receiveAddress);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const handleMaxAmount = () => {
    if (currentToken) {
      setAmount(currentToken.balance.toString());
    }
  };

  const estimatedValue = currentToken && amount 
    ? (parseFloat(amount) * currentToken.price).toFixed(2) 
    : '0.00';

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">
              {isZh ? '代币转账' : 'Token Transfer'}
            </h1>
            <p className="text-slate-400 mt-1">
              {isZh ? '发送和接收加密货币' : 'Send and receive cryptocurrency'}
            </p>
          </div>
        </div>
      </FadeIn>

      {/* Transfer Card */}
      <FadeIn delay={0.1}>
        <GlassCard className="p-6 max-w-2xl mx-auto">
          <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
            <TabsList className="grid w-full grid-cols-2 bg-slate-800/50">
              <TabsTrigger value="send" className="data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500">
                <ArrowUpRight className="w-4 h-4 mr-2" />
                {isZh ? '发送' : 'Send'}
              </TabsTrigger>
              <TabsTrigger value="receive" className="data-[state=active]:bg-gradient-to-r data-[state=active]:from-emerald-500 data-[state=active]:to-teal-500">
                <ArrowDownLeft className="w-4 h-4 mr-2" />
                {isZh ? '接收' : 'Receive'}
              </TabsTrigger>
            </TabsList>

            {/* Send Tab */}
            <TabsContent value="send" className="space-y-6">
              {/* Token Selection */}
              <div className="space-y-2">
                <Label className="text-slate-300">{isZh ? '选择代币' : 'Select Token'}</Label>
                <Select value={selectedToken} onValueChange={setSelectedToken}>
                  <SelectTrigger className="bg-slate-800/50 border-slate-700 text-white">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-800 border-slate-700">
                    {tokens.map((token) => (
                      <SelectItem key={token.symbol} value={token.symbol} className="text-white">
                        <div className="flex items-center justify-between w-full">
                          <span>{token.name} ({token.symbol})</span>
                          <span className="text-slate-400">{token.balance} {token.symbol}</span>
                        </div>
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              {/* Recipient */}
              <div className="space-y-2">
                <Label className="text-slate-300">{isZh ? '接收地址' : 'Recipient Address'}</Label>
                <div className="flex gap-2">
                  <Input
                    placeholder={isZh ? '输入钱包地址' : 'Enter wallet address'}
                    value={recipient}
                    onChange={(e) => setRecipient(e.target.value)}
                    className="bg-slate-800/50 border-slate-700 text-white placeholder:text-slate-500"
                  />
                  <Button variant="outline" size="icon" className="border-slate-700">
                    <Scan className="w-4 h-4" />
                  </Button>
                </div>
              </div>

              {/* Amount */}
              <div className="space-y-2">
                <div className="flex items-center justify-between">
                  <Label className="text-slate-300">{isZh ? '金额' : 'Amount'}</Label>
                  <div className="flex items-center gap-2">
                    <span className="text-slate-400 text-sm">
                      {isZh ? '余额' : 'Balance'}: {currentToken?.balance} {currentToken?.symbol}
                    </span>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={handleMaxAmount}
                      className="text-blue-400 hover:text-blue-300 h-auto py-0"
                    >
                      MAX
                    </Button>
                  </div>
                </div>
                <div className="relative">
                  <Input
                    type="number"
                    placeholder="0.00"
                    value={amount}
                    onChange={(e) => setAmount(e.target.value)}
                    className="bg-slate-800/50 border-slate-700 text-white placeholder:text-slate-500 pr-20"
                  />
                  <span className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400">
                    {currentToken?.symbol}
                  </span>
                </div>
                <p className="text-slate-400 text-sm">
                  ≈ ${estimatedValue} USD
                </p>
              </div>

              {/* Transaction Details */}
              <div className="bg-slate-800/30 rounded-lg p-4 space-y-2">
                <div className="flex items-center justify-between text-sm">
                  <span className="text-slate-400">{isZh ? '网络费用' : 'Network Fee'}</span>
                  <span className="text-white">~0.001 ETH ($3.50)</span>
                </div>
                <div className="flex items-center justify-between text-sm">
                  <span className="text-slate-400">{isZh ? '预计到账' : 'Estimated Received'}</span>
                  <span className="text-white">
                    {amount || '0'} {currentToken?.symbol}
                  </span>
                </div>
              </div>

              {/* Submit Button */}
              <Button
                className="w-full bg-gradient-to-r from-blue-500 to-purple-500 h-12"
                disabled={!recipient || !amount || parseFloat(amount) <= 0}
              >
                <ArrowUpRight className="w-5 h-5 mr-2" />
                {isZh ? '确认发送' : 'Confirm Send'}
              </Button>
            </TabsContent>

            {/* Receive Tab */}
            <TabsContent value="receive" className="space-y-6">
              <div className="text-center">
                <div className="w-48 h-48 mx-auto bg-white rounded-xl p-4 mb-4">
                  {/* QR Code Placeholder */}
                  <div className="w-full h-full bg-slate-900 rounded-lg flex items-center justify-center">
                    <div className="grid grid-cols-5 gap-1 p-4">
                      {Array.from({ length: 25 }).map((_, i) => (
                        <div
                          key={i}
                          className={cn(
                            'w-4 h-4 rounded-sm',
                            Math.random() > 0.5 ? 'bg-white' : 'bg-transparent'
                          )}
                        />
                      ))}
                    </div>
                  </div>
                </div>

                <p className="text-slate-400 mb-2">
                  {isZh ? '扫描此二维码接收代币' : 'Scan this QR code to receive tokens'}
                </p>

                <div className="bg-slate-800/50 rounded-lg p-4 flex items-center justify-between">
                  <div className="text-left">
                    <p className="text-slate-400 text-sm">{isZh ? '您的地址' : 'Your Address'}</p>
                    <p className="text-white font-mono text-sm">{receiveAddress}</p>
                  </div>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={copyAddress}
                    className="text-slate-400 hover:text-white"
                  >
                    {copied ? <Check className="w-4 h-4" /> : <Copy className="w-4 h-4" />}
                  </Button>
                </div>

                <div className="mt-6 p-4 bg-amber-500/10 rounded-lg border border-amber-500/20">
                  <div className="flex items-start gap-3">
                    <AlertCircle className="w-5 h-5 text-amber-400 mt-0.5" />
                    <div className="text-left">
                      <p className="text-amber-400 font-medium">
                        {isZh ? '重要提示' : 'Important'}
                      </p>
                      <p className="text-amber-300/80 text-sm mt-1">
                        {isZh 
                          ? '请确保发送方使用正确的网络。仅发送支持的代币到此地址。'
                          : 'Please ensure the sender uses the correct network. Only send supported tokens to this address.'}
                      </p>
                    </div>
                  </div>
                </div>
              </div>
            </TabsContent>
          </Tabs>
        </GlassCard>
      </FadeIn>

      {/* Recent Transfers */}
      <FadeIn delay={0.2}>
        <h2 className="text-lg font-semibold text-white mb-4">
          {isZh ? '最近转账' : 'Recent Transfers'}
        </h2>
        <div className="space-y-3">
          {[
            { type: 'send', token: 'ETH', amount: '0.5', to: '0xabcd...efgh', time: '2 min ago', status: 'pending' },
            { type: 'receive', token: 'USDC', amount: '1000', from: '0x1234...5678', time: '1 hour ago', status: 'completed' },
            { type: 'send', token: 'GAAS', amount: '500', to: '0x9876...5432', time: '3 hours ago', status: 'completed' },
          ].map((tx, index) => (
            <GlassCard key={index} className="p-4">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className={cn(
                    'w-10 h-10 rounded-full flex items-center justify-center',
                    tx.type === 'send' 
                      ? 'bg-red-500/10 text-red-400' 
                      : 'bg-emerald-500/10 text-emerald-400'
                  )}>
                    {tx.type === 'send' ? (
                      <ArrowUpRight className="w-5 h-5" />
                    ) : (
                      <ArrowDownLeft className="w-5 h-5" />
                    )}
                  </div>
                  <div>
                    <p className="text-white font-medium">
                      {tx.type === 'send' 
                        ? (isZh ? `发送 ${tx.token}` : `Sent ${tx.token}`)
                        : (isZh ? `接收 ${tx.token}` : `Received ${tx.token}`)}
                    </p>
                    <p className="text-slate-400 text-sm">
                      {tx.type === 'send' ? tx.to : tx.from} · {tx.time}
                    </p>
                  </div>
                </div>
                <div className="text-right">
                  <p className={cn(
                    'font-medium',
                    tx.type === 'send' ? 'text-red-400' : 'text-emerald-400'
                  )}>
                    {tx.type === 'send' ? '-' : '+'}{tx.amount} {tx.token}
                  </p>
                  <Badge
                    variant="secondary"
                    className={cn(
                      tx.status === 'completed' && 'bg-emerald-500/10 text-emerald-400',
                      tx.status === 'pending' && 'bg-amber-500/10 text-amber-400'
                    )}
                  >
                    {tx.status === 'completed' 
                      ? (isZh ? '已完成' : 'Completed')
                      : (isZh ? '处理中' : 'Pending')}
                  </Badge>
                </div>
              </div>
            </GlassCard>
          ))}
        </div>
      </FadeIn>
    </div>
  );
}

export default TokenTransfer;

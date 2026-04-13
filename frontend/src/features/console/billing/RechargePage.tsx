import { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../../components/ui/tabs';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { useLanguage } from '../../../context/LanguageContext';
import {
  Wallet,
  CreditCard,
  Landmark,
  ArrowLeft,
  Copy,
  Check,
  QrCode,
  Clock,
  ChevronRight,
  ExternalLink,
  Shield,
  AlertCircle,
  Sparkles,
  History,
  Coins,
} from 'lucide-react';
import { Badge } from '../../../components/ui/badge';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '../../../components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../../../components/ui/table';
import {
  mockRechargeHistory,
  mockWalletAddresses,
  mockSwiftInfo,
  mockRechargePackages,
} from './mockData';

// 动画组件
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 渐变按钮组件
const GradientButton = ({ children, onClick, className = '', icon: Icon, disabled = false }: { children: React.ReactNode; onClick?: () => void; className?: string; icon?: any; disabled?: boolean }) => (
  <Button
    onClick={onClick}
    disabled={disabled}
    className={`rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25 transition-all duration-300 hover:shadow-purple-500/40 disabled:opacity-50 disabled:cursor-not-allowed ${className}`}
  >
    {Icon && <Icon className="w-4 h-4 mr-2" />}
    {children}
  </Button>
);

export default function RechargePage() {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState('wallet');
  const [selectedChain, setSelectedChain] = useState<'aptos' | 'ethereum'>('aptos');
  const [customAmount, setCustomAmount] = useState('');
  const [selectedPackage, setSelectedPackage] = useState<number | null>(null);
  const [copied, setCopied] = useState(false);
  const [showQrCode, setShowQrCode] = useState(false);
  const [showHistory, setShowHistory] = useState(false);
  const [cardForm, setCardForm] = useState({
    cardNumber: '',
    cardHolder: '',
    expiry: '',
    cvv: '',
  });

  const walletAddresses = mockWalletAddresses;
  const swiftInfo = mockSwiftInfo;
  const rechargePackages = mockRechargePackages;
  const rechargeHistory = mockRechargeHistory;

  const handleCopyAddress = () => {
    navigator.clipboard.writeText(walletAddresses[selectedChain].address);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const handlePackageSelect = (index: number) => {
    setSelectedPackage(index);
    setCustomAmount('');
  };

  const handleCustomAmountChange = (value: string) => {
    setCustomAmount(value);
    setSelectedPackage(null);
  };

  const getSelectedAmount = () => {
    if (selectedPackage !== null) {
      return rechargePackages[selectedPackage].amount;
    }
    return parseFloat(customAmount) || 0;
  };

  const getBonusAmount = () => {
    if (selectedPackage !== null) {
      return rechargePackages[selectedPackage].bonus;
    }
    const amount = parseFloat(customAmount) || 0;
    if (amount >= 50000) return amount * 0.2;
    if (amount >= 10000) return amount * 0.15;
    if (amount >= 5000) return amount * 0.1;
    if (amount >= 1000) return amount * 0.075;
    if (amount >= 500) return amount * 0.05;
    return 0;
  };

  const text = {
    back: isZh ? '返回账单' : 'Back to Billing',
    title: isZh ? '账户充值' : 'Account Recharge',
    subtitle: isZh ? '选择充值方式，为您的账户添加资金' : 'Choose a recharge method to add funds to your account',
    wallet: isZh ? '钱包充值' : 'Wallet',
    creditCard: isZh ? '信用卡' : 'Credit Card',
    swift: isZh ? 'SWIFT 转账' : 'SWIFT Transfer',
    history: isZh ? '充值记录' : 'Recharge History',
    selectChain: isZh ? '选择区块链' : 'Select Blockchain',
    aptos: isZh ? 'Aptos' : 'Aptos',
    ethereum: isZh ? 'Ethereum' : 'Ethereum',
    depositAddress: isZh ? '充值地址' : 'Deposit Address',
    network: isZh ? '网络' : 'Network',
    token: isZh ? '代币' : 'Token',
    minAmount: isZh ? '最小充值金额' : 'Minimum Amount',
    confirmations: isZh ? '确认数' : 'Confirmations',
    copy: isZh ? '复制地址' : 'Copy Address',
    copied: isZh ? '已复制' : 'Copied',
    showQr: isZh ? '显示二维码' : 'Show QR Code',
    warning: isZh ? '警告' : 'Warning',
    warningText: isZh ? '请仅发送 USDT 到此地址，发送其他代币可能导致资金永久丢失。' : 'Please only send USDT to this address. Sending other tokens may result in permanent loss of funds.',
    selectAmount: isZh ? '选择充值金额' : 'Select Amount',
    customAmount: isZh ? '自定义金额' : 'Custom Amount',
    bonus: isZh ? '赠送' : 'Bonus',
    popular: isZh ? '热门' : 'Popular',
    youWillReceive: isZh ? '您将收到' : 'You will receive',
    proceed: isZh ? '继续充值' : 'Proceed',
    cardNumber: isZh ? '卡号' : 'Card Number',
    cardHolder: isZh ? '持卡人姓名' : 'Card Holder Name',
    expiry: isZh ? '有效期 (MM/YY)' : 'Expiry (MM/YY)',
    cvv: isZh ? '安全码 (CVV)' : 'Security Code (CVV)',
    pay: isZh ? '支付' : 'Pay',
    bankName: isZh ? '银行名称' : 'Bank Name',
    bankAddress: isZh ? '银行地址' : 'Bank Address',
    swiftCode: isZh ? 'SWIFT 代码' : 'SWIFT Code',
    accountName: isZh ? '账户名称' : 'Account Name',
    accountNumber: isZh ? '账户号码' : 'Account Number',
    iban: isZh ? 'IBAN' : 'IBAN',
    currency: isZh ? '货币' : 'Currency',
    reference: isZh ? '转账备注' : 'Reference',
    referenceNote: isZh ? '请务必在转账备注中填写您的用户ID，以便我们快速处理您的充值。' : 'Please include your user ID in the transfer reference for faster processing.',
    recentRecharges: isZh ? '最近充值记录' : 'Recent Recharges',
    date: isZh ? '日期' : 'Date',
    method: isZh ? '方式' : 'Method',
    amount: isZh ? '金额' : 'Amount',
    status: isZh ? '状态' : 'Status',
    viewAll: isZh ? '查看全部' : 'View All',
    completed: isZh ? '已完成' : 'Completed',
    pending: isZh ? '处理中' : 'Pending',
    failed: isZh ? '失败' : 'Failed',
  };

  const getStatusBadge = (status: string) => {
    const statusMap: Record<string, { color: string; text: string }> = {
      completed: { color: 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20', text: text.completed },
      pending: { color: 'bg-amber-500/10 text-amber-400 border-amber-500/20', text: text.pending },
      failed: { color: 'bg-red-500/10 text-red-400 border-red-500/20', text: text.failed },
    };
    const config = statusMap[status] || statusMap.completed;
    return (
      <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border ${config.color}`}>
        <span className="w-1.5 h-1.5 rounded-full bg-current mr-1.5 animate-pulse" />
        {config.text}
      </span>
    );
  };

  const getMethodIcon = (method: string) => {
    switch (method) {
      case 'wallet': return <Wallet className="w-4 h-4" />;
      case 'credit_card': return <CreditCard className="w-4 h-4" />;
      case 'swift': return <Landmark className="w-4 h-4" />;
      default: return <Coins className="w-4 h-4" />;
    }
  };

  const getMethodLabel = (method: string) => {
    switch (method) {
      case 'wallet': return isZh ? '钱包' : 'Wallet';
      case 'credit_card': return isZh ? '信用卡' : 'Credit Card';
      case 'swift': return isZh ? 'SWIFT' : 'SWIFT';
      default: return method;
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 p-6">
      <div className="w-full max-w-6xl mx-auto space-y-6">
        {/* Header */}
        <FadeIn>
          <div className="flex items-center justify-between">
            <Button
              variant="ghost"
              className="text-gray-400 hover:text-white hover:bg-white/5"
              onClick={() => window.history.back()}
            >
              <ArrowLeft className="w-4 h-4 mr-2" />
              {text.back}
            </Button>
            <Button
              variant="outline"
              className="rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
              onClick={() => setShowHistory(true)}
            >
              <History className="w-4 h-4 mr-2" />
              {text.history}
            </Button>
          </div>
        </FadeIn>

        {/* Title */}
        <FadeIn delay={0.1}>
          <div className="text-center mb-8">
            <div className="inline-flex items-center justify-center p-3 rounded-2xl bg-gradient-to-br from-blue-500 via-purple-500 to-pink-500 shadow-lg shadow-purple-500/25 mb-4">
              <Coins className="w-8 h-8 text-white" />
            </div>
            <h1 className="text-4xl font-bold bg-gradient-to-r from-white via-purple-200 to-pink-200 bg-clip-text text-transparent mb-2">
              {text.title}
            </h1>
            <p className="text-gray-400">{text.subtitle}</p>
          </div>
        </FadeIn>

        {/* Main Content */}
        <FadeIn delay={0.2}>
          <GlassCard className="p-6" hover={false}>
            <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
              <TabsList className="grid grid-cols-3 bg-white/5 border border-white/10 rounded-xl p-1 mb-6">
                <TabsTrigger value="wallet" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:via-purple-500 data-[state=active]:to-pink-500 data-[state=active]:text-white text-gray-400">
                  <Wallet className="w-4 h-4 mr-2" />
                  {text.wallet}
                </TabsTrigger>
                <TabsTrigger value="creditcard" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:via-purple-500 data-[state=active]:to-pink-500 data-[state=active]:text-white text-gray-400">
                  <CreditCard className="w-4 h-4 mr-2" />
                  {text.creditCard}
                </TabsTrigger>
                <TabsTrigger value="swift" className="rounded-lg data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:via-purple-500 data-[state=active]:to-pink-500 data-[state=active]:text-white text-gray-400">
                  <Landmark className="w-4 h-4 mr-2" />
                  {text.swift}
                </TabsTrigger>
              </TabsList>

              {/* Wallet Recharge */}
              <TabsContent value="wallet" className="space-y-6">
                {/* Chain Selection */}
                <div>
                  <h3 className="text-lg font-semibold text-white mb-4">{text.selectChain}</h3>
                  <div className="grid grid-cols-2 gap-4">
                    <button
                      onClick={() => setSelectedChain('aptos')}
                      className={`p-4 rounded-xl border transition-all ${
                        selectedChain === 'aptos'
                          ? 'border-blue-500 bg-blue-500/10'
                          : 'border-white/10 bg-white/5 hover:border-white/20'
                      }`}
                    >
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-full bg-gradient-to-br from-blue-500 to-cyan-500 flex items-center justify-center">
                          <span className="text-white font-bold text-sm">A</span>
                        </div>
                        <div>
                          <p className="text-white font-medium">{text.aptos}</p>
                          <p className="text-sm text-gray-400">USDT</p>
                        </div>
                      </div>
                    </button>
                    <button
                      onClick={() => setSelectedChain('ethereum')}
                      className={`p-4 rounded-xl border transition-all ${
                        selectedChain === 'ethereum'
                          ? 'border-purple-500 bg-purple-500/10'
                          : 'border-white/10 bg-white/5 hover:border-white/20'
                      }`}
                    >
                      <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-full bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
                          <span className="text-white font-bold text-sm">E</span>
                        </div>
                        <div>
                          <p className="text-white font-medium">{text.ethereum}</p>
                          <p className="text-sm text-gray-400">USDC</p>
                        </div>
                      </div>
                    </button>
                  </div>
                </div>

                {/* Amount Selection */}
                <div>
                  <h3 className="text-lg font-semibold text-white mb-4">{text.selectAmount}</h3>
                  <div className="grid grid-cols-3 gap-3">
                    {rechargePackages.map((pkg, idx) => (
                      <button
                        key={idx}
                        onClick={() => handlePackageSelect(idx)}
                        className={`relative p-4 rounded-xl border transition-all ${
                          selectedPackage === idx
                            ? 'border-blue-500 bg-blue-500/10'
                            : 'border-white/10 bg-white/5 hover:border-white/20'
                        }`}
                      >
                        {pkg.popular && (
                          <span className="absolute -top-2 left-1/2 -translate-x-1/2 px-2 py-0.5 bg-gradient-to-r from-blue-500 to-purple-500 text-white text-xs rounded-full">
                            {text.popular}
                          </span>
                        )}
                        <p className="text-2xl font-bold text-white">${pkg.amount}</p>
                        {pkg.bonus > 0 && (
                          <p className="text-sm text-emerald-400">+${pkg.bonus} {text.bonus}</p>
                        )}
                      </button>
                    ))}
                  </div>
                  <div className="mt-4">
                    <p className="text-sm text-gray-400 mb-2">{text.customAmount}</p>
                    <div className="flex gap-2">
                      <Input
                        type="number"
                        placeholder="Enter amount"
                        value={customAmount}
                        onChange={(e) => handleCustomAmountChange(e.target.value)}
                        className="flex-1 rounded-xl bg-white/5 border-white/10 text-white placeholder:text-gray-500"
                      />
                      <span className="px-4 py-2 bg-white/5 border border-white/10 rounded-xl text-white">USD</span>
                    </div>
                  </div>
                </div>

                {/* Total */}
                {getSelectedAmount() > 0 && (
                  <motion.div
                    initial={{ opacity: 0, y: 10 }}
                    animate={{ opacity: 1, y: 0 }}
                    className="p-4 rounded-xl bg-gradient-to-r from-blue-500/10 via-purple-500/10 to-pink-500/10 border border-white/10"
                  >
                    <div className="flex justify-between items-center">
                      <span className="text-gray-400">{text.youWillReceive}</span>
                      <div className="text-right">
                        <span className="text-2xl font-bold text-white">${getSelectedAmount() + getBonusAmount()}</span>
                        {getBonusAmount() > 0 && (
                          <span className="text-sm text-emerald-400 ml-2">(+${getBonusAmount()} {text.bonus})</span>
                        )}
                      </div>
                    </div>
                  </motion.div>
                )}

                {/* Deposit Address */}
                {getSelectedAmount() >= (walletAddresses[selectedChain].minAmount || 0) && (
                  <motion.div
                    initial={{ opacity: 0, y: 10 }}
                    animate={{ opacity: 1, y: 0 }}
                    className="space-y-4"
                  >
                    <h3 className="text-lg font-semibold text-white">{text.depositAddress}</h3>
                    <GlassCard className="p-4" hover={false}>
                      <div className="flex items-center gap-2 mb-4">
                        <AlertCircle className="w-5 h-5 text-amber-400" />
                        <span className="text-amber-400 font-medium">{text.warning}</span>
                      </div>
                      <p className="text-sm text-gray-400 mb-4">{text.warningText}</p>
                      <div className="space-y-3">
                        <div className="flex justify-between text-sm">
                          <span className="text-gray-400">{text.network}</span>
                          <span className="text-white">{walletAddresses[selectedChain].network}</span>
                        </div>
                        <div className="flex justify-between text-sm">
                          <span className="text-gray-400">{text.token}</span>
                          <span className="text-white">{walletAddresses[selectedChain].token}</span>
                        </div>
                        <div className="flex justify-between text-sm">
                          <span className="text-gray-400">{text.minAmount}</span>
                          <span className="text-white">${walletAddresses[selectedChain].minAmount}</span>
                        </div>
                        <div className="flex justify-between text-sm">
                          <span className="text-gray-400">{text.confirmations}</span>
                          <span className="text-white">{walletAddresses[selectedChain].confirmRequired}</span>
                        </div>
                        <div className="p-4 bg-slate-950 rounded-xl border border-white/10">
                          <p className="text-xs text-gray-500 mb-2">{text.depositAddress}</p>
                          <div className="flex items-center gap-2">
                            <code className="flex-1 text-sm text-white break-all font-mono">
                              {walletAddresses[selectedChain].address}
                            </code>
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={handleCopyAddress}
                              className="text-blue-400 hover:text-blue-300"
                            >
                              {copied ? <Check className="w-4 h-4" /> : <Copy className="w-4 h-4" />}
                            </Button>
                          </div>
                        </div>
                        <Button
                          variant="outline"
                          className="w-full rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
                          onClick={() => setShowQrCode(true)}
                        >
                          <QrCode className="w-4 h-4 mr-2" />
                          {text.showQr}
                        </Button>
                      </div>
                    </GlassCard>
                  </motion.div>
                )}
              </TabsContent>

              {/* Credit Card Recharge */}
              <TabsContent value="creditcard" className="space-y-6">
                <div className="max-w-md mx-auto">
                  {/* Amount Selection */}
                  <div className="mb-6">
                    <h3 className="text-lg font-semibold text-white mb-4">{text.selectAmount}</h3>
                    <div className="grid grid-cols-3 gap-3">
                      {rechargePackages.slice(0, 5).map((pkg, idx) => (
                        <button
                          key={idx}
                          onClick={() => handlePackageSelect(idx)}
                          className={`relative p-4 rounded-xl border transition-all ${
                            selectedPackage === idx
                              ? 'border-blue-500 bg-blue-500/10'
                              : 'border-white/10 bg-white/5 hover:border-white/20'
                          }`}
                        >
                          {pkg.popular && (
                            <span className="absolute -top-2 left-1/2 -translate-x-1/2 px-2 py-0.5 bg-gradient-to-r from-blue-500 to-purple-500 text-white text-xs rounded-full">
                              {text.popular}
                            </span>
                          )}
                          <p className="text-2xl font-bold text-white">${pkg.amount}</p>
                          {pkg.bonus > 0 && (
                            <p className="text-sm text-emerald-400">+${pkg.bonus}</p>
                          )}
                        </button>
                      ))}
                    </div>
                    <div className="mt-4">
                      <p className="text-sm text-gray-400 mb-2">{text.customAmount}</p>
                      <div className="flex gap-2">
                        <Input
                          type="number"
                          placeholder="Enter amount"
                          value={customAmount}
                          onChange={(e) => handleCustomAmountChange(e.target.value)}
                          className="flex-1 rounded-xl bg-white/5 border-white/10 text-white placeholder:text-gray-500"
                        />
                        <span className="px-4 py-2 bg-white/5 border border-white/10 rounded-xl text-white">USD</span>
                      </div>
                    </div>
                  </div>

                  {/* Card Form */}
                  <GlassCard className="p-6" hover={false}>
                    <div className="space-y-4">
                      <div>
                        <label className="text-sm text-gray-400 block mb-2">{text.cardNumber}</label>
                        <Input
                          placeholder="0000 0000 0000 0000"
                          value={cardForm.cardNumber}
                          onChange={(e) => setCardForm({ ...cardForm, cardNumber: e.target.value })}
                          className="rounded-xl bg-white/5 border-white/10 text-white placeholder:text-gray-600"
                        />
                      </div>
                      <div>
                        <label className="text-sm text-gray-400 block mb-2">{text.cardHolder}</label>
                        <Input
                          placeholder="JOHN DOE"
                          value={cardForm.cardHolder}
                          onChange={(e) => setCardForm({ ...cardForm, cardHolder: e.target.value })}
                          className="rounded-xl bg-white/5 border-white/10 text-white placeholder:text-gray-600"
                        />
                      </div>
                      <div className="grid grid-cols-2 gap-4">
                        <div>
                          <label className="text-sm text-gray-400 block mb-2">{text.expiry}</label>
                          <Input
                            placeholder="MM/YY"
                            value={cardForm.expiry}
                            onChange={(e) => setCardForm({ ...cardForm, expiry: e.target.value })}
                            className="rounded-xl bg-white/5 border-white/10 text-white placeholder:text-gray-600"
                          />
                        </div>
                        <div>
                          <label className="text-sm text-gray-400 block mb-2">{text.cvv}</label>
                          <Input
                            type="password"
                            placeholder="123"
                            maxLength={4}
                            value={cardForm.cvv}
                            onChange={(e) => setCardForm({ ...cardForm, cvv: e.target.value })}
                            className="rounded-xl bg-white/5 border-white/10 text-white placeholder:text-gray-600"
                          />
                        </div>
                      </div>
                    </div>
                  </GlassCard>

                  {/* Security Note */}
                  <div className="flex items-center gap-2 mt-4 text-sm text-gray-400">
                    <Shield className="w-4 h-4" />
                    <span>{isZh ? '您的支付信息已加密保护' : 'Your payment information is encrypted and secure'}</span>
                  </div>

                  {/* Pay Button */}
                  <GradientButton className="w-full mt-6" disabled={!getSelectedAmount()}>
                    {text.pay} ${getSelectedAmount() || 0}
                  </GradientButton>
                </div>
              </TabsContent>

              {/* SWIFT Transfer */}
              <TabsContent value="swift" className="space-y-6">
                <div className="max-w-2xl mx-auto">
                  <div className="flex items-center gap-2 mb-4 text-amber-400">
                    <Clock className="w-5 h-5" />
                    <span>{isZh ? 'SWIFT 转账通常需要 2-5 个工作日到账' : 'SWIFT transfers typically take 2-5 business days'}</span>
                  </div>

                  <GlassCard className="p-6" hover={false}>
                    <div className="space-y-4">
                      <div className="p-4 rounded-xl bg-amber-500/10 border border-amber-500/20">
                        <div className="flex items-start gap-3">
                          <AlertCircle className="w-5 h-5 text-amber-400 mt-0.5" />
                          <div>
                            <p className="text-amber-400 font-medium mb-1">{text.reference}</p>
                            <p className="text-sm text-gray-300">{text.referenceNote}</p>
                            <code className="mt-2 inline-block px-3 py-1 bg-slate-950 rounded text-white font-mono text-sm">
                              {swiftInfo.reference.replace('{userId}', 'U123456')}
                            </code>
                          </div>
                        </div>
                      </div>

                      <div className="space-y-3">
                        <div className="flex justify-between py-2 border-b border-white/5">
                          <span className="text-gray-400">{text.bankName}</span>
                          <span className="text-white">{swiftInfo.bankName}</span>
                        </div>
                        <div className="flex justify-between py-2 border-b border-white/5">
                          <span className="text-gray-400">{text.bankAddress}</span>
                          <span className="text-white text-right max-w-md">{swiftInfo.bankAddress}</span>
                        </div>
                        <div className="flex justify-between py-2 border-b border-white/5">
                          <span className="text-gray-400">{text.swiftCode}</span>
                          <span className="text-white font-mono">{swiftInfo.swiftCode}</span>
                        </div>
                        <div className="flex justify-between py-2 border-b border-white/5">
                          <span className="text-gray-400">{text.accountName}</span>
                          <span className="text-white">{swiftInfo.accountName}</span>
                        </div>
                        <div className="flex justify-between py-2 border-b border-white/5">
                          <span className="text-gray-400">{text.accountNumber}</span>
                          <span className="text-white font-mono">{swiftInfo.accountNumber}</span>
                        </div>
                        <div className="flex justify-between py-2 border-b border-white/5">
                          <span className="text-gray-400">{text.iban}</span>
                          <span className="text-white font-mono">{swiftInfo.iban}</span>
                        </div>
                        <div className="flex justify-between py-2">
                          <span className="text-gray-400">{text.currency}</span>
                          <span className="text-white">{swiftInfo.currency}</span>
                        </div>
                      </div>

                      <Button
                        variant="outline"
                        className="w-full rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
                        onClick={() => {
                          const details = `Bank: ${swiftInfo.bankName}\nSWIFT: ${swiftInfo.swiftCode}\nAccount: ${swiftInfo.accountName}\nNumber: ${swiftInfo.accountNumber}\nIBAN: ${swiftInfo.iban}\nReference: ${swiftInfo.reference.replace('{userId}', 'U123456')}`;
                          navigator.clipboard.writeText(details);
                        }}
                      >
                        <Copy className="w-4 h-4 mr-2" />
                        {isZh ? '复制转账信息' : 'Copy Transfer Details'}
                      </Button>
                    </div>
                  </GlassCard>
                </div>
              </TabsContent>
            </Tabs>
          </GlassCard>
        </FadeIn>

        {/* Recent Recharges */}
        <FadeIn delay={0.3}>
          <GlassCard className="p-6" hover={false}>
            <div className="flex items-center justify-between mb-6">
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                  <History className="w-5 h-5 text-white" />
                </div>
                <div>
                  <h3 className="text-lg font-semibold text-white">{text.recentRecharges}</h3>
                </div>
              </div>
              <Button
                variant="ghost"
                className="text-blue-400 hover:text-blue-300"
                onClick={() => setShowHistory(true)}
              >
                {text.viewAll}
                <ChevronRight className="w-4 h-4 ml-1" />
              </Button>
            </div>
            <Table>
              <TableHeader>
                <TableRow className="border-white/10 hover:bg-transparent">
                  <TableHead className="text-gray-400">{text.date}</TableHead>
                  <TableHead className="text-gray-400">{text.method}</TableHead>
                  <TableHead className="text-gray-400">{text.amount}</TableHead>
                  <TableHead className="text-gray-400 text-center">{text.status}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {rechargeHistory.slice(0, 5).map((item, idx) => (
                  <TableRow key={item.id} className="border-white/5 hover:bg-white/5">
                    <TableCell className="text-gray-300">{item.createdAt}</TableCell>
                    <TableCell>
                      <div className="flex items-center gap-2 text-gray-300">
                        {getMethodIcon(item.method)}
                        <span>{getMethodLabel(item.method)}</span>
                        {item.chain && <span className="text-gray-500">({item.chain})</span>}
                      </div>
                    </TableCell>
                    <TableCell className="text-white font-medium">${item.amount.toLocaleString()}</TableCell>
                    <TableCell className="text-center">{getStatusBadge(item.status)}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </GlassCard>
        </FadeIn>
      </div>

      {/* QR Code Dialog */}
      <Dialog open={showQrCode} onOpenChange={setShowQrCode}>
        <DialogContent className="bg-slate-900 border-white/10 text-white">
          <DialogHeader>
            <DialogTitle className="text-white">{text.depositAddress}</DialogTitle>
          </DialogHeader>
          <div className="flex flex-col items-center p-4">
            <div className="w-64 h-64 bg-white p-4 rounded-xl">
              {/* Placeholder for QR code */}
              <div className="w-full h-full bg-slate-900 rounded flex items-center justify-center">
                <QrCode className="w-32 h-32 text-white" />
              </div>
            </div>
            <p className="text-sm text-gray-400 mt-4 text-center">
              {isZh ? '扫描二维码获取充值地址' : 'Scan QR code to get deposit address'}
            </p>
            <code className="mt-2 px-3 py-1 bg-slate-950 rounded text-xs text-gray-300 font-mono break-all max-w-full">
              {walletAddresses[selectedChain].address}
            </code>
          </div>
        </DialogContent>
      </Dialog>

      {/* Full History Dialog */}
      <Dialog open={showHistory} onOpenChange={setShowHistory}>
        <DialogContent className="bg-slate-900 border-white/10 text-white max-w-4xl">
          <DialogHeader>
            <DialogTitle className="text-white">{text.history}</DialogTitle>
          </DialogHeader>
          <Table>
            <TableHeader>
              <TableRow className="border-white/10 hover:bg-transparent">
                <TableHead className="text-gray-400">{text.date}</TableHead>
                <TableHead className="text-gray-400">{text.method}</TableHead>
                <TableHead className="text-gray-400">{isZh ? '详情' : 'Details'}</TableHead>
                <TableHead className="text-gray-400 text-right">{text.amount}</TableHead>
                <TableHead className="text-gray-400 text-center">{text.status}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rechargeHistory.map((item) => (
                <TableRow key={item.id} className="border-white/5 hover:bg-white/5">
                  <TableCell className="text-gray-300">{item.createdAt}</TableCell>
                  <TableCell>
                    <div className="flex items-center gap-2 text-gray-300">
                      {getMethodIcon(item.method)}
                      <span>{getMethodLabel(item.method)}</span>
                    </div>
                  </TableCell>
                  <TableCell className="text-gray-400 text-sm">
                    {item.chain && <span>{item.chain}</span>}
                    {item.cardLast4 && <span>**** {item.cardLast4}</span>}
                    {item.bankName && <span>{item.bankName}</span>}
                    {item.txHash && (
                      <span className="font-mono text-xs">{item.txHash}</span>
                    )}
                  </TableCell>
                  <TableCell className="text-right text-white font-medium">${item.amount.toLocaleString()}</TableCell>
                  <TableCell className="text-center">{getStatusBadge(item.status)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </DialogContent>
      </Dialog>
    </div>
  );
}

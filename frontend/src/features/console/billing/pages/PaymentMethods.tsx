import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  CreditCard,
  Plus,
  Trash2,
  Star,
  Check,
  AlertCircle,
  Wallet,
  Building2,
  Bitcoin,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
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

interface PaymentMethod {
  id: string;
  type: 'card' | 'bank' | 'crypto';
  name: string;
  last4?: string;
  expiry?: string;
  address?: string;
  isDefault: boolean;
  isActive: boolean;
}

interface PaymentMethodsProps {
  methods?: PaymentMethod[];
}

export function PaymentMethods({
  methods = [
    { id: '1', type: 'card', name: 'Visa', last4: '4242', expiry: '12/27', isDefault: true, isActive: true },
    { id: '2', type: 'card', name: 'Mastercard', last4: '8888', expiry: '09/26', isDefault: false, isActive: true },
    { id: '3', type: 'bank', name: 'Bank of America', last4: '1234', isDefault: false, isActive: true },
    { id: '4', type: 'crypto', name: 'USDT (TRC20)', address: 'TX...1234', isDefault: false, isActive: false },
  ],
}: PaymentMethodsProps) {
  const { isZh } = useLanguage();
  const [paymentMethods, setPaymentMethods] = useState<PaymentMethod[]>(methods);
  const [isAddDialogOpen, setIsAddDialogOpen] = useState(false);

  const handleSetDefault = (id: string) => {
    setPaymentMethods(methods =>
      methods.map(m => ({ ...m, isDefault: m.id === id }))
    );
  };

  const handleToggleActive = (id: string) => {
    setPaymentMethods(methods =>
      methods.map(m =>
        m.id === id ? { ...m, isActive: !m.isActive } : m
      )
    );
  };

  const handleDelete = (id: string) => {
    setPaymentMethods(methods => methods.filter(m => m.id !== id));
  };

  const getIcon = (type: PaymentMethod['type']) => {
    switch (type) {
      case 'card':
        return CreditCard;
      case 'bank':
        return Building2;
      case 'crypto':
        return Bitcoin;
      default:
        return Wallet;
    }
  };

  const getColor = (type: PaymentMethod['type']) => {
    switch (type) {
      case 'card':
        return 'from-blue-500 to-cyan-500';
      case 'bank':
        return 'from-emerald-500 to-teal-500';
      case 'crypto':
        return 'from-amber-500 to-orange-500';
      default:
        return 'from-slate-500 to-slate-600';
    }
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <FadeIn>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold text-white">
              {isZh ? '支付方式' : 'Payment Methods'}
            </h1>
            <p className="text-slate-400 mt-1">
              {isZh ? '管理您的支付方式和账单信息' : 'Manage your payment methods and billing information'}
            </p>
          </div>
          <Dialog open={isAddDialogOpen} onOpenChange={setIsAddDialogOpen}>
            <DialogTrigger asChild>
              <Button className="bg-gradient-to-r from-blue-500 to-purple-500">
                <Plus className="w-4 h-4 mr-2" />
                {isZh ? '添加支付方式' : 'Add Payment Method'}
              </Button>
            </DialogTrigger>
            <DialogContent className="bg-slate-900 border-slate-700">
              <DialogHeader>
                <DialogTitle className="text-white">
                  {isZh ? '添加支付方式' : 'Add Payment Method'}
                </DialogTitle>
              </DialogHeader>
              <div className="space-y-4 mt-4">
                <div className="grid grid-cols-3 gap-2">
                  {[
                    { type: 'card', icon: CreditCard, label: isZh ? '银行卡' : 'Card' },
                    { type: 'bank', icon: Building2, label: isZh ? '银行账户' : 'Bank' },
                    { type: 'crypto', icon: Bitcoin, label: isZh ? '加密货币' : 'Crypto' },
                  ].map((item) => (
                    <Button
                      key={item.type}
                      variant="outline"
                      className="flex flex-col items-center gap-2 h-auto py-4 border-slate-700 hover:bg-slate-800"
                    >
                      <item.icon className="w-6 h-6" />
                      <span className="text-xs">{item.label}</span>
                    </Button>
                  ))}
                </div>
                <div className="space-y-2">
                  <Label className="text-slate-300">{isZh ? '卡号' : 'Card Number'}</Label>
                  <Input
                    placeholder="0000 0000 0000 0000"
                    className="bg-slate-800 border-slate-700 text-white"
                  />
                </div>
                <div className="grid grid-cols-2 gap-4">
                  <div className="space-y-2">
                    <Label className="text-slate-300">{isZh ? '到期日' : 'Expiry'}</Label>
                    <Input
                      placeholder="MM/YY"
                      className="bg-slate-800 border-slate-700 text-white"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-slate-300">CVC</Label>
                    <Input
                      placeholder="123"
                      className="bg-slate-800 border-slate-700 text-white"
                    />
                  </div>
                </div>
                <Button
                  className="w-full bg-gradient-to-r from-blue-500 to-purple-500"
                  onClick={() => setIsAddDialogOpen(false)}
                >
                  {isZh ? '添加' : 'Add'}
                </Button>
              </div>
            </DialogContent>
          </Dialog>
        </div>
      </FadeIn>

      {/* Payment Methods List */}
      <FadeIn delay={0.1}>
        <div className="space-y-4">
          {paymentMethods.map((method, index) => {
            const Icon = getIcon(method.type);
            return (
              <GlassCard key={method.id} className="p-5">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-4">
                    <div className={cn(
                      'w-12 h-12 rounded-xl bg-gradient-to-br flex items-center justify-center',
                      getColor(method.type)
                    )}>
                      <Icon className="w-6 h-6 text-white" />
                    </div>
                    <div>
                      <div className="flex items-center gap-2">
                        <span className="text-white font-medium">{method.name}</span>
                        {method.isDefault && (
                          <Badge className="bg-amber-500/10 text-amber-400 border-amber-500/20">
                            <Star className="w-3 h-3 mr-1" />
                            {isZh ? '默认' : 'Default'}
                          </Badge>
                        )}
                        {!method.isActive && (
                          <Badge variant="secondary" className="bg-slate-700 text-slate-400">
                            {isZh ? '已禁用' : 'Disabled'}
                          </Badge>
                        )}
                      </div>
                      <p className="text-slate-400 text-sm">
                        {method.type === 'crypto'
                          ? `${method.address?.slice(0, 10)}...${method.address?.slice(-4)}`
                          : method.type === 'bank'
                          ? `**** ${method.last4}`
                          : `**** **** **** ${method.last4} ${method.expiry ? `| ${method.expiry}` : ''}`}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-4">
                    <div className="flex items-center gap-2">
                      <span className="text-slate-400 text-sm">{isZh ? '启用' : 'Active'}</span>
                      <Switch
                        checked={method.isActive}
                        onCheckedChange={() => handleToggleActive(method.id)}
                      />
                    </div>
                    {!method.isDefault && method.isActive && (
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => handleSetDefault(method.id)}
                        className="text-slate-400 hover:text-white"
                      >
                        <Star className="w-4 h-4" />
                      </Button>
                    )}
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => handleDelete(method.id)}
                      className="text-red-400 hover:text-red-300 hover:bg-red-500/10"
                    >
                      <Trash2 className="w-4 h-4" />
                    </Button>
                  </div>
                </div>
              </GlassCard>
            );
          })}
        </div>
      </FadeIn>

      {/* Billing Address */}
      <FadeIn delay={0.2}>
        <GlassCard className="p-5">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-purple-500 to-pink-500 flex items-center justify-center">
                <Building2 className="w-5 h-5 text-white" />
              </div>
              <div>
                <h3 className="text-white font-medium">{isZh ? '账单地址' : 'Billing Address'}</h3>
                <p className="text-slate-400 text-sm">
                  {isZh ? '用于发票和税务目的' : 'Used for invoicing and tax purposes'}
                </p>
              </div>
            </div>
            <Button variant="outline" size="sm" className="border-slate-700 text-slate-300">
              {isZh ? '编辑' : 'Edit'}
            </Button>
          </div>
          <div className="bg-slate-800/50 rounded-lg p-4 space-y-1">
            <p className="text-white">GAAS Platform Inc.</p>
            <p className="text-slate-400">123 Blockchain Street</p>
            <p className="text-slate-400">San Francisco, CA 94105</p>
            <p className="text-slate-400">United States</p>
          </div>
        </GlassCard>
      </FadeIn>

      {/* Auto-Pay Settings */}
      <FadeIn delay={0.3}>
        <GlassCard className="p-5">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-emerald-500 to-teal-500 flex items-center justify-center">
                <Check className="w-5 h-5 text-white" />
              </div>
              <div>
                <h3 className="text-white font-medium">{isZh ? '自动付款' : 'Auto-Pay'}</h3>
                <p className="text-slate-400 text-sm">
                  {isZh ? '余额不足时自动充值' : 'Automatically recharge when balance is low'}
                </p>
              </div>
            </div>
            <Switch />
          </div>
        </GlassCard>
      </FadeIn>
    </div>
  );
}

export default PaymentMethods;

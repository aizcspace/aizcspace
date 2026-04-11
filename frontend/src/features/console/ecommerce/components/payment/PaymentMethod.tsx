/**
 * 支付方式选择
 * Payment Method Selection
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  CreditCard,
  Wallet,
  Bitcoin,
  QrCode,
  Plus,
  Check,
  Shield,
  AlertCircle,
  Sparkles,
} from 'lucide-react';
import { motion } from 'framer-motion';
import type { PaymentMethod as PaymentMethodType } from '../../types/cart';

interface PaymentMethodProps {
  selectedMethod: PaymentMethodType | null;
  onSelect: (method: PaymentMethodType) => void;
  total: number;
}

const defaultPaymentMethods: PaymentMethodType[] = [
  {
    id: 'aizc',
    type: 'aizc_token',
    name: 'AIZC Token',
    icon: '/icons/aizc.svg',
    isDefault: true,
  },
  {
    id: 'ait',
    type: 'ait_token',
    name: 'AIT Token',
    icon: '/icons/ait.svg',
    isDefault: false,
  },
  {
    id: 'eth',
    type: 'crypto',
    name: 'Ethereum',
    icon: '/icons/eth.svg',
    isDefault: false,
  },
  {
    id: 'usdt',
    type: 'crypto',
    name: 'USDT',
    icon: '/icons/usdt.svg',
    isDefault: false,
  },
];

export function PaymentMethod({ selectedMethod, onSelect, total }: PaymentMethodProps) {
  const { isZh } = useLanguage();
  const [methods, setMethods] = useState<PaymentMethodType[]>(defaultPaymentMethods);
  const [showAddCard, setShowAddCard] = useState(false);
  const [selectedId, setSelectedId] = useState(selectedMethod?.id || 'aizc');

  const handleSelect = (id: string) => {
    setSelectedId(id);
    const method = methods.find((m) => m.id === id);
    if (method) {
      onSelect(method);
    }
  };

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'AIZC',
      minimumFractionDigits: 2,
    }).format(price);
  };

  const getMethodIcon = (type: string) => {
    switch (type) {
      case 'aizc_token':
      case 'ait_token':
        return <Sparkles className="w-5 h-5 text-orange-400" />;
      case 'crypto':
        return <Bitcoin className="w-5 h-5 text-amber-400" />;
      case 'credit_card':
      case 'debit_card':
        return <CreditCard className="w-5 h-5 text-blue-400" />;
      default:
        return <Wallet className="w-5 h-5 text-slate-400" />;
    }
  };

  return (
    <div className="space-y-6">
      {/* Token Payment Section */}
      <div>
        <h3 className="text-sm font-medium text-slate-400 mb-3 flex items-center gap-2">
          <Sparkles className="w-4 h-4" />
          {isZh ? '代币支付' : 'Token Payment'}
        </h3>
        <RadioGroup value={selectedId} onValueChange={handleSelect}>
          <div className="grid gap-3">
            {methods
              .filter((m) => m.type === 'aizc_token' || m.type === 'ait_token')
              .map((method) => (
                <motion.div
                  key={method.id}
                  whileHover={{ scale: 1.01 }}
                  whileTap={{ scale: 0.99 }}
                >
                  <Card
                    className={`cursor-pointer transition-colors ${
                      selectedId === method.id
                        ? 'border-orange-500 bg-orange-500/10'
                        : 'border-white/5 hover:border-white/20'
                    }`}
                    onClick={() => handleSelect(method.id)}
                  >
                    <CardContent className="p-4">
                      <div className="flex items-center gap-4">
                        <RadioGroupItem
                          value={method.id}
                          id={method.id}
                          className="border-white/20"
                        />
                        <div className="w-10 h-10 rounded-lg bg-slate-700 flex items-center justify-center">
                          {getMethodIcon(method.type)}
                        </div>
                        <div className="flex-1">
                          <div className="flex items-center gap-2">
                            <label
                              htmlFor={method.id}
                              className="font-medium text-white cursor-pointer"
                            >
                              {method.name}
                            </label>
                            {method.isDefault && (
                              <Badge
                                variant="secondary"
                                className="bg-orange-500/20 text-orange-400"
                              >
                                {isZh ? '推荐' : 'Recommended'}
                              </Badge>
                            )}
                          </div>
                          <p className="text-sm text-slate-400 mt-1">
                            {method.type === 'aizc_token'
                              ? isZh
                                ? '使用 AIZC 代币支付，享受专属优惠'
                                : 'Pay with AIZC tokens for exclusive benefits'
                              : isZh
                              ? '使用 AIT 代币支付'
                              : 'Pay with AIT tokens'}
                          </p>
                        </div>
                        {selectedId === method.id && (
                          <Check className="w-5 h-5 text-orange-400" />
                        )}
                      </div>
                    </CardContent>
                  </Card>
                </motion.div>
              ))}
          </div>
        </RadioGroup>
      </div>

      {/* Crypto Payment Section */}
      <div>
        <h3 className="text-sm font-medium text-slate-400 mb-3 flex items-center gap-2">
          <Bitcoin className="w-4 h-4" />
          {isZh ? '加密货币' : 'Cryptocurrency'}
        </h3>
        <RadioGroup value={selectedId} onValueChange={handleSelect}>
          <div className="grid gap-3">
            {methods
              .filter((m) => m.type === 'crypto')
              .map((method) => (
                <motion.div
                  key={method.id}
                  whileHover={{ scale: 1.01 }}
                  whileTap={{ scale: 0.99 }}
                >
                  <Card
                    className={`cursor-pointer transition-colors ${
                      selectedId === method.id
                        ? 'border-orange-500 bg-orange-500/10'
                        : 'border-white/5 hover:border-white/20'
                    }`}
                    onClick={() => handleSelect(method.id)}
                  >
                    <CardContent className="p-4">
                      <div className="flex items-center gap-4">
                        <RadioGroupItem
                          value={method.id}
                          id={method.id}
                          className="border-white/20"
                        />
                        <div className="w-10 h-10 rounded-lg bg-slate-700 flex items-center justify-center">
                          {getMethodIcon(method.type)}
                        </div>
                        <div className="flex-1">
                          <label
                            htmlFor={method.id}
                            className="font-medium text-white cursor-pointer"
                          >
                            {method.name}
                          </label>
                          <p className="text-sm text-slate-400 mt-1">
                            {isZh
                              ? '通过区块链安全支付'
                              : 'Secure payment via blockchain'}
                          </p>
                        </div>
                        {selectedId === method.id && (
                          <Check className="w-5 h-5 text-orange-400" />
                        )}
                      </div>
                    </CardContent>
                  </Card>
                </motion.div>
              ))}
          </div>
        </RadioGroup>
      </div>

      {/* Payment Security Info */}
      <div className="p-4 bg-slate-700/30 rounded-lg flex items-start gap-3">
        <Shield className="w-5 h-5 text-green-400 mt-0.5" />
        <div>
          <p className="text-sm font-medium text-white">
            {isZh ? '安全支付保障' : 'Secure Payment Guarantee'}
          </p>
          <p className="text-sm text-slate-400 mt-1">
            {isZh
              ? '您的支付信息通过 SSL 加密保护。我们支持多种安全支付方式。'
              : 'Your payment information is protected with SSL encryption. We support multiple secure payment methods.'}
          </p>
        </div>
      </div>

      {/* Total Display */}
      <div className="p-4 bg-slate-800/50 rounded-lg border border-white/5">
        <div className="flex items-center justify-between">
          <span className="text-slate-400">{isZh ? '支付金额' : 'Amount to Pay'}</span>
          <span className="text-2xl font-bold text-white">{formatPrice(total)}</span>
        </div>
      </div>
    </div>
  );
}

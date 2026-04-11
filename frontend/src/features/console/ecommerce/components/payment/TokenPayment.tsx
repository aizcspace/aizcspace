/**
 * 代币支付组件
 * Token Payment Component
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Alert,
  AlertDescription,
} from '@/components/ui/alert';
import {
  Sparkles,
  Wallet,
  QrCode,
  Copy,
  Check,
  Clock,
  AlertCircle,
  ArrowRight,
  RefreshCw,
  ExternalLink,
} from 'lucide-react';
import { motion } from 'framer-motion';
import { Label } from '@/components/ui/label';
import type { TokenPaymentInfo, PaymentConfirmation } from '../../types/cart';

interface TokenPaymentProps {
  amount: number;
  tokenType: 'AIZC' | 'AIT';
  walletAddress: string;
  onConfirm: (confirmation: PaymentConfirmation) => void;
  onCancel: () => void;
}

export function TokenPayment({
  amount,
  tokenType,
  walletAddress,
  onConfirm,
  onCancel,
}: TokenPaymentProps) {
  const { isZh } = useLanguage();
  const [copied, setCopied] = useState(false);
  const [timeLeft, setTimeLeft] = useState(1800); // 30 minutes
  const [isConfirming, setIsConfirming] = useState(false);
  const [txHash, setTxHash] = useState('');

  // 模拟代币价格
  const tokenPrice = tokenType === 'AIZC' ? 0.5 : 0.25;
  const tokenAmount = amount / tokenPrice;

  const handleCopyAddress = () => {
    navigator.clipboard.writeText(walletAddress);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const handleConfirmPayment = async () => {
    if (!txHash.trim()) return;

    setIsConfirming(true);
    // 模拟区块链确认
    await new Promise((resolve) => setTimeout(resolve, 3000));

    setIsConfirming(false);
    onConfirm({
      orderId: Date.now().toString(),
      orderNo: 'ORD-' + Date.now().toString(36).toUpperCase(),
      paymentId: 'PAY-' + Date.now().toString(),
      amount,
      currency: tokenType,
      status: 'completed',
      method: tokenType,
      transactionId: txHash,
      paidAt: new Date().toISOString(),
    });
  };

  const formatTime = (seconds: number) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
  };

  return (
    <div className="space-y-6">
      {/* Payment Info */}
      <div className="text-center">
        <div className="w-16 h-16 mx-auto mb-4 rounded-full bg-gradient-to-br from-orange-500 to-amber-500 flex items-center justify-center">
          <Sparkles className="w-8 h-8 text-white" />
        </div>
        <h2 className="text-2xl font-bold text-white mb-2">
          {isZh ? `${tokenType} 支付` : `${tokenType} Payment`}
        </h2>
        <p className="text-slate-400">
          {isZh
            ? '请使用您的钱包完成支付'
            : 'Please complete the payment using your wallet'}
        </p>
      </div>

      {/* Amount Display */}
      <Card className="bg-slate-700/30 border-white/5">
        <CardContent className="p-6">
          <div className="text-center">
            <p className="text-sm text-slate-400 mb-2">
              {isZh ? '支付金额' : 'Amount to Pay'}
            </p>
            <div className="flex items-baseline justify-center gap-2">
              <span className="text-4xl font-bold text-white">
                {tokenAmount.toFixed(4)}
              </span>
              <span className="text-xl text-orange-400">{tokenType}</span>
            </div>
            <p className="text-sm text-slate-500 mt-2">
              ≈ {new Intl.NumberFormat('en-US', {
                style: 'currency',
                currency: 'USD',
              }).format(amount)} USD
            </p>
          </div>
        </CardContent>
      </Card>

      {/* QR Code */}
      <Card className="bg-slate-700/30 border-white/5">
        <CardContent className="p-6">
          <div className="flex flex-col items-center">
            <div className="w-48 h-48 bg-white rounded-lg flex items-center justify-center mb-4">
              {/* 这里应该显示真实的 QR Code */}
              <QrCode className="w-40 h-40 text-slate-900" />
            </div>
            <p className="text-sm text-slate-400 text-center">
              {isZh ? '扫描二维码支付' : 'Scan QR code to pay'}
            </p>
          </div>
        </CardContent>
      </Card>

      {/* Wallet Address */}
      <Card className="bg-slate-700/30 border-white/5">
        <CardContent className="p-4">
          <div className="flex items-center justify-between mb-2">
            <span className="text-sm text-slate-400">
              {isZh ? '收款地址' : 'Payment Address'}
            </span>
            <Button
              variant="ghost"
              size="sm"
              onClick={handleCopyAddress}
              className="text-orange-400 hover:text-orange-300"
            >
              {copied ? (
                <Check className="w-4 h-4 mr-1" />
              ) : (
                <Copy className="w-4 h-4 mr-1" />
              )}
              {copied ? (isZh ? '已复制' : 'Copied') : (isZh ? '复制' : 'Copy')}
            </Button>
          </div>
          <code className="block p-3 bg-slate-800 rounded-lg text-sm text-slate-300 break-all font-mono">
            {walletAddress}
          </code>
        </CardContent>
      </Card>

      {/* Countdown */}
      <Alert className="bg-amber-500/10 border-amber-500/20">
        <Clock className="w-4 h-4 text-amber-400" />
        <AlertDescription className="text-amber-400 flex items-center gap-2">
          <span>{isZh ? '支付倒计时:' : 'Payment expires in:'}</span>
          <span className="font-mono font-bold">{formatTime(timeLeft)}</span>
        </AlertDescription>
      </Alert>

      {/* Transaction Hash Input */}
      <div className="space-y-2">
        <Label className="text-slate-300">
          {isZh ? '交易哈希 (可选)' : 'Transaction Hash (Optional)'}
        </Label>
        <Input
          value={txHash}
          onChange={(e) => setTxHash(e.target.value)}
          placeholder={isZh ? '输入交易哈希以加速确认' : 'Enter transaction hash to speed up confirmation'}
          className="bg-slate-700/50 border-white/10 text-white"
        />
      </div>

      {/* Instructions */}
      <div className="p-4 bg-slate-700/30 rounded-lg space-y-2">
        <h4 className="font-medium text-white flex items-center gap-2">
          <AlertCircle className="w-4 h-4 text-orange-400" />
          {isZh ? '支付说明' : 'Payment Instructions'}
        </h4>
        <ol className="text-sm text-slate-400 space-y-1 list-decimal list-inside">
          <li>{isZh ? '打开您的钱包应用' : 'Open your wallet app'}</li>
          <li>{isZh ? '扫描上方的二维码或复制地址' : 'Scan the QR code or copy the address'}</li>
          <li>{isZh ? '发送准确的代币金额' : 'Send the exact token amount'}</li>
          <li>{isZh ? '等待区块链确认' : 'Wait for blockchain confirmation'}</li>
        </ol>
      </div>

      {/* Action Buttons */}
      <div className="flex gap-4">
        <Button
          variant="outline"
          onClick={onCancel}
          className="flex-1 border-white/10 text-white hover:bg-white/10"
        >
          {isZh ? '取消' : 'Cancel'}
        </Button>
        <Button
          onClick={handleConfirmPayment}
          disabled={isConfirming}
          className="flex-1 bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
        >
          {isConfirming ? (
            <>
              <RefreshCw className="w-4 h-4 mr-2 animate-spin" />
              {isZh ? '确认中...' : 'Confirming...'}
            </>
          ) : (
            <>
              <Check className="w-4 h-4 mr-2" />
              {isZh ? '我已完成支付' : 'I\'ve Completed Payment'}
            </>
          )}
        </Button>
      </div>
    </div>
  );
}


/**
 * 支付确认组件
 * Payment Confirmation Component
 */

import { useEffect, useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import {
  Check,
  Clock,
  AlertCircle,
  ExternalLink,
  Download,
  Share2,
  Printer,
  ShoppingBag,
  FileText,
  ArrowRight,
  Loader2,
} from 'lucide-react';
import { motion } from 'framer-motion';
import type { PaymentConfirmation } from '../../types/cart';
import type { Order } from '../../types';

interface PaymentConfirmationProps {
  confirmation: PaymentConfirmation;
  order?: Order;
}

export function PaymentConfirmationComponent({ confirmation, order }: PaymentConfirmationProps) {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [countdown, setCountdown] = useState(5);

  useEffect(() => {
    if (confirmation.status === 'completed' && countdown > 0) {
      const timer = setTimeout(() => setCountdown(countdown - 1), 1000);
      return () => clearTimeout(timer);
    }
  }, [countdown, confirmation.status]);

  const formatPrice = (price: number, currency?: string) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: currency || 'AIZC',
      minimumFractionDigits: 2,
    }).format(price);
  };

  const formatDate = (dateString?: string) => {
    if (!dateString) return '-';
    return new Date(dateString).toLocaleString(isZh ? 'zh-CN' : 'en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const getStatusConfig = () => {
    switch (confirmation.status) {
      case 'completed':
        return {
          icon: Check,
          color: 'text-green-400',
          bgColor: 'bg-green-500/20',
          label: isZh ? '支付成功' : 'Payment Successful',
          description: isZh
            ? '您的订单已确认，我们会尽快处理。'
            : 'Your order has been confirmed and will be processed soon.',
        };
      case 'pending':
        return {
          icon: Clock,
          color: 'text-amber-400',
          bgColor: 'bg-amber-500/20',
          label: isZh ? '等待支付' : 'Payment Pending',
          description: isZh
            ? '请完成支付以确认您的订单。'
            : 'Please complete the payment to confirm your order.',
        };
      case 'processing':
        return {
          icon: Loader2,
          color: 'text-blue-400',
          bgColor: 'bg-blue-500/20',
          label: isZh ? '处理中' : 'Processing',
          description: isZh
            ? '正在确认您的支付，请稍候...'
            : 'Confirming your payment, please wait...',
        };
      case 'failed':
        return {
          icon: AlertCircle,
          color: 'text-red-400',
          bgColor: 'bg-red-500/20',
          label: isZh ? '支付失败' : 'Payment Failed',
          description: isZh
            ? '支付未能完成，请重试或更换支付方式。'
            : 'Payment could not be completed. Please try again or use a different payment method.',
        };
      default:
        return {
          icon: Clock,
          color: 'text-slate-400',
          bgColor: 'bg-slate-500/20',
          label: isZh ? '未知状态' : 'Unknown Status',
          description: '',
        };
    }
  };

  const status = getStatusConfig();
  const StatusIcon = status.icon;

  return (
    <div className="max-w-2xl mx-auto p-6">
      {/* Success Animation */}
      <motion.div
        initial={{ opacity: 0, scale: 0.9 }}
        animate={{ opacity: 1, scale: 1 }}
        className="text-center mb-8"
      >
        <motion.div
          initial={{ scale: 0 }}
          animate={{ scale: 1 }}
          transition={{ type: 'spring', stiffness: 200, damping: 15 }}
          className={`w-20 h-20 mx-auto mb-6 rounded-full ${status.bgColor} flex items-center justify-center`}
        >
          <StatusIcon className={`w-10 h-10 ${status.color}`} />
        </motion.div>

        <h1 className="text-3xl font-bold text-white mb-2">{status.label}</h1>
        <p className="text-slate-400">{status.description}</p>

        {confirmation.status === 'completed' && countdown > 0 && (
          <p className="text-sm text-slate-500 mt-4">
            {isZh
              ? `${countdown} 秒后自动跳转到订单详情...`
              : `Redirecting to order details in ${countdown} seconds...`}
          </p>
        )}
      </motion.div>

      {/* Order Details Card */}
      <Card className="bg-slate-800/50 border-white/5 mb-6">
        <CardHeader>
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <FileText className="w-5 h-5 text-orange-400" />
              <CardTitle className="text-white">
                {isZh ? '订单详情' : 'Order Details'}
              </CardTitle>
            </div>
            <Badge
              variant="secondary"
              className={
                confirmation.status === 'completed'
                  ? 'bg-green-500/20 text-green-400'
                  : confirmation.status === 'failed'
                  ? 'bg-red-500/20 text-red-400'
                  : 'bg-amber-500/20 text-amber-400'
              }
            >
              {confirmation.status === 'completed'
                ? isZh ? '已支付' : 'Paid'
                : confirmation.status === 'failed'
                ? isZh ? '失败' : 'Failed'
                : isZh ? '待处理' : 'Pending'}
            </Badge>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          {/* Order Number */}
          <div className="flex justify-between items-center p-3 bg-slate-700/30 rounded-lg">
            <span className="text-slate-400">{isZh ? '订单编号' : 'Order Number'}</span>
            <div className="flex items-center gap-2">
              <span className="font-mono font-medium text-white">{confirmation.orderNo}</span>
              <Button variant="ghost" size="icon" className="h-8 w-8 text-slate-400 hover:text-white">
                <Share2 className="w-4 h-4" />
              </Button>
            </div>
          </div>

          <Separator className="bg-white/10" />

          {/* Payment Details */}
          <div className="space-y-2">
            <div className="flex justify-between text-sm">
              <span className="text-slate-400">{isZh ? '支付金额' : 'Amount Paid'}</span>
              <span className="font-medium text-white">
                {formatPrice(confirmation.amount, confirmation.currency)}
              </span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-slate-400">{isZh ? '支付方式' : 'Payment Method'}</span>
              <span className="font-medium text-white">{confirmation.method}</span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-slate-400">{isZh ? '支付时间' : 'Payment Time'}</span>
              <span className="font-medium text-white">{formatDate(confirmation.paidAt)}</span>
            </div>
            {confirmation.transactionId && (
              <div className="flex justify-between text-sm">
                <span className="text-slate-400">{isZh ? '交易ID' : 'Transaction ID'}</span>
                <div className="flex items-center gap-2">
                  <span className="font-mono text-xs text-slate-300 truncate max-w-[150px]">
                    {confirmation.transactionId}
                  </span>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-6 w-6 text-slate-400 hover:text-white"
                    onClick={() => window.open(`https://explorer.aptoslabs.com/txn/${confirmation.transactionId}`, '_blank')}
                  >
                    <ExternalLink className="w-3 h-3" />
                  </Button>
                </div>
              </div>
            )}
          </div>

          {order && (
            <>
              <Separator className="bg-white/10" />

              {/* Order Info */}
              <div className="space-y-2">
                <div className="flex justify-between text-sm">
                  <span className="text-slate-400">{isZh ? '订单状态' : 'Order Status'}</span>
                  <span className="font-medium text-white">
                    {isZh ? '待发货' : 'Pending Shipment'}
                  </span>
                </div>
                <div className="flex justify-between text-sm">
                  <span className="text-slate-400">{isZh ? '预计发货' : 'Estimated Shipping'}</span>
                  <span className="font-medium text-white">
                    {isZh ? '1-3 个工作日' : '1-3 Business Days'}
                  </span>
                </div>
              </div>
            </>
          )}
        </CardContent>
      </Card>

      {/* Action Buttons */}
      <div className="grid grid-cols-2 gap-4">
        <Button
          variant="outline"
          onClick={() => navigation.push('/console/ecommerce/products')}
          className="border-white/10 text-white hover:bg-white/10"
        >
          <ShoppingBag className="w-4 h-4 mr-2" />
          {isZh ? '继续购物' : 'Continue Shopping'}
        </Button>
        <Button
          onClick={() => navigation.push(`/console/ecommerce/orders/${confirmation.orderId}`)}
          className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
        >
          {isZh ? '查看订单' : 'View Order'}
          <ArrowRight className="w-4 h-4 ml-2" />
        </Button>
      </div>

      {/* Additional Actions */}
      <div className="flex justify-center gap-4 mt-6">
        <Button variant="ghost" size="sm" className="text-slate-400 hover:text-white">
          <Download className="w-4 h-4 mr-2" />
          {isZh ? '下载收据' : 'Download Receipt'}
        </Button>
        <Button variant="ghost" size="sm" className="text-slate-400 hover:text-white">
          <Printer className="w-4 h-4 mr-2" />
          {isZh ? '打印' : 'Print'}
        </Button>
        <Button variant="ghost" size="sm" className="text-slate-400 hover:text-white">
          <Share2 className="w-4 h-4 mr-2" />
          {isZh ? '分享' : 'Share'}
        </Button>
      </div>
    </div>
  );
}

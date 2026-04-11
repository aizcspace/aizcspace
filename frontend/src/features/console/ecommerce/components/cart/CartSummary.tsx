/**
 * 购物车订单摘要
 * Cart Order Summary Component
 */

import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { Badge } from '@/components/ui/badge';
import {
  ShoppingBag,
  Truck,
  Receipt,
  Tag,
  AlertCircle,
  ChevronRight,
  ShieldCheck,
  Clock,
} from 'lucide-react';
import { motion } from 'framer-motion';

interface CartSummaryProps {
  subtotal: number;
  shippingCost: number;
  tax: number;
  total: number;
  discount: number;
  itemCount: number;
  onCheckout: () => void;
  isCheckoutDisabled?: boolean;
  showFullDetails?: boolean;
}

export function CartSummary({
  subtotal,
  shippingCost,
  tax,
  total,
  discount,
  itemCount,
  onCheckout,
  isCheckoutDisabled = false,
  showFullDetails = true,
}: CartSummaryProps) {
  const { isZh } = useLanguage();

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'AIZC',
      minimumFractionDigits: 2,
    }).format(price);
  };

  const isFreeShipping = shippingCost === 0 && subtotal > 0;
  const remainingForFreeShipping = Math.max(0, 299 - subtotal);

  return (
    <motion.div
      initial={{ opacity: 0, x: 20 }}
      animate={{ opacity: 1, x: 0 }}
      className="sticky top-6"
    >
      <Card className="bg-slate-800/50 border-white/5">
        <CardHeader className="pb-4">
          <div className="flex items-center gap-2">
            <Receipt className="w-5 h-5 text-orange-400" />
            <CardTitle className="text-white">
              {isZh ? '订单摘要' : 'Order Summary'}
            </CardTitle>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          {/* Price Breakdown */}
          <div className="space-y-3">
            <div className="flex justify-between text-sm">
              <span className="text-slate-400">
                {isZh ? '小计' : 'Subtotal'}
              </span>
              <span className="text-white font-medium">
                {formatPrice(subtotal)}
              </span>
            </div>

            {/* Discount */}
            {discount > 0 && (
              <div className="flex justify-between text-sm">
                <span className="text-green-400 flex items-center gap-1">
                  <Tag className="w-4 h-4" />
                  {isZh ? '折扣' : 'Discount'}
                </span>
                <span className="text-green-400 font-medium">
                  -{formatPrice(discount)}
                </span>
              </div>
            )}

            {/* Shipping */}
            <div className="flex justify-between text-sm">
              <span className="text-slate-400 flex items-center gap-1">
                <Truck className="w-4 h-4" />
                {isZh ? '运费' : 'Shipping'}
              </span>
              <div className="text-right">
                {isFreeShipping ? (
                  <Badge variant="outline" className="border-green-500/50 text-green-400">
                    {isZh ? '免费' : 'Free'}
                  </Badge>
                ) : (
                  <span className="text-white font-medium">
                    {formatPrice(shippingCost)}
                  </span>
                )}
              </div>
            </div>

            {/* Tax */}
            <div className="flex justify-between text-sm">
              <span className="text-slate-400">
                {isZh ? '税费' : 'Tax'}
              </span>
              <span className="text-white font-medium">
                {formatPrice(tax)}
              </span>
            </div>
          </div>

          <Separator className="bg-white/10" />

          {/* Total */}
          <div className="flex justify-between items-center">
            <span className="text-lg font-semibold text-white">
              {isZh ? '总计' : 'Total'}
            </span>
            <div className="text-right">
              <span className="text-2xl font-bold text-white">
                {formatPrice(total)}
              </span>
              <p className="text-xs text-slate-400 mt-1">
                {isZh
                  ? `包含 ${itemCount} 件商品`
                  : `Includes ${itemCount} items`}
              </p>
            </div>
          </div>

          {/* Free Shipping Notice */}
          {!isFreeShipping && subtotal > 0 && remainingForFreeShipping > 0 && (
            <div className="bg-amber-500/10 border border-amber-500/20 rounded-lg p-3">
              <div className="flex items-start gap-2">
                <Truck className="w-4 h-4 text-amber-400 mt-0.5" />
                <div>
                  <p className="text-sm text-amber-400 font-medium">
                    {isZh ? '再差一点就免运费了！' : 'Almost there for free shipping!'}
                  </p>
                  <p className="text-xs text-slate-400 mt-1">
                    {isZh
                      ? `再购买 ${formatPrice(remainingForFreeShipping)} 即可享受免费配送`
                      : `Add ${formatPrice(remainingForFreeShipping)} more for free shipping`}
                  </p>
                </div>
              </div>
            </div>
          )}

          {/* Checkout Button */}
          <Button
            onClick={onCheckout}
            disabled={isCheckoutDisabled}
            className="w-full h-12 bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90 text-white font-semibold"
          >
            <ShoppingBag className="w-5 h-5 mr-2" />
            {isZh ? '去结账' : 'Proceed to Checkout'}
            <ChevronRight className="w-5 h-5 ml-2" />
          </Button>

          {/* Trust Badges */}
          {showFullDetails && (
            <div className="grid grid-cols-2 gap-3 pt-4 border-t border-white/5">
              <div className="flex items-center gap-2 text-xs text-slate-400">
                <ShieldCheck className="w-4 h-4 text-green-400" />
                <span>{isZh ? '安全支付' : 'Secure Payment'}</span>
              </div>
              <div className="flex items-center gap-2 text-xs text-slate-400">
                <Clock className="w-4 h-4 text-blue-400" />
                <span>{isZh ? '快速配送' : 'Fast Delivery'}</span>
              </div>
            </div>
          )}

          {/* Payment Methods */}
          {showFullDetails && (
            <div className="pt-2">
              <p className="text-xs text-slate-500 text-center mb-2">
                {isZh ? '支持的支付方式' : 'Accepted payment methods'}
              </p>
              <div className="flex items-center justify-center gap-2">
                {['AIZC', 'AIT', 'ETH', 'USDT'].map((method) => (
                  <Badge
                    key={method}
                    variant="secondary"
                    className="bg-slate-700 text-slate-300 text-xs"
                  >
                    {method}
                  </Badge>
                ))}
              </div>
            </div>
          )}
        </CardContent>
      </Card>
    </motion.div>
  );
}

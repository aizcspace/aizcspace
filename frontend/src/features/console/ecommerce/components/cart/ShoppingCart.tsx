/**
 * 购物车页面
 * Shopping Cart Page
 */

import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useLanguage } from '@/context/LanguageContext';
import { useCartStore } from '../../stores/cartStore';
import { CartItem } from './CartItem';
import { CartSummary } from './CartSummary';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Checkbox } from '@/components/ui/checkbox';
import { Separator } from '@/components/ui/separator';
import { Badge } from '@/components/ui/badge';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import {
  ShoppingBag,
  ArrowLeft,
  Trash2,
  Heart,
  ShoppingCartIcon,
  Tag,
  AlertCircle,
  ChevronRight,
  Package,
  Sparkles,
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';

export function ShoppingCart() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [clearDialogOpen, setClearDialogOpen] = useState(false);
  const [couponCode, setCouponCodeInput] = useState('');
  const [isApplyingCoupon, setIsApplyingCoupon] = useState(false);

  const {
    items,
    subtotal,
    shippingCost,
    tax,
    total,
    itemCount,
    discount,
    couponCode: appliedCoupon,
    setDiscount,
    setCouponCode,
    clearCart,
    saveForLater,
    moveToCart,
  } = useCartStore();

  const activeItems = items.filter((item) => !item.savedForLater);
  const savedItems = items.filter((item) => item.savedForLater);

  const handleApplyCoupon = async () => {
    if (!couponCode.trim()) return;

    setIsApplyingCoupon(true);
    // 模拟API调用
    await new Promise((resolve) => setTimeout(resolve, 1000));

    // 模拟优惠券验证
    if (couponCode.toUpperCase() === 'SAVE10') {
      const discountAmount = Math.min(subtotal * 0.1, 100);
      setDiscount(discountAmount);
      setCouponCode(couponCode.toUpperCase());
    } else if (couponCode.toUpperCase() === 'SAVE20') {
      const discountAmount = Math.min(subtotal * 0.2, 200);
      setDiscount(discountAmount);
      setCouponCode(couponCode.toUpperCase());
    } else {
      // 无效优惠券
      setDiscount(0);
      setCouponCode(null);
    }

    setIsApplyingCoupon(false);
  };

  const handleRemoveCoupon = () => {
    setDiscount(0);
    setCouponCode(null);
    setCouponCodeInput('');
  };

  const handleClearCart = () => {
    clearCart();
    setClearDialogOpen(false);
  };

  const handleCheckout = () => {
    navigation.push('/console/ecommerce/checkout');
  };

  const handleContinueShopping = () => {
    navigation.push('/console/ecommerce/products');
  };

  if (items.length === 0) {
    return (
      <div className="min-h-[600px] flex flex-col items-center justify-center p-8">
        <motion.div
          initial={{ opacity: 0, scale: 0.9 }}
          animate={{ opacity: 1, scale: 1 }}
          className="text-center"
        >
          <div className="w-32 h-32 mx-auto mb-6 rounded-full bg-slate-800 flex items-center justify-center">
            <ShoppingCartIcon className="w-16 h-16 text-slate-600" />
          </div>
          <h2 className="text-2xl font-bold text-white mb-2">
            {isZh ? '购物车是空的' : 'Your Cart is Empty'}
          </h2>
          <p className="text-slate-400 mb-8 max-w-md">
            {isZh
              ? '看起来您还没有添加任何商品。浏览我们的精选商品，找到您喜欢的产品！'
              : 'Looks like you haven\'t added anything yet. Browse our collection to find what you love!'}
          </p>
          <Button
            onClick={handleContinueShopping}
            className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
            size="lg"
          >
            <ShoppingBag className="w-5 h-5 mr-2" />
            {isZh ? '继续购物' : 'Continue Shopping'}
          </Button>
        </motion.div>
      </div>
    );
  }

  return (
    <div className="p-6 max-w-7xl mx-auto">
      {/* Header */}
      <div className="flex items-center justify-between mb-8">
        <div>
          <h1 className="text-3xl font-bold text-white mb-2">
            {isZh ? '购物车' : 'Shopping Cart'}
          </h1>
          <p className="text-slate-400">
            {isZh
              ? `您有 ${itemCount} 件商品在购物车中`
              : `You have ${itemCount} items in your cart`}
          </p>
        </div>
        <Button
          variant="outline"
          onClick={handleContinueShopping}
          className="border-white/10 text-white hover:bg-white/10"
        >
          <ArrowLeft className="w-4 h-4 mr-2" />
          {isZh ? '继续购物' : 'Continue Shopping'}
        </Button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Cart Items */}
        <div className="lg:col-span-2 space-y-6">
          {/* Active Items */}
          <div className="bg-slate-800/50 rounded-xl border border-white/5 overflow-hidden">
            <div className="p-4 border-b border-white/5 flex items-center justify-between">
              <div className="flex items-center gap-3">
                <Package className="w-5 h-5 text-orange-400" />
                <h2 className="text-lg font-semibold text-white">
                  {isZh ? '购物车商品' : 'Cart Items'}
                </h2>
                <Badge variant="secondary" className="bg-slate-700">
                  {activeItems.length}
                </Badge>
              </div>
              {activeItems.length > 0 && (
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => setClearDialogOpen(true)}
                  className="text-red-400 hover:text-red-300 hover:bg-red-500/10"
                >
                  <Trash2 className="w-4 h-4 mr-2" />
                  {isZh ? '清空' : 'Clear'}
                </Button>
              )}
            </div>

            <AnimatePresence mode="popLayout">
              {activeItems.length === 0 ? (
                <motion.div
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  className="p-8 text-center text-slate-400"
                >
                  {isZh ? '没有活跃的商品' : 'No active items'}
                </motion.div>
              ) : (
                activeItems.map((item) => (
                  <CartItem
                    key={`${item.productId}-${item.sku}`}
                    item={item}
                    onSaveForLater={() => saveForLater(item.productId, item.sku)}
                  />
                ))
              )}
            </AnimatePresence>
          </div>

          {/* Saved for Later */}
          {savedItems.length > 0 && (
            <div className="bg-slate-800/50 rounded-xl border border-white/5 overflow-hidden">
              <div className="p-4 border-b border-white/5 flex items-center gap-3">
                <Heart className="w-5 h-5 text-pink-400" />
                <h2 className="text-lg font-semibold text-white">
                  {isZh ? '稍后购买' : 'Saved for Later'}
                </h2>
                <Badge variant="secondary" className="bg-slate-700">
                  {savedItems.length}
                </Badge>
              </div>

              <AnimatePresence mode="popLayout">
                {savedItems.map((item) => (
                  <CartItem
                    key={`saved-${item.productId}-${item.sku}`}
                    item={item}
                    isSaved
                    onMoveToCart={() => moveToCart(item.productId, item.sku)}
                  />
                ))}
              </AnimatePresence>
            </div>
          )}

          {/* Coupon Section */}
          <div className="bg-slate-800/50 rounded-xl border border-white/5 p-4">
            <div className="flex items-center gap-3 mb-4">
              <Tag className="w-5 h-5 text-green-400" />
              <h3 className="text-lg font-semibold text-white">
                {isZh ? '优惠券' : 'Coupon'}
              </h3>
            </div>

            {appliedCoupon ? (
              <div className="flex items-center justify-between bg-green-500/10 border border-green-500/20 rounded-lg p-4">
                <div className="flex items-center gap-3">
                  <Sparkles className="w-5 h-5 text-green-400" />
                  <div>
                    <p className="font-medium text-white">{appliedCoupon}</p>
                    <p className="text-sm text-green-400">
                      {isZh
                        ? `已节省 ${discount.toFixed(2)} AIZC`
                        : `Saved ${discount.toFixed(2)} AIZC`}
                    </p>
                  </div>
                </div>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={handleRemoveCoupon}
                  className="text-slate-400 hover:text-white"
                >
                  {isZh ? '移除' : 'Remove'}
                </Button>
              </div>
            ) : (
              <div className="flex gap-2">
                <Input
                  placeholder={isZh ? '输入优惠券代码' : 'Enter coupon code'}
                  value={couponCode}
                  onChange={(e) => setCouponCodeInput(e.target.value)}
                  className="bg-slate-700/50 border-white/10 text-white"
                />
                <Button
                  onClick={handleApplyCoupon}
                  disabled={!couponCode.trim() || isApplyingCoupon}
                  className="bg-gradient-to-r from-green-500 to-emerald-500 hover:opacity-90 whitespace-nowrap"
                >
                  {isApplyingCoupon
                    ? isZh ? '应用中...' : 'Applying...'
                    : isZh ? '应用' : 'Apply'}
                </Button>
              </div>
            )}

            {/* Demo coupon hints */}
            {!appliedCoupon && (
              <div className="mt-3 flex flex-wrap gap-2">
                <span className="text-sm text-slate-500">{isZh ? '试用:' : 'Try:'}</span>
                {['SAVE10', 'SAVE20'].map((code) => (
                  <button
                    key={code}
                    onClick={() => setCouponCodeInput(code)}
                    className="text-sm text-orange-400 hover:text-orange-300 underline"
                  >
                    {code}
                  </button>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* Order Summary */}
        <div className="lg:col-span-1">
          <CartSummary
            subtotal={subtotal}
            shippingCost={shippingCost}
            tax={tax}
            total={total}
            discount={discount}
            itemCount={itemCount}
            onCheckout={handleCheckout}
            isCheckoutDisabled={activeItems.length === 0}
          />
        </div>
      </div>

      {/* Clear Cart Dialog */}
      <AlertDialog open={clearDialogOpen} onOpenChange={setClearDialogOpen}>
        <AlertDialogContent className="bg-slate-800 border-white/10">
          <AlertDialogHeader>
            <AlertDialogTitle className="text-white flex items-center gap-2">
              <AlertCircle className="w-5 h-5 text-red-400" />
              {isZh ? '清空购物车' : 'Clear Cart'}
            </AlertDialogTitle>
            <AlertDialogDescription className="text-slate-400">
              {isZh
                ? '确定要清空购物车吗？此操作无法撤销。'
                : 'Are you sure you want to clear your cart? This action cannot be undone.'}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel className="bg-slate-700 text-white hover:bg-slate-600 border-0">
              {isZh ? '取消' : 'Cancel'}
            </AlertDialogCancel>
            <AlertDialogAction
              onClick={handleClearCart}
              className="bg-red-500 hover:bg-red-600"
            >
              {isZh ? '清空' : 'Clear'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}

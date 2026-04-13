/**
 * 结账页面
 * Checkout Page
 */

import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useLanguage } from '@/context/LanguageContext';
import { useCartStore } from '../../stores/cartStore';
import { PaymentMethod } from './PaymentMethod';
import { ShippingForm } from './ShippingForm';
import { CartSummary } from '../cart/CartSummary';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { Badge } from '@/components/ui/badge';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from '@/components/ui/accordion';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  ShoppingBag,
  Truck,
  CreditCard,
  ShieldCheck,
  ChevronLeft,
  Check,
  Loader2,
  AlertCircle,
  MapPin,
  Package,
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import type { ShippingAddress, PaymentMethod as PaymentMethodType } from '../../types/cart';

const steps = [
  { id: 'shipping', label: { zh: '配送地址', en: 'Shipping' }, icon: Truck },
  { id: 'payment', label: { zh: '支付方式', en: 'Payment' }, icon: CreditCard },
  { id: 'review', label: { zh: '确认订单', en: 'Review' }, icon: ShoppingBag },
];

export function Checkout() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [currentStep, setCurrentStep] = useState(0);
  const [isProcessing, setIsProcessing] = useState(false);
  const [showSuccessDialog, setShowSuccessDialog] = useState(false);
  const [orderNumber, setOrderNumber] = useState('');
  const [useSameAddress, setUseSameAddress] = useState(true);

  const {
    items,
    subtotal,
    shippingCost,
    tax,
    total,
    discount,
    itemCount,
    shippingAddress,
    paymentMethod,
    setShippingAddress,
    setPaymentMethod,
    clearCart,
  } = useCartStore();

  const activeItems = items.filter((item) => !item.savedForLater);

  const handleShippingSubmit = (address: ShippingAddress) => {
    setShippingAddress(address);
    setCurrentStep(1);
  };

  const handlePaymentSelect = (method: PaymentMethodType) => {
    setPaymentMethod(method);
    setCurrentStep(2);
  };

  const handlePlaceOrder = async () => {
    setIsProcessing(true);

    // 模拟订单处理
    await new Promise((resolve) => setTimeout(resolve, 3000));

    // 生成订单号
    const newOrderNumber = 'ORD-' + Date.now().toString(36).toUpperCase();
    setOrderNumber(newOrderNumber);

    setIsProcessing(false);
    setShowSuccessDialog(true);
    clearCart();
  };

  const handleCloseSuccess = () => {
    setShowSuccessDialog(false);
    navigation.replace('/console/ecommerce/orders');
  };

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat(isZh ? 'zh-CN' : 'en-US', {
      style: 'currency',
      currency: 'AIZC',
      minimumFractionDigits: 2,
    }).format(price);
  };

  // 如果购物车为空，重定向到购物车页面
  if (activeItems.length === 0 && !showSuccessDialog) {
    return (
      <div className="min-h-[600px] flex flex-col items-center justify-center p-8">
        <motion.div
          initial={{ opacity: 0, scale: 0.9 }}
          animate={{ opacity: 1, scale: 1 }}
          className="text-center"
        >
          <div className="w-24 h-24 mx-auto mb-6 rounded-full bg-slate-800 flex items-center justify-center">
            <ShoppingBag className="w-12 h-12 text-slate-600" />
          </div>
          <h2 className="text-2xl font-bold text-white mb-2">
            {isZh ? '购物车是空的' : 'Your Cart is Empty'}
          </h2>
          <p className="text-slate-400 mb-8">
            {isZh ? '请先添加商品到购物车' : 'Please add items to your cart first'}
          </p>
          <Button
            onClick={() => navigation.push('/console/ecommerce/products')}
            className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
          >
            <ChevronLeft className="w-4 h-4 mr-2" />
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
            {isZh ? '结账' : 'Checkout'}
          </h1>
          <p className="text-slate-400">
            {isZh ? '完成您的订单' : 'Complete your order'}
          </p>
        </div>
        <Button
          variant="outline"
          onClick={() => navigation.push('/console/ecommerce/cart')}
          className="border-white/10 text-white hover:bg-white/10"
        >
          <ChevronLeft className="w-4 h-4 mr-2" />
          {isZh ? '返回购物车' : 'Back to Cart'}
        </Button>
      </div>

      {/* Progress Steps */}
      <div className="flex items-center justify-center mb-8">
        <div className="flex items-center gap-4">
          {steps.map((step, index) => {
            const Icon = step.icon;
            const isActive = index === currentStep;
            const isCompleted = index < currentStep;

            return (
              <div key={step.id} className="flex items-center">
                <div
                  className={`flex items-center gap-2 px-4 py-2 rounded-lg transition-colors ${
                    isActive
                      ? 'bg-orange-500/20 text-orange-400'
                      : isCompleted
                      ? 'bg-green-500/20 text-green-400'
                      : 'bg-slate-800 text-slate-400'
                  }`}
                >
                  <div
                    className={`w-6 h-6 rounded-full flex items-center justify-center text-sm font-medium ${
                      isActive
                        ? 'bg-orange-500 text-white'
                        : isCompleted
                        ? 'bg-green-500 text-white'
                        : 'bg-slate-700 text-slate-400'
                    }`}
                  >
                    {isCompleted ? (
                      <Check className="w-4 h-4" />
                    ) : (
                      index + 1
                    )}
                  </div>
                  <span className="font-medium hidden sm:block">
                    {isZh ? step.label.zh : step.label.en}
                  </span>
                </div>
                {index < steps.length - 1 && (
                  <div
                    className={`w-8 h-0.5 mx-2 ${
                      isCompleted ? 'bg-green-500' : 'bg-slate-700'
                    }`}
                  />
                )}
              </div>
            );
          })}
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Main Content */}
        <div className="lg:col-span-2 space-y-6">
          <AnimatePresence mode="wait">
            {/* Step 1: Shipping */}
            {currentStep === 0 && (
              <motion.div
                key="shipping"
                initial={{ opacity: 0, x: -20 }}
                animate={{ opacity: 1, x: 0 }}
                exit={{ opacity: 0, x: 20 }}
              >
                <Card className="bg-slate-800/50 border-white/5">
                  <CardHeader>
                    <div className="flex items-center gap-2">
                      <Truck className="w-5 h-5 text-orange-400" />
                      <CardTitle className="text-white">
                        {isZh ? '配送地址' : 'Shipping Address'}
                      </CardTitle>
                    </div>
                  </CardHeader>
                  <CardContent>
                    <ShippingForm
                      initialAddress={shippingAddress}
                      onSubmit={handleShippingSubmit}
                    />
                  </CardContent>
                </Card>
              </motion.div>
            )}

            {/* Step 2: Payment */}
            {currentStep === 1 && (
              <motion.div
                key="payment"
                initial={{ opacity: 0, x: -20 }}
                animate={{ opacity: 1, x: 0 }}
                exit={{ opacity: 0, x: 20 }}
                className="space-y-6"
              >
                <Card className="bg-slate-800/50 border-white/5">
                  <CardHeader>
                    <div className="flex items-center gap-2">
                      <CreditCard className="w-5 h-5 text-orange-400" />
                      <CardTitle className="text-white">
                        {isZh ? '选择支付方式' : 'Select Payment Method'}
                      </CardTitle>
                    </div>
                  </CardHeader>
                  <CardContent>
                    <PaymentMethod
                      selectedMethod={paymentMethod}
                      onSelect={handlePaymentSelect}
                      total={total}
                    />
                  </CardContent>
                </Card>

                <Button
                  variant="outline"
                  onClick={() => setCurrentStep(0)}
                  className="border-white/10 text-white hover:bg-white/10"
                >
                  <ChevronLeft className="w-4 h-4 mr-2" />
                  {isZh ? '返回配送地址' : 'Back to Shipping'}
                </Button>
              </motion.div>
            )}

            {/* Step 3: Review */}
            {currentStep === 2 && (
              <motion.div
                key="review"
                initial={{ opacity: 0, x: -20 }}
                animate={{ opacity: 1, x: 0 }}
                exit={{ opacity: 0, x: 20 }}
                className="space-y-6"
              >
                {/* Order Review */}
                <Card className="bg-slate-800/50 border-white/5">
                  <CardHeader>
                    <div className="flex items-center gap-2">
                      <Package className="w-5 h-5 text-orange-400" />
                      <CardTitle className="text-white">
                        {isZh ? '订单商品' : 'Order Items'}
                      </CardTitle>
                    </div>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-4">
                      {activeItems.map((item) => (
                        <div
                          key={`${item.productId}-${item.sku}`}
                          className="flex gap-4 p-4 bg-slate-700/30 rounded-lg"
                        >
                          <img
                            src={item.image}
                            alt={item.name}
                            className="w-20 h-20 object-cover rounded-lg bg-slate-700"
                          />
                          <div className="flex-1">
                            <h4 className="font-medium text-white">{item.name}</h4>
                            <p className="text-sm text-slate-400 mt-1">
                              SKU: {item.sku}
                            </p>
                            {Object.entries(item.specs).length > 0 && (
                              <div className="flex flex-wrap gap-1 mt-2">
                                {Object.entries(item.specs).map(([key, value]) => (
                                  <Badge
                                    key={key}
                                    variant="secondary"
                                    className="bg-slate-700 text-slate-300 text-xs"
                                  >
                                    {key}: {value}
                                  </Badge>
                                ))}
                              </div>
                            )}
                            <div className="flex items-center justify-between mt-3">
                              <span className="text-slate-400">
                                {isZh ? '数量' : 'Qty'}: {item.quantity}
                              </span>
                              <span className="font-medium text-white">
                                {formatPrice(item.price * item.quantity)}
                              </span>
                            </div>
                          </div>
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </Card>

                {/* Shipping Review */}
                <Card className="bg-slate-800/50 border-white/5">
                  <CardHeader className="flex flex-row items-center justify-between">
                    <div className="flex items-center gap-2">
                      <MapPin className="w-5 h-5 text-orange-400" />
                      <CardTitle className="text-white">
                        {isZh ? '配送地址' : 'Shipping Address'}
                      </CardTitle>
                    </div>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => setCurrentStep(0)}
                      className="text-orange-400 hover:text-orange-300"
                    >
                      {isZh ? '修改' : 'Edit'}
                    </Button>
                  </CardHeader>
                  <CardContent>
                    {shippingAddress && (
                      <div className="p-4 bg-slate-700/30 rounded-lg">
                        <p className="font-medium text-white">
                          {shippingAddress.name}
                        </p>
                        <p className="text-slate-400 mt-1">
                          {shippingAddress.phone}
                        </p>
                        <p className="text-slate-400 mt-2">
                          {shippingAddress.address},{' '}
                          {shippingAddress.district}, {shippingAddress.city},{' '}
                          {shippingAddress.province}, {shippingAddress.country}{' '}
                          {shippingAddress.zipCode}
                        </p>
                      </div>
                    )}
                  </CardContent>
                </Card>

                {/* Payment Review */}
                <Card className="bg-slate-800/50 border-white/5">
                  <CardHeader className="flex flex-row items-center justify-between">
                    <div className="flex items-center gap-2">
                      <CreditCard className="w-5 h-5 text-orange-400" />
                      <CardTitle className="text-white">
                        {isZh ? '支付方式' : 'Payment Method'}
                      </CardTitle>
                    </div>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => setCurrentStep(1)}
                      className="text-orange-400 hover:text-orange-300"
                    >
                      {isZh ? '修改' : 'Edit'}
                    </Button>
                  </CardHeader>
                  <CardContent>
                    {paymentMethod && (
                      <div className="p-4 bg-slate-700/30 rounded-lg flex items-center gap-4">
                        <img
                          src={paymentMethod.icon}
                          alt={paymentMethod.name}
                          className="w-12 h-12 object-contain"
                        />
                        <div>
                          <p className="font-medium text-white">
                            {paymentMethod.name}
                          </p>
                          {paymentMethod.last4 && (
                            <p className="text-slate-400">
                              **** {paymentMethod.last4}
                            </p>
                          )}
                        </div>
                      </div>
                    )}
                  </CardContent>
                </Card>

                {/* Terms Checkbox */}
                <div className="flex items-start gap-3 p-4 bg-slate-800/50 rounded-lg border border-white/5">
                  <Checkbox
                    id="terms"
                    className="mt-1 border-white/20"
                  />
                  <label htmlFor="terms" className="text-sm text-slate-400">
                    {isZh
                      ? '我同意服务条款和隐私政策。我确认以上信息准确无误。'
                      : 'I agree to the Terms of Service and Privacy Policy. I confirm that the information above is accurate.'}
                  </label>
                </div>

                {/* Action Buttons */}
                <div className="flex gap-4">
                  <Button
                    variant="outline"
                    onClick={() => setCurrentStep(1)}
                    className="border-white/10 text-white hover:bg-white/10"
                  >
                    <ChevronLeft className="w-4 h-4 mr-2" />
                    {isZh ? '返回' : 'Back'}
                  </Button>
                  <Button
                    onClick={handlePlaceOrder}
                    disabled={isProcessing}
                    className="flex-1 h-12 bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90 text-white font-semibold"
                  >
                    {isProcessing ? (
                      <>
                        <Loader2 className="w-5 h-5 mr-2 animate-spin" />
                        {isZh ? '处理中...' : 'Processing...'}
                      </>
                    ) : (
                      <>
                        <ShieldCheck className="w-5 h-5 mr-2" />
                        {isZh ? '确认下单' : 'Place Order'}
                      </>
                    )}
                  </Button>
                </div>
              </motion.div>
            )}
          </AnimatePresence>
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
            onCheckout={() => {}}
            isCheckoutDisabled={true}
            showFullDetails={false}
          />
        </div>
      </div>

      {/* Success Dialog */}
      <Dialog open={showSuccessDialog} onOpenChange={setShowSuccessDialog}>
        <DialogContent className="bg-slate-800 border-white/10 max-w-md">
          <DialogHeader className="text-center">
            <div className="w-16 h-16 mx-auto mb-4 rounded-full bg-green-500/20 flex items-center justify-center">
              <Check className="w-8 h-8 text-green-400" />
            </div>
            <DialogTitle className="text-2xl text-white">
              {isZh ? '订单已确认！' : 'Order Confirmed!'}
            </DialogTitle>
            <DialogDescription className="text-slate-400">
              {isZh
                ? `感谢您！您的订单 ${orderNumber} 已成功下单。`
                : `Thank you! Your order ${orderNumber} has been placed successfully.`}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 mt-4">
            <div className="p-4 bg-slate-700/30 rounded-lg">
              <p className="text-sm text-slate-400 mb-1">
                {isZh ? '订单总额' : 'Order Total'}
              </p>
              <p className="text-2xl font-bold text-white">
                {formatPrice(total)}
              </p>
            </div>
            <div className="flex gap-3">
              <Button
                variant="outline"
                onClick={() => navigation.push('/console/ecommerce/products')}
                className="flex-1 border-white/10 text-white hover:bg-white/10"
              >
                {isZh ? '继续购物' : 'Continue Shopping'}
              </Button>
              <Button
                onClick={handleCloseSuccess}
                className="flex-1 bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
              >
                {isZh ? '查看订单' : 'View Order'}
              </Button>
            </div>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

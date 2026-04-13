import React, { useState, useEffect } from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { createOrder, confirmOrder } from '../adapters/marketApi';
import MultiCurrencyPayDialog, { type PaymentToken } from '@/components/MultiCurrencyPayDialog';

type Props = {
  open: boolean;
  onClose: () => void;
  projectId: string;
  productId: string;
  planId: string;
  onPaid?: () => void;
};

interface OrderData {
  orderId: string;
  costUSD: number;
  description: string;
}

const WalletPayDialog: React.FC<Props> = ({ open, onClose, projectId, productId, planId, onPaid }) => {
  const { isZh } = useLanguage();
  const [orderData, setOrderData] = useState<OrderData | null>(null);
  const [isCreatingOrder, setIsCreatingOrder] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Create order when dialog opens
  useEffect(() => {
    if (open && !orderData) {
      handleCreateOrder();
    }
  }, [open]);

  const handleCreateOrder = async () => {
    setIsCreatingOrder(true);
    setError(null);
    try {
      const order = await createOrder(projectId, productId, planId);
      setOrderData({
        orderId: order.orderId,
        costUSD: (order as any).costUSD || 10.0, // Default or from order response
        description: `${isZh ? '购买 API 套餐' : 'Purchase API Plan'} - ${planId}`,
      });
    } catch (e: any) {
      setError(e?.message || (isZh ? '创建订单失败' : 'Failed to create order'));
    } finally {
      setIsCreatingOrder(false);
    }
  };

  const handlePaymentSuccess = async (txHash: string, paymentToken: PaymentToken, amount: number) => {
    try {
      // Confirm order with backend
      await confirmOrder(orderData!.orderId, txHash);

      // Notify parent component
      onPaid?.();

      // Close dialog after a short delay
      setTimeout(() => {
        onClose();
        setOrderData(null);
      }, 2000);
    } catch (e: any) {
      console.error('Failed to confirm order:', e);
    }
  };

  const handlePaymentError = (error: Error) => {
    console.error('Payment error:', error);
    setError(error.message);
  };

  const handleClose = () => {
    onClose();
    setOrderData(null);
    setError(null);
  };

  // Show loading while creating order
  if (open && isCreatingOrder) {
    return (
      <div className="fixed inset-0 bg-black/30 z-50 flex items-center justify-center p-4">
        <div className="bg-white rounded-lg w-full max-w-md p-8 text-center">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto mb-4"></div>
          <div className="text-lg font-medium">{isZh ? '创建订单中...' : 'Creating order...'}</div>
        </div>
      </div>
    );
  }

  // Show error if order creation failed
  if (open && error && !orderData) {
    return (
      <div className="fixed inset-0 bg-black/30 z-50 flex items-center justify-center p-4">
        <div className="bg-white rounded-lg w-full max-w-md p-6 space-y-4">
          <div className="text-lg font-medium text-red-600">{isZh ? '错误' : 'Error'}</div>
          <div className="text-sm text-gray-600">{error}</div>
          <div className="flex gap-2">
            <button
              className="flex-1 h-9 px-3 rounded-md border"
              onClick={handleClose}
            >
              {isZh ? '关闭' : 'Close'}
            </button>
            <button
              className="flex-1 h-9 px-3 rounded-md bg-blue-600 text-white"
              onClick={handleCreateOrder}
            >
              {isZh ? '重试' : 'Retry'}
            </button>
          </div>
        </div>
      </div>
    );
  }

  // Use the new multi-currency payment dialog
  if (orderData) {
    return (
      <MultiCurrencyPayDialog
        open={open}
        onClose={handleClose}
        costUSD={orderData.costUSD}
        orderId={orderData.orderId}
        orderDescription={orderData.description}
        onPaymentSuccess={handlePaymentSuccess}
        onPaymentError={handlePaymentError}
      />
    );
  }

  return null;
};

export default WalletPayDialog;



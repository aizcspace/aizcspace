import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useEcommerceStore } from '../stores';
import { ProductList } from './products/ProductList';
import { OrderList } from './orders/OrderList';
import { AnalyticsDashboard } from './analytics/AnalyticsDashboard';
import { MarketingDashboard } from './marketing/MarketingDashboard';
import { PaymentDashboard } from './payment/PaymentDashboard';
import { StoreManagement } from './store/StoreManagement';
import { FederatedAdWorkbench } from './federated/FederatedAdWorkbench';
import type { Product, Order, EcommerceView } from '../types';
import {
  LayoutDashboard,
  Package,
  ShoppingCart,
  Store,
  Megaphone,
  BarChart3,
  CreditCard,
  Settings,
  ChevronLeft,
  Brain,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';

interface EcommerceWorkbenchProps {
  onBack?: () => void;
}

const menuItems: { id: EcommerceView; label: string; icon: React.ElementType }[] = [
  { id: 'dashboard', label: '工作台首页', icon: LayoutDashboard },
  { id: 'products', label: '商品管理', icon: Package },
  { id: 'orders', label: '订单管理', icon: ShoppingCart },
  { id: 'store', label: '店铺管理', icon: Store },
  { id: 'marketing', label: '营销工具', icon: Megaphone },
  { id: 'analytics', label: '数据分析', icon: BarChart3 },
  { id: 'payment', label: '支付管理', icon: CreditCard },
  { id: 'federated', label: '联邦学习广告', icon: Brain },
  { id: 'settings', label: '设置', icon: Settings },
];

export function EcommerceWorkbench({ onBack }: EcommerceWorkbenchProps) {
  const { isZh } = useLanguage();
  const { currentView, setCurrentView } = useEcommerceStore();
  const [selectedProduct, setSelectedProduct] = useState<Product | null>(null);
  const [selectedOrder, setSelectedOrder] = useState<Order | null>(null);

  const handleViewChange = (view: EcommerceView) => {
    setCurrentView(view);
    setSelectedProduct(null);
    setSelectedOrder(null);
  };

  const renderContent = () => {
    switch (currentView) {
      case 'dashboard':
        return (
          <div className="space-y-6">
            <div className="grid grid-cols-4 gap-4">
              <div className="bg-slate-800/50 rounded-lg p-6 border border-white/5">
                <div className="flex items-center justify-between">
                  <span className="text-gray-400">{isZh ? '今日销售额' : 'Today Sales'}</span>
                  <LayoutDashboard className="w-5 h-5 text-orange-400" />
                </div>
                <p className="text-3xl font-bold text-white mt-2">¥12,580</p>
                <p className="text-green-400 text-sm mt-1">+15.3% {isZh ? '较昨日' : 'vs yesterday'}</p>
              </div>
              <div className="bg-slate-800/50 rounded-lg p-6 border border-white/5">
                <div className="flex items-center justify-between">
                  <span className="text-gray-400">{isZh ? '今日订单' : 'Today Orders'}</span>
                  <ShoppingCart className="w-5 h-5 text-blue-400" />
                </div>
                <p className="text-3xl font-bold text-white mt-2">86</p>
                <p className="text-green-400 text-sm mt-1">+8.7% {isZh ? '较昨日' : 'vs yesterday'}</p>
              </div>
              <div className="bg-slate-800/50 rounded-lg p-6 border border-white/5">
                <div className="flex items-center justify-between">
                  <span className="text-gray-400">{isZh ? '新增客户' : 'New Customers'}</span>
                  <Store className="w-5 h-5 text-green-400" />
                </div>
                <p className="text-3xl font-bold text-white mt-2">24</p>
                <p className="text-green-400 text-sm mt-1">+12.1% {isZh ? '较昨日' : 'vs yesterday'}</p>
              </div>
              <div className="bg-slate-800/50 rounded-lg p-6 border border-white/5">
                <div className="flex items-center justify-between">
                  <span className="text-gray-400">{isZh ? '转化率' : 'Conversion'}</span>
                  <BarChart3 className="w-5 h-5 text-purple-400" />
                </div>
                <p className="text-3xl font-bold text-white mt-2">12.5%</p>
                <p className="text-red-400 text-sm mt-1">-2.1% {isZh ? '较昨日' : 'vs yesterday'}</p>
              </div>
            </div>

            <div className="bg-slate-800/50 rounded-lg p-6 border border-white/5">
              <h3 className="text-lg font-bold text-white mb-4">{isZh ? '快速操作' : 'Quick Actions'}</h3>
              <div className="grid grid-cols-4 gap-4">
                <Button
                  variant="outline"
                  className="h-auto py-6 flex flex-col items-center gap-2 border-white/10 hover:bg-white/5"
                  onClick={() => handleViewChange('products')}
                >
                  <Package className="w-8 h-8 text-orange-400" />
                  <span className="text-white">{isZh ? '添加商品' : 'Add Product'}</span>
                </Button>
                <Button
                  variant="outline"
                  className="h-auto py-6 flex flex-col items-center gap-2 border-white/10 hover:bg-white/5"
                  onClick={() => handleViewChange('orders')}
                >
                  <ShoppingCart className="w-8 h-8 text-blue-400" />
                  <span className="text-white">{isZh ? '处理订单' : 'Process Orders'}</span>
                </Button>
                <Button
                  variant="outline"
                  className="h-auto py-6 flex flex-col items-center gap-2 border-white/10 hover:bg-white/5"
                  onClick={() => handleViewChange('marketing')}
                >
                  <Megaphone className="w-8 h-8 text-green-400" />
                  <span className="text-white">{isZh ? '创建活动' : 'Create Campaign'}</span>
                </Button>
                <Button
                  variant="outline"
                  className="h-auto py-6 flex flex-col items-center gap-2 border-white/10 hover:bg-white/5"
                  onClick={() => handleViewChange('analytics')}
                >
                  <BarChart3 className="w-8 h-8 text-purple-400" />
                  <span className="text-white">{isZh ? '查看报表' : 'View Reports'}</span>
                </Button>
              </div>
            </div>
          </div>
        );

      case 'products':
        return (
          <ProductList
            onEdit={(product) => setSelectedProduct(product)}
            onCreate={() => {/* TODO: Open product creation modal */}}
          />
        );

      case 'orders':
        return (
          <OrderList
            onViewDetail={(order) => setSelectedOrder(order)}
          />
        );

      case 'analytics':
        return <AnalyticsDashboard />;

      case 'marketing':
        return (
          <MarketingDashboard
            onCreateCoupon={() => {/* TODO: Open coupon creation modal */}}
            onCreatePromotion={() => {/* TODO: Open promotion creation modal */}}
            onEditCoupon={(coupon) => {/* TODO: Open coupon edit modal */}}
            onEditPromotion={(promotion) => {/* TODO: Open promotion edit modal */}}
          />
        );

      case 'payment':
        return <PaymentDashboard />;

      case 'federated':
        return <FederatedAdWorkbench userId="current-user" />;

      case 'store':
        return <StoreManagement />;

      case 'settings':
        return (
          <div className="flex items-center justify-center h-96">
            <div className="text-center">
              <Settings className="w-16 h-16 text-gray-500 mx-auto mb-4" />
              <p className="text-gray-400">{isZh ? '设置功能开发中' : 'Settings coming soon'}</p>
            </div>
          </div>
        );

      default:
        return null;
    }
  };

  return (
    <div className="flex h-full bg-slate-950">
      {/* Sidebar */}
      <div className="w-64 bg-slate-900/50 border-r border-white/10 flex flex-col">
        {/* Header */}
        <div className="p-4 border-b border-white/10">
          {onBack && (
            <Button
              variant="ghost"
              size="sm"
              onClick={onBack}
              className="text-gray-400 hover:text-white mb-2"
            >
              <ChevronLeft className="w-4 h-4 mr-1" />
              {isZh ? '返回' : 'Back'}
            </Button>
          )}
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-orange-500 to-amber-500 flex items-center justify-center">
              <Store className="w-5 h-5 text-white" />
            </div>
            <div>
              <h2 className="font-bold text-white">{isZh ? '电商工作台' : 'E-commerce'}</h2>
              <p className="text-xs text-gray-400">{isZh ? '店铺管理中心' : 'Store Management'}</p>
            </div>
          </div>
        </div>

        {/* Navigation */}
        <ScrollArea className="flex-1">
          <nav className="p-2 space-y-1">
            {menuItems.map((item) => {
              const Icon = item.icon;
              const isActive = currentView === item.id;

              return (
                <Button
                  key={item.id}
                  variant="ghost"
                  onClick={() => handleViewChange(item.id)}
                  className={`w-full justify-start gap-3 h-11 ${
                    isActive
                      ? 'bg-orange-500/20 text-orange-400 hover:bg-orange-500/30'
                      : 'text-gray-400 hover:text-white hover:bg-white/5'
                  }`}
                >
                  <Icon className="w-5 h-5" />
                  <span>{isZh ? item.label : item.id.charAt(0).toUpperCase() + item.id.slice(1)}</span>
                </Button>
              );
            })}
          </nav>
        </ScrollArea>
      </div>

      {/* Main Content */}
      <div className="flex-1 overflow-hidden">
        <ScrollArea className="h-full p-6">
          {renderContent()}
        </ScrollArea>
      </div>
    </div>
  );
}

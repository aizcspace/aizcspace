/**
 * 电商工作台页面示例
 * Ecommerce Workbench Page Example
 *
 * 这个文件展示了如何使用新创建的电商组件
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import {
  ShoppingCart,
  Package,
  CreditCard,
  Tag,
  Zap,
  Store,
  TrendingUp,
} from 'lucide-react';

// 导入新创建的组件
import { ShoppingCart as ShoppingCartComponent, CartSummary } from './components/cart';
import { Checkout, PaymentMethod } from './components/payment';
import { CouponList, FlashSale } from './components/marketing';
import { MerchantDashboard, Settlement } from './components/store';
import { ProductCard, ProductSearch } from './components/products';
import type { Product } from './types';

// 示例商品数据
const sampleProducts: Product[] = [
  {
    id: '1',
    name: 'AI 智能助手 Pro',
    description: '先进的AI助手，支持多语言对话和任务自动化',
    price: 299,
    originalPrice: 599,
    stock: 100,
    category: { id: 'cat1', name: 'AI工具', level: 1, sortOrder: 1 },
    images: ['/products/ai-assistant.jpg'],
    status: 'active',
    specs: [],
    tags: ['AI', '助手', '自动化'],
    sales: 500,
    rating: 4.8,
    reviewCount: 120,
    createdAt: '2026-01-01',
    updatedAt: '2026-03-28',
    sku: 'AI-PRO-001',
  },
  {
    id: '2',
    name: '代码生成器 Enterprise',
    description: '企业级AI代码生成工具，支持多种编程语言',
    price: 499,
    originalPrice: 999,
    stock: 50,
    category: { id: 'cat2', name: '开发工具', level: 1, sortOrder: 2 },
    images: ['/products/code-gen.jpg'],
    status: 'active',
    specs: [],
    tags: ['代码生成', '开发工具', '企业级'],
    sales: 300,
    rating: 4.9,
    reviewCount: 85,
    createdAt: '2026-01-01',
    updatedAt: '2026-03-28',
    sku: 'CODE-ENT-001',
  },
  {
    id: '3',
    name: '数据分析套件 Premium',
    description: '全面的数据分析解决方案，包含可视化和报表功能',
    price: 399,
    stock: 80,
    category: { id: 'cat3', name: '数据分析', level: 1, sortOrder: 3 },
    images: ['/products/data-analytics.jpg'],
    status: 'active',
    specs: [],
    tags: ['数据分析', '可视化', '报表'],
    sales: 200,
    rating: 4.7,
    reviewCount: 65,
    createdAt: '2026-01-01',
    updatedAt: '2026-03-28',
    sku: 'DATA-PRE-001',
  },
];

export function EcommercePageExample() {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = useState('products');
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');

  return (
    <div className="p-6 max-w-7xl mx-auto space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-white mb-2">
            {isZh ? '电商工作台' : 'Ecommerce Workbench'}
          </h1>
          <p className="text-slate-400">
            {isZh ? '管理您的电商业务' : 'Manage your ecommerce business'}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Badge variant="secondary" className="bg-green-500/20 text-green-400">
            <Store className="w-3 h-3 mr-1" />
            {isZh ? '营业中' : 'Open'}
          </Badge>
        </div>
      </div>

      {/* Main Tabs */}
      <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
        <TabsList className="bg-slate-800 w-full justify-start">
          <TabsTrigger value="products" className="data-[state=active]:bg-orange-500">
            <Package className="w-4 h-4 mr-2" />
            {isZh ? '商品' : 'Products'}
          </TabsTrigger>
          <TabsTrigger value="cart" className="data-[state=active]:bg-orange-500">
            <ShoppingCart className="w-4 h-4 mr-2" />
            {isZh ? '购物车' : 'Cart'}
          </TabsTrigger>
          <TabsTrigger value="checkout" className="data-[state=active]:bg-orange-500">
            <CreditCard className="w-4 h-4 mr-2" />
            {isZh ? '结账' : 'Checkout'}
          </TabsTrigger>
          <TabsTrigger value="coupons" className="data-[state=active]:bg-orange-500">
            <Tag className="w-4 h-4 mr-2" />
            {isZh ? '优惠券' : 'Coupons'}
          </TabsTrigger>
          <TabsTrigger value="flashsale" className="data-[state=active]:bg-orange-500">
            <Zap className="w-4 h-4 mr-2" />
            {isZh ? '秒杀' : 'Flash Sale'}
          </TabsTrigger>
          <TabsTrigger value="dashboard" className="data-[state=active]:bg-orange-500">
            <TrendingUp className="w-4 h-4 mr-2" />
            {isZh ? '仪表板' : 'Dashboard'}
          </TabsTrigger>
          <TabsTrigger value="settlement" className="data-[state=active]:bg-orange-500">
            <Store className="w-4 h-4 mr-2" />
            {isZh ? '结算' : 'Settlement'}
          </TabsTrigger>
        </TabsList>

        {/* Products Tab */}
        <TabsContent value="products" className="mt-6 space-y-6">
          <ProductSearch
            viewMode={viewMode}
            onViewModeChange={setViewMode}
            onSearch={(query) => console.log('Search:', query)}
            onFilterChange={(filters) => console.log('Filters:', filters)}
          />
          <div className={`grid gap-4 ${viewMode === 'grid' ? 'grid-cols-1 md:grid-cols-2 lg:grid-cols-3' : 'grid-cols-1'}`}>
            {sampleProducts.map((product) => (
              <ProductCard
                key={product.id}
                product={product}
                viewMode={viewMode}
                onClick={() => console.log('Product clicked:', product.id)}
              />
            ))}
          </div>
        </TabsContent>

        {/* Cart Tab */}
        <TabsContent value="cart" className="mt-6">
          <Card className="bg-slate-800/50 border-white/5">
            <CardHeader>
              <CardTitle className="text-white flex items-center gap-2">
                <ShoppingCart className="w-5 h-5 text-orange-400" />
                {isZh ? '购物车演示' : 'Shopping Cart Demo'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-slate-400 mb-4">
                {isZh
                  ? '购物车组件已创建完成。在实际使用场景中，购物车页面应该独立路由。'
                  : 'Shopping cart component has been created. In real usage, the cart page should be a separate route.'}
              </p>
              <div className="p-4 bg-slate-700/30 rounded-lg">
                <code className="text-sm text-orange-400">
                  /console/ecommerce/cart
                </code>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* Checkout Tab */}
        <TabsContent value="checkout" className="mt-6">
          <Card className="bg-slate-800/50 border-white/5">
            <CardHeader>
              <CardTitle className="text-white flex items-center gap-2">
                <CreditCard className="w-5 h-5 text-orange-400" />
                {isZh ? '结账流程演示' : 'Checkout Flow Demo'}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-slate-400 mb-4">
                {isZh
                  ? '结账组件已创建完成，包含配送地址、支付方式选择和订单确认三个步骤。'
                  : 'Checkout component has been created with three steps: shipping address, payment method selection, and order confirmation.'}
              </p>
              <div className="space-y-2">
                <div className="flex items-center gap-2 text-sm text-slate-400">
                  <span className="w-6 h-6 rounded-full bg-orange-500/20 text-orange-400 flex items-center justify-center text-xs">1</span>
                  {isZh ? '配送地址' : 'Shipping Address'}
                </div>
                <div className="flex items-center gap-2 text-sm text-slate-400">
                  <span className="w-6 h-6 rounded-full bg-orange-500/20 text-orange-400 flex items-center justify-center text-xs">2</span>
                  {isZh ? '支付方式' : 'Payment Method'}
                </div>
                <div className="flex items-center gap-2 text-sm text-slate-400">
                  <span className="w-6 h-6 rounded-full bg-orange-500/20 text-orange-400 flex items-center justify-center text-xs">3</span>
                  {isZh ? '确认订单' : 'Confirm Order'}
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* Coupons Tab */}
        <TabsContent value="coupons" className="mt-6">
          <CouponList />
        </TabsContent>

        {/* Flash Sale Tab */}
        <TabsContent value="flashsale" className="mt-6">
          <FlashSale />
        </TabsContent>

        {/* Dashboard Tab */}
        <TabsContent value="dashboard" className="mt-6">
          <MerchantDashboard />
        </TabsContent>

        {/* Settlement Tab */}
        <TabsContent value="settlement" className="mt-6">
          <Settlement />
        </TabsContent>
      </Tabs>

      {/* Component Summary */}
      <Card className="bg-slate-800/50 border-white/5 mt-8">
        <CardHeader>
          <CardTitle className="text-white">
            {isZh ? '已创建的组件' : 'Created Components'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {[
              { category: isZh ? '购物车' : 'Cart', items: ['ShoppingCart', 'CartItem', 'CartSummary'] },
              { category: isZh ? '支付' : 'Payment', items: ['Checkout', 'PaymentMethod', 'TokenPayment', 'PaymentConfirmation', 'ShippingForm'] },
              { category: isZh ? '营销' : 'Marketing', items: ['CouponList', 'FlashSale'] },
              { category: isZh ? '商家' : 'Merchant', items: ['MerchantDashboard', 'Settlement'] },
              { category: isZh ? '商品' : 'Products', items: ['ProductCard', 'ProductSearch'] },
              { category: isZh ? '状态' : 'State', items: ['cartStore', 'cart types'] },
            ].map((group) => (
              <div key={group.category} className="p-4 bg-slate-700/30 rounded-lg">
                <h4 className="font-medium text-white mb-2">{group.category}</h4>
                <ul className="space-y-1">
                  {group.items.map((item) => (
                    <li key={item} className="text-sm text-slate-400 flex items-center gap-2">
                      <span className="w-1.5 h-1.5 rounded-full bg-green-400" />
                      {item}
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

/**
 * 秒杀活动
 * Flash Sale Component
 */

import { useState, useEffect } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Zap,
  Clock,
  Flame,
  ShoppingCart,
  TrendingUp,
  AlertCircle,
  ChevronRight,
  Users,
  Timer,
} from 'lucide-react';
import { motion } from 'framer-motion';
import type { Product } from '../../types';

interface FlashSaleItem {
  id: string;
  product: Product;
  originalPrice: number;
  salePrice: number;
  discount: number;
  stock: number;
  sold: number;
  startTime: string;
  endTime: string;
  status: 'upcoming' | 'active' | 'ended';
}

const mockFlashSales: FlashSaleItem[] = [
  {
    id: '1',
    product: {
      id: 'prod1',
      name: 'AI 智能助手 Pro',
      description: '先进的AI助手，支持多语言对话',
      price: 299,
      stock: 100,
      category: { id: 'cat1', name: 'AI工具', level: 1, sortOrder: 1 },
      images: ['/products/ai-assistant.jpg'],
      status: 'active',
      specs: [],
      tags: ['AI', '智能助手'],
      sales: 500,
      rating: 4.8,
      reviewCount: 120,
      createdAt: '2026-01-01',
      updatedAt: '2026-03-28',
      sku: 'AI-PRO-001',
    },
    originalPrice: 599,
    salePrice: 299,
    discount: 50,
    stock: 100,
    sold: 78,
    startTime: '2026-03-29T10:00:00',
    endTime: '2026-03-29T12:00:00',
    status: 'active',
  },
  {
    id: '2',
    product: {
      id: 'prod2',
      name: '代码生成器 Enterprise',
      description: '企业级代码生成工具',
      price: 499,
      stock: 50,
      category: { id: 'cat2', name: '开发工具', level: 1, sortOrder: 2 },
      images: ['/products/code-gen.jpg'],
      status: 'active',
      specs: [],
      tags: ['代码生成', '开发工具'],
      sales: 300,
      rating: 4.9,
      reviewCount: 85,
      createdAt: '2026-01-01',
      updatedAt: '2026-03-28',
      sku: 'CODE-ENT-001',
    },
    originalPrice: 999,
    salePrice: 499,
    discount: 50,
    stock: 50,
    sold: 32,
    startTime: '2026-03-29T10:00:00',
    endTime: '2026-03-29T12:00:00',
    status: 'active',
  },
  {
    id: '3',
    product: {
      id: 'prod3',
      name: '数据分析套件 Premium',
      description: '全面的数据分析解决方案',
      price: 399,
      stock: 80,
      category: { id: 'cat3', name: '数据分析', level: 1, sortOrder: 3 },
      images: ['/products/data-analytics.jpg'],
      status: 'active',
      specs: [],
      tags: ['数据分析', '可视化'],
      sales: 200,
      rating: 4.7,
      reviewCount: 65,
      createdAt: '2026-01-01',
      updatedAt: '2026-03-28',
      sku: 'DATA-PRE-001',
    },
    originalPrice: 799,
    salePrice: 399,
    discount: 50,
    stock: 80,
    sold: 45,
    startTime: '2026-03-29T14:00:00',
    endTime: '2026-03-29T16:00:00',
    status: 'upcoming',
  },
];

export function FlashSale() {
  const { isZh } = useLanguage();
  const [timeLeft, setTimeLeft] = useState<number>(0);
  const [selectedItem, setSelectedItem] = useState<FlashSaleItem | null>(null);
  const [showDialog, setShowDialog] = useState(false);

  const activeSales = mockFlashSales.filter((s) => s.status === 'active');
  const upcomingSales = mockFlashSales.filter((s) => s.status === 'upcoming');

  useEffect(() => {
    const calculateTimeLeft = () => {
      const now = new Date().getTime();
      const endTime = new Date(activeSales[0]?.endTime || '').getTime();
      const diff = endTime - now;
      return Math.max(0, Math.floor(diff / 1000));
    };

    setTimeLeft(calculateTimeLeft());

    const timer = setInterval(() => {
      setTimeLeft(calculateTimeLeft());
    }, 1000);

    return () => clearInterval(timer);
  }, [activeSales]);

  const formatTime = (seconds: number) => {
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    const secs = seconds % 60;
    return {
      hours: hours.toString().padStart(2, '0'),
      minutes: minutes.toString().padStart(2, '0'),
      seconds: secs.toString().padStart(2, '0'),
    };
  };

  const time = formatTime(timeLeft);

  const FlashSaleCard = ({ item }: { item: FlashSaleItem }) => {
    const progress = (item.sold / item.stock) * 100;
    const isLowStock = progress > 80;
    const isSoldOut = item.sold >= item.stock;

    return (
      <motion.div
        layout
        initial={{ opacity: 0, scale: 0.9 }}
        animate={{ opacity: 1, scale: 1 }}
        whileHover={{ y: -4 }}
      >
        <Card className="bg-slate-800/50 border-white/5 overflow-hidden group">
          <CardContent className="p-0">
            {/* Image */}
            <div className="relative aspect-video bg-slate-700 overflow-hidden">
              <img
                src={item.product.images[0]}
                alt={item.product.name}
                className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
              />
              {/* Discount Badge */}
              <div className="absolute top-3 left-3 bg-red-500 text-white px-3 py-1 rounded-full font-bold text-sm">
                -{item.discount}%
              </div>
              {/* Status Badge */}
              {isSoldOut ? (
                <div className="absolute inset-0 bg-black/60 flex items-center justify-center">
                  <Badge variant="secondary" className="bg-slate-700 text-slate-300 text-lg px-4 py-2">
                    {isZh ? '已售罄' : 'Sold Out'}
                  </Badge>
                </div>
              ) : isLowStock ? (
                <div className="absolute top-3 right-3">
                  <Badge className="bg-red-500/20 text-red-400 border-red-500/30">
                    {isZh ? '仅剩' : 'Only'} {item.stock - item.sold} {isZh ? '件' : 'left'}
                  </Badge>
                </div>
              ) : null}
            </div>

            {/* Content */}
            <div className="p-4">
              <h3 className="font-semibold text-white mb-1 line-clamp-1">
                {item.product.name}
              </h3>
              <p className="text-sm text-slate-400 line-clamp-1 mb-3">
                {item.product.description}
              </p>

              {/* Price */}
              <div className="flex items-baseline gap-2 mb-3">
                <span className="text-2xl font-bold text-red-400">
                  {item.salePrice} AIZC
                </span>
                <span className="text-sm text-slate-500 line-through">
                  {item.originalPrice} AIZC
                </span>
              </div>

              {/* Progress */}
              <div className="space-y-2">
                <div className="flex justify-between text-xs text-slate-400">
                  <span className="flex items-center gap-1">
                    <Flame className="w-3 h-3 text-orange-400" />
                    {isZh ? '已抢' : 'Sold'} {item.sold}/{item.stock}
                  </span>
                  <span className={isLowStock ? 'text-red-400' : ''}>
                    {progress.toFixed(0)}%
                  </span>
                </div>
                <div className="h-2 bg-slate-700 rounded-full overflow-hidden">
                  <motion.div
                    className={`h-full rounded-full ${
                      isLowStock ? 'bg-red-500' : 'bg-gradient-to-r from-orange-500 to-red-500'
                    }`}
                    initial={{ width: 0 }}
                    animate={{ width: `${progress}%` }}
                    transition={{ duration: 1, ease: 'easeOut' }}
                  />
                </div>
              </div>

              {/* Action Button */}
              <Button
                className="w-full mt-4 bg-gradient-to-r from-red-500 to-orange-500 hover:opacity-90"
                disabled={isSoldOut}
                onClick={() => {
                  setSelectedItem(item);
                  setShowDialog(true);
                }}
              >
                {isSoldOut ? (
                  isZh ? '已售罄' : 'Sold Out'
                ) : (
                  <>
                    <ShoppingCart className="w-4 h-4 mr-2" />
                    {isZh ? '立即抢购' : 'Buy Now'}
                  </>
                )}
              </Button>
            </div>
          </CardContent>
        </Card>
      </motion.div>
    );
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-white mb-2 flex items-center gap-3">
            <Zap className="w-8 h-8 text-yellow-400" />
            {isZh ? '限时秒杀' : 'Flash Sale'}
          </h1>
          <p className="text-slate-400">
            {isZh ? '超值商品，限时抢购' : 'Amazing deals for a limited time'}
          </p>
        </div>
        <Button variant="outline" className="border-white/10 text-white hover:bg-white/10">
          {isZh ? '查看历史' : 'View History'}
          <ChevronRight className="w-4 h-4 ml-2" />
        </Button>
      </div>

      {/* Countdown Timer */}
      {activeSales.length > 0 && (
        <Card className="bg-gradient-to-r from-red-600 to-orange-600 border-0">
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-full bg-white/20 flex items-center justify-center">
                  <Timer className="w-6 h-6 text-white" />
                </div>
                <div>
                  <h2 className="text-xl font-bold text-white">
                    {isZh ? '本场秒杀倒计时' : 'Sale Ends In'}
                  </h2>
                  <p className="text-white/80 text-sm">
                    {isZh ? '不要错过！限时优惠即将结束' : "Don't miss out! Limited time offer ending soon"}
                  </p>
                </div>
              </div>
              <div className="flex items-center gap-2">
                {[
                  { value: time.hours, label: isZh ? '时' : 'HRS' },
                  { value: time.minutes, label: isZh ? '分' : 'MIN' },
                  { value: time.seconds, label: isZh ? '秒' : 'SEC' },
                ].map((timeUnit, index) => (
                  <div key={index} className="flex items-center gap-2">
                    <div className="bg-white/20 rounded-lg px-3 py-2 min-w-[50px] text-center">
                      <span className="text-2xl font-bold text-white">{timeUnit.value}</span>
                    </div>
                    <span className="text-white/60 text-sm">{timeUnit.label}</span>
                    {index < 2 && <span className="text-white/40">:</span>}
                  </div>
                ))}
              </div>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Active Flash Sales */}
      {activeSales.length > 0 && (
        <div className="space-y-4">
          <h2 className="text-xl font-semibold text-white flex items-center gap-2">
            <Flame className="w-5 h-5 text-red-400" />
            {isZh ? '正在进行' : 'Active Now'}
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {activeSales.map((item) => (
              <FlashSaleCard key={item.id} item={item} />
            ))}
          </div>
        </div>
      )}

      {/* Upcoming Flash Sales */}
      {upcomingSales.length > 0 && (
        <div className="space-y-4">
          <h2 className="text-xl font-semibold text-white flex items-center gap-2">
            <Clock className="w-5 h-5 text-blue-400" />
            {isZh ? '即将开始' : 'Coming Soon'}
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {upcomingSales.map((item) => (
              <Card
                key={item.id}
                className="bg-slate-800/30 border-white/5 overflow-hidden opacity-70"
              >
                <CardContent className="p-0">
                  <div className="relative aspect-video bg-slate-700 overflow-hidden">
                    <img
                      src={item.product.images[0]}
                      alt={item.product.name}
                      className="w-full h-full object-cover"
                    />
                    <div className="absolute inset-0 bg-black/40 flex items-center justify-center">
                      <Badge className="bg-blue-500/20 text-blue-400 border-blue-500/30">
                        <Clock className="w-3 h-3 mr-1" />
                        {isZh ? '即将开始' : 'Coming Soon'}
                      </Badge>
                    </div>
                  </div>
                  <div className="p-4">
                    <h3 className="font-semibold text-white mb-1">{item.product.name}</h3>
                    <div className="flex items-baseline gap-2">
                      <span className="text-xl font-bold text-blue-400">
                        {item.salePrice} AIZC
                      </span>
                      <span className="text-sm text-slate-500 line-through">
                        {item.originalPrice} AIZC
                      </span>
                    </div>
                    <p className="text-sm text-slate-400 mt-2">
                      {isZh ? '开始时间:' : 'Starts at:'} {item.startTime}
                    </p>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </div>
      )}

      {/* Rules */}
      <Card className="bg-slate-800/50 border-white/5">
        <CardContent className="p-6">
          <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
            <AlertCircle className="w-5 h-5 text-orange-400" />
            {isZh ? '秒杀规则' : 'Flash Sale Rules'}
          </h3>
          <ul className="space-y-2 text-slate-400 text-sm">
            <li className="flex items-start gap-2">
              <span className="text-orange-400">1.</span>
              {isZh
                ? '每个用户限购1件秒杀商品'
                : 'Each user can purchase 1 flash sale item only'}
            </li>
            <li className="flex items-start gap-2">
              <span className="text-orange-400">2.</span>
              {isZh
                ? '秒杀商品不支持退换货'
                : 'Flash sale items are not eligible for returns or exchanges'}
            </li>
            <li className="flex items-start gap-2">
              <span className="text-orange-400">3.</span>
              {isZh
                ? '请在倒计时结束前完成支付'
                : 'Please complete payment before the countdown ends'}
            </li>
            <li className="flex items-start gap-2">
              <span className="text-orange-400">4.</span>
              {isZh
                ? '库存有限，先到先得'
                : 'Limited stock, first come first served'}
            </li>
          </ul>
        </CardContent>
      </Card>

      {/* Product Detail Dialog */}
      <Dialog open={showDialog} onOpenChange={setShowDialog}>
        <DialogContent className="bg-slate-800 border-white/10 max-w-lg">
          {selectedItem && (
            <>
              <DialogHeader>
                <DialogTitle className="text-white">{selectedItem.product.name}</DialogTitle>
              </DialogHeader>
              <div className="space-y-4 mt-4">
                <img
                  src={selectedItem.product.images[0]}
                  alt={selectedItem.product.name}
                  className="w-full aspect-video object-cover rounded-lg"
                />
                <p className="text-slate-400">{selectedItem.product.description}</p>
                <div className="flex items-baseline gap-3">
                  <span className="text-3xl font-bold text-red-400">
                    {selectedItem.salePrice} AIZC
                  </span>
                  <span className="text-lg text-slate-500 line-through">
                    {selectedItem.originalPrice} AIZC
                  </span>
                  <Badge className="bg-red-500/20 text-red-400">
                    -{selectedItem.discount}%
                  </Badge>
                </div>
                <div className="p-4 bg-slate-700/30 rounded-lg">
                  <div className="flex items-center justify-between mb-2">
                    <span className="text-slate-400">{isZh ? '库存' : 'Stock'}</span>
                    <span className="text-white">
                      {selectedItem.stock - selectedItem.sold}/{selectedItem.stock}
                    </span>
                  </div>
                  <Progress
                    value={(selectedItem.sold / selectedItem.stock) * 100}
                    className="h-2"
                  />
                </div>
                <Button className="w-full bg-gradient-to-r from-red-500 to-orange-500 hover:opacity-90">
                  <ShoppingCart className="w-4 h-4 mr-2" />
                  {isZh ? '立即抢购' : 'Buy Now'}
                </Button>
              </div>
            </>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}

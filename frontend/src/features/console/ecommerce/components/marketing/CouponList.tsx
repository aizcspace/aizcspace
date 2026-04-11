/**
 * 优惠券列表
 * Coupon List Component
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useEcommerceStore } from '../../stores';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import {
  Tag,
  Plus,
  Search,
  Copy,
  Edit,
  Trash2,
  Calendar,
  Percent,
  ShoppingBag,
  AlertCircle,
  Check,
  Clock,
  MoreHorizontal,
} from 'lucide-react';
import { motion } from 'framer-motion';
import type { Coupon, CouponStatus, CouponType } from '../../types';

const mockCoupons: Coupon[] = [
  {
    id: '1',
    code: 'SAVE10',
    name: '新用户优惠',
    description: '首次下单享受9折优惠',
    type: 'percentage',
    value: 10,
    minOrderAmount: 100,
    maxDiscountAmount: 50,
    usageLimit: 1000,
    usageCount: 456,
    usageLimitPerUser: 1,
    startDate: '2026-03-01',
    endDate: '2026-06-30',
    applicableProducts: 'all',
    status: 'active',
    createdAt: '2026-03-01',
  },
  {
    id: '2',
    code: 'SAVE20',
    name: '满减优惠',
    description: '满500减100',
    type: 'fixed_amount',
    value: 100,
    minOrderAmount: 500,
    usageLimit: 500,
    usageCount: 234,
    startDate: '2026-03-15',
    endDate: '2026-04-15',
    applicableProducts: 'all',
    status: 'active',
    createdAt: '2026-03-15',
  },
  {
    id: '3',
    code: 'FREESHIP',
    name: '免运费券',
    description: '满299免运费',
    type: 'free_shipping',
    value: 0,
    minOrderAmount: 299,
    usageLimit: 2000,
    usageCount: 1890,
    startDate: '2026-01-01',
    endDate: '2026-12-31',
    applicableProducts: 'all',
    status: 'active',
    createdAt: '2026-01-01',
  },
  {
    id: '4',
    code: 'FLASH50',
    name: '限时5折',
    description: '指定商品5折优惠',
    type: 'percentage',
    value: 50,
    maxDiscountAmount: 200,
    usageLimit: 100,
    usageCount: 98,
    startDate: '2026-03-20',
    endDate: '2026-03-25',
    applicableProducts: 'specific',
    productIds: ['prod1', 'prod2'],
    status: 'expired',
    createdAt: '2026-03-20',
  },
];

const getStatusConfig = (status: CouponStatus) => {
  switch (status) {
    case 'active':
      return { label: '进行中', color: 'bg-green-500/20 text-green-400' };
    case 'inactive':
      return { label: '已停用', color: 'bg-slate-500/20 text-slate-400' };
    case 'expired':
      return { label: '已过期', color: 'bg-red-500/20 text-red-400' };
    case 'depleted':
      return { label: '已领完', color: 'bg-amber-500/20 text-amber-400' };
    default:
      return { label: status, color: 'bg-slate-500/20 text-slate-400' };
  }
};

const getTypeConfig = (type: CouponType) => {
  switch (type) {
    case 'percentage':
      return { label: '百分比折扣', icon: Percent };
    case 'fixed_amount':
      return { label: '固定金额', icon: Tag };
    case 'free_shipping':
      return { label: '免运费', icon: ShoppingBag };
    case 'buy_x_get_y':
      return { label: '买X送Y', icon: ShoppingBag };
    default:
      return { label: type, icon: Tag };
  }
};

export function CouponList() {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCoupon, setSelectedCoupon] = useState<Coupon | null>(null);
  const [showDetailDialog, setShowDetailDialog] = useState(false);
  const [copiedCode, setCopiedCode] = useState<string | null>(null);

  const filteredCoupons = mockCoupons.filter(
    (coupon) =>
      coupon.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      coupon.code.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const activeCoupons = filteredCoupons.filter((c) => c.status === 'active');
  const expiredCoupons = filteredCoupons.filter((c) => c.status === 'expired');
  const inactiveCoupons = filteredCoupons.filter((c) => c.status === 'inactive');

  const handleCopyCode = (code: string) => {
    navigator.clipboard.writeText(code);
    setCopiedCode(code);
    setTimeout(() => setCopiedCode(null), 2000);
  };

  const formatValue = (coupon: Coupon) => {
    switch (coupon.type) {
      case 'percentage':
        return `${coupon.value}% OFF`;
      case 'fixed_amount':
        return `-${coupon.value} AIZC`;
      case 'free_shipping':
        return isZh ? '免运费' : 'Free Shipping';
      default:
        return coupon.value.toString();
    }
  };

  const CouponCard = ({ coupon }: { coupon: Coupon }) => {
    const status = getStatusConfig(coupon.status);
    const type = getTypeConfig(coupon.type);
    const TypeIcon = type.icon;
    const usageRate = (coupon.usageCount / coupon.usageLimit) * 100;

    return (
      <motion.div
        layout
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        whileHover={{ y: -4 }}
      >
        <Card
          className="bg-slate-800/50 border-white/5 hover:border-orange-500/30 transition-colors cursor-pointer overflow-hidden"
          onClick={() => {
            setSelectedCoupon(coupon);
            setShowDetailDialog(true);
          }}
        >
          <CardContent className="p-0">
            <div className="flex">
              {/* Left: Coupon Value */}
              <div className="w-32 bg-gradient-to-br from-orange-500 to-amber-500 flex flex-col items-center justify-center p-4">
                <TypeIcon className="w-8 h-8 text-white/80 mb-2" />
                <span className="text-2xl font-bold text-white text-center">
                  {formatValue(coupon)}
                </span>
              </div>

              {/* Right: Coupon Info */}
              <div className="flex-1 p-4">
                <div className="flex items-start justify-between mb-2">
                  <div>
                    <h3 className="font-semibold text-white">{coupon.name}</h3>
                    <p className="text-sm text-slate-400">{coupon.description}</p>
                  </div>
                  <Badge className={status.color}>{status.label}</Badge>
                </div>

                <div className="flex items-center gap-4 text-sm text-slate-400 mb-3">
                  <span className="flex items-center gap-1">
                    <Calendar className="w-4 h-4" />
                    {coupon.endDate}
                  </span>
                  <span className="flex items-center gap-1">
                    <ShoppingBag className="w-4 h-4" />
                    {coupon.usageCount}/{coupon.usageLimit}
                  </span>
                </div>

                {/* Usage Progress */}
                <div className="space-y-1">
                  <div className="flex justify-between text-xs text-slate-400">
                    <span>{isZh ? '使用率' : 'Usage Rate'}</span>
                    <span>{usageRate.toFixed(0)}%</span>
                  </div>
                  <div className="h-2 bg-slate-700 rounded-full overflow-hidden">
                    <div
                      className={`h-full rounded-full transition-all ${
                        usageRate > 90
                          ? 'bg-red-500'
                          : usageRate > 70
                          ? 'bg-amber-500'
                          : 'bg-green-500'
                      }`}
                      style={{ width: `${usageRate}%` }}
                    />
                  </div>
                </div>

                {/* Code */}
                <div className="mt-3 flex items-center justify-between">
                  <code className="px-3 py-1 bg-slate-700 rounded text-orange-400 font-mono text-sm">
                    {coupon.code}
                  </code>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={(e) => {
                      e.stopPropagation();
                      handleCopyCode(coupon.code);
                    }}
                    className="text-slate-400 hover:text-white"
                  >
                    {copiedCode === coupon.code ? (
                      <Check className="w-4 h-4" />
                    ) : (
                      <Copy className="w-4 h-4" />
                    )}
                  </Button>
                </div>
              </div>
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
          <h1 className="text-3xl font-bold text-white mb-2">
            {isZh ? '优惠券管理' : 'Coupon Management'}
          </h1>
          <p className="text-slate-400">
            {isZh ? '创建和管理优惠券活动' : 'Create and manage coupon campaigns'}
          </p>
        </div>
        <Button className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90">
          <Plus className="w-4 h-4 mr-2" />
          {isZh ? '创建优惠券' : 'Create Coupon'}
        </Button>
      </div>

      {/* Search */}
      <div className="relative max-w-md">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
        <Input
          placeholder={isZh ? '搜索优惠券...' : 'Search coupons...'}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="pl-10 bg-slate-800/50 border-white/10 text-white"
        />
      </div>

      {/* Stats */}
      <div className="grid grid-cols-4 gap-4">
        <Card className="bg-slate-800/50 border-white/5">
          <CardContent className="p-4">
            <p className="text-slate-400 text-sm">{isZh ? '总优惠券' : 'Total Coupons'}</p>
            <p className="text-2xl font-bold text-white mt-1">{mockCoupons.length}</p>
          </CardContent>
        </Card>
        <Card className="bg-slate-800/50 border-white/5">
          <CardContent className="p-4">
            <p className="text-slate-400 text-sm">{isZh ? '进行中' : 'Active'}</p>
            <p className="text-2xl font-bold text-green-400 mt-1">
              {mockCoupons.filter((c) => c.status === 'active').length}
            </p>
          </CardContent>
        </Card>
        <Card className="bg-slate-800/50 border-white/5">
          <CardContent className="p-4">
            <p className="text-slate-400 text-sm">{isZh ? '总发放' : 'Total Issued'}</p>
            <p className="text-2xl font-bold text-white mt-1">
              {mockCoupons.reduce((sum, c) => sum + c.usageCount, 0)}
            </p>
          </CardContent>
        </Card>
        <Card className="bg-slate-800/50 border-white/5">
          <CardContent className="p-4">
            <p className="text-slate-400 text-sm">{isZh ? '总使用' : 'Total Used'}</p>
            <p className="text-2xl font-bold text-orange-400 mt-1">
              {mockCoupons.reduce((sum, c) => sum + c.usageCount, 0)}
            </p>
          </CardContent>
        </Card>
      </div>

      {/* Tabs */}
      <Tabs defaultValue="active" className="w-full">
        <TabsList className="bg-slate-800">
          <TabsTrigger value="active" className="data-[state=active]:bg-orange-500">
            {isZh ? '进行中' : 'Active'} ({activeCoupons.length})
          </TabsTrigger>
          <TabsTrigger value="expired" className="data-[state=active]:bg-orange-500">
            {isZh ? '已过期' : 'Expired'} ({expiredCoupons.length})
          </TabsTrigger>
          <TabsTrigger value="inactive" className="data-[state=active]:bg-orange-500">
            {isZh ? '已停用' : 'Inactive'} ({inactiveCoupons.length})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="active" className="mt-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {activeCoupons.map((coupon) => (
              <CouponCard key={coupon.id} coupon={coupon} />
            ))}
          </div>
        </TabsContent>

        <TabsContent value="expired" className="mt-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {expiredCoupons.map((coupon) => (
              <CouponCard key={coupon.id} coupon={coupon} />
            ))}
          </div>
        </TabsContent>

        <TabsContent value="inactive" className="mt-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {inactiveCoupons.map((coupon) => (
              <CouponCard key={coupon.id} coupon={coupon} />
            ))}
          </div>
        </TabsContent>
      </Tabs>

      {/* Detail Dialog */}
      <Dialog open={showDetailDialog} onOpenChange={setShowDetailDialog}>
        <DialogContent className="bg-slate-800 border-white/10 max-w-lg">
          <DialogHeader>
            <DialogTitle className="text-white flex items-center gap-2">
              <Tag className="w-5 h-5 text-orange-400" />
              {selectedCoupon?.name}
            </DialogTitle>
            <DialogDescription className="text-slate-400">
              {selectedCoupon?.description}
            </DialogDescription>
          </DialogHeader>

          {selectedCoupon && (
            <div className="space-y-4 mt-4">
              <div className="p-4 bg-slate-700/30 rounded-lg">
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '优惠码' : 'Coupon Code'}</span>
                  <code className="px-3 py-1 bg-slate-700 rounded text-orange-400 font-mono">
                    {selectedCoupon.code}
                  </code>
                </div>
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '优惠类型' : 'Type'}</span>
                  <span className="text-white">{getTypeConfig(selectedCoupon.type).label}</span>
                </div>
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '优惠值' : 'Value'}</span>
                  <span className="text-white font-medium">{formatValue(selectedCoupon)}</span>
                </div>
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '最低消费' : 'Min Order'}</span>
                  <span className="text-white">
                    {selectedCoupon.minOrderAmount
                      ? `${selectedCoupon.minOrderAmount} AIZC`
                      : isZh ? '无限制' : 'No minimum'}
                  </span>
                </div>
                <div className="flex items-center justify-between mb-4">
                  <span className="text-slate-400">{isZh ? '最高折扣' : 'Max Discount'}</span>
                  <span className="text-white">
                    {selectedCoupon.maxDiscountAmount
                      ? `${selectedCoupon.maxDiscountAmount} AIZC`
                      : isZh ? '无限制' : 'No limit'}
                  </span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-400">{isZh ? '使用限制' : 'Usage Limit'}</span>
                  <span className="text-white">
                    {selectedCoupon.usageLimitPerUser
                      ? `${isZh ? '每人' : 'Per user'} ${selectedCoupon.usageLimitPerUser} ${isZh ? '次' : 'times'}`
                      : isZh ? '无限制' : 'Unlimited'}
                  </span>
                </div>
              </div>

              <div className="p-4 bg-slate-700/30 rounded-lg">
                <div className="flex items-center justify-between mb-2">
                  <span className="text-slate-400">{isZh ? '有效期' : 'Validity'}</span>
                </div>
                <div className="flex items-center gap-2 text-white">
                  <Calendar className="w-4 h-4 text-orange-400" />
                  <span>
                    {selectedCoupon.startDate} {isZh ? '至' : 'to'} {selectedCoupon.endDate}
                  </span>
                </div>
              </div>

              <div className="p-4 bg-slate-700/30 rounded-lg">
                <div className="flex items-center justify-between mb-2">
                  <span className="text-slate-400">{isZh ? '使用情况' : 'Usage'}</span>
                  <span className="text-white">
                    {selectedCoupon.usageCount} / {selectedCoupon.usageLimit}
                  </span>
                </div>
                <div className="h-2 bg-slate-700 rounded-full overflow-hidden">
                  <div
                    className="h-full bg-orange-500 rounded-full"
                    style={{ width: `${(selectedCoupon.usageCount / selectedCoupon.usageLimit) * 100}%` }}
                  />
                </div>
              </div>

              <div className="flex gap-3">
                <Button
                  variant="outline"
                  className="flex-1 border-white/10 text-white hover:bg-white/10"
                  onClick={() => handleCopyCode(selectedCoupon.code)}
                >
                  {copiedCode === selectedCoupon.code ? (
                    <Check className="w-4 h-4 mr-2" />
                  ) : (
                    <Copy className="w-4 h-4 mr-2" />
                  )}
                  {isZh ? '复制优惠码' : 'Copy Code'}
                </Button>
                <Button className="flex-1 bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90">
                  <Edit className="w-4 h-4 mr-2" />
                  {isZh ? '编辑' : 'Edit'}
                </Button>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}

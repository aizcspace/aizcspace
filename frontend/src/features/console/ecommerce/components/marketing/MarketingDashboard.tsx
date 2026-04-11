import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useCoupons, usePromotions, useMembershipLevels, useDeleteCoupon, useDeletePromotion } from '../../hooks/useMarketing';
import type { Coupon, Promotion, MembershipLevel } from '../../types';
import {
  Plus,
  Tag,
  Gift,
  Crown,
  Trash2,
  Edit,
  MoreHorizontal,
  Clock,
  Users,
  Percent,
  Calendar,
  CheckCircle,
  XCircle,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Skeleton } from '@/components/ui/skeleton';

interface MarketingDashboardProps {
  onCreateCoupon: () => void;
  onCreatePromotion: () => void;
  onEditCoupon: (coupon: Coupon) => void;
  onEditPromotion: (promotion: Promotion) => void;
}

const couponTypeLabels: Record<string, string> = {
  percentage: '折扣百分比',
  fixed_amount: '固定金额',
  free_shipping: '免运费',
  buy_x_get_y: '买X送Y',
};

const promotionTypeLabels: Record<string, string> = {
  flash_sale: '限时秒杀',
  bulk_discount: '满减活动',
  bundle: '捆绑销售',
  tiered_pricing: '阶梯定价',
};

const promotionStatusLabels: Record<string, { label: string; color: string }> = {
  upcoming: { label: '即将开始', color: 'bg-blue-500/20 text-blue-400' },
  active: { label: '进行中', color: 'bg-green-500/20 text-green-400' },
  ended: { label: '已结束', color: 'bg-gray-500/20 text-gray-400' },
  cancelled: { label: '已取消', color: 'bg-red-500/20 text-red-400' },
};

export function MarketingDashboard({
  onCreateCoupon,
  onCreatePromotion,
  onEditCoupon,
  onEditPromotion,
}: MarketingDashboardProps) {
  const { isZh } = useLanguage();
  const { data: coupons, isLoading: couponsLoading } = useCoupons();
  const { data: promotions, isLoading: promotionsLoading } = usePromotions();
  const { data: membershipLevels, isLoading: membershipLoading } = useMembershipLevels();
  const deleteCoupon = useDeleteCoupon();
  const deletePromotion = useDeletePromotion();

  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [itemToDelete, setItemToDelete] = useState<{ type: 'coupon' | 'promotion'; item: Coupon | Promotion } | null>(null);

  const handleDeleteClick = (type: 'coupon' | 'promotion', item: Coupon | Promotion) => {
    setItemToDelete({ type, item });
    setDeleteDialogOpen(true);
  };

  const confirmDelete = () => {
    if (itemToDelete) {
      if (itemToDelete.type === 'coupon') {
        deleteCoupon.mutate(itemToDelete.item.id);
      } else {
        deletePromotion.mutate(itemToDelete.item.id);
      }
      setDeleteDialogOpen(false);
      setItemToDelete(null);
    }
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString(isZh ? 'zh-CN' : 'en-US');
  };

  const isExpired = (endDate: string) => {
    return new Date(endDate) < new Date();
  };

  const getCouponStatus = (coupon: Coupon) => {
    if (coupon.usageCount >= coupon.usageLimit) {
      return { label: isZh ? '已用完' : 'Depleted', color: 'bg-gray-500/20 text-gray-400' };
    }
    if (isExpired(coupon.endDate)) {
      return { label: isZh ? '已过期' : 'Expired', color: 'bg-gray-500/20 text-gray-400' };
    }
    return { label: isZh ? '有效' : 'Active', color: 'bg-green-500/20 text-green-400' };
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h2 className="text-2xl font-bold text-white">
          {isZh ? '营销工具' : 'Marketing Tools'}
        </h2>
        <p className="text-gray-400 text-sm mt-1">
          {isZh ? '管理优惠券、促销活动和会员等级' : 'Manage coupons, promotions, and membership levels'}
        </p>
      </div>

      <Tabs defaultValue="coupons" className="w-full">
        <TabsList className="bg-slate-800/50 border border-white/10">
          <TabsTrigger value="coupons" className="data-[state=active]:bg-orange-500">
            <Tag className="w-4 h-4 mr-2" />
            {isZh ? '优惠券' : 'Coupons'}
          </TabsTrigger>
          <TabsTrigger value="promotions" className="data-[state=active]:bg-orange-500">
            <Gift className="w-4 h-4 mr-2" />
            {isZh ? '促销活动' : 'Promotions'}
          </TabsTrigger>
          <TabsTrigger value="membership" className="data-[state=active]:bg-orange-500">
            <Crown className="w-4 h-4 mr-2" />
            {isZh ? '会员系统' : 'Membership'}
          </TabsTrigger>
        </TabsList>

        {/* Coupons Tab */}
        <TabsContent value="coupons" className="space-y-4">
          <div className="flex justify-end">
            <Button
              onClick={onCreateCoupon}
              className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '创建优惠券' : 'Create Coupon'}
            </Button>
          </div>

          <div className="grid grid-cols-2 gap-4">
            {couponsLoading
              ? Array.from({ length: 4 }).map((_, i) => (
                  <Skeleton key={i} className="h-48 w-full" />
                ))
              : coupons?.map((coupon) => {
                  const status = getCouponStatus(coupon);
                  return (
                    <Card key={coupon.id} className="bg-slate-800/50 border-white/5">
                      <CardHeader className="pb-3">
                        <div className="flex items-start justify-between">
                          <div>
                            <CardTitle className="text-white text-lg">{coupon.name}</CardTitle>
                            <p className="text-gray-400 text-sm mt-1">{coupon.code}</p>
                          </div>
                          <Badge className={status.color}>{status.label}</Badge>
                        </div>
                      </CardHeader>
                      <CardContent className="space-y-3">
                        <div className="flex items-center justify-between">
                          <span className="text-gray-400">{isZh ? '类型' : 'Type'}</span>
                          <span className="text-white">
                            {couponTypeLabels[coupon.type] || coupon.type}
                          </span>
                        </div>
                        <div className="flex items-center justify-between">
                          <span className="text-gray-400">{isZh ? '优惠' : 'Value'}</span>
                          <span className="text-white font-bold">
                            {coupon.type === 'percentage'
                              ? `${coupon.value}%`
                              : `¥${coupon.value}`}
                          </span>
                        </div>
                        <div className="flex items-center justify-between">
                          <span className="text-gray-400">{isZh ? '使用次数' : 'Usage'}</span>
                          <span className="text-white">
                            {coupon.usageCount} / {coupon.usageLimit}
                          </span>
                        </div>
                        <div className="flex items-center justify-between">
                          <span className="text-gray-400">{isZh ? '有效期' : 'Valid Until'}</span>
                          <span className="text-white">{formatDate(coupon.endDate)}</span>
                        </div>
                        <div className="flex items-center gap-2 pt-2">
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => onEditCoupon(coupon)}
                            className="flex-1 border-white/10 text-white hover:bg-white/10"
                          >
                            <Edit className="w-4 h-4 mr-2" />
                            {isZh ? '编辑' : 'Edit'}
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => handleDeleteClick('coupon', coupon)}
                            className="border-red-500/30 text-red-400 hover:bg-red-500/10"
                          >
                            <Trash2 className="w-4 h-4" />
                          </Button>
                        </div>
                      </CardContent>
                    </Card>
                  );
                })}
          </div>
        </TabsContent>

        {/* Promotions Tab */}
        <TabsContent value="promotions" className="space-y-4">
          <div className="flex justify-end">
            <Button
              onClick={onCreatePromotion}
              className="bg-gradient-to-r from-orange-500 to-amber-500 hover:opacity-90"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '创建活动' : 'Create Promotion'}
            </Button>
          </div>

          <div className="space-y-4">
            {promotionsLoading
              ? Array.from({ length: 3 }).map((_, i) => (
                  <Skeleton key={i} className="h-32 w-full" />
                ))
              : promotions?.map((promotion) => {
                  const status = promotionStatusLabels[promotion.status];
                  return (
                    <Card key={promotion.id} className="bg-slate-800/50 border-white/5">
                      <CardContent className="p-6">
                        <div className="flex items-start justify-between">
                          <div className="space-y-2">
                            <div className="flex items-center gap-3">
                              <h3 className="text-lg font-bold text-white">{promotion.name}</h3>
                              <Badge className={status.color}>{status.label}</Badge>
                            </div>
                            <p className="text-gray-400">{promotion.description}</p>
                            <div className="flex items-center gap-4 text-sm">
                              <span className="flex items-center gap-1 text-gray-400">
                                <Gift className="w-4 h-4" />
                                {promotionTypeLabels[promotion.type] || promotion.type}
                              </span>
                              <span className="flex items-center gap-1 text-gray-400">
                                <Calendar className="w-4 h-4" />
                                {formatDate(promotion.startDate)} - {formatDate(promotion.endDate)}
                              </span>
                            </div>
                          </div>
                          <div className="flex items-center gap-2">
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={() => onEditPromotion(promotion)}
                              className="border-white/10 text-white hover:bg-white/10"
                            >
                              <Edit className="w-4 h-4 mr-2" />
                              {isZh ? '编辑' : 'Edit'}
                            </Button>
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={() => handleDeleteClick('promotion', promotion)}
                              className="border-red-500/30 text-red-400 hover:bg-red-500/10"
                            >
                              <Trash2 className="w-4 h-4" />
                            </Button>
                          </div>
                        </div>
                      </CardContent>
                    </Card>
                  );
                })}
          </div>
        </TabsContent>

        {/* Membership Tab */}
        <TabsContent value="membership" className="space-y-4">
          <div className="grid grid-cols-1 gap-4">
            {membershipLoading
              ? Array.from({ length: 4 }).map((_, i) => (
                  <Skeleton key={i} className="h-48 w-full" />
                ))
              : membershipLevels?.map((level) => (
                  <Card
                    key={level.id}
                    className="bg-slate-800/50 border-white/5"
                    style={{ borderLeftColor: level.color, borderLeftWidth: '4px' }}
                  >
                    <CardHeader>
                      <div className="flex items-center gap-3">
                        <span className="text-2xl">{level.icon}</span>
                        <div>
                          <CardTitle className="text-white">{level.name}</CardTitle>
                          <p className="text-gray-400 text-sm">
                            {isZh ? '等级' : 'Level'} {level.level}
                          </p>
                        </div>
                      </div>
                    </CardHeader>
                    <CardContent className="space-y-4">
                      <div className="grid grid-cols-2 gap-4">
                        <div className="bg-slate-700/30 rounded-lg p-3">
                          <p className="text-gray-400 text-sm">{isZh ? '升级门槛' : 'Upgrade Threshold'}</p>
                          <p className="text-white font-bold">¥{level.upgradeThreshold}</p>
                        </div>
                        <div className="bg-slate-700/30 rounded-lg p-3">
                          <p className="text-gray-400 text-sm">{isZh ? '保级门槛' : 'Maintain Threshold'}</p>
                          <p className="text-white font-bold">¥{level.maintainThreshold}</p>
                        </div>
                      </div>
                      <div>
                        <p className="text-gray-400 text-sm mb-2">{isZh ? '会员权益' : 'Benefits'}</p>
                        <div className="flex flex-wrap gap-2">
                          {level.benefits.map((benefit, idx) => (
                            <Badge
                              key={idx}
                              variant="secondary"
                              className="bg-slate-700 text-white"
                            >
                              {benefit.name}: {benefit.value}
                              {benefit.type === 'discount' && '%'}
                            </Badge>
                          ))}
                        </div>
                      </div>
                    </CardContent>
                  </Card>
                ))}
          </div>
        </TabsContent>
      </Tabs>

      {/* Delete Confirmation Dialog */}
      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent className="bg-slate-800 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">
              {isZh ? '确认删除' : 'Confirm Delete'}
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh
                ? `确定要删除 "${itemToDelete?.item.name}" 吗？此操作无法撤销。`
                : `Are you sure you want to delete "${itemToDelete?.item.name}"? This action cannot be undone.`}
            </DialogDescription>
          </DialogHeader>
          <div className="flex justify-end gap-2 mt-4">
            <Button
              variant="outline"
              onClick={() => setDeleteDialogOpen(false)}
              className="border-white/10 text-white hover:bg-white/10"
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button onClick={confirmDelete} className="bg-red-500 hover:bg-red-600">
              {isZh ? '删除' : 'Delete'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

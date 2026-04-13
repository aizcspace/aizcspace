import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useLanguage } from '../../../../context/LanguageContext';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Switch } from '../../../../components/ui/switch';
import { Input } from '../../../../components/ui/input';
import { useToast } from '@/hooks/use-toast';
import { Clock, Zap, Sun, Moon, Coffee, Sunset, CheckCircle, XCircle, Percent, Edit2 } from 'lucide-react';
import {
  getTimeSlots,
  updateTimeSlot,
  batchUpdateTimeSlots,
  getCurrentTimeSlot,
  formatTimeSlot,
  TimeSlotConfig
} from '../api/minerConfigApi';

export function MinerTimeSlotControlPage() {
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const currentSlot = getCurrentTimeSlot();
  const [editingSlot, setEditingSlot] = useState<number | null>(null);
  const [discountValues, setDiscountValues] = useState<Record<number, string>>({});

  const { data: timeSlots = [], isLoading } = useQuery({
    queryKey: ['miner-time-slots'],
    queryFn: getTimeSlots,
  });

  const updateMutation = useMutation({
    mutationFn: ({ slotId, enabled, discountRate }: { slotId: number; enabled: boolean; discountRate?: number }) =>
      updateTimeSlot(slotId, enabled, discountRate),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['miner-time-slots'] });
      toast({
        title: isZh ? '更新成功' : 'Updated',
        description: isZh ? '时间段设置已更新' : 'Time slot updated',
      });
    },
  });

  const batchMutation = useMutation({
    mutationFn: batchUpdateTimeSlots,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['miner-time-slots'] });
      toast({
        title: isZh ? '批量更新成功' : 'Batch Updated',
        description: isZh ? '所有时间段已更新' : 'All time slots updated',
      });
    },
  });

  const handleToggle = (slotId: number, enabled: boolean) => {
    updateMutation.mutate({ slotId, enabled });
  };

  const handleSaveDiscount = (slotId: number, currentEnabled: boolean) => {
    const discount = parseFloat(discountValues[slotId]);
    if (discount < 0.1 || discount > 1) {
      toast({
        title: isZh ? '无效折扣' : 'Invalid Discount',
        description: isZh ? '折扣率必须在 0.1 到 1 之间' : 'Discount must be between 0.1 and 1',
        variant: 'destructive',
      });
      return;
    }
    updateMutation.mutate({ slotId, enabled: currentEnabled, discountRate: discount });
    setEditingSlot(null);
  };

  const handleBatchUpdate = (enabled: boolean) => {
    const slots = [0, 1, 2, 3, 4, 5].map(id => ({ slot_id: id, enabled }));
    batchMutation.mutate(slots);
  };

  const handleWorkingHours = () => {
    const slots = [
      { slot_id: 0, enabled: false, discount_rate: 0.6 }, // 00:00-04:00 深夜最便宜
      { slot_id: 1, enabled: false, discount_rate: 0.7 }, // 04:00-08:00 凌晨便宜
      { slot_id: 2, enabled: true, discount_rate: 0.9 },  // 08:00-12:00 上午正常
      { slot_id: 3, enabled: true, discount_rate: 1.0 },  // 12:00-16:00 下午原价
      { slot_id: 4, enabled: true, discount_rate: 0.95 }, // 16:00-20:00 傍晚小折扣
      { slot_id: 5, enabled: false, discount_rate: 0.8 }, // 20:00-24:00 晚上便宜
    ];
    batchMutation.mutate(slots);
  };

  const getSlotIcon = (slotId: number) => {
    const icons = [Moon, Moon, Sun, Sun, Sunset, Moon];
    return icons[slotId];
  };

  const getSlotColor = (slotId: number, enabled: boolean) => {
    if (!enabled) return 'bg-slate-100 border-slate-300';
    if (slotId === currentSlot) return 'bg-gradient-to-br from-green-500 to-emerald-500 border-green-600';
    return 'bg-gradient-to-br from-blue-500 to-indigo-500 border-blue-600';
  };

  const enabledCount = timeSlots.filter(s => s.enabled).length;

  return (
    <div className="w-full min-h-screen bg-gradient-to-br from-slate-50 via-indigo-50 to-purple-50 dark:from-slate-950 dark:via-slate-900 dark:to-slate-950 p-6">
      <div className="w-full">
        {/* 页头 */}
        <div className="mb-8">
          <div className="flex items-center gap-3 mb-6">
            <div className="w-12 h-12 bg-gradient-to-br from-indigo-600 to-purple-600 rounded-xl flex items-center justify-center shadow-lg">
              <Clock className="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 className="text-4xl font-bold bg-gradient-to-r from-slate-900 via-indigo-900 to-purple-900 bg-clip-text text-transparent">
                {isZh ? '时间段控制' : 'Time Slot Control'}
              </h1>
              <p className="text-slate-600 mt-1">
                {isZh ? '设置每个4小时时间段是否提供服务' : 'Configure service availability for each 4-hour time slot'}
              </p>
            </div>
          </div>

          {/* 统计和快捷操作 */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
            <Card className="bg-gradient-to-br from-blue-50 to-indigo-50 border-blue-200">
              <CardContent className="p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-slate-600 mb-1">{isZh ? '已启用时间段' : 'Enabled Slots'}</p>
                    <p className="text-3xl font-bold text-blue-600">{enabledCount} / 6</p>
                  </div>
                  <Zap className="w-12 h-12 text-blue-400" />
                </div>
              </CardContent>
            </Card>

            <Card className="bg-gradient-to-br from-green-50 to-emerald-50 border-green-200">
              <CardContent className="p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm text-slate-600 mb-1">{isZh ? '当前时间段' : 'Current Slot'}</p>
                    <p className="text-lg font-bold text-green-600">{formatTimeSlot(currentSlot)}</p>
                  </div>
                  <Coffee className="w-12 h-12 text-green-400" />
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 批量操作 */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">{isZh ? '快捷设置' : 'Quick Actions'}</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="flex flex-wrap gap-3">
                <Button
                  onClick={() => handleBatchUpdate(true)}
                  disabled={batchMutation.isPending}
                  className="bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700"
                >
                  <CheckCircle className="w-4 h-4 mr-2" />
                  {isZh ? '全部启用' : 'Enable All'}
                </Button>
                <Button
                  onClick={() => handleBatchUpdate(false)}
                  disabled={batchMutation.isPending}
                  variant="outline"
                >
                  <XCircle className="w-4 h-4 mr-2" />
                  {isZh ? '全部禁用' : 'Disable All'}
                </Button>
                <Button
                  onClick={handleWorkingHours}
                  disabled={batchMutation.isPending}
                  className="bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700"
                >
                  <Sun className="w-4 h-4 mr-2" />
                  {isZh ? '仅工作时间 (08:00-20:00)' : 'Working Hours Only'}
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* 时间段列表 */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {isLoading ? (
            <div className="col-span-full text-center py-12 text-slate-500">
              {isZh ? '加载中...' : 'Loading...'}
            </div>
          ) : (
            [0, 1, 2, 3, 4, 5].map((slotId) => {
              const slot = timeSlots.find(s => s.slot_id === slotId) || {
                slot_id: slotId,
                enabled: false,
                start_hour: slotId * 4,
                end_hour: (slotId + 1) * 4,
                discount_rate: 0.8,
              };
              const Icon = getSlotIcon(slotId);
              const isCurrent = slotId === currentSlot;
              const isEditing = editingSlot === slotId;
              const currentDiscount = discountValues[slotId] || String(slot.discount_rate || 0.8);

              return (
                <Card
                  key={slotId}
                  className={`border-2 transition-all ${getSlotColor(slotId, slot.enabled)} ${
                    isCurrent ? 'ring-4 ring-green-300 shadow-xl' : ''
                  }`}
                >
                  <CardContent className="p-6">
                    <div className="flex items-center justify-between mb-4">
                      <div className={`p-3 rounded-lg ${slot.enabled ? 'bg-white/20' : 'bg-slate-200'}`}>
                        <Icon className={`w-6 h-6 ${slot.enabled ? 'text-white' : 'text-slate-500'}`} />
                      </div>
                      <Switch
                        checked={slot.enabled}
                        onCheckedChange={(enabled) => handleToggle(slotId, enabled)}
                        disabled={updateMutation.isPending}
                      />
                    </div>

                    <div className={slot.enabled ? 'text-white' : 'text-slate-900'}>
                      <h3 className="text-2xl font-bold mb-1">{formatTimeSlot(slotId)}</h3>
                      <p className={`text-sm ${slot.enabled ? 'text-white/80' : 'text-slate-600'}`}>
                        {isZh ? '时间段' : 'Slot'} {slotId + 1}
                      </p>
                    </div>

                    {isCurrent && (
                      <Badge className="mt-3 bg-white text-green-600">
                        <Zap className="w-3 h-3 mr-1" />
                        {isZh ? '当前时段' : 'Current'}
                      </Badge>
                    )}

                    <div className="mt-4 pt-4 border-t border-current/20">
                      <div className="flex items-center justify-between mb-2">
                        <p className={`text-xs ${slot.enabled ? 'text-white/70' : 'text-slate-500'}`}>
                          {isZh ? '折扣率' : 'Discount'}
                        </p>
                        {!isEditing && (
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => {
                              setEditingSlot(slotId);
                              setDiscountValues({ ...discountValues, [slotId]: String(slot.discount_rate || 0.8) });
                            }}
                            className={`h-6 px-2 ${slot.enabled ? 'text-white hover:bg-white/20' : 'hover:bg-slate-100'}`}
                          >
                            <Edit2 className="w-3 h-3" />
                          </Button>
                        )}
                      </div>
                      {isEditing ? (
                        <div className="flex items-center gap-2">
                          <div className="relative flex-1">
                            <Input
                              type="number"
                              min="0.1"
                              max="1"
                              step="0.05"
                              value={currentDiscount}
                              onChange={(e) => setDiscountValues({ ...discountValues, [slotId]: e.target.value })}
                              className="h-8 pr-8 bg-white text-slate-900"
                            />
                            <Percent className="absolute right-2 top-1/2 -translate-y-1/2 w-3 h-3 text-slate-400" />
                          </div>
                          <Button
                            size="sm"
                            onClick={() => handleSaveDiscount(slotId, slot.enabled)}
                            className="h-8 px-2 bg-white text-slate-900 hover:bg-slate-100"
                          >
                            {isZh ? '保存' : 'Save'}
                          </Button>
                        </div>
                      ) : (
                        <div className={`text-lg font-bold ${slot.enabled ? 'text-white' : 'text-slate-900'}`}>
                          {Math.round((slot.discount_rate || 0.8) * 100)}%
                        </div>
                      )}
                      <p className={`text-xs mt-2 ${slot.enabled ? 'text-white/70' : 'text-slate-500'}`}>
                        {slot.enabled
                          ? isZh ? '✓ 正在提供服务' : '✓ Service Active'
                          : isZh ? '✗ 服务已暂停' : '✗ Service Paused'}
                      </p>
                    </div>
                  </CardContent>
                </Card>
              );
            })
          )}
        </div>

        {/* 说明 */}
        <Card className="mt-6 bg-gradient-to-br from-amber-50 to-orange-50 border-amber-200">
          <CardContent className="p-6">
            <div className="flex items-start gap-3">
              <Clock className="w-6 h-6 text-amber-600 mt-1" />
              <div>
                <h3 className="font-semibold text-slate-900 mb-2">
                  {isZh ? '时间段控制说明' : 'Time Slot Control Info'}
                </h3>
                <ul className="space-y-2 text-sm text-slate-700">
                  <li className="flex items-start gap-2">
                    <span className="text-amber-600 mt-0.5">•</span>
                    <span>{isZh ? '每天分为 6 个时间段，每个时间段 4 小时' : 'Day divided into 6 slots, 4 hours each'}</span>
                  </li>
                  <li className="flex items-start gap-2">
                    <span className="text-amber-600 mt-0.5">•</span>
                    <span>{isZh ? '只有启用的时间段才会向 AI 模型网关提供服务' : 'Service only provided during enabled time slots'}</span>
                  </li>
                  <li className="flex items-start gap-2">
                    <span className="text-amber-600 mt-0.5">•</span>
                    <span>{isZh ? '当前时间段会高亮显示，方便识别' : 'Current time slot is highlighted for easy identification'}</span>
                  </li>
                  <li className="flex items-start gap-2">
                    <span className="text-amber-600 mt-0.5">•</span>
                    <span>{isZh ? '可以使用快捷设置快速配置常用时间段' : 'Use quick actions for common time slot configurations'}</span>
                  </li>
                  <li className="flex items-start gap-2">
                    <span className="text-amber-600 mt-0.5">•</span>
                    <span>{isZh ? '每个时间段可设置不同的折扣率，实现差异化定价（如夜间更便宜）' : 'Each time slot can have different discount rates for dynamic pricing'}</span>
                  </li>
                </ul>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

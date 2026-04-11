import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useLanguage } from '../../../../context/LanguageContext';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Input } from '../../../../components/ui/input';
import { useToast } from '@/hooks/use-toast';
import {
  DollarSign,
  TrendingDown,
  Save,
  RefreshCw,
  Percent,
  CheckCircle,
  AlertCircle,
  Zap
} from 'lucide-react';
import {
  getModelPricing,
  updateModelPricing,
  batchUpdateDiscount,
  calculateFinalPrice,
  ModelPricingConfig
} from '../api/minerConfigApi';

export function MinerPricingStrategyPage() {
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const [batchDiscount, setBatchDiscount] = useState('0.8');
  const [editingModel, setEditingModel] = useState<string | null>(null);
  const [discountValues, setDiscountValues] = useState<Record<string, string>>({});

  const { data: models = [], isLoading } = useQuery({
    queryKey: ['miner-pricing'],
    queryFn: getModelPricing,
  });

  const updateMutation = useMutation({
    mutationFn: ({ modelId, discount }: { modelId: string; discount: number }) =>
      updateModelPricing(modelId, discount),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['miner-pricing'] });
      setEditingModel(null);
      toast({
        title: isZh ? '更新成功' : 'Updated',
        description: isZh ? '定价策略已更新' : 'Pricing strategy updated',
      });
    },
  });

  const batchMutation = useMutation({
    mutationFn: batchUpdateDiscount,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['miner-pricing'] });
      toast({
        title: isZh ? '批量更新成功' : 'Batch Updated',
        description: isZh ? '所有模型定价已更新' : 'All model pricing updated',
      });
    },
  });

  const handleSave = (model: ModelPricingConfig) => {
    const discount = parseFloat(discountValues[model.model_id] || String(model.discount_rate));
    if (discount < 0.1 || discount > 1) {
      toast({
        title: isZh ? '无效折扣' : 'Invalid Discount',
        description: isZh ? '折扣率必须在 0.1 到 1 之间' : 'Discount must be between 0.1 and 1',
        variant: 'destructive',
      });
      return;
    }
    updateMutation.mutate({ modelId: model.model_id, discount });
  };

  const handleBatchUpdate = () => {
    const discount = parseFloat(batchDiscount);
    if (discount < 0.1 || discount > 1) {
      toast({
        title: isZh ? '无效折扣' : 'Invalid Discount',
        description: isZh ? '折扣率必须在 0.1 到 1 之间' : 'Discount must be between 0.1 and 1',
        variant: 'destructive',
      });
      return;
    }
    batchMutation.mutate(discount);
  };

  const getDiscountBadge = (rate: number) => {
    const percentage = Math.round(rate * 100);
    if (rate <= 0.7) return <Badge className="bg-green-500">{percentage}% {isZh ? '超低价' : 'Super Low'}</Badge>;
    if (rate <= 0.85) return <Badge className="bg-blue-500">{percentage}% {isZh ? '优惠' : 'Discount'}</Badge>;
    return <Badge variant="outline">{percentage}%</Badge>;
  };

  return (
    <div className="w-full min-h-screen bg-gradient-to-br from-slate-50 via-blue-50 to-indigo-50 dark:from-slate-950 dark:via-slate-900 dark:to-slate-950 p-6">
      <div className="w-full">
        {/* 页头 */}
        <div className="mb-8">
          <div className="flex items-center gap-3 mb-4">
            <div className="w-12 h-12 bg-gradient-to-br from-green-600 to-emerald-600 rounded-xl flex items-center justify-center shadow-lg">
              <DollarSign className="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 className="text-4xl font-bold bg-gradient-to-r from-slate-900 via-green-900 to-emerald-900 bg-clip-text text-transparent">
                {isZh ? '定价策略' : 'Pricing Strategy'}
              </h1>
              <p className="text-slate-600 mt-1">
                {isZh ? '设置模型折扣率，基于官方价格计算对外售价' : 'Set model discount rates based on official prices'}
              </p>
            </div>
          </div>

          {/* 批量设置 */}
          <Card className="bg-gradient-to-br from-green-50 to-emerald-50 border-green-200">
            <CardContent className="p-6">
              <div className="flex items-center gap-4">
                <TrendingDown className="w-8 h-8 text-green-600" />
                <div className="flex-1">
                  <h3 className="font-semibold text-slate-900 mb-1">
                    {isZh ? '批量设置折扣率' : 'Batch Set Discount'}
                  </h3>
                  <p className="text-sm text-slate-600">
                    {isZh ? '一键为所有模型设置相同的折扣率' : 'Set same discount for all models'}
                  </p>
                </div>
                <div className="flex items-center gap-3">
                  <div className="relative">
                    <Input
                      type="number"
                      min="0.1"
                      max="1"
                      step="0.05"
                      value={batchDiscount}
                      onChange={(e) => setBatchDiscount(e.target.value)}
                      className="w-32 pr-8"
                    />
                    <Percent className="absolute right-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
                  </div>
                  <Button
                    onClick={handleBatchUpdate}
                    disabled={batchMutation.isPending}
                    className="bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700"
                  >
                    <Zap className="w-4 h-4 mr-2" />
                    {isZh ? '批量应用' : 'Apply All'}
                  </Button>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* 模型列表 */}
        <div className="grid gap-4">
          {isLoading ? (
            <div className="text-center py-12 text-slate-500">
              <RefreshCw className="w-8 h-8 animate-spin mx-auto mb-2" />
              {isZh ? '加载中...' : 'Loading...'}
            </div>
          ) : models.length === 0 ? (
            <Card>
              <CardContent className="py-12 text-center">
                <AlertCircle className="w-12 h-12 text-slate-400 mx-auto mb-4" />
                <p className="text-slate-600">{isZh ? '暂无模型数据' : 'No models available'}</p>
              </CardContent>
            </Card>
          ) : (
            models.map((model) => {
              const isEditing = editingModel === model.model_id;
              const currentDiscount = discountValues[model.model_id] || String(model.discount_rate);
              const previewInputPrice = calculateFinalPrice(model.official_price_input, parseFloat(currentDiscount));
              const previewOutputPrice = calculateFinalPrice(model.official_price_output, parseFloat(currentDiscount));

              return (
                <Card key={model.model_id} className="hover:shadow-lg transition-shadow">
                  <CardHeader className="pb-3">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-3">
                        <CardTitle className="text-lg">{model.model_name}</CardTitle>
                        {getDiscountBadge(model.discount_rate)}
                        {model.enabled ? (
                          <Badge className="bg-green-500">
                            <CheckCircle className="w-3 h-3 mr-1" />
                            {isZh ? '已启用' : 'Enabled'}
                          </Badge>
                        ) : (
                          <Badge variant="outline">{isZh ? '已禁用' : 'Disabled'}</Badge>
                        )}
                      </div>
                      {!isEditing ? (
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => {
                            setEditingModel(model.model_id);
                            setDiscountValues({ ...discountValues, [model.model_id]: String(model.discount_rate) });
                          }}
                        >
                          {isZh ? '编辑' : 'Edit'}
                        </Button>
                      ) : (
                        <div className="flex gap-2">
                          <Button
                            size="sm"
                            variant="outline"
                            onClick={() => {
                              setEditingModel(null);
                              const newValues = { ...discountValues };
                              delete newValues[model.model_id];
                              setDiscountValues(newValues);
                            }}
                          >
                            {isZh ? '取消' : 'Cancel'}
                          </Button>
                          <Button
                            size="sm"
                            onClick={() => handleSave(model)}
                            disabled={updateMutation.isPending}
                          >
                            <Save className="w-4 h-4 mr-1" />
                            {isZh ? '保存' : 'Save'}
                          </Button>
                        </div>
                      )}
                    </div>
                  </CardHeader>
                  <CardContent>
                    <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                      {/* 官方价格 */}
                      <div className="bg-slate-50 rounded-lg p-4">
                        <p className="text-xs text-slate-500 mb-2">{isZh ? '官方价格' : 'Official Price'}</p>
                        <div className="space-y-1">
                          <div className="flex justify-between text-sm">
                            <span className="text-slate-600">{isZh ? '输入' : 'Input'}:</span>
                            <span className="font-mono">${model.official_price_input.toFixed(6)}</span>
                          </div>
                          <div className="flex justify-between text-sm">
                            <span className="text-slate-600">{isZh ? '输出' : 'Output'}:</span>
                            <span className="font-mono">${model.official_price_output.toFixed(6)}</span>
                          </div>
                        </div>
                      </div>

                      {/* 折扣设置 */}
                      <div className="bg-blue-50 rounded-lg p-4">
                        <p className="text-xs text-slate-500 mb-2">{isZh ? '折扣率' : 'Discount Rate'}</p>
                        {isEditing ? (
                          <div className="relative">
                            <Input
                              type="number"
                              min="0.1"
                              max="1"
                              step="0.05"
                              value={currentDiscount}
                              onChange={(e) => setDiscountValues({ ...discountValues, [model.model_id]: e.target.value })}
                              className="pr-8"
                            />
                            <Percent className="absolute right-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
                          </div>
                        ) : (
                          <div className="text-2xl font-bold text-blue-600">
                            {Math.round(model.discount_rate * 100)}%
                          </div>
                        )}
                        <p className="text-xs text-slate-500 mt-2">
                          {isZh ? '0.8 = 8折，0.9 = 9折' : '0.8 = 20% off, 0.9 = 10% off'}
                        </p>
                      </div>

                      {/* 最终价格 */}
                      <div className="bg-green-50 rounded-lg p-4">
                        <p className="text-xs text-slate-500 mb-2">{isZh ? '对外售价' : 'Final Price'}</p>
                        <div className="space-y-1">
                          <div className="flex justify-between text-sm">
                            <span className="text-slate-600">{isZh ? '输入' : 'Input'}:</span>
                            <span className="font-mono font-semibold text-green-600">
                              ${isEditing ? previewInputPrice.toFixed(6) : model.final_price_input.toFixed(6)}
                            </span>
                          </div>
                          <div className="flex justify-between text-sm">
                            <span className="text-slate-600">{isZh ? '输出' : 'Output'}:</span>
                            <span className="font-mono font-semibold text-green-600">
                              ${isEditing ? previewOutputPrice.toFixed(6) : model.final_price_output.toFixed(6)}
                            </span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              );
            })
          )}
        </div>
      </div>
    </div>
  );
}

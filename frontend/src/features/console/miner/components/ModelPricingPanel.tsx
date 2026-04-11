import { useState, useEffect } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Scan, DollarSign, Save, Upload, Loader2, CheckCircle, XCircle, AlertCircle, Shield, ShieldAlert, Clock } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';
import {
  MinerAPIConfig,
  ModelWithPricing,
  scanModels,
  updateModelPricing,
  publishModels,
} from '../api/minerApi';

interface ModelPricingPanelProps {
  config: MinerAPIConfig;
}

export function ModelPricingPanel({ config }: ModelPricingPanelProps) {
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [models, setModels] = useState<ModelWithPricing[]>([]);
  const [editingPrices, setEditingPrices] = useState<Record<string, { input: number; output: number }>>({});
  const [selectedModels, setSelectedModels] = useState<Set<string>>(new Set());

  // 扫描模型
  const scanMutation = useMutation({
    mutationFn: () => scanModels(config.id),
    onSuccess: (data) => {
      setModels(data);
      // 初始化编辑价格
      const prices: Record<string, { input: number; output: number }> = {};
      data.forEach((model) => {
        if (model.current_pricing) {
          prices[model.model_id] = {
            input: model.current_pricing.price_input_usd,
            output: model.current_pricing.price_output_usd,
          };
        } else {
          prices[model.model_id] = {
            input: model.default_pricing.input,
            output: model.default_pricing.output,
          };
        }
      });
      setEditingPrices(prices);
    },
  });

  // 更新价格
  const updatePriceMutation = useMutation({
    mutationFn: ({ modelId, input, output }: { modelId: string; input: number; output: number }) =>
      updateModelPricing(config.id, modelId, {
        price_input_usd: input,
        price_output_usd: output,
        enabled: true,
        max_qps: 10,
        stake_ait: 0,
      }),
    onSuccess: () => {
      // 重新扫描以更新状态
      scanMutation.mutate();
    },
  });

  // 发布模型
  const publishMutation = useMutation({
    mutationFn: () => publishModels(config.id, selectedModels.size > 0 ? Array.from(selectedModels) : undefined),
    onSuccess: (data) => {
      alert(
        isZh
          ? `成功发布 ${data.published_count} 个模型到路由系统!`
          : `Successfully published ${data.published_count} models to routing system!`
      );
      queryClient.invalidateQueries({ queryKey: ['miner-api-configs'] });
      scanMutation.mutate();
    },
  });

  // 初始加载时扫描
  useEffect(() => {
    if (config.id) {
      scanMutation.mutate();
    }
  }, [config.id]);

  const handlePriceChange = (modelId: string, field: 'input' | 'output', value: string) => {
    const numValue = parseFloat(value) || 0;
    setEditingPrices((prev) => ({
      ...prev,
      [modelId]: {
        ...prev[modelId],
        [field]: numValue,
      },
    }));
  };

  const handleSavePrice = (modelId: string) => {
    const prices = editingPrices[modelId];
    if (!prices) return;

    updatePriceMutation.mutate({
      modelId,
      input: prices.input,
      output: prices.output,
    });
  };

  const handleToggleSelect = (modelId: string) => {
    setSelectedModels((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(modelId)) {
        newSet.delete(modelId);
      } else {
        newSet.add(modelId);
      }
      return newSet;
    });
  };

  const handleSelectAll = () => {
    if (selectedModels.size === models.filter((m) => m.is_configured).length) {
      setSelectedModels(new Set());
    } else {
      setSelectedModels(new Set(models.filter((m) => m.is_configured).map((m) => m.model_id)));
    }
  };

  const configuredModels = models.filter((m) => m.is_configured);
  const unconfiguredModels = models.filter((m) => !m.is_configured);

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center justify-between">
          <span>
            {isZh ? '模型定价管理' : 'Model Pricing'} - {config.provider.toUpperCase()}
          </span>
          <div className="flex items-center gap-2">
            <Button
              size="sm"
              variant="outline"
              onClick={() => scanMutation.mutate()}
              disabled={scanMutation.isPending}
            >
              {scanMutation.isPending ? (
                <Loader2 className="w-4 h-4 mr-1 animate-spin" />
              ) : (
                <Scan className="w-4 h-4 mr-1" />
              )}
              {isZh ? '扫描模型' : 'Scan Models'}
            </Button>
            {configuredModels.length > 0 && (
              <Button
                size="sm"
                onClick={() => publishMutation.mutate()}
                disabled={publishMutation.isPending}
                className="bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700 text-white"
              >
                {publishMutation.isPending ? (
                  <Loader2 className="w-4 h-4 mr-1 animate-spin" />
                ) : (
                  <Upload className="w-4 h-4 mr-1" />
                )}
                {isZh ? '发布到路由' : 'Publish to Router'}
              </Button>
            )}
          </div>
        </CardTitle>
      </CardHeader>
      <CardContent>
        {scanMutation.isPending ? (
          <div className="text-center py-12">
            <Loader2 className="w-8 h-8 mx-auto mb-3 text-blue-500 animate-spin" />
            <p className="text-slate-600">{isZh ? '扫描模型中...' : 'Scanning models...'}</p>
          </div>
        ) : scanMutation.isError ? (
          <div className="text-center py-12">
            <AlertCircle className="w-12 h-12 mx-auto mb-3 text-red-500" />
            <p className="text-red-600 mb-2">{isZh ? '扫描失败' : 'Scan failed'}</p>
            <p className="text-sm text-slate-500 mb-4">
              {scanMutation.error instanceof Error ? scanMutation.error.message : 'Unknown error'}
            </p>
            <Button size="sm" onClick={() => scanMutation.mutate()} variant="outline">
              {isZh ? '重试' : 'Retry'}
            </Button>
          </div>
        ) : models.length === 0 ? (
          <div className="text-center py-12">
            <Scan className="w-12 h-12 mx-auto mb-3 text-slate-300" />
            <p className="text-slate-500 mb-4">
              {isZh ? '点击"扫描模型"开始' : 'Click "Scan Models" to start'}
            </p>
          </div>
        ) : (
          <div className="space-y-6">
            {/* 已配置模型 */}
            {configuredModels.length > 0 && (
              <div>
                <div className="flex items-center justify-between mb-3">
                  <h3 className="text-sm font-semibold text-slate-700">
                    {isZh ? '已配置模型' : 'Configured Models'} ({configuredModels.length})
                  </h3>
                  <Button size="sm" variant="ghost" onClick={handleSelectAll}>
                    {selectedModels.size === configuredModels.length
                      ? isZh
                        ? '取消全选'
                        : 'Deselect All'
                      : isZh
                      ? '全选'
                      : 'Select All'}
                  </Button>
                </div>
                <div className="space-y-2">
                  {configuredModels.map((model) => (
                    <ModelPricingRow
                      key={model.model_id}
                      model={model}
                      prices={editingPrices[model.model_id]}
                      onPriceChange={(field, value) => handlePriceChange(model.model_id, field, value)}
                      onSave={() => handleSavePrice(model.model_id)}
                      isSaving={updatePriceMutation.isPending}
                      isSelected={selectedModels.has(model.model_id)}
                      onToggleSelect={() => handleToggleSelect(model.model_id)}
                    />
                  ))}
                </div>
              </div>
            )}

            {/* 未配置模型 */}
            {unconfiguredModels.length > 0 && (
              <div>
                <h3 className="text-sm font-semibold text-slate-700 mb-3">
                  {isZh ? '未配置模型' : 'Unconfigured Models'} ({unconfiguredModels.length})
                </h3>
                <div className="space-y-2">
                  {unconfiguredModels.map((model) => (
                    <ModelPricingRow
                      key={model.model_id}
                      model={model}
                      prices={editingPrices[model.model_id]}
                      onPriceChange={(field, value) => handlePriceChange(model.model_id, field, value)}
                      onSave={() => handleSavePrice(model.model_id)}
                      isSaving={updatePriceMutation.isPending}
                      isSelected={false}
                      onToggleSelect={() => {}}
                    />
                  ))}
                </div>
              </div>
            )}
          </div>
        )}
      </CardContent>
    </Card>
  );
}

interface ModelPricingRowProps {
  model: ModelWithPricing;
  prices?: { input: number; output: number };
  onPriceChange: (field: 'input' | 'output', value: string) => void;
  onSave: () => void;
  isSaving: boolean;
  isSelected: boolean;
  onToggleSelect: () => void;
}

function ModelPricingRow({
  model,
  prices,
  onPriceChange,
  onSave,
  isSaving,
  isSelected,
  onToggleSelect,
}: ModelPricingRowProps) {
  const { isZh } = useLanguage();
  const aitRate = 1000; // 1 USD = 1000 AIT

  const hasChanges = prices && model.current_pricing
    ? prices.input !== model.current_pricing.price_input_usd ||
      prices.output !== model.current_pricing.price_output_usd
    : false;

  return (
    <div className={`p-4 rounded-lg border ${model.is_configured ? 'border-green-200 bg-green-50' : 'border-slate-200 bg-white'}`}>
      <div className="flex items-start gap-3">
        {/* Checkbox */}
        {model.is_configured && (
          <input
            type="checkbox"
            checked={isSelected}
            onChange={onToggleSelect}
            className="mt-1 w-4 h-4 text-blue-600 rounded focus:ring-2 focus:ring-blue-500"
          />
        )}

        {/* Model Info */}
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2 mb-2 flex-wrap">
            <h4 className="font-semibold text-slate-900 truncate">{model.model_name}</h4>
            {model.is_configured && (
              <Badge className="bg-green-500 text-xs">
                <CheckCircle className="w-3 h-3 mr-1" />
                {isZh ? '已配置' : 'Configured'}
              </Badge>
            )}
            {/* Verification Status Badge */}
            {model.verification_status === 'verified' && (
              <Badge className="bg-blue-500 text-xs">
                <Shield className="w-3 h-3 mr-1" />
                {isZh ? '已验证' : 'Verified'}
              </Badge>
            )}
            {model.verification_status === 'failed' && (
              <Badge variant="destructive" className="text-xs">
                <ShieldAlert className="w-3 h-3 mr-1" />
                {isZh ? '验证失败' : 'Failed'}
              </Badge>
            )}
            {model.verification_status === 'pending' && (
              <Badge variant="outline" className="text-xs">
                <Clock className="w-3 h-3 mr-1" />
                {isZh ? '验证中' : 'Pending'}
              </Badge>
            )}
          </div>

          {/* Pricing Inputs */}
          <div className="grid grid-cols-2 gap-3 mb-2">
            <div>
              <label className="text-xs text-slate-600 block mb-1">
                <DollarSign className="w-3 h-3 inline" />
                {isZh ? '输入价格 (USD/M)' : 'Input (USD/M)'}
              </label>
              <input
                type="number"
                step="0.01"
                value={prices?.input || 0}
                onChange={(e) => onPriceChange('input', e.target.value)}
                className="w-full px-2 py-1 text-sm border border-slate-300 rounded focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                placeholder={model.default_pricing.input.toString()}
              />
              {prices && (
                <p className="text-xs text-slate-500 mt-1">
                  ≈ {(prices.input * aitRate).toFixed(0)} AIT
                </p>
              )}
            </div>
            <div>
              <label className="text-xs text-slate-600 block mb-1">
                <DollarSign className="w-3 h-3 inline" />
                {isZh ? '输出价格 (USD/M)' : 'Output (USD/M)'}
              </label>
              <input
                type="number"
                step="0.01"
                value={prices?.output || 0}
                onChange={(e) => onPriceChange('output', e.target.value)}
                className="w-full px-2 py-1 text-sm border border-slate-300 rounded focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                placeholder={model.default_pricing.output.toString()}
              />
              {prices && (
                <p className="text-xs text-slate-500 mt-1">
                  ≈ {(prices.output * aitRate).toFixed(0)} AIT
                </p>
              )}
            </div>
          </div>

          {/* Default Pricing Hint */}
          {!model.is_configured && (
            <p className="text-xs text-slate-500">
              {isZh ? '官方价格: ' : 'Official: '}
              ${model.default_pricing.input}/{model.default_pricing.output} USD/M
            </p>
          )}
        </div>

        {/* Save Button */}
        <Button
          size="sm"
          onClick={onSave}
          disabled={isSaving || !hasChanges}
          variant={hasChanges ? 'default' : 'outline'}
        >
          {isSaving ? (
            <Loader2 className="w-4 h-4 animate-spin" />
          ) : (
            <Save className="w-4 h-4" />
          )}
        </Button>
      </div>
    </div>
  );
}

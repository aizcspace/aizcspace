import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '../../../components/ui/card';
import { Label } from '../../../components/ui/label';
import { Slider } from '../../../components/ui/slider';
import { Button } from '../../../components/ui/button';
import { useLanguage } from '../../../context/LanguageContext';
import { useRoutingWeights, useRoutingPreview } from '../../../hooks/useRouting';
import { Save, RefreshCw } from 'lucide-react';
import { Alert, AlertDescription } from '../../../components/ui/alert';
import { useState, useEffect } from 'react';
import type { RouteTaskRequest } from '../../../services/routingApi';

interface RoutingConfigPanelProps {
  onPreview?: (weights: any) => void;
  showPreview?: boolean;
}

export function RoutingConfigPanel({ onPreview, showPreview = true }: RoutingConfigPanelProps) {
  const { isZh } = useLanguage();
  const { weights, update, isUpdating } = useRoutingWeights();
  const [localWeights, setLocalWeights] = useState(() => weights);

  const total = Object.values(localWeights).reduce((a, b) => a + b, 0);

  const handleWeightChange = (key: keyof typeof localWeights, value: number[]) => {
    const newWeights = { ...localWeights, [key]: value[0] };
    const newTotal = Object.values(newWeights).reduce((a, b) => a + b, 0);
    
    // 归一化到100
    if (newTotal !== 100) {
      Object.keys(newWeights).forEach(k => {
        const kk = k as keyof typeof newWeights;
        newWeights[kk] = Math.round((newWeights[kk] / newTotal) * 100);
      });
    }
    
    setLocalWeights(newWeights);
    
    if (onPreview) {
      onPreview(newWeights);
    }
  };

  const handleSave = () => {
    if (total === 100) {
      update(localWeights);
    }
  };

  const handleReset = () => {
    setLocalWeights(weights);
  };

  // 同步外部weights变化
  useEffect(() => {
    setLocalWeights(weights);
  }, [weights]);

  // 预览数据（示例）
  const sampleTask: Partial<RouteTaskRequest> = {
    routing_strategy: 'auto',
  };

  const { preview } = useRoutingPreview(sampleTask, localWeights, showPreview);

  return (
    <Card>
      <CardHeader>
        <CardTitle>{isZh ? '路由权重配置' : 'Routing Weight Configuration'}</CardTitle>
        <CardDescription>
          {isZh 
            ? '调整各项指标的权重，总权重必须等于100%'
            : 'Adjust the weight of each metric, total weight must equal 100%'
          }
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        <div className="space-y-4">
          <div>
            <div className="flex items-center justify-between mb-2">
              <Label className="text-base font-medium">
                {isZh ? '延迟权重' : 'Latency Weight'}
              </Label>
              <span className="text-lg font-bold text-blue-600">{localWeights.latency}%</span>
            </div>
            <Slider
              value={[localWeights.latency]}
              onValueChange={(v) => handleWeightChange('latency', v)}
              max={100}
              step={1}
              className="w-full"
            />
            <p className="text-xs text-gray-500 mt-1">
              {isZh 
                ? '延迟越低，得分越高。优先选择低延迟矿工。'
                : 'Lower latency = higher score. Prioritize low-latency miners.'
              }
            </p>
          </div>

          <div>
            <div className="flex items-center justify-between mb-2">
              <Label className="text-base font-medium">
                {isZh ? '工作负载权重' : 'Workload Weight'}
              </Label>
              <span className="text-lg font-bold text-blue-600">{localWeights.workload}%</span>
            </div>
            <Slider
              value={[localWeights.workload]}
              onValueChange={(v) => handleWeightChange('workload', v)}
              max={100}
              step={1}
              className="w-full"
            />
            <p className="text-xs text-gray-500 mt-1">
              {isZh 
                ? '工作负载越低，得分越高。优先选择空闲算力。'
                : 'Lower workload = higher score. Prioritize idle computing power.'
              }
            </p>
          </div>

          <div>
            <div className="flex items-center justify-between mb-2">
              <Label className="text-base font-medium">
                {isZh ? '信誉分权重' : 'Reputation Weight'}
              </Label>
              <span className="text-lg font-bold text-blue-600">{localWeights.reputation}%</span>
            </div>
            <Slider
              value={[localWeights.reputation]}
              onValueChange={(v) => handleWeightChange('reputation', v)}
              max={100}
              step={1}
              className="w-full"
            />
            <p className="text-xs text-gray-500 mt-1">
              {isZh 
                ? '信誉分越高，得分越高。优先选择可靠矿工。'
                : 'Higher reputation = higher score. Prioritize reliable miners.'
              }
            </p>
          </div>

          <div>
            <div className="flex items-center justify-between mb-2">
              <Label className="text-base font-medium">
                {isZh ? '质押倍率权重' : 'Staking Multiplier Weight'}
              </Label>
              <span className="text-lg font-bold text-blue-600">{localWeights.staking}%</span>
            </div>
            <Slider
              value={[localWeights.staking]}
              onValueChange={(v) => handleWeightChange('staking', v)}
              max={100}
              step={1}
              className="w-full"
            />
            <p className="text-xs text-gray-500 mt-1">
              {isZh 
                ? '质押倍率越高，得分越高。优先选择长期质押矿工。'
                : 'Higher staking multiplier = higher score. Prioritize long-term stakers.'
              }
            </p>
          </div>

          <div>
            <div className="flex items-center justify-between mb-2">
              <Label className="text-base font-medium">
                {isZh ? '电费报价权重' : 'Price Weight'}
              </Label>
              <span className="text-lg font-bold text-blue-600">{localWeights.price}%</span>
            </div>
            <Slider
              value={[localWeights.price]}
              onValueChange={(v) => handleWeightChange('price', v)}
              max={100}
              step={1}
              className="w-full"
            />
            <p className="text-xs text-gray-500 mt-1">
              {isZh 
                ? '电费报价越低，得分越高。优先选择低成本矿工。'
                : 'Lower price = higher score. Prioritize low-cost miners.'
              }
            </p>
          </div>
        </div>

        <div className="pt-4 border-t">
          <div className="flex items-center justify-between mb-4">
            <div>
              <div className="text-sm font-medium">
                {isZh ? '总权重' : 'Total Weight'}
              </div>
              <div className={`text-2xl font-bold ${total === 100 ? 'text-green-600' : 'text-red-600'}`}>
                {total}%
              </div>
            </div>
            <div className="flex gap-2">
              <Button
                variant="outline"
                onClick={handleReset}
                disabled={isUpdating}
              >
                <RefreshCw className="w-4 h-4 mr-2" />
                {isZh ? '重置' : 'Reset'}
              </Button>
              <Button
                onClick={handleSave}
                disabled={total !== 100 || isUpdating}
              >
                <Save className="w-4 h-4 mr-2" />
                {isUpdating 
                  ? (isZh ? '保存中...' : 'Saving...')
                  : (isZh ? '保存配置' : 'Save Configuration')
                }
              </Button>
            </div>
          </div>
          {total !== 100 && (
            <Alert variant="destructive">
              <AlertDescription>
                {isZh 
                  ? '总权重必须等于100%，请调整权重配置'
                  : 'Total weight must equal 100%, please adjust the weights'
                }
              </AlertDescription>
            </Alert>
          )}
        </div>

        {showPreview && preview && (
          <div className="pt-4 border-t">
            <div className="text-sm font-medium mb-2">
              {isZh ? '路由预览' : 'Routing Preview'}
            </div>
            <div className="text-xs text-gray-600 space-y-1">
              <div>
                {isZh ? '预计时间' : 'Estimated Time'}: {preview.estimated_time}s
              </div>
              <div>
                {isZh ? '预计成本' : 'Estimated Cost'}: {preview.estimated_cost} POWER
              </div>
              {preview.top_miners && preview.top_miners.length > 0 && (
                <div>
                  {isZh ? '推荐矿工' : 'Recommended Miners'}: {preview.top_miners.length}
                </div>
              )}
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  );
}



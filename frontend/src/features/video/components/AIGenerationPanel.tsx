/**
 * AI Generation Panel Component
 * @module features/video/components/AIGenerationPanel
 * @description AI视频生成面板组件，支持文生视频、图生视频、风格迁移
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import React, { useState, useRef } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Wand2,
  Image,
  Palette,
  Sparkles,
  Upload,
  Loader2,
  Coins,
  Clock,
  RefreshCw,
  Lightbulb,
  X,
  Play,
  Check,
  AlertCircle,
} from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle, CardDescription, CardFooter } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { Textarea } from '../../../components/ui/textarea';
import { Badge } from '../../../components/ui/badge';
import { Slider } from '../../../components/ui/slider';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../../components/ui/tabs';
import { ScrollArea } from '../../../components/ui/scroll-area';
import { Separator } from '../../../components/ui/separator';
import { Alert, AlertDescription } from '../../../components/ui/alert';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../../components/ui/select';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '../../../components/ui/tooltip';

import type { AIGenerationType } from '../types';
import {
  useAIGenerationForm,
  useTextToVideo,
  useImageToVideo,
  useStyleTransfer,
  useEstimateAICost,
  presetPrompts,
  generationTypeLabels,
} from '../hooks/useAIGeneration';

interface AIGenerationPanelProps {
  onGenerationStart?: (generationId: string) => void;
  onGenerationComplete?: (generation: any) => void;
  className?: string;
}

/**
 * 预设提示词选择器
 */
interface PromptPresetsProps {
  presets: { label: string; prompt: string }[];
  onSelect: (prompt: string) => void;
}

const PromptPresets: React.FC<PromptPresetsProps> = ({ presets, onSelect }) => {
  const [isOpen, setIsOpen] = useState(false);

  return (
    <div className="relative">
      <TooltipProvider>
        <Tooltip>
          <TooltipTrigger asChild>
            <Button
              variant="ghost"
              size="sm"
              className="h-8 px-2"
              onClick={() => setIsOpen(!isOpen)}
            >
              <Lightbulb className="h-4 w-4 mr-1" />
              提示词灵感
            </Button>
          </TooltipTrigger>
          <TooltipContent>
            <p>查看预设提示词</p>
          </TooltipContent>
        </Tooltip>
      </TooltipProvider>

      <AnimatePresence>
        {isOpen && (
          <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: 10 }}
            className="absolute z-50 top-full left-0 mt-2 w-80 bg-popover border rounded-lg shadow-lg p-3"
          >
            <div className="flex items-center justify-between mb-2">
              <span className="text-sm font-medium">选择提示词</span>
              <Button variant="ghost" size="icon" className="h-6 w-6" onClick={() => setIsOpen(false)}>
                <X className="h-3 w-3" />
              </Button>
            </div>
            <ScrollArea className="h-48">
              <div className="space-y-2">
                {presets.map((preset, index) => (
                  <button
                    key={index}
                    className="w-full text-left p-2 rounded-md hover:bg-muted text-sm transition-colors"
                    onClick={() => {
                      onSelect(preset.prompt);
                      setIsOpen(false);
                    }}
                  >
                    <div className="font-medium">{preset.label}</div>
                    <div className="text-xs text-muted-foreground line-clamp-2 mt-1">
                      {preset.prompt}
                    </div>
                  </button>
                ))}
              </div>
            </ScrollArea>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
};

/**
 * 成本估算显示
 */
interface CostEstimateProps {
  cost: number;
  time: number;
  currency: string;
}

const CostEstimate: React.FC<CostEstimateProps> = ({ cost, time, currency }) => {
  return (
    <div className="flex items-center gap-4 p-3 bg-muted rounded-lg">
      <div className="flex items-center gap-2">
        <Coins className="h-4 w-4 text-yellow-500" />
        <span className="text-sm">
          预估成本: <span className="font-medium">{cost} {currency}</span>
        </span>
      </div>
      <Separator orientation="vertical" className="h-4" />
      <div className="flex items-center gap-2">
        <Clock className="h-4 w-4 text-blue-500" />
        <span className="text-sm">
          预估时间: <span className="font-medium">{time}秒</span>
        </span>
      </div>
    </div>
  );
};

/**
 * 图片上传区域
 */
interface ImageUploadZoneProps {
  value: string;
  onChange: (url: string) => void;
  label: string;
  accept?: string;
}

const ImageUploadZone: React.FC<ImageUploadZoneProps> = ({
  value,
  onChange,
  label,
  accept = 'image/*',
}) => {
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [isDragging, setIsDragging] = useState(false);

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      // 实际项目中应该上传到服务器，这里使用本地URL
      const url = URL.createObjectURL(file);
      onChange(url);
    }
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    const file = e.dataTransfer.files?.[0];
    if (file && file.type.startsWith('image/')) {
      const url = URL.createObjectURL(file);
      onChange(url);
    }
  };

  return (
    <div
      className={`border-2 border-dashed rounded-lg p-4 text-center transition-colors cursor-pointer ${
        isDragging ? 'border-primary bg-primary/5' : 'border-muted-foreground/25 hover:border-primary/50'
      }`}
      onClick={() => fileInputRef.current?.click()}
      onDragOver={(e) => {
        e.preventDefault();
        setIsDragging(true);
      }}
      onDragLeave={() => setIsDragging(false)}
      onDrop={handleDrop}
    >
      {value ? (
        <div className="relative">
          <img src={value} alt="Preview" className="max-h-32 mx-auto rounded-md" />
          <Button
            variant="destructive"
            size="icon"
            className="absolute -top-2 -right-2 h-6 w-6"
            onClick={(e) => {
              e.stopPropagation();
              onChange('');
            }}
          >
            <X className="h-3 w-3" />
          </Button>
        </div>
      ) : (
        <>
          <Upload className="h-8 w-8 mx-auto mb-2 text-muted-foreground" />
          <p className="text-sm text-muted-foreground">{label}</p>
          <p className="text-xs text-muted-foreground mt-1">点击或拖拽上传</p>
        </>
      )}
      <input
        ref={fileInputRef}
        type="file"
        accept={accept}
        className="hidden"
        onChange={handleFileSelect}
      />
    </div>
  );
};

/**
 * AI生成面板主组件
 */
export const AIGenerationPanel: React.FC<AIGenerationPanelProps> = ({
  onGenerationStart,
  onGenerationComplete,
  className,
}) => {
  const {
    state,
    updateField,
    setType,
    resetForm,
    estimateCost,
    costEstimate,
    isEstimating,
    getGenerationRequest,
    isValid,
  } = useAIGenerationForm();

  const textToVideoMutation = useTextToVideo();
  const imageToVideoMutation = useImageToVideo();
  const styleTransferMutation = useStyleTransfer();

  const [activeTab, setActiveTab] = useState<AIGenerationType>('text_to_video');
  const [showCostEstimate, setShowCostEstimate] = useState(false);

  const isGenerating =
    textToVideoMutation.isPending ||
    imageToVideoMutation.isPending ||
    styleTransferMutation.isPending;

  const handleTabChange = (value: string) => {
    const type = value as AIGenerationType;
    setActiveTab(type);
    setType(type);
    setShowCostEstimate(false);
  };

  const handleEstimateCost = async () => {
    if (!isValid) return;
    await estimateCost();
    setShowCostEstimate(true);
  };

  const handleGenerate = async () => {
    if (!isValid) return;

    try {
      let result;
      const request = getGenerationRequest();

      switch (state.type) {
        case 'text_to_video':
          result = await textToVideoMutation.mutateAsync(request as any);
          break;
        case 'image_to_video':
          result = await imageToVideoMutation.mutateAsync(request as any);
          break;
        case 'style_transfer':
          result = await styleTransferMutation.mutateAsync(request as any);
          break;
      }

      onGenerationStart?.(result.id);
      onGenerationComplete?.(result);
    } catch (error) {
      console.error('Generation failed:', error);
    }
  };

  return (
    <Card className={className}>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Sparkles className="h-5 w-5 text-primary" />
          AI视频生成
        </CardTitle>
        <CardDescription>
          使用AI技术生成高质量视频内容
        </CardDescription>
      </CardHeader>

      <CardContent className="space-y-6">
        <Tabs value={activeTab} onValueChange={handleTabChange}>
          <TabsList className="grid w-full grid-cols-3">
            <TabsTrigger value="text_to_video" className="flex items-center gap-2">
              <Wand2 className="h-4 w-4" />
              文生视频
            </TabsTrigger>
            <TabsTrigger value="image_to_video" className="flex items-center gap-2">
              <Image className="h-4 w-4" />
              图生视频
            </TabsTrigger>
            <TabsTrigger value="style_transfer" className="flex items-center gap-2">
              <Palette className="h-4 w-4" />
              风格迁移
            </TabsTrigger>
          </TabsList>

          {/* 文生视频 */}
          <TabsContent value="text_to_video" className="space-y-4">
            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <label className="text-sm font-medium">提示词</label>
                <PromptPresets
                  presets={presetPrompts.textToVideo}
                  onSelect={(prompt) => updateField('prompt', prompt)}
                />
              </div>
              <Textarea
                placeholder="描述你想要生成的视频内容，例如：一座未来城市在夜晚的景象，霓虹灯闪烁，飞行汽车穿梭..."
                value={state.prompt}
                onChange={(e) => updateField('prompt', e.target.value)}
                className="min-h-[100px]"
              />
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium">反向提示词（可选）</label>
              <Textarea
                placeholder="描述你不希望出现的内容..."
                value={state.negativePrompt}
                onChange={(e) => updateField('negativePrompt', e.target.value)}
                className="min-h-[60px]"
              />
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <label className="text-sm font-medium">风格</label>
                <Select
                  value={state.style}
                  onValueChange={(value) => updateField('style', value)}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {presetPrompts.styles.map((style) => (
                      <SelectItem key={style.value} value={style.value}>
                        {style.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <label className="text-sm font-medium">分辨率</label>
                <Select
                  value={state.resolution}
                  onValueChange={(value) => updateField('resolution', value)}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {presetPrompts.resolutions.map((res) => (
                      <SelectItem key={res.value} value={res.value}>
                        {res.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium">时长: {state.duration}秒</label>
              <Slider
                value={[state.duration]}
                onValueChange={([value]) => updateField('duration', value)}
                min={3}
                max={30}
                step={1}
              />
              <div className="flex justify-between text-xs text-muted-foreground">
                <span>3秒</span>
                <span>30秒</span>
              </div>
            </div>
          </TabsContent>

          {/* 图生视频 */}
          <TabsContent value="image_to_video" className="space-y-4">
            <ImageUploadZone
              value={state.imageUrl}
              onChange={(url) => updateField('imageUrl', url)}
              label="上传起始图片"
            />

            <div className="space-y-2">
              <label className="text-sm font-medium">动画描述（可选）</label>
              <Textarea
                placeholder="描述图片应该如何动起来..."
                value={state.prompt}
                onChange={(e) => updateField('prompt', e.target.value)}
                className="min-h-[80px]"
              />
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium">运动强度: {Math.round(state.motionStrength * 100)}%</label>
              <Slider
                value={[state.motionStrength]}
                onValueChange={([value]) => updateField('motionStrength', value)}
                min={0}
                max={1}
                step={0.1}
              />
            </div>

            <div className="flex items-center gap-2">
              <input
                type="checkbox"
                id="zoomEffect"
                checked={state.zoomEffect}
                onChange={(e) => updateField('zoomEffect', e.target.checked)}
                className="rounded border-gray-300"
              />
              <label htmlFor="zoomEffect" className="text-sm">启用缩放效果</label>
            </div>
          </TabsContent>

          {/* 风格迁移 */}
          <TabsContent value="style_transfer" className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <label className="text-sm font-medium">源视频</label>
                <ImageUploadZone
                  value={state.sourceVideoUrl}
                  onChange={(url) => updateField('sourceVideoUrl', url)}
                  label="上传源视频"
                  accept="video/*"
                />
              </div>
              <div className="space-y-2">
                <label className="text-sm font-medium">风格图片</label>
                <ImageUploadZone
                  value={state.styleImageUrl}
                  onChange={(url) => updateField('styleImageUrl', url)}
                  label="上传风格图片"
                />
              </div>
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium">风格强度: {Math.round(state.styleStrength * 100)}%</label>
              <Slider
                value={[state.styleStrength]}
                onValueChange={([value]) => updateField('styleStrength', value)}
                min={0}
                max={1}
                step={0.1}
              />
            </div>
          </TabsContent>
        </Tabs>

        {/* 成本估算 */}
        {showCostEstimate && costEstimate && (
          <CostEstimate
            cost={costEstimate.estimatedCost}
            time={costEstimate.estimatedTime}
            currency={costEstimate.currency}
          />
        )}

        {/* 错误提示 */}
        {(textToVideoMutation.error || imageToVideoMutation.error || styleTransferMutation.error) && (
          <Alert variant="destructive">
            <AlertCircle className="h-4 w-4" />
            <AlertDescription>
              生成失败，请检查输入并重试。
            </AlertDescription>
          </Alert>
        )}
      </CardContent>

      <CardFooter className="flex justify-between">
        <Button variant="outline" onClick={resetForm} disabled={isGenerating}>
          <RefreshCw className="h-4 w-4 mr-2" />
          重置
        </Button>
        <div className="flex gap-2">
          <Button
            variant="secondary"
            onClick={handleEstimateCost}
            disabled={!isValid || isEstimating}
          >
            {isEstimating ? (
              <Loader2 className="h-4 w-4 mr-2 animate-spin" />
            ) : (
              <Coins className="h-4 w-4 mr-2" />
            )}
            估算成本
          </Button>
          <Button
            onClick={handleGenerate}
            disabled={!isValid || isGenerating}
          >
            {isGenerating ? (
              <Loader2 className="h-4 w-4 mr-2 animate-spin" />
            ) : (
              <Sparkles className="h-4 w-4 mr-2" />
            )}
            开始生成
          </Button>
        </div>
      </CardFooter>
    </Card>
  );
};

export default AIGenerationPanel;

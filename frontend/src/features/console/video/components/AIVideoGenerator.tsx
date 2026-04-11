/**
 * AI视频生成组件 - 文生视频、图生视频、风格迁移
 */

import { useState, useRef } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Progress } from '@/components/ui/progress';
import { Slider } from '@/components/ui/slider';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from '@/components/ui/tabs';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Wand2,
  Image,
  Type,
  Sparkles,
  Loader2,
  Download,
  Play,
  Pause,
  RefreshCw,
  Lightbulb,
  X,
  CheckCircle,
  Clock,
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import { cn } from '@/lib/utils';
import { aiVideoApi } from '../services/videoApi';
import type {
  AIVideoGenerationRequest,
  ImageToVideoRequest,
  AIVideoJob,
  VideoStyle,
  VideoResolution,
} from '../types';

// 视频风格选项
const VIDEO_STYLES: { value: VideoStyle; label: string; icon: string }[] = [
  { value: 'realistic', label: '写实风格', icon: '🎬' },
  { value: 'anime', label: '动漫风格', icon: '🎨' },
  { value: 'cinematic', label: '电影风格', icon: '🎭' },
  { value: 'cartoon', label: '卡通风格', icon: '🎪' },
  { value: '3d', label: '3D风格', icon: '🎮' },
  { value: 'cyberpunk', label: '赛博朋克', icon: '🌃' },
  { value: 'vintage', label: '复古风格', icon: '📷' },
  { value: 'minimalist', label: '极简风格', icon: '⬜' },
];

// 分辨率选项
const RESOLUTION_OPTIONS: { label: string; value: VideoResolution }[] = [
  { label: '1080p (1920x1080)', value: { width: 1920, height: 1080, label: '1080p' } },
  { label: '720p (1280x720)', value: { width: 1280, height: 720, label: '720p' } },
  { label: '480p (854x480)', value: { width: 854, height: 480, label: '480p' } },
];

// 示例提示词
const EXAMPLE_PROMPTS = [
  'A serene mountain landscape with flowing clouds at sunrise',
  'A futuristic city with flying cars and neon lights',
  'A peaceful beach with waves gently washing ashore',
  'A busy marketplace in a medieval European town',
];

interface AIVideoGeneratorProps {
  onGenerationComplete?: (job: AIVideoJob) => void;
  className?: string;
}

export function AIVideoGenerator({ onGenerationComplete, className }: AIVideoGeneratorProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [activeTab, setActiveTab] = useState('text-to-video');
  const [isGenerating, setIsGenerating] = useState(false);
  const [progress, setProgress] = useState(0);
  const [currentJob, setCurrentJob] = useState<AIVideoJob | null>(null);
  const [showJobDialog, setShowJobDialog] = useState(false);

  // 文生视频配置
  const [textPrompt, setTextPrompt] = useState('');
  const [negativePrompt, setNegativePrompt] = useState('');
  const [selectedStyle, setSelectedStyle] = useState<VideoStyle>('realistic');
  const [duration, setDuration] = useState(5);
  const [resolution, setResolution] = useState<VideoResolution>(RESOLUTION_OPTIONS[1].value);
  const [fps, setFps] = useState(24);
  const [seed, setSeed] = useState<number | undefined>(undefined);

  // 图生视频配置
  const [selectedImage, setSelectedImage] = useState<string | null>(null);
  const [motionStrength, setMotionStrength] = useState(0.5);

  // 生成历史
  const [generationHistory, setGenerationHistory] = useState<AIVideoJob[]>([]);

  // 优化提示词
  const handleOptimizePrompt = async () => {
    if (!textPrompt.trim()) {
      toast({
        title: isZh ? '请输入提示词' : 'Please enter a prompt',
        variant: 'destructive',
      });
      return;
    }

    try {
      const result = await aiVideoApi.optimizePrompt(textPrompt);
      setTextPrompt(result.optimized);
      toast({
        title: isZh ? '提示词已优化' : 'Prompt Optimized',
        description: isZh ? '提示词已优化，生成效果将更好' : 'Prompt optimized for better results',
      });
    } catch (error) {
      toast({
        title: isZh ? '优化失败' : 'Optimization Failed',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    }
  };

  // 文生视频
  const handleTextToVideo = async () => {
    if (!textPrompt.trim()) {
      toast({
        title: isZh ? '请输入提示词' : 'Please enter a prompt',
        variant: 'destructive',
      });
      return;
    }

    setIsGenerating(true);
    setProgress(0);

    try {
      const request: AIVideoGenerationRequest = {
        prompt: textPrompt,
        negativePrompt: negativePrompt || undefined,
        style: selectedStyle,
        duration,
        resolution,
        fps,
        seed,
      };

      const job = await aiVideoApi.textToVideo(request);
      setCurrentJob(job);
      setGenerationHistory((prev) => [job, ...prev]);

      // 轮询进度
      pollJobStatus(job.id);
    } catch (error) {
      setIsGenerating(false);
      toast({
        title: isZh ? '生成失败' : 'Generation Failed',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    }
  };

  // 图生视频
  const handleImageToVideo = async () => {
    if (!selectedImage) {
      toast({
        title: isZh ? '请选择图片' : 'Please select an image',
        variant: 'destructive',
      });
      return;
    }

    setIsGenerating(true);
    setProgress(0);

    try {
      const request: ImageToVideoRequest = {
        imageUrl: selectedImage,
        prompt: textPrompt || 'Animate this image',
        style: selectedStyle,
        duration,
        resolution,
        fps,
        motionStrength,
      };

      const job = await aiVideoApi.imageToVideo(request);
      setCurrentJob(job);
      setGenerationHistory((prev) => [job, ...prev]);

      pollJobStatus(job.id);
    } catch (error) {
      setIsGenerating(false);
      toast({
        title: isZh ? '生成失败' : 'Generation Failed',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    }
  };

  // 轮询任务状态
  const pollJobStatus = async (jobId: string) => {
    try {
      const job = await aiVideoApi.getJobStatus(jobId);
      setCurrentJob(job);
      setProgress(job.progress);

      if (job.status === 'completed') {
        setIsGenerating(false);
        setShowJobDialog(true);
        toast({
          title: isZh ? '生成完成' : 'Generation Complete',
          description: isZh ? 'AI视频已生成成功' : 'AI video generated successfully',
        });
        onGenerationComplete?.(job);
      } else if (job.status === 'failed') {
        setIsGenerating(false);
        toast({
          title: isZh ? '生成失败' : 'Generation Failed',
          description: job.error || 'Unknown error',
          variant: 'destructive',
        });
      } else {
        setTimeout(() => pollJobStatus(jobId), 2000);
      }
    } catch (error) {
      setIsGenerating(false);
      toast({
        title: isZh ? '获取状态失败' : 'Failed to get status',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    }
  };

  // 处理图片选择
  const handleImageSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      const reader = new FileReader();
      reader.onload = (event) => {
        setSelectedImage(event.target?.result as string);
      };
      reader.readAsDataURL(file);
    }
  };

  // 取消生成
  const handleCancel = async () => {
    if (currentJob) {
      try {
        await aiVideoApi.cancelJob(currentJob.id);
        setIsGenerating(false);
        toast({
          title: isZh ? '已取消' : 'Cancelled',
          description: isZh ? '生成任务已取消' : 'Generation task cancelled',
        });
      } catch (error) {
        toast({
          title: isZh ? '取消失败' : 'Cancel Failed',
          description: error instanceof Error ? error.message : 'Unknown error',
          variant: 'destructive',
        });
      }
    }
  };

  return (
    <div className={cn('space-y-6', className)}>
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList className="grid w-full grid-cols-2 bg-slate-800/50">
          <TabsTrigger value="text-to-video" className="data-[state=active]:bg-pink-500">
            <Type className="w-4 h-4 mr-2" />
            {isZh ? '文生视频' : 'Text to Video'}
          </TabsTrigger>
          <TabsTrigger value="image-to-video" className="data-[state=active]:bg-pink-500">
            <Image className="w-4 h-4 mr-2" />
            {isZh ? '图生视频' : 'Image to Video'}
          </TabsTrigger>
        </TabsList>

        {/* 文生视频 */}
        <TabsContent value="text-to-video" className="space-y-6">
          {/* 提示词输入 */}
          <div className="space-y-3">
            <div className="flex items-center justify-between">
              <label className="text-sm font-medium text-white">
                {isZh ? '视频描述' : 'Video Description'}
              </label>
              <Button
                variant="ghost"
                size="sm"
                onClick={handleOptimizePrompt}
                disabled={!textPrompt.trim() || isGenerating}
                className="text-pink-400 hover:text-pink-300"
              >
                <Sparkles className="w-4 h-4 mr-1" />
                {isZh ? '优化提示词' : 'Optimize'}
              </Button>
            </div>
            <Textarea
              value={textPrompt}
              onChange={(e) => setTextPrompt(e.target.value)}
              placeholder={isZh ? '描述你想要生成的视频内容...' : 'Describe the video you want to generate...'}
              className="min-h-[120px] bg-slate-900 border-white/10 text-white placeholder:text-gray-500"
            />

            {/* 示例提示词 */}
            <div className="flex flex-wrap gap-2">
              {EXAMPLE_PROMPTS.map((prompt, index) => (
                <button
                  key={index}
                  onClick={() => setTextPrompt(prompt)}
                  className="text-xs px-3 py-1 rounded-full bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white transition-colors"
                >
                  {prompt.length > 30 ? prompt.substring(0, 30) + '...' : prompt}
                </button>
              ))}
            </div>
          </div>

          {/* 负面提示词 */}
          <div className="space-y-3">
            <label className="text-sm font-medium text-white">
              {isZh ? '负面提示词 (可选)' : 'Negative Prompt (Optional)'}
            </label>
            <Input
              value={negativePrompt}
              onChange={(e) => setNegativePrompt(e.target.value)}
              placeholder={isZh ? '描述你不希望出现的内容...' : 'Describe what you don\'t want...'}
              className="bg-slate-900 border-white/10 text-white placeholder:text-gray-500"
            />
          </div>

          {/* 风格选择 */}
          <div className="space-y-3">
            <label className="text-sm font-medium text-white">
              {isZh ? '视频风格' : 'Video Style'}
            </label>
            <div className="grid grid-cols-4 gap-2">
              {VIDEO_STYLES.map((style) => (
                <button
                  key={style.value}
                  onClick={() => setSelectedStyle(style.value)}
                  className={cn(
                    'p-3 rounded-xl border transition-all text-center',
                    selectedStyle === style.value
                      ? 'border-pink-500 bg-pink-500/20 text-white'
                      : 'border-white/10 hover:border-white/30 text-gray-400'
                  )}
                >
                  <div className="text-2xl mb-1">{style.icon}</div>
                  <div className="text-xs">{style.label}</div>
                </button>
              ))}
            </div>
          </div>

          {/* 参数配置 */}
          <div className="grid grid-cols-2 gap-4">
            {/* 时长 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '时长' : 'Duration'} ({duration}s)
              </label>
              <Slider
                value={[duration]}
                onValueChange={(value) => setDuration(value[0])}
                min={2}
                max={10}
                step={1}
              />
            </div>

            {/* 帧率 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '帧率' : 'FPS'} ({fps})
              </label>
              <Select value={fps.toString()} onValueChange={(v) => setFps(Number(v))}>
                <SelectTrigger className="bg-slate-900 border-white/10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="24">24 FPS</SelectItem>
                  <SelectItem value="30">30 FPS</SelectItem>
                  <SelectItem value="60">60 FPS</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          {/* 分辨率 */}
          <div className="space-y-3">
            <label className="text-sm font-medium text-white">
              {isZh ? '分辨率' : 'Resolution'}
            </label>
            <Select
              value={resolution.label}
              onValueChange={(label) => {
                const option = RESOLUTION_OPTIONS.find((o) => o.label === label);
                if (option) setResolution(option.value);
              }}
            >
              <SelectTrigger className="bg-slate-900 border-white/10">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {RESOLUTION_OPTIONS.map((option) => (
                  <SelectItem key={option.label} value={option.label}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {/* 生成按钮 */}
          <Button
            onClick={handleTextToVideo}
            disabled={isGenerating || !textPrompt.trim()}
            className="w-full bg-gradient-to-r from-pink-500 to-rose-500 hover:opacity-90 h-12"
          >
            {isGenerating ? (
              <>
                <Loader2 className="w-5 h-5 mr-2 animate-spin" />
                {isZh ? '生成中...' : 'Generating...'} {progress}%
              </>
            ) : (
              <>
                <Wand2 className="w-5 h-5 mr-2" />
                {isZh ? '生成视频' : 'Generate Video'}
              </>
            )}
          </Button>

          {isGenerating && (
            <>
              <Progress value={progress} className="h-2" />
              <Button
                variant="outline"
                onClick={handleCancel}
                className="w-full border-white/10"
              >
                <X className="w-4 h-4 mr-2" />
                {isZh ? '取消生成' : 'Cancel'}
              </Button>
            </>
          )}
        </TabsContent>

        {/* 图生视频 */}
        <TabsContent value="image-to-video" className="space-y-6">
          {/* 图片上传 */}
          <div className="space-y-3">
            <label className="text-sm font-medium text-white">
              {isZh ? '选择图片' : 'Select Image'}
            </label>
            <input
              ref={fileInputRef}
              type="file"
              accept="image/*"
              onChange={handleImageSelect}
              className="hidden"
            />
            <div
              onClick={() => fileInputRef.current?.click()}
              className={cn(
                'border-2 border-dashed rounded-xl p-8 text-center cursor-pointer transition-all',
                selectedImage
                  ? 'border-pink-500 bg-pink-500/10'
                  : 'border-white/20 hover:border-white/40 hover:bg-white/5'
              )}
            >
              {selectedImage ? (
                <img
                  src={selectedImage}
                  alt="Selected"
                  className="max-h-48 mx-auto rounded-lg"
                />
              ) : (
                <div className="space-y-2">
                  <Image className="w-12 h-12 mx-auto text-gray-500" />
                  <p className="text-gray-400">
                    {isZh ? '点击上传图片' : 'Click to upload image'}
                  </p>
                </div>
              )}
            </div>
          </div>

          {/* 提示词 */}
          <div className="space-y-3">
            <label className="text-sm font-medium text-white">
              {isZh ? '动画描述 (可选)' : 'Animation Description (Optional)'}
            </label>
            <Textarea
              value={textPrompt}
              onChange={(e) => setTextPrompt(e.target.value)}
              placeholder={isZh ? '描述你希望图片如何动起来...' : 'Describe how you want the image to animate...'}
              className="min-h-[80px] bg-slate-900 border-white/10 text-white placeholder:text-gray-500"
            />
          </div>

          {/* 运动强度 */}
          <div className="space-y-3">
            <label className="text-sm font-medium text-white">
              {isZh ? '运动强度' : 'Motion Strength'} ({Math.round(motionStrength * 100)}%)
            </label>
            <Slider
              value={[motionStrength * 100]}
              onValueChange={(value) => setMotionStrength(value[0] / 100)}
              max={100}
              step={5}
            />
          </div>

          {/* 其他参数 */}
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '时长' : 'Duration'} ({duration}s)
              </label>
              <Slider
                value={[duration]}
                onValueChange={(value) => setDuration(value[0])}
                min={2}
                max={10}
                step={1}
              />
            </div>
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '帧率' : 'FPS'}
              </label>
              <Select value={fps.toString()} onValueChange={(v) => setFps(Number(v))}>
                <SelectTrigger className="bg-slate-900 border-white/10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="24">24 FPS</SelectItem>
                  <SelectItem value="30">30 FPS</SelectItem>
                  <SelectItem value="60">60 FPS</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          {/* 生成按钮 */}
          <Button
            onClick={handleImageToVideo}
            disabled={isGenerating || !selectedImage}
            className="w-full bg-gradient-to-r from-pink-500 to-rose-500 hover:opacity-90 h-12"
          >
            {isGenerating ? (
              <>
                <Loader2 className="w-5 h-5 mr-2 animate-spin" />
                {isZh ? '生成中...' : 'Generating...'} {progress}%
              </>
            ) : (
              <>
                <Wand2 className="w-5 h-5 mr-2" />
                {isZh ? '生成视频' : 'Generate Video'}
              </>
            )}
          </Button>

          {isGenerating && (
            <>
              <Progress value={progress} className="h-2" />
              <Button
                variant="outline"
                onClick={handleCancel}
                className="w-full border-white/10"
              >
                <X className="w-4 h-4 mr-2" />
                {isZh ? '取消生成' : 'Cancel'}
              </Button>
            </>
          )}
        </TabsContent>
      </Tabs>

      {/* 生成历史 */}
      {generationHistory.length > 0 && (
        <div className="space-y-4">
          <h3 className="text-lg font-medium text-white">
            {isZh ? '生成历史' : 'Generation History'}
          </h3>
          <div className="grid grid-cols-2 gap-4">
            {generationHistory.slice(0, 4).map((job) => (
              <div
                key={job.id}
                className="bg-slate-800/50 border border-white/10 rounded-xl p-4 space-y-2"
              >
                <div className="aspect-video bg-slate-900 rounded-lg flex items-center justify-center">
                  {job.status === 'completed' ? (
                    <video
                      src={job.outputUrl}
                      className="w-full h-full object-cover rounded-lg"
                      controls
                    />
                  ) : (
                    <div className="text-center text-gray-500">
                      {job.status === 'processing' ? (
                        <Loader2 className="w-8 h-8 mx-auto animate-spin" />
                      ) : (
                        <Image className="w-8 h-8 mx-auto" />
                      )}
                    </div>
                  )}
                </div>
                <p className="text-sm text-gray-400 truncate">{job.prompt}</p>
                <div className="flex items-center justify-between">
                  <span
                    className={cn(
                      'text-xs px-2 py-1 rounded-full',
                      job.status === 'completed'
                        ? 'bg-green-500/20 text-green-400'
                        : job.status === 'failed'
                        ? 'bg-red-500/20 text-red-400'
                        : 'bg-yellow-500/20 text-yellow-400'
                    )}
                  >
                    {job.status === 'completed'
                      ? isZh
                        ? '完成'
                        : 'Completed'
                      : job.status === 'failed'
                      ? isZh
                        ? '失败'
                        : 'Failed'
                      : isZh
                      ? '处理中'
                      : 'Processing'}
                  </span>
                  {job.status === 'completed' && (
                    <Button variant="ghost" size="sm" className="h-8 w-8 p-0">
                      <Download className="w-4 h-4" />
                    </Button>
                  )}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* 完成对话框 */}
      <Dialog open={showJobDialog} onOpenChange={setShowJobDialog}>
        <DialogContent className="bg-slate-900 border-white/10 max-w-2xl">
          <DialogHeader>
            <DialogTitle className="text-white">
              {isZh ? '视频生成完成' : 'Video Generation Complete'}
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh ? '您的AI视频已成功生成' : 'Your AI video has been generated successfully'}
            </DialogDescription>
          </DialogHeader>
          {currentJob?.outputUrl && (
            <div className="space-y-4">
              <video
                src={currentJob.outputUrl}
                className="w-full rounded-lg"
                controls
                autoPlay
              />
              <div className="flex gap-2">
                <Button
                  className="flex-1 bg-gradient-to-r from-pink-500 to-rose-500"
                  onClick={() => {
                    if (currentJob.outputUrl) {
                      window.open(currentJob.outputUrl, '_blank');
                    }
                  }}
                >
                  <Download className="w-4 h-4 mr-2" />
                  {isZh ? '下载视频' : 'Download Video'}
                </Button>
                <Button
                  variant="outline"
                  className="border-white/10"
                  onClick={() => setShowJobDialog(false)}
                >
                  {isZh ? '关闭' : 'Close'}
                </Button>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default AIVideoGenerator;

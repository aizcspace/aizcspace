/**
 * AI视频生成 - 文本生成视频
 */

import { useState } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  Wand2,
  ArrowLeft,
  Sparkles,
  Clock,
  Settings,
  Image,
  Play,
  Loader2,
  RefreshCw,
  Download,
  Share2,
  CheckCircle2,
  AlertCircle,
  Mic,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Slider } from '@/components/ui/slider';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { motion, AnimatePresence } from 'framer-motion';
import { useAIVideoGeneration } from '../hooks';
import type { VideoStyle, VideoResolution } from '../types';

const videoStyles: { value: VideoStyle; label: string; description: string; color: string }[] = [
  { value: 'realistic', label: '写实风格', description: '逼真的真实世界画面', color: 'bg-blue-500' },
  { value: 'cinematic', label: '电影风格', description: '电影级别的画面质感', color: 'bg-purple-500' },
  { value: 'anime', label: '动漫风格', description: '日式动漫画风', color: 'bg-pink-500' },
  { value: '3d', label: '3D渲染', description: '三维渲染效果', color: 'bg-green-500' },
  { value: 'cyberpunk', label: '赛博朋克', description: '未来科技感', color: 'bg-cyan-500' },
  { value: 'vintage', label: '复古风格', description: '怀旧复古质感', color: 'bg-amber-500' },
  { value: 'minimalist', label: '极简风格', description: '简约现代设计', color: 'bg-gray-500' },
  { value: 'cartoon', label: '卡通风格', description: '卡通动画效果', color: 'bg-orange-500' },
];

const resolutions = [
  { value: '1080p', label: '1080p (Full HD)', width: 1920, height: 1080 },
  { value: '720p', label: '720p (HD)', width: 1280, height: 720 },
  { value: '4k', label: '4K (Ultra HD)', width: 3840, height: 2160 },
];

const durations = [
  { value: 5, label: '5秒', credits: 10 },
  { value: 10, label: '10秒', credits: 20 },
  { value: 15, label: '15秒', credits: 30 },
  { value: 30, label: '30秒', credits: 60 },
  { value: 60, label: '60秒', credits: 120 },
];

interface GenerationResult {
  id: string;
  url: string;
  thumbnail: string;
  duration: number;
  style: VideoStyle;
  createdAt: string;
}

export default function TextToVideo() {
  const { id } = useParams<{ id: string }>();
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const navigation = useNavigationAdapter();
  const { generateTextToVideo, isGenerating, currentJob } = useAIVideoGeneration();

  const [prompt, setPrompt] = useState('');
  const [negativePrompt, setNegativePrompt] = useState('');
  const [selectedStyle, setSelectedStyle] = useState<VideoStyle>('realistic');
  const [selectedResolution, setSelectedResolution] = useState('1080p');
  const [selectedDuration, setSelectedDuration] = useState(10);
  const [seed, setSeed] = useState<number | undefined>(undefined);
  const [results, setResults] = useState<GenerationResult[]>([]);
  const [activeTab, setActiveTab] = useState('generate');

  const selectedDurationInfo = durations.find(d => d.value === selectedDuration);
  const estimatedCredits = selectedDurationInfo?.credits || 20;

  const handleGenerate = async () => {
    if (!prompt.trim()) {
      toast({
        title: isZh ? '请输入提示词' : 'Please enter a prompt',
        variant: 'destructive',
      });
      return;
    }

    const resolution = resolutions.find(r => r.value === selectedResolution);

    try {
      const job = await generateTextToVideo({
        prompt: prompt.trim(),
        negativePrompt: negativePrompt.trim() || undefined,
        style: selectedStyle,
        duration: selectedDuration,
        resolution: resolution ? { width: resolution.width, height: resolution.height, label: resolution.value } : { width: 1920, height: 1080, label: '1080p' },
        fps: 30,
        seed,
      });

      // Add to results when completed
      if (job.outputUrl) {
        setResults(prev => [{
          id: job.id,
          url: job.outputUrl,
          thumbnail: job.thumbnailUrl || '',
          duration: job.duration || selectedDuration,
          style: selectedStyle,
          createdAt: new Date().toISOString(),
        }, ...prev]);
        setActiveTab('results');
      }
    } catch (error) {
      // Error handled by hook
    }
  };

  const handleOptimizePrompt = async () => {
    if (!prompt.trim()) return;

    toast({
      title: isZh ? '优化中...' : 'Optimizing...',
    });

    // Mock optimization - in real implementation, call API
    setTimeout(() => {
      setPrompt(prev => `${prev}, high quality, professional lighting, detailed, 4k resolution, cinematic composition`);
      toast({
        title: isZh ? '提示词已优化' : 'Prompt optimized',
      });
    }, 1000);
  };

  const handleRandomSeed = () => {
    setSeed(Math.floor(Math.random() * 1000000));
  };

  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <div className="flex items-center gap-4 p-6 border-b">
        <Button variant="ghost" size="icon" onClick={() => navigation.back()}>
          <ArrowLeft className="w-5 h-5" />
        </Button>
        <div>
          <h1 className="text-2xl font-bold">
            {isZh ? '文本生成视频' : 'Text to Video'}
          </h1>
          <p className="text-muted-foreground text-sm">
            {isZh ? '使用AI将文字描述转换为视频' : 'Transform text descriptions into video using AI'}
          </p>
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-auto">
        <Tabs value={activeTab} onValueChange={setActiveTab} className="h-full flex flex-col">
          <TabsList className="mx-6 mt-4">
            <TabsTrigger value="generate">
              <Wand2 className="w-4 h-4 mr-2" />
              {isZh ? '生成' : 'Generate'}
            </TabsTrigger>
            <TabsTrigger value="results">
              <Image className="w-4 h-4 mr-2" />
              {isZh ? '结果' : 'Results'}
              {results.length > 0 && (
                <Badge variant="secondary" className="ml-2">{results.length}</Badge>
              )}
            </TabsTrigger>
          </TabsList>

          <TabsContent value="generate" className="flex-1 p-6">
            <div className="max-w-4xl mx-auto grid grid-cols-1 lg:grid-cols-3 gap-6">
              {/* Main Input */}
              <div className="lg:col-span-2 space-y-6">
                <Card>
                  <CardHeader>
                    <CardTitle>{isZh ? '提示词' : 'Prompt'}</CardTitle>
                    <CardDescription>
                      {isZh ? '详细描述你想要生成的视频内容' : 'Describe in detail what you want to generate'}
                    </CardDescription>
                  </CardHeader>
                  <CardContent className="space-y-4">
                    <div className="relative">
                      <Textarea
                        placeholder={isZh
                          ? '例如：一只可爱的猫咪在阳光明媚的花园里玩耍，周围有蝴蝶飞舞...'
                          : 'E.g., A cute cat playing in a sunny garden with butterflies flying around...'}
                        value={prompt}
                        onChange={(e) => setPrompt(e.target.value)}
                        rows={5}
                        className="resize-none"
                      />
                      <Button
                        variant="ghost"
                        size="sm"
                        className="absolute bottom-2 right-2"
                        onClick={handleOptimizePrompt}
                      >
                        <Sparkles className="w-4 h-4 mr-1" />
                        {isZh ? '优化' : 'Optimize'}
                      </Button>
                    </div>

                    <div>
                      <Label className="text-muted-foreground">
                        {isZh ? '负面提示词 (可选)' : 'Negative Prompt (Optional)'}
                      </Label>
                      <Textarea
                        placeholder={isZh ? '描述你不希望出现的内容...' : 'Describe what you don\'t want to see...'}
                        value={negativePrompt}
                        onChange={(e) => setNegativePrompt(e.target.value)}
                        rows={2}
                        className="mt-1.5 resize-none"
                      />
                    </div>
                  </CardContent>
                </Card>

                {/* Style Selection */}
                <Card>
                  <CardHeader>
                    <CardTitle>{isZh ? '视频风格' : 'Video Style'}</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
                      {videoStyles.map((style) => (
                        <motion.div
                          key={style.value}
                          whileHover={{ scale: 1.02 }}
                          whileTap={{ scale: 0.98 }}
                          onClick={() => setSelectedStyle(style.value)}
                          className={`cursor-pointer rounded-lg border p-3 transition-all ${
                            selectedStyle === style.value
                              ? 'ring-2 ring-primary border-primary'
                              : 'hover:border-primary/50'
                          }`}
                        >
                          <div className={`w-8 h-8 rounded-lg ${style.color} mb-2`} />
                          <div className="font-medium text-sm">{isZh ? style.label : style.value}</div>
                          <div className="text-xs text-muted-foreground mt-0.5">
                            {isZh ? style.description : style.value}
                          </div>
                        </motion.div>
                      ))}
                    </div>
                  </CardContent>
                </Card>
              </div>

              {/* Settings Sidebar */}
              <div className="space-y-6">
                <Card>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                      <Settings className="w-4 h-4" />
                      {isZh ? '设置' : 'Settings'}
                    </CardTitle>
                  </CardHeader>
                  <CardContent className="space-y-6">
                    {/* Resolution */}
                    <div className="space-y-2">
                      <Label>{isZh ? '分辨率' : 'Resolution'}</Label>
                      <Select value={selectedResolution} onValueChange={setSelectedResolution}>
                        <SelectTrigger>
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          {resolutions.map((res) => (
                            <SelectItem key={res.value} value={res.value}>
                              {res.label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>

                    {/* Duration */}
                    <div className="space-y-2">
                      <Label>{isZh ? '时长' : 'Duration'}</Label>
                      <Select
                        value={selectedDuration.toString()}
                        onValueChange={(v) => setSelectedDuration(Number(v))}
                      >
                        <SelectTrigger>
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          {durations.map((dur) => (
                            <SelectItem key={dur.value} value={dur.value.toString()}>
                              {dur.label} ({dur.credits} credits)
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>

                    {/* Seed */}
                    <div className="space-y-2">
                      <div className="flex items-center justify-between">
                        <Label>{isZh ? '随机种子' : 'Seed'}</Label>
                        <Button variant="ghost" size="sm" onClick={handleRandomSeed}>
                          <RefreshCw className="w-3 h-3 mr-1" />
                          {isZh ? '随机' : 'Random'}
                        </Button>
                      </div>
                      <Input
                        type="number"
                        placeholder={isZh ? '留空表示随机' : 'Leave empty for random'}
                        value={seed || ''}
                        onChange={(e) => setSeed(e.target.value ? Number(e.target.value) : undefined)}
                      />
                    </div>

                    {/* Credit Estimate */}
                    <div className="pt-4 border-t">
                      <div className="flex items-center justify-between text-sm">
                        <span className="text-muted-foreground">{isZh ? '预计消耗' : 'Estimated Cost'}</span>
                        <span className="font-medium">{estimatedCredits} credits</span>
                      </div>
                    </div>
                  </CardContent>
                </Card>

                {/* Generate Button */}
                <Button
                  className="w-full"
                  size="lg"
                  onClick={handleGenerate}
                  disabled={isGenerating || !prompt.trim()}
                >
                  {isGenerating ? (
                    <>
                      <Loader2 className="w-5 h-5 mr-2 animate-spin" />
                      {isZh ? '生成中...' : 'Generating...'}
                    </>
                  ) : (
                    <>
                      <Wand2 className="w-5 h-5 mr-2" />
                      {isZh ? '生成视频' : 'Generate Video'}
                    </>
                  )}
                </Button>

                {/* Progress */}
                {isGenerating && currentJob && (
                  <Card className="bg-muted">
                    <CardContent className="p-4 space-y-3">
                      <div className="flex items-center gap-2">
                        <Loader2 className="w-4 h-4 animate-spin" />
                        <span className="text-sm font-medium">
                          {isZh ? '正在生成视频...' : 'Generating video...'}
                        </span>
                      </div>
                      <Progress value={currentJob.progress} />
                      <p className="text-xs text-muted-foreground text-center">
                        {currentJob.progress}%
                      </p>
                    </CardContent>
                  </Card>
                )}
              </div>
            </div>
          </TabsContent>

          <TabsContent value="results" className="flex-1 p-6">
            {results.length === 0 ? (
              <div className="h-full flex flex-col items-center justify-center text-center">
                <Image className="w-16 h-16 text-muted-foreground mb-4" />
                <h3 className="text-lg font-medium">
                  {isZh ? '暂无生成结果' : 'No results yet'}
                </h3>
                <p className="text-muted-foreground mb-4">
                  {isZh ? '开始生成你的第一个AI视频' : 'Start generating your first AI video'}
                </p>
                <Button onClick={() => setActiveTab('generate')}>
                  <Wand2 className="w-4 h-4 mr-2" />
                  {isZh ? '去生成' : 'Generate'}
                </Button>
              </div>
            ) : (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                <AnimatePresence>
                  {results.map((result, index) => (
                    <motion.div
                      key={result.id}
                      initial={{ opacity: 0, scale: 0.9 }}
                      animate={{ opacity: 1, scale: 1 }}
                      exit={{ opacity: 0, scale: 0.9 }}
                      transition={{ delay: index * 0.1 }}
                    >
                      <Card className="overflow-hidden group">
                        <div className="relative aspect-video bg-muted">
                          {result.thumbnail ? (
                            <img
                              src={result.thumbnail}
                              alt="Generated video"
                              className="w-full h-full object-cover"
                            />
                          ) : (
                            <div className="w-full h-full flex items-center justify-center">
                              <Play className="w-12 h-12 text-muted-foreground" />
                            </div>
                          )}
                          <div className="absolute inset-0 bg-black/0 group-hover:bg-black/40 transition-all flex items-center justify-center opacity-0 group-hover:opacity-100">
                            <Button size="icon" className="rounded-full">
                              <Play className="w-6 h-6" />
                            </Button>
                          </div>
                          <div className="absolute bottom-2 right-2 px-2 py-1 bg-black/70 rounded text-xs text-white">
                            {result.duration}s
                          </div>
                        </div>
                        <CardContent className="p-4">
                          <div className="flex items-center justify-between">
                            <Badge variant="secondary">
                              {videoStyles.find(s => s.value === result.style)?.label || result.style}
                            </Badge>
                            <span className="text-xs text-muted-foreground">
                              {new Date(result.createdAt).toLocaleDateString()}
                            </span>
                          </div>
                          <div className="flex gap-2 mt-3">
                            <Button variant="outline" size="sm" className="flex-1">
                              <Download className="w-4 h-4 mr-1" />
                              {isZh ? '下载' : 'Download'}
                            </Button>
                            <Button variant="outline" size="sm" className="flex-1">
                              <Share2 className="w-4 h-4 mr-1" />
                              {isZh ? '分享' : 'Share'}
                            </Button>
                          </div>
                        </CardContent>
                      </Card>
                    </motion.div>
                  ))}
                </AnimatePresence>
              </div>
            )}
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}

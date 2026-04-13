/**
 * AI视频生成 - 图像生成视频
 */

import { useState, useRef, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  Image,
  ArrowLeft,
  Upload,
  X,
  Wand2,
  Play,
  Loader2,
  Download,
  Share2,
  Settings,
  RefreshCw,
  ImagePlus,
  Film,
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
import type { VideoStyle } from '../types';

const videoStyles: { value: VideoStyle; label: string; description: string }[] = [
  { value: 'realistic', label: '写实风格', description: '逼真的真实世界画面' },
  { value: 'cinematic', label: '电影风格', description: '电影级别的画面质感' },
  { value: 'anime', label: '动漫风格', description: '日式动漫画风' },
  { value: '3d', label: '3D渲染', description: '三维渲染效果' },
];

const motionStrengths = [
  { value: 0.3, label: '轻微运动', description: '画面轻微移动，适合静态场景' },
  { value: 0.5, label: '中等运动', description: '自然的相机运动' },
  { value: 0.7, label: '强烈运动', description: '动态的相机运动' },
  { value: 0.9, label: '极度运动', description: '大幅度的运动和变化' },
];

interface GenerationResult {
  id: string;
  url: string;
  thumbnail: string;
  duration: number;
  style: VideoStyle;
  motionStrength: number;
  createdAt: string;
}

export default function ImageToVideo() {
  const { id } = useParams<{ id: string }>();
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const navigation = useNavigationAdapter();
  const { generateTextToVideo, isGenerating, currentJob } = useAIVideoGeneration();
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [uploadedImage, setUploadedImage] = useState<string | null>(null);
  const [prompt, setPrompt] = useState('');
  const [selectedStyle, setSelectedStyle] = useState<VideoStyle>('realistic');
  const [motionStrength, setMotionStrength] = useState(0.5);
  const [duration, setDuration] = useState(5);
  const [results, setResults] = useState<GenerationResult[]>([]);
  const [activeTab, setActiveTab] = useState('upload');
  const [isDragging, setIsDragging] = useState(false);

  const handleFileUpload = useCallback((file: File) => {
    if (!file.type.startsWith('image/')) {
      toast({
        title: isZh ? '不支持的文件类型' : 'Unsupported file type',
        description: isZh ? '请上传图片文件' : 'Please upload an image file',
        variant: 'destructive',
      });
      return;
    }

    const reader = new FileReader();
    reader.onload = (e) => {
      setUploadedImage(e.target?.result as string);
      setActiveTab('configure');
    };
    reader.readAsDataURL(file);
  }, [isZh, toast]);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);

    const file = e.dataTransfer.files[0];
    if (file) {
      handleFileUpload(file);
    }
  }, [handleFileUpload]);

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(true);
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
  }, []);

  const handleGenerate = async () => {
    if (!uploadedImage) {
      toast({
        title: isZh ? '请先上传图片' : 'Please upload an image first',
        variant: 'destructive',
      });
      return;
    }

    try {
      // In real implementation, upload image first then call API
      const job = await generateTextToVideo({
        prompt: prompt || 'Animate this image',
        style: selectedStyle,
        duration,
        resolution: { width: 1920, height: 1080, label: '1080p' },
        fps: 30,
      });

      if (job.outputUrl) {
        setResults(prev => [{
          id: job.id,
          url: job.outputUrl,
          thumbnail: job.thumbnailUrl || uploadedImage,
          duration,
          style: selectedStyle,
          motionStrength,
          createdAt: new Date().toISOString(),
        }, ...prev]);
        setActiveTab('results');
      }
    } catch (error) {
      // Error handled by hook
    }
  };

  const clearImage = () => {
    setUploadedImage(null);
    setActiveTab('upload');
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
            {isZh ? '图像生成视频' : 'Image to Video'}
          </h1>
          <p className="text-muted-foreground text-sm">
            {isZh ? '将静态图片转换为动态视频' : 'Transform static images into dynamic videos'}
          </p>
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-auto">
        <Tabs value={activeTab} onValueChange={setActiveTab} className="h-full flex flex-col">
          <TabsList className="mx-6 mt-4">
            <TabsTrigger value="upload" disabled={!!uploadedImage}>
              <Upload className="w-4 h-4 mr-2" />
              {isZh ? '上传' : 'Upload'}
            </TabsTrigger>
            <TabsTrigger value="configure" disabled={!uploadedImage}>
              <Settings className="w-4 h-4 mr-2" />
              {isZh ? '配置' : 'Configure'}
            </TabsTrigger>
            <TabsTrigger value="results">
              <Film className="w-4 h-4 mr-2" />
              {isZh ? '结果' : 'Results'}
              {results.length > 0 && (
                <Badge variant="secondary" className="ml-2">{results.length}</Badge>
              )}
            </TabsTrigger>
          </TabsList>

          <TabsContent value="upload" className="flex-1 p-6">
            <div className="max-w-2xl mx-auto">
              <Card
                className={`border-2 border-dashed transition-all ${
                  isDragging ? 'border-primary bg-primary/5' : 'border-muted-foreground/25'
                }`}
                onDrop={handleDrop}
                onDragOver={handleDragOver}
                onDragLeave={handleDragLeave}
              >
                <CardContent className="p-12">
                  <div className="flex flex-col items-center text-center">
                    <div className="w-20 h-20 rounded-full bg-primary/10 flex items-center justify-center mb-4">
                      <ImagePlus className="w-10 h-10 text-primary" />
                    </div>
                    <h3 className="text-lg font-medium mb-2">
                      {isZh ? '上传图片' : 'Upload Image'}
                    </h3>
                    <p className="text-muted-foreground mb-4">
                      {isZh
                        ? '拖拽图片到此处，或点击选择文件'
                        : 'Drag and drop an image here, or click to select'}
                    </p>
                    <Input
                      ref={fileInputRef}
                      type="file"
                      accept="image/*"
                      className="hidden"
                      onChange={(e) => e.target.files?.[0] && handleFileUpload(e.target.files[0])}
                    />
                    <Button onClick={() => fileInputRef.current?.click()}>
                      <Upload className="w-4 h-4 mr-2" />
                      {isZh ? '选择文件' : 'Select File'}
                    </Button>
                    <p className="text-xs text-muted-foreground mt-4">
                      {isZh ? '支持 JPG, PNG, WebP 格式，最大 10MB' : 'Supports JPG, PNG, WebP up to 10MB'}
                    </p>
                  </div>
                </CardContent>
              </Card>
            </div>
          </TabsContent>

          <TabsContent value="configure" className="flex-1 p-6">
            {uploadedImage && (
              <div className="max-w-4xl mx-auto grid grid-cols-1 lg:grid-cols-2 gap-6">
                {/* Preview */}
                <div className="space-y-4">
                  <Card>
                    <CardHeader>
                      <CardTitle>{isZh ? '预览' : 'Preview'}</CardTitle>
                    </CardHeader>
                    <CardContent className="p-4">
                      <div className="relative aspect-video bg-muted rounded-lg overflow-hidden">
                        <img
                          src={uploadedImage}
                          alt="Uploaded"
                          className="w-full h-full object-contain"
                        />
                        <Button
                          variant="destructive"
                          size="icon"
                          className="absolute top-2 right-2"
                          onClick={clearImage}
                        >
                          <X className="w-4 h-4" />
                        </Button>
                      </div>
                    </CardContent>
                  </Card>
                </div>

                {/* Configuration */}
                <div className="space-y-4">
                  <Card>
                    <CardHeader>
                      <CardTitle>{isZh ? '配置' : 'Configuration'}</CardTitle>
                      <CardDescription>
                        {isZh ? '设置视频生成参数' : 'Set video generation parameters'}
                      </CardDescription>
                    </CardHeader>
                    <CardContent className="space-y-6">
                      {/* Prompt */}
                      <div className="space-y-2">
                        <Label>{isZh ? '提示词 (可选)' : 'Prompt (Optional)'}</Label>
                        <Textarea
                          placeholder={isZh
                            ? '描述你希望图片如何动起来...'
                            : 'Describe how you want the image to animate...'}
                          value={prompt}
                          onChange={(e) => setPrompt(e.target.value)}
                          rows={3}
                        />
                      </div>

                      {/* Style */}
                      <div className="space-y-2">
                        <Label>{isZh ? '风格' : 'Style'}</Label>
                        <Select value={selectedStyle} onValueChange={(v) => setSelectedStyle(v as VideoStyle)}>
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            {videoStyles.map((style) => (
                              <SelectItem key={style.value} value={style.value}>
                                {isZh ? style.label : style.value}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </div>

                      {/* Motion Strength */}
                      <div className="space-y-3">
                        <Label>{isZh ? '运动强度' : 'Motion Strength'}</Label>
                        <Slider
                          value={[motionStrength]}
                          onValueChange={([v]) => setMotionStrength(v)}
                          min={0.1}
                          max={1}
                          step={0.1}
                        />
                        <div className="flex justify-between text-xs text-muted-foreground">
                          <span>{isZh ? '轻微' : 'Subtle'}</span>
                          <span>{isZh ? '中等' : 'Medium'}</span>
                          <span>{isZh ? '强烈' : 'Strong'}</span>
                        </div>
                      </div>

                      {/* Duration */}
                      <div className="space-y-2">
                        <Label>{isZh ? '时长' : 'Duration'}</Label>
                        <Select value={duration.toString()} onValueChange={(v) => setDuration(Number(v))}>
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            <SelectItem value="3">3 {isZh ? '秒' : 'seconds'} (6 credits)</SelectItem>
                            <SelectItem value="5">5 {isZh ? '秒' : 'seconds'} (10 credits)</SelectItem>
                            <SelectItem value="10">10 {isZh ? '秒' : 'seconds'} (20 credits)</SelectItem>
                          </SelectContent>
                        </Select>
                      </div>

                      {/* Generate Button */}
                      <Button
                        className="w-full"
                        size="lg"
                        onClick={handleGenerate}
                        disabled={isGenerating}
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
                        <div className="space-y-2">
                          <Progress value={currentJob.progress} />
                          <p className="text-xs text-center text-muted-foreground">
                            {currentJob.progress}%
                          </p>
                        </div>
                      )}
                    </CardContent>
                  </Card>
                </div>
              </div>
            )}
          </TabsContent>

          <TabsContent value="results" className="flex-1 p-6">
            {results.length === 0 ? (
              <div className="h-full flex flex-col items-center justify-center text-center">
                <Film className="w-16 h-16 text-muted-foreground mb-4" />
                <h3 className="text-lg font-medium">
                  {isZh ? '暂无生成结果' : 'No results yet'}
                </h3>
                <p className="text-muted-foreground mb-4">
                  {isZh ? '上传图片并生成你的第一个视频' : 'Upload an image and generate your first video'}
                </p>
                <Button onClick={() => setActiveTab('upload')}>
                  <Upload className="w-4 h-4 mr-2" />
                  {isZh ? '上传图片' : 'Upload Image'}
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
                      <Card className="overflow-hidden">
                        <div className="relative aspect-video bg-muted">
                          <img
                            src={result.thumbnail}
                            alt="Generated"
                            className="w-full h-full object-cover"
                          />
                          <div className="absolute bottom-2 right-2 px-2 py-1 bg-black/70 rounded text-xs text-white">
                            {result.duration}s
                          </div>
                        </div>
                        <CardContent className="p-4">
                          <div className="flex items-center justify-between mb-3">
                            <Badge variant="secondary">
                              {videoStyles.find(s => s.value === result.style)?.label}
                            </Badge>
                            <span className="text-xs text-muted-foreground">
                              {new Date(result.createdAt).toLocaleDateString()}
                            </span>
                          </div>
                          <div className="flex gap-2">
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

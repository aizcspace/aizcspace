/**
 * AI视频生成 - 视频风格迁移
 */

import { useState, useRef, useCallback } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  Palette,
  ArrowLeft,
  Upload,
  X,
  Wand2,
  Play,
  Loader2,
  Download,
  Share2,
  Image,
  Film,
  Sparkles,
  Sliders,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Slider } from '@/components/ui/slider';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { motion, AnimatePresence } from 'framer-motion';
import { useAIVideoGeneration } from '../hooks';

const stylePresets = [
  {
    id: 'van-gogh',
    name: '梵高风格',
    description: '后印象派画风，旋转的笔触',
    color: 'from-yellow-400 to-blue-500',
    preview: '/styles/van-gogh.jpg',
  },
  {
    id: 'cyberpunk',
    name: '赛博朋克',
    description: '霓虹灯光，未来科技感',
    color: 'from-purple-500 to-cyan-500',
    preview: '/styles/cyberpunk.jpg',
  },
  {
    id: 'anime',
    name: '动漫风格',
    description: '日式动漫画风',
    color: 'from-pink-400 to-purple-500',
    preview: '/styles/anime.jpg',
  },
  {
    id: 'watercolor',
    name: '水彩画',
    description: '柔和的水彩效果',
    color: 'from-blue-300 to-green-300',
    preview: '/styles/watercolor.jpg',
  },
  {
    id: 'oil-painting',
    name: '油画风格',
    description: '古典油画质感',
    color: 'from-amber-600 to-red-700',
    preview: '/styles/oil.jpg',
  },
  {
    id: 'sketch',
    name: '素描风格',
    description: '铅笔素描效果',
    color: 'from-gray-400 to-gray-600',
    preview: '/styles/sketch.jpg',
  },
  {
    id: 'pixel-art',
    name: '像素艺术',
    description: '复古像素风格',
    color: 'from-green-400 to-blue-500',
    preview: '/styles/pixel.jpg',
  },
  {
    id: 'noir',
    name: '黑色电影',
    description: '黑白电影质感',
    color: 'from-gray-800 to-black',
    preview: '/styles/noir.jpg',
  },
];

interface TransferResult {
  id: string;
  url: string;
  thumbnail: string;
  style: string;
  strength: number;
  createdAt: string;
}

export default function VideoStyleTransfer() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const navigation = useNavigationAdapter();
  const { generateTextToVideo, isGenerating, currentJob } = useAIVideoGeneration();
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [uploadedVideo, setUploadedVideo] = useState<string | null>(null);
  const [selectedStyle, setSelectedStyle] = useState<string>('van-gogh');
  const [strength, setStrength] = useState(0.7);
  const [results, setResults] = useState<TransferResult[]>([]);
  const [activeTab, setActiveTab] = useState('upload');
  const [isDragging, setIsDragging] = useState(false);

  const handleFileUpload = useCallback((file: File) => {
    if (!file.type.startsWith('video/')) {
      toast({
        title: isZh ? '不支持的文件类型' : 'Unsupported file type',
        description: isZh ? '请上传视频文件' : 'Please upload a video file',
        variant: 'destructive',
      });
      return;
    }

    const url = URL.createObjectURL(file);
    setUploadedVideo(url);
    setActiveTab('style');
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

  const handleTransfer = async () => {
    if (!uploadedVideo) {
      toast({
        title: isZh ? '请先上传视频' : 'Please upload a video first',
        variant: 'destructive',
      });
      return;
    }

    try {
      // In real implementation, call style transfer API
      const job = await generateTextToVideo({
        prompt: `Style transfer with ${selectedStyle} style`,
        style: 'cinematic',
        duration: 10,
        resolution: { width: 1920, height: 1080, label: '1080p' },
        fps: 30,
      });

      if (job.outputUrl) {
        setResults(prev => [{
          id: job.id,
          url: job.outputUrl,
          thumbnail: job.thumbnailUrl || '',
          style: selectedStyle,
          strength,
          createdAt: new Date().toISOString(),
        }, ...prev]);
        setActiveTab('results');
      }
    } catch (error) {
      // Error handled by hook
    }
  };

  const clearVideo = () => {
    if (uploadedVideo) {
      URL.revokeObjectURL(uploadedVideo);
    }
    setUploadedVideo(null);
    setActiveTab('upload');
  };

  const currentStyle = stylePresets.find(s => s.id === selectedStyle);

  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <div className="flex items-center gap-4 p-6 border-b">
        <Button variant="ghost" size="icon" onClick={() => navigation.back()}>
          <ArrowLeft className="w-5 h-5" />
        </Button>
        <div>
          <h1 className="text-2xl font-bold">
            {isZh ? '视频风格迁移' : 'Video Style Transfer'}
          </h1>
          <p className="text-muted-foreground text-sm">
            {isZh ? '将视频转换为不同艺术风格' : 'Transform videos into different artistic styles'}
          </p>
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-auto">
        <Tabs value={activeTab} onValueChange={setActiveTab} className="h-full flex flex-col">
          <TabsList className="mx-6 mt-4">
            <TabsTrigger value="upload" disabled={!!uploadedVideo}>
              <Upload className="w-4 h-4 mr-2" />
              {isZh ? '上传' : 'Upload'}
            </TabsTrigger>
            <TabsTrigger value="style" disabled={!uploadedVideo}>
              <Palette className="w-4 h-4 mr-2" />
              {isZh ? '选择风格' : 'Style'}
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
                      <Film className="w-10 h-10 text-primary" />
                    </div>
                    <h3 className="text-lg font-medium mb-2">
                      {isZh ? '上传视频' : 'Upload Video'}
                    </h3>
                    <p className="text-muted-foreground mb-4">
                      {isZh
                        ? '拖拽视频到此处，或点击选择文件'
                        : 'Drag and drop a video here, or click to select'}
                    </p>
                    <Input
                      ref={fileInputRef}
                      type="file"
                      accept="video/*"
                      className="hidden"
                      onChange={(e) => e.target.files?.[0] && handleFileUpload(e.target.files[0])}
                    />
                    <Button onClick={() => fileInputRef.current?.click()}>
                      <Upload className="w-4 h-4 mr-2" />
                      {isZh ? '选择文件' : 'Select File'}
                    </Button>
                    <p className="text-xs text-muted-foreground mt-4">
                      {isZh ? '支持 MP4, MOV, WebM 格式，最大 500MB' : 'Supports MP4, MOV, WebM up to 500MB'}
                    </p>
                  </div>
                </CardContent>
              </Card>
            </div>
          </TabsContent>

          <TabsContent value="style" className="flex-1 p-6">
            {uploadedVideo && (
              <div className="max-w-6xl mx-auto grid grid-cols-1 lg:grid-cols-3 gap-6">
                {/* Video Preview */}
                <div className="space-y-4">
                  <Card>
                    <CardHeader>
                      <CardTitle>{isZh ? '原视频' : 'Original Video'}</CardTitle>
                    </CardHeader>
                    <CardContent className="p-4">
                      <div className="relative aspect-video bg-muted rounded-lg overflow-hidden">
                        <video
                          src={uploadedVideo}
                          className="w-full h-full object-contain"
                          controls
                        />
                        <Button
                          variant="destructive"
                          size="icon"
                          className="absolute top-2 right-2"
                          onClick={clearVideo}
                        >
                          <X className="w-4 h-4" />
                        </Button>
                      </div>
                    </CardContent>
                  </Card>

                  {/* Settings */}
                  <Card>
                    <CardHeader>
                      <CardTitle className="flex items-center gap-2">
                        <Sliders className="w-4 h-4" />
                        {isZh ? '设置' : 'Settings'}
                      </CardTitle>
                    </CardHeader>
                    <CardContent className="space-y-6">
                      <div className="space-y-3">
                        <Label>{isZh ? '风格强度' : 'Style Strength'}</Label>
                        <Slider
                          value={[strength]}
                          onValueChange={([v]) => setStrength(v)}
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

                      <Button
                        className="w-full"
                        size="lg"
                        onClick={handleTransfer}
                        disabled={isGenerating}
                      >
                        {isGenerating ? (
                          <>
                            <Loader2 className="w-5 h-5 mr-2 animate-spin" />
                            {isZh ? '处理中...' : 'Processing...'}
                          </>
                        ) : (
                          <>
                            <Wand2 className="w-5 h-5 mr-2" />
                            {isZh ? '应用风格' : 'Apply Style'}
                          </>
                        )}
                      </Button>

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

                {/* Style Selection */}
                <div className="lg:col-span-2">
                  <Card>
                    <CardHeader>
                      <CardTitle>{isZh ? '选择风格' : 'Select Style'}</CardTitle>
                      <CardDescription>
                        {isZh ? '选择要应用到视频的艺术风格' : 'Choose an artistic style to apply to your video'}
                      </CardDescription>
                    </CardHeader>
                    <CardContent>
                      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                        {stylePresets.map((style) => (
                          <motion.div
                            key={style.id}
                            whileHover={{ scale: 1.02 }}
                            whileTap={{ scale: 0.98 }}
                            onClick={() => setSelectedStyle(style.id)}
                            className={`cursor-pointer rounded-lg border overflow-hidden transition-all ${
                              selectedStyle === style.id
                                ? 'ring-2 ring-primary border-primary'
                                : 'hover:border-primary/50'
                            }`}
                          >
                            <div className={`aspect-square bg-gradient-to-br ${style.color}`}>
                              {style.preview && (
                                <img
                                  src={style.preview}
                                  alt={style.name}
                                  className="w-full h-full object-cover opacity-50"
                                />
                              )}
                            </div>
                            <div className="p-3">
                              <div className="font-medium text-sm">{style.name}</div>
                              <div className="text-xs text-muted-foreground mt-0.5">
                                {style.description}
                              </div>
                            </div>
                          </motion.div>
                        ))}
                      </div>
                    </CardContent>
                  </Card>
                </div>
              </div>
            )}
          </TabsContent>

          <TabsContent value="results" className="flex-1 p-6">
            {results.length === 0 ? (
              <div className="h-full flex flex-col items-center justify-center text-center">
                <Palette className="w-16 h-16 text-muted-foreground mb-4" />
                <h3 className="text-lg font-medium">
                  {isZh ? '暂无处理结果' : 'No results yet'}
                </h3>
                <p className="text-muted-foreground mb-4">
                  {isZh ? '上传视频并应用风格迁移' : 'Upload a video and apply style transfer'}
                </p>
                <Button onClick={() => setActiveTab('upload')}>
                  <Upload className="w-4 h-4 mr-2" />
                  {isZh ? '上传视频' : 'Upload Video'}
                </Button>
              </div>
            ) : (
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                <AnimatePresence>
                  {results.map((result, index) => {
                    const styleInfo = stylePresets.find(s => s.id === result.style);
                    return (
                      <motion.div
                        key={result.id}
                        initial={{ opacity: 0, scale: 0.9 }}
                        animate={{ opacity: 1, scale: 1 }}
                        exit={{ opacity: 0, scale: 0.9 }}
                        transition={{ delay: index * 0.1 }}
                      >
                        <Card className="overflow-hidden">
                          <div className="relative aspect-video bg-muted">
                            {result.thumbnail ? (
                              <img
                                src={result.thumbnail}
                                alt="Styled video"
                                className="w-full h-full object-cover"
                              />
                            ) : (
                              <div className="w-full h-full flex items-center justify-center">
                                <Play className="w-12 h-12 text-muted-foreground" />
                              </div>
                            )}
                          </div>
                          <CardContent className="p-4">
                            <div className="flex items-center justify-between mb-3">
                              <Badge
                                className={`bg-gradient-to-r ${styleInfo?.color || 'from-gray-400 to-gray-600'}`}
                              >
                                {styleInfo?.name || result.style}
                              </Badge>
                              <span className="text-xs text-muted-foreground">
                                {Math.round(result.strength * 100)}% {isZh ? '强度' : 'strength'}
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
                    );
                  })}
                </AnimatePresence>
              </div>
            )}
          </TabsContent>
        </Tabs>
      </div>
    </div>
  );
}

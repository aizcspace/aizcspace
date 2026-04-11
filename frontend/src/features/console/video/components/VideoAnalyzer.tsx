/**
 * 视频分析组件 - 内容识别、自动标注、情感分析
 */

import { useState, useEffect } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';
import { Badge } from '@/components/ui/badge';
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from '@/components/ui/tabs';
import {
  Brain,
  Eye,
  Smile,
  Tag,
  Film,
  Users,
  Clock,
  Play,
  Pause,
  Loader2,
  CheckCircle,
  AlertCircle,
  BarChart3,
  TrendingUp,
  MessageSquare,
  Scan,
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import { cn } from '@/lib/utils';
import { videoAnalysisApi } from '../services/videoApi';
import type {
  VideoFile,
  VideoAnalysisResult,
  SceneDetection,
  ObjectDetection,
  FaceDetection,
  TranscriptSegment,
  SentimentAnalysis,
} from '../types';

interface VideoAnalyzerProps {
  video?: VideoFile;
  className?: string;
}

export function VideoAnalyzer({ video, className }: VideoAnalyzerProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [activeTab, setActiveTab] = useState('overview');
  const [isAnalyzing, setIsAnalyzing] = useState(false);
  const [progress, setProgress] = useState(0);
  const [result, setResult] = useState<VideoAnalysisResult | null>(null);

  // 分析选项
  const [analysisOptions, setAnalysisOptions] = useState({
    scenes: true,
    objects: true,
    faces: true,
    transcript: true,
    sentiment: true,
  });

  // 开始分析
  const startAnalysis = async () => {
    if (!video) {
      toast({
        title: isZh ? '请先选择视频' : 'Please select a video first',
        variant: 'destructive',
      });
      return;
    }

    setIsAnalyzing(true);
    setProgress(0);
    setResult(null);

    try {
      const analysis = await videoAnalysisApi.analyze(video.id, analysisOptions);
      setResult(analysis);

      // 轮询进度
      const pollProgress = async () => {
        const status = await videoAnalysisApi.getProgress(analysis.id);
        setProgress(status.progress);

        if (status.status === 'completed') {
          const finalResult = await videoAnalysisApi.getResult(analysis.id);
          setResult(finalResult);
          setIsAnalyzing(false);
          toast({
            title: isZh ? '分析完成' : 'Analysis Complete',
            description: isZh ? '视频分析已成功完成' : 'Video analysis completed successfully',
          });
        } else if (status.status === 'failed') {
          setIsAnalyzing(false);
          toast({
            title: isZh ? '分析失败' : 'Analysis Failed',
            variant: 'destructive',
          });
        } else {
          setTimeout(pollProgress, 1000);
        }
      };

      pollProgress();
    } catch (error) {
      setIsAnalyzing(false);
      toast({
        title: isZh ? '分析失败' : 'Analysis Failed',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    }
  };

  // 生成自动标签
  const generateTags = async () => {
    if (!video) return;

    try {
      const result = await videoAnalysisApi.generateTags(video.id);
      toast({
        title: isZh ? '标签生成成功' : 'Tags Generated',
        description: result.tags.join(', '),
      });
    } catch (error) {
      toast({
        title: isZh ? '生成失败' : 'Generation Failed',
        variant: 'destructive',
      });
    }
  };

  // 提取关键帧
  const extractKeyframes = async () => {
    if (!video) return;

    try {
      const result = await videoAnalysisApi.extractKeyframes(video.id, 10);
      toast({
        title: isZh ? '关键帧提取成功' : 'Keyframes Extracted',
        description: `${isZh ? '已提取' : 'Extracted'} ${result.keyframes.length} ${isZh ? '个关键帧' : 'keyframes'}`,
      });
    } catch (error) {
      toast({
        title: isZh ? '提取失败' : 'Extraction Failed',
        variant: 'destructive',
      });
    }
  };

  // 格式化时间
  const formatTime = (seconds: number): string => {
    const mins = Math.floor(seconds / 60);
    const secs = Math.floor(seconds % 60);
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  // 获取情感颜色
  const getSentimentColor = (sentiment: string): string => {
    switch (sentiment) {
      case 'positive':
        return 'bg-green-500/20 text-green-400 border-green-500/50';
      case 'negative':
        return 'bg-red-500/20 text-red-400 border-red-500/50';
      default:
        return 'bg-gray-500/20 text-gray-400 border-gray-500/50';
    }
  };

  if (!video) {
    return (
      <div className={cn('flex items-center justify-center h-96 bg-slate-800/50 rounded-xl', className)}>
        <div className="text-center text-gray-500">
          <Brain className="w-16 h-16 mx-auto mb-4" />
          <p>{isZh ? '请先选择视频进行分析' : 'Please select a video to analyze'}</p>
        </div>
      </div>
    );
  }

  return (
    <div className={cn('space-y-6', className)}>
      {/* 分析控制面板 */}
      <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6">
        <div className="flex items-center justify-between mb-6">
          <div>
            <h3 className="text-lg font-medium text-white">{isZh ? 'AI视频分析' : 'AI Video Analysis'}</h3>
            <p className="text-sm text-gray-400">
              {isZh ? '使用AI分析视频内容、场景、物体和情感' : 'Use AI to analyze video content, scenes, objects, and sentiment'}
            </p>
          </div>
          <Button
            onClick={startAnalysis}
            disabled={isAnalyzing}
            className="bg-gradient-to-r from-pink-500 to-rose-500 hover:opacity-90"
          >
            {isAnalyzing ? (
              <>
                <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                {isZh ? '分析中...' : 'Analyzing...'} {progress}%
              </>
            ) : (
              <>
                <Brain className="w-4 h-4 mr-2" />
                {isZh ? '开始分析' : 'Start Analysis'}
              </>
            )}
          </Button>
        </div>

        {isAnalyzing && <Progress value={progress} className="h-2 mb-6" />}

        {/* 分析选项 */}
        <div className="grid grid-cols-5 gap-4">
          {[
            { key: 'scenes', label: isZh ? '场景检测' : 'Scene Detection', icon: <Film className="w-4 h-4" /> },
            { key: 'objects', label: isZh ? '物体识别' : 'Object Detection', icon: <Scan className="w-4 h-4" /> },
            { key: 'faces', label: isZh ? '人脸识别' : 'Face Detection', icon: <Users className="w-4 h-4" /> },
            { key: 'transcript', label: isZh ? '语音识别' : 'Speech Recognition', icon: <MessageSquare className="w-4 h-4" /> },
            { key: 'sentiment', label: isZh ? '情感分析' : 'Sentiment Analysis', icon: <Smile className="w-4 h-4" /> },
          ].map((option) => (
            <button
              key={option.key}
              onClick={() =>
                setAnalysisOptions((prev) => ({
                  ...prev,
                  [option.key]: !prev[option.key as keyof typeof prev],
                }))
              }
              disabled={isAnalyzing}
              className={cn(
                'p-4 rounded-xl border transition-all text-center',
                analysisOptions[option.key as keyof typeof analysisOptions]
                  ? 'border-pink-500 bg-pink-500/20 text-white'
                  : 'border-white/10 hover:border-white/30 text-gray-400'
              )}
            >
              <div className="flex justify-center mb-2">{option.icon}</div>
              <div className="text-sm">{option.label}</div>
            </button>
          ))}
        </div>
      </div>

      {/* 分析结果 */}
      {result && (
        <Tabs value={activeTab} onValueChange={setActiveTab}>
          <TabsList className="grid w-full grid-cols-5 bg-slate-800/50">
            <TabsTrigger value="overview" className="data-[state=active]:bg-pink-500">
              <BarChart3 className="w-4 h-4 mr-1" />
              {isZh ? '概览' : 'Overview'}
            </TabsTrigger>
            <TabsTrigger value="scenes" className="data-[state=active]:bg-pink-500">
              <Film className="w-4 h-4 mr-1" />
              {isZh ? '场景' : 'Scenes'}
            </TabsTrigger>
            <TabsTrigger value="objects" className="data-[state=active]:bg-pink-500">
              <Eye className="w-4 h-4 mr-1" />
              {isZh ? '物体' : 'Objects'}
            </TabsTrigger>
            <TabsTrigger value="transcript" className="data-[state=active]:bg-pink-500">
              <MessageSquare className="w-4 h-4 mr-1" />
              {isZh ? '字幕' : 'Transcript'}
            </TabsTrigger>
            <TabsTrigger value="sentiment" className="data-[state=active]:bg-pink-500">
              <TrendingUp className="w-4 h-4 mr-1" />
              {isZh ? '情感' : 'Sentiment'}
            </TabsTrigger>
          </TabsList>

          {/* 概览 */}
          <TabsContent value="overview" className="space-y-4">
            <div className="grid grid-cols-4 gap-4">
              <div className="bg-slate-800/50 border border-white/10 rounded-xl p-4">
                <div className="text-3xl font-bold text-white">{result.scenes.length}</div>
                <div className="text-sm text-gray-400">{isZh ? '检测场景' : 'Scenes Detected'}</div>
              </div>
              <div className="bg-slate-800/50 border border-white/10 rounded-xl p-4">
                <div className="text-3xl font-bold text-white">{result.objects.length}</div>
                <div className="text-sm text-gray-400">{isZh ? '识别物体' : 'Objects Detected'}</div>
              </div>
              <div className="bg-slate-800/50 border border-white/10 rounded-xl p-4">
                <div className="text-3xl font-bold text-white">{result.faces.length}</div>
                <div className="text-sm text-gray-400">{isZh ? '识别人脸' : 'Faces Detected'}</div>
              </div>
              <div className="bg-slate-800/50 border border-white/10 rounded-xl p-4">
                <div className="text-3xl font-bold text-white">{result.labels.length}</div>
                <div className="text-sm text-gray-400">{isZh ? '自动标签' : 'Auto Tags'}</div>
              </div>
            </div>

            <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6">
              <h4 className="text-sm font-medium text-white mb-4">{isZh ? '自动标签' : 'Auto Tags'}</h4>
              <div className="flex flex-wrap gap-2">
                {result.labels.map((label, index) => (
                  <Badge
                    key={index}
                    variant="secondary"
                    className="bg-pink-500/20 text-pink-400 border-pink-500/50"
                  >
                    <Tag className="w-3 h-3 mr-1" />
                    {label}
                  </Badge>
                ))}
              </div>
            </div>

            <div className="flex gap-4">
              <Button variant="outline" className="border-white/10" onClick={generateTags}>
                <Tag className="w-4 h-4 mr-2" />
                {isZh ? '重新生成标签' : 'Regenerate Tags'}
              </Button>
              <Button variant="outline" className="border-white/10" onClick={extractKeyframes}>
                <Film className="w-4 h-4 mr-2" />
                {isZh ? '提取关键帧' : 'Extract Keyframes'}
              </Button>
            </div>
          </TabsContent>

          {/* 场景 */}
          <TabsContent value="scenes" className="space-y-4">
            <div className="grid grid-cols-4 gap-4">
              {result.scenes.map((scene, index) => (
                <div
                  key={index}
                  className="bg-slate-800/50 border border-white/10 rounded-xl overflow-hidden"
                >
                  <div className="aspect-video bg-slate-900 flex items-center justify-center">
                    <img
                      src={scene.thumbnail}
                      alt={`Scene ${index + 1}`}
                      className="w-full h-full object-cover"
                    />
                  </div>
                  <div className="p-3">
                    <div className="flex items-center justify-between">
                      <span className="text-sm font-medium text-white">
                        {isZh ? '场景' : 'Scene'} {index + 1}
                      </span>
                      <Badge variant="outline" className="text-xs">
                        {Math.round(scene.confidence * 100)}%
                      </Badge>
                    </div>
                    <div className="text-xs text-gray-400 mt-1">
                      {formatTime(scene.startTime)} - {formatTime(scene.endTime)}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </TabsContent>

          {/* 物体 */}
          <TabsContent value="objects" className="space-y-4">
            <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6">
              <h4 className="text-sm font-medium text-white mb-4">{isZh ? '检测到的物体' : 'Detected Objects'}</h4>
              <div className="space-y-2">
                {result.objects.map((obj, index) => (
                  <div
                    key={index}
                    className="flex items-center justify-between p-3 bg-slate-900/50 rounded-lg"
                  >
                    <div className="flex items-center gap-3">
                      <Eye className="w-4 h-4 text-pink-400" />
                      <span className="text-white capitalize">{obj.label}</span>
                    </div>
                    <div className="flex items-center gap-4">
                      <Badge variant="outline">
                        {Math.round(obj.confidence * 100)}%
                      </Badge>
                      <span className="text-xs text-gray-400">
                        {formatTime(obj.timestamp)}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </TabsContent>

          {/* 字幕 */}
          <TabsContent value="transcript" className="space-y-4">
            {result.transcript ? (
              <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6">
                <h4 className="text-sm font-medium text-white mb-4">{isZh ? '语音识别结果' : 'Speech Recognition Results'}</h4>
                <div className="space-y-3">
                  {result.transcript.map((segment, index) => (
                    <div
                      key={index}
                      className="flex gap-4 p-3 bg-slate-900/50 rounded-lg"
                    >
                      <div className="text-xs text-gray-400 whitespace-nowrap">
                        {formatTime(segment.startTime)} - {formatTime(segment.endTime)}
                      </div>
                      <div className="flex-1">
                        <p className="text-white">{segment.text}</p>
                        {segment.speaker && (
                          <Badge variant="outline" className="mt-1 text-xs">
                            {segment.speaker}
                          </Badge>
                        )}
                      </div>
                      <Badge variant="outline" className="text-xs">
                        {Math.round(segment.confidence * 100)}%
                      </Badge>
                    </div>
                  ))}
                </div>
              </div>
            ) : (
              <div className="text-center py-12 text-gray-500">
                <MessageSquare className="w-12 h-12 mx-auto mb-2" />
                <p>{isZh ? '未检测到语音' : 'No speech detected'}</p>
              </div>
            )}
          </TabsContent>

          {/* 情感 */}
          <TabsContent value="sentiment" className="space-y-4">
            {result.sentiment ? (
              <>
                <div className="grid grid-cols-3 gap-4">
                  <div className="bg-slate-800/50 border border-white/10 rounded-xl p-4 text-center">
                    <div
                      className={cn(
                        'text-2xl font-bold mb-2',
                        result.sentiment.overall === 'positive'
                          ? 'text-green-400'
                          : result.sentiment.overall === 'negative'
                          ? 'text-red-400'
                          : 'text-gray-400'
                      )}
                    >
                      {result.sentiment.overall === 'positive'
                        ? isZh
                          ? '积极'
                          : 'Positive'
                        : result.sentiment.overall === 'negative'
                        ? isZh
                          ? '消极'
                          : 'Negative'
                        : isZh
                        ? '中性'
                        : 'Neutral'}
                    </div>
                    <div className="text-sm text-gray-400">{isZh ? '整体情感' : 'Overall Sentiment'}</div>
                  </div>
                  <div className="bg-slate-800/50 border border-white/10 rounded-xl p-4 text-center">
                    <div className="text-2xl font-bold text-white mb-2">
                      {Math.round(result.sentiment.score * 100)}%
                    </div>
                    <div className="text-sm text-gray-400">{isZh ? '情感分数' : 'Sentiment Score'}</div>
                  </div>
                  <div className="bg-slate-800/50 border border-white/10 rounded-xl p-4 text-center">
                    <div className="text-2xl font-bold text-white mb-2">
                      {result.sentiment.timeline.length}
                    </div>
                    <div className="text-sm text-gray-400">{isZh ? '情感变化点' : 'Sentiment Changes'}</div>
                  </div>
                </div>

                <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6">
                  <h4 className="text-sm font-medium text-white mb-4">{isZh ? '情感时间线' : 'Sentiment Timeline'}</h4>
                  <div className="space-y-2">
                    {result.sentiment.timeline.map((point, index) => (
                      <div
                        key={index}
                        className="flex items-center gap-4 p-3 bg-slate-900/50 rounded-lg"
                      >
                        <span className="text-xs text-gray-400 w-16">
                          {formatTime(point.timestamp)}
                        </span>
                        <div className="flex-1 h-2 bg-slate-700 rounded-full overflow-hidden">
                          <div
                            className={cn(
                              'h-full rounded-full',
                              point.sentiment === 'positive'
                                ? 'bg-green-500'
                                : point.sentiment === 'negative'
                                ? 'bg-red-500'
                                : 'bg-gray-500'
                            )}
                            style={{ width: `${point.score * 100}%` }}
                          />
                        </div>
                        <Badge
                          className={cn(
                            'text-xs',
                            point.sentiment === 'positive'
                              ? 'bg-green-500/20 text-green-400'
                              : point.sentiment === 'negative'
                              ? 'bg-red-500/20 text-red-400'
                              : 'bg-gray-500/20 text-gray-400'
                          )}
                        >
                          {point.sentiment === 'positive'
                            ? isZh
                              ? '积极'
                              : 'Positive'
                            : point.sentiment === 'negative'
                            ? isZh
                              ? '消极'
                              : 'Negative'
                            : isZh
                            ? '中性'
                            : 'Neutral'}
                        </Badge>
                      </div>
                    ))}
                  </div>
                </div>
              </>
            ) : (
              <div className="text-center py-12 text-gray-500">
                <Smile className="w-12 h-12 mx-auto mb-2" />
                <p>{isZh ? '未检测到情感数据' : 'No sentiment data detected'}</p>
              </div>
            )}
          </TabsContent>
        </Tabs>
      )}
    </div>
  );
}

export default VideoAnalyzer;

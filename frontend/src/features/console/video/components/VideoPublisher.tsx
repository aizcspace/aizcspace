/**
 * 视频发布分发组件 - 多平台发布、分享链接、权限控制
 */

import { useState, useCallback } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from '@/components/ui/tabs';
import {
  UploadCloud,
  Share2,
  Link,
  Globe,
  Lock,
  Eye,
  Youtube,
  Twitter,
  Facebook,
  Instagram,
  CheckCircle,
  Loader2,
  Copy,
  Calendar,
  Clock,
  Tag,
  Image,
  AlertCircle,
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import { cn } from '@/lib/utils';
import { videoPublishApi } from '../services/videoApi';
import type {
  VideoFile,
  PublishConfig,
  PublishPlatform,
  VisibilityType,
} from '../types';

// 支持的平台
const PLATFORMS: { id: string; name: string; icon: React.ReactNode; color: string }[] = [
  { id: 'youtube', name: 'YouTube', icon: <Youtube className="w-5 h-5" />, color: 'bg-red-600' },
  { id: 'twitter', name: 'Twitter/X', icon: <Twitter className="w-5 h-5" />, color: 'bg-black' },
  { id: 'facebook', name: 'Facebook', icon: <Facebook className="w-5 h-5" />, color: 'bg-blue-600' },
  { id: 'instagram', name: 'Instagram', icon: <Instagram className="w-5 h-5" />, color: 'bg-gradient-to-r from-purple-500 to-pink-500' },
  { id: 'tiktok', name: 'TikTok', icon: <span className="font-bold text-sm">TT</span>, color: 'bg-black' },
  { id: 'bilibili', name: '哔哩哔哩', icon: <span className="font-bold text-sm">B</span>, color: 'bg-pink-400' },
  { id: 'douyin', name: '抖音', icon: <span className="font-bold text-sm">抖</span>, color: 'bg-black' },
];

// 可见性选项
const VISIBILITY_OPTIONS: { value: VisibilityType; label: string; icon: React.ReactNode; description: string }[] = [
  {
    value: 'public',
    label: '公开',
    icon: <Globe className="w-4 h-4" />,
    description: '所有人都可以看到这个视频',
  },
  {
    value: 'unlisted',
    label: '不公开',
    icon: <Link className="w-4 h-4" />,
    description: '只有拥有链接的人才能看到',
  },
  {
    value: 'private',
    label: '私密',
    icon: <Lock className="w-4 h-4" />,
    description: '只有你可以看到这个视频',
  },
];

interface VideoPublisherProps {
  video?: VideoFile;
  onPublishComplete?: (result: { publishId: string; platforms: PublishPlatform[] }) => void;
  className?: string;
}

export function VideoPublisher({ video, onPublishComplete, className }: VideoPublisherProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [activeTab, setActiveTab] = useState('platforms');
  const [isPublishing, setIsPublishing] = useState(false);
  const [progress, setProgress] = useState(0);
  const [showShareDialog, setShowShareDialog] = useState(false);
  const [shareUrl, setShareUrl] = useState('');

  // 发布配置
  const [config, setConfig] = useState<PublishConfig>({
    title: video?.name || '',
    description: '',
    tags: [],
    visibility: 'public',
    platforms: PLATFORMS.map((p) => ({
      id: p.id,
      name: p.name,
      enabled: false,
    })),
    schedule: undefined,
    thumbnail: video?.thumbnail,
  });

  // 标签输入
  const [tagInput, setTagInput] = useState('');

  // 添加标签
  const addTag = () => {
    if (tagInput.trim() && !config.tags.includes(tagInput.trim())) {
      setConfig((prev) => ({
        ...prev,
        tags: [...prev.tags, tagInput.trim()],
      }));
      setTagInput('');
    }
  };

  // 删除标签
  const removeTag = (tag: string) => {
    setConfig((prev) => ({
      ...prev,
      tags: prev.tags.filter((t) => t !== tag),
    }));
  };

  // 切换平台
  const togglePlatform = (platformId: string) => {
    setConfig((prev) => ({
      ...prev,
      platforms: prev.platforms.map((p) =>
        p.id === platformId ? { ...p, enabled: !p.enabled } : p
      ),
    }));
  };

  // 开始发布
  const handlePublish = async () => {
    if (!video) {
      toast({
        title: isZh ? '请先选择视频' : 'Please select a video first',
        variant: 'destructive',
      });
      return;
    }

    if (!config.title.trim()) {
      toast({
        title: isZh ? '请输入标题' : 'Please enter a title',
        variant: 'destructive',
      });
      return;
    }

    const enabledPlatforms = config.platforms.filter((p) => p.enabled);
    if (enabledPlatforms.length === 0) {
      toast({
        title: isZh ? '请选择至少一个平台' : 'Please select at least one platform',
        variant: 'destructive',
      });
      return;
    }

    setIsPublishing(true);
    setProgress(0);

    try {
      const result = await videoPublishApi.publish(video.id, config);

      // 轮询发布状态
      const pollStatus = async () => {
        const status = await videoPublishApi.getStatus(result.publishId);
        const completedCount = status.platforms.filter(
          (p) => p.status === 'published' || p.status === 'failed'
        ).length;
        setProgress((completedCount / status.platforms.length) * 100);

        if (completedCount === status.platforms.length) {
          setIsPublishing(false);
          toast({
            title: isZh ? '发布完成' : 'Publish Complete',
            description: isZh ? '视频已成功发布到选定平台' : 'Video has been published to selected platforms',
          });
          onPublishComplete?.({
            publishId: result.publishId,
            platforms: status.platforms,
          });
        } else {
          setTimeout(pollStatus, 2000);
        }
      };

      pollStatus();
    } catch (error) {
      setIsPublishing(false);
      toast({
        title: isZh ? '发布失败' : 'Publish Failed',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    }
  };

  // 获取分享链接
  const getShareUrl = async () => {
    if (!video) return;

    try {
      const result = await videoPublishApi.getShareUrl(video.id);
      setShareUrl(result.url);
      setShowShareDialog(true);
    } catch (error) {
      toast({
        title: isZh ? '获取链接失败' : 'Failed to get link',
        variant: 'destructive',
      });
    }
  };

  // 复制到剪贴板
  const copyToClipboard = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      toast({
        title: isZh ? '已复制' : 'Copied',
        description: isZh ? '链接已复制到剪贴板' : 'Link copied to clipboard',
      });
    } catch (error) {
      toast({
        title: isZh ? '复制失败' : 'Copy Failed',
        variant: 'destructive',
      });
    }
  };

  if (!video) {
    return (
      <div className={cn('flex items-center justify-center h-96 bg-slate-800/50 rounded-xl', className)}>
        <div className="text-center text-gray-500">
          <UploadCloud className="w-16 h-16 mx-auto mb-4" />
          <p>{isZh ? '请先选择视频' : 'Please select a video first'}</p>
        </div>
      </div>
    );
  }

  return (
    <div className={cn('space-y-6', className)}>
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList className="grid w-full grid-cols-3 bg-slate-800/50">
          <TabsTrigger value="platforms" className="data-[state=active]:bg-pink-500">
            <UploadCloud className="w-4 h-4 mr-2" />
            {isZh ? '发布到平台' : 'Publish to Platforms'}
          </TabsTrigger>
          <TabsTrigger value="details" className="data-[state=active]:bg-pink-500">
            <Tag className="w-4 h-4 mr-2" />
            {isZh ? '视频详情' : 'Video Details'}
          </TabsTrigger>
          <TabsTrigger value="share" className="data-[state=active]:bg-pink-500">
            <Share2 className="w-4 h-4 mr-2" />
            {isZh ? '分享' : 'Share'}
          </TabsTrigger>
        </TabsList>

        {/* 平台发布 */}
        <TabsContent value="platforms" className="space-y-6">
          <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6">
            <h3 className="text-lg font-medium text-white mb-4">
              {isZh ? '选择发布平台' : 'Select Platforms'}
            </h3>
            <div className="grid grid-cols-2 gap-4">
              {PLATFORMS.map((platform) => {
                const isEnabled = config.platforms.find((p) => p.id === platform.id)?.enabled;
                return (
                  <button
                    key={platform.id}
                    onClick={() => togglePlatform(platform.id)}
                    className={cn(
                      'flex items-center gap-4 p-4 rounded-xl border transition-all',
                      isEnabled
                        ? 'border-pink-500 bg-pink-500/10'
                        : 'border-white/10 hover:border-white/30'
                    )}
                  >
                    <div
                      className={cn(
                        'w-10 h-10 rounded-lg flex items-center justify-center text-white',
                        platform.color
                      )}
                    >
                      {platform.icon}
                    </div>
                    <div className="flex-1 text-left">
                      <div className="font-medium text-white">{platform.name}</div>
                      <div className="text-xs text-gray-400">
                        {isEnabled
                          ? isZh
                            ? '已启用'
                            : 'Enabled'
                          : isZh
                          ? '点击启用'
                          : 'Click to enable'}
                      </div>
                    </div>
                    {isEnabled && <CheckCircle className="w-5 h-5 text-pink-400" />}
                  </button>
                );
              })}
            </div>
          </div>

          {/* 发布按钮 */}
          <Button
            onClick={handlePublish}
            disabled={isPublishing || config.platforms.filter((p) => p.enabled).length === 0}
            className="w-full bg-gradient-to-r from-pink-500 to-rose-500 hover:opacity-90 h-12"
          >
            {isPublishing ? (
              <>
                <Loader2 className="w-5 h-5 mr-2 animate-spin" />
                {isZh ? '发布中...' : 'Publishing...'} {Math.round(progress)}%
              </>
            ) : (
              <>
                <UploadCloud className="w-5 h-5 mr-2" />
                {isZh ? '发布视频' : 'Publish Video'}
              </>
            )}
          </Button>
        </TabsContent>

        {/* 视频详情 */}
        <TabsContent value="details" className="space-y-6">
          <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6 space-y-6">
            {/* 标题 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '视频标题' : 'Video Title'}
              </label>
              <Input
                value={config.title}
                onChange={(e) => setConfig((prev) => ({ ...prev, title: e.target.value }))}
                placeholder={isZh ? '输入视频标题...' : 'Enter video title...'}
                className="bg-slate-900 border-white/10 text-white"
              />
            </div>

            {/* 描述 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '视频描述' : 'Video Description'}
              </label>
              <Textarea
                value={config.description}
                onChange={(e) => setConfig((prev) => ({ ...prev, description: e.target.value }))}
                placeholder={isZh ? '输入视频描述...' : 'Enter video description...'}
                className="min-h-[120px] bg-slate-900 border-white/10 text-white"
              />
            </div>

            {/* 标签 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '标签' : 'Tags'}
              </label>
              <div className="flex gap-2">
                <Input
                  value={tagInput}
                  onChange={(e) => setTagInput(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && addTag()}
                  placeholder={isZh ? '添加标签...' : 'Add tags...'}
                  className="bg-slate-900 border-white/10 text-white"
                />
                <Button variant="outline" onClick={addTag} className="border-white/10">
                  <Tag className="w-4 h-4" />
                </Button>
              </div>
              <div className="flex flex-wrap gap-2">
                {config.tags.map((tag) => (
                  <Badge
                    key={tag}
                    variant="secondary"
                    className="bg-pink-500/20 text-pink-400 border-pink-500/50 cursor-pointer hover:bg-pink-500/30"
                    onClick={() => removeTag(tag)}
                  >
                    {tag}
                    <span className="ml-1">×</span>
                  </Badge>
                ))}
              </div>
            </div>

            {/* 可见性 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '可见性' : 'Visibility'}
              </label>
              <div className="space-y-2">
                {VISIBILITY_OPTIONS.map((option) => (
                  <button
                    key={option.value}
                    onClick={() => setConfig((prev) => ({ ...prev, visibility: option.value }))}
                    className={cn(
                      'w-full flex items-center gap-4 p-4 rounded-xl border transition-all',
                      config.visibility === option.value
                        ? 'border-pink-500 bg-pink-500/10'
                        : 'border-white/10 hover:border-white/30'
                    )}
                  >
                    <div className="text-gray-400">{option.icon}</div>
                    <div className="flex-1 text-left">
                      <div className="font-medium text-white">{option.label}</div>
                      <div className="text-xs text-gray-400">{option.description}</div>
                    </div>
                    {config.visibility === option.value && (
                      <CheckCircle className="w-5 h-5 text-pink-400" />
                    )}
                  </button>
                ))}
              </div>
            </div>

            {/* 缩略图 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '缩略图' : 'Thumbnail'}
              </label>
              <div className="flex items-center gap-4">
                <div className="w-40 aspect-video bg-slate-900 rounded-lg flex items-center justify-center">
                  {config.thumbnail ? (
                    <img
                      src={config.thumbnail}
                      alt="Thumbnail"
                      className="w-full h-full object-cover rounded-lg"
                    />
                  ) : (
                    <Image className="w-8 h-8 text-gray-500" />
                  )}
                </div>
                <div className="flex-1">
                  <Button variant="outline" className="border-white/10 w-full">
                    <Image className="w-4 h-4 mr-2" />
                    {isZh ? '上传缩略图' : 'Upload Thumbnail'}
                  </Button>
                </div>
              </div>
            </div>
          </div>
        </TabsContent>

        {/* 分享 */}
        <TabsContent value="share" className="space-y-6">
          <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6 space-y-6">
            <div>
              <h3 className="text-lg font-medium text-white mb-2">
                {isZh ? '分享链接' : 'Share Link'}
              </h3>
              <p className="text-sm text-gray-400">
                {isZh ? '生成分享链接，通过链接分享你的视频' : 'Generate a shareable link for your video'}
              </p>
            </div>

            <Button
              onClick={getShareUrl}
              className="w-full bg-gradient-to-r from-pink-500 to-rose-500 hover:opacity-90"
            >
              <Link className="w-4 h-4 mr-2" />
              {isZh ? '生成分享链接' : 'Generate Share Link'}
            </Button>

            <div className="border-t border-white/10 pt-6">
              <h4 className="text-sm font-medium text-white mb-4">
                {isZh ? '直接分享' : 'Direct Share'}
              </h4>
              <div className="grid grid-cols-4 gap-4">
                {['copy', 'email', 'twitter', 'facebook'].map((method) => (
                  <button
                    key={method}
                    className="p-4 rounded-xl border border-white/10 hover:border-white/30 hover:bg-white/5 transition-all"
                    onClick={() => {
                      toast({
                        title: isZh ? '分享' : 'Share',
                        description: `${method} ${isZh ? '分享功能' : 'sharing'}`,
                      });
                    }}
                  >
                    <Share2 className="w-6 h-6 mx-auto text-gray-400" />
                    <div className="text-xs text-gray-400 mt-2 capitalize">{method}</div>
                  </button>
                ))}
              </div>
            </div>

            <div className="border-t border-white/10 pt-6">
              <h4 className="text-sm font-medium text-white mb-4">
                {isZh ? '嵌入代码' : 'Embed Code'}
              </h4>
              <div className="bg-slate-900 rounded-lg p-4">
                <code className="text-xs text-gray-400 break-all">
                  {`<iframe src="${shareUrl || 'https://gaas-platform.com/embed/...'}" width="640" height="360" frameborder="0"></iframe>`}
                </code>
              </div>
              <Button
                variant="outline"
                className="mt-2 w-full border-white/10"
                onClick={() =>
                  copyToClipboard(
                    `<iframe src="${shareUrl || 'https://gaas-platform.com/embed/...'}" width="640" height="360" frameborder="0"></iframe>`
                  )
                }
              >
                <Copy className="w-4 h-4 mr-2" />
                {isZh ? '复制嵌入代码' : 'Copy Embed Code'}
              </Button>
            </div>
          </div>
        </TabsContent>
      </Tabs>

      {/* 分享链接对话框 */}
      <Dialog open={showShareDialog} onOpenChange={setShowShareDialog}>
        <DialogContent className="bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">
              {isZh ? '分享链接' : 'Share Link'}
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh ? '使用此链接分享你的视频' : 'Use this link to share your video'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4">
            <div className="flex gap-2">
              <Input
                value={shareUrl}
                readOnly
                className="bg-slate-800 border-white/10 text-white"
              />
              <Button
                variant="outline"
                className="border-white/10"
                onClick={() => copyToClipboard(shareUrl)}
              >
                <Copy className="w-4 h-4" />
              </Button>
            </div>
            <div className="flex gap-2">
              <Button
                className="flex-1 bg-gradient-to-r from-pink-500 to-rose-500"
                onClick={() => window.open(shareUrl, '_blank')}
              >
                <Eye className="w-4 h-4 mr-2" />
                {isZh ? '预览' : 'Preview'}
              </Button>
              <Button
                variant="outline"
                className="border-white/10"
                onClick={() => setShowShareDialog(false)}
              >
                {isZh ? '关闭' : 'Close'}
              </Button>
            </div>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

export default VideoPublisher;

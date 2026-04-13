/**
 * Video Detail Page
 * @module features/video/VideoDetail
 * @description 视频详情页面，展示项目详情、编辑、预览等功能
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import React, { useState, useRef } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  ArrowLeft,
  Play,
  Pause,
  Download,
  Share2,
  Edit3,
  Trash2,
  Film,
  Clock,
  Calendar,
  CheckCircle2,
  AlertCircle,
  MoreVertical,
  Copy,
  Settings,
  Maximize2,
  Volume2,
  VolumeX,
} from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Badge } from '../../components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/tabs';
import { Progress } from '../../components/ui/progress';
import { Skeleton } from '../../components/ui/skeleton';
import { Separator } from '../../components/ui/separator';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../../components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '../../components/ui/dropdown-menu';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '../../components/ui/tooltip';

import { SceneEditor } from './components/SceneEditor';
import { AssetLibrary } from './components/AssetLibrary';
import { RenderQueue } from './components/RenderQueue';

import {
  useVideoProject,
  useVideoProjectWithAssets,
  useUpdateVideoProject,
  useDeleteVideoProject,
  useStartRender,
  useCancelRender,
  projectStatusLabels,
  projectStatusColors,
  projectTypeLabels,
  formatDuration,
  formatFileSize,
} from './hooks/useVideoProjects';

import type { VideoProject, VideoScene, VideoAsset } from './types';

// ============================================
// 视频播放器组件
// ============================================
interface VideoPlayerProps {
  url?: string;
  thumbnailUrl?: string;
  title: string;
}

const VideoPlayer: React.FC<VideoPlayerProps> = ({ url, thumbnailUrl, title }) => {
  const videoRef = useRef<HTMLVideoElement>(null);
  const [isPlaying, setIsPlaying] = useState(false);
  const [isMuted, setIsMuted] = useState(false);
  const [progress, setProgress] = useState(0);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);

  const togglePlay = () => {
    if (videoRef.current) {
      if (isPlaying) {
        videoRef.current.pause();
      } else {
        videoRef.current.play();
      }
      setIsPlaying(!isPlaying);
    }
  };

  const toggleMute = () => {
    if (videoRef.current) {
      videoRef.current.muted = !isMuted;
      setIsMuted(!isMuted);
    }
  };

  const handleTimeUpdate = () => {
    if (videoRef.current) {
      setCurrentTime(videoRef.current.currentTime);
      setProgress((videoRef.current.currentTime / videoRef.current.duration) * 100);
    }
  };

  const handleLoadedMetadata = () => {
    if (videoRef.current) {
      setDuration(videoRef.current.duration);
    }
  };

  const handleSeek = (e: React.ChangeEvent<HTMLInputElement>) => {
    const time = (parseFloat(e.target.value) / 100) * duration;
    if (videoRef.current) {
      videoRef.current.currentTime = time;
      setProgress(parseFloat(e.target.value));
    }
  };

  if (!url) {
    return (
      <div className="aspect-video bg-muted rounded-lg flex items-center justify-center">
        {thumbnailUrl ? (
          <img
            src={thumbnailUrl}
            alt={title}
            className="w-full h-full object-cover rounded-lg"
          />
        ) : (
          <div className="text-center">
            <Film className="h-16 w-16 mx-auto text-muted-foreground/50 mb-4" />
            <p className="text-muted-foreground">视频尚未渲染完成</p>
          </div>
        )}
      </div>
    );
  }

  return (
    <div className="relative group">
      <video
        ref={videoRef}
        src={url}
        poster={thumbnailUrl}
        className="w-full aspect-video rounded-lg bg-black"
        onTimeUpdate={handleTimeUpdate}
        onLoadedMetadata={handleLoadedMetadata}
        onEnded={() => setIsPlaying(false)}
      />

      {/* 控制栏 */}
      <div className="absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/80 to-transparent p-4 opacity-0 group-hover:opacity-100 transition-opacity">
        <input
          type="range"
          min="0"
          max="100"
          value={progress}
          onChange={handleSeek}
          className="w-full h-1 bg-white/30 rounded-full appearance-none cursor-pointer mb-3"
        />

        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <Button
              variant="ghost"
              size="icon"
              className="text-white hover:bg-white/20"
              onClick={togglePlay}
            >
              {isPlaying ? (
                <Pause className="h-5 w-5" />
              ) : (
                <Play className="h-5 w-5" />
              )}
            </Button>

            <Button
              variant="ghost"
              size="icon"
              className="text-white hover:bg-white/20"
              onClick={toggleMute}
            >
              {isMuted ? (
                <VolumeX className="h-5 w-5" />
              ) : (
                <Volume2 className="h-5 w-5" />
              )}
            </Button>

            <span className="text-white text-sm">
              {formatDuration(currentTime)} / {formatDuration(duration)}
            </span>
          </div>

          <Button
            variant="ghost"
            size="icon"
            className="text-white hover:bg-white/20"
          >
            <Maximize2 className="h-5 w-5" />
          </Button>
        </div>
      </div>

      {/* 播放按钮（暂停时显示） */}
      {!isPlaying && (
        <div className="absolute inset-0 flex items-center justify-center">
          <Button
            size="icon"
            className="h-16 w-16 rounded-full bg-white/20 backdrop-blur-sm hover:bg-white/30"
            onClick={togglePlay}
          >
            <Play className="h-8 w-8 text-white ml-1" />
          </Button>
        </div>
      )}
    </div>
  );
};

// ============================================
// 项目信息卡片
// ============================================
interface ProjectInfoProps {
  project: VideoProject;
  onEdit: () => void;
}

const ProjectInfo: React.FC<ProjectInfoProps> = ({ project, onEdit }) => {
  const statusColor = projectStatusColors[project.status] || 'bg-gray-500';
  const statusLabel = projectStatusLabels[project.status] || project.status;
  const typeLabel = projectTypeLabels[project.type] || project.type;

  return (
    <Card>
      <CardHeader>
        <div className="flex items-start justify-between">
          <div>
            <div className="flex items-center gap-2 mb-2">
              <Badge className={`${statusColor} text-white`}>{statusLabel}</Badge>
              <Badge variant="outline">{typeLabel}</Badge>
            </div>
            <h1 className="text-2xl font-bold">{project.name}</h1>
            {project.description && (
              <p className="text-muted-foreground mt-1">{project.description}</p>
            )}
          </div>
          <Button variant="outline" size="sm" onClick={onEdit}>
            <Edit3 className="h-4 w-4 mr-2" />
            编辑
          </Button>
        </div>
      </CardHeader>

      <CardContent className="space-y-4">
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          <div>
            <p className="text-sm text-muted-foreground">创建时间</p>
            <p className="font-medium">
              {new Date(project.createdAt).toLocaleDateString('zh-CN')}
            </p>
          </div>
          <div>
            <p className="text-sm text-muted-foreground">更新时间</p>
            <p className="font-medium">
              {new Date(project.updatedAt).toLocaleDateString('zh-CN')}</p>
          </div>
          {project.duration && (
            <div>
              <p className="text-sm text-muted-foreground">时长</p>
              <p className="font-medium">{formatDuration(project.duration)}</p>
            </div>
          )}
          {project.resolution && (
            <div>
              <p className="text-sm text-muted-foreground">分辨率</p>
              <p className="font-medium">{project.resolution}</p>
            </div>
          )}
          {project.fileSize && (
            <div>
              <p className="text-sm text-muted-foreground">文件大小</p>
              <p className="font-medium">{formatFileSize(project.fileSize)}</p>
            </div>
          )}
        </div>

        {project.config && (
          <>
            <Separator />
            <div>
              <p className="text-sm text-muted-foreground mb-2">配置</p>
              <div className="flex flex-wrap gap-2">
                {project.config.resolution && (
                  <Badge variant="secondary">{project.config.resolution}</Badge>
                )}
                {project.config.fps && (
                  <Badge variant="secondary">{project.config.fps} FPS</Badge>
                )}
                {project.config.quality && (
                  <Badge variant="secondary">{project.config.quality}</Badge>
                )}
                {project.config.aspectRatio && (
                  <Badge variant="secondary">{project.config.aspectRatio}</Badge>
                )}
              </div>
            </div>
          </>
        )}
      </CardContent>
    </Card>
  );
};

// ============================================
// 主页面
// ============================================
const VideoDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigation = useNavigationAdapter();

  const [activeTab, setActiveTab] = useState('preview');
  const [showDeleteDialog, setShowDeleteDialog] = useState(false);
  const [showEditDialog, setShowEditDialog] = useState(false);

  // 数据获取
  const { data: project, isLoading: projectLoading } = useVideoProject(id || null);
  const { data: projectWithAssets, isLoading: assetsLoading } = useVideoProjectWithAssets(
    id || null
  );

  // Mutations
  const updateMutation = useUpdateVideoProject();
  const deleteMutation = useDeleteVideoProject();
  const startRenderMutation = useStartRender();
  const cancelRenderMutation = useCancelRender();

  const handleDelete = () => {
    if (project) {
      deleteMutation.mutate(project.id, {
        onSuccess: () => navigation.replace('/video'),
      });
    }
  };

  const handleUpdate = (data: Partial<VideoProject>) => {
    if (project) {
      updateMutation.mutate({ id: project.id, data });
      setShowEditDialog(false);
    }
  };

  if (projectLoading) {
    return (
      <div className="container mx-auto p-6 space-y-6">
        <Skeleton className="h-10 w-32" />
        <Skeleton className="aspect-video rounded-lg" />
        <Skeleton className="h-40 rounded-lg" />
      </div>
    );
  }

  if (!project) {
    return (
      <div className="container mx-auto p-6">
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-20">
            <AlertCircle className="h-16 w-16 text-destructive mb-4" />
            <h3 className="text-xl font-semibold">项目不存在</h3>
            <Button className="mt-4" onClick={() => navigation.replace('/video')}>
              返回列表
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.3 }}
      className="container mx-auto p-6 space-y-6"
    >
      {/* 返回按钮 */}
      <Button variant="ghost" onClick={() => navigation.push('/video')} className="-ml-4">
        <ArrowLeft className="h-4 w-4 mr-2" />
        返回列表
      </Button>

      {/* 项目信息 */}
      <ProjectInfo project={project} onEdit={() => setShowEditDialog(true)} />

      {/* 标签页 */}
      <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-6">
        <TabsList>
          <TabsTrigger value="preview">预览</TabsTrigger>
          <TabsTrigger value="scenes">场景</TabsTrigger>
          <TabsTrigger value="assets">素材</TabsTrigger>
          <TabsTrigger value="render">渲染</TabsTrigger>
        </TabsList>

        <TabsContent value="preview" className="space-y-6">
          <VideoPlayer
            url={project.outputUrl}
            thumbnailUrl={project.thumbnailUrl}
            title={project.name}
          />

          <div className="flex justify-center gap-4">
            {project.status === 'draft' && (
              <Button
                size="lg"
                onClick={() => startRenderMutation.mutate(project.id)}
                disabled={startRenderMutation.isPending}
              >
                <Play className="h-5 w-5 mr-2" />
                开始渲染
              </Button>
            )}

            {(project.status === 'rendering' || project.status === 'queued') && (
              <Button
                variant="outline"
                size="lg"
                onClick={() => cancelRenderMutation.mutate(project.id)}
                disabled={cancelRenderMutation.isPending}
              >
                取消渲染
              </Button>
            )}

            {project.outputUrl && (
              <>
                <Button variant="outline" size="lg" asChild>
                  <a href={project.outputUrl} download>
                    <Download className="h-5 w-5 mr-2" />
                    下载
                  </a>
                </Button>
                <Button variant="outline" size="lg">
                  <Share2 className="h-5 w-5 mr-2" />
                  分享
                </Button>
              </>
            )}

            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon">
                  <MoreVertical className="h-5 w-5" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent>
                <DropdownMenuItem onClick={() => setShowEditDialog(true)}>
                  <Edit3 className="h-4 w-4 mr-2" />
                  编辑项目
                </DropdownMenuItem>
                <DropdownMenuItem>
                  <Copy className="h-4 w-4 mr-2" />
                  复制项目
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem
                  className="text-destructive"
                  onClick={() => setShowDeleteDialog(true)}
                >
                  <Trash2 className="h-4 w-4 mr-2" />
                  删除项目
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </TabsContent>

        <TabsContent value="scenes">
          <SceneEditor
            scenes={projectWithAssets?.assets ? [] : []}
            assets={projectWithAssets?.assets || []}
            projectDuration={project.duration || 60}
            onScenesChange={(scenes) => console.log('Scenes:', scenes)}
          />
        </TabsContent>

        <TabsContent value="assets">
          <Card className="h-[600px]">
            <AssetLibrary
              assets={projectWithAssets?.assets || []}
              isLoading={assetsLoading}
              onUpload={(files) => console.log('Upload:', files)}
            />
          </Card>
        </TabsContent>

        <TabsContent value="render">
          <RenderQueue />
        </TabsContent>
      </Tabs>

      {/* 删除确认对话框 */}
      <Dialog open={showDeleteDialog} onOpenChange={setShowDeleteDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>确认删除</DialogTitle>
            <DialogDescription>
              确定要删除项目 "{project.name}" 吗？此操作无法撤销。
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowDeleteDialog(false)}>
              取消
            </Button>
            <Button variant="destructive" onClick={handleDelete}>
              删除
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </motion.div>
  );
};

export default VideoDetail;

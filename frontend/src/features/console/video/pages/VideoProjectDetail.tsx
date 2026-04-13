/**
 * 视频项目管理 - 项目详情
 */

import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  Video,
  ArrowLeft,
  Play,
  Pause,
  Edit,
  Download,
  Share2,
  Trash2,
  MoreVertical,
  Clock,
  Eye,
  Heart,
  MessageSquare,
  Sparkles,
  Wand2,
  Film,
  Upload,
  Settings,
  ChevronRight,
  Loader2,
  CheckCircle2,
  AlertCircle,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Progress } from '@/components/ui/progress';
import { motion } from 'framer-motion';
import { useVideoProjects, useVideoPlayer } from '../hooks';
import { videoProjectApi } from '../services/videoApi';
import { formatDuration, formatDate, formatFileSize } from '../utils';
import type { VideoProject, VideoStatus, VideoFile } from '../types';

const statusConfig: Record<VideoStatus, { label: string; color: string; icon: React.ReactNode }> = {
  editing: { label: '编辑中', color: 'bg-blue-500', icon: <Edit className="w-4 h-4" /> },
  processing: { label: '处理中', color: 'bg-yellow-500', icon: <Loader2 className="w-4 h-4 animate-spin" /> },
  completed: { label: '已完成', color: 'bg-green-500', icon: <CheckCircle2 className="w-4 h-4" /> },
  published: { label: '已发布', color: 'bg-purple-500', icon: <Eye className="w-4 h-4" /> },
  error: { label: '错误', color: 'bg-red-500', icon: <AlertCircle className="w-4 h-4" /> },
};

interface VideoVersion {
  id: string;
  name: string;
  resolution: string;
  format: string;
  size: number;
  createdAt: string;
  url: string;
}

export default function VideoProjectDetail() {
  const { id } = useParams<{ id: string }>();
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const navigation = useNavigationAdapter();
  const { deleteProject } = useVideoProjects();

  const [project, setProject] = useState<VideoProject | null>(null);
  const [videos, setVideos] = useState<VideoFile[]>([]);
  const [versions, setVersions] = useState<VideoVersion[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [activeTab, setActiveTab] = useState('overview');

  const { videoRef, isPlaying, currentTime, duration, togglePlay, seek } = useVideoPlayer();

  useEffect(() => {
    if (id) {
      loadProject();
    }
  }, [id]);

  const loadProject = async () => {
    setIsLoading(true);
    try {
      const projectData = await videoProjectApi.get(id!);
      setProject(projectData);

      // Load additional data
      // const videosData = await videoProjectApi.getVideos(id!);
      // setVideos(videosData);

      // Mock versions for now
      setVersions([
        {
          id: '1',
          name: 'Final Version',
          resolution: '1920x1080',
          format: 'MP4',
          size: 157286400,
          createdAt: '2026-03-22T10:30:00Z',
          url: '#',
        },
        {
          id: '2',
          name: 'Draft v2',
          resolution: '1920x1080',
          format: 'MP4',
          size: 142606336,
          createdAt: '2026-03-21T15:20:00Z',
          url: '#',
        },
      ]);
    } catch (error) {
      toast({
        title: isZh ? '加载失败' : 'Failed to load',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    } finally {
      setIsLoading(false);
    }
  };

  const handleDelete = async () => {
    if (!project) return;
    try {
      await deleteProject(project.id);
      navigation.replace('/console/video/projects');
    } catch (error) {
      // Error handled by hook
    }
  };

  const handleExport = () => {
    toast({
      title: isZh ? '开始导出' : 'Starting export',
      description: isZh ? '视频导出任务已创建' : 'Video export task created',
    });
  };

  const handlePublish = () => {
    navigation.push(`/console/video/projects/${id}/publish`);
  };

  if (isLoading) {
    return (
      <div className="h-full flex items-center justify-center">
        <Loader2 className="w-8 h-8 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (!project) {
    return (
      <div className="h-full flex flex-col items-center justify-center">
        <Video className="w-16 h-16 text-muted-foreground mb-4" />
        <h3 className="text-lg font-medium">
          {isZh ? '项目不存在' : 'Project not found'}
        </h3>
        <Button className="mt-4" onClick={() => navigation.replace('/console/video/projects')}>
          {isZh ? '返回项目列表' : 'Back to projects'}
        </Button>
      </div>
    );
  }

  const status = statusConfig[project.status];

  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between p-6 border-b">
        <div className="flex items-center gap-4">
          <Button variant="ghost" size="icon" onClick={() => navigation.replace('/console/video/projects')}>
            <ArrowLeft className="w-5 h-5" />
          </Button>
          <div>
            <div className="flex items-center gap-2">
              <h1 className="text-2xl font-bold">{project.name}</h1>
              <Badge className={`${status.color} text-white gap-1`}>
                {status.icon}
                {isZh ? status.label : project.status}
              </Badge>
            </div>
            <p className="text-muted-foreground text-sm">{project.description}</p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <Button variant="outline" onClick={handleExport}>
            <Download className="w-4 h-4 mr-2" />
            {isZh ? '导出' : 'Export'}
          </Button>
          <Button variant="outline" onClick={handlePublish}>
            <Share2 className="w-4 h-4 mr-2" />
            {isZh ? '发布' : 'Publish'}
          </Button>
          <Button onClick={() => navigation.push(`/console/video/projects/${id}/edit`)}>
            <Edit className="w-4 h-4 mr-2" />
            {isZh ? '编辑' : 'Edit'}
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="icon">
                <MoreVertical className="w-4 h-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem onClick={() => navigation.push(`/console/video/projects/${id}/settings`)}>
                <Settings className="w-4 h-4 mr-2" />
                {isZh ? '设置' : 'Settings'}
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                className="text-destructive"
                onClick={() => setDeleteDialogOpen(true)}
              >
                <Trash2 className="w-4 h-4 mr-2" />
                {isZh ? '删除' : 'Delete'}
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-auto">
        <Tabs value={activeTab} onValueChange={setActiveTab} className="h-full flex flex-col">
          <TabsList className="mx-6 mt-4">
            <TabsTrigger value="overview">{isZh ? '概览' : 'Overview'}</TabsTrigger>
            <TabsTrigger value="editor">{isZh ? '编辑器' : 'Editor'}</TabsTrigger>
            <TabsTrigger value="versions">{isZh ? '版本' : 'Versions'}</TabsTrigger>
            <TabsTrigger value="analytics">{isZh ? '分析' : 'Analytics'}</TabsTrigger>
            <TabsTrigger value="settings">{isZh ? '设置' : 'Settings'}</TabsTrigger>
          </TabsList>

          <TabsContent value="overview" className="flex-1 p-6">
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
              {/* Video Preview */}
              <div className="lg:col-span-2 space-y-6">
                <Card>
                  <CardContent className="p-0">
                    <div className="relative aspect-video bg-black rounded-t-lg overflow-hidden">
                      {project.thumbnail ? (
                        <img
                          src={project.thumbnail}
                          alt={project.name}
                          className="w-full h-full object-cover"
                        />
                      ) : (
                        <div className="w-full h-full flex items-center justify-center">
                          <Video className="w-16 h-16 text-muted-foreground" />
                        </div>
                      )}
                      <div className="absolute inset-0 flex items-center justify-center bg-black/30 opacity-0 hover:opacity-100 transition-opacity">
                        <Button size="lg" className="rounded-full" onClick={togglePlay}>
                          {isPlaying ? <Pause className="w-6 h-6" /> : <Play className="w-6 h-6" />}
                        </Button>
                      </div>
                    </div>
                    <div className="p-4">
                      <div className="flex items-center justify-between">
                        <div className="flex items-center gap-4 text-sm text-muted-foreground">
                          <span className="flex items-center gap-1">
                            <Clock className="w-4 h-4" />
                            {formatDuration(project.duration || 0)}
                          </span>
                          <span className="flex items-center gap-1">
                            <Eye className="w-4 h-4" />
                            {project.views || 0} {isZh ? '观看' : 'views'}
                          </span>
                          <span className="flex items-center gap-1">
                            <Heart className="w-4 h-4" />
                            {project.likes || 0} {isZh ? '喜欢' : 'likes'}
                          </span>
                        </div>
                        <span className="text-sm text-muted-foreground">
                          {isZh ? '更新于' : 'Updated'} {formatDate(project.updatedAt)}
                        </span>
                      </div>
                    </div>
                  </CardContent>
                </Card>

                {/* Quick Actions */}
                <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                  <Card className="cursor-pointer hover:shadow-md transition-all" onClick={() => navigation.push('ai-generate')}>
                    <CardContent className="p-4 flex flex-col items-center text-center">
                      <div className="w-12 h-12 rounded-full bg-purple-100 flex items-center justify-center mb-2">
                        <Wand2 className="w-6 h-6 text-purple-600" />
                      </div>
                      <h3 className="font-medium">{isZh ? 'AI生成' : 'AI Generate'}</h3>
                      <p className="text-xs text-muted-foreground">
                        {isZh ? '使用AI生成视频' : 'Generate with AI'}
                      </p>
                    </CardContent>
                  </Card>

                  <Card className="cursor-pointer hover:shadow-md transition-all" onClick={() => navigation.push('upload')}>
                    <CardContent className="p-4 flex flex-col items-center text-center">
                      <div className="w-12 h-12 rounded-full bg-blue-100 flex items-center justify-center mb-2">
                        <Upload className="w-6 h-6 text-blue-600" />
                      </div>
                      <h3 className="font-medium">{isZh ? '上传素材' : 'Upload'}</h3>
                      <p className="text-xs text-muted-foreground">
                        {isZh ? '添加视频素材' : 'Add video clips'}
                      </p>
                    </CardContent>
                  </Card>

                  <Card className="cursor-pointer hover:shadow-md transition-all" onClick={() => setActiveTab('editor')}>
                    <CardContent className="p-4 flex flex-col items-center text-center">
                      <div className="w-12 h-12 rounded-full bg-green-100 flex items-center justify-center mb-2">
                        <Film className="w-6 h-6 text-green-600" />
                      </div>
                      <h3 className="font-medium">{isZh ? '编辑视频' : 'Edit Video'}</h3>
                      <p className="text-xs text-muted-foreground">
                        {isZh ? '打开视频编辑器' : 'Open video editor'}
                      </p>
                    </CardContent>
                  </Card>

                  <Card className="cursor-pointer hover:shadow-md transition-all" onClick={handlePublish}>
                    <CardContent className="p-4 flex flex-col items-center text-center">
                      <div className="w-12 h-12 rounded-full bg-orange-100 flex items-center justify-center mb-2">
                        <Share2 className="w-6 h-6 text-orange-600" />
                      </div>
                      <h3 className="font-medium">{isZh ? '发布' : 'Publish'}</h3>
                      <p className="text-xs text-muted-foreground">
                        {isZh ? '发布到平台' : 'Publish to platforms'}
                      </p>
                    </CardContent>
                  </Card>
                </div>
              </div>

              {/* Sidebar Info */}
              <div className="space-y-6">
                <Card>
                  <CardHeader>
                    <CardTitle className="text-sm">{isZh ? '项目信息' : 'Project Info'}</CardTitle>
                  </CardHeader>
                  <CardContent className="space-y-4">
                    <div>
                      <label className="text-xs text-muted-foreground">{isZh ? '创建时间' : 'Created'}</label>
                      <p className="text-sm">{formatDate(project.createdAt)}</p>
                    </div>
                    <div>
                      <label className="text-xs text-muted-foreground">{isZh ? '更新时间' : 'Updated'}</label>
                      <p className="text-sm">{formatDate(project.updatedAt)}</p>
                    </div>
                    <div>
                      <label className="text-xs text-muted-foreground">{isZh ? '类别' : 'Category'}</label>
                      <p className="text-sm capitalize">{project.category || 'N/A'}</p>
                    </div>
                    {project.tags && project.tags.length > 0 && (
                      <div>
                        <label className="text-xs text-muted-foreground">{isZh ? '标签' : 'Tags'}</label>
                        <div className="flex flex-wrap gap-1 mt-1">
                          {project.tags.map((tag) => (
                            <Badge key={tag} variant="secondary" className="text-xs">
                              {tag}
                            </Badge>
                          ))}
                        </div>
                      </div>
                    )}
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader>
                    <CardTitle className="text-sm">{isZh ? '最近活动' : 'Recent Activity'}</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-3">
                      <div className="flex items-center gap-3 text-sm">
                        <div className="w-2 h-2 rounded-full bg-green-500" />
                        <span className="flex-1">{isZh ? '项目创建' : 'Project created'}</span>
                        <span className="text-xs text-muted-foreground">{formatDate(project.createdAt)}</span>
                      </div>
                      <div className="flex items-center gap-3 text-sm">
                        <div className="w-2 h-2 rounded-full bg-blue-500" />
                        <span className="flex-1">{isZh ? '视频上传' : 'Video uploaded'}</span>
                        <span className="text-xs text-muted-foreground">{formatDate(project.updatedAt)}</span>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              </div>
            </div>
          </TabsContent>

          <TabsContent value="editor" className="flex-1 p-6">
            <Card className="h-full">
              <CardContent className="p-6 flex flex-col items-center justify-center h-full">
                <Film className="w-16 h-16 text-muted-foreground mb-4" />
                <h3 className="text-lg font-medium mb-2">
                  {isZh ? '视频编辑器' : 'Video Editor'}
                </h3>
                <p className="text-muted-foreground mb-4">
                  {isZh ? '打开完整的视频编辑界面' : 'Open the full video editing interface'}
                </p>
                <Button onClick={() => navigation.push(`/console/video/projects/${id}/edit`)}>
                  {isZh ? '打开编辑器' : 'Open Editor'}
                  <ChevronRight className="w-4 h-4 ml-2" />
                </Button>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="versions" className="flex-1 p-6">
            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '版本历史' : 'Version History'}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  {versions.map((version, index) => (
                    <div
                      key={version.id}
                      className="flex items-center justify-between p-4 border rounded-lg hover:bg-muted/50 transition-colors"
                    >
                      <div className="flex items-center gap-4">
                        <div className="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center">
                          <Film className="w-5 h-5 text-primary" />
                        </div>
                        <div>
                          <h4 className="font-medium">{version.name}</h4>
                          <p className="text-sm text-muted-foreground">
                            {version.resolution} • {version.format} • {formatFileSize(version.size)}
                          </p>
                        </div>
                      </div>
                      <div className="flex items-center gap-4">
                        <span className="text-sm text-muted-foreground">
                          {formatDate(version.createdAt)}
                        </span>
                        <div className="flex gap-2">
                          <Button variant="outline" size="sm">
                            <Play className="w-4 h-4 mr-1" />
                            {isZh ? '预览' : 'Preview'}
                          </Button>
                          <Button variant="outline" size="sm">
                            <Download className="w-4 h-4 mr-1" />
                            {isZh ? '下载' : 'Download'}
                          </Button>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="analytics" className="flex-1 p-6">
            <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
              <Card>
                <CardContent className="p-4">
                  <div className="text-2xl font-bold">{project.views || 0}</div>
                  <div className="text-sm text-muted-foreground">{isZh ? '总观看' : 'Total Views'}</div>
                </CardContent>
              </Card>
              <Card>
                <CardContent className="p-4">
                  <div className="text-2xl font-bold">{project.likes || 0}</div>
                  <div className="text-sm text-muted-foreground">{isZh ? '喜欢' : 'Likes'}</div>
                </CardContent>
              </Card>
              <Card>
                <CardContent className="p-4">
                  <div className="text-2xl font-bold">0</div>
                  <div className="text-sm text-muted-foreground">{isZh ? '评论' : 'Comments'}</div>
                </CardContent>
              </Card>
              <Card>
                <CardContent className="p-4">
                  <div className="text-2xl font-bold">0%</div>
                  <div className="text-sm text-muted-foreground">{isZh ? '完成率' : 'Completion Rate'}</div>
                </CardContent>
              </Card>
            </div>

            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '观看趋势' : 'View Trends'}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="h-64 flex items-center justify-center text-muted-foreground">
                  {isZh ? '图表数据加载中...' : 'Chart data loading...'}
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="settings" className="flex-1 p-6">
            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '项目设置' : 'Project Settings'}</CardTitle>
              </CardHeader>
              <CardContent className="space-y-6">
                <div>
                  <h4 className="font-medium mb-2">{isZh ? '危险操作' : 'Danger Zone'}</h4>
                  <div className="border border-destructive/20 rounded-lg p-4">
                    <div className="flex items-center justify-between">
                      <div>
                        <h5 className="font-medium text-destructive">{isZh ? '删除项目' : 'Delete Project'}</h5>
                        <p className="text-sm text-muted-foreground">
                          {isZh ? '此操作无法撤销，所有数据将被永久删除' : 'This action cannot be undone. All data will be permanently deleted.'}
                        </p>
                      </div>
                      <Button variant="destructive" onClick={() => setDeleteDialogOpen(true)}>
                        <Trash2 className="w-4 h-4 mr-2" />
                        {isZh ? '删除' : 'Delete'}
                      </Button>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>

      {/* Delete Dialog */}
      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{isZh ? '确认删除' : 'Confirm Delete'}</DialogTitle>
            <DialogDescription>
              {isZh
                ? `确定要删除项目 "${project.name}" 吗？此操作无法撤销。`
                : `Are you sure you want to delete "${project.name}"? This action cannot be undone.`}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteDialogOpen(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button variant="destructive" onClick={handleDelete}>
              {isZh ? '删除' : 'Delete'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

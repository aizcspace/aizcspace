/**
 * Project Card Component
 * @module features/video/components/ProjectCard
 * @description 视频项目卡片组件，展示项目信息和操作按钮
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import React, { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Play,
  Pause,
  MoreVertical,
  Copy,
  Trash2,
  Edit3,
  Film,
  Image,
  Wand2,
  Palette,
  Clock,
  CheckCircle2,
  XCircle,
  AlertCircle,
} from 'lucide-react';

import { Card, CardContent, CardFooter } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Badge } from '../../../components/ui/badge';
import { Progress } from '../../../components/ui/progress';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '../../../components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../../../components/ui/dialog';

import type { VideoProject } from '../types';
import {
  projectStatusColors,
  projectStatusLabels,
  projectTypeLabels,
  formatDuration,
  formatFileSize,
} from '../hooks/useVideoProjects';

interface ProjectCardProps {
  project: VideoProject;
  onEdit?: (project: VideoProject) => void;
  onDelete?: (project: VideoProject) => void;
  onDuplicate?: (project: VideoProject) => void;
  onStartRender?: (project: VideoProject) => void;
  onCancelRender?: (project: VideoProject) => void;
  onClick?: (project: VideoProject) => void;
  isLoading?: boolean;
}

/**
 * 获取项目类型图标
 */
function getProjectTypeIcon(type: string) {
  switch (type) {
    case 'text_to_video':
      return <Film className="h-4 w-4" />;
    case 'image_to_video':
      return <Image className="h-4 w-4" />;
    case 'video_to_video':
      return <Wand2 className="h-4 w-4" />;
    case 'style_transfer':
      return <Palette className="h-4 w-4" />;
    default:
      return <Film className="h-4 w-4" />;
  }
}

/**
 * 获取状态图标
 */
function getStatusIcon(status: string) {
  switch (status) {
    case 'completed':
      return <CheckCircle2 className="h-4 w-4 text-green-500" />;
    case 'failed':
      return <XCircle className="h-4 w-4 text-red-500" />;
    case 'cancelled':
      return <AlertCircle className="h-4 w-4 text-gray-500" />;
    default:
      return null;
  }
}

export const ProjectCard: React.FC<ProjectCardProps> = ({
  project,
  onEdit,
  onDelete,
  onDuplicate,
  onStartRender,
  onCancelRender,
  onClick,
  isLoading = false,
}) => {
  const [showDeleteDialog, setShowDeleteDialog] = useState(false);

  const statusColor = projectStatusColors[project.status] || 'bg-gray-500';
  const statusLabel = projectStatusLabels[project.status] || project.status;
  const typeLabel = projectTypeLabels[project.type] || project.type;
  const typeIcon = getProjectTypeIcon(project.type);
  const statusIcon = getStatusIcon(project.status);

  const handleDelete = () => {
    onDelete?.(project);
    setShowDeleteDialog(false);
  };

  const isRendering = project.status === 'rendering';
  const isQueued = project.status === 'queued';
  const isDraft = project.status === 'draft';
  const isCompleted = project.status === 'completed';

  return (
    <>
      <motion.div
        whileHover={{ y: -4 }}
        transition={{ duration: 0.2 }}
        className="h-full"
      >
        <Card className="h-full flex flex-col overflow-hidden group cursor-pointer" onClick={() => onClick?.(project)}>
          {/* 缩略图区域 */}
          <div className="relative aspect-video bg-muted overflow-hidden">
            {project.thumbnailUrl ? (
              <img
                src={project.thumbnailUrl}
                alt={project.name}
                className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-105"
              />
            ) : (
              <div className="w-full h-full flex items-center justify-center bg-gradient-to-br from-muted to-muted/50">
                <Film className="h-12 w-12 text-muted-foreground/50" />
              </div>
            )}

            {/* 状态标签 */}
            <div className="absolute top-2 left-2">
              <Badge
                variant="secondary"
                className={`${statusColor} text-white border-0 flex items-center gap-1`}
              >
                {statusIcon}
                {statusLabel}
              </Badge>
            </div>

            {/* 类型标签 */}
            <div className="absolute top-2 right-2">
              <Badge variant="outline" className="bg-background/80 backdrop-blur-sm flex items-center gap-1">
                {typeIcon}
                {typeLabel}
              </Badge>
            </div>

            {/* 渲染进度条 */}
            {(isRendering || isQueued) && (
              <div className="absolute bottom-0 left-0 right-0 p-2 bg-gradient-to-t from-black/60 to-transparent">
                <Progress
                  value={isRendering ? 45 : 0}
                  className="h-1 bg-white/30"
                />
                <p className="text-xs text-white mt-1 text-center">
                  {isRendering ? '渲染中...' : '排队中...'}
                </p>
              </div>
            )}

            {/* 播放按钮（已完成时显示） */}
            {isCompleted && project.outputUrl && (
              <div className="absolute inset-0 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity bg-black/40">
                <Button
                  size="icon"
                  variant="secondary"
                  className="rounded-full h-12 w-12"
                  onClick={(e) => {
                    e.stopPropagation();
                    window.open(project.outputUrl, '_blank');
                  }}
                >
                  <Play className="h-5 w-5 ml-0.5" />
                </Button>
              </div>
            )}
          </div>

          {/* 内容区域 */}
          <CardContent className="flex-1 p-4">
            <h3 className="font-semibold text-lg line-clamp-1 mb-1" title={project.name}>
              {project.name}
            </h3>
            {project.description && (
              <p className="text-sm text-muted-foreground line-clamp-2 mb-3">
                {project.description}
              </p>
            )}

            {/* 元信息 */}
            <div className="flex flex-wrap gap-3 text-xs text-muted-foreground">
              {project.duration && (
                <div className="flex items-center gap-1">
                  <Clock className="h-3 w-3" />
                  {formatDuration(project.duration)}
                </div>
              )}
              {project.resolution && (
                <div className="flex items-center gap-1">
                  <Film className="h-3 w-3" />
                  {project.resolution}
                </div>
              )}
              {project.fileSize && (
                <div className="flex items-center gap-1">
                  <Film className="h-3 w-3" />
                  {formatFileSize(project.fileSize)}
                </div>
              )}
            </div>
          </CardContent>

          {/* 操作按钮 */}
          <CardFooter className="p-4 pt-0 flex justify-between items-center">
            <div className="text-xs text-muted-foreground">
              {new Date(project.createdAt).toLocaleDateString('zh-CN')}
            </div>

            <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
              {/* 渲染控制按钮 */}
              {isDraft && (
                <Button
                  size="sm"
                  variant="default"
                  disabled={isLoading}
                  onClick={() => onStartRender?.(project)}
                >
                  <Play className="h-3 w-3 mr-1" />
                  渲染
                </Button>
              )}

              {(isRendering || isQueued) && (
                <Button
                  size="sm"
                  variant="outline"
                  disabled={isLoading}
                  onClick={() => onCancelRender?.(project)}
                >
                  <Pause className="h-3 w-3 mr-1" />
                  取消
                </Button>
              )}

              {/* 更多操作 */}
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" size="icon" className="h-8 w-8">
                    <MoreVertical className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onClick={() => onEdit?.(project)}>
                    <Edit3 className="h-4 w-4 mr-2" />
                    编辑
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={() => onDuplicate?.(project)}>
                    <Copy className="h-4 w-4 mr-2" />
                    复制
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem
                    className="text-destructive focus:text-destructive"
                    onClick={() => setShowDeleteDialog(true)}
                  >
                    <Trash2 className="h-4 w-4 mr-2" />
                    删除
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </CardFooter>
        </Card>
      </motion.div>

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
    </>
  );
};

export default ProjectCard;

/**
 * Video Upload Page
 * @module features/video/VideoUpload
 * @description 视频上传页面，支持上传视频文件并创建新项目
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import React, { useState, useRef, useCallback } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Upload,
  Film,
  X,
  Check,
  AlertCircle,
  FileVideo,
  FileAudio,
  FileImage,
  ArrowLeft,
  Loader2,
  Settings,
  Trash2,
} from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Textarea } from '../../components/ui/textarea';
import { Badge } from '../../components/ui/badge';
import { Progress } from '../../components/ui/progress';
import { Alert, AlertDescription } from '../../components/ui/alert';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../components/ui/select';
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from '../../components/ui/accordion';

import { useCreateVideoProject } from './hooks/useVideoProjects';
import { videoApi } from './services/videoApi';
import type { VideoProjectType, VideoProjectConfig } from './types';

// ============================================
// 文件类型图标
// ============================================
const getFileIcon = (type: string) => {
  if (type.startsWith('video/')) return FileVideo;
  if (type.startsWith('audio/')) return FileAudio;
  if (type.startsWith('image/')) return FileImage;
  return Film;
};

// ============================================
// 格式化文件大小
// ============================================
const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
};

// ============================================
// 上传文件项组件
// ============================================
interface UploadFileItemProps {
  file: File;
  progress: number;
  status: 'pending' | 'uploading' | 'success' | 'error';
  error?: string;
  onRemove: () => void;
}

const UploadFileItem: React.FC<UploadFileItemProps> = ({
  file,
  progress,
  status,
  error,
  onRemove,
}) => {
  const Icon = getFileIcon(file.type);

  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -20 }}
      className="flex items-center gap-4 p-4 border rounded-lg bg-muted/50"
    >
      <div className="p-2 bg-primary/10 rounded-lg">
        <Icon className="h-6 w-6 text-primary" />
      </div>

      <div className="flex-1 min-w-0">
        <p className="font-medium truncate">{file.name}</p>
        <p className="text-sm text-muted-foreground">
          {formatFileSize(file.size)}
        </p>

        {status === 'uploading' && (
          <div className="mt-2">
            <Progress value={progress} className="h-2" />
            <p className="text-xs text-muted-foreground mt-1">
              {progress}%
            </p>
          </div>
        )}

        {status === 'error' && error && (
          <p className="text-sm text-destructive mt-1">{error}</p>
        )}
      </div>

      <div className="flex items-center gap-2">
        {status === 'success' && (
          <Badge variant="default" className="bg-green-500">
            <Check className="h-3 w-3 mr-1" />
            完成
          </Badge>
        )}
        {status === 'error' && (
          <Badge variant="destructive">
            <AlertCircle className="h-3 w-3 mr-1" />
            失败
          </Badge>
        )}
        <Button
          variant="ghost"
          size="icon"
          className="h-8 w-8"
          onClick={onRemove}
          disabled={status === 'uploading'}
        >
          <Trash2 className="h-4 w-4" />
        </Button>
      </div>
    </motion.div>
  );
};

// ============================================
// 主页面
// ============================================
const VideoUpload: React.FC = () => {
  const navigation = useNavigationAdapter();
  const fileInputRef = useRef<HTMLInputElement>(null);

  // 状态
  const [files, setFiles] = useState<File[]>([]);
  const [uploadProgress, setUploadProgress] = useState<Record<string, number>>({});
  const [uploadStatus, setUploadStatus] = useState<Record<string, 'pending' | 'uploading' | 'success' | 'error'>>({});
  const [uploadErrors, setUploadErrors] = useState<Record<string, string>>({});
  const [isDragging, setIsDragging] = useState(false);

  // 项目信息
  const [projectName, setProjectName] = useState('');
  const [projectDescription, setProjectDescription] = useState('');
  const [projectType, setProjectType] = useState<VideoProjectType>('video_to_video');
  const [config, setConfig] = useState<VideoProjectConfig>({
    resolution: '1080p',
    fps: 30,
    quality: 'high',
  });

  // Mutations
  const createProjectMutation = useCreateVideoProject();

  // 文件选择处理
  const handleFileSelect = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    const selectedFiles = Array.from(e.target.files || []);
    if (selectedFiles.length > 0) {
      setFiles((prev) => [...prev, ...selectedFiles]);
      selectedFiles.forEach((file) => {
        setUploadProgress((prev) => ({ ...prev, [file.name]: 0 }));
        setUploadStatus((prev) => ({ ...prev, [file.name]: 'pending' }));
      });
    }
  }, []);

  // 拖拽处理
  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(true);
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
  }, []);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    const droppedFiles = Array.from(e.dataTransfer.files);
    if (droppedFiles.length > 0) {
      setFiles((prev) => [...prev, ...droppedFiles]);
      droppedFiles.forEach((file) => {
        setUploadProgress((prev) => ({ ...prev, [file.name]: 0 }));
        setUploadStatus((prev) => ({ ...prev, [file.name]: 'pending' }));
      });
    }
  }, []);

  // 移除文件
  const handleRemoveFile = useCallback((fileName: string) => {
    setFiles((prev) => prev.filter((f) => f.name !== fileName));
    setUploadProgress((prev) => {
      const newProgress = { ...prev };
      delete newProgress[fileName];
      return newProgress;
    });
    setUploadStatus((prev) => {
      const newStatus = { ...prev };
      delete newStatus[fileName];
      return newStatus;
    });
  }, []);

  // 上传处理
  const handleUpload = async () => {
    if (files.length === 0 || !projectName) return;

    // 先创建项目
    try {
      const project = await createProjectMutation.mutateAsync({
        name: projectName,
        description: projectDescription,
        type: projectType,
        config,
      });

      // 上传文件
      for (const file of files) {
        setUploadStatus((prev) => ({ ...prev, [file.name]: 'uploading' }));

        try {
          // 模拟上传进度
          for (let i = 0; i <= 100; i += 10) {
            await new Promise((resolve) => setTimeout(resolve, 200));
            setUploadProgress((prev) => ({ ...prev, [file.name]: i }));
          }

          // 实际项目中调用API上传
          // await videoApi.uploadAsset(file, file.name);

          setUploadStatus((prev) => ({ ...prev, [file.name]: 'success' }));
        } catch (error) {
          setUploadStatus((prev) => ({ ...prev, [file.name]: 'error' }));
          setUploadErrors((prev) => ({
            ...prev,
            [file.name]: '上传失败，请重试',
          }));
        }
      }

      // 导航到项目详情
      setTimeout(() => {
        navigation.replace(`/video/${project.id}`);
      }, 1000);
    } catch (error) {
      console.error('Failed to create project:', error);
    }
  };

  const isUploading = Object.values(uploadStatus).some((s) => s === 'uploading');
  const canUpload = files.length > 0 && projectName && !isUploading;

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.3 }}
      className="container mx-auto p-6 max-w-4xl"
    >
      {/* 返回按钮 */}
      <Button variant="ghost" onClick={() => navigation.push('/video')} className="-ml-4 mb-6">
        <ArrowLeft className="h-4 w-4 mr-2" />
        返回列表
      </Button>

      <div className="space-y-6">
        {/* 标题 */}
        <div>
          <h1 className="text-3xl font-bold flex items-center gap-3">
            <Upload className="h-8 w-8 text-primary" />
            上传视频
          </h1>
          <p className="text-muted-foreground mt-1">
            上传视频文件并创建新项目
          </p>
        </div>

        {/* 上传区域 */}
        <Card>
          <CardContent className="p-6">
            <div
              className={`border-2 border-dashed rounded-lg p-12 text-center transition-colors cursor-pointer ${
                isDragging
                  ? 'border-primary bg-primary/5'
                  : 'border-muted-foreground/25 hover:border-primary/50'
              }`}
              onClick={() => fileInputRef.current?.click()}
              onDragOver={handleDragOver}
              onDragLeave={handleDragLeave}
              onDrop={handleDrop}
            >
              <div className="w-16 h-16 mx-auto mb-4 rounded-full bg-primary/10 flex items-center justify-center">
                <Upload className="h-8 w-8 text-primary" />
              </div>
              <h3 className="text-lg font-medium mb-2">点击或拖拽文件到此处</h3>
              <p className="text-sm text-muted-foreground mb-4">
                支持 MP4, MOV, AVI, MKV 等视频格式
              </p>
              <Button variant="outline" type="button">
                选择文件
              </Button>
              <input
                ref={fileInputRef}
                type="file"
                multiple
                accept="video/*,audio/*,image/*"
                className="hidden"
                onChange={handleFileSelect}
              />
            </div>

            {/* 文件列表 */}
            <AnimatePresence>
              {files.length > 0 && (
                <motion.div
                  initial={{ opacity: 0, height: 0 }}
                  animate={{ opacity: 1, height: 'auto' }}
                  exit={{ opacity: 0, height: 0 }}
                  className="mt-6 space-y-3"
                >
                  {files.map((file) => (
                    <UploadFileItem
                      key={file.name}
                      file={file}
                      progress={uploadProgress[file.name] || 0}
                      status={uploadStatus[file.name] || 'pending'}
                      error={uploadErrors[file.name]}
                      onRemove={() => handleRemoveFile(file.name)}
                    />
                  ))}
                </motion.div>
              )}
            </AnimatePresence>
          </CardContent>
        </Card>

        {/* 项目信息 */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Settings className="h-5 w-5" />
              项目设置
            </CardTitle>
            <CardDescription>配置新项目的基本信息</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <label className="text-sm font-medium">
                项目名称 <span className="text-destructive">*</span>
              </label>
              <Input
                placeholder="输入项目名称"
                value={projectName}
                onChange={(e) => setProjectName(e.target.value)}
                required
              />
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium">项目描述</label>
              <Textarea
                placeholder="输入项目描述（可选）"
                value={projectDescription}
                onChange={(e) => setProjectDescription(e.target.value)}
                rows={3}
              />
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium">项目类型</label>
              <Select
                value={projectType}
                onValueChange={(v) => setProjectType(v as VideoProjectType)}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="video_to_video">视频转换</SelectItem>
                  <SelectItem value="text_to_video">文生视频</SelectItem>
                  <SelectItem value="image_to_video">图生视频</SelectItem>
                  <SelectItem value="style_transfer">风格迁移</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <Accordion type="single" collapsible>
              <AccordionItem value="config">
                <AccordionTrigger>高级配置</AccordionTrigger>
                <AccordionContent className="space-y-4">
                  <div className="space-y-2">
                    <label className="text-sm font-medium">分辨率</label>
                    <Select
                      value={config.resolution}
                      onValueChange={(v) =>
                        setConfig((prev) => ({ ...prev, resolution: v as any }))
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="720p">720p HD</SelectItem>
                        <SelectItem value="1080p">1080p Full HD</SelectItem>
                        <SelectItem value="2k">2K</SelectItem>
                        <SelectItem value="4k">4K UHD</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>

                  <div className="space-y-2">
                    <label className="text-sm font-medium">帧率</label>
                    <Select
                      value={String(config.fps)}
                      onValueChange={(v) =>
                        setConfig((prev) => ({ ...prev, fps: parseInt(v) }))
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="24">24 FPS</SelectItem>
                        <SelectItem value="30">30 FPS</SelectItem>
                        <SelectItem value="60">60 FPS</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>

                  <div className="space-y-2">
                    <label className="text-sm font-medium">质量</label>
                    <Select
                      value={config.quality}
                      onValueChange={(v) =>
                        setConfig((prev) => ({ ...prev, quality: v as any }))
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="low">低（快速）</SelectItem>
                        <SelectItem value="medium">中（平衡）</SelectItem>
                        <SelectItem value="high">高（质量优先）</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </AccordionContent>
              </AccordionItem>
            </Accordion>
          </CardContent>
        </Card>

        {/* 操作按钮 */}
        <div className="flex justify-end gap-4">
          <Button variant="outline" onClick={() => navigation.push('/video')}>
            取消
          </Button>
          <Button
            onClick={handleUpload}
            disabled={!canUpload}
            size="lg"
          >
            {createProjectMutation.isPending || isUploading ? (
              <>
                <Loader2 className="h-5 w-5 mr-2 animate-spin" />
                处理中...
              </>
            ) : (
              <>
                <Upload className="h-5 w-5 mr-2" />
                创建项目
              </>
            )}
          </Button>
        </div>
      </div>
    </motion.div>
  );
};

export default VideoUpload;

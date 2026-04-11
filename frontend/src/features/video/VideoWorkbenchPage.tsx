/**
 * Video Workbench Page
 * @module features/video/VideoWorkbenchPage
 * @description 视频工作台主页面，整合所有视频相关功能
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import React, { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Film,
  Wand2,
  Library,
  ListVideo,
  Layers,
  Plus,
  Search,
  Filter,
  Grid3X3,
  List,
  Settings,
} from 'lucide-react';

import { Card, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../../components/ui/tabs';
import { Skeleton } from '../../components/ui/skeleton';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../../components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../components/ui/select';

// Components
import { ProjectCard } from './components/ProjectCard';
import { AssetLibrary } from './components/AssetLibrary';
import { AIGenerationPanel } from './components/AIGenerationPanel';
import { RenderQueue } from './components/RenderQueue';
import { SceneEditor } from './components/SceneEditor';

// Hooks
import {
  useVideoProjects,
  useCreateVideoProject,
  useDeleteVideoProject,
  useDuplicateVideoProject,
  useStartRender,
  useCancelRender,
  useVideoProjectFilters,
  projectStatusLabels,
  projectTypeLabels,
} from './hooks/useVideoProjects';

import { useAIGenerations } from './hooks/useAIGeneration';
import { useAssets } from './hooks/useAssets';
import { useScenes } from './hooks/useScenes';
import { useRenderTasks } from './hooks/useRenderTasks';

import type { VideoProject, VideoAsset, VideoScene, VideoProjectType } from './types';

// ============================================
// 页面头部组件
// ============================================
const PageHeader: React.FC = () => (
  <div className="flex items-center justify-between mb-6">
    <div>
      <h1 className="text-3xl font-bold flex items-center gap-3">
        <Film className="h-8 w-8 text-primary" />
        视频工作台
      </h1>
      <p className="text-muted-foreground mt-1">
        创建、编辑和管理您的视频项目
      </p>
    </div>
    <div className="flex items-center gap-3">
      <Button variant="outline">
        <Settings className="h-4 w-4 mr-2" />
        设置
      </Button>
    </div>
  </div>
);

// ============================================
// 项目列表视图
// ============================================
interface ProjectListViewProps {
  onCreateProject: () => void;
}

const ProjectListView: React.FC<ProjectListViewProps> = ({ onCreateProject }) => {
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const {
    filters,
    searchQuery,
    setSearchQuery,
    statusFilter,
    setStatusFilter,
    typeFilter,
    setTypeFilter,
    updateFilters,
    resetFilters,
  } = useVideoProjectFilters();

  const { projects, isLoading } = useVideoProjects({ filters });
  const createMutation = useCreateVideoProject();
  const deleteMutation = useDeleteVideoProject();
  const duplicateMutation = useDuplicateVideoProject();
  const startRenderMutation = useStartRender();
  const cancelRenderMutation = useCancelRender();

  const handleSearch = (e: React.ChangeEvent<HTMLInputElement>) => {
    setSearchQuery(e.target.value);
    updateFilters();
  };

  return (
    <div className="space-y-6">
      {/* 工具栏 */}
      <div className="flex flex-col sm:flex-row gap-4 items-start sm:items-center justify-between">
        <div className="flex items-center gap-3 flex-1 w-full sm:w-auto">
          <div className="relative flex-1 max-w-md">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder="搜索项目..."
              value={searchQuery}
              onChange={handleSearch}
              className="pl-9"
            />
          </div>

          <Select value={statusFilter || 'all'} onValueChange={(v) => {
            setStatusFilter(v === 'all' ? undefined : v as any);
            updateFilters();
          }}>
            <SelectTrigger className="w-[140px]">
              <SelectValue placeholder="状态" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部状态</SelectItem>
              {Object.entries(projectStatusLabels).map(([value, label]) => (
                <SelectItem key={value} value={value}>{label}</SelectItem>
              ))}
            </SelectContent>
          </Select>

          <Select value={typeFilter || 'all'} onValueChange={(v) => {
            setTypeFilter(v === 'all' ? undefined : v as any);
            updateFilters();
          }}>
            <SelectTrigger className="w-[140px]">
              <SelectValue placeholder="类型" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部类型</SelectItem>
              {Object.entries(projectTypeLabels).map(([value, label]) => (
                <SelectItem key={value} value={value}>{label}</SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <div className="flex items-center gap-3">
          <div className="flex items-center border rounded-md">
            <Button
              variant={viewMode === 'grid' ? 'secondary' : 'ghost'}
              size="icon"
              className="h-9 w-9 rounded-none rounded-l-md"
              onClick={() => setViewMode('grid')}
            >
              <Grid3X3 className="h-4 w-4" />
            </Button>
            <Button
              variant={viewMode === 'list' ? 'secondary' : 'ghost'}
              size="icon"
              className="h-9 w-9 rounded-none rounded-r-md"
              onClick={() => setViewMode('list')}
            >
              <List className="h-4 w-4" />
            </Button>
          </div>

          <Button onClick={onCreateProject}>
            <Plus className="h-4 w-4 mr-2" />
            新建项目
          </Button>
        </div>
      </div>

      {/* 项目网格 */}
      {isLoading ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
          {Array.from({ length: 8 }).map((_, i) => (
            <Skeleton key={i} className="aspect-[4/3]" />
          ))}
        </div>
      ) : projects.length === 0 ? (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-16">
            <Film className="h-16 w-16 text-muted-foreground/50 mb-4" />
            <h3 className="text-lg font-medium">暂无项目</h3>
            <p className="text-muted-foreground mt-1 mb-4">
              创建您的第一个视频项目
            </p>
            <Button onClick={onCreateProject}>
              <Plus className="h-4 w-4 mr-2" />
              新建项目
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className={`grid gap-6 ${
          viewMode === 'grid'
            ? 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4'
            : 'grid-cols-1'
        }`}>
          {projects.map((project) => (
            <ProjectCard
              key={project.id}
              project={project}
              isLoading={
                deleteMutation.isPending ||
                duplicateMutation.isPending ||
                startRenderMutation.isPending ||
                cancelRenderMutation.isPending
              }
              onEdit={(p) => console.log('Edit:', p)}
              onDelete={(p) => deleteMutation.mutate(p.id)}
              onDuplicate={(p) => duplicateMutation.mutate(p.id)}
              onStartRender={(p) => startRenderMutation.mutate(p.id)}
              onCancelRender={(p) => cancelRenderMutation.mutate(p.id)}
            />
          ))}
        </div>
      )}
    </div>
  );
};

// ============================================
// 新建项目对话框
// ============================================
interface CreateProjectDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onCreate: (data: { name: string; type: VideoProjectType; description?: string }) => void;
  isLoading?: boolean;
}

const CreateProjectDialog: React.FC<CreateProjectDialogProps> = ({
  open,
  onOpenChange,
  onCreate,
  isLoading,
}) => {
  const [name, setName] = useState('');
  const [type, setType] = useState<VideoProjectType>('text_to_video');
  const [description, setDescription] = useState('');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onCreate({ name, type, description });
    setName('');
    setDescription('');
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>新建视频项目</DialogTitle>
            <DialogDescription>
              创建一个新的视频项目
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <label className="text-sm font-medium">项目名称</label>
              <Input
                placeholder="输入项目名称"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium">项目类型</label>
              <Select value={type} onValueChange={(v) => setType(v as VideoProjectType)}>
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="text_to_video">文生视频</SelectItem>
                  <SelectItem value="image_to_video">图生视频</SelectItem>
                  <SelectItem value="video_to_video">视频转换</SelectItem>
                  <SelectItem value="style_transfer">风格迁移</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <label className="text-sm font-medium">描述（可选）</label>
              <Input
                placeholder="项目描述"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </div>
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              取消
            </Button>
            <Button type="submit" disabled={!name || isLoading}>
              {isLoading ? '创建中...' : '创建'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
};

// ============================================
// 主页面组件
// ============================================
const VideoWorkbenchPage: React.FC = () => {
  const [activeTab, setActiveTab] = useState('projects');
  const [showCreateDialog, setShowCreateDialog] = useState(false);

  const createMutation = useCreateVideoProject();

  const handleCreateProject = (data: { name: string; type: VideoProjectType; description?: string }) => {
    createMutation.mutate(data, {
      onSuccess: () => {
        setShowCreateDialog(false);
      },
    });
  };

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.3 }}
      className="container mx-auto p-6 space-y-6"
    >
      <PageHeader />

      <Tabs value={activeTab} onValueChange={setActiveTab} className="space-y-6">
        <TabsList className="grid w-full grid-cols-5 lg:w-fit">
          <TabsTrigger value="projects" className="flex items-center gap-2">
            <Film className="h-4 w-4" />
            <span className="hidden sm:inline">项目</span>
          </TabsTrigger>
          <TabsTrigger value="ai" className="flex items-center gap-2">
            <Wand2 className="h-4 w-4" />
            <span className="hidden sm:inline">AI生成</span>
          </TabsTrigger>
          <TabsTrigger value="assets" className="flex items-center gap-2">
            <Library className="h-4 w-4" />
            <span className="hidden sm:inline">素材库</span>
          </TabsTrigger>
          <TabsTrigger value="queue" className="flex items-center gap-2">
            <ListVideo className="h-4 w-4" />
            <span className="hidden sm:inline">渲染队列</span>
          </TabsTrigger>
          <TabsTrigger value="scenes" className="flex items-center gap-2">
            <Layers className="h-4 w-4" />
            <span className="hidden sm:inline">场景编辑</span>
          </TabsTrigger>
        </TabsList>

        <TabsContent value="projects" className="space-y-6">
          <ProjectListView onCreateProject={() => setShowCreateDialog(true)} />
        </TabsContent>

        <TabsContent value="ai">
          <div className="max-w-4xl mx-auto">
            <AIGenerationPanel />
          </div>
        </TabsContent>

        <TabsContent value="assets">
          <Card className="h-[calc(100vh-300px)]">
            <AssetLibrary
              assets={[]}
              isLoading={false}
              onUpload={(files) => console.log('Upload:', files)}
              onSearch={(query) => console.log('Search:', query)}
            />
          </Card>
        </TabsContent>

        <TabsContent value="queue">
          <div className="max-w-6xl mx-auto">
            <RenderQueue />
          </div>
        </TabsContent>

        <TabsContent value="scenes">
          <div className="h-[calc(100vh-300px)]">
            <SceneEditor
              scenes={[]}
              assets={[]}
              projectDuration={60}
              onScenesChange={(scenes) => console.log('Scenes:', scenes)}
            />
          </div>
        </TabsContent>
      </Tabs>

      <CreateProjectDialog
        open={showCreateDialog}
        onOpenChange={setShowCreateDialog}
        onCreate={handleCreateProject}
        isLoading={createMutation.isPending}
      />
    </motion.div>
  );
};

export default VideoWorkbenchPage;

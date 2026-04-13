/**
 * 视频项目管理 - 项目列表页面
 */

import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  Video,
  Plus,
  Search,
  Filter,
  Grid3X3,
  List,
  MoreVertical,
  Play,
  Edit,
  Trash2,
  Copy,
  Download,
  Clock,
  Eye,
  Heart,
  CheckCircle2,
  AlertCircle,
  Loader2,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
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
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { motion, AnimatePresence } from 'framer-motion';
import { useVideoProjects } from '../hooks';
import { formatDuration, formatDate } from '../utils';
import type { VideoProject, VideoStatus } from '../types';

const statusConfig: Record<VideoStatus, { label: string; color: string; icon: React.ReactNode }> = {
  editing: { label: '编辑中', color: 'bg-blue-500', icon: <Edit className="w-3 h-3" /> },
  processing: { label: '处理中', color: 'bg-yellow-500', icon: <Loader2 className="w-3 h-3 animate-spin" /> },
  completed: { label: '已完成', color: 'bg-green-500', icon: <CheckCircle2 className="w-3 h-3" /> },
  published: { label: '已发布', color: 'bg-purple-500', icon: <Eye className="w-3 h-3" /> },
  error: { label: '错误', color: 'bg-red-500', icon: <AlertCircle className="w-3 h-3" /> },
};

interface ProjectCardProps {
  project: VideoProject;
  viewMode: 'grid' | 'list';
  onEdit: (project: VideoProject) => void;
  onDelete: (project: VideoProject) => void;
  onDuplicate: (project: VideoProject) => void;
}

function ProjectCard({ project, viewMode, onEdit, onDelete, onDuplicate }: ProjectCardProps) {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const status = statusConfig[project.status];

  const handleClick = () => {
    navigation.push(`/console/video/projects/${project.id}`);
  };

  if (viewMode === 'list') {
    return (
      <motion.div
        layout
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        exit={{ opacity: 0, y: -20 }}
        className="group flex items-center gap-4 p-4 bg-card border rounded-lg hover:shadow-md transition-all cursor-pointer"
        onClick={handleClick}
      >
        {/* Thumbnail */}
        <div className="relative w-32 h-20 rounded-md overflow-hidden bg-muted flex-shrink-0">
          {project.thumbnail ? (
            <img src={project.thumbnail} alt={project.name} className="w-full h-full object-cover" />
          ) : (
            <div className="w-full h-full flex items-center justify-center">
              <Video className="w-8 h-8 text-muted-foreground" />
            </div>
          )}
          <div className="absolute bottom-1 right-1 px-1.5 py-0.5 bg-black/70 rounded text-xs text-white">
            {formatDuration(project.duration || 0)}
          </div>
        </div>

        {/* Info */}
        <div className="flex-1 min-w-0">
          <h3 className="font-medium truncate">{project.name}</h3>
          <p className="text-sm text-muted-foreground truncate">{project.description}</p>
          <div className="flex items-center gap-4 mt-1 text-xs text-muted-foreground">
            <span className="flex items-center gap-1">
              <Clock className="w-3 h-3" />
              {formatDate(project.updatedAt)}
            </span>
            {project.views !== undefined && (
              <span className="flex items-center gap-1">
                <Eye className="w-3 h-3" />
                {project.views}
              </span>
            )}
            {project.likes !== undefined && (
              <span className="flex items-center gap-1">
                <Heart className="w-3 h-3" />
                {project.likes}
              </span>
            )}
          </div>
        </div>

        {/* Status */}
        <Badge variant="secondary" className={`${status.color} text-white gap-1`}>
          {status.icon}
          {isZh ? status.label : project.status}
        </Badge>

        {/* Actions */}
        <DropdownMenu>
          <DropdownMenuTrigger asChild onClick={(e) => e.stopPropagation()}>
            <Button variant="ghost" size="icon" className="opacity-0 group-hover:opacity-100">
              <MoreVertical className="w-4 h-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onClick={(e) => { e.stopPropagation(); onEdit(project); }}>
              <Edit className="w-4 h-4 mr-2" />
              {isZh ? '编辑' : 'Edit'}
            </DropdownMenuItem>
            <DropdownMenuItem onClick={(e) => { e.stopPropagation(); onDuplicate(project); }}>
              <Copy className="w-4 h-4 mr-2" />
              {isZh ? '复制' : 'Duplicate'}
            </DropdownMenuItem>
            <DropdownMenuItem onClick={(e) => { e.stopPropagation(); }}>
              <Download className="w-4 h-4 mr-2" />
              {isZh ? '下载' : 'Download'}
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              className="text-destructive"
              onClick={(e) => { e.stopPropagation(); onDelete(project); }}
            >
              <Trash2 className="w-4 h-4 mr-2" />
              {isZh ? '删除' : 'Delete'}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </motion.div>
    );
  }

  return (
    <motion.div
      layout
      initial={{ opacity: 0, scale: 0.9 }}
      animate={{ opacity: 1, scale: 1 }}
      exit={{ opacity: 0, scale: 0.9 }}
    >
      <Card className="group overflow-hidden cursor-pointer hover:shadow-lg transition-all" onClick={handleClick}>
        {/* Thumbnail */}
        <div className="relative aspect-video bg-muted">
          {project.thumbnail ? (
            <img src={project.thumbnail} alt={project.name} className="w-full h-full object-cover" />
          ) : (
            <div className="w-full h-full flex items-center justify-center">
              <Video className="w-12 h-12 text-muted-foreground" />
            </div>
          )}
          <div className="absolute inset-0 bg-black/0 group-hover:bg-black/40 transition-all flex items-center justify-center opacity-0 group-hover:opacity-100">
            <Button size="icon" variant="secondary" className="rounded-full">
              <Play className="w-6 h-6" />
            </Button>
          </div>
          <div className="absolute bottom-2 right-2 px-2 py-1 bg-black/70 rounded text-sm text-white">
            {formatDuration(project.duration || 0)}
          </div>
          <Badge
            className={`absolute top-2 left-2 ${status.color} text-white gap-1`}
          >
            {status.icon}
            {isZh ? status.label : project.status}
          </Badge>
        </div>

        <CardContent className="p-4">
          <div className="flex items-start justify-between">
            <div className="flex-1 min-w-0">
              <h3 className="font-medium truncate">{project.name}</h3>
              <p className="text-sm text-muted-foreground truncate">{project.description}</p>
            </div>
            <DropdownMenu>
              <DropdownMenuTrigger asChild onClick={(e) => e.stopPropagation()}>
                <Button variant="ghost" size="icon" className="h-8 w-8 -mr-2 opacity-0 group-hover:opacity-100">
                  <MoreVertical className="w-4 h-4" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem onClick={(e) => { e.stopPropagation(); onEdit(project); }}>
                  <Edit className="w-4 h-4 mr-2" />
                  {isZh ? '编辑' : 'Edit'}
                </DropdownMenuItem>
                <DropdownMenuItem onClick={(e) => { e.stopPropagation(); onDuplicate(project); }}>
                  <Copy className="w-4 h-4 mr-2" />
                  {isZh ? '复制' : 'Duplicate'}
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem
                  className="text-destructive"
                  onClick={(e) => { e.stopPropagation(); onDelete(project); }}
                >
                  <Trash2 className="w-4 h-4 mr-2" />
                  {isZh ? '删除' : 'Delete'}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>

          <div className="flex items-center gap-4 mt-3 text-xs text-muted-foreground">
            <span className="flex items-center gap-1">
              <Clock className="w-3 h-3" />
              {formatDate(project.updatedAt)}
            </span>
            {project.views !== undefined && (
              <span className="flex items-center gap-1">
                <Eye className="w-3 h-3" />
                {project.views}
              </span>
            )}
            {project.likes !== undefined && (
              <span className="flex items-center gap-1">
                <Heart className="w-3 h-3" />
                {project.likes}
              </span>
            )}
          </div>
        </CardContent>
      </Card>
    </motion.div>
  );
}

export default function VideoProjectList() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const navigation = useNavigationAdapter();
  const { projects, isLoading, createProject, deleteProject } = useVideoProjects();

  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('all');
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [projectToDelete, setProjectToDelete] = useState<VideoProject | null>(null);

  const filteredProjects = projects.filter((project) => {
    const matchesSearch = project.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         project.description?.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesStatus = statusFilter === 'all' || project.status === statusFilter;
    return matchesSearch && matchesStatus;
  });

  const handleCreateProject = async () => {
    try {
      const newProject = await createProject({
        name: isZh ? '未命名项目' : 'Untitled Project',
        status: 'editing',
      });
      navigation.push(`/console/video/projects/${newProject.id}`);
    } catch (error) {
      // Error handled by hook
    }
  };

  const handleEdit = (project: VideoProject) => {
    navigation.push(`/console/video/projects/${project.id}`);
  };

  const handleDelete = (project: VideoProject) => {
    setProjectToDelete(project);
    setDeleteDialogOpen(true);
  };

  const confirmDelete = async () => {
    if (!projectToDelete) return;
    try {
      await deleteProject(projectToDelete.id);
      setDeleteDialogOpen(false);
      setProjectToDelete(null);
    } catch (error) {
      // Error handled by hook
    }
  };

  const handleDuplicate = async (project: VideoProject) => {
    try {
      await createProject({
        name: `${project.name} ${isZh ? '(副本)' : '(Copy)'}`,
        description: project.description,
        status: 'editing',
      });
    } catch (error) {
      // Error handled by hook
    }
  };

  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between p-6 border-b">
        <div>
          <h1 className="text-2xl font-bold">{isZh ? '视频项目' : 'Video Projects'}</h1>
          <p className="text-muted-foreground">
            {isZh ? `共 ${filteredProjects.length} 个项目` : `${filteredProjects.length} projects`}
          </p>
        </div>
        <Button onClick={handleCreateProject}>
          <Plus className="w-4 h-4 mr-2" />
          {isZh ? '新建项目' : 'New Project'}
        </Button>
      </div>

      {/* Filters */}
      <div className="flex items-center gap-4 p-4 border-b">
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
          <Input
            placeholder={isZh ? '搜索项目...' : 'Search projects...'}
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-10"
          />
        </div>

        <Select value={statusFilter} onValueChange={setStatusFilter}>
          <SelectTrigger className="w-40">
            <Filter className="w-4 h-4 mr-2" />
            <SelectValue placeholder={isZh ? '筛选状态' : 'Filter status'} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
            <SelectItem value="editing">{isZh ? '编辑中' : 'Editing'}</SelectItem>
            <SelectItem value="processing">{isZh ? '处理中' : 'Processing'}</SelectItem>
            <SelectItem value="completed">{isZh ? '已完成' : 'Completed'}</SelectItem>
            <SelectItem value="published">{isZh ? '已发布' : 'Published'}</SelectItem>
          </SelectContent>
        </Select>

        <div className="flex items-center gap-1 border rounded-lg p-1">
          <Button
            variant={viewMode === 'grid' ? 'secondary' : 'ghost'}
            size="icon"
            onClick={() => setViewMode('grid')}
          >
            <Grid3X3 className="w-4 h-4" />
          </Button>
          <Button
            variant={viewMode === 'list' ? 'secondary' : 'ghost'}
            size="icon"
            onClick={() => setViewMode('list')}
          >
            <List className="w-4 h-4" />
          </Button>
        </div>
      </div>

      {/* Projects Grid/List */}
      <div className="flex-1 overflow-auto p-6">
        {isLoading ? (
          <div className="flex items-center justify-center h-full">
            <Loader2 className="w-8 h-8 animate-spin text-muted-foreground" />
          </div>
        ) : filteredProjects.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-full text-center">
            <Video className="w-16 h-16 text-muted-foreground mb-4" />
            <h3 className="text-lg font-medium">
              {isZh ? '暂无项目' : 'No projects yet'}
            </h3>
            <p className="text-muted-foreground mb-4">
              {isZh ? '创建你的第一个视频项目' : 'Create your first video project'}
            </p>
            <Button onClick={handleCreateProject}>
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '新建项目' : 'New Project'}
            </Button>
          </div>
        ) : (
          <div className={viewMode === 'grid'
            ? 'grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4'
            : 'flex flex-col gap-2'
          }>
            <AnimatePresence mode="popLayout">
              {filteredProjects.map((project) => (
                <ProjectCard
                  key={project.id}
                  project={project}
                  viewMode={viewMode}
                  onEdit={handleEdit}
                  onDelete={handleDelete}
                  onDuplicate={handleDuplicate}
                />
              ))}
            </AnimatePresence>
          </div>
        )}
      </div>

      {/* Delete Dialog */}
      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{isZh ? '确认删除' : 'Confirm Delete'}</DialogTitle>
            <DialogDescription>
              {isZh
                ? `确定要删除项目 "${projectToDelete?.name}" 吗？此操作无法撤销。`
                : `Are you sure you want to delete "${projectToDelete?.name}"? This action cannot be undone.`}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteDialogOpen(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button variant="destructive" onClick={confirmDelete}>
              {isZh ? '删除' : 'Delete'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

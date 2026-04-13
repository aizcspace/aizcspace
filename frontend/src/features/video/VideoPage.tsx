/**
 * Video Page
 * @module features/video/VideoPage
 * @description 视频列表页面，展示所有视频项目
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import React, { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  Film,
  Plus,
  Search,
  Filter,
  Grid3X3,
  List,
  SortAsc,
  SortDesc,
  Calendar,
  Clock,
} from 'lucide-react';

import { Card, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Badge } from '../../components/ui/badge';
import { Skeleton } from '../../components/ui/skeleton';
import { Tabs, TabsList, TabsTrigger } from '../../components/ui/tabs';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../components/ui/select';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '../../components/ui/dropdown-menu';

import { ProjectCard } from './components/ProjectCard';
import {
  useVideoProjects,
  useDeleteVideoProject,
  useDuplicateVideoProject,
  useStartRender,
  useCancelRender,
  projectStatusLabels,
  projectTypeLabels,
} from './hooks/useVideoProjects';

import type { VideoProject, VideoProjectStatus, VideoProjectType } from './types';

// ============================================
// 页面头部
// ============================================
const PageHeader: React.FC<{ onCreateClick: () => void }> = ({ onCreateClick }) => (
  <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
    <div>
      <h1 className="text-3xl font-bold flex items-center gap-3">
        <Film className="h-8 w-8 text-primary" />
        我的视频
      </h1>
      <p className="text-muted-foreground mt-1">
        管理您的所有视频项目
      </p>
    </div>
    <Button onClick={onCreateClick} size="lg">
      <Plus className="h-5 w-5 mr-2" />
      新建视频
    </Button>
  </div>
);

// ============================================
// 筛选工具栏
// ============================================
interface FilterToolbarProps {
  searchQuery: string;
  onSearchChange: (value: string) => void;
  statusFilter: VideoProjectStatus | undefined;
  onStatusChange: (value: VideoProjectStatus | undefined) => void;
  typeFilter: VideoProjectType | undefined;
  onTypeChange: (value: VideoProjectType | undefined) => void;
  sortBy: 'created' | 'updated' | 'name';
  onSortChange: (value: 'created' | 'updated' | 'name') => void;
  sortOrder: 'asc' | 'desc';
  onSortOrderChange: () => void;
  viewMode: 'grid' | 'list';
  onViewModeChange: (mode: 'grid' | 'list') => void;
}

const FilterToolbar: React.FC<FilterToolbarProps> = ({
  searchQuery,
  onSearchChange,
  statusFilter,
  onStatusChange,
  typeFilter,
  onTypeChange,
  sortBy,
  onSortChange,
  sortOrder,
  onSortOrderChange,
  viewMode,
  onViewModeChange,
}) => (
  <div className="flex flex-col lg:flex-row gap-4 items-start lg:items-center justify-between p-4 bg-muted/50 rounded-lg">
    <div className="flex flex-col sm:flex-row gap-3 w-full lg:w-auto">
      {/* 搜索 */}
      <div className="relative flex-1 min-w-[200px]">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
        <Input
          placeholder="搜索视频项目..."
          value={searchQuery}
          onChange={(e) => onSearchChange(e.target.value)}
          className="pl-9 w-full"
        />
      </div>

      {/* 状态筛选 */}
      <Select
        value={statusFilter || 'all'}
        onValueChange={(v) => onStatusChange(v === 'all' ? undefined : v as VideoProjectStatus)}
      >
        <SelectTrigger className="w-[140px]">
          <Filter className="h-4 w-4 mr-2" />
          <SelectValue placeholder="状态" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部状态</SelectItem>
          {Object.entries(projectStatusLabels).map(([value, label]) => (
            <SelectItem key={value} value={value}>{label}</SelectItem>
          ))}
        </SelectContent>
      </Select>

      {/* 类型筛选 */}
      <Select
        value={typeFilter || 'all'}
        onValueChange={(v) => onTypeChange(v === 'all' ? undefined : v as VideoProjectType)}
      >
        <SelectTrigger className="w-[140px]">
          <Film className="h-4 w-4 mr-2" />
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

    <div className="flex items-center gap-3 w-full lg:w-auto">
      {/* 排序 */}
      <Select
        value={sortBy}
        onValueChange={(v) => onSortChange(v as 'created' | 'updated' | 'name')}
      >
        <SelectTrigger className="w-[140px]">
          {sortOrder === 'asc' ? <SortAsc className="h-4 w-4 mr-2" /> : <SortDesc className="h-4 w-4 mr-2" />}
          <SelectValue placeholder="排序" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="created">
            <div className="flex items-center gap-2">
              <Calendar className="h-4 w-4" />
              创建时间
            </div>
          </SelectItem>
          <SelectItem value="updated">
            <div className="flex items-center gap-2">
              <Clock className="h-4 w-4" />
              更新时间
            </div>
          </SelectItem>
          <SelectItem value="name">名称</SelectItem>
        </SelectContent>
      </Select>

      <Button
        variant="outline"
        size="icon"
        onClick={onSortOrderChange}
        className="shrink-0"
      >
        {sortOrder === 'asc' ? <SortAsc className="h-4 w-4" /> : <SortDesc className="h-4 w-4" />}
      </Button>

      {/* 视图切换 */}
      <div className="flex items-center border rounded-md shrink-0">
        <Button
          variant={viewMode === 'grid' ? 'secondary' : 'ghost'}
          size="icon"
          className="h-9 w-9 rounded-none rounded-l-md"
          onClick={() => onViewModeChange('grid')}
        >
          <Grid3X3 className="h-4 w-4" />
        </Button>
        <Button
          variant={viewMode === 'list' ? 'secondary' : 'ghost'}
          size="icon"
          className="h-9 w-9 rounded-none rounded-r-md"
          onClick={() => onViewModeChange('list')}
        >
          <List className="h-4 w-4" />
        </Button>
      </div>
    </div>
  </div>
);

// ============================================
// 空状态
// ============================================
const EmptyState: React.FC<{ onCreateClick: () => void }> = ({ onCreateClick }) => (
  <Card>
    <CardContent className="flex flex-col items-center justify-center py-20">
      <div className="w-20 h-20 rounded-full bg-primary/10 flex items-center justify-center mb-6">
        <Film className="h-10 w-10 text-primary" />
      </div>
      <h3 className="text-xl font-semibold mb-2">还没有视频项目</h3>
      <p className="text-muted-foreground text-center max-w-md mb-6">
        创建您的第一个视频项目，使用AI生成精彩的视频内容
      </p>
      <Button size="lg" onClick={onCreateClick}>
        <Plus className="h-5 w-5 mr-2" />
        创建第一个视频
      </Button>
    </CardContent>
  </Card>
);

// ============================================
// 加载骨架
// ============================================
const LoadingSkeleton: React.FC<{ viewMode: 'grid' | 'list' }> = ({ viewMode }) => (
  <div className={`grid gap-6 ${
    viewMode === 'grid'
      ? 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4'
      : 'grid-cols-1'
  }`}>
    {Array.from({ length: 8 }).map((_, i) => (
      <div key={i} className="space-y-3">
        <Skeleton className="aspect-video rounded-lg" />
        <Skeleton className="h-4 w-3/4" />
        <Skeleton className="h-3 w-1/2" />
      </div>
    ))}
  </div>
);

// ============================================
// 分页组件
// ============================================
interface PaginationProps {
  currentPage: number;
  totalPages: number;
  onPageChange: (page: number) => void;
}

const Pagination: React.FC<PaginationProps> = ({
  currentPage,
  totalPages,
  onPageChange,
}) => {
  const pages = Array.from({ length: Math.min(totalPages, 5) }, (_, i) => {
    if (totalPages <= 5) return i + 1;
    if (currentPage <= 3) return i + 1;
    if (currentPage >= totalPages - 2) return totalPages - 4 + i;
    return currentPage - 2 + i;
  });

  return (
    <div className="flex items-center justify-center gap-2 mt-8">
      <Button
        variant="outline"
        size="sm"
        onClick={() => onPageChange(currentPage - 1)}
        disabled={currentPage === 1}
      >
        上一页
      </Button>

      {pages.map((page) => (
        <Button
          key={page}
          variant={currentPage === page ? 'default' : 'outline'}
          size="sm"
          onClick={() => onPageChange(page)}
        >
          {page}
        </Button>
      ))}

      <Button
        variant="outline"
        size="sm"
        onClick={() => onPageChange(currentPage + 1)}
        disabled={currentPage === totalPages}
      >
        下一页
      </Button>
    </div>
  );
};

// ============================================
// 主页面
// ============================================
const VideoPage: React.FC = () => {
  const navigation = useNavigationAdapter();

  // 状态
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<VideoProjectStatus | undefined>();
  const [typeFilter, setTypeFilter] = useState<VideoProjectType | undefined>();
  const [sortBy, setSortBy] = useState<'created' | 'updated' | 'name'>('created');
  const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc');
  const [page, setPage] = useState(1);

  // 数据获取
  const { projects, isLoading, total, totalPages } = useVideoProjects({
    filters: {
      search: searchQuery || undefined,
      status: statusFilter,
      type: typeFilter,
    },
    page,
    pageSize: 20,
  });

  // Mutations
  const deleteMutation = useDeleteVideoProject();
  const duplicateMutation = useDuplicateVideoProject();
  const startRenderMutation = useStartRender();
  const cancelRenderMutation = useCancelRender();

  // 处理函数
  const handleCreateClick = () => {
    navigation.push('/video/workbench?tab=projects&create=true');
  };

  const handleProjectClick = (project: VideoProject) => {
    navigation.push(`/video/${project.id}`);
  };

  const toggleSortOrder = () => {
    setSortOrder((prev) => (prev === 'asc' ? 'desc' : 'asc'));
  };

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.3 }}
      className="container mx-auto p-6 space-y-6"
    >
      <PageHeader onCreateClick={handleCreateClick} />

      <FilterToolbar
        searchQuery={searchQuery}
        onSearchChange={setSearchQuery}
        statusFilter={statusFilter}
        onStatusChange={setStatusFilter}
        typeFilter={typeFilter}
        onTypeChange={setTypeFilter}
        sortBy={sortBy}
        onSortChange={setSortBy}
        sortOrder={sortOrder}
        onSortOrderChange={toggleSortOrder}
        viewMode={viewMode}
        onViewModeChange={setViewMode}
      />

      {isLoading ? (
        <LoadingSkeleton viewMode={viewMode} />
      ) : projects.length === 0 ? (
        <EmptyState onCreateClick={handleCreateClick} />
      ) : (
        <>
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
                onClick={handleProjectClick}
                onEdit={handleProjectClick}
                onDelete={(p) => deleteMutation.mutate(p.id)}
                onDuplicate={(p) => duplicateMutation.mutate(p.id)}
                onStartRender={(p) => startRenderMutation.mutate(p.id)}
                onCancelRender={(p) => cancelRenderMutation.mutate(p.id)}
              />
            ))}
          </div>

          {totalPages > 1 && (
            <Pagination
              currentPage={page}
              totalPages={totalPages}
              onPageChange={setPage}
            />
          )}
        </>
      )}
    </motion.div>
  );
};

export default VideoPage;

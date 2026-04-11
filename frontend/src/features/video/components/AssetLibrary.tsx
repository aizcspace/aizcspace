/**
 * Asset Library Component
 * @module features/video/components/AssetLibrary
 * @description 素材库组件，用于管理和浏览视频素材
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import React, { useState, useCallback, useRef } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Search,
  Upload,
  Film,
  Image,
  Music,
  Type,
  Sparkles,
  MoreVertical,
  Trash2,
  Download,
  FolderOpen,
  Grid3X3,
  List,
  X,
  Check,
} from 'lucide-react';

import { Card, CardContent } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Badge } from '../../../components/ui/badge';
import { Input } from '../../../components/ui/input';
import { Tabs, TabsList, TabsTrigger } from '../../../components/ui/tabs';
import { ScrollArea } from '../../../components/ui/scroll-area';
import { Skeleton } from '../../../components/ui/skeleton';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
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

import type { VideoAsset, AssetType } from '../types';
import { formatFileSize, formatDuration } from '../hooks/useVideoProjects';

interface AssetLibraryProps {
  assets: VideoAsset[];
  isLoading?: boolean;
  selectedAssets?: string[];
  onSelect?: (asset: VideoAsset) => void;
  onMultiSelect?: (assetIds: string[]) => void;
  onDelete?: (asset: VideoAsset) => void;
  onUpload?: (files: FileList) => void;
  onSearch?: (query: string) => void;
  onFilterByType?: (type: AssetType | null) => void;
  allowMultiSelect?: boolean;
}

const assetTypeConfig: Record<AssetType, { icon: React.ElementType; label: string; color: string }> = {
  video: { icon: Film, label: '视频', color: 'bg-blue-500' },
  image: { icon: Image, label: '图片', color: 'bg-green-500' },
  audio: { icon: Music, label: '音频', color: 'bg-purple-500' },
  font: { icon: Type, label: '字体', color: 'bg-orange-500' },
  effect: { icon: Sparkles, label: '特效', color: 'bg-pink-500' },
};

const assetTypes: (AssetType | 'all')[] = ['all', 'video', 'image', 'audio', 'font', 'effect'];

/**
 * 单个素材卡片组件
 */
interface AssetCardProps {
  asset: VideoAsset;
  isSelected?: boolean;
  onSelect?: () => void;
  onDelete?: () => void;
  viewMode: 'grid' | 'list';
}

const AssetCard: React.FC<AssetCardProps> = ({
  asset,
  isSelected,
  onSelect,
  onDelete,
  viewMode,
}) => {
  const typeConfig = assetTypeConfig[asset.type];
  const TypeIcon = typeConfig.icon;

  if (viewMode === 'list') {
    return (
      <motion.div
        layout
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        exit={{ opacity: 0, y: -20 }}
      >
        <Card
          className={`cursor-pointer transition-all hover:shadow-md ${
            isSelected ? 'ring-2 ring-primary' : ''
          }`}
          onClick={onSelect}
        >
          <CardContent className="p-3 flex items-center gap-4">
            {/* 缩略图 */}
            <div className="relative w-16 h-16 rounded-lg overflow-hidden bg-muted flex-shrink-0">
              {asset.thumbnailUrl ? (
                <img
                  src={asset.thumbnailUrl}
                  alt={asset.name}
                  className="w-full h-full object-cover"
                />
              ) : (
                <div className="w-full h-full flex items-center justify-center">
                  <TypeIcon className="h-6 w-6 text-muted-foreground" />
                </div>
              )}
              {isSelected && (
                <div className="absolute inset-0 bg-primary/80 flex items-center justify-center">
                  <Check className="h-6 w-6 text-white" />
                </div>
              )}
            </div>

            {/* 信息 */}
            <div className="flex-1 min-w-0">
              <h4 className="font-medium text-sm truncate">{asset.name}</h4>
              <div className="flex items-center gap-2 mt-1">
                <Badge
                  variant="secondary"
                  className={`${typeConfig.color} text-white text-xs`}
                >
                  {typeConfig.label}
                </Badge>
                <span className="text-xs text-muted-foreground">
                  {formatFileSize(asset.fileSize)}
                </span>
                {asset.duration && (
                  <span className="text-xs text-muted-foreground">
                    {formatDuration(asset.duration)}
                  </span>
                )}
              </div>
            </div>

            {/* 操作 */}
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon" className="h-8 w-8">
                  <MoreVertical className="h-4 w-4" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem>
                  <Download className="h-4 w-4 mr-2" />
                  下载
                </DropdownMenuItem>
                <DropdownMenuItem className="text-destructive" onClick={onDelete}>
                  <Trash2 className="h-4 w-4 mr-2" />
                  删除
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </CardContent>
        </Card>
      </motion.div>
    );
  }

  return (
    <motion.div
      layout
      initial={{ opacity: 0, scale: 0.9 }}
      animate={{ opacity: 1, scale: 1 }}
      exit={{ opacity: 0, scale: 0.9 }}
      whileHover={{ y: -4 }}
      transition={{ duration: 0.2 }}
    >
      <Card
        className={`overflow-hidden cursor-pointer transition-all hover:shadow-md ${
          isSelected ? 'ring-2 ring-primary' : ''
        }`}
        onClick={onSelect}
      >
        {/* 缩略图 */}
        <div className="relative aspect-video bg-muted overflow-hidden">
          {asset.thumbnailUrl ? (
            <img
              src={asset.thumbnailUrl}
              alt={asset.name}
              className="w-full h-full object-cover"
            />
          ) : (
            <div className="w-full h-full flex items-center justify-center">
              <TypeIcon className="h-12 w-12 text-muted-foreground/50" />
            </div>
          )}

          {/* 选中遮罩 */}
          {isSelected && (
            <div className="absolute inset-0 bg-primary/80 flex items-center justify-center">
              <Check className="h-8 w-8 text-white" />
            </div>
          )}

          {/* 类型标签 */}
          <div className="absolute top-2 left-2">
            <Badge
              variant="secondary"
              className={`${typeConfig.color} text-white text-xs`}
            >
              {typeConfig.label}
            </Badge>
          </div>

          {/* 时长标签（视频） */}
          {asset.type === 'video' && asset.duration && (
            <div className="absolute bottom-2 right-2">
              <Badge variant="secondary" className="bg-black/70 text-white text-xs">
                {formatDuration(asset.duration)}
              </Badge>
            </div>
          )}
        </div>

        {/* 信息 */}
        <CardContent className="p-3">
          <h4 className="font-medium text-sm truncate" title={asset.name}>
            {asset.name}
          </h4>
          <div className="flex items-center justify-between mt-1">
            <span className="text-xs text-muted-foreground">
              {formatFileSize(asset.fileSize)}
            </span>
            {asset.width && asset.height && (
              <span className="text-xs text-muted-foreground">
                {asset.width}×{asset.height}
              </span>
            )}
          </div>
        </CardContent>
      </Card>
    </motion.div>
  );
};

/**
 * 素材库主组件
 */
export const AssetLibrary: React.FC<AssetLibraryProps> = ({
  assets,
  isLoading = false,
  selectedAssets = [],
  onSelect,
  onMultiSelect,
  onDelete,
  onUpload,
  onSearch,
  onFilterByType,
  allowMultiSelect = false,
}) => {
  const [searchQuery, setSearchQuery] = useState('');
  const [activeType, setActiveType] = useState<AssetType | 'all'>('all');
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [showUploadDialog, setShowUploadDialog] = useState(false);
  const [dragOver, setDragOver] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  // 搜索处理
  const handleSearch = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const query = e.target.value;
      setSearchQuery(query);
      onSearch?.(query);
    },
    [onSearch]
  );

  // 类型筛选处理
  const handleTypeChange = useCallback(
    (value: string) => {
      const type = value as AssetType | 'all';
      setActiveType(type);
      onFilterByType?.(type === 'all' ? null : type);
    },
    [onFilterByType]
  );

  // 选择处理
  const handleSelect = useCallback(
    (asset: VideoAsset) => {
      if (allowMultiSelect) {
        const newSelection = selectedAssets.includes(asset.id)
          ? selectedAssets.filter((id) => id !== asset.id)
          : [...selectedAssets, asset.id];
        onMultiSelect?.(newSelection);
      } else {
        onSelect?.(asset);
      }
    },
    [allowMultiSelect, selectedAssets, onSelect, onMultiSelect]
  );

  // 文件上传处理
  const handleFileSelect = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      if (e.target.files && e.target.files.length > 0) {
        onUpload?.(e.target.files);
        setShowUploadDialog(false);
      }
    },
    [onUpload]
  );

  // 拖拽处理
  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(true);
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
  }, []);

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      setDragOver(false);
      if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
        onUpload?.(e.dataTransfer.files);
      }
    },
    [onUpload]
  );

  // 清空搜索
  const clearSearch = useCallback(() => {
    setSearchQuery('');
    onSearch?.('');
  }, [onSearch]);

  return (
    <div className="flex flex-col h-full">
      {/* 工具栏 */}
      <div className="flex flex-col gap-4 p-4 border-b">
        {/* 搜索和上传 */}
        <div className="flex items-center gap-3">
          <div className="relative flex-1">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              placeholder="搜索素材..."
              value={searchQuery}
              onChange={handleSearch}
              className="pl-9 pr-8"
            />
            {searchQuery && (
              <Button
                variant="ghost"
                size="icon"
                className="absolute right-1 top-1/2 -translate-y-1/2 h-6 w-6"
                onClick={clearSearch}
              >
                <X className="h-3 w-3" />
              </Button>
            )}
          </div>
          <Button onClick={() => setShowUploadDialog(true)}>
            <Upload className="h-4 w-4 mr-2" />
            上传
          </Button>
        </div>

        {/* 类型筛选和视图切换 */}
        <div className="flex items-center justify-between">
          <Tabs value={activeType} onValueChange={handleTypeChange}>
            <TabsList>
              {assetTypes.map((type) => {
                const Icon = type === 'all' ? FolderOpen : assetTypeConfig[type as AssetType].icon;
                return (
                  <TabsTrigger key={type} value={type} className="flex items-center gap-1">
                    <Icon className="h-3.5 w-3.5" />
                    {type === 'all' ? '全部' : assetTypeConfig[type as AssetType].label}
                  </TabsTrigger>
                );
              })}
            </TabsList>
          </Tabs>

          <div className="flex items-center gap-2">
            <Button
              variant={viewMode === 'grid' ? 'secondary' : 'ghost'}
              size="icon"
              className="h-8 w-8"
              onClick={() => setViewMode('grid')}
            >
              <Grid3X3 className="h-4 w-4" />
            </Button>
            <Button
              variant={viewMode === 'list' ? 'secondary' : 'ghost'}
              size="icon"
              className="h-8 w-8"
              onClick={() => setViewMode('list')}
            >
              <List className="h-4 w-4" />
            </Button>
          </div>
        </div>
      </div>

      {/* 素材列表 */}
      <div
        className="flex-1 p-4"
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
      >
        {dragOver && (
          <div className="absolute inset-0 bg-primary/10 border-2 border-dashed border-primary rounded-lg flex items-center justify-center z-10">
            <div className="text-center">
              <Upload className="h-12 w-12 mx-auto mb-2 text-primary" />
              <p className="text-lg font-medium">释放以上传文件</p>
            </div>
          </div>
        )}

        <ScrollArea className="h-full">
          {isLoading ? (
            // 加载骨架
            <div
              className={
                viewMode === 'grid'
                  ? 'grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 gap-4'
                  : 'flex flex-col gap-2'
              }
            >
              {Array.from({ length: 8 }).map((_, i) => (
                <Skeleton
                  key={i}
                  className={viewMode === 'grid' ? 'aspect-[4/3]' : 'h-16'}
                />
              ))}
            </div>
          ) : assets.length === 0 ? (
            // 空状态
            <div className="h-full flex flex-col items-center justify-center text-center py-12">
              <FolderOpen className="h-16 w-16 text-muted-foreground/50 mb-4" />
              <h3 className="text-lg font-medium text-muted-foreground">
                暂无素材
              </h3>
              <p className="text-sm text-muted-foreground mt-1">
                拖拽文件到此处或点击上传按钮添加素材
              </p>
              <Button
                variant="outline"
                className="mt-4"
                onClick={() => setShowUploadDialog(true)}
              >
                <Upload className="h-4 w-4 mr-2" />
                上传素材
              </Button>
            </div>
          ) : (
            // 素材网格
            <div
              className={
                viewMode === 'grid'
                  ? 'grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 gap-4'
                  : 'flex flex-col gap-2'
              }
            >
              <AnimatePresence mode="popLayout">
                {assets.map((asset) => (
                  <AssetCard
                    key={asset.id}
                    asset={asset}
                    isSelected={selectedAssets.includes(asset.id)}
                    onSelect={() => handleSelect(asset)}
                    onDelete={() => onDelete?.(asset)}
                    viewMode={viewMode}
                  />
                ))}
              </AnimatePresence>
            </div>
          )}
        </ScrollArea>
      </div>

      {/* 上传对话框 */}
      <Dialog open={showUploadDialog} onOpenChange={setShowUploadDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>上传素材</DialogTitle>
            <DialogDescription>
              选择要上传的文件，支持视频、图片、音频等多种格式。
            </DialogDescription>
          </DialogHeader>
          <div
            className="border-2 border-dashed border-muted-foreground/25 rounded-lg p-8 text-center hover:border-primary/50 transition-colors cursor-pointer"
            onClick={() => fileInputRef.current?.click()}
          >
            <Upload className="h-12 w-12 mx-auto mb-4 text-muted-foreground" />
            <p className="text-sm text-muted-foreground">
              点击选择文件或拖拽到此处
            </p>
            <input
              ref={fileInputRef}
              type="file"
              multiple
              accept="video/*,image/*,audio/*"
              className="hidden"
              onChange={handleFileSelect}
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowUploadDialog(false)}>
              取消
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default AssetLibrary;

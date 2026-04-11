/**
 * 素材库页面
 */

import { useState, useRef, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  Library,
  Upload,
  Search,
  Grid3X3,
  List,
  Filter,
  Video,
  Image,
  Music,
  FileText,
  MoreVertical,
  Trash2,
  Download,
  Play,
  Folder,
  Plus,
  X,
  Loader2,
  CheckCircle2,
  Clock,
  Star,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { motion, AnimatePresence } from 'framer-motion';
import { useVideoUpload } from '../hooks';
import { formatFileSize, formatDate } from '../utils';

type AssetType = 'video' | 'image' | 'audio' | 'template';

interface Asset {
  id: string;
  name: string;
  type: AssetType;
  size: number;
  duration?: number;
  thumbnail?: string;
  url: string;
  createdAt: string;
  tags: string[];
  isFavorite: boolean;
  folder?: string;
}

const assetTypeConfig: Record<AssetType, { label: string; icon: React.ReactNode; color: string }> = {
  video: { label: '视频', icon: <Video className="w-4 h-4" />, color: 'bg-blue-500' },
  image: { label: '图片', icon: <Image className="w-4 h-4" />, color: 'bg-green-500' },
  audio: { label: '音频', icon: <Music className="w-4 h-4" />, color: 'bg-purple-500' },
  template: { label: '模板', icon: <FileText className="w-4 h-4" />, color: 'bg-orange-500' },
};

const mockAssets: Asset[] = [
  {
    id: '1',
    name: 'intro-background.mp4',
    type: 'video',
    size: 15728640,
    duration: 15,
    thumbnail: '',
    url: '#',
    createdAt: '2026-03-20T10:30:00Z',
    tags: ['intro', 'background'],
    isFavorite: true,
    folder: 'Backgrounds',
  },
  {
    id: '2',
    name: 'logo-animation.mp4',
    type: 'video',
    size: 8388608,
    duration: 5,
    thumbnail: '',
    url: '#',
    createdAt: '2026-03-19T15:20:00Z',
    tags: ['logo', 'animation'],
    isFavorite: false,
    folder: 'Animations',
  },
  {
    id: '3',
    name: 'background-music.mp3',
    type: 'audio',
    size: 4194304,
    duration: 180,
    url: '#',
    createdAt: '2026-03-18T09:00:00Z',
    tags: ['music', 'background'],
    isFavorite: true,
    folder: 'Audio',
  },
  {
    id: '4',
    name: 'title-card.jpg',
    type: 'image',
    size: 2097152,
    thumbnail: '',
    url: '#',
    createdAt: '2026-03-17T14:30:00Z',
    tags: ['title', 'card'],
    isFavorite: false,
    folder: 'Images',
  },
];

const folders = ['All', 'Backgrounds', 'Animations', 'Audio', 'Images', 'Templates'];

export default function AssetLibrary() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const navigate = useNavigate();
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [assets, setAssets] = useState<Asset[]>(mockAssets);
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [searchQuery, setSearchQuery] = useState('');
  const [typeFilter, setTypeFilter] = useState<AssetType | 'all'>('all');
  const [selectedFolder, setSelectedFolder] = useState('All');
  const [uploadDialogOpen, setUploadDialogOpen] = useState(false);
  const [isDragging, setIsDragging] = useState(false);

  const filteredAssets = assets.filter((asset) => {
    const matchesSearch = asset.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         asset.tags.some(tag => tag.toLowerCase().includes(searchQuery.toLowerCase()));
    const matchesType = typeFilter === 'all' || asset.type === typeFilter;
    const matchesFolder = selectedFolder === 'All' || asset.folder === selectedFolder;
    return matchesSearch && matchesType && matchesFolder;
  });

  const handleFileUpload = useCallback((files: FileList | null) => {
    if (!files) return;

    Array.from(files).forEach((file) => {
      const type: AssetType = file.type.startsWith('video/') ? 'video' :
                              file.type.startsWith('image/') ? 'image' :
                              file.type.startsWith('audio/') ? 'audio' : 'template';

      const newAsset: Asset = {
        id: Math.random().toString(36).substr(2, 9),
        name: file.name,
        type,
        size: file.size,
        url: URL.createObjectURL(file),
        createdAt: new Date().toISOString(),
        tags: [],
        isFavorite: false,
      };

      setAssets((prev) => [newAsset, ...prev]);
    });

    setUploadDialogOpen(false);
    toast({
      title: isZh ? '上传成功' : 'Upload successful',
      description: isZh ? `已上传 ${files.length} 个文件` : `Uploaded ${files.length} files`,
    });
  }, [isZh, toast]);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    handleFileUpload(e.dataTransfer.files);
  }, [handleFileUpload]);

  const toggleFavorite = (id: string) => {
    setAssets((prev) =>
      prev.map((asset) =>
        asset.id === id ? { ...asset, isFavorite: !asset.isFavorite } : asset
      )
    );
  };

  const deleteAsset = (id: string) => {
    setAssets((prev) => prev.filter((asset) => asset.id !== id));
    toast({
      title: isZh ? '已删除' : 'Deleted',
    });
  };

  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between p-6 border-b">
        <div>
          <h1 className="text-2xl font-bold">{isZh ? '素材库' : 'Asset Library'}</h1>
          <p className="text-muted-foreground">
            {isZh ? `共 ${filteredAssets.length} 个素材` : `${filteredAssets.length} assets`}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" onClick={() => setUploadDialogOpen(true)}>
            <Upload className="w-4 h-4 mr-2" />
            {isZh ? '上传' : 'Upload'}
          </Button>
          <Button>
            <Plus className="w-4 h-4 mr-2" />
            {isZh ? '新建文件夹' : 'New Folder'}
          </Button>
        </div>
      </div>

      {/* Filters */}
      <div className="flex items-center gap-4 p-4 border-b">
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
          <Input
            placeholder={isZh ? '搜索素材...' : 'Search assets...'}
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-10"
          />
        </div>

        <Select value={typeFilter} onValueChange={(v) => setTypeFilter(v as AssetType | 'all')}>
          <SelectTrigger className="w-40">
            <Filter className="w-4 h-4 mr-2" />
            <SelectValue placeholder={isZh ? '筛选类型' : 'Filter type'} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{isZh ? '全部类型' : 'All Types'}</SelectItem>
            <SelectItem value="video">{isZh ? '视频' : 'Video'}</SelectItem>
            <SelectItem value="image">{isZh ? '图片' : 'Image'}</SelectItem>
            <SelectItem value="audio">{isZh ? '音频' : 'Audio'}</SelectItem>
            <SelectItem value="template">{isZh ? '模板' : 'Template'}</SelectItem>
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

      {/* Content */}
      <div className="flex-1 flex overflow-hidden">
        {/* Sidebar */}
        <div className="w-64 border-r p-4 space-y-2">
          {folders.map((folder) => (
            <Button
              key={folder}
              variant={selectedFolder === folder ? 'secondary' : 'ghost'}
              className="w-full justify-start"
              onClick={() => setSelectedFolder(folder)}
            >
              <Folder className="w-4 h-4 mr-2" />
              {folder === 'All' ? (isZh ? '全部素材' : 'All Assets') : folder}
            </Button>
          ))}
        </div>

        {/* Asset Grid/List */}
        <div className="flex-1 overflow-auto p-6">
          {filteredAssets.length === 0 ? (
            <div className="h-full flex flex-col items-center justify-center text-center">
              <Library className="w-16 h-16 text-muted-foreground mb-4" />
              <h3 className="text-lg font-medium">
                {isZh ? '暂无素材' : 'No assets'}
              </h3>
              <p className="text-muted-foreground mb-4">
                {isZh ? '上传你的第一个素材' : 'Upload your first asset'}
              </p>
              <Button onClick={() => setUploadDialogOpen(true)}>
                <Upload className="w-4 h-4 mr-2" />
                {isZh ? '上传素材' : 'Upload Asset'}
              </Button>
            </div>
          ) : (
            <div className={viewMode === 'grid'
              ? 'grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 gap-4'
              : 'flex flex-col gap-2'
            }>
              <AnimatePresence mode="popLayout">
                {filteredAssets.map((asset) => {
                  const typeConfig = assetTypeConfig[asset.type];

                  if (viewMode === 'list') {
                    return (
                      <motion.div
                        key={asset.id}
                        layout
                        initial={{ opacity: 0, y: 20 }}
                        animate={{ opacity: 1, y: 0 }}
                        exit={{ opacity: 0, y: -20 }}
                        className="flex items-center gap-4 p-3 bg-card border rounded-lg hover:shadow-md transition-all"
                      >
                        <div className={`w-10 h-10 rounded-lg ${typeConfig.color} flex items-center justify-center text-white`}>
                          {typeConfig.icon}
                        </div>
                        <div className="flex-1 min-w-0">
                          <h4 className="font-medium truncate">{asset.name}</h4>
                          <p className="text-xs text-muted-foreground">
                            {formatFileSize(asset.size)} • {formatDate(asset.createdAt)}
                          </p>
                        </div>
                        <div className="flex items-center gap-2">
                          <Button
                            variant="ghost"
                            size="icon"
                            className={asset.isFavorite ? 'text-yellow-500' : ''}
                            onClick={() => toggleFavorite(asset.id)}
                          >
                            <Star className={`w-4 h-4 ${asset.isFavorite ? 'fill-current' : ''}`} />
                          </Button>
                          <DropdownMenu>
                            <DropdownMenuTrigger asChild>
                              <Button variant="ghost" size="icon">
                                <MoreVertical className="w-4 h-4" />
                              </Button>
                            </DropdownMenuTrigger>
                            <DropdownMenuContent align="end">
                              <DropdownMenuItem>
                                <Download className="w-4 h-4 mr-2" />
                                {isZh ? '下载' : 'Download'}
                              </DropdownMenuItem>
                              <DropdownMenuSeparator />
                              <DropdownMenuItem
                                className="text-destructive"
                                onClick={() => deleteAsset(asset.id)}
                              >
                                <Trash2 className="w-4 h-4 mr-2" />
                                {isZh ? '删除' : 'Delete'}
                              </DropdownMenuItem>
                            </DropdownMenuContent>
                          </DropdownMenu>
                        </div>
                      </motion.div>
                    );
                  }

                  return (
                    <motion.div
                      key={asset.id}
                      layout
                      initial={{ opacity: 0, scale: 0.9 }}
                      animate={{ opacity: 1, scale: 1 }}
                      exit={{ opacity: 0, scale: 0.9 }}
                    >
                      <Card className="group overflow-hidden cursor-pointer hover:shadow-lg transition-all">
                        <div className="relative aspect-square bg-muted">
                          {asset.thumbnail ? (
                            <img src={asset.thumbnail} alt={asset.name} className="w-full h-full object-cover" />
                          ) : (
                            <div className="w-full h-full flex flex-col items-center justify-center">
                              <div className={`w-16 h-16 rounded-full ${typeConfig.color} flex items-center justify-center text-white mb-2`}>
                                {typeConfig.icon}
                              </div>
                              <span className="text-xs text-muted-foreground uppercase">{asset.type}</span>
                            </div>
                          )}
                          <div className="absolute top-2 right-2 opacity-0 group-hover:opacity-100 transition-opacity">
                            <Button
                              variant="secondary"
                              size="icon"
                              className="h-8 w-8"
                              onClick={(e) => {
                                e.stopPropagation();
                                toggleFavorite(asset.id);
                              }}
                            >
                              <Star className={`w-4 h-4 ${asset.isFavorite ? 'fill-yellow-500 text-yellow-500' : ''}`} />
                            </Button>
                          </div>
                          {asset.type === 'video' && (
                            <div className="absolute bottom-2 right-2 px-2 py-1 bg-black/70 rounded text-xs text-white">
                              {asset.duration}s
                            </div>
                          )}
                        </div>
                        <CardContent className="p-3">
                          <h4 className="font-medium text-sm truncate">{asset.name}</h4>
                          <div className="flex items-center justify-between mt-1">
                            <span className="text-xs text-muted-foreground">{formatFileSize(asset.size)}</span>
                            <DropdownMenu>
                              <DropdownMenuTrigger asChild>
                                <Button variant="ghost" size="icon" className="h-6 w-6 -mr-2">
                                  <MoreVertical className="w-3 h-3" />
                                </Button>
                              </DropdownMenuTrigger>
                              <DropdownMenuContent align="end">
                                <DropdownMenuItem>
                                  <Download className="w-4 h-4 mr-2" />
                                  {isZh ? '下载' : 'Download'}
                                </DropdownMenuItem>
                                <DropdownMenuSeparator />
                                <DropdownMenuItem
                                  className="text-destructive"
                                  onClick={() => deleteAsset(asset.id)}
                                >
                                  <Trash2 className="w-4 h-4 mr-2" />
                                  {isZh ? '删除' : 'Delete'}
                                </DropdownMenuItem>
                              </DropdownMenuContent>
                            </DropdownMenu>
                          </div>
                        </CardContent>
                      </Card>
                    </motion.div>
                  );
                })}
              </AnimatePresence>
            </div>
          )}
        </div>
      </div>

      {/* Upload Dialog */}
      <Dialog open={uploadDialogOpen} onOpenChange={setUploadDialogOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>{isZh ? '上传素材' : 'Upload Assets'}</DialogTitle>
            <DialogDescription>
              {isZh ? '拖拽文件到下方或点击选择' : 'Drag and drop files or click to select'}
            </DialogDescription>
          </DialogHeader>
          <div
            className={`border-2 border-dashed rounded-lg p-8 text-center transition-all ${
              isDragging ? 'border-primary bg-primary/5' : 'border-muted-foreground/25'
            }`}
            onDrop={handleDrop}
            onDragOver={(e) => { e.preventDefault(); setIsDragging(true); }}
            onDragLeave={() => setIsDragging(false)}
          >
            <Upload className="w-12 h-12 text-muted-foreground mx-auto mb-4" />
            <p className="text-muted-foreground mb-4">
              {isZh ? '拖拽文件到此处上传' : 'Drag files here to upload'}
            </p>
            <Input
              ref={fileInputRef}
              type="file"
              multiple
              accept="video/*,image/*,audio/*"
              className="hidden"
              onChange={(e) => handleFileUpload(e.target.files)}
            />
            <Button onClick={() => fileInputRef.current?.click()}>
              {isZh ? '选择文件' : 'Select Files'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

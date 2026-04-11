/**
 * Scene Editor Component
 * @module features/video/components/SceneEditor
 * @description 场景编辑器组件，用于管理和编辑视频场景
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import React, { useState, useCallback } from 'react';
import { motion, AnimatePresence, Reorder } from 'framer-motion';
import {
  Plus,
  Trash2,
  Copy,
  Clock,
  Film,
  Image,
  Music,
  MoreVertical,
  GripVertical,
  Settings,
  ChevronDown,
  ChevronRight,
  Layers,
  Wand2,
} from 'lucide-react';

import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { Badge } from '../../../components/ui/badge';
import { Slider } from '../../../components/ui/slider';
import { ScrollArea } from '../../../components/ui/scroll-area';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../../../components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '../../../components/ui/dropdown-menu';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../../components/ui/select';
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from '../../../components/ui/accordion';

import type { VideoScene, VideoAsset, SceneConfig } from '../types';
import { formatDuration } from '../hooks/useVideoProjects';

interface SceneEditorProps {
  scenes: VideoScene[];
  assets: VideoAsset[];
  projectDuration: number;
  onScenesChange: (scenes: VideoScene[]) => void;
  onSceneSelect?: (scene: VideoScene) => void;
  selectedSceneId?: string;
  isLoading?: boolean;
}

const transitionOptions = [
  { value: 'none', label: '无' },
  { value: 'fade', label: '淡入淡出' },
  { value: 'slide', label: '滑动' },
  { value: 'zoom', label: '缩放' },
  { value: 'wipe', label: '擦除' },
  { value: 'dissolve', label: '溶解' },
];

const effectOptions = [
  { value: 'blur', label: '模糊' },
  { value: 'sharpen', label: '锐化' },
  { value: 'vignette', label: '暗角' },
  { value: 'grain', label: '颗粒' },
  { value: 'color-grade', label: '调色' },
];

/**
 * 场景项组件
 */
interface SceneItemProps {
  scene: VideoScene;
  index: number;
  isSelected: boolean;
  assets: VideoAsset[];
  onSelect: () => void;
  onUpdate: (scene: VideoScene) => void;
  onDelete: () => void;
  onDuplicate: () => void;
  onAddAsset: (assetId: string) => void;
  onRemoveAsset: (assetId: string) => void;
}

const SceneItem: React.FC<SceneItemProps> = ({
  scene,
  index,
  isSelected,
  assets,
  onSelect,
  onUpdate,
  onDelete,
  onDuplicate,
  onAddAsset,
  onRemoveAsset,
}) => {
  const [isExpanded, setIsExpanded] = useState(false);
  const [showAssetSelector, setShowAssetSelector] = useState(false);

  const sceneAssets = assets.filter((asset) => scene.assets.includes(asset.id));

  return (
    <motion.div
      layout
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -20 }}
      className={`border rounded-lg overflow-hidden transition-all ${
        isSelected ? 'ring-2 ring-primary border-primary' : ''
      }`}
    >
      {/* 场景头部 */}
      <div
        className="flex items-center gap-3 p-3 bg-muted/50 cursor-pointer hover:bg-muted transition-colors"
        onClick={onSelect}
      >
        <GripVertical className="h-4 w-4 text-muted-foreground cursor-grab" />

        <div className="flex items-center justify-center w-8 h-8 rounded-full bg-primary/10 text-primary font-medium text-sm">
          {index + 1}
        </div>

        <div className="flex-1 min-w-0">
          <Input
            value={scene.name}
            onChange={(e) => onUpdate({ ...scene, name: e.target.value })}
            className="h-7 text-sm font-medium border-0 bg-transparent p-0 focus-visible:ring-0"
            onClick={(e) => e.stopPropagation()}
          />
        </div>

        <div className="flex items-center gap-2 text-sm text-muted-foreground">
          <Clock className="h-3.5 w-3.5" />
          {scene.duration ? formatDuration(scene.duration) : '00:00'}
        </div>

        <Button
          variant="ghost"
          size="icon"
          className="h-7 w-7"
          onClick={(e) => {
            e.stopPropagation();
            setIsExpanded(!isExpanded);
          }}
        >
          {isExpanded ? (
            <ChevronDown className="h-4 w-4" />
          ) : (
            <ChevronRight className="h-4 w-4" />
          )}
        </Button>

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon" className="h-7 w-7">
              <MoreVertical className="h-4 w-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onClick={onDuplicate}>
              <Copy className="h-4 w-4 mr-2" />
              复制场景
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              className="text-destructive"
              onClick={onDelete}
            >
              <Trash2 className="h-4 w-4 mr-2" />
              删除场景
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      {/* 场景详情 */}
      <AnimatePresence>
        {isExpanded && (
          <motion.div
            initial={{ height: 0 }}
            animate={{ height: 'auto' }}
            exit={{ height: 0 }}
            className="overflow-hidden"
          >
            <div className="p-4 space-y-4 border-t">
              {/* 时长设置 */}
              <div className="space-y-2">
                <label className="text-sm font-medium">
                  时长: {scene.duration || 0}秒
                </label>
                <Slider
                  value={[scene.duration || 0]}
                  onValueChange={([value]) =>
                    onUpdate({ ...scene, duration: value })
                  }
                  min={1}
                  max={60}
                  step={1}
                />
              </div>

              {/* 转场设置 */}
              <div className="space-y-2">
                <label className="text-sm font-medium">转场效果</label>
                <Select
                  value={scene.config?.transition || 'none'}
                  onValueChange={(value) =>
                    onUpdate({
                      ...scene,
                      config: { ...scene.config, transition: value as any },
                    })
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {transitionOptions.map((option) => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              {/* 转场时长 */}
              {scene.config?.transition && scene.config.transition !== 'none' && (
                <div className="space-y-2">
                  <label className="text-sm font-medium">
                    转场时长: {scene.config?.transitionDuration || 1}秒
                  </label>
                  <Slider
                    value={[scene.config?.transitionDuration || 1]}
                    onValueChange={([value]) =>
                      onUpdate({
                        ...scene,
                        config: { ...scene.config, transitionDuration: value },
                      })
                    }
                    min={0.5}
                    max={3}
                    step={0.5}
                  />
                </div>
              )}

              {/* 素材列表 */}
              <div className="space-y-2">
                <div className="flex items-center justify-between">
                  <label className="text-sm font-medium">关联素材</label>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setShowAssetSelector(true)}
                  >
                    <Plus className="h-3 w-3 mr-1" />
                    添加素材
                  </Button>
                </div>

                <div className="space-y-2">
                  {sceneAssets.length === 0 ? (
                    <p className="text-sm text-muted-foreground text-center py-4">
                      暂无关联素材
                    </p>
                  ) : (
                    sceneAssets.map((asset) => (
                      <div
                        key={asset.id}
                        className="flex items-center gap-2 p-2 bg-muted rounded-md"
                      >
                        {asset.type === 'video' && <Film className="h-4 w-4" />}
                        {asset.type === 'image' && <Image className="h-4 w-4" />}
                        {asset.type === 'audio' && <Music className="h-4 w-4" />}
                        <span className="flex-1 text-sm truncate">
                          {asset.name}
                        </span>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-6 w-6"
                          onClick={() => onRemoveAsset(asset.id)}
                        >
                          <Trash2 className="h-3 w-3" />
                        </Button>
                      </div>
                    ))
                  )}
                </div>
              </div>
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* 素材选择对话框 */}
      <Dialog open={showAssetSelector} onOpenChange={setShowAssetSelector}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>选择素材</DialogTitle>
            <DialogDescription>选择要添加到此场景的素材</DialogDescription>
          </DialogHeader>
          <ScrollArea className="h-[300px]">
            <div className="space-y-2">
              {assets
                .filter((asset) => !scene.assets.includes(asset.id))
                .map((asset) => (
                  <button
                    key={asset.id}
                    className="w-full flex items-center gap-3 p-3 rounded-lg hover:bg-muted text-left transition-colors"
                    onClick={() => {
                      onAddAsset(asset.id);
                      setShowAssetSelector(false);
                    }}
                  >
                    {asset.type === 'video' && <Film className="h-4 w-4" />}
                    {asset.type === 'image' && <Image className="h-4 w-4" />}
                    {asset.type === 'audio' && <Music className="h-4 w-4" />}
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium truncate">
                        {asset.name}
                      </p>
                      <p className="text-xs text-muted-foreground">
                        {asset.type}
                      </p>
                    </div>
                  </button>
                ))}
            </div>
          </ScrollArea>
        </DialogContent>
      </Dialog>
    </motion.div>
  );
};

/**
 * 场景编辑器主组件
 */
export const SceneEditor: React.FC<SceneEditorProps> = ({
  scenes,
  assets,
  projectDuration,
  onScenesChange,
  onSceneSelect,
  selectedSceneId,
  isLoading,
}) => {
  const [localScenes, setLocalScenes] = useState<VideoScene[]>(scenes);

  // 同步外部scenes变化
  React.useEffect(() => {
    setLocalScenes(scenes);
  }, [scenes]);

  // 更新场景
  const handleUpdateScene = useCallback(
    (updatedScene: VideoScene) => {
      const newScenes = localScenes.map((s) =>
        s.id === updatedScene.id ? updatedScene : s
      );
      setLocalScenes(newScenes);
      onScenesChange(newScenes);
    },
    [localScenes, onScenesChange]
  );

  // 删除场景
  const handleDeleteScene = useCallback(
    (sceneId: string) => {
      const newScenes = localScenes.filter((s) => s.id !== sceneId);
      // 重新排序
      const reorderedScenes = newScenes.map((s, index) => ({
        ...s,
        orderIndex: index,
      }));
      setLocalScenes(reorderedScenes);
      onScenesChange(reorderedScenes);
    },
    [localScenes, onScenesChange]
  );

  // 复制场景
  const handleDuplicateScene = useCallback(
    (scene: VideoScene) => {
      const newScene: VideoScene = {
        ...scene,
        id: `scene-${Date.now()}`,
        name: `${scene.name} (复制)`,
        orderIndex: scene.orderIndex + 1,
      };
      const newScenes = [...localScenes];
      newScenes.splice(scene.orderIndex + 1, 0, newScene);
      // 重新排序
      const reorderedScenes = newScenes.map((s, index) => ({
        ...s,
        orderIndex: index,
      }));
      setLocalScenes(reorderedScenes);
      onScenesChange(reorderedScenes);
    },
    [localScenes, onScenesChange]
  );

  // 添加新场景
  const handleAddScene = useCallback(() => {
    const newScene: VideoScene = {
      id: `scene-${Date.now()}`,
      projectId: scenes[0]?.projectId || '',
      name: `场景 ${localScenes.length + 1}`,
      orderIndex: localScenes.length,
      duration: 5,
      config: { transition: 'fade' },
      assets: [],
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    };
    const newScenes = [...localScenes, newScene];
    setLocalScenes(newScenes);
    onScenesChange(newScenes);
  }, [localScenes, scenes, onScenesChange]);

  // 添加素材到场景
  const handleAddAssetToScene = useCallback(
    (sceneId: string, assetId: string) => {
      const scene = localScenes.find((s) => s.id === sceneId);
      if (scene) {
        handleUpdateScene({
          ...scene,
          assets: [...scene.assets, assetId],
        });
      }
    },
    [localScenes, handleUpdateScene]
  );

  // 从场景移除素材
  const handleRemoveAssetFromScene = useCallback(
    (sceneId: string, assetId: string) => {
      const scene = localScenes.find((s) => s.id === sceneId);
      if (scene) {
        handleUpdateScene({
          ...scene,
          assets: scene.assets.filter((id) => id !== assetId),
        });
      }
    },
    [localScenes, handleUpdateScene]
  );

  // 计算总时长
  const totalDuration = localScenes.reduce(
    (sum, scene) => sum + (scene.duration || 0),
    0
  );

  return (
    <Card className="h-full flex flex-col">
      <CardHeader className="pb-3">
        <div className="flex items-center justify-between">
          <CardTitle className="flex items-center gap-2 text-lg">
            <Layers className="h-5 w-5 text-primary" />
            场景编辑器
          </CardTitle>
          <Button size="sm" onClick={handleAddScene}>
            <Plus className="h-4 w-4 mr-1" />
            添加场景
          </Button>
        </div>
        <div className="flex items-center gap-4 text-sm text-muted-foreground">
          <span>共 {localScenes.length} 个场景</span>
          <span>总时长: {formatDuration(totalDuration)}</span>
          {projectDuration > 0 && (
            <span>/ {formatDuration(projectDuration)}</span>
          )}
        </div>
      </CardHeader>

      <CardContent className="flex-1 overflow-hidden">
        <ScrollArea className="h-full pr-4">
          <div className="space-y-3">
            <AnimatePresence mode="popLayout">
              {localScenes
                .sort((a, b) => a.orderIndex - b.orderIndex)
                .map((scene, index) => (
                  <SceneItem
                    key={scene.id}
                    scene={scene}
                    index={index}
                    isSelected={scene.id === selectedSceneId}
                    assets={assets}
                    onSelect={() => onSceneSelect?.(scene)}
                    onUpdate={handleUpdateScene}
                    onDelete={() => handleDeleteScene(scene.id)}
                    onDuplicate={() => handleDuplicateScene(scene)}
                    onAddAsset={(assetId) =>
                      handleAddAssetToScene(scene.id, assetId)
                    }
                    onRemoveAsset={(assetId) =>
                      handleRemoveAssetFromScene(scene.id, assetId)
                    }
                  />
                ))}
            </AnimatePresence>
          </div>

          {localScenes.length === 0 && (
            <div className="flex flex-col items-center justify-center h-64 text-center">
              <Layers className="h-12 w-12 text-muted-foreground/50 mb-4" />
              <p className="text-muted-foreground">暂无场景</p>
              <p className="text-sm text-muted-foreground mt-1">
                点击上方按钮添加第一个场景
              </p>
            </div>
          )}
        </ScrollArea>
      </CardContent>
    </Card>
  );
};

export default SceneEditor;

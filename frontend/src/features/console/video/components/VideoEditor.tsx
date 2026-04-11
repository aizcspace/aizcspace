/**
 * 视频编辑组件 - 时间轴、剪辑、合并、特效
 */

import { useState, useRef, useCallback } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Slider } from '@/components/ui/slider';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Scissors,
  Plus,
  Trash2,
  Play,
  Pause,
  SkipBack,
  SkipForward,
  Volume2,
  VolumeX,
  Maximize,
  Download,
  Film,
  Music,
  Type,
  Wand2,
  Layers,
  Split,
  Merge,
  Crop,
  RotateCw,
  Undo,
  Redo,
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import { cn } from '@/lib/utils';
import type {
  VideoFile,
  VideoEditProject,
  VideoTrack,
  VideoClip,
  VideoEffect,
  EffectType,
} from '../types';

// 特效类型
const EFFECT_TYPES: { value: EffectType; label: string; icon: React.ReactNode }[] = [
  { value: 'filter', label: '滤镜', icon: <Wand2 className="w-4 h-4" /> },
  { value: 'transition', label: '转场', icon: <Layers className="w-4 h-4" /> },
  { value: 'animation', label: '动画', icon: <Film className="w-4 h-4" /> },
  { value: 'color-grade', label: '调色', icon: <Wand2 className="w-4 h-4" /> },
  { value: 'blur', label: '模糊', icon: <Layers className="w-4 h-4" /> },
  { value: 'sharpen', label: '锐化', icon: <Wand2 className="w-4 h-4" /> },
  { value: 'speed', label: '变速', icon: <Film className="w-4 h-4" /> },
];

interface VideoEditorProps {
  video?: VideoFile;
  className?: string;
}

export function VideoEditor({ video, className }: VideoEditorProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const videoRef = useRef<HTMLVideoElement>(null);
  const timelineRef = useRef<HTMLDivElement>(null);

  // 播放状态
  const [isPlaying, setIsPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(video?.duration || 0);
  const [volume, setVolume] = useState(1);
  const [isMuted, setIsMuted] = useState(false);

  // 编辑项目
  const [project, setProject] = useState<VideoEditProject>({
    id: '1',
    name: isZh ? '未命名项目' : 'Untitled Project',
    tracks: [
      {
        id: 'track-1',
        type: 'video',
        name: isZh ? '视频轨道 1' : 'Video Track 1',
        clips: video
          ? [
              {
                id: 'clip-1',
                sourceId: video.id,
                sourceUrl: video.url,
                name: video.name,
                startTime: 0,
                endTime: video.duration,
                duration: video.duration,
                trimStart: 0,
                trimEnd: video.duration,
                position: { x: 0, y: 0 },
                scale: 1,
                rotation: 0,
                opacity: 1,
                effects: [],
              },
            ]
          : [],
        isMuted: false,
        isVisible: true,
        volume: 1,
      },
    ],
    duration: video?.duration || 60,
    resolution: { width: 1920, height: 1080, label: '1080p' },
    fps: 30,
  });

  // 选中的片段
  const [selectedClip, setSelectedClip] = useState<VideoClip | null>(null);
  // 缩放级别
  const [zoom, setZoom] = useState(1);
  // 历史记录
  const [history, setHistory] = useState<VideoEditProject[]>([]);
  const [historyIndex, setHistoryIndex] = useState(-1);

  // 播放控制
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

  const handleTimeUpdate = () => {
    if (videoRef.current) {
      setCurrentTime(videoRef.current.currentTime);
    }
  };

  const handleSeek = (time: number) => {
    if (videoRef.current) {
      videoRef.current.currentTime = time;
      setCurrentTime(time);
    }
  };

  // 保存历史
  const saveHistory = useCallback(() => {
    setHistory((prev) => {
      const newHistory = prev.slice(0, historyIndex + 1);
      newHistory.push({ ...project });
      return newHistory.slice(-20); // 保留最近20个历史记录
    });
    setHistoryIndex((prev) => Math.min(prev + 1, 19));
  }, [project, historyIndex]);

  // 撤销
  const undo = () => {
    if (historyIndex > 0) {
      setHistoryIndex((prev) => prev - 1);
      setProject(history[historyIndex - 1]);
    }
  };

  // 重做
  const redo = () => {
    if (historyIndex < history.length - 1) {
      setHistoryIndex((prev) => prev + 1);
      setProject(history[historyIndex + 1]);
    }
  };

  // 剪辑视频
  const trimClip = (clipId: string, start: number, end: number) => {
    saveHistory();
    setProject((prev) => ({
      ...prev,
      tracks: prev.tracks.map((track) => ({
        ...track,
        clips: track.clips.map((clip) =>
          clip.id === clipId
            ? { ...clip, trimStart: start, trimEnd: end, duration: end - start }
            : clip
        ),
      })),
    }));
  };

  // 分割片段
  const splitClip = (clipId: string, splitTime: number) => {
    saveHistory();
    setProject((prev) => ({
      ...prev,
      tracks: prev.tracks.map((track) => {
        const clipIndex = track.clips.findIndex((c) => c.id === clipId);
        if (clipIndex === -1) return track;

        const clip = track.clips[clipIndex];
        const splitPoint = splitTime - clip.startTime + clip.trimStart;

        if (splitPoint <= clip.trimStart || splitPoint >= clip.trimEnd) {
          toast({
            title: isZh ? '无法分割' : 'Cannot Split',
            description: isZh ? '分割点必须在片段范围内' : 'Split point must be within clip range',
            variant: 'destructive',
          });
          return track;
        }

        const newClip: VideoClip = {
          ...clip,
          id: `${clip.id}-split-${Date.now()}`,
          trimStart: splitPoint,
          duration: clip.trimEnd - splitPoint,
        };

        const updatedClip = { ...clip, trimEnd: splitPoint, duration: splitPoint - clip.trimStart };

        const newClips = [...track.clips];
        newClips[clipIndex] = updatedClip;
        newClips.splice(clipIndex + 1, 0, newClip);

        return { ...track, clips: newClips };
      }),
    }));
  };

  // 删除片段
  const deleteClip = (clipId: string) => {
    saveHistory();
    setProject((prev) => ({
      ...prev,
      tracks: prev.tracks.map((track) => ({
        ...track,
        clips: track.clips.filter((c) => c.id !== clipId),
      })),
    }));
    setSelectedClip(null);
  };

  // 添加特效
  const addEffect = (clipId: string, effectType: EffectType) => {
    saveHistory();
    const newEffect: VideoEffect = {
      id: `effect-${Date.now()}`,
      type: effectType,
      name: `${effectType} Effect`,
      params: {},
      startTime: currentTime,
      endTime: currentTime + 2,
    };

    setProject((prev) => ({
      ...prev,
      tracks: prev.tracks.map((track) => ({
        ...track,
        clips: track.clips.map((clip) =>
          clip.id === clipId ? { ...clip, effects: [...clip.effects, newEffect] } : clip
        ),
      })),
    }));
  };

  // 导出视频
  const exportVideo = () => {
    toast({
      title: isZh ? '开始导出' : 'Export Started',
      description: isZh ? '视频正在导出中...' : 'Video is being exported...',
    });
    // 实际实现中调用API
  };

  // 格式化时间
  const formatTime = (seconds: number): string => {
    const mins = Math.floor(seconds / 60);
    const secs = Math.floor(seconds % 60);
    const ms = Math.floor((seconds % 1) * 100);
    return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}.${ms.toString().padStart(2, '0')}`;
  };

  return (
    <div className={cn('flex flex-col h-full bg-slate-900', className)}>
      {/* 顶部工具栏 */}
      <div className="h-14 border-b border-white/10 flex items-center justify-between px-4 bg-slate-900/50">
        <div className="flex items-center gap-2">
          <Button variant="ghost" size="icon" onClick={undo} disabled={historyIndex <= 0}>
            <Undo className="w-4 h-4" />
          </Button>
          <Button variant="ghost" size="icon" onClick={redo} disabled={historyIndex >= history.length - 1}>
            <Redo className="w-4 h-4" />
          </Button>
          <div className="w-px h-6 bg-white/10 mx-2" />
          <Button variant="ghost" size="sm" onClick={() => selectedClip && splitClip(selectedClip.id, currentTime)}>
            <Split className="w-4 h-4 mr-1" />
            {isZh ? '分割' : 'Split'}
          </Button>
          <Button variant="ghost" size="sm" onClick={() => selectedClip && deleteClip(selectedClip.id)}>
            <Trash2 className="w-4 h-4 mr-1" />
            {isZh ? '删除' : 'Delete'}
          </Button>
        </div>

        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" className="border-white/10" onClick={exportVideo}>
            <Download className="w-4 h-4 mr-1" />
            {isZh ? '导出' : 'Export'}
          </Button>
        </div>
      </div>

      {/* 主编辑区域 */}
      <div className="flex-1 flex overflow-hidden">
        {/* 左侧：预览区 */}
        <div className="flex-1 flex flex-col">
          {/* 视频预览 */}
          <div className="flex-1 bg-black flex items-center justify-center p-4">
            {video ? (
              <video
                ref={videoRef}
                src={video.url}
                className="max-w-full max-h-full"
                onTimeUpdate={handleTimeUpdate}
                onEnded={() => setIsPlaying(false)}
                muted={isMuted}
              />
            ) : (
              <div className="text-gray-500 text-center">
                <Film className="w-16 h-16 mx-auto mb-4" />
                <p>{isZh ? '请先选择视频' : 'Please select a video first'}</p>
              </div>
            )}
          </div>

          {/* 播放控制 */}
          <div className="h-16 border-t border-white/10 flex items-center justify-between px-4 bg-slate-900/50">
            <div className="flex items-center gap-2">
              <Button variant="ghost" size="icon" onClick={() => handleSeek(0)}>
                <SkipBack className="w-5 h-5" />
              </Button>
              <Button variant="ghost" size="icon" onClick={togglePlay}>
                {isPlaying ? <Pause className="w-5 h-5" /> : <Play className="w-5 h-5" />}
              </Button>
              <Button variant="ghost" size="icon" onClick={() => handleSeek(duration)}>
                <SkipForward className="w-5 h-5" />
              </Button>
              <span className="text-sm text-gray-400 ml-4">
                {formatTime(currentTime)} / {formatTime(duration)}
              </span>
            </div>

            <div className="flex items-center gap-4">
              <Button variant="ghost" size="icon" onClick={() => setIsMuted(!isMuted)}>
                {isMuted ? <VolumeX className="w-5 h-5" /> : <Volume2 className="w-5 h-5" />}
              </Button>
              <Slider
                value={[isMuted ? 0 : volume * 100]}
                onValueChange={(v) => setVolume(v[0] / 100)}
                max={100}
                className="w-24"
              />
            </div>
          </div>
        </div>

        {/* 右侧：属性面板 */}
        <div className="w-72 border-l border-white/10 bg-slate-900/50 p-4 space-y-6 overflow-y-auto">
          {selectedClip ? (
            <>
              <div>
                <h3 className="text-sm font-medium text-white mb-3">{isZh ? '片段属性' : 'Clip Properties'}</h3>
                <div className="space-y-3">
                  <div>
                    <label className="text-xs text-gray-400">{isZh ? '名称' : 'Name'}</label>
                    <Input
                      value={selectedClip.name}
                      onChange={(e) => {
                        setProject((prev) => ({
                          ...prev,
                          tracks: prev.tracks.map((track) => ({
                            ...track,
                            clips: track.clips.map((clip) =>
                              clip.id === selectedClip.id ? { ...clip, name: e.target.value } : clip
                            ),
                          })),
                        }));
                      }}
                      className="bg-slate-800 border-white/10 text-sm"
                    />
                  </div>
                  <div>
                    <label className="text-xs text-gray-400">{isZh ? '不透明度' : 'Opacity'}</label>
                    <Slider
                      value={[selectedClip.opacity * 100]}
                      onValueChange={(v) => {
                        setProject((prev) => ({
                          ...prev,
                          tracks: prev.tracks.map((track) => ({
                            ...track,
                            clips: track.clips.map((clip) =>
                              clip.id === selectedClip.id ? { ...clip, opacity: v[0] / 100 } : clip
                            ),
                          })),
                        }));
                      }}
                      max={100}
                    />
                  </div>
                  <div>
                    <label className="text-xs text-gray-400">{isZh ? '缩放' : 'Scale'}</label>
                    <Slider
                      value={[selectedClip.scale * 100]}
                      onValueChange={(v) => {
                        setProject((prev) => ({
                          ...prev,
                          tracks: prev.tracks.map((track) => ({
                            ...track,
                            clips: track.clips.map((clip) =>
                              clip.id === selectedClip.id ? { ...clip, scale: v[0] / 100 } : clip
                            ),
                          })),
                        }));
                      }}
                      min={10}
                      max={200}
                    />
                  </div>
                  <div>
                    <label className="text-xs text-gray-400">{isZh ? '旋转' : 'Rotation'}</label>
                    <Slider
                      value={[selectedClip.rotation]}
                      onValueChange={(v) => {
                        setProject((prev) => ({
                          ...prev,
                          tracks: prev.tracks.map((track) => ({
                            ...track,
                            clips: track.clips.map((clip) =>
                              clip.id === selectedClip.id ? { ...clip, rotation: v[0] } : clip
                            ),
                          })),
                        }));
                      }}
                      min={-180}
                      max={180}
                    />
                  </div>
                </div>
              </div>

              <div>
                <h3 className="text-sm font-medium text-white mb-3">{isZh ? '特效' : 'Effects'}</h3>
                <div className="grid grid-cols-2 gap-2">
                  {EFFECT_TYPES.map((effect) => (
                    <Button
                      key={effect.value}
                      variant="outline"
                      size="sm"
                      className="border-white/10 justify-start"
                      onClick={() => addEffect(selectedClip.id, effect.value)}
                    >
                      {effect.icon}
                      <span className="ml-2">{effect.label}</span>
                    </Button>
                  ))}
                </div>
              </div>
            </>
          ) : (
            <div className="text-center text-gray-500 py-8">
              <Scissors className="w-12 h-12 mx-auto mb-2" />
              <p className="text-sm">{isZh ? '选择片段以编辑' : 'Select a clip to edit'}</p>
            </div>
          )}
        </div>
      </div>

      {/* 底部时间轴 */}
      <div className="h-48 border-t border-white/10 bg-slate-900/50 flex flex-col">
        {/* 时间轴工具栏 */}
        <div className="h-8 border-b border-white/10 flex items-center px-4 gap-2">
          <Button variant="ghost" size="sm" className="h-6 px-2">
            <Plus className="w-3 h-3 mr-1" />
            {isZh ? '添加轨道' : 'Add Track'}
          </Button>
          <div className="flex-1" />
          <div className="flex items-center gap-2">
            <span className="text-xs text-gray-400">{isZh ? '缩放' : 'Zoom'}</span>
            <Slider value={[zoom * 100]} onValueChange={(v) => setZoom(v[0] / 100)} min={10} max={200} className="w-24" />
          </div>
        </div>

        {/* 轨道列表 */}
        <div ref={timelineRef} className="flex-1 overflow-x-auto overflow-y-hidden">
          <div className="min-w-full p-4 space-y-2" style={{ width: `${duration * 50 * zoom}px` }}>
            {project.tracks.map((track, trackIndex) => (
              <div key={track.id} className="flex items-center gap-2 h-12">
                {/* 轨道标签 */}
                <div className="w-32 flex-shrink-0 flex items-center gap-2 px-2 py-1 bg-slate-800 rounded text-xs">
                  {track.type === 'video' && <Film className="w-3 h-3" />}
                  {track.type === 'audio' && <Music className="w-3 h-3" />}
                  {track.type === 'text' && <Type className="w-3 h-3" />}
                  <span className="truncate">{track.name}</span>
                </div>

                {/* 轨道内容 */}
                <div className="flex-1 h-full bg-slate-800/50 rounded relative">
                  {track.clips.map((clip) => (
                    <motion.div
                      key={clip.id}
                      layoutId={clip.id}
                      className={cn(
                        'absolute h-full rounded cursor-pointer overflow-hidden',
                        selectedClip?.id === clip.id
                          ? 'bg-pink-500/30 border-2 border-pink-500'
                          : 'bg-pink-500/20 border border-pink-500/50 hover:bg-pink-500/30'
                      )}
                      style={{
                        left: `${(clip.startTime / duration) * 100}%`,
                        width: `${(clip.duration / duration) * 100}%`,
                      }}
                      onClick={() => setSelectedClip(clip)}
                    >
                      <div className="px-2 py-1 text-xs truncate text-white">{clip.name}</div>
                    </motion.div>
                  ))}

                  {/* 播放头 */}
                  <div
                    className="absolute top-0 bottom-0 w-px bg-yellow-400 z-10"
                    style={{ left: `${(currentTime / duration) * 100}%` }}
                  >
                    <div className="absolute -top-1 -left-1.5 w-3 h-3 bg-yellow-400 rounded-full" />
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* 时间轴标尺 */}
        <div className="h-6 border-t border-white/10 flex items-center px-4" style={{ paddingLeft: '144px' }}>
          <div className="flex-1 relative">
            {Array.from({ length: Math.ceil(duration / 5) + 1 }).map((_, i) => (
              <div
                key={i}
                className="absolute text-xs text-gray-500"
                style={{ left: `${(i * 5 / duration) * 100}%` }}
              >
                {formatTime(i * 5)}
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

export default VideoEditor;

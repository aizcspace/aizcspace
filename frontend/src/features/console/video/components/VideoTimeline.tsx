/**
 * 视频编辑器 - 时间轴组件
 */

import { useState, useRef, useCallback } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import {
  Film,
  Music,
  Type,
  Wand2,
  Plus,
  Trash2,
  Scissors,
  Copy,
  GripVertical,
  Volume2,
  VolumeX,
  Eye,
  EyeOff,
  Lock,
  Unlock,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Slider } from '@/components/ui/slider';
import { cn } from '@/lib/utils';
import type { VideoTrack, VideoClip, TrackType } from '../types';

interface TimelineProps {
  tracks: VideoTrack[];
  currentTime: number;
  duration: number;
  zoom: number;
  selectedClipId: string | null;
  selectedTrackId: string | null;
  onTimeChange: (time: number) => void;
  onClipSelect: (clipId: string | null) => void;
  onTrackSelect: (trackId: string | null) => void;
  onClipMove: (clipId: string, newStartTime: number) => void;
  onClipResize: (clipId: string, newDuration: number) => void;
  onTrackVisibilityToggle: (trackId: string) => void;
  onTrackMuteToggle: (trackId: string) => void;
}

const trackTypeIcons: Record<TrackType, React.ReactNode> = {
  video: <Film className="w-4 h-4" />,
  audio: <Music className="w-4 h-4" />,
  text: <Type className="w-4 h-4" />,
  effect: <Wand2 className="w-4 h-4" />,
};

const trackTypeColors: Record<TrackType, string> = {
  video: 'bg-blue-500',
  audio: 'bg-purple-500',
  text: 'bg-green-500',
  effect: 'bg-orange-500',
};

export default function VideoTimeline({
  tracks,
  currentTime,
  duration,
  zoom,
  selectedClipId,
  selectedTrackId,
  onTimeChange,
  onClipSelect,
  onTrackSelect,
  onClipMove,
  onClipResize,
  onTrackVisibilityToggle,
  onTrackMuteToggle,
}: TimelineProps) {
  const { isZh } = useLanguage();
  const timelineRef = useRef<HTMLDivElement>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [draggingClip, setDraggingClip] = useState<string | null>(null);
  const [resizeHandle, setResizeHandle] = useState<{ clipId: string; side: 'left' | 'right' } | null>(null);

  const pixelsPerSecond = 50 * zoom;
  const totalWidth = duration * pixelsPerSecond;

  const formatTime = (seconds: number) => {
    const mins = Math.floor(seconds / 60);
    const secs = Math.floor(seconds % 60);
    const frames = Math.floor((seconds % 1) * 30);
    return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}:${frames.toString().padStart(2, '0')}`;
  };

  const handleTimelineClick = useCallback((e: React.MouseEvent) => {
    if (!timelineRef.current || isDragging) return;
    const rect = timelineRef.current.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const time = x / pixelsPerSecond;
    onTimeChange(Math.max(0, Math.min(time, duration)));
  }, [isDragging, pixelsPerSecond, duration, onTimeChange]);

  const handleClipMouseDown = (e: React.MouseEvent, clipId: string) => {
    e.stopPropagation();
    setDraggingClip(clipId);
    setIsDragging(true);
    onClipSelect(clipId);
  };

  const handleMouseMove = useCallback((e: React.MouseEvent) => {
    if (!isDragging || !draggingClip || !timelineRef.current) return;

    const rect = timelineRef.current.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const newStartTime = x / pixelsPerSecond;
    onClipMove(draggingClip, Math.max(0, newStartTime));
  }, [isDragging, draggingClip, pixelsPerSecond, onClipMove]);

  const handleMouseUp = useCallback(() => {
    setIsDragging(false);
    setDraggingClip(null);
    setResizeHandle(null);
  }, []);

  return (
    <div className="flex flex-col h-full bg-card border-t">
      {/* Timeline Header */}
      <div className="flex items-center h-10 border-b bg-muted/50">
        {/* Track controls header */}
        <div className="w-48 flex-shrink-0 px-3 border-r flex items-center justify-between">
          <span className="text-xs font-medium text-muted-foreground">
            {isZh ? '轨道' : 'Tracks'}
          </span>
          <Button variant="ghost" size="icon" className="h-6 w-6">
            <Plus className="w-4 h-4" />
          </Button>
        </div>

        {/* Time ruler */}
        <div className="flex-1 relative overflow-hidden" style={{ width: totalWidth }}>
          {Array.from({ length: Math.ceil(duration) + 1 }).map((_, i) => (
            <div
              key={i}
              className="absolute top-0 h-full border-l border-border flex items-center px-1"
              style={{ left: i * pixelsPerSecond }}
            >
              <span className="text-xs text-muted-foreground">{formatTime(i)}</span>
            </div>
          ))}
        </div>
      </div>

      {/* Tracks */}
      <div
        ref={timelineRef}
        className="flex-1 overflow-auto relative"
        onClick={handleTimelineClick}
        onMouseMove={handleMouseMove}
        onMouseUp={handleMouseUp}
        onMouseLeave={handleMouseUp}
      >
        {/* Playhead */}
        <div
          className="absolute top-0 bottom-0 w-px bg-red-500 z-50 pointer-events-none"
          style={{ left: 192 + currentTime * pixelsPerSecond }}
        >
          <div className="absolute -top-1 -left-1.5 w-3 h-3 bg-red-500 rounded-full" />
        </div>

        {tracks.map((track) => (
          <div
            key={track.id}
            className={cn(
              'flex h-16 border-b hover:bg-muted/30 transition-colors',
              selectedTrackId === track.id && 'bg-muted/50'
            )}
            onClick={() => onTrackSelect(track.id)}
          >
            {/* Track controls */}
            <div className="w-48 flex-shrink-0 px-3 border-r flex items-center gap-2 bg-card">
              <GripVertical className="w-4 h-4 text-muted-foreground cursor-grab" />

              <div className={cn('w-6 h-6 rounded flex items-center justify-center text-white', trackTypeColors[track.type])}>
                {trackTypeIcons[track.type]}
              </div>

              <span className="text-sm font-medium flex-1 truncate">{track.name}</span>

              <div className="flex items-center gap-1">
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-6 w-6"
                  onClick={(e) => {
                    e.stopPropagation();
                    onTrackVisibilityToggle(track.id);
                  }}
                >
                  {track.isVisible ? <Eye className="w-3 h-3" /> : <EyeOff className="w-3 h-3" />}
                </Button>
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-6 w-6"
                  onClick={(e) => {
                    e.stopPropagation();
                    onTrackMuteToggle(track.id);
                  }}
                >
                  {track.isMuted ? <VolumeX className="w-3 h-3" /> : <Volume2 className="w-3 h-3" />}
                </Button>
              </div>
            </div>

            {/* Track content */}
            <div className="flex-1 relative" style={{ width: totalWidth, minWidth: '100%' }}>
              {/* Grid lines */}
              {Array.from({ length: Math.ceil(duration) + 1 }).map((_, i) => (
                <div
                  key={i}
                  className="absolute top-0 bottom-0 border-l border-border/50"
                  style={{ left: i * pixelsPerSecond }}
                />
              ))}

              {/* Clips */}
              {track.clips.map((clip) => (
                <div
                  key={clip.id}
                  className={cn(
                    'absolute top-2 bottom-2 rounded-md border-2 cursor-pointer overflow-hidden transition-all',
                    selectedClipId === clip.id
                      ? 'border-primary ring-2 ring-primary/20'
                      : 'border-transparent hover:border-primary/50',
                    trackTypeColors[track.type] + '/20'
                  )}
                  style={{
                    left: clip.startTime * pixelsPerSecond,
                    width: (clip.endTime - clip.startTime) * pixelsPerSecond,
                    minWidth: 20,
                  }}
                  onMouseDown={(e) => handleClipMouseDown(e, clip.id)}
                >
                  {/* Clip content */}
                  <div className={cn('h-full px-2 py-1', trackTypeColors[track.type] + '/30')}>
                    <div className="flex items-center gap-1 text-xs font-medium truncate">
                      {trackTypeIcons[track.type]}
                      <span className="truncate">{clip.name}</span>
                    </div>
                    <div className="text-xs text-muted-foreground">
                      {formatTime(clip.endTime - clip.startTime)}
                    </div>
                  </div>

                  {/* Resize handles */}
                  <div
                    className="absolute left-0 top-0 bottom-0 w-2 cursor-w-resize hover:bg-primary/50"
                    onMouseDown={(e) => {
                      e.stopPropagation();
                      setResizeHandle({ clipId: clip.id, side: 'left' });
                    }}
                  />
                  <div
                    className="absolute right-0 top-0 bottom-0 w-2 cursor-e-resize hover:bg-primary/50"
                    onMouseDown={(e) => {
                      e.stopPropagation();
                      setResizeHandle({ clipId: clip.id, side: 'right' });
                    }}
                  />
                </div>
              ))}
            </div>
          </div>
        ))}
      </div>

      {/* Timeline toolbar */}
      <div className="flex items-center justify-between h-12 px-4 border-t bg-muted/50">
        <div className="flex items-center gap-2">
          <span className="text-sm font-medium">{formatTime(currentTime)}</span>
          <span className="text-muted-foreground">/</span>
          <span className="text-sm text-muted-foreground">{formatTime(duration)}</span>
        </div>

        <div className="flex items-center gap-4">
          <div className="flex items-center gap-2">
            <span className="text-xs text-muted-foreground">{isZh ? '缩放' : 'Zoom'}</span>
            <Slider
              value={[zoom]}
              onValueChange={([v]) => {}}
              min={0.5}
              max={3}
              step={0.1}
              className="w-32"
            />
          </div>
        </div>
      </div>
    </div>
  );
}

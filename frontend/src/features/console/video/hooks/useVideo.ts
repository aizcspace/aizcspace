/**
 * 视频工作台 - 自定义 Hooks
 */

import { useState, useEffect, useCallback, useRef } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  videoProjectApi,
  videoUploadApi,
  videoProcessApi,
  aiVideoApi,
  videoEditApi,
  videoAnalysisApi,
  videoPublishApi,
} from '../services/videoApi';
import type {
  VideoProject,
  VideoFile,
  UploadTask,
  TranscodeJob,
  AIVideoJob,
  VideoAnalysisResult,
  PublishConfig,
} from '../types';

// 视频项目列表 Hook
export function useVideoProjects() {
  const { toast } = useToast();
  const [projects, setProjects] = useState<VideoProject[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchProjects = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const data = await videoProjectApi.list();
      setProjects(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch projects');
      toast({
        title: 'Error',
        description: 'Failed to fetch video projects',
        variant: 'destructive',
      });
    } finally {
      setIsLoading(false);
    }
  }, [toast]);

  useEffect(() => {
    fetchProjects();
  }, [fetchProjects]);

  const createProject = useCallback(
    async (data: Partial<VideoProject>) => {
      try {
        const newProject = await videoProjectApi.create(data);
        setProjects((prev) => [newProject, ...prev]);
        toast({
          title: 'Success',
          description: 'Project created successfully',
        });
        return newProject;
      } catch (err) {
        toast({
          title: 'Error',
          description: err instanceof Error ? err.message : 'Failed to create project',
          variant: 'destructive',
        });
        throw err;
      }
    },
    [toast]
  );

  const deleteProject = useCallback(
    async (id: string) => {
      try {
        await videoProjectApi.delete(id);
        setProjects((prev) => prev.filter((p) => p.id !== id));
        toast({
          title: 'Success',
          description: 'Project deleted successfully',
        });
      } catch (err) {
        toast({
          title: 'Error',
          description: err instanceof Error ? err.message : 'Failed to delete project',
          variant: 'destructive',
        });
        throw err;
      }
    },
    [toast]
  );

  return {
    projects,
    isLoading,
    error,
    refetch: fetchProjects,
    createProject,
    deleteProject,
  };
}

// 视频上传 Hook
export function useVideoUpload() {
  const { toast } = useToast();
  const { isZh } = useLanguage();
  const [tasks, setTasks] = useState<UploadTask[]>([]);
  const [isUploading, setIsUploading] = useState(false);

  const uploadFile = useCallback(
    async (file: File, onProgress?: (progress: number) => void) => {
      const task: UploadTask = {
        id: Math.random().toString(36).substr(2, 9),
        file,
        progress: 0,
        status: 'pending',
        chunkSize: 5 * 1024 * 1024,
        totalChunks: Math.ceil(file.size / (5 * 1024 * 1024)),
        uploadedChunks: [],
        retryCount: 0,
      };

      setTasks((prev) => [...prev, task]);
      setIsUploading(true);

      try {
        // 初始化上传
        const initResponse = await videoUploadApi.initUpload(file);
        task.videoId = initResponse.videoId;
        task.status = 'uploading';
        setTasks((prev) => prev.map((t) => (t.id === task.id ? task : t)));

        // 上传分片
        const chunkSize = 5 * 1024 * 1024;
        const totalChunks = Math.ceil(file.size / chunkSize);

        for (let i = 0; i < totalChunks; i++) {
          const start = i * chunkSize;
          const end = Math.min(start + chunkSize, file.size);
          const chunk = file.slice(start, end);

          await videoUploadApi.uploadChunk(initResponse.uploadId, i, chunk, (chunkProgress) => {
            const totalProgress = ((i + chunkProgress / 100) / totalChunks) * 100;
            task.progress = Math.round(totalProgress);
            setTasks((prev) => prev.map((t) => (t.id === task.id ? task : t)));
            onProgress?.(totalProgress);
          });

          task.uploadedChunks.push(i);
          setTasks((prev) => prev.map((t) => (t.id === task.id ? task : t)));
        }

        // 完成上传
        const videoFile = await videoUploadApi.completeUpload(initResponse.uploadId);
        task.status = 'completed';
        task.progress = 100;
        setTasks((prev) => prev.map((t) => (t.id === task.id ? task : t)));
        setIsUploading(false);

        toast({
          title: isZh ? '上传完成' : 'Upload Complete',
          description: `${file.name} ${isZh ? '上传成功' : 'uploaded successfully'}`,
        });

        return videoFile;
      } catch (error) {
        task.status = 'error';
        task.error = error instanceof Error ? error.message : 'Upload failed';
        setTasks((prev) => prev.map((t) => (t.id === task.id ? task : t)));
        setIsUploading(false);

        toast({
          title: isZh ? '上传失败' : 'Upload Failed',
          description: task.error,
          variant: 'destructive',
        });

        throw error;
      }
    },
    [toast, isZh]
  );

  const cancelUpload = useCallback(
    async (taskId: string) => {
      const task = tasks.find((t) => t.id === taskId);
      if (task?.videoId) {
        try {
          await videoUploadApi.cancelUpload(task.videoId);
          setTasks((prev) => prev.filter((t) => t.id !== taskId));
          toast({
            title: isZh ? '已取消' : 'Cancelled',
            description: isZh ? '上传已取消' : 'Upload cancelled',
          });
        } catch (error) {
          toast({
            title: isZh ? '取消失败' : 'Cancel Failed',
            variant: 'destructive',
          });
        }
      }
    },
    [tasks, toast, isZh]
  );

  const removeTask = useCallback((taskId: string) => {
    setTasks((prev) => prev.filter((t) => t.id !== taskId));
  }, []);

  return {
    tasks,
    isUploading,
    uploadFile,
    cancelUpload,
    removeTask,
  };
}

// 视频处理 Hook
export function useVideoProcess(videoId: string) {
  const { toast } = useToast();
  const { isZh } = useLanguage();
  const [jobs, setJobs] = useState<TranscodeJob[]>([]);
  const [isProcessing, setIsProcessing] = useState(false);

  const fetchJobs = useCallback(async () => {
    try {
      const data = await videoProcessApi.listTranscodes(videoId);
      setJobs(data);
    } catch (error) {
      console.error('Failed to fetch transcode jobs:', error);
    }
  }, [videoId]);

  useEffect(() => {
    fetchJobs();
  }, [fetchJobs]);

  const createTranscode = useCallback(
    async (config: any) => {
      setIsProcessing(true);
      try {
        const job = await videoProcessApi.createTranscode(videoId, config);
        setJobs((prev) => [job, ...prev]);

        // 轮询进度
        const poll = async () => {
          const status = await videoProcessApi.getTranscodeStatus(job.id);
          setJobs((prev) =>
            prev.map((j) => (j.id === job.id ? { ...j, progress: status.progress, status: status.status } : j))
          );

          if (status.status === 'processing' || status.status === 'queued') {
            setTimeout(poll, 2000);
          } else if (status.status === 'completed') {
            setIsProcessing(false);
            toast({
              title: isZh ? '转码完成' : 'Transcoding Complete',
              description: isZh ? '视频转码已成功完成' : 'Video transcoding completed successfully',
            });
          } else {
            setIsProcessing(false);
            toast({
              title: isZh ? '转码失败' : 'Transcoding Failed',
              description: status.error,
              variant: 'destructive',
            });
          }
        };

        poll();
        return job;
      } catch (error) {
        setIsProcessing(false);
        toast({
          title: isZh ? '转码失败' : 'Transcoding Failed',
          description: error instanceof Error ? error.message : 'Unknown error',
          variant: 'destructive',
        });
        throw error;
      }
    },
    [videoId, toast, isZh]
  );

  return {
    jobs,
    isProcessing,
    createTranscode,
    refetch: fetchJobs,
  };
}

// AI视频生成 Hook
export function useAIVideoGeneration() {
  const { toast } = useToast();
  const { isZh } = useLanguage();
  const [jobs, setJobs] = useState<AIVideoJob[]>([]);
  const [currentJob, setCurrentJob] = useState<AIVideoJob | null>(null);
  const [isGenerating, setIsGenerating] = useState(false);

  const fetchJobs = useCallback(async () => {
    try {
      const data = await aiVideoApi.listJobs();
      setJobs(data);
    } catch (error) {
      console.error('Failed to fetch AI video jobs:', error);
    }
  }, []);

  useEffect(() => {
    fetchJobs();
  }, [fetchJobs]);

  const generateTextToVideo = useCallback(
    async (request: any) => {
      setIsGenerating(true);
      try {
        const job = await aiVideoApi.textToVideo(request);
        setCurrentJob(job);
        setJobs((prev) => [job, ...prev]);

        // 轮询进度
        const poll = async () => {
          const status = await aiVideoApi.getJobStatus(job.id);
          setCurrentJob(status);

          if (status.status === 'processing' || status.status === 'queued') {
            setTimeout(poll, 3000);
          } else if (status.status === 'completed') {
            setIsGenerating(false);
            toast({
              title: isZh ? '生成完成' : 'Generation Complete',
              description: isZh ? 'AI视频已生成成功' : 'AI video generated successfully',
            });
          } else {
            setIsGenerating(false);
            toast({
              title: isZh ? '生成失败' : 'Generation Failed',
              description: status.error,
              variant: 'destructive',
            });
          }
        };

        poll();
        return job;
      } catch (error) {
        setIsGenerating(false);
        toast({
          title: isZh ? '生成失败' : 'Generation Failed',
          description: error instanceof Error ? error.message : 'Unknown error',
          variant: 'destructive',
        });
        throw error;
      }
    },
    [toast, isZh]
  );

  const cancelJob = useCallback(
    async (jobId: string) => {
      try {
        await aiVideoApi.cancelJob(jobId);
        setIsGenerating(false);
        toast({
          title: isZh ? '已取消' : 'Cancelled',
          description: isZh ? '生成任务已取消' : 'Generation task cancelled',
        });
      } catch (error) {
        toast({
          title: isZh ? '取消失败' : 'Cancel Failed',
          variant: 'destructive',
        });
      }
    },
    [toast, isZh]
  );

  return {
    jobs,
    currentJob,
    isGenerating,
    generateTextToVideo,
    cancelJob,
    refetch: fetchJobs,
  };
}

// 视频分析 Hook
export function useVideoAnalysis(videoId?: string) {
  const { toast } = useToast();
  const { isZh } = useLanguage();
  const [result, setResult] = useState<VideoAnalysisResult | null>(null);
  const [isAnalyzing, setIsAnalyzing] = useState(false);
  const [progress, setProgress] = useState(0);

  const analyze = useCallback(
    async (options: any) => {
      if (!videoId) return;

      setIsAnalyzing(true);
      setProgress(0);
      setResult(null);

      try {
        const analysis = await videoAnalysisApi.analyze(videoId, options);
        setResult(analysis);

        // 轮询进度
        const poll = async () => {
          const status = await videoAnalysisApi.getProgress(analysis.id);
          setProgress(status.progress);

          if (status.status === 'processing' || status.status === 'queued') {
            setTimeout(poll, 1000);
          } else if (status.status === 'completed') {
            const finalResult = await videoAnalysisApi.getResult(analysis.id);
            setResult(finalResult);
            setIsAnalyzing(false);
            toast({
              title: isZh ? '分析完成' : 'Analysis Complete',
              description: isZh ? '视频分析已成功完成' : 'Video analysis completed successfully',
            });
          } else {
            setIsAnalyzing(false);
            toast({
              title: isZh ? '分析失败' : 'Analysis Failed',
              variant: 'destructive',
            });
          }
        };

        poll();
        return analysis;
      } catch (error) {
        setIsAnalyzing(false);
        toast({
          title: isZh ? '分析失败' : 'Analysis Failed',
          description: error instanceof Error ? error.message : 'Unknown error',
          variant: 'destructive',
        });
        throw error;
      }
    },
    [videoId, toast, isZh]
  );

  return {
    result,
    isAnalyzing,
    progress,
    analyze,
  };
}

// 视频发布 Hook
export function useVideoPublish(videoId?: string) {
  const { toast } = useToast();
  const { isZh } = useLanguage();
  const [isPublishing, setIsPublishing] = useState(false);
  const [progress, setProgress] = useState(0);

  const publish = useCallback(
    async (config: PublishConfig) => {
      if (!videoId) {
        toast({
          title: isZh ? '错误' : 'Error',
          description: isZh ? '请先选择视频' : 'Please select a video first',
          variant: 'destructive',
        });
        return;
      }

      setIsPublishing(true);
      setProgress(0);

      try {
        const result = await videoPublishApi.publish(videoId, config);

        // 轮询状态
        const poll = async () => {
          const status = await videoPublishApi.getStatus(result.publishId);
          const completedCount = status.platforms.filter(
            (p) => p.status === 'published' || p.status === 'failed'
          ).length;
          setProgress((completedCount / status.platforms.length) * 100);

          if (completedCount === status.platforms.length) {
            setIsPublishing(false);
            toast({
              title: isZh ? '发布完成' : 'Publish Complete',
              description: isZh ? '视频已成功发布' : 'Video has been published successfully',
            });
            return status;
          } else {
            setTimeout(poll, 2000);
          }
        };

        return poll();
      } catch (error) {
        setIsPublishing(false);
        toast({
          title: isZh ? '发布失败' : 'Publish Failed',
          description: error instanceof Error ? error.message : 'Unknown error',
          variant: 'destructive',
        });
        throw error;
      }
    },
    [videoId, toast, isZh]
  );

  const getShareUrl = useCallback(async () => {
    if (!videoId) return '';

    try {
      const result = await videoPublishApi.getShareUrl(videoId);
      return result.url;
    } catch (error) {
      toast({
        title: isZh ? '获取链接失败' : 'Failed to get link',
        variant: 'destructive',
      });
      return '';
    }
  }, [videoId, toast, isZh]);

  return {
    isPublishing,
    progress,
    publish,
    getShareUrl,
  };
}

// 视频播放器 Hook
export function useVideoPlayer(videoUrl?: string) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const [isPlaying, setIsPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [volume, setVolume] = useState(1);
  const [isMuted, setIsMuted] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);

  const togglePlay = useCallback(() => {
    if (videoRef.current) {
      if (isPlaying) {
        videoRef.current.pause();
      } else {
        videoRef.current.play();
      }
      setIsPlaying(!isPlaying);
    }
  }, [isPlaying]);

  const seek = useCallback((time: number) => {
    if (videoRef.current) {
      videoRef.current.currentTime = time;
      setCurrentTime(time);
    }
  }, []);

  const setVolumeLevel = useCallback((level: number) => {
    if (videoRef.current) {
      videoRef.current.volume = level;
      setVolume(level);
    }
  }, []);

  const toggleMute = useCallback(() => {
    if (videoRef.current) {
      videoRef.current.muted = !isMuted;
      setIsMuted(!isMuted);
    }
  }, [isMuted]);

  const toggleFullscreen = useCallback(() => {
    if (videoRef.current) {
      if (!isFullscreen) {
        videoRef.current.requestFullscreen?.();
      } else {
        document.exitFullscreen?.();
      }
      setIsFullscreen(!isFullscreen);
    }
  }, [isFullscreen]);

  useEffect(() => {
    const video = videoRef.current;
    if (!video) return;

    const handleTimeUpdate = () => setCurrentTime(video.currentTime);
    const handleLoadedMetadata = () => setDuration(video.duration);
    const handleEnded = () => setIsPlaying(false);

    video.addEventListener('timeupdate', handleTimeUpdate);
    video.addEventListener('loadedmetadata', handleLoadedMetadata);
    video.addEventListener('ended', handleEnded);

    return () => {
      video.removeEventListener('timeupdate', handleTimeUpdate);
      video.removeEventListener('loadedmetadata', handleLoadedMetadata);
      video.removeEventListener('ended', handleEnded);
    };
  }, []);

  return {
    videoRef,
    isPlaying,
    currentTime,
    duration,
    volume,
    isMuted,
    isFullscreen,
    togglePlay,
    seek,
    setVolume: setVolumeLevel,
    toggleMute,
    toggleFullscreen,
  };
}

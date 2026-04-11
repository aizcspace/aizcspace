import React, { useState, useEffect, useRef } from 'react';
import { Button } from './ui/button';
import { Badge } from './ui/badge';
import { 
  Video, 
  VideoOff, 
  Mic, 
  MicOff, 
  Phone, 
  Settings, 
  Users, 
  Share2, 
  Maximize,
  Minimize,
  MessageSquare,
  Shield
} from 'lucide-react';
import { useLanguage } from '../context/LanguageContext';

interface VideoMeetingProps {
  meetingId: string;
  meetingTitle: string;
  participants: string[];
  onLeaveMeeting: () => void;
  isHost?: boolean;
}

export const VideoMeeting: React.FC<VideoMeetingProps> = ({
  meetingId,
  meetingTitle,
  participants,
  onLeaveMeeting,
  isHost = false
}) => {
  const { isZh } = useLanguage();
  const [isVideoOn, setIsVideoOn] = useState(true);
  const [isMuted, setIsMuted] = useState(false);
  const [isScreenSharing, setIsScreenSharing] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [showParticipants, setShowParticipants] = useState(false);
  const [showSettings, setShowSettings] = useState(false);
  const [meetingTime, setMeetingTime] = useState(0);
  const [isRecording, setIsRecording] = useState(false);
  
  const videoRef = useRef<HTMLVideoElement>(null);
  const screenShareRef = useRef<HTMLVideoElement>(null);
  const intervalRef = useRef<NodeJS.Timeout | null>(null);

  // 模拟视频流
  useEffect(() => {
    if (videoRef.current) {
      // 这里应该连接真实的视频流
      // 现在只是模拟
      videoRef.current.srcObject = null;
      
      // 模拟视频流
      const canvas = document.createElement('canvas');
      canvas.width = 640;
      canvas.height = 480;
      const ctx = canvas.getContext('2d');
      
      const drawFrame = () => {
        if (ctx) {
          // 绘制渐变背景
          const gradient = ctx.createLinearGradient(0, 0, canvas.width, canvas.height);
          gradient.addColorStop(0, '#667eea');
          gradient.addColorStop(1, '#764ba2');
          ctx.fillStyle = gradient;
          ctx.fillRect(0, 0, canvas.width, canvas.height);
          
          // 绘制文字
          ctx.fillStyle = 'white';
          ctx.font = '24px Arial';
          ctx.textAlign = 'center';
          ctx.fillText('视频会议', canvas.width / 2, canvas.height / 2);
          ctx.fillText(meetingTitle, canvas.width / 2, canvas.height / 2 + 40);
        }
        
        if (videoRef.current) {
          videoRef.current.srcObject = canvas.captureStream(30);
        }
        
        requestAnimationFrame(drawFrame);
      };
      
      drawFrame();
    }
  }, [meetingTitle]);

  // 会议计时器
  useEffect(() => {
    intervalRef.current = setInterval(() => {
      setMeetingTime(prev => prev + 1);
    }, 1000);

    return () => {
      if (intervalRef.current) {
        clearInterval(intervalRef.current);
      }
    };
  }, []);

  const formatTime = (seconds: number) => {
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    const secs = seconds % 60;
    
    if (hours > 0) {
      return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
    }
    return `${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
  };

  const toggleVideo = () => {
    setIsVideoOn(!isVideoOn);
  };

  const toggleMute = () => {
    setIsMuted(!isMuted);
  };

  const toggleScreenShare = async () => {
    if (!isScreenSharing) {
      try {
        const stream = await navigator.mediaDevices.getDisplayMedia({
          video: true,
          audio: true
        });
        
        if (screenShareRef.current) {
          screenShareRef.current.srcObject = stream;
        }
        setIsScreenSharing(true);
      } catch (error) {
        console.error('屏幕共享失败:', error);
      }
    } else {
      if (screenShareRef.current) {
        const stream = screenShareRef.current.srcObject as MediaStream;
        if (stream) {
          stream.getTracks().forEach(track => track.stop());
        }
        screenShareRef.current.srcObject = null;
      }
      setIsScreenSharing(false);
    }
  };

  const toggleFullscreen = () => {
    if (!document.fullscreenElement) {
      document.documentElement.requestFullscreen();
      setIsFullscreen(true);
    } else {
      document.exitFullscreen();
      setIsFullscreen(false);
    }
  };

  const toggleRecording = () => {
    setIsRecording(!isRecording);
  };

  return (
    <div className={`fixed inset-0 bg-black z-50 ${isFullscreen ? '' : 'p-4'}`}>
      <div className="h-full flex flex-col">
        {/* 会议头部 */}
        <div className="bg-gray-900 text-white p-4 flex items-center justify-between">
          <div className="flex items-center space-x-4">
            <div className="flex items-center space-x-2">
              <div className="w-3 h-3 bg-red-500 rounded-full animate-pulse"></div>
              <span className="text-sm font-medium">
                {isZh ? '正在录制' : 'Recording'}
              </span>
            </div>
            <div className="text-sm">
              {meetingTitle}
            </div>
            <Badge variant="secondary" className="bg-green-600 text-white">
              {meetingId}
            </Badge>
          </div>
          
          <div className="flex items-center space-x-2">
            <div className="text-sm font-mono">
              {formatTime(meetingTime)}
            </div>
            <Button
              variant="ghost"
              size="sm"
              onClick={toggleFullscreen}
              className="text-white hover:bg-gray-700"
            >
              {isFullscreen ? <Minimize className="w-4 h-4" /> : <Maximize className="w-4 h-4" />}
            </Button>
          </div>
        </div>

        {/* 视频区域 */}
        <div className="flex-1 relative bg-gray-800">
          {/* 主视频 */}
          <div className="absolute inset-0 flex items-center justify-center">
            {isVideoOn ? (
              <video
                ref={videoRef}
                autoPlay
                muted
                className="w-full h-full object-cover"
              />
            ) : (
              <div className="w-full h-full bg-gray-700 flex items-center justify-center">
                <div className="text-center text-white">
                  <VideoOff className="w-16 h-16 mx-auto mb-4 opacity-50" />
                  <p className="text-lg">
                    {isZh ? '摄像头已关闭' : 'Camera is off'}
                  </p>
                </div>
              </div>
            )}
          </div>

          {/* 屏幕共享 */}
          {isScreenSharing && (
            <div className="absolute top-4 right-4 w-80 h-48 bg-gray-900 rounded-lg overflow-hidden">
              <video
                ref={screenShareRef}
                autoPlay
                muted
                className="w-full h-full object-cover"
              />
              <div className="absolute top-2 left-2 bg-red-600 text-white text-xs px-2 py-1 rounded">
                {isZh ? '屏幕共享' : 'Screen Share'}
              </div>
            </div>
          )}

          {/* 参与者列表 */}
          {showParticipants && (
            <div className="absolute top-4 left-4 w-80 bg-gray-900 bg-opacity-90 rounded-lg p-4">
              <div className="flex items-center justify-between mb-3">
                <h3 className="text-white font-medium">
                  {isZh ? '参与者' : 'Participants'} ({participants.length})
                </h3>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => setShowParticipants(false)}
                  className="text-white hover:bg-gray-700"
                >
                  ×
                </Button>
              </div>
              <div className="space-y-2">
                {participants.map((participant, index) => (
                  <div key={index} className="flex items-center space-x-3 text-white">
                    <div className="w-8 h-8 bg-blue-500 rounded-full flex items-center justify-center text-sm font-medium">
                      {participant.charAt(0)}
                    </div>
                    <span className="text-sm">{participant}</span>
                    {index === 0 && (
                      <Badge variant="secondary" className="bg-yellow-600 text-white text-xs">
                        {isZh ? '主持人' : 'Host'}
                      </Badge>
                    )}
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        {/* 控制栏 */}
        <div className="bg-gray-900 text-white p-4">
          <div className="flex items-center justify-center space-x-4">
            {/* 静音按钮 */}
            <Button
              variant={isMuted ? "destructive" : "ghost"}
              size="lg"
              onClick={toggleMute}
              className="rounded-full w-12 h-12"
            >
              {isMuted ? <MicOff className="w-6 h-6" /> : <Mic className="w-6 h-6" />}
            </Button>

            {/* 视频按钮 */}
            <Button
              variant={isVideoOn ? "ghost" : "destructive"}
              size="lg"
              onClick={toggleVideo}
              className="rounded-full w-12 h-12"
            >
              {isVideoOn ? <Video className="w-6 h-6" /> : <VideoOff className="w-6 h-6" />}
            </Button>

            {/* 屏幕共享按钮 */}
            <Button
              variant={isScreenSharing ? "default" : "ghost"}
              size="lg"
              onClick={toggleScreenShare}
              className="rounded-full w-12 h-12"
            >
              <Share2 className="w-6 h-6" />
            </Button>

            {/* 参与者按钮 */}
            <Button
              variant="ghost"
              size="lg"
              onClick={() => setShowParticipants(!showParticipants)}
              className="rounded-full w-12 h-12"
            >
              <Users className="w-6 h-6" />
            </Button>

            {/* 聊天按钮 */}
            <Button
              variant="ghost"
              size="lg"
              className="rounded-full w-12 h-12"
            >
              <MessageSquare className="w-6 h-6" />
            </Button>

            {/* 设置按钮 */}
            <Button
              variant="ghost"
              size="lg"
              onClick={() => setShowSettings(!showSettings)}
              className="rounded-full w-12 h-12"
            >
              <Settings className="w-6 h-6" />
            </Button>

            {/* 离开会议按钮 */}
            <Button
              variant="destructive"
              size="lg"
              onClick={onLeaveMeeting}
              className="rounded-full w-12 h-12"
            >
              <Phone className="w-6 h-6" />
            </Button>
          </div>

          {/* 底部信息栏 */}
          <div className="flex items-center justify-between mt-4 text-sm text-gray-400">
            <div className="flex items-center space-x-4">
              <div className="flex items-center space-x-2">
                <Shield className="w-4 h-4 text-green-500" />
                <span>{isZh ? '端到端加密' : 'End-to-end encrypted'}</span>
              </div>
              <div className="flex items-center space-x-2">
                <div className="w-2 h-2 bg-green-500 rounded-full"></div>
                <span>{isZh ? '连接稳定' : 'Connection stable'}</span>
              </div>
            </div>
            
            <div className="flex items-center space-x-4">
              {isHost && (
                <Button
                  variant={isRecording ? "destructive" : "outline"}
                  size="sm"
                  onClick={toggleRecording}
                  className="text-white border-white hover:bg-white hover:text-black"
                >
                  {isRecording ? (
                    <>
                      <div className="w-2 h-2 bg-white rounded-full mr-2 animate-pulse"></div>
                      {isZh ? '停止录制' : 'Stop Recording'}
                    </>
                  ) : (
                    <>
                      <div className="w-2 h-2 bg-red-500 rounded-full mr-2"></div>
                      {isZh ? '开始录制' : 'Start Recording'}
                    </>
                  )}
                </Button>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default VideoMeeting;

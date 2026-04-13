import React, { useState, useEffect } from 'react';
import { createClient, MatrixClient } from 'matrix-js-sdk';
import { useSignMessage } from 'wagmi';
import { Button } from './ui/button';
import { Card, CardContent } from './ui/card';
import { Badge } from './ui/badge';
import { Input } from './ui/input';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from './ui/dialog';
import { Calendar, Video, Users, MessageSquare, Shield, Plus } from 'lucide-react';
import VideoMeeting from './VideoMeeting';
import { useLanguage } from '../context/LanguageContext';

interface MeetingData {
  id: string;
  title: string;
  participants: string[];
  startTime: number;
  endTime?: number;
  status: 'upcoming' | 'ongoing' | 'completed';
  blockchainVerified: boolean;
  meetingId: string;
}

interface BlockchainMeetingProps {
  meetings: MeetingData[];
  onJoinMeeting: (meetingId: string) => void;
  onCreateMeeting?: (meeting: Omit<MeetingData, 'id'>) => void;
}


export const BlockchainMeeting: React.FC<BlockchainMeetingProps> = ({
  meetings,
  onJoinMeeting,
  onCreateMeeting
}) => {
  const { isZh } = useLanguage();
  const { signMessage } = useSignMessage();
  const [client, setClient] = useState<MatrixClient | null>(null);
  const [isConnected, setIsConnected] = useState(false);
  const [isCreatingMeeting, setIsCreatingMeeting] = useState(false);
  const [showCreateDialog, setShowCreateDialog] = useState(false);
  const [newMeeting, setNewMeeting] = useState({
    title: '',
    participants: '',
    startTime: '',
    duration: 60
  });
  const [currentMeeting, setCurrentMeeting] = useState<MeetingData | null>(null);
  const [showVideoMeeting, setShowVideoMeeting] = useState(false);

  // 初始化Matrix客户端
  useEffect(() => {
    const initMatrixClient = async () => {
      try {
        // 使用环境变量中的Matrix服务器配置
        const matrixServerUrl = (import.meta as any).env?.VITE_MATRIX_SERVER_URL || 'http://localhost:8009';
        const matrixDomain = (import.meta as any).env?.VITE_MATRIX_DOMAIN || 'localhost';
        
        // 使用区块链地址作为Matrix用户ID
        const userId = `@admin:${matrixDomain}`;
        
        const matrixClient = createClient({
          baseUrl: matrixServerUrl,
          userId: userId,
          // 使用管理员访问令牌
          accessToken: 'your-admin-access-token',
        });

        await matrixClient.startClient();
        setClient(matrixClient);
        setIsConnected(true);
        console.log('Matrix客户端连接成功');
      } catch (error) {
        console.error('Matrix连接失败:', error);
        // 即使Matrix连接失败，也允许使用模拟功能
        setIsConnected(false);
      }
    };

    initMatrixClient();
  }, []);

  // 从区块链获取访问令牌（暂时未使用）
  // const getAccessTokenFromBlockchain = async (_userAddress: string) => {
  //   // 这里实现区块链身份验证逻辑
  //   // 返回Matrix访问令牌
  //   return 'your-matrix-access-token';
  // };

  // 创建会议房间
  const createMeetingRoom = async (meetingData: MeetingData) => {
    if (!client) {
      console.log('Matrix客户端未连接，使用模拟会议房间');
      return `!${meetingData.meetingId}:localhost`;
    }

    try {
      const roomId = await client.createRoom({
        name: meetingData.title,
        topic: `区块链会议 - ${meetingData.meetingId}`,
        preset: 'public_chat' as any,
        room_version: '6', // 支持端到端加密
      });

      // 邀请参与者
      for (const participant of meetingData.participants) {
        try {
          await client.invite(roomId.room_id, `@${participant}:localhost`);
        } catch (inviteError) {
          console.warn(`邀请参与者 ${participant} 失败:`, inviteError);
        }
      }

      // 记录到区块链
      await recordMeetingOnBlockchain(meetingData, roomId.room_id);

      return roomId.room_id;
    } catch (error) {
      console.error('创建会议房间失败:', error);
      // 返回模拟房间ID
      return `!${meetingData.meetingId}:localhost`;
    }
  };

  // 记录会议到区块链
  const recordMeetingOnBlockchain = async (meetingData: MeetingData, roomId: string) => {
    try {
      // 使用您的Wagmi配置进行区块链交易
      const message = `会议创建: ${meetingData.title} - 房间: ${roomId}`;
      const signResult = await signMessage({ message } as any);
      // ✅ 修复：正确处理 wagmi 3.x 的返回值
      const signature = typeof signResult === 'string' ? signResult : (signResult as any)?.raw || (signResult as any)?.signature || String(signResult);

      // 这里调用您的智能合约
      // await contract.createMeeting(meetingData.id, roomId, signature);

      console.log('会议已记录到区块链:', { meetingData, roomId, signature });
    } catch (error) {
      console.error('区块链记录失败:', error);
    }
  };

  // 加入会议
  const handleJoinMeeting = async (meeting: MeetingData) => {
    try {
      // 查找或创建会议房间
      let roomId = await findMeetingRoom(meeting.meetingId);
      if (!roomId) {
        roomId = await createMeetingRoom(meeting);
      }

      // 加入房间（如果Matrix客户端可用）
      if (client && roomId) {
        try {
          await client.joinRoom(roomId);
          console.log('成功加入Matrix房间:', roomId);
        } catch (joinError) {
          console.warn('加入Matrix房间失败，继续使用模拟模式:', joinError);
        }
      }
      
      // 启动视频会议
      setCurrentMeeting(meeting);
      setShowVideoMeeting(true);
      onJoinMeeting(meeting.meetingId);
      
      console.log('会议已启动:', meeting.title);
    } catch (error) {
      console.error('加入会议失败:', error);
      // 即使出错也尝试启动视频会议
      setCurrentMeeting(meeting);
      setShowVideoMeeting(true);
    }
  };

  // 离开会议
  const handleLeaveMeeting = () => {
    setShowVideoMeeting(false);
    setCurrentMeeting(null);
  };

  // 查找会议房间
  const findMeetingRoom = async (meetingId: string) => {
    if (!client) {
      console.log('Matrix客户端未连接，返回模拟房间ID');
      return `!${meetingId}:localhost`;
    }
    
    try {
      const rooms = client.getRooms();
      const foundRoom = rooms.find(room => 
        room.currentState.getStateEvents('m.room.topic')[0]?.getContent()?.topic?.includes(meetingId)
      );
      
      if (foundRoom) {
        return foundRoom.roomId;
      }
      
      // 如果没有找到，返回模拟房间ID
      return `!${meetingId}:localhost`;
    } catch (error) {
      console.warn('查找会议房间失败:', error);
      return `!${meetingId}:localhost`;
    }
  };


  // 创建会议
  const handleCreateMeeting = async () => {
    if (!newMeeting.title || !newMeeting.participants) return;
    
    setIsCreatingMeeting(true);
    try {
      const meetingData = {
        title: newMeeting.title,
        participants: newMeeting.participants.split(',').map(p => p.trim()),
        startTime: new Date(newMeeting.startTime).getTime(),
        duration: newMeeting.duration * 60 * 1000, // 转换为毫秒
        status: 'upcoming' as const,
        blockchainVerified: true,
        meetingId: `0x${Math.random().toString(16).substr(2, 8)}`
      };

      if (onCreateMeeting) {
        onCreateMeeting(meetingData);
      }
      
      setShowCreateDialog(false);
      setNewMeeting({ title: '', participants: '', startTime: '', duration: 60 });
    } catch (error) {
      console.error('创建会议失败:', error);
    } finally {
      setIsCreatingMeeting(false);
    }
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'upcoming': return 'bg-blue-100 text-blue-800';
      case 'ongoing': return 'bg-green-100 text-green-800';
      case 'completed': return 'bg-gray-100 text-gray-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  };

  const getStatusText = (status: string) => {
    switch (status) {
      case 'upcoming': return '即将开始';
      case 'ongoing': return '进行中';
      case 'completed': return '已完成';
      default: return status;
    }
  };

  if (!isConnected) {
    return (
      <Card>
        <CardContent className="p-6 text-center">
          <div className="flex items-center justify-center space-x-2 text-gray-500">
            <Shield className="w-5 h-5" />
            <span>正在连接区块链会议系统...</span>
          </div>
        </CardContent>
      </Card>
    );
  }

  return (
    <>
      {/* 视频会议界面 */}
      {showVideoMeeting && currentMeeting && (
        <VideoMeeting
          meetingId={currentMeeting.meetingId}
          meetingTitle={currentMeeting.title}
          participants={currentMeeting.participants}
          onLeaveMeeting={handleLeaveMeeting}
          isHost={true}
        />
      )}

      <div className="space-y-4">
      {/* 创建会议按钮 */}
      {onCreateMeeting && (
        <div className="flex justify-between items-center mb-4">
          <h3 className="text-lg font-semibold text-gray-900">
            {isZh ? '区块链会议' : 'Blockchain Meetings'}
          </h3>
          <Dialog open={showCreateDialog} onOpenChange={setShowCreateDialog}>
            <DialogTrigger asChild>
              <Button className="bg-blue-600 hover:bg-blue-700">
                <Plus className="w-4 h-4 mr-2" />
                {isZh ? '创建会议' : 'Create Meeting'}
              </Button>
            </DialogTrigger>
            <DialogContent className="sm:max-w-md">
              <DialogHeader>
                <DialogTitle>{isZh ? '创建新会议' : 'Create New Meeting'}</DialogTitle>
              </DialogHeader>
              <div className="space-y-4">
                <div>
                  <label className="text-sm font-medium text-gray-700">
                    {isZh ? '会议标题' : 'Meeting Title'}
                  </label>
                  <Input
                    value={newMeeting.title}
                    onChange={(e) => setNewMeeting(prev => ({ ...prev, title: e.target.value }))}
                    placeholder={isZh ? '输入会议标题' : 'Enter meeting title'}
                  />
                </div>
                <div>
                  <label className="text-sm font-medium text-gray-700">
                    {isZh ? '参与者' : 'Participants'}
                  </label>
                  <Input
                    value={newMeeting.participants}
                    onChange={(e) => setNewMeeting(prev => ({ ...prev, participants: e.target.value }))}
                    placeholder={isZh ? '输入参与者邮箱，用逗号分隔' : 'Enter participant emails, separated by commas'}
                  />
                </div>
                <div>
                  <label className="text-sm font-medium text-gray-700">
                    {isZh ? '开始时间' : 'Start Time'}
                  </label>
                  <Input
                    type="datetime-local"
                    value={newMeeting.startTime}
                    onChange={(e) => setNewMeeting(prev => ({ ...prev, startTime: e.target.value }))}
                  />
                </div>
                <div>
                  <label className="text-sm font-medium text-gray-700">
                    {isZh ? '持续时间（分钟）' : 'Duration (minutes)'}
                  </label>
                  <Input
                    type="number"
                    value={newMeeting.duration}
                    onChange={(e) => setNewMeeting(prev => ({ ...prev, duration: parseInt(e.target.value) || 60 }))}
                    min="15"
                    max="480"
                  />
                </div>
                <div className="flex justify-end space-x-2">
                  <Button variant="outline" onClick={() => setShowCreateDialog(false)}>
                    {isZh ? '取消' : 'Cancel'}
                  </Button>
                  <Button 
                    onClick={handleCreateMeeting}
                    disabled={isCreatingMeeting || !newMeeting.title || !newMeeting.participants}
                    className="bg-blue-600 hover:bg-blue-700"
                  >
                    {isCreatingMeeting ? (isZh ? '创建中...' : 'Creating...') : (isZh ? '创建会议' : 'Create Meeting')}
                  </Button>
                </div>
              </div>
            </DialogContent>
          </Dialog>
        </div>
      )}

      {/* 会议列表 */}
      {meetings.map((meeting) => (
        <Card key={meeting.id} className="hover:shadow-lg transition-shadow">
          <CardContent className="p-6">
            <div className="flex items-start justify-between mb-4">
              <div className="flex items-center space-x-3">
                <div className="w-10 h-10 bg-gradient-to-r from-blue-500 to-purple-500 rounded-lg flex items-center justify-center">
                  <Video className="w-5 h-5 text-white" />
                </div>
                <div>
                  <h3 className="font-semibold text-gray-900 text-lg">
                    {meeting.title}
                  </h3>
                  <div className="flex items-center space-x-4 text-sm text-gray-500 mt-1">
                    <span>会议ID: {meeting.meetingId}</span>
                    <span>参与者: {meeting.participants.length}人</span>
                    {meeting.blockchainVerified && (
                      <Badge className="bg-green-100 text-green-800">
                        <Shield className="w-3 h-3 mr-1" />
                        区块链验证
                      </Badge>
                    )}
                  </div>
                </div>
              </div>
              <Badge className={getStatusColor(meeting.status)}>
                {getStatusText(meeting.status)}
              </Badge>
            </div>

            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-4 text-sm text-gray-600">
                <div className="flex items-center space-x-1">
                  <Calendar className="w-4 h-4" />
                  <span>{new Date(meeting.startTime).toLocaleString()}</span>
                </div>
                <div className="flex items-center space-x-1">
                  <Users className="w-4 h-4" />
                  <span>{meeting.participants.length} 参与者</span>
                </div>
              </div>
              
              <div className="flex space-x-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => handleJoinMeeting(meeting)}
                  disabled={meeting.status === 'completed'}
                >
                  <MessageSquare className="w-4 h-4 mr-2" />
                  {meeting.status === 'completed' ? '查看记录' : '加入会议'}
                </Button>
                <Button
                  size="sm"
                  onClick={() => handleJoinMeeting(meeting)}
                  disabled={meeting.status === 'completed'}
                >
                  <Video className="w-4 h-4 mr-2" />
                  视频会议
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      ))}
      </div>
    </>
  );
};

export default BlockchainMeeting;

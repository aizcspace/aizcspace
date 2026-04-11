import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import React, { useState } from 'react';
import { Button } from '../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';
import { Badge } from '../components/ui/badge';
import { Video, Users, MessageSquare, Calendar, Plus } from 'lucide-react';
import BlockchainMeeting from '../components/BlockchainMeeting';
import VideoMeeting from '../components/VideoMeeting';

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

const MeetingTestPage: React.FC = () => {
  const [meetings, setMeetings] = useState<MeetingData[]>([
    {
      id: '1',
      title: '项目启动会议',
      participants: ['张三', '李四', '王五'],
      startTime: Date.now() + 3600000, // 1小时后
      status: 'upcoming',
      blockchainVerified: true,
      meetingId: 'meeting-001'
    },
    {
      id: '2',
      title: '技术评审会议',
      participants: ['赵六', '钱七'],
      startTime: Date.now() - 1800000, // 30分钟前开始
      status: 'ongoing',
      blockchainVerified: true,
      meetingId: 'meeting-002'
    },
    {
      id: '3',
      title: '项目总结会议',
      participants: ['孙八', '周九', '吴十'],
      startTime: Date.now() - 7200000, // 2小时前开始
      endTime: Date.now() - 3600000, // 1小时前结束
      status: 'completed',
      blockchainVerified: true,
      meetingId: 'meeting-003'
    }
  ]);

  const [currentMeeting, setCurrentMeeting] = useState<MeetingData | null>(null);
  const [showVideoMeeting, setShowVideoMeeting] = useState(false);

  const handleJoinMeeting = (meetingId: string) => {
    const meeting = meetings.find(m => m.meetingId === meetingId);
    if (meeting) {
      setCurrentMeeting(meeting);
      setShowVideoMeeting(true);
      console.log('加入会议:', meeting.title);
    }
  };

  const handleCreateMeeting = (meeting: Omit<MeetingData, 'id'>) => {
    const newMeeting: MeetingData = {
      ...meeting,
      id: Date.now().toString(),
      meetingId: `meeting-${Date.now()}`,
      blockchainVerified: true
    };
    setMeetings(prev => [...prev, newMeeting]);
    console.log('创建会议:', newMeeting.title);
  };

  const handleLeaveMeeting = () => {
    setShowVideoMeeting(false);
    setCurrentMeeting(null);
  };

  if (showVideoMeeting && currentMeeting) {
    
  if (isLoading)  {
    return (
      <div className="space-y-4 p-6">
        <Skeleton className="h-8 w-[250px]" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-3/4" />
      </div>
    );
  }


  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="max-w-6xl mx-auto">
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900 mb-2">
            区块链会议系统测试
          </h1>
          <p className="text-gray-600">
            测试基于Matrix协议的去中心化会议系统功能
          </p>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* 会议列表 */}
          <div className="lg:col-span-2">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                  <Calendar className="w-5 h-5 text-blue-600" />
                  <span>会议列表</span>
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  {meetings.map((meeting) => (
                    <div
                      key={meeting.id}
                      className="flex items-center justify-between p-4 border rounded-lg hover:bg-gray-50"
                    >
                      <div className="flex-1">
                        <h3 className="font-semibold text-gray-900">
                          {meeting.title}
                        </h3>
                        <div className="flex items-center space-x-4 mt-2 text-sm text-gray-600">
                          <div className="flex items-center space-x-1">
                            <Users className="w-4 h-4" />
                            <span>{meeting.participants.length} 参与者</span>
                          </div>
                          <div className="flex items-center space-x-1">
                            <MessageSquare className="w-4 h-4" />
                            <span>{meeting.meetingId}</span>
                          </div>
                          <Badge
                            variant={
                              meeting.status === 'ongoing'
                                ? 'default'
                                : meeting.status === 'upcoming'
                                ? 'secondary'
                                : 'outline'
                            }
                          >
                            {meeting.status === 'ongoing'
                              ? '进行中'
                              : meeting.status === 'upcoming'
                              ? '即将开始'
                              : '已结束'}
                          </Badge>
                        </div>
                      </div>
                      <div className="flex space-x-2">
                        {meeting.status === 'ongoing' && (
                          <Button
                            onClick={() => handleJoinMeeting(meeting.meetingId)}
                            className="flex items-center space-x-1"
                          >
                            <Video className="w-4 h-4" />
                            <span>加入</span>
                          </Button>
                        )}
                        {meeting.status === 'upcoming' && (
                          <Button
                            variant="outline"
                            onClick={() => handleJoinMeeting(meeting.meetingId)}
                            className="flex items-center space-x-1"
                          >
                            <Video className="w-4 h-4" />
                            <span>预览</span>
                          </Button>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>
          </div>

          {/* 会议管理 */}
          <div className="space-y-6">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                  <Plus className="w-5 h-5 text-green-600" />
                  <span>快速操作</span>
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  <Button className="w-full" variant="outline">
                    创建新会议
                  </Button>
                  <Button className="w-full" variant="outline">
                    邀请参与者
                  </Button>
                  <Button className="w-full" variant="outline">
                    查看历史记录
                  </Button>
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>系统状态</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  <div className="flex items-center justify-between">
                    <span className="text-sm text-gray-600">Matrix服务器</span>
                    <Badge variant="outline" className="text-green-600 border-green-600">
                      在线
                    </Badge>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm text-gray-600">区块链节点</span>
                    <Badge variant="outline" className="text-green-600 border-green-600">
                      连接
                    </Badge>
                  </div>
                  <div className="flex items-center justify-between">
                    <span className="text-sm text-gray-600">TURN服务器</span>
                    <Badge variant="outline" className="text-green-600 border-green-600">
                      就绪
                    </Badge>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        </div>

        {/* 区块链会议组件 */}
        <div className="mt-8">
          <Card>
            <CardHeader>
              <CardTitle>区块链会议管理</CardTitle>
            </CardHeader>
            <CardContent>
              <BlockchainMeeting
                meetings={meetings}
                onJoinMeeting={handleJoinMeeting}
                onCreateMeeting={handleCreateMeeting}
              />
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
};

export default MeetingTestPage;

}

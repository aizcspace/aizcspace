/**
 * UserProfilePage - 用户资料页
 * 参考 Mattermost 用户资料设计
 */

import React, { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import {
  User,
  Edit,
  Save,
  X,
  Mail,
  Calendar,
  MessageSquare,
  Hash,
  Heart,
  FileText,
  MapPin,
  Link as LinkIcon,
  Github,
  Twitter,
  Linkedin,
  CheckCircle,
  Clock,
  MoreHorizontal,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { communityApi } from '../services/communityApi';
import { PostList } from '../components/post/PostList';
import type { Post, User as UserType } from '../types';

interface UserProfilePageProps {
  userId?: string; // 如果未提供，显示当前用户
}

interface UserStats {
  posts: number;
  threads: number;
  reactions: number;
  files: number;
}

interface UserProfile {
  id: string;
  username: string;
  email: string;
  display_name: string;
  avatar?: string;
  status: 'online' | 'away' | 'dnd' | 'offline';
  role: 'user' | 'admin' | 'system';
  is_bot: boolean;
  bio?: string;
  location?: string;
  website?: string;
  social_links?: {
    github?: string;
    twitter?: string;
    linkedin?: string;
  };
  create_at: number;
  update_at: number;
  last_activity_at?: number;
  stats: UserStats;
}

export function UserProfilePage({ userId }: UserProfilePageProps) {
  const queryClient = useQueryClient();
  const [isEditing, setIsEditing] = useState(false);
  const [activeTab, setActiveTab] = useState('overview');

  // 获取用户信息
  const {
    data: profile,
    isLoading: isLoadingProfile,
    error: profileError,
  } = useQuery({
    queryKey: ['community', 'users', userId || 'me'],
    queryFn: () =>
      userId
        ? communityApi.user.getUser(userId)
        : communityApi.user.getMe(),
  });

  // 获取用户帖子
  const {
    data: userPosts,
    isLoading: isLoadingPosts,
  } = useQuery({
    queryKey: ['community', 'users', profile?.id, 'posts'],
    queryFn: () => communityApi.user.getPosts(profile!.id),
    enabled: !!profile?.id,
  });

  // 获取用户线程
  const {
    data: userThreads,
    isLoading: isLoadingThreads,
  } = useQuery({
    queryKey: ['community', 'users', profile?.id, 'threads'],
    queryFn: () => communityApi.user.getThreads(profile!.id),
    enabled: !!profile?.id,
  });

  // 更新用户资料
  const updateMutation = useMutation({
    mutationFn: (data: Partial<UserProfile>) =>
      communityApi.user.updateMe(data as UserType),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ['community', 'users', userId || 'me'],
      });
      toast.success('资料已更新');
      setIsEditing(false);
    },
    onError: () => {
      toast.error('更新失败');
    },
  });

  // 格式化时间
  const formatTime = (timestamp: number): string => {
    const date = new Date(timestamp);
    return date.toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    });
  };

  // 格式化相对时间
  const formatRelativeTime = (timestamp: number): string => {
    const now = Date.now();
    const diff = now - timestamp;
    const minutes = Math.floor(diff / 60000);
    const hours = Math.floor(diff / 3600000);
    const days = Math.floor(diff / 86400000);

    if (minutes < 1) return '刚刚';
    if (minutes < 60) return `${minutes} 分钟前`;
    if (hours < 24) return `${hours} 小时前`;
    if (days < 7) return `${days} 天前`;
    return formatTime(timestamp);
  };

  // 状态颜色
  const statusColors = {
    online: 'bg-green-500',
    away: 'bg-yellow-500',
    dnd: 'bg-red-500',
    offline: 'bg-gray-500',
  };

  const statusLabels = {
    online: '在线',
    away: '离开',
    dnd: '请勿打扰',
    offline: '离线',
  };

  if (isLoadingProfile) {
    return (
      <div className="flex items-center justify-center h-full">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
      </div>
    );
  }

  if (profileError || !profile) {
    return (
      <div className="flex items-center justify-center h-full">
        <div className="text-center">
          <p className="text-red-500 text-lg mb-2">加载失败</p>
          <p className="text-gray-500">无法加载用户资料</p>
        </div>
      </div>
    );
  }

  const isOwnProfile = !userId;
  const posts = userPosts?.data || [];
  const threads = userThreads?.data || [];

  return (
    <div className="container mx-auto max-w-5xl py-6 px-4">
      {/* 头部 */}
      <div className="bg-slate-900/50 border border-white/5 rounded-xl p-6 mb-6">
        <div className="flex items-start gap-6">
          {/* 头像 */}
          <div className="relative">
            <Avatar className="w-24 h-24">
              <AvatarImage src={profile.avatar} />
              <AvatarFallback className="bg-gradient-to-br from-blue-500 to-indigo-500 text-white text-2xl">
                {profile.display_name?.[0] || profile.username[0]}
              </AvatarFallback>
            </Avatar>
            <span
              className={cn(
                'absolute bottom-1 right-1 w-5 h-5 rounded-full border-2 border-slate-900',
                statusColors[profile.status]
              )}
              title={statusLabels[profile.status]}
            />
          </div>

          {/* 基本信息 */}
          <div className="flex-1">
            <div className="flex items-start justify-between">
              <div>
                <div className="flex items-center gap-2 mb-1">
                  <h1 className="text-2xl font-bold text-white">
                    {profile.display_name || profile.username}
                  </h1>
                  {profile.role === 'admin' && (
                    <Badge variant="secondary" className="bg-red-500/20 text-red-400">
                      管理员
                    </Badge>
                  )}
                  {profile.is_bot && (
                    <Badge variant="secondary" className="bg-blue-500/20 text-blue-400">
                      Bot
                    </Badge>
                  )}
                  {!profile.is_bot && (
                    <Badge variant="secondary" className="bg-green-500/20 text-green-400">
                      <CheckCircle className="w-3 h-3 mr-1" />
                      已认证
                    </Badge>
                  )}
                </div>
                <p className="text-gray-400">@{profile.username}</p>
              </div>

              {isOwnProfile && (
                <div className="flex gap-2">
                  {isEditing ? (
                    <>
                      <Button variant="outline" size="sm" onClick={() => setIsEditing(false)}>
                        <X className="w-4 h-4 mr-1" />
                        取消
                      </Button>
                      <Button
                        size="sm"
                        onClick={() => updateMutation.mutate(profile)}
                        disabled={updateMutation.isPending}
                      >
                        <Save className="w-4 h-4 mr-1" />
                        保存
                      </Button>
                    </>
                  ) : (
                    <Button variant="outline" size="sm" onClick={() => setIsEditing(true)}>
                      <Edit className="w-4 h-4 mr-1" />
                      编辑资料
                    </Button>
                  )}
                </div>
              )}
            </div>

            {/* 简介 */}
            {isEditing ? (
              <Textarea
                value={profile.bio || ''}
                onChange={(e) => {/* TODO: 更新 bio */}}
                placeholder="介绍一下你自己..."
                className="mt-3 bg-slate-800 border-white/10"
                rows={2}
              />
            ) : (
              profile.bio && (
                <p className="text-gray-300 mt-3">{profile.bio}</p>
              )
            )}

            {/* 元信息 */}
            <div className="flex flex-wrap items-center gap-4 mt-4 text-sm text-gray-500">
              <div className="flex items-center gap-1">
                <Calendar className="w-4 h-4" />
                <span>加入于 {formatTime(profile.create_at)}</span>
              </div>
              {profile.location && (
                <div className="flex items-center gap-1">
                  <MapPin className="w-4 h-4" />
                  <span>{profile.location}</span>
                </div>
              )}
              {profile.website && (
                <a
                  href={profile.website}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="flex items-center gap-1 text-blue-400 hover:underline"
                >
                  <LinkIcon className="w-4 h-4" />
                  <span>网站</span>
                </a>
              )}
              {profile.last_activity_at && (
                <div className="flex items-center gap-1">
                  <Clock className="w-4 h-4" />
                  <span>最近活动 {formatRelativeTime(profile.last_activity_at)}</span>
                </div>
              )}
            </div>

            {/* 社交链接 */}
            {profile.social_links && (
              <div className="flex items-center gap-3 mt-4">
                {profile.social_links.github && (
                  <a
                    href={profile.social_links.github}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-gray-400 hover:text-white transition-colors"
                  >
                    <Github className="w-5 h-5" />
                  </a>
                )}
                {profile.social_links.twitter && (
                  <a
                    href={profile.social_links.twitter}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-gray-400 hover:text-white transition-colors"
                  >
                    <Twitter className="w-5 h-5" />
                  </a>
                )}
                {profile.social_links.linkedin && (
                  <a
                    href={profile.social_links.linkedin}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-gray-400 hover:text-white transition-colors"
                  >
                    <Linkedin className="w-5 h-5" />
                  </a>
                )}
              </div>
            )}
          </div>
        </div>
      </div>

      {/* 统计卡片 */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
        <StatCard
          icon={MessageSquare}
          label="帖子"
          value={profile.stats?.posts || 0}
        />
        <StatCard
          icon={Hash}
          label="线程"
          value={profile.stats?.threads || 0}
        />
        <StatCard
          icon={Heart}
          label="获赞"
          value={profile.stats?.reactions || 0}
        />
        <StatCard
          icon={FileText}
          label="文件"
          value={profile.stats?.files || 0}
        />
      </div>

      {/* 标签页 */}
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList className="bg-slate-900/50 border border-white/5">
          <TabsTrigger value="overview">概览</TabsTrigger>
          <TabsTrigger value="posts">
            帖子 ({posts.length})
          </TabsTrigger>
          <TabsTrigger value="threads">
            线程 ({threads.length})
          </TabsTrigger>
          <TabsTrigger value="files">文件</TabsTrigger>
        </TabsList>

        {/* 概览 */}
        <TabsContent value="overview" className="mt-6">
          <div className="grid md:grid-cols-2 gap-6">
            <Card className="bg-slate-900/50 border-white/5">
              <CardHeader>
                <CardTitle className="text-white text-base">最近帖子</CardTitle>
              </CardHeader>
              <CardContent>
                {isLoadingPosts ? (
                  <div className="animate-pulse space-y-3">
                    <div className="h-12 bg-slate-800 rounded" />
                    <div className="h-12 bg-slate-800 rounded" />
                  </div>
                ) : posts.length > 0 ? (
                  <div className="space-y-3">
                    {posts.slice(0, 5).map((post) => (
                      <PostPreview key={post.id} post={post} />
                    ))}
                  </div>
                ) : (
                  <p className="text-gray-500 text-center py-4">暂无帖子</p>
                )}
              </CardContent>
            </Card>

            <Card className="bg-slate-900/50 border-white/5">
              <CardHeader>
                <CardTitle className="text-white text-base">活跃线程</CardTitle>
              </CardHeader>
              <CardContent>
                {isLoadingThreads ? (
                  <div className="animate-pulse space-y-3">
                    <div className="h-12 bg-slate-800 rounded" />
                    <div className="h-12 bg-slate-800 rounded" />
                  </div>
                ) : threads.length > 0 ? (
                  <div className="space-y-3">
                    {threads.slice(0, 5).map((thread) => (
                      <ThreadPreview key={thread.id} thread={thread} />
                    ))}
                  </div>
                ) : (
                  <p className="text-gray-500 text-center py-4">暂无线程</p>
                )}
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        {/* 帖子 */}
        <TabsContent value="posts" className="mt-6">
          <Card className="bg-slate-900/50 border-white/5">
            <CardContent className="p-0">
              {isLoadingPosts ? (
                <div className="p-8 text-center">
                  <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto" />
                </div>
              ) : posts.length > 0 ? (
                <PostList
                  posts={posts}
                  currentUserId={profile.id}
                  onReply={() => {}}
                  onReact={() => {}}
                  onEdit={() => {}}
                  onDelete={() => {}}
                />
              ) : (
                <div className="p-8 text-center text-gray-500">
                  <MessageSquare className="w-12 h-12 mx-auto mb-3 opacity-50" />
                  <p>暂无帖子</p>
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* 线程 */}
        <TabsContent value="threads" className="mt-6">
          <Card className="bg-slate-900/50 border-white/5">
            <CardContent className="p-0">
              {isLoadingThreads ? (
                <div className="p-8 text-center">
                  <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary mx-auto" />
                </div>
              ) : threads.length > 0 ? (
                <div className="divide-y divide-white/5">
                  {threads.map((thread) => (
                    <ThreadPreview key={thread.id} thread={thread} detailed />
                  ))}
                </div>
              ) : (
                <div className="p-8 text-center text-gray-500">
                  <Hash className="w-12 h-12 mx-auto mb-3 opacity-50" />
                  <p>暂无线程</p>
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* 文件 */}
        <TabsContent value="files" className="mt-6">
          <Card className="bg-slate-900/50 border-white/5">
            <CardContent className="p-8 text-center text-gray-500">
              <FileText className="w-12 h-12 mx-auto mb-3 opacity-50" />
              <p>文件功能即将上线</p>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}

// ==================== 子组件 ====================

interface StatCardProps {
  icon: React.ComponentType<{ className?: string }>;
  label: string;
  value: number;
}

function StatCard({ icon: Icon, label, value }: StatCardProps) {
  return (
    <div className="bg-slate-900/50 border border-white/5 rounded-lg p-4">
      <div className="flex items-center gap-3">
        <div className="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center">
          <Icon className="w-5 h-5 text-primary" />
        </div>
        <div>
          <p className="text-2xl font-bold text-white">{value}</p>
          <p className="text-sm text-gray-500">{label}</p>
        </div>
      </div>
    </div>
  );
}

interface PostPreviewProps {
  post: Post;
}

function PostPreview({ post }: PostPreviewProps) {
  return (
    <div className="flex items-start gap-3 p-3 rounded-lg hover:bg-white/5 transition-colors cursor-pointer">
      <MessageSquare className="w-4 h-4 text-gray-500 mt-1" />
      <div className="flex-1 min-w-0">
        <p className="text-sm text-white truncate">{post.message}</p>
        <p className="text-xs text-gray-500 mt-1">
          {new Date(post.create_at).toLocaleDateString('zh-CN')}
        </p>
      </div>
    </div>
  );
}

interface ThreadPreviewProps {
  thread: Post;
  detailed?: boolean;
}

function ThreadPreview({ thread, detailed }: ThreadPreviewProps) {
  return (
    <div
      className={cn(
        'flex items-start gap-3 cursor-pointer hover:bg-white/5 transition-colors',
        detailed ? 'p-4' : 'p-3 rounded-lg'
      )}
    >
      <Hash className="w-4 h-4 text-gray-500 mt-1" />
      <div className="flex-1 min-w-0">
        <p className="text-sm text-white truncate">{thread.message}</p>
        <div className="flex items-center gap-3 mt-1 text-xs text-gray-500">
          <span>{thread.reply_count} 条回复</span>
          <span>·</span>
          <span>
            {new Date(thread.create_at).toLocaleDateString('zh-CN')}
          </span>
        </div>
      </div>
    </div>
  );
}

export default UserProfilePage;

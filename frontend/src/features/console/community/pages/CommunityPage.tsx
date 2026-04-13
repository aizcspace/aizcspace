/**
 * CommunityPage - 社区主页面
 * 参考 Mattermost 架构设计
 * 三栏布局：团队侧边栏 | 频道侧边栏 | 消息视图
 */

import React, { useCallback, useEffect, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { TeamSidebar } from '../components/team_sidebar';
import { ChannelSidebar } from '../components/channel_sidebar';
import { ChannelView } from '../components/channel_view';
import { ThreadView } from '../components/thread/ThreadView';
import { communityApi } from '../services/communityApi';
import { useCommunityStore } from '../store/communityStore';
import { useAuth } from '@/hooks/useAuth';
import type { Post, User } from '../types';

// ==================== 主组件 ====================

export function CommunityPage() {
  const queryClient = useQueryClient();
  const { user: currentUser } = useAuth();
  const [activeThreadId, setActiveThreadId] = useState<string | null>(null);

  // Zustand Store 状态 - 使用 selector 避免不必要的重渲染
  const currentTeam = useCommunityStore((state) => state.currentTeam);
  const currentChannel = useCommunityStore((state) => state.currentChannel);
  const setCurrentTeam = useCommunityStore((state) => state.setCurrentTeam);
  const setCurrentChannel = useCommunityStore((state) => state.setCurrentChannel);
  const threadPanelOpen = useCommunityStore((state) => state.ui.threadPanelOpen);
  const setThreadPanelOpen = useCommunityStore((state) => state.setThreadPanelOpen);
  const setStoreActiveThreadId = useCommunityStore((state) => state.setActiveThreadId);

  // ==================== React Query - 数据获取 ====================

  // 获取团队列表
  const {
    data: teams = [],
    isLoading: isLoadingTeams,
    error: teamsError,
  } = useQuery({
    queryKey: ['community', 'teams'],
    queryFn: () => communityApi.team.getTeams(),
    staleTime: 5 * 60 * 1000, // 5分钟缓存
  });

  // 获取当前团队的频道列表
  const {
    data: channels = [],
    isLoading: isLoadingChannels,
    error: channelsError,
  } = useQuery({
    queryKey: ['community', 'teams', currentTeam?.id, 'channels'],
    queryFn: () => communityApi.channel.getChannels(currentTeam!.id),
    enabled: !!currentTeam?.id,
    staleTime: 2 * 60 * 1000, // 2分钟缓存
  });

  // 获取当前团队的分类
  const {
    data: categories = [],
    isLoading: isLoadingCategories,
  } = useQuery({
    queryKey: ['community', 'teams', currentTeam?.id, 'categories'],
    queryFn: () => communityApi.category.getCategories(currentTeam!.id),
    enabled: !!currentTeam?.id,
    staleTime: 5 * 60 * 1000,
  });

  // 获取当前频道的消息
  const {
    data: postsData,
    isLoading: isLoadingPosts,
    error: postsError,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
  } = useQuery({
    queryKey: ['community', 'channels', currentChannel?.id, 'posts'],
    queryFn: () =>
      communityApi.post.getPosts(currentChannel!.id, {
        page: 1,
        perPage: 60,
      }),
    enabled: !!currentChannel?.id,
    staleTime: 30 * 1000, // 30秒缓存
  });

  const posts = postsData?.data || [];

  // ==================== Mutations ====================

  // 发送消息
  const sendMessageMutation = useMutation({
    mutationFn: ({ channelId, message }: { channelId: string; message: string }) =>
      communityApi.post.createPost(channelId, { message }),
    onSuccess: () => {
      // WebSocket 会广播给所有客户端，或手动刷新 query
      queryClient.invalidateQueries({
        queryKey: ['community', 'channels', currentChannel?.id, 'posts'],
      });
    },
    onError: (error) => {
      toast.error('发送消息失败: ' + (error as Error).message);
    },
  });

  // 添加反应
  const addReactionMutation = useMutation({
    mutationFn: ({ postId, emojiName }: { postId: string; emojiName: string }) =>
      communityApi.post.addReaction(postId, emojiName),
    onMutate: async ({ postId, emojiName }) => {
      // 乐观更新
      const previousPosts = queryClient.getQueryData<{
        data: Post[];
      }>(['community', 'channels', currentChannel?.id, 'posts']);

      if (previousPosts) {
        queryClient.setQueryData(
          ['community', 'channels', currentChannel?.id, 'posts'],
          {
            ...previousPosts,
            data: previousPosts.data.map((post) =>
              post.id === postId
                ? {
                    ...post,
                    reactions: [
                      ...(post.reactions || []),
                      {
                        user_id: currentUser?.id || '',
                        post_id: postId,
                        emoji_name: emojiName,
                        create_at: Date.now(),
                      },
                    ],
                  }
                : post
            ),
          }
        );
      }

      return { previousPosts };
    },
    onError: (err, variables, context) => {
      // 回滚
      if (context?.previousPosts) {
        queryClient.setQueryData(
          ['community', 'channels', currentChannel?.id, 'posts'],
          context.previousPosts
        );
      }
      toast.error('添加反应失败');
    },
  });

  // 移除反应
  const removeReactionMutation = useMutation({
    mutationFn: ({ postId, emojiName }: { postId: string; emojiName: string }) =>
      communityApi.post.removeReaction(postId, emojiName),
    onMutate: async ({ postId, emojiName }) => {
      const previousPosts = queryClient.getQueryData<{
        data: Post[];
      }>(['community', 'channels', currentChannel?.id, 'posts']);

      if (previousPosts) {
        queryClient.setQueryData(
          ['community', 'channels', currentChannel?.id, 'posts'],
          {
            ...previousPosts,
            data: previousPosts.data.map((post) =>
              post.id === postId
                ? {
                    ...post,
                    reactions: post.reactions?.filter(
                      (r) =>
                        !(
                          r.emoji_name === emojiName &&
                          r.user_id === currentUser?.id
                        )
                    ),
                  }
                : post
            ),
          }
        );
      }

      return { previousPosts };
    },
    onError: (err, variables, context) => {
      if (context?.previousPosts) {
        queryClient.setQueryData(
          ['community', 'channels', currentChannel?.id, 'posts'],
          context.previousPosts
        );
      }
      toast.error('移除反应失败');
    },
  });

  // 删除消息
  const deletePostMutation = useMutation({
    mutationFn: (postId: string) => communityApi.post.deletePost(postId),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ['community', 'channels', currentChannel?.id, 'posts'],
      });
      toast.success('消息已删除');
    },
    onError: () => {
      toast.error('删除消息失败');
    },
  });

  // 编辑消息
  const updatePostMutation = useMutation({
    mutationFn: ({ postId, message }: { postId: string; message: string }) =>
      communityApi.post.updatePost(postId, { message }),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: ['community', 'channels', currentChannel?.id, 'posts'],
      });
    },
    onError: () => {
      toast.error('编辑消息失败');
    },
  });

  // ==================== WebSocket 集成 ====================
  // 注意：WebSocket 连接暂时禁用，避免无限循环问题
  // const { connected: wsConnected } = useWebSocket({
  //   token: localStorage.getItem('token') || '',
  // });
  const wsConnected = false;

  // ==================== Effects ====================

  // 初始化团队列表 - 只在首次加载且没有选中团队时设置
  useEffect(() => {
    if (teams.length > 0 && !currentTeam) {
      setCurrentTeam(teams[0]);
    }
  }, [teams.length, currentTeam, setCurrentTeam]);

  // 初始化频道列表 - 只在切换团队且没有选中频道时设置
  useEffect(() => {
    if (channels.length > 0 && !currentChannel) {
      const defaultChannel = channels.find((c) => c.name === 'general') || channels[0];
      setCurrentChannel(defaultChannel);
    }
  }, [channels.length, currentChannel, setCurrentChannel]);

  // 错误处理
  useEffect(() => {
    if (teamsError) {
      toast.error('加载团队列表失败');
    }
    if (channelsError) {
      toast.error('加载频道列表失败');
    }
    if (postsError) {
      toast.error('加载消息失败');
    }
  }, [teamsError, channelsError, postsError]);

  // ==================== 事件处理 ====================

  // 选择团队
  const handleSelectTeam = useCallback(
    (teamId: string) => {
      const team = teams.find((t) => t.id === teamId);
      if (team) {
        setCurrentTeam(team);
        setCurrentChannel(null); // 重置频道选择
      }
    },
    [teams, setCurrentTeam, setCurrentChannel]
  );

  // 选择频道
  const handleSelectChannel = useCallback(
    (channelId: string) => {
      const channel = channels.find((c) => c.id === channelId);
      if (channel) {
        setCurrentChannel(channel);
        // 标记频道已读并刷新 channels query
        communityApi.channel.markAsRead(channelId).catch(console.error);
        queryClient.invalidateQueries({
          queryKey: ['community', 'teams', currentTeam?.id, 'channels'],
        });
      }
    },
    [channels, setCurrentChannel, currentTeam?.id, queryClient]
  );

  // 发送消息
  const handleSendMessage = useCallback(
    (message: string) => {
      if (!currentChannel?.id) return;
      sendMessageMutation.mutate({ channelId: currentChannel.id, message });
    },
    [currentChannel?.id, sendMessageMutation]
  );

  // 回复消息（打开线程）
  const handleReply = useCallback(
    (postId: string) => {
      setActiveThreadId(postId);
      setStoreActiveThreadId(postId);
      setThreadPanelOpen(true);
    },
    [setStoreActiveThreadId, setThreadPanelOpen]
  );

  // 添加/移除反应
  const handleReact = useCallback(
    (postId: string, emoji: string) => {
      const post = posts.find((p) => p.id === postId);
      const hasReacted = post?.reactions?.some(
        (r) => r.emoji_name === emoji && r.user_id === currentUser?.id
      );

      if (hasReacted) {
        removeReactionMutation.mutate({ postId, emojiName: emoji });
      } else {
        addReactionMutation.mutate({ postId, emojiName: emoji });
      }
    },
    [posts, currentUser?.id, addReactionMutation, removeReactionMutation]
  );

  // 编辑消息
  const handleEdit = useCallback(
    (post: Post) => {
      // TODO: 打开编辑模态框
      console.log('Edit post:', post.id);
    },
    []
  );

  // 删除消息
  const handleDelete = useCallback(
    (postId: string) => {
      if (confirm('确定要删除这条消息吗？')) {
        deletePostMutation.mutate(postId);
      }
    },
    [deletePostMutation]
  );

  // 切换收藏
  const handleToggleFavorite = useCallback(() => {
    if (!currentChannel) return;
    // TODO: 实现频道收藏功能
    console.log('Toggle favorite:', currentChannel.id);
  }, [currentChannel]);

  // 打开频道信息
  const handleOpenChannelInfo = useCallback(() => {
    if (!currentChannel) return;
    // TODO: 打开频道信息侧边栏
    console.log('Open channel info:', currentChannel.id);
  }, [currentChannel]);

  // 关闭线程面板
  const handleCloseThread = useCallback(() => {
    setActiveThreadId(null);
    setStoreActiveThreadId(null);
    setThreadPanelOpen(false);
  }, [setStoreActiveThreadId, setThreadPanelOpen]);

  // 加载更多消息
  const handleLoadMore = useCallback(() => {
    if (hasNextPage && !isFetchingNextPage) {
      fetchNextPage();
    }
  }, [hasNextPage, isFetchingNextPage, fetchNextPage]);

  // ==================== 渲染 ====================

  const isLoading = isLoadingTeams || isLoadingChannels || isLoadingPosts;

  return (
    <div className="flex h-[calc(100vh-4rem)] bg-slate-950">
      {/* Team Sidebar - 左侧团队栏 */}
      <TeamSidebar
        teams={teams}
        currentTeamId={currentTeam?.id}
        onSelectTeam={handleSelectTeam}
        onCreateTeam={() => console.log('Create team')}
        isLoading={isLoadingTeams}
      />

      {/* Channel Sidebar - 频道侧边栏 */}
      <ChannelSidebar
        teamName={currentTeam?.display_name || '选择团队'}
        categories={categories}
        channels={channels}
        currentChannelId={currentChannel?.id}
        onSelectChannel={handleSelectChannel}
        onCreateChannel={() => console.log('Create channel')}
        isLoading={isLoadingChannels || isLoadingCategories}
      />

      {/* Channel View - 消息视图 */}
      <div className="flex-1 flex min-w-0">
        <ChannelView
          channel={currentChannel}
          posts={posts}
          currentUser={currentUser as unknown as User}
          isLoading={isLoadingPosts}
          hasMore={hasNextPage}
          isLoadingMore={isFetchingNextPage}
          onLoadMore={handleLoadMore}
          onSendMessage={handleSendMessage}
          onReply={handleReply}
          onReact={handleReact}
          onEdit={handleEdit}
          onDelete={handleDelete}
          onThreadClick={handleReply}
          onToggleFavorite={handleToggleFavorite}
          onOpenChannelInfo={handleOpenChannelInfo}
          wsConnected={wsConnected}
          className="flex-1"
        />

        {/* Thread View - 右侧线程面板 */}
        {(threadPanelOpen || activeThreadId) && (
          <div className="w-96 border-l border-white/5 bg-slate-900/30">
            <ThreadView
              rootPostId={activeThreadId}
              posts={posts}
              currentUser={currentUser as unknown as User}
              onClose={handleCloseThread}
              onSendReply={(message) => {
                if (activeThreadId) {
                  communityApi.post.reply(activeThreadId, { message });
                }
              }}
              onReact={handleReact}
            />
          </div>
        )}
      </div>
    </div>
  );
}

export default CommunityPage;

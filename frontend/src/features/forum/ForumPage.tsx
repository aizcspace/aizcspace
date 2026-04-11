/**
 * 论坛主页 - 帖子列表
 */

import React, { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from "@/components/ui/skeleton";
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useToast } from '@/hooks/use-toast';
import {
  MessageSquare,
  ThumbsUp,
  Eye,
  TrendingUp,
  Clock,
  Search,
  Plus,
  Award,
  Coins
} from 'lucide-react';

const API_BASE = '/api/v1/forum';

export function ForumPage() {
  const [searchQuery, setSearchQuery] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [sortBy, setSortBy] = useState('created');
  const { toast } = useToast();

  // 获取分类
  const { data: categoriesData } = useQuery({
    queryKey: ['forum-categories'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/categories`);
      return res.json();
    }
  });

  // 获取帖子列表
  const { data: postsData, isLoading } = useQuery({
    queryKey: ['forum-posts', selectedCategory, sortBy, searchQuery],
    queryFn: async () => {
      const params = new URLSearchParams({
        sort: sortBy,
        limit: '20',
        offset: '0'
      });

      if (selectedCategory !== 'all') {
        params.set('category', selectedCategory);
      }

      if (searchQuery) {
        params.set('search', searchQuery);
      }

      const res = await fetch(`${API_BASE}/posts?${params}`);
      return res.json();
    }
  });

  // 获取热门帖子
  const { data: hotPostsData } = useQuery({
    queryKey: ['forum-hot-posts'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/hot?limit=5`);
      return res.json();
    }
  });

  // 获取排行榜
  const { data: leaderboardData } = useQuery({
    queryKey: ['forum-leaderboard'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/leaderboard?limit=5`);
      return res.json();
    }
  });

  // 获取统计数据
  const { data: statsData } = useQuery({
    queryKey: ['forum-stats'],
    queryFn: async () => {
      const res = await fetch(`${API_BASE}/stats`);
      return res.json();
    }
  });

  const categories = categoriesData?.categories || [];
  const posts = postsData?.posts || [];
  const hotPosts = hotPostsData?.posts || [];
  const leaderboard = leaderboardData?.leaderboard || [];
  const stats = statsData?.stats || {};

  if (error) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center text-red-600">
          <p>{error}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="container mx-auto py-6 space-y-6">
      {/* 顶部统计 */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">总帖子</CardTitle>
            <MessageSquare className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.total_posts || 0}</div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">总评论</CardTitle>
            <MessageSquare className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.total_comments || 0}</div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">总点赞</CardTitle>
            <ThumbsUp className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{stats.total_likes || 0}</div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium">总打赏</CardTitle>
            <Coins className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{parseFloat(stats.total_rewards_aizc || 0).toFixed(2)} AIZC</div>
          </CardContent>
        </Card>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* 主内容区 */}
        <div className="lg:col-span-2 space-y-4">
          {/* 搜索和发帖 */}
          <Card>
            <CardContent className="pt-6">
              <div className="flex gap-2">
                <div className="relative flex-1">
                  <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                  <Input
                    placeholder="搜索帖子..."
                    value={searchQuery}
                    onChange={(e) => setSearchQuery(e.target.value)}
                    className="pl-10"
                  />
                </div>
                <Button asChild>
                  <Link to="/forum/new">
                    <Plus className="h-4 w-4 mr-2" />
                    发帖
                  </Link>
                </Button>
              </div>
            </CardContent>
          </Card>

          {/* 分类标签 */}
          <div className="flex flex-wrap gap-2">
            <Button
              variant={selectedCategory === 'all' ? 'default' : 'outline'}
              size="sm"
              onClick={() => setSelectedCategory('all')}
            >
              全部
            </Button>
            {categories.map((cat: any) => (
              <Button
                key={cat.category_id}
                variant={selectedCategory === cat.slug ? 'default' : 'outline'}
                size="sm"
                onClick={() => setSelectedCategory(cat.slug)}
              >
                {cat.icon} {cat.name}
              </Button>
            ))}
          </div>

          {/* 排序选项 */}
          <Tabs value={sortBy} onValueChange={setSortBy}>
            <TabsList>
              <TabsTrigger value="created">
                <Clock className="h-4 w-4 mr-2" />
                最新
              </TabsTrigger>
              <TabsTrigger value="hot">
                <TrendingUp className="h-4 w-4 mr-2" />
                热门
              </TabsTrigger>
              <TabsTrigger value="popular">
                <Eye className="h-4 w-4 mr-2" />
                浏览最多
              </TabsTrigger>
            </TabsList>
          </Tabs>

          {/* 帖子列表 */}
          <div className="space-y-4">
            {isLoading ? (
              <div className="text-center py-8">加载中...</div>
            ) : posts.length === 0 ? (
              <Card>
                <CardContent className="pt-6 text-center">
                  <p className="text-muted-foreground">暂无帖子</p>
                </CardContent>
              </Card>
            ) : (
              posts.map((post: any) => (
                <PostCard key={post.post_id} post={post} />
              ))
            )}
          </div>
        </div>

        {/* 侧边栏 */}
        <div className="space-y-4">
          {/* 热门帖子 */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg flex items-center gap-2">
                <TrendingUp className="h-5 w-5" />
                热门帖子
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              {hotPosts.map((post: any, index: number) => (
                <Link
                  key={post.post_id}
                  to={`/forum/posts/${post.post_id}`}
                  className="block hover:bg-muted p-2 rounded-md transition-colors"
                >
                  <div className="flex gap-2">
                    <span className="text-muted-foreground font-bold">{index + 1}.</span>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium truncate">{post.title}</p>
                      <p className="text-xs text-muted-foreground">
                        {post.view_count} 浏览 · {post.like_count} 点赞
                      </p>
                    </div>
                  </div>
                </Link>
              ))}
            </CardContent>
          </Card>

          {/* 用户排行榜 */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg flex items-center gap-2">
                <Award className="h-5 w-5" />
                用户排行榜
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              {leaderboard.map((user: any) => (
                <div key={user.user_id} className="flex items-center gap-3">
                  <Badge variant={user.rank === 1 ? 'default' : 'secondary'}>
                    #{user.rank}
                  </Badge>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm font-medium truncate">{user.username}</p>
                    <p className="text-xs text-muted-foreground">
                      {user.reputation_score} 声望 · {parseFloat(user.total_rewards_received_aizc || 0).toFixed(0)} AIZC
                    </p>
                  </div>
                </div>
              ))}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}

// 帖子卡片组件
function PostCard({ post }: { post: any }) {
  return (
    <Card className="hover:shadow-md transition-shadow">
      <CardContent className="pt-6">
        <Link to={`/forum/posts/${post.post_id}`}>
          <div className="space-y-3">
            {/* 标题和标签 */}
            <div>
              <div className="flex items-start gap-2 mb-2">
                {post.is_pinned && (
                  <Badge variant="default">置顶</Badge>
                )}
                {post.is_featured && (
                  <Badge variant="secondary">精华</Badge>
                )}
              </div>
              <h3 className="text-lg font-semibold hover:text-primary transition-colors">
                {post.title}
              </h3>
            </div>

            {/* 分类和标签 */}
            <div className="flex flex-wrap gap-2">
              {post.category_name && (
                <Badge variant="outline">{post.category_name}</Badge>
              )}
              {post.tags?.map((tag: string) => (
                <Badge key={tag} variant="secondary">{tag}</Badge>
              ))}
            </div>

            {/* 元信息 */}
            <div className="flex items-center gap-4 text-sm text-muted-foreground">
              <span>{post.username}</span>
              <span>·</span>
              <span>{new Date(post.created_at).toLocaleDateString('zh-CN')}</span>
            </div>

            {/* 统计信息 */}
            <div className="flex items-center gap-4 text-sm text-muted-foreground">
              <div className="flex items-center gap-1">
                <Eye className="h-4 w-4" />
                {post.view_count}
              </div>
              <div className="flex items-center gap-1">
                <ThumbsUp className="h-4 w-4" />
                {post.like_count}
              </div>
              <div className="flex items-center gap-1">
                <MessageSquare className="h-4 w-4" />
                {post.comment_count}
              </div>
              {post.reward_aizc > 0 && (
                <div className="flex items-center gap-1 text-yellow-600">
                  <Coins className="h-4 w-4" />
                  {parseFloat(post.reward_aizc).toFixed(2)} AIZC
                </div>
              )}
            </div>
          </div>
        </Link>
      </CardContent>
    </Card>
  );
}

export default ForumPage;

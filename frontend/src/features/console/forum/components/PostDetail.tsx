import { useState } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { formatDistanceToNow } from 'date-fns';
import { zhCN } from 'date-fns/locale';
import {
  MessageSquare,
  ThumbsUp,
  Eye,
  Pin,
  Star,
  Lock,
  ArrowLeft,
  Share2,
  Bookmark,
  MoreHorizontal,
  User,
  Heart,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import { Separator } from '@/components/ui/separator';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useToast } from '@/hooks/use-toast';
import { usePost, useLikePost, useUnlikePost, useFavoritePost, useUnfavoritePost, useDeletePost } from '../hooks/useForum';
import { CommentList } from './CommentList';
import { CommentEditor } from './CommentEditor';

const typeLabels: Record<string, string> = {
  normal: '普通',
  question: '问答',
  share: '分享',
  tutorial: '教程',
  news: '资讯',
};

const typeColors: Record<string, string> = {
  normal: 'bg-gray-100 text-gray-700',
  question: 'bg-blue-100 text-blue-700',
  share: 'bg-green-100 text-green-700',
  tutorial: 'bg-purple-100 text-purple-700',
  news: 'bg-orange-100 text-orange-700',
};

export function PostDetail() {
  const { id } = useParams<{ id: string }>();
  const navigation = useNavigationAdapter();
  const { toast } = useToast();
  const [showCommentEditor, setShowCommentEditor] = useState(false);

  const { data, isLoading, refetch } = usePost(id || '');
  const post = data?.data;

  const likeMutation = useLikePost();
  const unlikeMutation = useUnlikePost();
  const favoriteMutation = useFavoritePost();
  const unfavoriteMutation = useUnfavoritePost();
  const deleteMutation = useDeletePost();

  const handleLike = async () => {
    if (!post) return;
    try {
      if (post.isLiked) {
        await unlikeMutation.mutateAsync(post.id);
      } else {
        await likeMutation.mutateAsync(post.id);
      }
    } catch (error) {
      toast({
        title: '操作失败',
        description: '请稍后重试',
        variant: 'destructive',
      });
    }
  };

  const handleFavorite = async () => {
    if (!post) return;
    try {
      if (post.isFavorited) {
        await unfavoriteMutation.mutateAsync(post.id);
        toast({ title: '已取消收藏' });
      } else {
        await favoriteMutation.mutateAsync(post.id);
        toast({ title: '已收藏' });
      }
    } catch (error) {
      toast({
        title: '操作失败',
        description: '请稍后重试',
        variant: 'destructive',
      });
    }
  };

  const handleDelete = async () => {
    if (!post) return;
    if (!confirm('确定要删除这个帖子吗？')) return;

    try {
      await deleteMutation.mutateAsync(post.id);
      toast({ title: '删除成功' });
      navigation.replace('/console/forum');
    } catch (error) {
      toast({
        title: '删除失败',
        description: '请稍后重试',
        variant: 'destructive',
      });
    }
  };

  const handleShare = () => {
    navigator.clipboard.writeText(window.location.href);
    toast({ title: '链接已复制到剪贴板' });
  };

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-8 w-3/4" />
        <div className="flex items-center gap-4">
          <Skeleton className="h-10 w-10 rounded-full" />
          <div className="space-y-2">
            <Skeleton className="h-4 w-32" />
            <Skeleton className="h-3 w-24" />
          </div>
        </div>
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  if (!post) {
    return (
      <div className="flex flex-col items-center justify-center py-12">
        <p className="text-muted-foreground">帖子不存在或已被删除</p>
        <Button
          variant="link"
          onClick={() => navigation.push('/console/forum')}
          className="mt-4"
        >
          返回论坛
        </Button>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Back Button */}
      <Button
        variant="ghost"
        size="sm"
        onClick={() => navigation.push('/console/forum')}
        className="-ml-2"
      >
        <ArrowLeft className="mr-2 h-4 w-4" />
        返回
      </Button>

      {/* Post Header */}
      <div>
        <div className="mb-3 flex flex-wrap items-center gap-2">
          {post.isPinned && (
            <Badge variant="default" className="bg-red-500">
              <Pin className="mr-1 h-3 w-3" />
              置顶
            </Badge>
          )}
          {post.isEssence && (
            <Badge variant="default" className="bg-yellow-500">
              <Star className="mr-1 h-3 w-3" />
              精华
            </Badge>
          )}
          {post.isLocked && (
            <Badge variant="secondary">
              <Lock className="mr-1 h-3 w-3" />
              锁定
            </Badge>
          )}
          <Badge className={typeColors[post.type]}>
            {typeLabels[post.type]}
          </Badge>
          {post.categoryName && (
            <Badge variant="outline">{post.categoryName}</Badge>
          )}
        </div>

        <h1 className="mb-4 text-2xl font-bold">{post.title}</h1>

        {/* Author Info */}
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            {post.authorAvatar ? (
              <img
                src={post.authorAvatar}
                alt={post.authorName}
                className="h-10 w-10 rounded-full object-cover"
              />
            ) : (
              <div className="flex h-10 w-10 items-center justify-center rounded-full bg-muted">
                <User className="h-5 w-5 text-muted-foreground" />
              </div>
            )}
            <div>
              <div className="font-medium">{post.authorName}</div>
              <div className="text-sm text-muted-foreground">
                {formatDistanceToNow(new Date(post.createdAt), {
                  addSuffix: true,
                  locale: zhCN,
                })}
              </div>
            </div>
          </div>

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="icon">
                <MoreHorizontal className="h-4 w-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem onClick={handleShare}>
                <Share2 className="mr-2 h-4 w-4" />
                分享
              </DropdownMenuItem>
              <DropdownMenuItem onClick={handleDelete} className="text-destructive">
                删除
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>

      <Separator />

      {/* Post Content */}
      <div className="prose prose-slate max-w-none">
        <div dangerouslySetInnerHTML={{ __html: post.content }} />
      </div>

      {/* Tags */}
      {post.tags && post.tags.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {post.tags.map((tag) => (
            <span
              key={tag.id}
              className="rounded-full bg-muted px-3 py-1 text-sm text-muted-foreground"
            >
              #{tag.name}
            </span>
          ))}
        </div>
      )}

      <Separator />

      {/* Actions */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-6">
          <Button
            variant="ghost"
            size="sm"
            onClick={handleLike}
            className={post.isLiked ? 'text-primary' : ''}
          >
            <ThumbsUp className={`mr-2 h-4 w-4 ${post.isLiked ? 'fill-current' : ''}`} />
            {post.likeCount}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setShowCommentEditor(!showCommentEditor)}
          >
            <MessageSquare className="mr-2 h-4 w-4" />
            {post.commentCount}
          </Button>
          <div className="flex items-center gap-1 text-sm text-muted-foreground">
            <Eye className="h-4 w-4" />
            {post.viewCount}
          </div>
        </div>

        <Button
          variant="ghost"
          size="sm"
          onClick={handleFavorite}
          className={post.isFavorited ? 'text-primary' : ''}
        >
          <Bookmark className={`mr-2 h-4 w-4 ${post.isFavorited ? 'fill-current' : ''}`} />
          {post.isFavorited ? '已收藏' : '收藏'}
        </Button>
      </div>

      {/* Comment Editor */}
      {showCommentEditor && (
        <div className="rounded-lg border p-4">
          <CommentEditor
            postId={post.id}
            onSuccess={() => {
              setShowCommentEditor(false);
              refetch();
            }}
          />
        </div>
      )}

      {/* Comments */}
      <div className="space-y-4">
        <h3 className="text-lg font-semibold">
          评论 ({post.commentCount})
        </h3>
        <CommentList postId={post.id} />
      </div>
    </div>
  );
}

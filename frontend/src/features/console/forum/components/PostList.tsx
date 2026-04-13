import { useState, useEffect, useRef, useCallback } from 'react';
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
  MoreHorizontal,
  User,
} from 'lucide-react';
import { Post, PostType, Category } from '../types';
import { usePosts, useCategories } from '../hooks/useForum';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Input } from '@/components/ui/input';

interface PostListProps {
  categoryId?: string;
  tag?: string;
  authorId?: string;
  type?: PostType;
  sortBy?: 'latest' | 'popular' | 'comments';
  viewMode?: 'list' | 'card';
}

const typeLabels: Record<PostType, string> = {
  normal: '普通',
  question: '问答',
  share: '分享',
  tutorial: '教程',
  news: '资讯',
};

const typeColors: Record<PostType, string> = {
  normal: 'bg-gray-100 text-gray-700',
  question: 'bg-blue-100 text-blue-700',
  share: 'bg-green-100 text-green-700',
  tutorial: 'bg-purple-100 text-purple-700',
  news: 'bg-orange-100 text-orange-700',
};

export function PostList({
  categoryId,
  tag,
  authorId,
  type,
  sortBy = 'latest',
  viewMode = 'list',
}: PostListProps) {
  const navigation = useNavigationAdapter();
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [currentSortBy, setCurrentSortBy] = useState(sortBy);
  const [keyword, setKeyword] = useState('');
  const [selectedCategory, setSelectedCategory] = useState(categoryId || '');
  const [selectedType, setSelectedType] = useState(type || '');
  const [allPosts, setAllPosts] = useState<Post[]>([]);
  const [hasMore, setHasMore] = useState(true);
  const observerRef = useRef<IntersectionObserver | null>(null);
  const loadMoreRef = useRef<HTMLDivElement>(null);

  const { data: categoriesData } = useCategories();
  const categories: Category[] = categoriesData?.data || [];

  const { data, isLoading, isFetching } = usePosts({
    page,
    pageSize,
    categoryId: selectedCategory || undefined,
    tag,
    authorId,
    type: (selectedType as PostType) || undefined,
    sortBy: currentSortBy,
    keyword: keyword || undefined,
  });

  const posts: Post[] = data?.data?.posts || [];
  const total = data?.data?.total || 0;

  // Infinite scroll
  useEffect(() => {
    if (page === 1) {
      setAllPosts(posts);
    } else {
      setAllPosts((prev) => {
        const newPosts = posts.filter(
          (p) => !prev.some((existing) => existing.id === p.id)
        );
        return [...prev, ...newPosts];
      });
    }
    setHasMore(posts.length === pageSize && allPosts.length < total);
  }, [posts, page, pageSize, total]);

  // Reset when filters change
  useEffect(() => {
    setPage(1);
    setAllPosts([]);
  }, [selectedCategory, selectedType, currentSortBy, keyword, tag, authorId]);

  // Intersection observer for infinite scroll
  const handleObserver = useCallback(
    (entries: IntersectionObserverEntry[]) => {
      const [target] = entries;
      if (target.isIntersecting && hasMore && !isFetching) {
        setPage((prev) => prev + 1);
      }
    },
    [hasMore, isFetching]
  );

  useEffect(() => {
    const element = loadMoreRef.current;
    if (!element) return;

    observerRef.current = new IntersectionObserver(handleObserver, {
      threshold: 0.1,
    });
    observerRef.current.observe(element);

    return () => {
      if (observerRef.current) {
        observerRef.current.disconnect();
      }
    };
  }, [handleObserver]);

  const handlePostClick = (postId: string) => {
    navigation.push(`/console/forum/posts/${postId}`);
  };

  const renderPostCard = (post: Post) => (
    <div
      key={post.id}
      onClick={() => handlePostClick(post.id)}
      className="group cursor-pointer rounded-lg border bg-card p-4 transition-all hover:shadow-md"
    >
      <div className="flex items-start gap-4">
        {/* Author Avatar */}
        <div className="flex-shrink-0">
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
        </div>

        {/* Content */}
        <div className="min-w-0 flex-1">
          {/* Header */}
          <div className="mb-2 flex flex-wrap items-center gap-2">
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
            <Badge className={typeColors[post.type]}>{typeLabels[post.type]}</Badge>
            {post.categoryName && (
              <Badge variant="outline">{post.categoryName}</Badge>
            )}
          </div>

          {/* Title */}
          <h3 className="mb-2 line-clamp-2 text-lg font-semibold group-hover:text-primary">
            {post.title}
          </h3>

          {/* Summary */}
          {post.summary && (
            <p className="mb-3 line-clamp-2 text-sm text-muted-foreground">
              {post.summary}
            </p>
          )}

          {/* Tags */}
          {post.tags && post.tags.length > 0 && (
            <div className="mb-3 flex flex-wrap gap-1">
              {post.tags.map((tag) => (
                <span
                  key={tag.id}
                  className="rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground"
                >
                  #{tag.name}
                </span>
              ))}
            </div>
          )}

          {/* Footer */}
          <div className="flex flex-wrap items-center gap-4 text-sm text-muted-foreground">
            <span className="font-medium text-foreground">{post.authorName}</span>
            <span>
              {formatDistanceToNow(new Date(post.createdAt), {
                addSuffix: true,
                locale: zhCN,
              })}
            </span>
            <div className="flex items-center gap-1">
              <Eye className="h-4 w-4" />
              {post.viewCount}
            </div>
            <div className="flex items-center gap-1">
              <MessageSquare className="h-4 w-4" />
              {post.commentCount}
            </div>
            <div className="flex items-center gap-1">
              <ThumbsUp className="h-4 w-4" />
              {post.likeCount}
            </div>
          </div>
        </div>
      </div>
    </div>
  );

  const renderPostList = (post: Post) => (
    <div
      key={post.id}
      onClick={() => handlePostClick(post.id)}
      className="group flex cursor-pointer items-start gap-4 border-b py-4 transition-colors hover:bg-muted/50"
    >
      {/* Author Avatar */}
      <div className="flex-shrink-0">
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
      </div>

      {/* Content */}
      <div className="min-w-0 flex-1">
        <div className="mb-1 flex items-center gap-2">
          {post.isPinned && (
            <Badge variant="default" className="bg-red-500 text-xs">
              <Pin className="mr-1 h-3 w-3" />
              置顶
            </Badge>
          )}
          {post.isEssence && (
            <Badge variant="default" className="bg-yellow-500 text-xs">
              <Star className="mr-1 h-3 w-3" />
              精华
            </Badge>
          )}
          <Badge className={`text-xs ${typeColors[post.type]}`}>
            {typeLabels[post.type]}
          </Badge>
          <h3 className="line-clamp-1 font-semibold group-hover:text-primary">
            {post.title}
          </h3>
        </div>

        <div className="flex flex-wrap items-center gap-4 text-sm text-muted-foreground">
          <span className="font-medium text-foreground">{post.authorName}</span>
          <span>
            {formatDistanceToNow(new Date(post.createdAt), {
              addSuffix: true,
              locale: zhCN,
            })}
          </span>
          <div className="flex items-center gap-1">
            <Eye className="h-4 w-4" />
            {post.viewCount}
          </div>
          <div className="flex items-center gap-1">
            <MessageSquare className="h-4 w-4" />
            {post.commentCount}
          </div>
          <div className="flex items-center gap-1">
            <ThumbsUp className="h-4 w-4" />
            {post.likeCount}
          </div>
          {post.tags && post.tags.length > 0 && (
            <div className="flex gap-1">
              {post.tags.slice(0, 3).map((tag) => (
                <span
                  key={tag.id}
                  className="rounded-full bg-muted px-2 py-0.5 text-xs"
                >
                  #{tag.name}
                </span>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );

  if (isLoading && page === 1) {
    return (
      <div className="space-y-4">
        {Array.from({ length: 5 }).map((_, i) => (
          <div key={i} className="rounded-lg border p-4">
            <div className="flex items-start gap-4">
              <Skeleton className="h-10 w-10 rounded-full" />
              <div className="flex-1 space-y-2">
                <Skeleton className="h-4 w-3/4" />
                <Skeleton className="h-3 w-1/2" />
                <Skeleton className="h-3 w-1/4" />
              </div>
            </div>
          </div>
        ))}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Filters */}
      <div className="flex flex-wrap items-center gap-3">
        <Input
          placeholder="搜索帖子..."
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          className="w-64"
        />
        <Select value={selectedCategory || 'all'} onValueChange={(v) => setSelectedCategory(v === 'all' ? '' : v)}>
          <SelectTrigger className="w-40">
            <SelectValue placeholder="选择分类" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部分类</SelectItem>
            {categories.map((cat) => (
              <SelectItem key={cat.id} value={cat.id}>
                {cat.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select value={selectedType || 'all'} onValueChange={(v) => setSelectedType(v === 'all' ? '' : v)}>
          <SelectTrigger className="w-32">
            <SelectValue placeholder="帖子类型" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部类型</SelectItem>
            {Object.entries(typeLabels).map(([key, label]) => (
              <SelectItem key={key} value={key}>
                {label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select value={currentSortBy} onValueChange={(v) => setCurrentSortBy(v as typeof sortBy)}>
          <SelectTrigger className="w-32">
            <SelectValue placeholder="排序方式" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="latest">最新发布</SelectItem>
            <SelectItem value="popular">最热</SelectItem>
            <SelectItem value="comments">最多评论</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {/* Posts */}
      <div className={viewMode === 'card' ? 'grid gap-4' : 'divide-y'}>
        {allPosts.map((post) =>
          viewMode === 'card' ? renderPostCard(post) : renderPostList(post)
        )}
      </div>

      {/* Load More */}
      <div ref={loadMoreRef} className="py-4 text-center">
        {isFetching && <Skeleton className="mx-auto h-8 w-32" />}
        {!hasMore && allPosts.length > 0 && (
          <p className="text-sm text-muted-foreground">没有更多内容了</p>
        )}
        {!isLoading && allPosts.length === 0 && (
          <p className="text-sm text-muted-foreground">暂无帖子</p>
        )}
      </div>
    </div>
  );
}

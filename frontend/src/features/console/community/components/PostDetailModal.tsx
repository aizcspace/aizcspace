import { useState, useEffect } from 'react';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Textarea } from '@/components/ui/textarea';
import {
  Heart,
  Reply,
  Share2,
  Bookmark,
  Flag,
  MoreHorizontal,
  CheckCircle,
  Pin,
  Lock,
  Star,
  Eye,
  Clock,
  MessageSquare,
  ThumbsUp,
  ChevronLeft,
  ChevronRight
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import type { Post } from '../api/communityApi';

interface PostDetailModalProps {
  isOpen: boolean;
  onClose: () => void;
  post: Post | null;
  onLike: (postId: string) => void;
  onBookmark: (postId: string) => void;
  onReply: (postId: string, content: string) => void;
  loading?: boolean;
}

interface ReplyItem {
  id: string;
  content: string;
  author: {
    id: string;
    name: string;
    avatar?: string;
    role: 'user' | 'admin' | 'moderator';
    isVerified: boolean;
  };
  createdAt: string;
  likes: number;
  isLiked: boolean;
}

// 玻璃态卡片组件
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 动画组件
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 20 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ duration: 0.5, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

export function PostDetailModal({
  isOpen,
  onClose,
  post,
  onLike,
  onBookmark,
  onReply,
}: PostDetailModalProps) {
  const [replyContent, setReplyContent] = useState('');
  const [replies, setReplies] = useState<ReplyItem[]>([]);
  const [showReplyForm, setShowReplyForm] = useState(false);
  const [isLiked, setIsLiked] = useState(false);
  const [isBookmarked, setIsBookmarked] = useState(false);
  const isZh = true; // 简化处理

  // 模拟回复数据
  useEffect(() => {
    if (post) {
      const mockReplies: ReplyItem[] = [
        {
          id: 'reply_1',
          content: '这是一个很好的问题，我也有类似的经历。建议你可以尝试使用R2R的向量检索功能，效果会更好。另外，合理设置分块大小也很重要。',
          author: {
            id: 'user_2',
            name: '李开发者',
            role: 'moderator',
            isVerified: true
          },
          createdAt: '2026-03-22T11:30:00Z',
          likes: 15,
          isLiked: false
        },
        {
          id: 'reply_2',
          content: '感谢分享！我也遇到了这个问题，按照你的方法解决了。',
          author: {
            id: 'user_3',
            name: '王数据',
            role: 'user',
            isVerified: false
          },
          createdAt: '2026-03-22T12:15:00Z',
          likes: 8,
          isLiked: true
        },
        {
          id: 'reply_3',
          content: '写得真好！收藏了，以后参考。',
          author: {
            id: 'user_4',
            name: '前端新手',
            role: 'user',
            isVerified: false
          },
          createdAt: '2026-03-22T13:45:00Z',
          likes: 5,
          isLiked: false
        }
      ];
      setReplies(mockReplies);
      setIsLiked(false);
      setIsBookmarked(false);
    }
  }, [post]);

  const formatTimeAgo = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const diffInSeconds = Math.floor((now.getTime() - date.getTime()) / 1000);

    if (diffInSeconds < 60) return isZh ? '刚刚' : 'Just now';
    if (diffInSeconds < 3600) return `${Math.floor(diffInSeconds / 60)}${isZh ? '分钟前' : 'm ago'}`;
    if (diffInSeconds < 86400) return `${Math.floor(diffInSeconds / 3600)}${isZh ? '小时前' : 'h ago'}`;
    return `${Math.floor(diffInSeconds / 86400)}${isZh ? '天前' : 'd ago'}`;
  };

  const handleReply = () => {
    if (replyContent.trim() && post) {
      const newReply: ReplyItem = {
        id: `reply_${Date.now()}`,
        content: replyContent,
        author: {
          id: 'current_user',
          name: '当前用户',
          role: 'user',
          isVerified: false
        },
        createdAt: new Date().toISOString(),
        likes: 0,
        isLiked: false
      };
      setReplies(prev => [newReply, ...prev]);
      setReplyContent('');
      setShowReplyForm(false);
      onReply(post.id, replyContent);
    }
  };

  const handleLikeReply = (replyId: string) => {
    setReplies(prev => prev.map(reply =>
      reply.id === replyId
        ? { ...reply, likes: reply.isLiked ? reply.likes - 1 : reply.likes + 1, isLiked: !reply.isLiked }
        : reply
    ));
  };

  const handleLikePost = () => {
    if (post) {
      setIsLiked(!isLiked);
      onLike(post.id);
    }
  };

  const handleBookmarkPost = () => {
    if (post) {
      setIsBookmarked(!isBookmarked);
      onBookmark(post.id);
    }
  };

  if (!post) return null;

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-5xl max-h-[90vh] overflow-y-auto bg-slate-950 border border-white/10 p-0">
        {/* Header */}
        <DialogHeader className="sticky top-0 z-20 bg-slate-900/90 backdrop-blur-xl border-b border-white/10 px-6 py-4">
          <div className="flex items-center justify-between">
            <DialogTitle className="flex items-center gap-2 text-white">
              <div className="p-2 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500">
                <MessageSquare className="w-5 h-5 text-white" />
              </div>
              <span>{isZh ? '话题详情' : 'Topic Details'}</span>
            </DialogTitle>
            <div className="flex items-center gap-2">
              <Button
                variant="ghost"
                size="sm"
                className="text-gray-400 hover:text-white hover:bg-white/10"
              >
                <Share2 className="w-4 h-4" />
              </Button>
              <Button
                variant="ghost"
                size="sm"
                className="text-gray-400 hover:text-white hover:bg-white/10"
              >
                <MoreHorizontal className="w-4 h-4" />
              </Button>
            </div>
          </div>
        </DialogHeader>

        <div className="p-6 space-y-6">
          {/* 帖子头部信息 */}
          <FadeIn>
            <GlassCard className="p-5" hover={false}>
              <div className="flex items-start justify-between mb-4">
                <div className="flex items-center gap-3">
                  <div className="relative">
                    <div className="w-12 h-12 bg-gradient-to-br from-blue-500 to-purple-600 rounded-xl flex items-center justify-center text-white font-bold text-lg shadow-lg">
                      {post.author.name.charAt(0)}
                    </div>
                    {post.author.isVerified && (
                      <div className="absolute -bottom-1 -right-1 w-5 h-5 bg-emerald-500 border-2 border-slate-900 rounded-full flex items-center justify-center">
                        <CheckCircle className="w-3 h-3 text-white" />
                      </div>
                    )}
                  </div>
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="font-semibold text-white">{post.author.name}</span>
                      <Badge
                        className={`text-xs border-0 ${
                          post.author.role === 'admin'
                            ? 'bg-red-500/20 text-red-400'
                            : post.author.role === 'moderator'
                              ? 'bg-blue-500/20 text-blue-400'
                              : 'bg-white/10 text-gray-400'
                        }`}
                      >
                        {post.author.role === 'admin' ? (isZh ? '管理员' : 'Admin') :
                          post.author.role === 'moderator' ? (isZh ? '版主' : 'Moderator') :
                            (isZh ? '用户' : 'User')}
                      </Badge>
                    </div>
                    <div className="flex items-center gap-2 text-sm text-gray-500">
                      <Clock className="w-3 h-3" />
                      <span>{formatTimeAgo(post.createdAt)}</span>
                      <span>•</span>
                      <Eye className="w-3 h-3" />
                      <span>{post.views} {isZh ? '浏览' : 'views'}</span>
                    </div>
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  {post.isPinned && (
                    <div className="flex items-center gap-1 px-2 py-1 bg-orange-500/20 text-orange-400 rounded-lg text-xs font-medium border border-orange-500/30">
                      <Pin className="w-3 h-3" />
                      {isZh ? '置顶' : 'Pinned'}
                    </div>
                  )}
                  {post.isLocked && (
                    <div className="flex items-center gap-1 px-2 py-1 bg-red-500/20 text-red-400 rounded-lg text-xs font-medium border border-red-500/30">
                      <Lock className="w-3 h-3" />
                      {isZh ? '锁定' : 'Locked'}
                    </div>
                  )}
                  {post.isFeatured && (
                    <div className="flex items-center gap-1 px-2 py-1 bg-yellow-500/20 text-yellow-400 rounded-lg text-xs font-medium border border-yellow-500/30">
                      <Star className="w-3 h-3" />
                      {isZh ? '精选' : 'Featured'}
                    </div>
                  )}
                </div>
              </div>

              {/* 标题 */}
              <h1 className="text-2xl font-bold text-white mb-3">{post.title}</h1>

              {/* 分类和标签 */}
              <div className="flex items-center gap-2 mb-4">
                <Badge className="bg-gradient-to-r from-blue-500 to-purple-500 text-white border-0">
                  {post.category}
                </Badge>
                {post.tags.map((tag) => (
                  <Badge key={tag} variant="outline" className="text-xs bg-white/5 text-blue-400 border-blue-500/30">
                    #{tag}
                  </Badge>
                ))}
              </div>
            </GlassCard>
          </FadeIn>

          {/* 帖子内容 */}
          <FadeIn delay={0.1}>
            <GlassCard className="p-5" hover={false}>
              <div className="prose prose-invert max-w-none">
                <div className="text-gray-300 leading-relaxed whitespace-pre-wrap text-base">
                  {post.content}
                </div>
              </div>
            </GlassCard>
          </FadeIn>

          {/* 操作按钮 */}
          <FadeIn delay={0.2}>
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={handleLikePost}
                  className={`rounded-xl border-white/10 ${isLiked ? 'bg-pink-500/20 text-pink-400 border-pink-500/30' : 'bg-white/5 text-gray-400 hover:bg-white/10 hover:text-white'}`}
                >
                  <Heart className={`w-4 h-4 mr-2 ${isLiked ? 'fill-current' : ''}`} />
                  <span>{isLiked ? post.likes + 1 : post.likes}</span>
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setShowReplyForm(!showReplyForm)}
                  className="rounded-xl border-white/10 bg-white/5 text-gray-400 hover:bg-white/10 hover:text-white"
                >
                  <Reply className="w-4 h-4 mr-2" />
                  {isZh ? '回复' : 'Reply'}
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  className="rounded-xl border-white/10 bg-white/5 text-gray-400 hover:bg-white/10 hover:text-white"
                >
                  <Share2 className="w-4 h-4 mr-2" />
                  {isZh ? '分享' : 'Share'}
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={handleBookmarkPost}
                  className={`rounded-xl border-white/10 ${isBookmarked ? 'bg-blue-500/20 text-blue-400 border-blue-500/30' : 'bg-white/5 text-gray-400 hover:bg-white/10 hover:text-white'}`}
                >
                  <Bookmark className={`w-4 h-4 mr-2 ${isBookmarked ? 'fill-current' : ''}`} />
                  {isBookmarked ? (isZh ? '已收藏' : 'Bookmarked') : (isZh ? '收藏' : 'Bookmark')}
                </Button>
              </div>
              <Button
                variant="ghost"
                size="sm"
                className="text-gray-500 hover:text-red-400"
              >
                <Flag className="w-4 h-4 mr-2" />
                {isZh ? '举报' : 'Report'}
              </Button>
            </div>
          </FadeIn>

          {/* 回复表单 */}
          <AnimatePresence>
            {showReplyForm && (
              <motion.div
                initial={{ opacity: 0, height: 0 }}
                animate={{ opacity: 1, height: 'auto' }}
                exit={{ opacity: 0, height: 0 }}
                transition={{ duration: 0.3 }}
              >
                <GlassCard className="p-5" hover={false}>
                  <h3 className="text-sm font-semibold text-white mb-3">{isZh ? '写下你的回复' : 'Write your reply'}</h3>
                  <Textarea
                    value={replyContent}
                    onChange={(e) => setReplyContent(e.target.value)}
                    placeholder={isZh ? '分享你的想法...' : 'Share your thoughts...'}
                    rows={4}
                    className="mb-4 bg-white/5 border-white/10 text-white placeholder:text-gray-500 focus:bg-white/10 focus:border-white/20"
                  />
                  <div className="flex justify-end gap-3">
                    <Button
                      variant="outline"
                      onClick={() => setShowReplyForm(false)}
                      className="rounded-xl border-white/10 bg-white/5 text-gray-400 hover:bg-white/10 hover:text-white"
                    >
                      {isZh ? '取消' : 'Cancel'}
                    </Button>
                    <Button
                      onClick={handleReply}
                      disabled={!replyContent.trim()}
                      className="rounded-xl bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600 text-white"
                    >
                      <Reply className="w-4 h-4 mr-2" />
                      {isZh ? '发布回复' : 'Post Reply'}
                    </Button>
                  </div>
                </GlassCard>
              </motion.div>
            )}
          </AnimatePresence>

          {/* 回复列表 */}
          <FadeIn delay={0.3}>
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <h3 className="text-lg font-semibold text-white flex items-center gap-2">
                  <MessageSquare className="w-5 h-5 text-blue-400" />
                  {isZh ? '回复' : 'Replies'} ({replies.length})
                </h3>
                <div className="flex items-center gap-2">
                  <Button variant="ghost" size="sm" className="text-gray-400 hover:text-white">
                    <ChevronLeft className="w-4 h-4" />
                  </Button>
                  <span className="text-sm text-gray-500">1 / 1</span>
                  <Button variant="ghost" size="sm" className="text-gray-400 hover:text-white">
                    <ChevronRight className="w-4 h-4" />
                  </Button>
                </div>
              </div>

              <div className="space-y-4">
                {replies.map((reply, index) => (
                  <motion.div
                    key={reply.id}
                    initial={{ opacity: 0, y: 20 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.3, delay: index * 0.1 }}
                  >
                    <GlassCard className="p-5">
                      <div className="flex items-start gap-4">
                        <div className="relative flex-shrink-0">
                          <div className="w-10 h-10 bg-gradient-to-br from-emerald-500 to-blue-500 rounded-xl flex items-center justify-center text-white font-bold">
                            {reply.author.name.charAt(0)}
                          </div>
                          {reply.author.isVerified && (
                            <div className="absolute -bottom-1 -right-1 w-4 h-4 bg-emerald-500 border-2 border-slate-900 rounded-full flex items-center justify-center">
                              <CheckCircle className="w-2.5 h-2.5 text-white" />
                            </div>
                          )}
                        </div>
                        <div className="flex-1 min-w-0">
                          <div className="flex items-center gap-2 mb-2">
                            <span className="font-medium text-white text-sm">{reply.author.name}</span>
                            <Badge
                              className={`text-xs border-0 ${
                                reply.author.role === 'admin'
                                  ? 'bg-red-500/20 text-red-400'
                                  : reply.author.role === 'moderator'
                                    ? 'bg-blue-500/20 text-blue-400'
                                    : 'bg-white/10 text-gray-400'
                              }`}
                            >
                              {reply.author.role === 'admin' ? (isZh ? '管理员' : 'Admin') :
                                reply.author.role === 'moderator' ? (isZh ? '版主' : 'Moderator') :
                                  (isZh ? '用户' : 'User')}
                            </Badge>
                            <span className="text-xs text-gray-500">{formatTimeAgo(reply.createdAt)}</span>
                          </div>
                          <p className="text-gray-300 text-sm mb-3 leading-relaxed">{reply.content}</p>
                          <div className="flex items-center gap-4">
                            <Button
                              variant="ghost"
                              size="sm"
                              onClick={() => handleLikeReply(reply.id)}
                              className={`text-xs ${reply.isLiked ? 'text-pink-400' : 'text-gray-500 hover:text-pink-400'}`}
                            >
                              <Heart className={`w-3 h-3 mr-1 ${reply.isLiked ? 'fill-current' : ''}`} />
                              {reply.likes}
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              className="text-xs text-gray-500 hover:text-white"
                            >
                              <Reply className="w-3 h-3 mr-1" />
                              {isZh ? '回复' : 'Reply'}
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              className="text-xs text-gray-500 hover:text-red-400"
                            >
                              <Flag className="w-3 h-3 mr-1" />
                              {isZh ? '举报' : 'Report'}
                            </Button>
                          </div>
                        </div>
                      </div>
                    </GlassCard>
                  </motion.div>
                ))}
              </div>
            </div>
          </FadeIn>
        </div>
      </DialogContent>
    </Dialog>
  );
}

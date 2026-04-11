import { useState } from 'react';
import { formatDistanceToNow } from 'date-fns';
import { zhCN } from 'date-fns/locale';
import {
  ThumbsUp,
  ThumbsDown,
  MessageSquare,
  MoreHorizontal,
  User,
  Check,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useToast } from '@/hooks/use-toast';
import { useComments, useLikeComment, useUnlikeComment, useDeleteComment } from '../hooks/useForum';
import { Comment } from '../types';
import { CommentEditor } from './CommentEditor';

interface CommentListProps {
  postId: string;
}

interface CommentItemProps {
  comment: Comment;
  onReply: (commentId: string) => void;
  replyingTo: string | null;
  onCancelReply: () => void;
  onSuccess: () => void;
}

function CommentItem({
  comment,
  onReply,
  replyingTo,
  onCancelReply,
  onSuccess,
}: CommentItemProps) {
  const { toast } = useToast();
  const [isEditing, setIsEditing] = useState(false);

  const likeMutation = useLikeComment();
  const unlikeMutation = useUnlikeComment();
  const deleteMutation = useDeleteComment();

  const handleLike = async () => {
    try {
      if (comment.isLiked) {
        await unlikeMutation.mutateAsync(comment.id);
      } else {
        await likeMutation.mutateAsync(comment.id);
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
    if (!confirm('确定要删除这条评论吗？')) return;

    try {
      await deleteMutation.mutateAsync(comment.id);
      toast({ title: '删除成功' });
      onSuccess();
    } catch (error) {
      toast({
        title: '删除失败',
        description: '请稍后重试',
        variant: 'destructive',
      });
    }
  };

  const handleEditSuccess = () => {
    setIsEditing(false);
    onSuccess();
  };

  return (
    <div className="space-y-3">
      <div className="flex gap-3">
        {/* Avatar */}
        <div className="flex-shrink-0">
          {comment.authorAvatar ? (
            <img
              src={comment.authorAvatar}
              alt={comment.authorName}
              className="h-8 w-8 rounded-full object-cover"
            />
          ) : (
            <div className="flex h-8 w-8 items-center justify-center rounded-full bg-muted">
              <User className="h-4 w-4 text-muted-foreground" />
            </div>
          )}
        </div>

        {/* Content */}
        <div className="min-w-0 flex-1">
          {/* Header */}
          <div className="mb-1 flex items-center gap-2">
            <span className="font-medium">{comment.authorName}</span>
            {comment.isAccepted && (
              <Badge variant="default" className="bg-green-500 text-xs">
                <Check className="mr-1 h-3 w-3" />
                已采纳
              </Badge>
            )}
            <span className="text-xs text-muted-foreground">
              {formatDistanceToNow(new Date(comment.createdAt), {
                addSuffix: true,
                locale: zhCN,
              })}
            </span>
          </div>

          {/* Content */}
          {isEditing ? (
            <CommentEditor
              postId={comment.postId}
              commentId={comment.id}
              initialContent={comment.content}
              isEdit
              onSuccess={handleEditSuccess}
              onCancel={() => setIsEditing(false)}
            />
          ) : (
            <div className="prose prose-sm max-w-none">
              <p className="whitespace-pre-wrap">{comment.content}</p>
            </div>
          )}

          {/* Actions */}
          {!isEditing && (
            <div className="mt-2 flex items-center gap-4">
              <Button
                variant="ghost"
                size="sm"
                onClick={handleLike}
                className={comment.isLiked ? 'text-primary' : ''}
              >
                <ThumbsUp
                  className={`mr-1 h-4 w-4 ${comment.isLiked ? 'fill-current' : ''}`}
                />
                {comment.likeCount}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                className={comment.isDisliked ? 'text-destructive' : ''}
              >
                <ThumbsDown
                  className={`mr-1 h-4 w-4 ${comment.isDisliked ? 'fill-current' : ''}`}
                />
                {comment.dislikeCount}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => onReply(comment.id)}
              >
                <MessageSquare className="mr-1 h-4 w-4" />
                回复
              </Button>

              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button variant="ghost" size="sm">
                    <MoreHorizontal className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem onClick={() => setIsEditing(true)}>
                    编辑
                  </DropdownMenuItem>
                  <DropdownMenuItem onClick={handleDelete} className="text-destructive">
                    删除
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          )}

          {/* Reply Editor */}
          {replyingTo === comment.id && (
            <div className="mt-3 rounded-lg border p-3">
              <CommentEditor
                postId={comment.postId}
                parentId={comment.id}
                onSuccess={() => {
                  onCancelReply();
                  onSuccess();
                }}
                onCancel={onCancelReply}
              />
            </div>
          )}

          {/* Replies */}
          {comment.replies && comment.replies.length > 0 && (
            <div className="mt-3 space-y-3 border-l-2 border-muted pl-4">
              {comment.replies.map((reply) => (
                <CommentItem
                  key={reply.id}
                  comment={reply}
                  onReply={onReply}
                  replyingTo={replyingTo}
                  onCancelReply={onCancelReply}
                  onSuccess={onSuccess}
                />
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

export function CommentList({ postId }: CommentListProps) {
  const [replyingTo, setReplyingTo] = useState<string | null>(null);
  const { data, isLoading, refetch } = useComments({
    postId,
    page: 1,
    pageSize: 50,
    sortBy: 'latest',
  });

  const comments: Comment[] = data?.data?.comments || [];

  if (isLoading) {
    return (
      <div className="space-y-4">
        {Array.from({ length: 3 }).map((_, i) => (
          <div key={i} className="flex gap-3">
            <Skeleton className="h-8 w-8 rounded-full" />
            <div className="flex-1 space-y-2">
              <Skeleton className="h-4 w-32" />
              <Skeleton className="h-3 w-full" />
              <Skeleton className="h-3 w-3/4" />
            </div>
          </div>
        ))}
      </div>
    );
  }

  if (comments.length === 0) {
    return (
      <div className="py-8 text-center text-muted-foreground">
        暂无评论，来发表第一条评论吧
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {comments.map((comment) => (
        <CommentItem
          key={comment.id}
          comment={comment}
          onReply={setReplyingTo}
          replyingTo={replyingTo}
          onCancelReply={() => setReplyingTo(null)}
          onSuccess={refetch}
        />
      ))}
    </div>
  );
}

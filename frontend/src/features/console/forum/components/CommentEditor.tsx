import { useState, useRef } from 'react';
import { Send, Image, AtSign, Smile, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { useToast } from '@/hooks/use-toast';
import { useCreateComment, useCreatePost, useUpdatePost } from '../hooks/useForum';

interface CommentEditorProps {
  postId: string;
  parentId?: string;
  onSuccess?: () => void;
  onCancel?: () => void;
  initialContent?: string;
  isEdit?: boolean;
  commentId?: string;
}

export function CommentEditor({
  postId,
  parentId,
  onSuccess,
  onCancel,
  initialContent = '',
  isEdit = false,
  commentId,
}: CommentEditorProps) {
  const [content, setContent] = useState(initialContent);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const { toast } = useToast();
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const createMutation = useCreateComment();
  const updateMutation = useUpdatePost();

  const handleSubmit = async () => {
    if (!content.trim()) {
      toast({
        title: '请输入内容',
        variant: 'destructive',
      });
      return;
    }

    setIsSubmitting(true);
    try {
      if (isEdit && commentId) {
        await updateMutation.mutateAsync({
          id: commentId,
          data: { content },
        });
        toast({ title: '更新成功' });
      } else {
        await createMutation.mutateAsync({
          postId,
          parentId,
          content,
        });
        toast({ title: '评论成功' });
      }
      setContent('');
      onSuccess?.();
    } catch (error) {
      toast({
        title: isEdit ? '更新失败' : '评论失败',
        description: '请稍后重试',
        variant: 'destructive',
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
      handleSubmit();
    }
  };

  const insertMention = () => {
    const textarea = textareaRef.current;
    if (!textarea) return;

    const start = textarea.selectionStart;
    const end = textarea.selectionEnd;
    const newContent = content.slice(0, start) + '@' + content.slice(end);
    setContent(newContent);

    setTimeout(() => {
      textarea.focus();
      textarea.setSelectionRange(start + 1, start + 1);
    }, 0);
  };

  return (
    <div className="space-y-3">
      <Textarea
        ref={textareaRef}
        value={content}
        onChange={(e) => setContent(e.target.value)}
        onKeyDown={handleKeyDown}
        placeholder={parentId ? '回复评论...' : '写下你的评论...'}
        className="min-h-[100px] resize-none"
        disabled={isSubmitting}
      />

      {/* Toolbar */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <Button
            variant="ghost"
            size="sm"
            onClick={insertMention}
            disabled={isSubmitting}
          >
            <AtSign className="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="sm" disabled={isSubmitting}>
            <Image className="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="sm" disabled={isSubmitting}>
            <Smile className="h-4 w-4" />
          </Button>
        </div>

        <div className="flex items-center gap-2">
          {onCancel && (
            <Button
              variant="ghost"
              size="sm"
              onClick={onCancel}
              disabled={isSubmitting}
            >
              <X className="mr-2 h-4 w-4" />
              取消
            </Button>
          )}
          <Button
            size="sm"
            onClick={handleSubmit}
            disabled={isSubmitting || !content.trim()}
          >
            <Send className="mr-2 h-4 w-4" />
            {isEdit ? '更新' : parentId ? '回复' : '评论'}
          </Button>
        </div>
      </div>

      {/* Character count */}
      <div className="text-right text-xs text-muted-foreground">
        {content.length}/5000
      </div>
    </div>
  );
}

interface PostEditorProps {
  onSuccess?: () => void;
  onCancel?: () => void;
  initialData?: {
    id: string;
    title: string;
    content: string;
    categoryId?: string;
    tags?: string[];
    type?: string;
  };
}

export function PostEditor({ onSuccess, onCancel, initialData }: PostEditorProps) {
  const [title, setTitle] = useState(initialData?.title || '');
  const [content, setContent] = useState(initialData?.content || '');
  const [categoryId, setCategoryId] = useState(initialData?.categoryId || '');
  const [tags, setTags] = useState<string[]>(initialData?.tags || []);
  const [tagInput, setTagInput] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const { toast } = useToast();

  const createMutation = useCreatePost();
  const updateMutation = useUpdatePost();

  const handleSubmit = async () => {
    if (!title.trim() || title.length < 5) {
      toast({
        title: '标题至少需要5个字符',
        variant: 'destructive',
      });
      return;
    }

    if (!content.trim() || content.length < 10) {
      toast({
        title: '内容至少需要10个字符',
        variant: 'destructive',
      });
      return;
    }

    setIsSubmitting(true);
    try {
      if (initialData?.id) {
        await updateMutation.mutateAsync({
          id: initialData.id,
          data: {
            title,
            content,
            categoryId,
            tags,
          },
        });
        toast({ title: '更新成功' });
      } else {
        await createMutation.mutateAsync({
          title,
          content,
          categoryId,
          tags,
          type: 'normal',
        });
        toast({ title: '发布成功' });
      }
      setTitle('');
      setContent('');
      setTags([]);
      onSuccess?.();
    } catch (error) {
      toast({
        title: initialData?.id ? '更新失败' : '发布失败',
        description: '请稍后重试',
        variant: 'destructive',
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleAddTag = () => {
    if (tagInput.trim() && !tags.includes(tagInput.trim())) {
      setTags([...tags, tagInput.trim()]);
      setTagInput('');
    }
  };

  const handleRemoveTag = (tagToRemove: string) => {
    setTags(tags.filter((tag) => tag !== tagToRemove));
  };

  const handleTagKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') {
      e.preventDefault();
      handleAddTag();
    }
  };

  return (
    <div className="space-y-4">
      {/* Title */}
      <div>
        <input
          type="text"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="请输入标题..."
          className="w-full border-b border-transparent bg-transparent pb-2 text-xl font-semibold outline-none transition-colors focus:border-primary"
          disabled={isSubmitting}
        />
      </div>

      {/* Content */}
      <Textarea
        value={content}
        onChange={(e) => setContent(e.target.value)}
        placeholder="写下你的内容..."
        className="min-h-[200px] resize-none"
        disabled={isSubmitting}
      />

      {/* Tags */}
      <div className="space-y-2">
        <div className="flex items-center gap-2">
          <input
            type="text"
            value={tagInput}
            onChange={(e) => setTagInput(e.target.value)}
            onKeyDown={handleTagKeyDown}
            placeholder="添加标签，按回车确认"
            className="flex-1 rounded-md border px-3 py-2 text-sm outline-none focus:border-primary"
            disabled={isSubmitting}
          />
          <Button
            size="sm"
            onClick={handleAddTag}
            disabled={!tagInput.trim() || isSubmitting}
          >
            添加
          </Button>
        </div>
        {tags.length > 0 && (
          <div className="flex flex-wrap gap-2">
            {tags.map((tag) => (
              <span
                key={tag}
                className="inline-flex items-center gap-1 rounded-full bg-muted px-3 py-1 text-sm"
              >
                #{tag}
                <button
                  onClick={() => handleRemoveTag(tag)}
                  className="text-muted-foreground hover:text-foreground"
                  disabled={isSubmitting}
                >
                  <X className="h-3 w-3" />
                </button>
              </span>
            ))}
          </div>
        )}
      </div>

      {/* Actions */}
      <div className="flex items-center justify-end gap-2">
        {onCancel && (
          <Button variant="ghost" onClick={onCancel} disabled={isSubmitting}>
            取消
          </Button>
        )}
        <Button
          onClick={handleSubmit}
          disabled={isSubmitting || !title.trim() || !content.trim()}
        >
          {isSubmitting ? '提交中...' : initialData?.id ? '更新' : '发布'}
        </Button>
      </div>
    </div>
  );
}

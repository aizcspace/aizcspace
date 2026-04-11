import { useState } from 'react';
import { X, Tag, Hash, Sparkles, MessageSquare, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Badge } from '@/components/ui/badge';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { motion } from 'framer-motion';
import type { Category } from '../api/communityApi';

interface CreatePostModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (data: {
    title: string;
    content: string;
    category: string;
    tags: string[];
  }) => Promise<void>;
  categories: Category[];
  loading?: boolean;
}

export function CreatePostModal({
  isOpen,
  onClose,
  onSubmit,
  categories,
  loading = false
}: CreatePostModalProps) {
  const [title, setTitle] = useState('');
  const [content, setContent] = useState('');
  const [category, setCategory] = useState('');
  const [tagInput, setTagInput] = useState('');
  const [tags, setTags] = useState<string[]>([]);
  const isZh = true;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!title.trim() || !content.trim() || !category) {
      return;
    }

    try {
      await onSubmit({
        title: title.trim(),
        content: content.trim(),
        category,
        tags
      });

      // 重置表单
      setTitle('');
      setContent('');
      setCategory('');
      setTags([]);
      setTagInput('');
      onClose();
    } catch (error) {
      console.error('Failed to create post:', error);
    }
  };

  const handleAddTag = () => {
    const tag = tagInput.trim();
    if (tag && !tags.includes(tag) && tags.length < 5) {
      setTags([...tags, tag]);
      setTagInput('');
    }
  };

  const handleRemoveTag = (tagToRemove: string) => {
    setTags(tags.filter(tag => tag !== tagToRemove));
  };

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleAddTag();
    }
  };

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-2xl max-h-[90vh] overflow-y-auto bg-slate-950 border border-white/10 p-0">
        <DialogHeader className="sticky top-0 z-20 bg-slate-900/90 backdrop-blur-xl border-b border-white/10 px-6 py-4">
          <div className="flex items-center justify-between">
            <DialogTitle className="flex items-center gap-2 text-white">
              <div className="p-2 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500">
                <Plus className="w-5 h-5 text-white" />
              </div>
              <span>{isZh ? '发布新话题' : 'Create New Topic'}</span>
            </DialogTitle>
          </div>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="p-6 space-y-6">
          {/* 标题 */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3 }}
          >
            <label className="block text-sm font-medium text-gray-300 mb-2">
              {isZh ? '标题' : 'Title'} <span className="text-red-400">*</span>
            </label>
            <Input
              value={title}
              onChange={(e: React.ChangeEvent<HTMLInputElement>) => setTitle(e.target.value)}
              placeholder={isZh ? '输入话题标题...' : 'Enter topic title...'}
              maxLength={100}
              required
              className="bg-slate-900/50 border-white/10 text-white placeholder:text-gray-500 focus:bg-slate-900/70 focus:border-blue-500/50 h-11 rounded-xl"
            />
            <p className="text-xs text-gray-500 mt-1">
              {title.length}/100
            </p>
          </motion.div>

          {/* 分类 */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3, delay: 0.1 }}
          >
            <label className="block text-sm font-medium text-gray-300 mb-2">
              {isZh ? '分类' : 'Category'} <span className="text-red-400">*</span>
            </label>
            <Select value={category} onValueChange={setCategory} required>
              <SelectTrigger className="bg-slate-900/50 border-white/10 text-white h-11 rounded-xl focus:ring-blue-500/50">
                <SelectValue placeholder={isZh ? '选择分类' : 'Select category'} />
              </SelectTrigger>
              <SelectContent className="bg-slate-900 border-white/10">
                {categories.map((cat) => (
                  <SelectItem
                    key={cat.id}
                    value={cat.id}
                    className="text-gray-300 hover:bg-white/5 focus:bg-white/5 focus:text-white"
                  >
                    <div className="flex items-center">
                      <span className="mr-2">{cat.icon}</span>
                      <span>{isZh ? cat.name : cat.nameEn}</span>
                    </div>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </motion.div>

          {/* 内容 */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3, delay: 0.2 }}
          >
            <label className="block text-sm font-medium text-gray-300 mb-2">
              {isZh ? '内容' : 'Content'} <span className="text-red-400">*</span>
            </label>
            <Textarea
              value={content}
              onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) => setContent(e.target.value)}
              placeholder={isZh ? '详细描述你的话题...' : 'Describe your topic in detail...'}
              rows={8}
              required
              className="bg-slate-900/50 border-white/10 text-white placeholder:text-gray-500 focus:bg-slate-900/70 focus:border-blue-500/50 rounded-xl resize-none"
            />
            <p className="text-xs text-gray-500 mt-1">
              {content.length} {isZh ? '字符' : 'characters'}
            </p>
          </motion.div>

          {/* 标签 */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3, delay: 0.3 }}
          >
            <label className="block text-sm font-medium text-gray-300 mb-2">
              {isZh ? '标签' : 'Tags'} ({tags.length}/5)
            </label>
            <div className="flex items-center space-x-2 mb-2">
              <div className="relative flex-1">
                <Hash className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-500 w-4 h-4" />
                <Input
                  value={tagInput}
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => setTagInput(e.target.value)}
                  onKeyPress={handleKeyPress}
                  placeholder={isZh ? '输入标签并按回车添加' : 'Enter tag and press Enter to add'}
                  className="pl-10 bg-slate-900/50 border-white/10 text-white placeholder:text-gray-500 focus:bg-slate-900/70 focus:border-blue-500/50 h-11 rounded-xl"
                  maxLength={20}
                />
              </div>
              <Button
                type="button"
                variant="outline"
                onClick={handleAddTag}
                disabled={!tagInput.trim() || tags.includes(tagInput.trim()) || tags.length >= 5}
                className="rounded-xl border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white hover:border-white/20 h-11"
              >
                <Tag className="w-4 h-4 mr-1" />
                {isZh ? '添加' : 'Add'}
              </Button>
            </div>

            {tags.length > 0 && (
              <div className="flex flex-wrap gap-2">
                {tags.map((tag) => (
                  <motion.div
                    key={tag}
                    initial={{ scale: 0, opacity: 0 }}
                    animate={{ scale: 1, opacity: 1 }}
                    exit={{ scale: 0, opacity: 0 }}
                  >
                    <Badge
                      variant="secondary"
                      className="flex items-center space-x-1 bg-blue-500/10 text-blue-400 border-blue-500/30 hover:bg-blue-500/20"
                    >
                      <span>#{tag}</span>
                      <button
                        type="button"
                        onClick={() => handleRemoveTag(tag)}
                        className="ml-1 hover:text-red-400 transition-colors"
                      >
                        <X className="w-3 h-3" />
                      </button>
                    </Badge>
                  </motion.div>
                ))}
              </div>
            )}
          </motion.div>

          {/* 按钮 */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3, delay: 0.4 }}
            className="flex justify-end space-x-3 pt-4 border-t border-white/10"
          >
            <Button
              type="button"
              variant="outline"
              onClick={onClose}
              disabled={loading}
              className="rounded-xl border-white/10 bg-white/5 text-gray-300 hover:bg-white/10 hover:text-white"
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              disabled={loading || !title.trim() || !content.trim() || !category}
              className="rounded-xl bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:from-blue-600 hover:via-purple-600 hover:to-pink-600 text-white shadow-lg shadow-purple-500/25"
            >
              {loading ? (
                <>
                  <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2" />
                  {isZh ? '发布中...' : 'Publishing...'}
                </>
              ) : (
                <>
                  <Sparkles className="w-4 h-4 mr-2" />
                  {isZh ? '发布话题' : 'Publish Topic'}
                </>
              )}
            </Button>
          </motion.div>
        </form>
      </DialogContent>
    </Dialog>
  );
}

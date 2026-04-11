import { useState } from 'react';
import { X, MessageSquare, Users, Settings, Hash } from 'lucide-react';
import { Button } from '../../../../components/ui/button';
import { Input } from '../../../../components/ui/input';
import { Textarea } from '../../../../components/ui/textarea';
import { Badge } from '../../../../components/ui/badge';
import { useLanguage } from '../../../../context/LanguageContext';

interface CreateProjectForumModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (data: {
    projectId: string;
    projectName: string;
    forumName: string;
    description: string;
    tags: string[];
    isPublic: boolean;
  }) => Promise<void>;
  projectId: string;
  projectName: string;
  loading?: boolean;
}

export function CreateProjectForumModal({
  isOpen,
  onClose,
  onSubmit,
  projectId,
  projectName,
  loading = false
}: CreateProjectForumModalProps) {
  const { isZh } = useLanguage();
  const [forumName, setForumName] = useState(projectName + (isZh ? ' 讨论区' : ' Forum'));
  const [description, setDescription] = useState('');
  const [tagInput, setTagInput] = useState('');
  const [tags, setTags] = useState<string[]>([]);
  const [isPublic, setIsPublic] = useState(true);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!forumName.trim()) {
      return;
    }

    try {
      await onSubmit({
        projectId,
        projectName,
        forumName: forumName.trim(),
        description: description.trim(),
        tags,
        isPublic
      });
      
      // 重置表单
      setForumName(projectName + (isZh ? ' 讨论区' : ' Forum'));
      setDescription('');
      setTags([]);
      setTagInput('');
      onClose();
    } catch (error) {
      console.error('Failed to create project forum:', error);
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

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
      <div className="bg-white rounded-lg shadow-xl w-full max-w-2xl max-h-[90vh] overflow-y-auto">
        <div className="flex items-center justify-between p-6 border-b">
          <div className="flex items-center space-x-3">
            <div className="w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center">
              <MessageSquare className="w-5 h-5 text-blue-600" />
            </div>
            <div>
              <h2 className="text-xl font-semibold text-gray-900">
                {isZh ? '创建项目论坛' : 'Create Project Forum'}
              </h2>
              <p className="text-sm text-gray-500">
                {isZh ? `为项目"${projectName}"创建专属讨论空间` : `Create a dedicated discussion space for project "${projectName}"`}
              </p>
            </div>
          </div>
          <Button
            variant="ghost"
            size="sm"
            onClick={onClose}
            disabled={loading}
          >
            <X className="w-4 h-4" />
          </Button>
        </div>

        <form onSubmit={handleSubmit} className="p-6 space-y-6">
          {/* 项目信息 */}
          <div className="bg-gray-50 rounded-lg p-4">
            <h3 className="text-sm font-medium text-gray-900 mb-2">
              {isZh ? '项目信息' : 'Project Information'}
            </h3>
            <div className="text-sm text-gray-600">
              <div className="font-medium">{projectName}</div>
              <div className="text-xs text-gray-500">ID: {projectId}</div>
            </div>
          </div>

          {/* 论坛名称 */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              {isZh ? '论坛名称' : 'Forum Name'} *
            </label>
            <Input
              value={forumName}
              onChange={(e: React.ChangeEvent<HTMLInputElement>) => setForumName(e.target.value)}
              placeholder={isZh ? '输入论坛名称...' : 'Enter forum name...'}
              maxLength={50}
              required
            />
            <p className="text-xs text-gray-500 mt-1">
              {forumName.length}/50
            </p>
          </div>

          {/* 论坛描述 */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              {isZh ? '论坛描述' : 'Forum Description'}
            </label>
            <Textarea
              value={description}
              onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) => setDescription(e.target.value)}
              placeholder={isZh ? '描述这个论坛的用途和规则...' : 'Describe the purpose and rules of this forum...'}
              rows={4}
              maxLength={200}
            />
            <p className="text-xs text-gray-500 mt-1">
              {description.length}/200
            </p>
          </div>

          {/* 标签 */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              {isZh ? '标签' : 'Tags'} ({tags.length}/5)
            </label>
            <div className="flex items-center space-x-2 mb-2">
              <div className="relative flex-1">
                <Hash className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 w-4 h-4" />
                <Input
                  value={tagInput}
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => setTagInput(e.target.value)}
                  onKeyPress={handleKeyPress}
                  placeholder={isZh ? '输入标签并按回车添加' : 'Enter tag and press Enter to add'}
                  className="pl-10"
                  maxLength={20}
                />
              </div>
              <Button
                type="button"
                variant="outline"
                onClick={handleAddTag}
                disabled={!tagInput.trim() || tags.includes(tagInput.trim()) || tags.length >= 5}
              >
                <Hash className="w-4 h-4 mr-1" />
                {isZh ? '添加' : 'Add'}
              </Button>
            </div>
            
            {tags.length > 0 && (
              <div className="flex flex-wrap gap-2">
                {tags.map((tag) => (
                  <Badge
                    key={tag}
                    variant="secondary"
                    className="flex items-center space-x-1"
                  >
                    <span>#{tag}</span>
                    <button
                      type="button"
                      onClick={() => handleRemoveTag(tag)}
                      className="ml-1 hover:text-red-500"
                    >
                      <X className="w-3 h-3" />
                    </button>
                  </Badge>
                ))}
              </div>
            )}
          </div>

          {/* 权限设置 */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-3">
              {isZh ? '访问权限' : 'Access Permission'}
            </label>
            <div className="space-y-3">
              <label className="flex items-center space-x-3 cursor-pointer">
                <input
                  type="radio"
                  name="permission"
                  checked={isPublic}
                  onChange={() => setIsPublic(true)}
                  className="w-4 h-4 text-blue-600"
                />
                <div className="flex items-center space-x-2">
                  <Users className="w-4 h-4 text-green-600" />
                  <div>
                    <div className="font-medium text-gray-900">
                      {isZh ? '公开论坛' : 'Public Forum'}
                    </div>
                    <div className="text-sm text-gray-500">
                      {isZh ? '所有用户都可以查看和参与讨论' : 'All users can view and participate in discussions'}
                    </div>
                  </div>
                </div>
              </label>
              
              <label className="flex items-center space-x-3 cursor-pointer">
                <input
                  type="radio"
                  name="permission"
                  checked={!isPublic}
                  onChange={() => setIsPublic(false)}
                  className="w-4 h-4 text-blue-600"
                />
                <div className="flex items-center space-x-2">
                  <Settings className="w-4 h-4 text-orange-600" />
                  <div>
                    <div className="font-medium text-gray-900">
                      {isZh ? '私有论坛' : 'Private Forum'}
                    </div>
                    <div className="text-sm text-gray-500">
                      {isZh ? '仅项目成员可以查看和参与讨论' : 'Only project members can view and participate in discussions'}
                    </div>
                  </div>
                </div>
              </label>
            </div>
          </div>

          {/* 按钮 */}
          <div className="flex justify-end space-x-3 pt-4 border-t">
            <Button
              type="button"
              variant="outline"
              onClick={onClose}
              disabled={loading}
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              disabled={loading || !forumName.trim()}
              className="bg-blue-600 hover:bg-blue-700"
            >
              {loading ? (
                <>
                  <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2" />
                  {isZh ? '创建中...' : 'Creating...'}
                </>
              ) : (
                <>
                  <MessageSquare className="w-4 h-4 mr-2" />
                  {isZh ? '创建论坛' : 'Create Forum'}
                </>
              )}
            </Button>
          </div>
        </form>
      </div>
    </div>
  );
}

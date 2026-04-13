/**
 * 视频项目管理 - 创建项目
 */

import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import {
  Video,
  ArrowLeft,
  Sparkles,
  Upload,
  Wand2,
  Film,
  Clapperboard,
  ChevronRight,
  Loader2,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Badge } from '@/components/ui/badge';
import { motion } from 'framer-motion';
import { useVideoProjects, useVideoUpload } from '../hooks';
import type { VideoCategory } from '../types';

const categories: { value: VideoCategory; label: string; icon: React.ReactNode; description: string }[] = [
  {
    value: 'product',
    label: '产品视频',
    icon: <Film className="w-5 h-5" />,
    description: '产品展示、功能介绍、宣传片',
  },
  {
    value: 'tutorial',
    label: '教程视频',
    icon: <Clapperboard className="w-5 h-5" />,
    description: '教学、培训、操作指南',
  },
  {
    value: 'marketing',
    label: '营销视频',
    icon: <Sparkles className="w-5 h-5" />,
    description: '广告、推广、社交媒体内容',
  },
  {
    value: 'social',
    label: '社交视频',
    icon: <Video className="w-5 h-5" />,
    description: '短视频、Vlog、直播回放',
  },
  {
    value: 'entertainment',
    label: '娱乐视频',
    icon: <Wand2 className="w-5 h-5" />,
    description: '娱乐、搞笑、创意内容',
  },
  {
    value: 'education',
    label: '教育视频',
    icon: <Film className="w-5 h-5" />,
    description: '课程、讲座、知识分享',
  },
];

interface CreationOption {
  id: string;
  title: string;
  description: string;
  icon: React.ReactNode;
  color: string;
}

export default function VideoProjectCreate() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const navigation = useNavigationAdapter();
  const { createProject } = useVideoProjects();
  const { uploadFile } = useVideoUpload();

  const [step, setStep] = useState<'method' | 'details' | 'ai'>('method');
  const [selectedMethod, setSelectedMethod] = useState<string>('');
  const [isCreating, setIsCreating] = useState(false);

  // Form state
  const [projectName, setProjectName] = useState('');
  const [description, setDescription] = useState('');
  const [category, setCategory] = useState<VideoCategory>('product');
  const [tags, setTags] = useState<string[]>([]);
  const [tagInput, setTagInput] = useState('');

  const creationOptions: CreationOption[] = [
    {
      id: 'ai-generate',
      title: isZh ? 'AI生成视频' : 'AI Generate Video',
      description: isZh ? '使用AI从文本或图片生成视频' : 'Generate video from text or images using AI',
      icon: <Wand2 className="w-6 h-6" />,
      color: 'bg-purple-500',
    },
    {
      id: 'upload',
      title: isZh ? '上传视频' : 'Upload Video',
      description: isZh ? '上传现有视频进行编辑' : 'Upload existing video for editing',
      icon: <Upload className="w-6 h-6" />,
      color: 'bg-blue-500',
    },
    {
      id: 'template',
      title: isZh ? '使用模板' : 'Use Template',
      description: isZh ? '从预设模板快速开始' : 'Start quickly with preset templates',
      icon: <Film className="w-6 h-6" />,
      color: 'bg-green-500',
    },
    {
      id: 'blank',
      title: isZh ? '空白项目' : 'Blank Project',
      description: isZh ? '从零开始创建视频' : 'Create video from scratch',
      icon: <Video className="w-6 h-6" />,
      color: 'bg-gray-500',
    },
  ];

  const handleMethodSelect = (methodId: string) => {
    setSelectedMethod(methodId);
    if (methodId === 'ai-generate') {
      setStep('ai');
    } else {
      setStep('details');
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

  const handleCreateProject = async () => {
    if (!projectName.trim()) {
      toast({
        title: isZh ? '请输入项目名称' : 'Please enter project name',
        variant: 'destructive',
      });
      return;
    }

    setIsCreating(true);
    try {
      const newProject = await createProject({
        name: projectName,
        description,
        category,
        tags,
        status: 'editing',
      });

      toast({
        title: isZh ? '项目创建成功' : 'Project created successfully',
      });

      // Navigate based on creation method
      switch (selectedMethod) {
        case 'ai-generate':
          navigation.push(`/console/video/projects/${newProject.id}/ai-generate`);
          break;
        case 'upload':
          navigation.push(`/console/video/projects/${newProject.id}/upload`);
          break;
        default:
          navigation.push(`/console/video/projects/${newProject.id}`);
      }
    } catch (error) {
      // Error handled by hook
    } finally {
      setIsCreating(false);
    }
  };

  const renderMethodSelection = () => (
    <div className="space-y-6">
      <div className="text-center">
        <h2 className="text-2xl font-bold">
          {isZh ? '选择创建方式' : 'Choose Creation Method'}
        </h2>
        <p className="text-muted-foreground mt-2">
          {isZh ? '选择最适合你需求的方式来创建视频项目' : 'Choose the best way to create your video project'}
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {creationOptions.map((option) => (
          <motion.div
            key={option.id}
            whileHover={{ scale: 1.02 }}
            whileTap={{ scale: 0.98 }}
          >
            <Card
              className={`cursor-pointer transition-all hover:shadow-lg ${
                selectedMethod === option.id ? 'ring-2 ring-primary' : ''
              }`}
              onClick={() => handleMethodSelect(option.id)}
            >
              <CardContent className="p-6">
                <div className="flex items-start gap-4">
                  <div className={`${option.color} p-3 rounded-lg text-white`}>
                    {option.icon}
                  </div>
                  <div className="flex-1">
                    <h3 className="font-semibold text-lg">{option.title}</h3>
                    <p className="text-sm text-muted-foreground mt-1">
                      {option.description}
                    </p>
                  </div>
                  <ChevronRight className="w-5 h-5 text-muted-foreground" />
                </div>
              </CardContent>
            </Card>
          </motion.div>
        ))}
      </div>
    </div>
  );

  const renderDetailsForm = () => (
    <div className="max-w-2xl mx-auto space-y-6">
      <div className="flex items-center gap-4 mb-6">
        <Button variant="ghost" size="icon" onClick={() => setStep('method')}>
          <ArrowLeft className="w-5 h-5" />
        </Button>
        <div>
          <h2 className="text-2xl font-bold">
            {isZh ? '项目详情' : 'Project Details'}
          </h2>
          <p className="text-muted-foreground">
            {isZh ? '填写项目的基本信息' : 'Fill in the basic information'}
          </p>
        </div>
      </div>

      <Card>
        <CardContent className="p-6 space-y-6">
          {/* Project Name */}
          <div className="space-y-2">
            <Label htmlFor="name">
              {isZh ? '项目名称 *' : 'Project Name *'}
            </Label>
            <Input
              id="name"
              placeholder={isZh ? '输入项目名称' : 'Enter project name'}
              value={projectName}
              onChange={(e) => setProjectName(e.target.value)}
            />
          </div>

          {/* Description */}
          <div className="space-y-2">
            <Label htmlFor="description">
              {isZh ? '项目描述' : 'Description'}
            </Label>
            <Textarea
              id="description"
              placeholder={isZh ? '描述你的视频项目...' : 'Describe your video project...'}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={4}
            />
          </div>

          {/* Category */}
          <div className="space-y-2">
            <Label>{isZh ? '视频类别' : 'Category'}</Label>
            <Select value={category} onValueChange={(v) => setCategory(v as VideoCategory)}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {categories.map((cat) => (
                  <SelectItem key={cat.value} value={cat.value}>
                    <div className="flex items-center gap-2">
                      {cat.icon}
                      <span>{isZh ? cat.label : cat.value}</span>
                    </div>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {/* Tags */}
          <div className="space-y-2">
            <Label>{isZh ? '标签' : 'Tags'}</Label>
            <div className="flex gap-2">
              <Input
                placeholder={isZh ? '添加标签...' : 'Add tag...'}
                value={tagInput}
                onChange={(e) => setTagInput(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && (e.preventDefault(), handleAddTag())}
              />
              <Button type="button" variant="outline" onClick={handleAddTag}>
                {isZh ? '添加' : 'Add'}
              </Button>
            </div>
            <div className="flex flex-wrap gap-2 mt-2">
              {tags.map((tag) => (
                <Badge
                  key={tag}
                  variant="secondary"
                  className="cursor-pointer hover:bg-destructive hover:text-destructive-foreground"
                  onClick={() => handleRemoveTag(tag)}
                >
                  {tag} ×
                </Badge>
              ))}
            </div>
          </div>
        </CardContent>
      </Card>

      <div className="flex justify-end gap-4">
        <Button variant="outline" onClick={() => setStep('method')}>
          {isZh ? '返回' : 'Back'}
        </Button>
        <Button onClick={handleCreateProject} disabled={isCreating}>
          {isCreating && <Loader2 className="w-4 h-4 mr-2 animate-spin" />}
          {isZh ? '创建项目' : 'Create Project'}
        </Button>
      </div>
    </div>
  );

  const renderAIOptions = () => (
    <div className="max-w-2xl mx-auto space-y-6">
      <div className="flex items-center gap-4 mb-6">
        <Button variant="ghost" size="icon" onClick={() => setStep('method')}>
          <ArrowLeft className="w-5 h-5" />
        </Button>
        <div>
          <h2 className="text-2xl font-bold">
            {isZh ? 'AI生成设置' : 'AI Generation Settings'}
          </h2>
          <p className="text-muted-foreground">
            {isZh ? '配置AI视频生成参数' : 'Configure AI video generation parameters'}
          </p>
        </div>
      </div>

      <Card>
        <CardContent className="p-6 space-y-6">
          {/* Project Name */}
          <div className="space-y-2">
            <Label htmlFor="ai-name">
              {isZh ? '项目名称 *' : 'Project Name *'}
            </Label>
            <Input
              id="ai-name"
              placeholder={isZh ? '输入项目名称' : 'Enter project name'}
              value={projectName}
              onChange={(e) => setProjectName(e.target.value)}
            />
          </div>

          {/* Description */}
          <div className="space-y-2">
            <Label htmlFor="ai-description">
              {isZh ? '视频描述' : 'Video Description'}
            </Label>
            <Textarea
              id="ai-description"
              placeholder={isZh ? '详细描述你想要生成的视频内容...' : 'Describe in detail what you want to generate...'}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={4}
            />
          </div>

          {/* Category */}
          <div className="space-y-2">
            <Label>{isZh ? '视频类别' : 'Category'}</Label>
            <Select value={category} onValueChange={(v) => setCategory(v as VideoCategory)}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {categories.map((cat) => (
                  <SelectItem key={cat.value} value={cat.value}>
                    <div className="flex items-center gap-2">
                      {cat.icon}
                      <span>{isZh ? cat.label : cat.value}</span>
                    </div>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </CardContent>
      </Card>

      <div className="flex justify-end gap-4">
        <Button variant="outline" onClick={() => setStep('method')}>
          {isZh ? '返回' : 'Back'}
        </Button>
        <Button onClick={handleCreateProject} disabled={isCreating}>
          {isCreating && <Loader2 className="w-4 h-4 mr-2 animate-spin" />}
          {isZh ? '创建并继续' : 'Create & Continue'}
        </Button>
      </div>
    </div>
  );

  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <div className="flex items-center gap-4 p-6 border-b">
        <Button variant="ghost" size="icon" onClick={() => navigation.replace('/console/video/projects')}>
          <ArrowLeft className="w-5 h-5" />
        </Button>
        <div>
          <h1 className="text-2xl font-bold">
            {isZh ? '创建视频项目' : 'Create Video Project'}
          </h1>
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-auto p-6">
        {step === 'method' && renderMethodSelection()}
        {step === 'details' && renderDetailsForm()}
        {step === 'ai' && renderAIOptions()}
      </div>
    </div>
  );
}

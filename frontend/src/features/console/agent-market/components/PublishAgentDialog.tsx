/**
 * PublishAgentDialog - 发布Agent对话框
 *
 * 用户在各工作台创建Agent后，通过此对话框发布到Agent市场
 * 包含：基本信息、组件配置、演示设置、定价、K8S服务配置
 */

import { useState, useRef } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import { motion, AnimatePresence } from 'framer-motion';
import {
  X,
  ChevronRight,
  ChevronLeft,
  Upload,
  Play,
  Plus,
  Trash2,
  Code2,
  Server,
  Puzzle,
  Terminal,
  Bot,
  Check,
  Loader2,
  Gift,
  ShoppingCart,
  RefreshCw,
  Zap,
  Cpu,
  Globe,
  Settings,
  AlertCircle,
  Sparkles,
  Image as ImageIcon,
  Video,
  Type,
  FileText,
} from 'lucide-react';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Switch } from '@/components/ui/switch';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import type {
  WorkbenchType,
  AgentComponent,
  AgentDemo,
  PricingConfig,
  PublishAgentRequest,
  PricingType,
} from '../types';
import { WORKBENCH_CONFIG, AGENT_CATEGORIES, PRICING_TYPE_CONFIG } from '../types';

interface PublishAgentDialogProps {
  isOpen: boolean;
  onClose: () => void;
  workbenchType: WorkbenchType;
  sourceAgentId: string;
  sourceAgentName: string;
  initialComponents?: AgentComponent[];
}

const STEPS = {
  basic: { id: 0, key: 'basic', title: { zh: '基本信息', en: 'Basic Info' } },
  components: { id: 1, key: 'components', title: { zh: '组件配置', en: 'Components' } },
  demo: { id: 2, key: 'demo', title: { zh: '演示设置', en: 'Demo' } },
  pricing: { id: 3, key: 'pricing', title: { zh: '定价设置', en: 'Pricing' } },
  review: { id: 4, key: 'review', title: { zh: '预览发布', en: 'Review' } },
};

const TEXT = {
  title: { zh: '发布 Agent 到市场', en: 'Publish Agent to Market' },
  subtitle: { zh: '将您的 Agent 发布到市场，让其他用户购买使用', en: 'Publish your agent to the market for others to purchase' },
  next: { zh: '下一步', en: 'Next' },
  back: { zh: '上一步', en: 'Back' },
  publish: { zh: '发布', en: 'Publish' },
  cancel: { zh: '取消', en: 'Cancel' },
  saving: { zh: '保存中...', en: 'Saving...' },
  publishing: { zh: '发布中...', en: 'Publishing...' },

  // 基本信息
  agentName: { zh: 'Agent 名称', en: 'Agent Name' },
  agentNamePlaceholder: { zh: '给您的 Agent 起个吸引人的名字', en: 'Give your agent an attractive name' },
  shortDescription: { zh: '简短描述', en: 'Short Description' },
  shortDescriptionPlaceholder: { zh: '一句话描述 Agent 的核心功能（显示在卡片上）', en: 'One sentence describing core functionality (shown on card)' },
  fullDescription: { zh: '详细描述', en: 'Full Description' },
  fullDescriptionPlaceholder: { zh: '详细介绍 Agent 的功能、适用场景、使用方法等', en: 'Detailed description of features, use cases, and how to use' },
  category: { zh: '分类', en: 'Category' },
  tags: { zh: '标签', en: 'Tags' },
  tagsPlaceholder: { zh: '输入标签按回车添加', en: 'Type tag and press Enter' },
  coverImage: { zh: '封面图片', en: 'Cover Image' },
  uploadCover: { zh: '上传封面', en: 'Upload Cover' },
  workbench: { zh: '所属工作台', en: 'Workbench' },

  // 组件配置
  componentsTitle: { zh: '组件组合', en: 'Component Composition' },
  componentsDesc: { zh: '配置您的 Agent 使用的 Tools、MCPs、Skills 和 Agents', en: 'Configure the Tools, MCPs, Skills and Agents used by your Agent' },
  addComponent: { zh: '添加组件', en: 'Add Component' },
  componentType: { zh: '组件类型', en: 'Component Type' },
  componentName: { zh: '组件名称', en: 'Component Name' },
  componentDesc: { zh: '组件描述', en: 'Component Description' },
  componentVersion: { zh: '版本', en: 'Version' },
  noComponents: { zh: '暂无组件，请添加', en: 'No components, please add' },

  // 演示设置
  demoTitle: { zh: '演示功能', en: 'Demo Feature' },
  demoDesc: { zh: '配置演示功能，让用户在购买前体验 Agent 的能力', en: 'Configure demo to let users experience before purchase' },
  enableDemo: { zh: '启用演示', en: 'Enable Demo' },
  demoInputs: { zh: '演示输入', en: 'Demo Inputs' },
  addInput: { zh: '添加输入', en: 'Add Input' },
  inputLabel: { zh: '标签', en: 'Label' },
  inputPlaceholder: { zh: '占位符', en: 'Placeholder' },
  inputType: { zh: '类型', en: 'Type' },
  inputValue: { zh: '默认值', en: 'Default Value' },
  demoDescription: { zh: '演示说明', en: 'Demo Description' },
  demoDescriptionPlaceholder: { zh: '描述这个演示展示的功能', en: 'Describe what this demo showcases' },
  demoVideo: { zh: '演示视频', en: 'Demo Video' },
  uploadVideo: { zh: '上传视频', en: 'Upload Video' },
  demoScreenshots: { zh: '演示截图', en: 'Demo Screenshots' },
  addScreenshot: { zh: '添加截图', en: 'Add Screenshot' },

  // 定价设置
  pricingTitle: { zh: '定价模式', en: 'Pricing Model' },
  pricingDesc: { zh: '选择适合您的定价策略', en: 'Choose a pricing strategy that suits you' },
  price: { zh: '价格', en: 'Price' },
  pricePlaceholder: { zh: '输入 AIZC 价格', en: 'Enter price in AIZC' },
  subscriptionPeriod: { zh: '订阅周期', en: 'Subscription Period' },
  monthly: { zh: '月付', en: 'Monthly' },
  yearly: { zh: '年付', en: 'Yearly' },
  trialDays: { zh: '试用天数', en: 'Trial Days' },
  usageLimit: { zh: '使用次数限制', en: 'Usage Limit' },
  usageLimitDesc: { zh: '购买后包含的使用次数', en: 'Number of uses included with purchase' },

  // 预览
  reviewTitle: { zh: '发布预览', en: 'Publish Preview' },
  reviewDesc: { zh: '确认信息无误后发布到市场', en: 'Confirm and publish to market' },
  k8sNotice: { zh: '发布后系统将自动创建 K8S 服务', en: 'K8S service will be created automatically after publishing' },
  k8sResources: { zh: '资源配置', en: 'Resource Configuration' },
  cpu: { zh: 'CPU', en: 'CPU' },
  memory: { zh: '内存', en: 'Memory' },
  replicas: { zh: '副本数', en: 'Replicas' },
};

export function PublishAgentDialog({
  isOpen,
  onClose,
  workbenchType,
  sourceAgentId,
  sourceAgentName,
  initialComponents = [],
}: PublishAgentDialogProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [currentStep, setCurrentStep] = useState(0);
  const [isPublishing, setIsPublishing] = useState(false);

  // 基本信息
  const [name, setName] = useState(sourceAgentName);
  const [shortDesc, setShortDesc] = useState('');
  const [fullDesc, setFullDesc] = useState('');
  const [category, setCategory] = useState('');
  const [tags, setTags] = useState<string[]>([]);
  const [tagInput, setTagInput] = useState('');
  const [coverImage, setCoverImage] = useState<string>('');

  // 组件配置
  const [components, setComponents] = useState<AgentComponent[]>(initialComponents);

  // 演示设置
  const [demoEnabled, setDemoEnabled] = useState(true);
  const [demoInputs, setDemoInputs] = useState<AgentDemo['demoInputs']>([
    { id: '1', label: '输入', placeholder: '请输入...', value: '', type: 'text' }
  ]);
  const [demoDescription, setDemoDescription] = useState('');
  const [demoVideoUrl, setDemoVideoUrl] = useState('');
  const [demoScreenshots, setDemoScreenshots] = useState<string[]>([]);

  // 定价设置
  const [pricingType, setPricingType] = useState<PricingType>('one_time');
  const [price, setPrice] = useState('');
  const [subscriptionPeriod, setSubscriptionPeriod] = useState<'monthly' | 'yearly'>('monthly');
  const [trialDays, setTrialDays] = useState('7');
  const [usageLimit, setUsageLimit] = useState('');

  // K8S配置
  const [cpu, setCpu] = useState('500m');
  const [memory, setMemory] = useState('1Gi');
  const [replicas, setReplicas] = useState('1');

  const workbenchConfig = WORKBENCH_CONFIG[workbenchType];

  const steps = Object.values(STEPS);

  const handleAddTag = () => {
    if (tagInput.trim() && !tags.includes(tagInput.trim())) {
      setTags([...tags, tagInput.trim()]);
      setTagInput('');
    }
  };

  const handleRemoveTag = (tagToRemove: string) => {
    setTags(tags.filter(tag => tag !== tagToRemove));
  };

  const handleAddComponent = () => {
    const newComponent: AgentComponent = {
      id: `comp-${Date.now()}`,
      type: 'tool',
      name: '',
      description: '',
      version: '1.0.0',
    };
    setComponents([...components, newComponent]);
  };

  const handleUpdateComponent = (id: string, updates: Partial<AgentComponent>) => {
    setComponents(components.map(c => c.id === id ? { ...c, ...updates } : c));
  };

  const handleRemoveComponent = (id: string) => {
    setComponents(components.filter(c => c.id !== id));
  };

  const handleAddDemoInput = () => {
    const newInput = {
      id: `input-${Date.now()}`,
      label: '',
      placeholder: '',
      value: '',
      type: 'text' as const,
    };
    setDemoInputs([...demoInputs, newInput]);
  };

  const handleUpdateDemoInput = (id: string, updates: Partial<AgentDemo['demoInputs'][0]>) => {
    setDemoInputs(demoInputs.map(i => i.id === id ? { ...i, ...updates } : i));
  };

  const handleRemoveDemoInput = (id: string) => {
    setDemoInputs(demoInputs.filter(i => i.id !== id));
  };

  const handlePublish = async () => {
    setIsPublishing(true);

    // 模拟发布过程
    await new Promise(resolve => setTimeout(resolve, 2000));

    toast({
      title: isZh ? '发布成功' : 'Published Successfully',
      description: isZh ? '您的 Agent 已成功发布到市场' : 'Your agent has been published to the market',
    });

    setIsPublishing(false);
    onClose();
  };

  const canProceed = () => {
    switch (currentStep) {
      case 0:
        return name.trim() && shortDesc.trim() && fullDesc.trim() && category;
      case 1:
        return components.length > 0 && components.every(c => c.name.trim());
      case 2:
        return !demoEnabled || (demoDescription.trim() && demoInputs.every(i => i.label.trim()));
      case 3:
        return pricingType === 'free' || (price && !isNaN(Number(price)));
      default:
        return true;
    }
  };

  const renderStepIndicator = () => (
    <div className="flex items-center justify-center gap-2 mb-6">
      {steps.map((step, index) => (
        <div key={step.key} className="flex items-center">
          <div
            className={`w-8 h-8 rounded-full flex items-center justify-center text-sm font-medium transition-colors ${
              index < currentStep
                ? 'bg-green-500 text-white'
                : index === currentStep
                ? `bg-gradient-to-r ${workbenchConfig.gradient} text-white`
                : 'bg-slate-700 text-slate-400'
            }`}
          >
            {index < currentStep ? <Check className="w-4 h-4" /> : index + 1}
          </div>
          {index < steps.length - 1 && (
            <div
              className={`w-12 h-0.5 mx-2 ${
                index < currentStep ? 'bg-green-500' : 'bg-slate-700'
              }`}
            />
          )}
        </div>
      ))}
    </div>
  );

  const renderBasicInfo = () => (
    <div className="space-y-6">
      {/* Agent名称 */}
      <div className="space-y-2">
        <label className="text-sm font-medium text-white">{TEXT.agentName[isZh ? 'zh' : 'en']}</label>
        <Input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={TEXT.agentNamePlaceholder[isZh ? 'zh' : 'en']}
          className="bg-slate-800/50 border-white/10 text-white"
        />
      </div>

      {/* 简短描述 */}
      <div className="space-y-2">
        <label className="text-sm font-medium text-white">{TEXT.shortDescription[isZh ? 'zh' : 'en']}</label>
        <Input
          value={shortDesc}
          onChange={(e) => setShortDesc(e.target.value)}
          placeholder={TEXT.shortDescriptionPlaceholder[isZh ? 'zh' : 'en']}
          className="bg-slate-800/50 border-white/10 text-white"
          maxLength={100}
        />
        <p className="text-xs text-slate-500 text-right">{shortDesc.length}/100</p>
      </div>

      {/* 详细描述 */}
      <div className="space-y-2">
        <label className="text-sm font-medium text-white">{TEXT.fullDescription[isZh ? 'zh' : 'en']}</label>
        <Textarea
          value={fullDesc}
          onChange={(e) => setFullDesc(e.target.value)}
          placeholder={TEXT.fullDescriptionPlaceholder[isZh ? 'zh' : 'en']}
          className="bg-slate-800/50 border-white/10 text-white min-h-[120px]"
        />
      </div>

      {/* 分类和工作台 */}
      <div className="grid grid-cols-2 gap-4">
        <div className="space-y-2">
          <label className="text-sm font-medium text-white">{TEXT.category[isZh ? 'zh' : 'en']}</label>
          <Select value={category} onValueChange={setCategory}>
            <SelectTrigger className="bg-slate-800/50 border-white/10 text-white">
              <SelectValue placeholder={isZh ? '选择分类' : 'Select category'} />
            </SelectTrigger>
            <SelectContent className="bg-slate-800 border-white/10">
              {AGENT_CATEGORIES.map(cat => (
                <SelectItem key={cat.id} value={cat.id} className="text-white">
                  {cat.name[isZh ? 'zh' : 'en']}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <div className="space-y-2">
          <label className="text-sm font-medium text-white">{TEXT.workbench[isZh ? 'zh' : 'en']}</label>
          <div className="flex items-center gap-2 px-3 py-2 bg-slate-800/50 border border-white/10 rounded-md">
            <div className={`w-5 h-5 rounded bg-gradient-to-r ${workbenchConfig.gradient} flex items-center justify-center`}>
              <span className="text-white text-xs">{workbenchConfig.name.zh[0]}</span>
            </div>
            <span className="text-white text-sm">{workbenchConfig.name[isZh ? 'zh' : 'en']}</span>
          </div>
        </div>
      </div>

      {/* 标签 */}
      <div className="space-y-2">
        <label className="text-sm font-medium text-white">{TEXT.tags[isZh ? 'zh' : 'en']}</label>
        <div className="flex flex-wrap gap-2 mb-2">
          {tags.map(tag => (
            <Badge key={tag} variant="secondary" className="bg-slate-700 text-white">
              {tag}
              <button
                onClick={() => handleRemoveTag(tag)}
                className="ml-1 hover:text-red-400"
              >
                <X className="w-3 h-3" />
              </button>
            </Badge>
          ))}
        </div>
        <Input
          value={tagInput}
          onChange={(e) => setTagInput(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && (e.preventDefault(), handleAddTag())}
          placeholder={TEXT.tagsPlaceholder[isZh ? 'zh' : 'en']}
          className="bg-slate-800/50 border-white/10 text-white"
        />
      </div>

      {/* 封面图片 */}
      <div className="space-y-2">
        <label className="text-sm font-medium text-white">{TEXT.coverImage[isZh ? 'zh' : 'en']}</label>
        <div className="flex items-center gap-4">
          {coverImage ? (
            <div className="relative w-32 h-24 rounded-lg overflow-hidden">
              <img src={coverImage} alt="Cover" className="w-full h-full object-cover" />
              <button
                onClick={() => setCoverImage('')}
                className="absolute top-1 right-1 p-1 bg-black/50 rounded-full hover:bg-black/70"
              >
                <X className="w-3 h-3 text-white" />
              </button>
            </div>
          ) : (
            <div className="w-32 h-24 rounded-lg bg-slate-800/50 border border-white/10 border-dashed flex flex-col items-center justify-center gap-2">
              <ImageIcon className="w-6 h-6 text-slate-500" />
              <span className="text-xs text-slate-500">{TEXT.uploadCover[isZh ? 'zh' : 'en']}</span>
            </div>
          )}
        </div>
      </div>
    </div>
  );

  const renderComponents = () => (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-medium text-white">{TEXT.componentsTitle[isZh ? 'zh' : 'en']}</h3>
          <p className="text-sm text-slate-400">{TEXT.componentsDesc[isZh ? 'zh' : 'en']}</p>
        </div>
        <Button
          onClick={handleAddComponent}
          variant="outline"
          className="border-white/10 text-white hover:bg-white/5"
        >
          <Plus className="w-4 h-4 mr-2" />
          {TEXT.addComponent[isZh ? 'zh' : 'en']}
        </Button>
      </div>

      {components.length === 0 ? (
        <div className="text-center py-12 bg-slate-800/30 rounded-lg border border-white/5">
          <p className="text-slate-500">{TEXT.noComponents[isZh ? 'zh' : 'en']}</p>
        </div>
      ) : (
        <div className="space-y-3 max-h-[400px] overflow-y-auto">
          {components.map((comp, index) => (
            <Card key={comp.id} className="bg-slate-800/50 border-white/10">
              <CardContent className="p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <Badge className={`${
                    comp.type === 'tool' ? 'bg-amber-500/20 text-amber-400' :
                    comp.type === 'mcp' ? 'bg-purple-500/20 text-purple-400' :
                    comp.type === 'skill' ? 'bg-green-500/20 text-green-400' :
                    'bg-blue-500/20 text-blue-400'
                  }`}>
                    {comp.type.toUpperCase()}
                  </Badge>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => handleRemoveComponent(comp.id)}
                    className="text-red-400 hover:text-red-300 hover:bg-red-500/10"
                  >
                    <Trash2 className="w-4 h-4" />
                  </Button>
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <Select
                    value={comp.type}
                    onValueChange={(v) => handleUpdateComponent(comp.id, { type: v as AgentComponent['type'] })}
                  >
                    <SelectTrigger className="bg-slate-700/50 border-white/10 text-white text-sm">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent className="bg-slate-700 border-white/10">
                      <SelectItem value="tool" className="text-white">Tool</SelectItem>
                      <SelectItem value="mcp" className="text-white">MCP</SelectItem>
                      <SelectItem value="skill" className="text-white">Skill</SelectItem>
                      <SelectItem value="agent" className="text-white">Agent</SelectItem>
                    </SelectContent>
                  </Select>

                  <Input
                    value={comp.version}
                    onChange={(e) => handleUpdateComponent(comp.id, { version: e.target.value })}
                    placeholder={TEXT.componentVersion[isZh ? 'zh' : 'en']}
                    className="bg-slate-700/50 border-white/10 text-white text-sm"
                  />
                </div>

                <Input
                  value={comp.name}
                  onChange={(e) => handleUpdateComponent(comp.id, { name: e.target.value })}
                  placeholder={TEXT.componentName[isZh ? 'zh' : 'en']}
                  className="bg-slate-700/50 border-white/10 text-white"
                />

                <Input
                  value={comp.description}
                  onChange={(e) => handleUpdateComponent(comp.id, { description: e.target.value })}
                  placeholder={TEXT.componentDesc[isZh ? 'zh' : 'en']}
                  className="bg-slate-700/50 border-white/10 text-white text-sm"
                />
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );

  const renderDemo = () => (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-medium text-white">{TEXT.demoTitle[isZh ? 'zh' : 'en']}</h3>
          <p className="text-sm text-slate-400">{TEXT.demoDesc[isZh ? 'zh' : 'en']}</p>
        </div>
        <div className="flex items-center gap-2">
          <span className="text-sm text-slate-400">{TEXT.enableDemo[isZh ? 'zh' : 'en']}</span>
          <Switch
            checked={demoEnabled}
            onCheckedChange={setDemoEnabled}
          />
        </div>
      </div>

      {demoEnabled && (
        <>
          {/* 演示说明 */}
          <div className="space-y-2">
            <label className="text-sm font-medium text-white">{TEXT.demoDescription[isZh ? 'zh' : 'en']}</label>
            <Textarea
              value={demoDescription}
              onChange={(e) => setDemoDescription(e.target.value)}
              placeholder={TEXT.demoDescriptionPlaceholder[isZh ? 'zh' : 'en']}
              className="bg-slate-800/50 border-white/10 text-white"
            />
          </div>

          {/* 演示输入 */}
          <div className="space-y-3">
            <div className="flex items-center justify-between">
              <label className="text-sm font-medium text-white">{TEXT.demoInputs[isZh ? 'zh' : 'en']}</label>
              <Button
                onClick={handleAddDemoInput}
                variant="outline"
                size="sm"
                className="border-white/10 text-white hover:bg-white/5"
              >
                <Plus className="w-3 h-3 mr-1" />
                {TEXT.addInput[isZh ? 'zh' : 'en']}
              </Button>
            </div>

            <div className="space-y-3">
              {demoInputs.map((input) => (
                <Card key={input.id} className="bg-slate-800/50 border-white/10">
                  <CardContent className="p-3 space-y-2">
                    <div className="flex items-center justify-between">
                      <span className="text-xs text-slate-500">Input</span>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => handleRemoveDemoInput(input.id)}
                        className="text-red-400 hover:text-red-300 h-6 w-6 p-0"
                      >
                        <Trash2 className="w-3 h-3" />
                      </Button>
                    </div>
                    <div className="grid grid-cols-2 gap-2">
                      <Input
                        value={input.label}
                        onChange={(e) => handleUpdateDemoInput(input.id, { label: e.target.value })}
                        placeholder={TEXT.inputLabel[isZh ? 'zh' : 'en']}
                        className="bg-slate-700/50 border-white/10 text-white text-sm"
                      />
                      <Select
                        value={input.type}
                        onValueChange={(v) => handleUpdateDemoInput(input.id, { type: v as any })}
                      >
                        <SelectTrigger className="bg-slate-700/50 border-white/10 text-white text-sm">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent className="bg-slate-700 border-white/10">
                          <SelectItem value="text" className="text-white">Text</SelectItem>
                          <SelectItem value="textarea" className="text-white">Textarea</SelectItem>
                          <SelectItem value="select" className="text-white">Select</SelectItem>
                          <SelectItem value="file" className="text-white">File</SelectItem>
                        </SelectContent>
                      </Select>
                    </div>
                    <Input
                      value={input.placeholder}
                      onChange={(e) => handleUpdateDemoInput(input.id, { placeholder: e.target.value })}
                      placeholder={TEXT.inputPlaceholder[isZh ? 'zh' : 'en']}
                      className="bg-slate-700/50 border-white/10 text-white text-sm"
                    />
                  </CardContent>
                </Card>
              ))}
            </div>
          </div>

          {/* 演示视频 */}
          <div className="space-y-2">
            <label className="text-sm font-medium text-white">{TEXT.demoVideo[isZh ? 'zh' : 'en']}</label>
            <div className="flex items-center gap-4">
              {demoVideoUrl ? (
                <div className="relative w-40 h-24 rounded-lg overflow-hidden bg-slate-800">
                  <video src={demoVideoUrl} className="w-full h-full object-cover" />
                  <button
                    onClick={() => setDemoVideoUrl('')}
                    className="absolute top-1 right-1 p-1 bg-black/50 rounded-full"
                  >
                    <X className="w-3 h-3 text-white" />
                  </button>
                </div>
              ) : (
                <div className="w-40 h-24 rounded-lg bg-slate-800/50 border border-white/10 border-dashed flex flex-col items-center justify-center gap-2">
                  <Video className="w-6 h-6 text-slate-500" />
                  <span className="text-xs text-slate-500">{TEXT.uploadVideo[isZh ? 'zh' : 'en']}</span>
                </div>
              )}
            </div>
          </div>
        </>
      )}
    </div>
  );

  const renderPricing = () => (
    <div className="space-y-6">
      <div>
        <h3 className="text-lg font-medium text-white">{TEXT.pricingTitle[isZh ? 'zh' : 'en']}</h3>
        <p className="text-sm text-slate-400">{TEXT.pricingDesc[isZh ? 'zh' : 'en']}</p>
      </div>

      {/* 定价类型选择 */}
      <div className="grid grid-cols-2 gap-3">
        {(Object.keys(PRICING_TYPE_CONFIG) as PricingType[]).map((type) => {
          const config = PRICING_TYPE_CONFIG[type];
          return (
            <button
              key={type}
              onClick={() => setPricingType(type)}
              className={`p-4 rounded-lg border text-left transition-all ${
                pricingType === type
                  ? `border-${workbenchConfig.color}-500 bg-${workbenchConfig.color}-500/10`
                  : 'border-white/10 bg-slate-800/30 hover:border-white/20'
              }`}
            >
              <div className="flex items-center gap-2 mb-1">
                <span className="text-white font-medium">{config.name[isZh ? 'zh' : 'en']}</span>
                {pricingType === type && <Check className={`w-4 h-4 text-${workbenchConfig.color}-400`} />}
              </div>
              <p className="text-xs text-slate-400">{config.description[isZh ? 'zh' : 'en']}</p>
            </button>
          );
        })}
      </div>

      {/* 价格设置 */}
      {pricingType !== 'free' && (
        <div className="space-y-4">
          <div className="space-y-2">
            <label className="text-sm font-medium text-white">{TEXT.price[isZh ? 'zh' : 'en']} (AIZC)</label>
            <div className="flex items-center gap-2">
              <Input
                type="number"
                value={price}
                onChange={(e) => setPrice(e.target.value)}
                placeholder={TEXT.pricePlaceholder[isZh ? 'zh' : 'en']}
                className="bg-slate-800/50 border-white/10 text-white"
              />
              <Badge variant="secondary" className="bg-amber-500/20 text-amber-400">AIZC</Badge>
            </div>
          </div>

          {pricingType === 'subscription' && (
            <>
              <div className="space-y-2">
                <label className="text-sm font-medium text-white">{TEXT.subscriptionPeriod[isZh ? 'zh' : 'en']}</label>
                <Select value={subscriptionPeriod} onValueChange={(v) => setSubscriptionPeriod(v as any)}>
                  <SelectTrigger className="bg-slate-800/50 border-white/10 text-white">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-800 border-white/10">
                    <SelectItem value="monthly" className="text-white">{TEXT.monthly[isZh ? 'zh' : 'en']}</SelectItem>
                    <SelectItem value="yearly" className="text-white">{TEXT.yearly[isZh ? 'zh' : 'en']}</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <label className="text-sm font-medium text-white">{TEXT.trialDays[isZh ? 'zh' : 'en']}</label>
                <Input
                  type="number"
                  value={trialDays}
                  onChange={(e) => setTrialDays(e.target.value)}
                  className="bg-slate-800/50 border-white/10 text-white"
                />
              </div>
            </>
          )}

          {pricingType === 'pay_per_use' && (
            <div className="space-y-2">
              <label className="text-sm font-medium text-white">{TEXT.usageLimit[isZh ? 'zh' : 'en']}</label>
              <Input
                type="number"
                value={usageLimit}
                onChange={(e) => setUsageLimit(e.target.value)}
                placeholder={TEXT.usageLimitDesc[isZh ? 'zh' : 'en']}
                className="bg-slate-800/50 border-white/10 text-white"
              />
            </div>
          )}
        </div>
      )}

      {/* K8S资源配置 */}
      <div className="space-y-4 pt-4 border-t border-white/10">
        <div className="flex items-center gap-2">
          <Cpu className="w-4 h-4 text-slate-400" />
          <span className="text-sm font-medium text-white">{TEXT.k8sResources[isZh ? 'zh' : 'en']}</span>
          <TooltipProvider>
            <Tooltip>
              <TooltipTrigger>
                <AlertCircle className="w-4 h-4 text-slate-500" />
              </TooltipTrigger>
              <TooltipContent>
                <p className="text-xs">{TEXT.k8sNotice[isZh ? 'zh' : 'en']}</p>
              </TooltipContent>
            </Tooltip>
          </TooltipProvider>
        </div>

        <div className="grid grid-cols-3 gap-3">
          <div className="space-y-1">
            <label className="text-xs text-slate-400">{TEXT.cpu[isZh ? 'zh' : 'en']}</label>
            <Select value={cpu} onValueChange={setCpu}>
              <SelectTrigger className="bg-slate-800/50 border-white/10 text-white text-sm">
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="bg-slate-800 border-white/10">
                <SelectItem value="250m" className="text-white">250m</SelectItem>
                <SelectItem value="500m" className="text-white">500m</SelectItem>
                <SelectItem value="1000m" className="text-white">1 Core</SelectItem>
                <SelectItem value="2000m" className="text-white">2 Cores</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-1">
            <label className="text-xs text-slate-400">{TEXT.memory[isZh ? 'zh' : 'en']}</label>
            <Select value={memory} onValueChange={setMemory}>
              <SelectTrigger className="bg-slate-800/50 border-white/10 text-white text-sm">
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="bg-slate-800 border-white/10">
                <SelectItem value="512Mi" className="text-white">512Mi</SelectItem>
                <SelectItem value="1Gi" className="text-white">1Gi</SelectItem>
                <SelectItem value="2Gi" className="text-white">2Gi</SelectItem>
                <SelectItem value="4Gi" className="text-white">4Gi</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-1">
            <label className="text-xs text-slate-400">{TEXT.replicas[isZh ? 'zh' : 'en']}</label>
            <Select value={replicas} onValueChange={setReplicas}>
              <SelectTrigger className="bg-slate-800/50 border-white/10 text-white text-sm">
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="bg-slate-800 border-white/10">
                <SelectItem value="1" className="text-white">1</SelectItem>
                <SelectItem value="2" className="text-white">2</SelectItem>
                <SelectItem value="3" className="text-white">3</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>
      </div>
    </div>
  );

  const renderReview = () => (
    <div className="space-y-6">
      <div>
        <h3 className="text-lg font-medium text-white">{TEXT.reviewTitle[isZh ? 'zh' : 'en']}</h3>
        <p className="text-sm text-slate-400">{TEXT.reviewDesc[isZh ? 'zh' : 'en']}</p>
      </div>

      {/* 预览卡片 */}
      <Card className="bg-slate-800/50 border-white/10 overflow-hidden">
        <div className={`h-24 bg-gradient-to-r ${workbenchConfig.gradient}`} />
        <CardContent className="p-4 -mt-8">
          <div className="flex items-start gap-4">
            <div className="w-16 h-16 rounded-xl bg-slate-700 border-4 border-slate-800 flex items-center justify-center">
              <Bot className="w-8 h-8 text-white" />
            </div>
            <div className="flex-1 pt-8">
              <h4 className="text-lg font-bold text-white">{name}</h4>
              <p className="text-sm text-slate-400">{shortDesc}</p>
            </div>
            <Badge className={`bg-${workbenchConfig.color}-500/20 text-${workbenchConfig.color}-400`}>
              {pricingType === 'free' ? 'Free' : `${price} AIZC`}
            </Badge>
          </div>

          <div className="mt-4 space-y-2">
            <div className="flex items-center gap-2 text-sm">
              <span className="text-slate-500">{TEXT.workbench[isZh ? 'zh' : 'en']}:</span>
              <span className="text-white">{workbenchConfig.name[isZh ? 'zh' : 'en']}</span>
            </div>
            <div className="flex items-center gap-2 text-sm">
              <span className="text-slate-500">{TEXT.category[isZh ? 'zh' : 'en']}:</span>
              <span className="text-white">
                {AGENT_CATEGORIES.find(c => c.id === category)?.name[isZh ? 'zh' : 'en']}
              </span>
            </div>
            <div className="flex items-center gap-2 text-sm">
              <span className="text-slate-500">{TEXT.tags[isZh ? 'zh' : 'en']}:</span>
              <div className="flex gap-1">
                {tags.map(tag => (
                  <Badge key={tag} variant="secondary" className="bg-slate-700 text-xs">{tag}</Badge>
                ))}
              </div>
            </div>
          </div>

          <div className="mt-4 pt-4 border-t border-white/10">
            <p className="text-sm text-slate-400">{fullDesc}</p>
          </div>

          <div className="mt-4 pt-4 border-t border-white/10">
            <div className="flex items-center justify-between text-sm">
              <span className="text-slate-500">{TEXT.componentsTitle[isZh ? 'zh' : 'en']}</span>
              <span className="text-white">{components.length} 个组件</span>
            </div>
            <div className="flex items-center justify-between text-sm mt-2">
              <span className="text-slate-500">{TEXT.demoTitle[isZh ? 'zh' : 'en']}</span>
              <span className="text-white">{demoEnabled ? '已启用' : '未启用'}</span>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* K8S提示 */}
      <div className="p-4 rounded-lg bg-blue-500/10 border border-blue-500/20">
        <div className="flex items-start gap-3">
          <Sparkles className="w-5 h-5 text-blue-400 mt-0.5" />
          <div>
            <p className="text-sm text-blue-400 font-medium">
              {isZh ? 'K8S 服务自动创建' : 'K8S Service Auto-Creation'}
            </p>
            <p className="text-xs text-slate-400 mt-1">
              {TEXT.k8sNotice[isZh ? 'zh' : 'en']}
            </p>
            <div className="mt-2 flex gap-4 text-xs text-slate-500">
              <span>CPU: {cpu}</span>
              <span>Memory: {memory}</span>
              <span>Replicas: {replicas}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );

  const renderStepContent = () => {
    switch (currentStep) {
      case 0: return renderBasicInfo();
      case 1: return renderComponents();
      case 2: return renderDemo();
      case 3: return renderPricing();
      case 4: return renderReview();
      default: return null;
    }
  };

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-2xl max-h-[90vh] overflow-hidden bg-slate-900 border-white/10 p-0">
        <DialogHeader className="p-6 pb-0">
          <DialogTitle className="text-xl font-bold text-white flex items-center gap-2">
            <div className={`w-8 h-8 rounded-lg bg-gradient-to-r ${workbenchConfig.gradient} flex items-center justify-center`}>
              <Upload className="w-4 h-4 text-white" />
            </div>
            {TEXT.title[isZh ? 'zh' : 'en']}
          </DialogTitle>
          <DialogDescription className="text-slate-400">
            {TEXT.subtitle[isZh ? 'zh' : 'en']}
          </DialogDescription>
        </DialogHeader>

        {renderStepIndicator()}

        <div className="px-6 py-2 overflow-y-auto max-h-[50vh]">
          {renderStepContent()}
        </div>

        <div className="p-6 pt-4 border-t border-white/10 flex justify-between">
          <Button
            variant="outline"
            onClick={currentStep === 0 ? onClose : () => setCurrentStep(currentStep - 1)}
            className="border-white/10 text-white hover:bg-white/5"
          >
            {currentStep === 0 ? TEXT.cancel[isZh ? 'zh' : 'en'] : (
              <>
                <ChevronLeft className="w-4 h-4 mr-1" />
                {TEXT.back[isZh ? 'zh' : 'en']}
              </>
            )}
          </Button>

          <Button
            onClick={() => {
              if (currentStep === steps.length - 1) {
                handlePublish();
              } else {
                setCurrentStep(currentStep + 1);
              }
            }}
            disabled={!canProceed() || isPublishing}
            className={`bg-gradient-to-r ${workbenchConfig.gradient} text-white`}
          >
            {isPublishing ? (
              <>
                <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                {TEXT.publishing[isZh ? 'zh' : 'en']}
              </>
            ) : currentStep === steps.length - 1 ? (
              <>
                <Upload className="w-4 h-4 mr-2" />
                {TEXT.publish[isZh ? 'zh' : 'en']}
              </>
            ) : (
              <>
                {TEXT.next[isZh ? 'zh' : 'en']}
                <ChevronRight className="w-4 h-4 ml-1" />
              </>
            )}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}

export default PublishAgentDialog;

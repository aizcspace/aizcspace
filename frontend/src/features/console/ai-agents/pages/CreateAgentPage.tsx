import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  ArrowLeft,
  Plus,
  X,
  Check,
  Cpu,
  Sparkles,
  FileCode,
  Save,
  Code2,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { useLanguage } from '@/context/LanguageContext';
import type { CreateAgentInput } from '@/features/console/ai-agents/types';
import { AGENT_CAPABILITIES, DEFAULT_AGENT_CODE } from '@/features/console/ai-agents/types';

const TEXT = {
  title: { zh: '创建 AI 代理', en: 'Create AI Agent' },
  subtitle: { zh: '配置您的 AI 代理', en: 'Configure your AI agent' },
  basicInfo: { zh: '基本信息', en: 'Basic Information' },
  name: { zh: '代理名称', en: 'Agent Name' },
  namePlaceholder: { zh: '输入代理名称', en: 'Enter agent name' },
  description: { zh: '代理描述', en: 'Description' },
  descriptionPlaceholder: { zh: '描述您的代理的功能和用途...', en: 'Describe what your agent does...' },
  capabilities: { zh: '代理能力', en: 'Capabilities' },
  capabilitiesHint: { zh: '选择代理具备的能力', en: 'Select capabilities for your agent' },
  code: { zh: '初始代码', en: 'Initial Code' },
  codeHint: { zh: '您可以在创建后编辑代码', en: 'You can edit code after creation' },
  cancel: { zh: '取消', en: 'Cancel' },
  create: { zh: '创建代理', en: 'Create Agent' },
  creating: { zh: '创建中...', en: 'Creating...' },
  required: { zh: '必填', en: 'Required' },
  optional: { zh: '可选', en: 'Optional' },
  validation: {
    nameRequired: { zh: '请输入代理名称', en: 'Agent name is required' },
    descRequired: { zh: '请输入代理描述', en: 'Description is required' },
    minCapabilities: { zh: '请至少选择一项能力', en: 'Select at least one capability' },
  },
};

const TEMPLATES = [
  {
    id: 'blank',
    name: { zh: '空白模板', en: 'Blank Template' },
    description: { zh: '从空白代码开始', en: 'Start from scratch' },
    icon: FileCode,
    code: DEFAULT_AGENT_CODE,
  },
  {
    id: 'chatbot',
    name: { zh: '智能客服', en: 'Chatbot' },
    description: { zh: '支持多轮对话的客服代理', en: 'Multi-turn conversation support' },
    icon: Sparkles,
    capabilities: ['自然语言处理', '智能对话'],
    code: `// 智能客服代理模板
class CustomerServiceAgent {
  constructor() {
    this.name = '智能客服助手';
    this.context = [];
  }

  async process(input) {
    // 保存对话上下文
    this.context.push({ role: 'user', content: input });

    // 分析用户意图
    const intent = await this.analyzeIntent(input);

    // 生成回复
    const response = await this.generateResponse(intent);

    this.context.push({ role: 'assistant', content: response });
    return response;
  }

  async analyzeIntent(input) {
    // 意图分析逻辑
    return 'general_query';
  }

  async generateResponse(intent) {
    // 根据意图生成回复
    return '您好，我是智能客服助手，有什么可以帮助您的吗？';
  }
}`,
  },
  {
    id: 'data_analyst',
    name: { zh: '数据分析', en: 'Data Analyst' },
    description: { zh: '自动化数据分析代理', en: 'Automated data analysis' },
    icon: Cpu,
    capabilities: ['数据分析', '文档处理'],
    code: `// 数据分析代理模板
class DataAnalysisAgent {
  constructor() {
    this.name = '数据分析专家';
    this.dataSources = [];
  }

  async connectDataSource(config) {
    // 连接数据源
    this.dataSources.push(config);
  }

  async analyze(data) {
    // 执行数据分析
    const results = {
      summary: {},
      trends: [],
      anomalies: []
    };

    // 统计分析
    results.summary = this.calculateStatistics(data);

    // 趋势分析
    results.trends = this.detectTrends(data);

    return results;
  }

  calculateStatistics(data) {
    // 统计计算
    return {};
  }

  detectTrends(data) {
    // 趋势检测
    return [];
  }
}`,
  },
  {
    id: 'code_generator',
    name: { zh: '代码生成', en: 'Code Generator' },
    description: { zh: '智能代码生成代理', en: 'Intelligent code generation' },
    icon: Code2,
    capabilities: ['代码生成', '自然语言处理'],
    code: `// 代码生成代理模板
class CodeGeneratorAgent {
  constructor() {
    this.name = '代码生成器';
    this.supportedLanguages = ['javascript', 'python', 'go', 'typescript'];
  }

  async generateCode(description, language = 'typescript') {
    // 解析需求描述
    const requirements = this.parseRequirements(description);

    // 生成代码
    const code = await this.generate(requirements, language);

    // 验证代码
    const validation = await this.validateCode(code, language);

    return {
      code,
      validation,
      explanation: this.generateExplanation(code)
    };
  }

  parseRequirements(description) {
    // 需求解析
    return {};
  }

  async generate(requirements, language) {
    // 代码生成逻辑
    return '';
  }

  async validateCode(code, language) {
    // 代码验证
    return { valid: true, errors: [] };
  }

  generateExplanation(code) {
    // 生成代码解释
    return '';
  }
}`,
  },
];

export default function CreateAgentPage() {
  const navigation = useNavigationAdapter();
  const { isZh } = useLanguage();
  const [isCreating, setIsCreating] = useState(false);
  const [selectedTemplate, setSelectedTemplate] = useState('blank');
  const [formData, setFormData] = useState<CreateAgentInput>({
    name: '',
    description: '',
    capabilities: [],
    code: DEFAULT_AGENT_CODE,
  });
  const [errors, setErrors] = useState<Record<string, string>>({});

  const handleTemplateSelect = (templateId: string) => {
    setSelectedTemplate(templateId);
    const template = TEMPLATES.find((t) => t.id === templateId);
    if (template) {
      setFormData((prev) => ({
        ...prev,
        code: template.code || DEFAULT_AGENT_CODE,
        capabilities: template.capabilities || [],
      }));
    }
  };

  const toggleCapability = (capability: string) => {
    setFormData((prev) => ({
      ...prev,
      capabilities: prev.capabilities.includes(capability)
        ? prev.capabilities.filter((c) => c !== capability)
        : [...prev.capabilities, capability],
    }));
  };

  const validate = (): boolean => {
    const newErrors: Record<string, string> = {};

    if (!formData.name.trim()) {
      newErrors.name = isZh ? TEXT.validation.nameRequired.zh : TEXT.validation.nameRequired.en;
    }

    if (!formData.description.trim()) {
      newErrors.description = isZh ? TEXT.validation.descRequired.zh : TEXT.validation.descRequired.en;
    }

    if (formData.capabilities.length === 0) {
      newErrors.capabilities = isZh ? TEXT.validation.minCapabilities.zh : TEXT.validation.minCapabilities.en;
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async () => {
    if (!validate()) return;

    setIsCreating(true);
    // Simulate API call
    await new Promise((resolve) => setTimeout(resolve, 1500));
    setIsCreating(false);

    // Navigate to the new agent
    navigation.replace('/console/ai-agents');
  };

  return (
    <div className="min-h-screen bg-slate-950 p-6">
      {/* Header */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        className="mb-8"
      >
        <div className="flex items-center gap-4">
          <Button
            variant="ghost"
            size="icon"
            onClick={() => navigation.replace('/console/ai-agents')}
            className="text-gray-400 hover:text-white"
          >
            <ArrowLeft className="w-5 h-5" />
          </Button>
          <div>
            <h1 className="text-3xl font-bold text-white">{isZh ? TEXT.title.zh : TEXT.title.en}</h1>
            <p className="text-gray-400">{isZh ? TEXT.subtitle.zh : TEXT.subtitle.en}</p>
          </div>
        </div>
      </motion.div>

      <div className="max-w-4xl mx-auto space-y-8">
        {/* Template Selection */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.1 }}
        >
          <h2 className="text-lg font-semibold text-white mb-4">{isZh ? '选择模板' : 'Choose Template'}</h2>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            {TEMPLATES.map((template) => {
              const Icon = template.icon;
              const isSelected = selectedTemplate === template.id;
              return (
                <Card
                  key={template.id}
                  className={`cursor-pointer transition-all duration-300 ${
                    isSelected
                      ? 'bg-blue-500/10 border-blue-500/50'
                      : 'bg-slate-900/50 border-white/10 hover:border-white/20'
                  }`}
                  onClick={() => handleTemplateSelect(template.id)}
                >
                  <CardContent className="p-4">
                    <div className="flex items-start justify-between">
                      <div className={`w-10 h-10 rounded-lg flex items-center justify-center ${
                        isSelected ? 'bg-blue-500/20' : 'bg-slate-800'
                      }`}>
                        <Icon className={`w-5 h-5 ${isSelected ? 'text-blue-400' : 'text-gray-400'}`} />
                      </div>
                      {isSelected && <Check className="w-5 h-5 text-blue-400" />}
                    </div>
                    <h3 className={`font-medium mt-3 ${isSelected ? 'text-blue-400' : 'text-white'}`}>
                      {isZh ? template.name.zh : template.name.en}
                    </h3>
                    <p className="text-xs text-gray-500 mt-1">
                      {isZh ? template.description.zh : template.description.en}
                    </p>
                  </CardContent>
                </Card>
              );
            })}
          </div>
        </motion.div>

        {/* Basic Information */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.2 }}
        >
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardContent className="p-6 space-y-6">
              <h2 className="text-lg font-semibold text-white flex items-center gap-2">
                <FileCode className="w-5 h-5 text-blue-400" />
                {isZh ? TEXT.basicInfo.zh : TEXT.basicInfo.en}
              </h2>

              <div className="space-y-4">
                <div>
                  <Label className="text-white">
                    {isZh ? TEXT.name.zh : TEXT.name.en}
                    <span className="text-red-400 ml-1">*</span>
                  </Label>
                  <Input
                    value={formData.name}
                    onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                    placeholder={isZh ? TEXT.namePlaceholder.zh : TEXT.namePlaceholder.en}
                    className={`mt-2 bg-slate-800/50 border-white/10 text-white placeholder:text-gray-500 ${
                      errors.name ? 'border-red-500' : ''
                    }`}
                  />
                  {errors.name && <p className="text-sm text-red-400 mt-1">{errors.name}</p>}
                </div>

                <div>
                  <Label className="text-white">
                    {isZh ? TEXT.description.zh : TEXT.description.en}
                    <span className="text-red-400 ml-1">*</span>
                  </Label>
                  <Textarea
                    value={formData.description}
                    onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                    placeholder={isZh ? TEXT.descriptionPlaceholder.zh : TEXT.descriptionPlaceholder.en}
                    rows={3}
                    className={`mt-2 bg-slate-800/50 border-white/10 text-white placeholder:text-gray-500 ${
                      errors.description ? 'border-red-500' : ''
                    }`}
                  />
                  {errors.description && <p className="text-sm text-red-400 mt-1">{errors.description}</p>}
                </div>
              </div>
            </CardContent>
          </Card>
        </motion.div>

        {/* Capabilities */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.3 }}
        >
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardContent className="p-6 space-y-4">
              <div>
                <h2 className="text-lg font-semibold text-white flex items-center gap-2">
                  <Cpu className="w-5 h-5 text-purple-400" />
                  {isZh ? TEXT.capabilities.zh : TEXT.capabilities.en}
                  <span className="text-red-400">*</span>
                </h2>
                <p className="text-sm text-gray-500 mt-1">{isZh ? TEXT.capabilitiesHint.zh : TEXT.capabilitiesHint.en}</p>
              </div>

              <div className="flex flex-wrap gap-2">
                {AGENT_CAPABILITIES.map((capability) => {
                  const isSelected = formData.capabilities.includes(capability);
                  return (
                    <button
                      key={capability}
                      onClick={() => toggleCapability(capability)}
                      className={`px-4 py-2 rounded-lg border transition-all duration-200 ${
                        isSelected
                          ? 'bg-purple-500/20 border-purple-500/50 text-purple-400'
                          : 'bg-slate-800/50 border-white/10 text-gray-400 hover:border-white/20'
                      }`}
                    >
                      {isSelected && <Check className="w-3 h-3 inline mr-1" />}
                      {capability}
                    </button>
                  );
                })}
              </div>
              {errors.capabilities && <p className="text-sm text-red-400">{errors.capabilities}</p>}
            </CardContent>
          </Card>
        </motion.div>

        {/* Initial Code Preview */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.4 }}
        >
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardContent className="p-6 space-y-4">
              <div>
                <h2 className="text-lg font-semibold text-white flex items-center gap-2">
                  <Code2 className="w-5 h-5 text-emerald-400" />
                  {isZh ? TEXT.code.zh : TEXT.code.en}
                </h2>
                <p className="text-sm text-gray-500 mt-1">{isZh ? TEXT.codeHint.zh : TEXT.codeHint.en}</p>
              </div>

              <div className="rounded-lg border border-white/10 bg-slate-950 p-4">
                <pre className="text-sm font-mono text-gray-400 line-clamp-10">
                  <code>{formData.code}</code>
                </pre>
              </div>
            </CardContent>
          </Card>
        </motion.div>

        {/* Actions */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.5 }}
          className="flex justify-end gap-4 pb-8"
        >
          <Button
            variant="outline"
            onClick={() => navigation.replace('/console/ai-agents')}
            className="bg-slate-800/50 border-white/10 text-gray-300 hover:bg-white/5 hover:text-white px-6"
          >
            {isZh ? TEXT.cancel.zh : TEXT.cancel.en}
          </Button>
          <Button
            onClick={handleSubmit}
            disabled={isCreating}
            className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:opacity-90 text-white px-8"
          >
            {isCreating ? (
              <>
                <motion.div
                  animate={{ rotate: 360 }}
                  transition={{ duration: 1, repeat: Infinity, ease: 'linear' }}
                  className="w-4 h-4 border-2 border-white/20 border-t-white rounded-full mr-2"
                />
                {isZh ? TEXT.creating.zh : TEXT.creating.en}
              </>
            ) : (
              <>
                <Save className="w-4 h-4 mr-2" />
                {isZh ? TEXT.create.zh : TEXT.create.en}
              </>
            )}
          </Button>
        </motion.div>
      </div>
    </div>
  );
}

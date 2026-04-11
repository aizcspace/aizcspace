import { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
  X,
  Globe,
  Server,
  Puzzle,
  Link,
  Check,
  ChevronRight,
  Key,
  Shield,
  Webhook,
  Settings,
  FileJson,
  Terminal,
  Code2,
  Database,
  Cloud,
  Lock,
  Eye,
  EyeOff,
  AlertCircle,
  Sparkles,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';

interface AddIntegrationDialogProps {
  isOpen: boolean;
  onClose: () => void;
}

type IntegrationType = 'api' | 'mcp' | 'skill' | 'external';

interface FormData {
  // Common fields
  name: string;
  description: string;
  // API fields
  endpoint: string;
  authType: string;
  apiKey: string;
  apiSecret: string;
  // MCP fields
  serverUrl: string;
  mcpConfig: string;
  // Skill fields
  skillType: string;
  skillParams: string;
  // External fields
  provider: string;
  externalApiKey: string;
  externalConfig: string;
}

const TEXT = {
  title: {
    zh: '添加集成',
    en: 'Add Integration'
  },
  subtitle: {
    zh: '选择集成类型并配置您的服务',
    en: 'Choose integration type and configure your service'
  },
  tabs: {
    api: { zh: 'API 集成', en: 'API Integration' },
    mcp: { zh: 'MCP 服务', en: 'MCP Server' },
    skill: { zh: 'AI 技能', en: 'AI Skill' },
    external: { zh: '外部集成', en: 'External Integration' }
  },
  common: {
    name: { zh: '名称', en: 'Name' },
    namePlaceholder: { zh: '输入集成名称', en: 'Enter integration name' },
    description: { zh: '描述', en: 'Description' },
    descriptionPlaceholder: { zh: '简要描述此集成的用途...', en: 'Briefly describe the purpose of this integration...' },
    cancel: { zh: '取消', en: 'Cancel' },
    create: { zh: '创建集成', en: 'Create Integration' },
    creating: { zh: '创建中...', en: 'Creating...' },
  },
  api: {
    title: { zh: 'API 集成配置', en: 'API Integration Configuration' },
    endpoint: { zh: 'API 端点', en: 'API Endpoint' },
    endpointPlaceholder: { zh: 'https://api.example.com/v1', en: 'https://api.example.com/v1' },
    authType: { zh: '认证方式', en: 'Authentication Type' },
    apiKey: { zh: 'API Key', en: 'API Key' },
    apiSecret: { zh: 'API Secret', en: 'API Secret' },
    authTypes: {
      none: { zh: '无认证', en: 'None' },
      apikey: { zh: 'API Key', en: 'API Key' },
      bearer: { zh: 'Bearer Token', en: 'Bearer Token' },
      basic: { zh: 'Basic Auth', en: 'Basic Auth' },
      oauth2: { zh: 'OAuth 2.0', en: 'OAuth 2.0' }
    }
  },
  mcp: {
    title: { zh: 'MCP 服务器配置', en: 'MCP Server Configuration' },
    serverUrl: { zh: '服务器地址', en: 'Server URL' },
    serverUrlPlaceholder: { zh: 'http://localhost:3000/sse', en: 'http://localhost:3000/sse' },
    config: { zh: '配置文件 (JSON)', en: 'Configuration (JSON)' },
    configPlaceholder: { zh: '{\n  "transport": "sse",\n  "timeout": 30000\n}', en: '{\n  "transport": "sse",\n  "timeout": 30000\n}' },
    transport: { zh: '传输协议', en: 'Transport' },
    transports: {
      sse: { zh: 'Server-Sent Events', en: 'SSE' },
      stdio: { zh: '标准输入输出', en: 'Stdio' },
      http: { zh: 'HTTP', en: 'HTTP' }
    }
  },
  skill: {
    title: { zh: 'AI 技能配置', en: 'AI Skill Configuration' },
    skillType: { zh: '技能类型', en: 'Skill Type' },
    skillTypes: {
      code: { zh: '代码助手', en: 'Code Assistant' },
      data: { zh: '数据分析', en: 'Data Analysis' },
      chat: { zh: '对话机器人', en: 'Chatbot' },
      agent: { zh: '自主代理', en: 'Autonomous Agent' },
      custom: { zh: '自定义', en: 'Custom' }
    },
    params: { zh: '参数配置 (JSON)', en: 'Parameters (JSON)' },
    paramsPlaceholder: { zh: '{\n  "model": "gpt-4",\n  "temperature": 0.7\n}', en: '{\n  "model": "gpt-4",\n  "temperature": 0.7\n}' }
  },
  external: {
    title: { zh: '外部服务集成', en: 'External Service Integration' },
    provider: { zh: '服务提供商', en: 'Service Provider' },
    providers: {
      openclaw: { zh: 'OpenClaw (边缘计算插件)', en: 'OpenClaw (Edge Plugin)' },
      slack: { zh: 'Slack', en: 'Slack' },
      discord: { zh: 'Discord', en: 'Discord' },
      github: { zh: 'GitHub', en: 'GitHub' },
      notion: { zh: 'Notion', en: 'Notion' },
      figma: { zh: 'Figma', en: 'Figma' },
      custom: { zh: '自定义', en: 'Custom' }
    },
    apiKey: { zh: 'API Key / Token', en: 'API Key / Token' },
    config: { zh: '高级配置', en: 'Advanced Configuration' },
    configPlaceholder: { zh: '额外配置参数...', en: 'Additional configuration parameters...' }
  }
};

const authTypes = ['none', 'apikey', 'bearer', 'basic', 'oauth2'] as const;
const transports = ['sse', 'stdio', 'http'] as const;
const skillTypes = ['code', 'data', 'chat', 'agent', 'custom'] as const;
const providers = ['openclaw', 'slack', 'discord', 'github', 'notion', 'figma', 'custom'] as const;

// 动画组件
const FadeIn = ({ children, delay = 0 }: { children: React.ReactNode; delay?: number }) => (
  <motion.div
    initial={{ opacity: 0, y: 10 }}
    animate={{ opacity: 1, y: 0 }}
    exit={{ opacity: 0, y: -10 }}
    transition={{ duration: 0.3, delay, ease: [0.25, 0.4, 0.25, 1] }}
  >
    {children}
  </motion.div>
);

// 玻璃态卡片
const GlassCard = ({ children, className = '', hover = true }: { children: React.ReactNode; className?: string; hover?: boolean }) => (
  <div className={`relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl ${hover ? 'group hover:border-white/20 transition-all duration-500' : ''} ${className}`}>
    <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5 opacity-0 group-hover:opacity-100 transition-opacity duration-500" />
    <div className="relative z-10">{children}</div>
  </div>
);

// 类型选择卡片
const TypeCard = ({
  type,
  active,
  onClick,
  icon: Icon,
  title,
  description,
  color
}: {
  type: IntegrationType;
  active: boolean;
  onClick: () => void;
  icon: any;
  title: string;
  description: string;
  color: string;
}) => (
  <motion.button
    whileHover={{ scale: 1.02 }}
    whileTap={{ scale: 0.98 }}
    onClick={onClick}
    className={`relative w-full text-left p-5 rounded-2xl border transition-all duration-300 ${
      active
        ? `bg-gradient-to-br ${color} border-transparent shadow-lg shadow-purple-500/25`
        : 'bg-slate-900/50 border-white/10 hover:border-white/20 hover:bg-slate-800/50'
    }`}
  >
    <div className="flex items-start gap-4">
      <div className={`p-3 rounded-xl ${active ? 'bg-white/20' : 'bg-white/5'}`}>
        <Icon className={`w-6 h-6 ${active ? 'text-white' : 'text-gray-400'}`} />
      </div>
      <div className="flex-1">
        <h3 className={`font-semibold ${active ? 'text-white' : 'text-gray-300'}`}>{title}</h3>
        <p className={`text-sm mt-1 ${active ? 'text-white/80' : 'text-gray-500'}`}>{description}</p>
      </div>
      {active && (
        <motion.div
          initial={{ scale: 0 }}
          animate={{ scale: 1 }}
          className="flex items-center justify-center w-6 h-6 rounded-full bg-white/20"
        >
          <Check className="w-4 h-4 text-white" />
        </motion.div>
      )}
    </div>
  </motion.button>
);

// 表单输入组件
const FormField = ({
  label,
  required = false,
  children,
  error
}: {
  label: string;
  required?: boolean;
  children: React.ReactNode;
  error?: string;
}) => (
  <div className="space-y-2">
    <label className="flex items-center gap-1 text-sm font-medium text-gray-300">
      {label}
      {required && <span className="text-red-400">*</span>}
    </label>
    {children}
    {error && (
      <div className="flex items-center gap-1 text-xs text-red-400">
        <AlertCircle className="w-3 h-3" />
        {error}
      </div>
    )}
  </div>
);

export default function AddIntegrationDialog({ isOpen, onClose }: AddIntegrationDialogProps) {
  const { isZh } = useLanguage();
  const [activeType, setActiveType] = useState<IntegrationType>('api');
  const [isLoading, setIsLoading] = useState(false);
  const [showPassword, setShowPassword] = useState<Record<string, boolean>>({});

  const [formData, setFormData] = useState<FormData>({
    name: '',
    description: '',
    endpoint: '',
    authType: 'apikey',
    apiKey: '',
    apiSecret: '',
    serverUrl: '',
    mcpConfig: '',
    skillType: 'code',
    skillParams: '',
    provider: 'slack',
    externalApiKey: '',
    externalConfig: '',
  });

  const handleInputChange = (field: keyof FormData, value: string) => {
    setFormData(prev => ({ ...prev, [field]: value }));
  };

  const togglePasswordVisibility = (field: string) => {
    setShowPassword(prev => ({ ...prev, [field]: !prev[field] }));
  };

  const handleSubmit = async () => {
    setIsLoading(true);
    // Simulate API call
    await new Promise(resolve => setTimeout(resolve, 1500));
    setIsLoading(false);
    onClose();
  };

  const getTypeColor = (type: IntegrationType) => {
    switch (type) {
      case 'api': return 'from-blue-500 to-cyan-500';
      case 'mcp': return 'from-purple-500 to-pink-500';
      case 'skill': return 'from-green-500 to-emerald-500';
      case 'external': return 'from-orange-500 to-red-500';
      default: return 'from-gray-500 to-slate-500';
    }
  };

  const getTypeIcon = (type: IntegrationType) => {
    switch (type) {
      case 'api': return Globe;
      case 'mcp': return Server;
      case 'skill': return Puzzle;
      case 'external': return Link;
      default: return Sparkles;
    }
  };

  if (!isOpen) return null;

  return (
    <AnimatePresence>
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        exit={{ opacity: 0 }}
        className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm"
        onClick={onClose}
      >
        <motion.div
          initial={{ opacity: 0, scale: 0.95, y: 20 }}
          animate={{ opacity: 1, scale: 1, y: 0 }}
          exit={{ opacity: 0, scale: 0.95, y: 20 }}
          transition={{ duration: 0.3, ease: [0.25, 0.4, 0.25, 1] }}
          className="relative w-full max-w-4xl max-h-[90vh] overflow-hidden"
          onClick={e => e.stopPropagation()}
        >
          <GlassCard className="flex flex-col max-h-[90vh]" hover={false}>
            {/* Header */}
            <div className="flex items-center justify-between p-6 border-b border-white/10">
              <div className="flex items-center gap-4">
                <div className={`p-3 rounded-xl bg-gradient-to-br ${getTypeColor(activeType)} shadow-lg`}>
                  {(() => {
                    const Icon = getTypeIcon(activeType);
                    return <Icon className="w-6 h-6 text-white" />;
                  })()}
                </div>
                <div>
                  <h2 className="text-2xl font-bold bg-gradient-to-r from-white to-gray-400 bg-clip-text text-transparent">
                    {TEXT.title[isZh ? 'zh' : 'en']}
                  </h2>
                  <p className="text-sm text-gray-500">{TEXT.subtitle[isZh ? 'zh' : 'en']}</p>
                </div>
              </div>
              <Button
                variant="ghost"
                size="icon"
                onClick={onClose}
                className="rounded-xl hover:bg-white/10 text-gray-400 hover:text-white"
              >
                <X className="w-5 h-5" />
              </Button>
            </div>

            {/* Content */}
            <div className="flex-1 overflow-y-auto p-6">
              <div className="grid grid-cols-1 lg:grid-cols-4 gap-6">
                {/* Left Sidebar - Type Selection */}
                <div className="lg:col-span-1 space-y-3">
                  <p className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
                    {isZh ? '选择类型' : 'Select Type'}
                  </p>
                  {(['api', 'mcp', 'skill', 'external'] as IntegrationType[]).map((type) => (
                    <TypeCard
                      key={type}
                      type={type}
                      active={activeType === type}
                      onClick={() => setActiveType(type)}
                      icon={getTypeIcon(type)}
                      title={TEXT.tabs[type][isZh ? 'zh' : 'en']}
                      description={type === 'api' ? (isZh ? 'REST/GraphQL API' : 'REST/GraphQL API') :
                        type === 'mcp' ? (isZh ? 'Model Context Protocol' : 'Model Context Protocol') :
                        type === 'skill' ? (isZh ? 'AI 能力组件' : 'AI Capability Component') :
                        (isZh ? '第三方服务' : 'Third-party Service')}
                      color={getTypeColor(type)}
                    />
                  ))}
                </div>

                {/* Right Content - Form */}
                <div className="lg:col-span-3">
                  <AnimatePresence mode="wait">
                    <motion.div
                      key={activeType}
                      initial={{ opacity: 0, x: 20 }}
                      animate={{ opacity: 1, x: 0 }}
                      exit={{ opacity: 0, x: -20 }}
                      transition={{ duration: 0.2 }}
                      className="space-y-6"
                    >
                      {/* Common Fields */}
                      <div className="space-y-4">
                        <h3 className="text-lg font-semibold text-white flex items-center gap-2">
                          {TEXT.common.name[isZh ? 'zh' : 'en']}
                          <Badge variant="secondary" className="bg-white/10 text-gray-400 border-0 text-xs">
                            {TEXT.tabs[activeType][isZh ? 'zh' : 'en']}
                          </Badge>
                        </h3>

                        <FormField label={TEXT.common.name[isZh ? 'zh' : 'en']} required>
                          <Input
                            value={formData.name}
                            onChange={(e) => handleInputChange('name', e.target.value)}
                            placeholder={TEXT.common.namePlaceholder[isZh ? 'zh' : 'en']}
                            className="h-12 bg-white/5 border-white/10 text-white placeholder:text-gray-600 focus:border-blue-500/50 focus:ring-blue-500/20"
                          />
                        </FormField>

                        <FormField label={TEXT.common.description[isZh ? 'zh' : 'en']}>
                          <textarea
                            value={formData.description}
                            onChange={(e) => handleInputChange('description', e.target.value)}
                            placeholder={TEXT.common.descriptionPlaceholder[isZh ? 'zh' : 'en']}
                            rows={3}
                            className="w-full px-4 py-3 bg-white/5 border border-white/10 rounded-xl text-white placeholder:text-gray-600 focus:outline-none focus:border-blue-500/50 focus:ring-2 focus:ring-blue-500/20 resize-none"
                          />
                        </FormField>
                      </div>

                      {/* API Configuration */}
                      {activeType === 'api' && (
                        <FadeIn delay={0.1}>
                          <div className="space-y-4 pt-4 border-t border-white/10">
                            <h3 className="text-lg font-semibold text-white flex items-center gap-2">
                              <Globe className="w-5 h-5 text-blue-400" />
                              {TEXT.api.title[isZh ? 'zh' : 'en']}
                            </h3>

                            <FormField label={TEXT.api.endpoint[isZh ? 'zh' : 'en']} required>
                              <div className="relative">
                                <Cloud className="absolute left-4 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-500" />
                                <Input
                                  value={formData.endpoint}
                                  onChange={(e) => handleInputChange('endpoint', e.target.value)}
                                  placeholder={TEXT.api.endpointPlaceholder[isZh ? 'zh' : 'en']}
                                  className="h-12 pl-12 bg-white/5 border-white/10 text-white placeholder:text-gray-600 focus:border-blue-500/50 focus:ring-blue-500/20"
                                />
                              </div>
                            </FormField>

                            <FormField label={TEXT.api.authType[isZh ? 'zh' : 'en']}>
                              <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
                                {authTypes.map((type) => (
                                  <button
                                    key={type}
                                    onClick={() => handleInputChange('authType', type)}
                                    className={`px-4 py-3 rounded-xl text-sm font-medium transition-all duration-200 ${
                                      formData.authType === type
                                        ? 'bg-blue-500/20 text-blue-300 border border-blue-500/50'
                                        : 'bg-white/5 text-gray-400 border border-white/10 hover:border-white/20'
                                    }`}
                                  >
                                    <div className="flex items-center justify-center gap-2">
                                      {type === 'none' && <Shield className="w-4 h-4" />}
                                      {type === 'apikey' && <Key className="w-4 h-4" />}
                                      {type === 'bearer' && <Lock className="w-4 h-4" />}
                                      {type === 'basic' && <Database className="w-4 h-4" />}
                                      {type === 'oauth2' && <Cloud className="w-4 h-4" />}
                                      {TEXT.api.authTypes[type][isZh ? 'zh' : 'en']}
                                    </div>
                                  </button>
                                ))}
                              </div>
                            </FormField>

                            {formData.authType !== 'none' && (
                              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                                <FormField label={TEXT.api.apiKey[isZh ? 'zh' : 'en']}>
                                  <div className="relative">
                                    <Key className="absolute left-4 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-500" />
                                    <Input
                                      type={showPassword.apiKey ? 'text' : 'password'}
                                      value={formData.apiKey}
                                      onChange={(e) => handleInputChange('apiKey', e.target.value)}
                                      placeholder="••••••••••••"
                                      className="h-12 pl-12 pr-12 bg-white/5 border-white/10 text-white placeholder:text-gray-600 focus:border-blue-500/50 focus:ring-blue-500/20"
                                    />
                                    <button
                                      type="button"
                                      onClick={() => togglePasswordVisibility('apiKey')}
                                      className="absolute right-4 top-1/2 transform -translate-y-1/2 text-gray-500 hover:text-gray-300"
                                    >
                                      {showPassword.apiKey ? <EyeOff className="w-5 h-5" /> : <Eye className="w-5 h-5" />}
                                    </button>
                                  </div>
                                </FormField>

                                {formData.authType === 'basic' && (
                                  <FormField label={TEXT.api.apiSecret[isZh ? 'zh' : 'en']}>
                                    <div className="relative">
                                      <Lock className="absolute left-4 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-500" />
                                      <Input
                                        type={showPassword.apiSecret ? 'text' : 'password'}
                                        value={formData.apiSecret}
                                        onChange={(e) => handleInputChange('apiSecret', e.target.value)}
                                        placeholder="••••••••••••"
                                        className="h-12 pl-12 pr-12 bg-white/5 border-white/10 text-white placeholder:text-gray-600 focus:border-blue-500/50 focus:ring-blue-500/20"
                                      />
                                      <button
                                        type="button"
                                        onClick={() => togglePasswordVisibility('apiSecret')}
                                        className="absolute right-4 top-1/2 transform -translate-y-1/2 text-gray-500 hover:text-gray-300"
                                      >
                                        {showPassword.apiSecret ? <EyeOff className="w-5 h-5" /> : <Eye className="w-5 h-5" />}
                                      </button>
                                    </div>
                                  </FormField>
                                )}
                              </div>
                            )}
                          </div>
                        </FadeIn>
                      )}

                      {/* MCP Configuration */}
                      {activeType === 'mcp' && (
                        <FadeIn delay={0.1}>
                          <div className="space-y-4 pt-4 border-t border-white/10">
                            <h3 className="text-lg font-semibold text-white flex items-center gap-2">
                              <Server className="w-5 h-5 text-purple-400" />
                              {TEXT.mcp.title[isZh ? 'zh' : 'en']}
                            </h3>

                            <FormField label={TEXT.mcp.serverUrl[isZh ? 'zh' : 'en']} required>
                              <div className="relative">
                                <Webhook className="absolute left-4 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-500" />
                                <Input
                                  value={formData.serverUrl}
                                  onChange={(e) => handleInputChange('serverUrl', e.target.value)}
                                  placeholder={TEXT.mcp.serverUrlPlaceholder[isZh ? 'zh' : 'en']}
                                  className="h-12 pl-12 bg-white/5 border-white/10 text-white placeholder:text-gray-600 focus:border-purple-500/50 focus:ring-purple-500/20"
                                />
                              </div>
                            </FormField>

                            <FormField label={TEXT.mcp.transport[isZh ? 'zh' : 'en']}>
                              <div className="flex gap-2">
                                {transports.map((transport) => (
                                  <button
                                    key={transport}
                                    onClick={() => handleInputChange('mcpConfig', JSON.stringify({ transport, timeout: 30000 }, null, 2))}
                                    className={`flex-1 px-4 py-3 rounded-xl text-sm font-medium transition-all duration-200 ${
                                      formData.mcpConfig.includes(`"transport": "${transport}"`)
                                        ? 'bg-purple-500/20 text-purple-300 border border-purple-500/50'
                                        : 'bg-white/5 text-gray-400 border border-white/10 hover:border-white/20'
                                    }`}
                                  >
                                    {TEXT.mcp.transports[transport][isZh ? 'zh' : 'en']}
                                  </button>
                                ))}
                              </div>
                            </FormField>

                            <FormField label={TEXT.mcp.config[isZh ? 'zh' : 'en']}>
                              <div className="relative">
                                <FileJson className="absolute left-4 top-4 w-5 h-5 text-gray-500" />
                                <textarea
                                  value={formData.mcpConfig}
                                  onChange={(e) => handleInputChange('mcpConfig', e.target.value)}
                                  placeholder={TEXT.mcp.configPlaceholder[isZh ? 'zh' : 'en']}
                                  rows={6}
                                  className="w-full pl-12 pr-4 py-3 bg-white/5 border border-white/10 rounded-xl text-white placeholder:text-gray-600 focus:outline-none focus:border-purple-500/50 focus:ring-2 focus:ring-purple-500/20 resize-none font-mono text-sm"
                                />
                              </div>
                            </FormField>
                          </div>
                        </FadeIn>
                      )}

                      {/* Skill Configuration */}
                      {activeType === 'skill' && (
                        <FadeIn delay={0.1}>
                          <div className="space-y-4 pt-4 border-t border-white/10">
                            <h3 className="text-lg font-semibold text-white flex items-center gap-2">
                              <Puzzle className="w-5 h-5 text-green-400" />
                              {TEXT.skill.title[isZh ? 'zh' : 'en']}
                            </h3>

                            <FormField label={TEXT.skill.skillType[isZh ? 'zh' : 'en']}>
                              <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
                                {skillTypes.map((type) => (
                                  <button
                                    key={type}
                                    onClick={() => handleInputChange('skillType', type)}
                                    className={`px-4 py-3 rounded-xl text-sm font-medium transition-all duration-200 ${
                                      formData.skillType === type
                                        ? 'bg-green-500/20 text-green-300 border border-green-500/50'
                                        : 'bg-white/5 text-gray-400 border border-white/10 hover:border-white/20'
                                    }`}
                                  >
                                    <div className="flex items-center justify-center gap-2">
                                      {type === 'code' && <Code2 className="w-4 h-4" />}
                                      {type === 'data' && <Database className="w-4 h-4" />}
                                      {type === 'chat' && <Terminal className="w-4 h-4" />}
                                      {type === 'agent' && <Sparkles className="w-4 h-4" />}
                                      {type === 'custom' && <Settings className="w-4 h-4" />}
                                      {TEXT.skill.skillTypes[type][isZh ? 'zh' : 'en']}
                                    </div>
                                  </button>
                                ))}
                              </div>
                            </FormField>

                            <FormField label={TEXT.skill.params[isZh ? 'zh' : 'en']}>
                              <div className="relative">
                                <FileJson className="absolute left-4 top-4 w-5 h-5 text-gray-500" />
                                <textarea
                                  value={formData.skillParams}
                                  onChange={(e) => handleInputChange('skillParams', e.target.value)}
                                  placeholder={TEXT.skill.paramsPlaceholder[isZh ? 'zh' : 'en']}
                                  rows={6}
                                  className="w-full pl-12 pr-4 py-3 bg-white/5 border border-white/10 rounded-xl text-white placeholder:text-gray-600 focus:outline-none focus:border-green-500/50 focus:ring-2 focus:ring-green-500/20 resize-none font-mono text-sm"
                                />
                              </div>
                            </FormField>
                          </div>
                        </FadeIn>
                      )}

                      {/* External Integration Configuration */}
                      {activeType === 'external' && (
                        <FadeIn delay={0.1}>
                          <div className="space-y-4 pt-4 border-t border-white/10">
                            <h3 className="text-lg font-semibold text-white flex items-center gap-2">
                              <Link className="w-5 h-5 text-orange-400" />
                              {TEXT.external.title[isZh ? 'zh' : 'en']}
                            </h3>

                            <FormField label={TEXT.external.provider[isZh ? 'zh' : 'en']} required>
                              <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
                                {providers.map((provider) => (
                                  <button
                                    key={provider}
                                    onClick={() => handleInputChange('provider', provider)}
                                    className={`px-4 py-3 rounded-xl text-sm font-medium transition-all duration-200 capitalize ${
                                      formData.provider === provider
                                        ? 'bg-orange-500/20 text-orange-300 border border-orange-500/50'
                                        : 'bg-white/5 text-gray-400 border border-white/10 hover:border-white/20'
                                    }`}
                                  >
                                    {TEXT.external.providers[provider][isZh ? 'zh' : 'en']}
                                  </button>
                                ))}
                              </div>
                            </FormField>

                            <FormField label={TEXT.external.apiKey[isZh ? 'zh' : 'en']} required>
                              <div className="relative">
                                <Key className="absolute left-4 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-500" />
                                <Input
                                  type={showPassword.externalApiKey ? 'text' : 'password'}
                                  value={formData.externalApiKey}
                                  onChange={(e) => handleInputChange('externalApiKey', e.target.value)}
                                  placeholder="••••••••••••"
                                  className="h-12 pl-12 pr-12 bg-white/5 border-white/10 text-white placeholder:text-gray-600 focus:border-orange-500/50 focus:ring-orange-500/20"
                                />
                                <button
                                  type="button"
                                  onClick={() => togglePasswordVisibility('externalApiKey')}
                                  className="absolute right-4 top-1/2 transform -translate-y-1/2 text-gray-500 hover:text-gray-300"
                                >
                                  {showPassword.externalApiKey ? <EyeOff className="w-5 h-5" /> : <Eye className="w-5 h-5" />}
                                </button>
                              </div>
                            </FormField>

                            <FormField label={TEXT.external.config[isZh ? 'zh' : 'en']}>
                              <textarea
                                value={formData.externalConfig}
                                onChange={(e) => handleInputChange('externalConfig', e.target.value)}
                                placeholder={TEXT.external.configPlaceholder[isZh ? 'zh' : 'en']}
                                rows={4}
                                className="w-full px-4 py-3 bg-white/5 border border-white/10 rounded-xl text-white placeholder:text-gray-600 focus:outline-none focus:border-orange-500/50 focus:ring-2 focus:ring-orange-500/20 resize-none"
                              />
                            </FormField>
                          </div>
                        </FadeIn>
                      )}
                    </motion.div>
                  </AnimatePresence>
                </div>
              </div>
            </div>

            {/* Footer */}
            <div className="flex items-center justify-end gap-3 p-6 border-t border-white/10">
              <Button
                variant="outline"
                onClick={onClose}
                disabled={isLoading}
                className="h-11 px-6 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-gray-300 hover:text-white"
              >
                {TEXT.common.cancel[isZh ? 'zh' : 'en']}
              </Button>
              <Button
                onClick={handleSubmit}
                disabled={isLoading || !formData.name}
                className={`h-11 px-6 rounded-xl bg-gradient-to-r ${getTypeColor(activeType)} hover:opacity-90 text-white border-0 shadow-lg shadow-purple-500/25`}
              >
                {isLoading ? (
                  <div className="flex items-center gap-2">
                    <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                    {TEXT.common.creating[isZh ? 'zh' : 'en']}
                  </div>
                ) : (
                  <div className="flex items-center gap-2">
                    {TEXT.common.create[isZh ? 'zh' : 'en']}
                    <ChevronRight className="w-4 h-4" />
                  </div>
                )}
              </Button>
            </div>
          </GlassCard>
        </motion.div>
      </motion.div>
    </AnimatePresence>
  );
}

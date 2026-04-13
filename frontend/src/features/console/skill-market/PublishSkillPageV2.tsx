/**
 * SKILL 发布页面 V2 - AI 辅助智能生成
 *
 * 设计理念：
 * 1. 对话式交互，降低创建门槛
 * 2. AI 自动生成代码和配置
 * 3. 实时预览，所见即所得
 * 4. 支持手动编辑和调整
 */

import { useState, useRef, useEffect } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Alert, AlertDescription } from '@/components/ui/alert';
import {
  Loader2,
  CheckCircle,
  Sparkles,
  Code,
  Eye,
  Send,
  Bot,
  User,
  FileCode,
  Settings,
  Upload,
  ArrowLeft
} from 'lucide-react';
import { Textarea } from '@/components/ui/textarea';
import { Badge } from '@/components/ui/badge';
import { ScrollArea } from '@/components/ui/scroll-area';
import { useLanguage } from '@/context/LanguageContext';

// AI 消息类型
interface Message {
  role: 'user' | 'assistant';
  content: string;
  timestamp: Date;
}

// SKILL 生成数据
interface SkillGenerationData {
  skill_id: string;
  manifest: {
    skill_id: string;
    name: string;
    name_en: string;
    version: string;
    author: string;
    category: string;
    tags: string[];
    brief: string;
    description: string;
    runtime: 'python' | 'node' | 'bash';
    entry_point: string;
    permissions: string[];
    dependencies: Record<string, string[]>;
    config_schema: any;
  };
  code: string;
  entry_point: string;
  runtime: string;
}

export function PublishSkillPageV2() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const [activeMode, setActiveMode] = useState<'ai' | 'manual'>('ai');

  // AI 对话状态
  const [messages, setMessages] = useState<Message[]>([]);
  const [input, setInput] = useState('');
  const [isGenerating, setIsGenerating] = useState(false);
  const [generatedSkill, setGeneratedSkill] = useState<SkillGenerationData | null>(null);

  // 代码编辑状态
  const [editedCode, setEditedCode] = useState<string>('');

  // 发布状态
  const [isPublishing, setIsPublishing] = useState(false);
  const [publishSuccess, setPublishSuccess] = useState(false);
  const [publishError, setPublishError] = useState<string | null>(null);

  const scrollRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLTextAreaElement>(null);

  // 自动滚动到底部
  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [messages]);

  // 同步生成的代码到编辑器
  useEffect(() => {
    if (generatedSkill?.code) {
      setEditedCode(generatedSkill.code);
    }
  }, [generatedSkill]);

  // 发送消息给 AI
  const handleSendMessage = async () => {
    if (!input.trim()) return;

    const userMessage: Message = {
      role: 'user',
      content: input,
      timestamp: new Date()
    };

    setMessages(prev => [...prev, userMessage]);
    setInput('');
    setIsGenerating(true);

    try {
      // 调用 AI 生成 API
      const response = await fetch('http://localhost:8085/api/v1/skills/ai-generate', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'x-project-name': 'default-project'
        },
        body: JSON.stringify({
          projectId: 'default-project',
          description: input,
          runtime: 'python' // 默认使用 Python，后续可以让用户选择
        })
      });

      const result = await response.json();

      if (result.code === 0) {
        // 保存生成的 SKILL 数据
        setGeneratedSkill(result.data);

        // AI 回复
        const assistantMessage: Message = {
          role: 'assistant',
          content: isZh
            ? `太棒了！我已经为你生成了一个 SKILL：**${result.data.manifest.name}**\n\n**SKILL ID:** ${result.data.skill_id}\n**运行时:** ${result.data.runtime}\n**入口文件:** ${result.data.entry_point}\n\n你可以：\n1. 点击「查看代码」标签预览生成的代码\n2. 在「配置」标签中调整参数\n3. 满意后点击「发布到市场」`
            : `Great! I've generated a SKILL for you: **${result.data.manifest.name}**\n\n**SKILL ID:** ${result.data.skill_id}\n**Runtime:** ${result.data.runtime}\n**Entry Point:** ${result.data.entry_point}\n\nYou can:\n1. Click the 'Code' tab to preview the generated code\n2. Adjust parameters in the 'Config' tab\n3. Click 'Publish to Market' when ready`,
          timestamp: new Date()
        };

        setMessages(prev => [...prev, assistantMessage]);
      } else {
        throw new Error(result.message || (isZh ? '生成失败' : 'Generation failed'));
      }
    } catch (error: any) {
      const errorMessage: Message = {
        role: 'assistant',
        content: isZh
          ? `抱歉，生成 SKILL 时出错了：${error.message}。请重试或提供更详细的描述。`
          : `Sorry, an error occurred while generating the SKILL: ${error.message}. Please try again or provide more details.`,
        timestamp: new Date()
      };
      setMessages(prev => [...prev, errorMessage]);
    } finally {
      setIsGenerating(false);
    }
  };

  // 发布 SKILL
  const handlePublish = async () => {
    if (!generatedSkill) return;

    setIsPublishing(true);
    setPublishError(null);

    try {
      const response = await fetch('http://localhost:8085/api/v1/skills/publish', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'x-project-name': 'default-project'
        },
        body: JSON.stringify({
          projectId: 'default-project',
          skill_id: generatedSkill.skill_id,
          name: generatedSkill.manifest.name,
          version: generatedSkill.manifest.version,
          manifest: generatedSkill.manifest,
          code: editedCode || generatedSkill.code  // 使用编辑后的代码
        })
      });

      const result = await response.json();

      if (result.code === 0) {
        setPublishSuccess(true);
        setTimeout(() => {
          navigation.replace('/console/skill-market');
        }, 2000);
      } else {
        throw new Error(result.message || (isZh ? '发布失败' : 'Publish failed'));
      }
    } catch (error: any) {
      setPublishError(error.message);
    } finally {
      setIsPublishing(false);
    }
  };

  // 初始化欢迎消息
  useEffect(() => {
    if (activeMode === 'ai' && messages.length === 0) {
      const welcomeMessage: Message = {
        role: 'assistant',
        content: isZh
          ? `你好！我是 SKILL 创建助手 🤖

我可以帮你快速创建一个 SKILL。请告诉我：

1. 你想创建什么功能的 SKILL？
2. 它需要处理什么样的输入？
3. 它应该输出什么结果？

例如："创建一个将文本转换为大写的 SKILL"`
          : `Hello! I'm the SKILL Creation Assistant 🤖

I can help you quickly create a SKILL. Please tell me:

1. What functionality do you want for your SKILL?
2. What kind of input does it need to process?
3. What results should it output?

For example: "Create a SKILL that converts text to uppercase"`,
        timestamp: new Date()
      };
      setMessages([welcomeMessage]);
    }
  }, [activeMode, messages.length, isZh]);

  // 成功页面
  if (publishSuccess) {
    return (
      <div className="flex items-center justify-center min-h-[calc(100vh-200px)]">
        <Card className="max-w-md w-full">
          <CardContent className="flex flex-col items-center justify-center py-12">
            <CheckCircle className="w-16 h-16 text-green-500 mb-4" />
            <h3 className="text-lg font-medium mb-2">
              {isZh ? 'SKILL 已提交审核' : 'SKILL Submitted for Review'}
            </h3>
            <p className="text-muted-foreground text-center mb-4">
              {isZh
                ? '你的 SKILL 正在审核中，审核通过后将自动发布到市场'
                : 'Your SKILL is under review and will be published to the market automatically after approval'}
            </p>
            <Button onClick={() => navigation.replace('/console/skill-market')}>
              {isZh ? '返回市场' : 'Back to Market'}
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <div className="h-[calc(100vh-140px)] flex flex-col">
      {/* 顶部标题栏 - 参考其他市场页面的设计 */}
      <div className="sticky top-0 z-10 -mx-6 px-6 py-3 bg-background/95 backdrop-blur border-b flex items-center justify-between mb-4">
        <div className="flex items-center gap-3">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => navigation.back()}
            className="gap-2"
          >
            <ArrowLeft className="w-4 h-4" />
            {isZh ? '返回' : 'Back'}
          </Button>
          <div>
            <h2 className="text-lg font-semibold">{isZh ? '发布 SKILL' : 'Publish SKILL'}</h2>
          </div>
        </div>
        <Tabs value={activeMode} onValueChange={(v) => setActiveMode(v as 'ai' | 'manual')}>
          <TabsList>
            <TabsTrigger value="ai" className="gap-2">
              <Sparkles className="w-4 h-4" />
              {isZh ? 'AI 助手' : 'AI Assistant'}
            </TabsTrigger>
            <TabsTrigger value="manual" className="gap-2">
              <Settings className="w-4 h-4" />
              {isZh ? '手动配置' : 'Manual Config'}
            </TabsTrigger>
          </TabsList>
        </Tabs>
      </div>

      {/* 描述文字 */}
      <div className="mb-4">
        <p className="text-sm text-muted-foreground">
          {isZh ? '使用 AI 助手快速创建，或手动配置' : 'Use AI assistant for quick creation, or configure manually'}
        </p>
      </div>

      {/* AI 助手模式 */}
      {activeMode === 'ai' && (
        <div className="flex-1 grid grid-cols-2 gap-4 overflow-hidden">
          {/* 左侧：AI 对话区 */}
          <Card className="flex flex-col">
            <CardContent className="flex-1 flex flex-col p-0">
              {/* 对话历史 */}
              <ScrollArea className="flex-1 p-4" ref={scrollRef}>
                <div className="space-y-4">
                  {messages.map((message, index) => (
                    <div
                      key={index}
                      className={`flex gap-3 ${
                        message.role === 'user' ? 'flex-row-reverse' : 'flex-row'
                      }`}
                    >
                      {/* 头像 */}
                      <div
                        className={`w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 ${
                          message.role === 'user'
                            ? 'bg-blue-500'
                            : 'bg-gradient-to-r from-purple-500 to-pink-500'
                        }`}
                      >
                        {message.role === 'user' ? (
                          <User className="w-5 h-5 text-white" />
                        ) : (
                          <Bot className="w-5 h-5 text-white" />
                        )}
                      </div>

                      {/* 消息内容 */}
                      <div
                        className={`flex-1 ${
                          message.role === 'user' ? 'text-right' : 'text-left'
                        }`}
                      >
                        <div
                          className={`inline-block max-w-[80%] rounded-lg px-4 py-2 ${
                            message.role === 'user'
                              ? 'bg-blue-500 text-white'
                              : 'bg-muted'
                          }`}
                        >
                          <p className="whitespace-pre-wrap text-sm">
                            {message.content.split('**').map((part, i) =>
                              i % 2 === 0 ? part : <strong key={i}>{part}</strong>
                            )}
                          </p>
                        </div>
                        <p className="text-xs text-muted-foreground mt-1 px-1">
                          {message.timestamp.toLocaleTimeString()}
                        </p>
                      </div>
                    </div>
                  ))}

                  {/* 加载中动画 */}
                  {isGenerating && (
                    <div className="flex gap-3">
                      <div className="w-8 h-8 rounded-full bg-gradient-to-r from-purple-500 to-pink-500 flex items-center justify-center">
                        <Bot className="w-5 h-5 text-white" />
                      </div>
                      <div className="bg-muted rounded-lg px-4 py-2">
                        <div className="flex gap-1">
                          <div className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '0ms' }} />
                          <div className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '150ms' }} />
                          <div className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '300ms' }} />
                        </div>
                      </div>
                    </div>
                  )}
                </div>
              </ScrollArea>

              {/* 输入框 */}
              <div className="border-t p-4">
                <div className="flex gap-2">
                  <Textarea
                    ref={inputRef}
                    value={input}
                    onChange={(e) => setInput(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' && !e.shiftKey) {
                        e.preventDefault();
                        handleSendMessage();
                      }
                    }}
                    placeholder={isZh ? '描述你想创建的 SKILL...' : 'Describe the SKILL you want to create...'}
                    className="min-h-[60px] resize-none"
                    disabled={isGenerating}
                  />
                  <Button
                    onClick={handleSendMessage}
                    disabled={!input.trim() || isGenerating}
                    size="icon"
                    className="h-[60px] w-[60px]"
                  >
                    {isGenerating ? (
                      <Loader2 className="w-5 h-5 animate-spin" />
                    ) : (
                      <Send className="w-5 h-5" />
                    )}
                  </Button>
                </div>
                <p className="text-xs text-muted-foreground mt-2">
                  {isZh ? '按 Enter 发送，Shift + Enter 换行' : 'Press Enter to send, Shift + Enter for new line'}
                </p>
              </div>
            </CardContent>
          </Card>

          {/* 右侧：预览和配置区 */}
          <Card>
            <CardContent className="p-0 h-full">
              {generatedSkill ? (
                <Tabs defaultValue="info" className="h-full flex flex-col">
                  <TabsList className="m-4 mb-0">
                    <TabsTrigger value="info" className="gap-2">
                      <Eye className="w-4 h-4" />
                      {isZh ? '信息' : 'Info'}
                    </TabsTrigger>
                    <TabsTrigger value="code" className="gap-2">
                      <FileCode className="w-4 h-4" />
                      {isZh ? '代码' : 'Code'}
                    </TabsTrigger>
                    <TabsTrigger value="config" className="gap-2">
                      <Settings className="w-4 h-4" />
                      {isZh ? '配置' : 'Config'}
                    </TabsTrigger>
                  </TabsList>

                  {/* 信息标签 */}
                  <TabsContent value="info" className="flex-1 p-4 overflow-auto">
                    <div className="space-y-4">
                      <div>
                        <h3 className="text-lg font-semibold mb-2">
                          {generatedSkill.manifest.name}
                        </h3>
                        <p className="text-sm text-muted-foreground">
                          {generatedSkill.manifest.description}
                        </p>
                      </div>

                      <div className="grid grid-cols-2 gap-4">
                        <div>
                          <p className="text-sm font-medium mb-1">SKILL ID</p>
                          <code className="text-xs bg-muted px-2 py-1 rounded">
                            {generatedSkill.skill_id}
                          </code>
                        </div>
                        <div>
                          <p className="text-sm font-medium mb-1">{isZh ? '版本' : 'Version'}</p>
                          <code className="text-xs bg-muted px-2 py-1 rounded">
                            {generatedSkill.manifest.version}
                          </code>
                        </div>
                        <div>
                          <p className="text-sm font-medium mb-1">{isZh ? '运行时' : 'Runtime'}</p>
                          <Badge variant="secondary">
                            {generatedSkill.runtime}
                          </Badge>
                        </div>
                        <div>
                          <p className="text-sm font-medium mb-1">{isZh ? '入口文件' : 'Entry Point'}</p>
                          <code className="text-xs bg-muted px-2 py-1 rounded">
                            {generatedSkill.entry_point}
                          </code>
                        </div>
                      </div>

                      <div>
                        <p className="text-sm font-medium mb-2">{isZh ? '分类和标签' : 'Category & Tags'}</p>
                        <div className="flex gap-2">
                          <Badge>{generatedSkill.manifest.category}</Badge>
                          {generatedSkill.manifest.tags.map((tag, i) => (
                            <Badge key={i} variant="outline">
                              {tag}
                            </Badge>
                          ))}
                        </div>
                      </div>
                    </div>
                  </TabsContent>

                  {/* 代码标签 - 可编辑 */}
                  <TabsContent value="code" className="flex-1 p-4 overflow-hidden flex flex-col">
                    <div className="flex items-center justify-between mb-2">
                      <p className="text-sm text-muted-foreground">
                        {isZh ? '可以直接编辑生成的代码' : 'You can directly edit the generated code'}
                      </p>
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => setEditedCode(generatedSkill.code)}
                      >
                        {isZh ? '重置' : 'Reset'}
                      </Button>
                    </div>
                    <Textarea
                      value={editedCode}
                      onChange={(e) => setEditedCode(e.target.value)}
                      className="flex-1 font-mono text-xs resize-none"
                      placeholder={isZh ? 'AI 生成的代码将显示在这里...' : 'AI generated code will appear here...'}
                    />
                  </TabsContent>

                  {/* 配置标签 */}
                  <TabsContent value="config" className="flex-1 p-4 overflow-auto">
                    <div className="space-y-4">
                      <div>
                        <p className="text-sm font-medium mb-2">{isZh ? '权限' : 'Permissions'}</p>
                        <div className="flex flex-wrap gap-2">
                          {generatedSkill.manifest.permissions.length > 0 ? (
                            generatedSkill.manifest.permissions.map((perm, i) => (
                              <Badge key={i} variant="secondary">
                                {perm}
                              </Badge>
                            ))
                          ) : (
                            <p className="text-sm text-muted-foreground">
                              {isZh ? '无特殊权限要求' : 'No special permissions required'}
                            </p>
                          )}
                        </div>
                      </div>

                      <div>
                        <p className="text-sm font-medium mb-2">{isZh ? '依赖项' : 'Dependencies'}</p>
                        <pre className="bg-muted p-3 rounded text-xs overflow-x-auto">
                          {JSON.stringify(generatedSkill.manifest.dependencies, null, 2)}
                        </pre>
                      </div>

                      <div>
                        <p className="text-sm font-medium mb-2">{isZh ? '配置 Schema' : 'Config Schema'}</p>
                        <pre className="bg-muted p-3 rounded text-xs overflow-x-auto">
                          {JSON.stringify(generatedSkill.manifest.config_schema, null, 2)}
                        </pre>
                      </div>
                    </div>
                  </TabsContent>

                  {/* 底部操作按钮 */}
                  <div className="border-t p-4 flex justify-end gap-3">
                    <Button
                      variant="outline"
                      onClick={() => setGeneratedSkill(null)}
                    >
                      {isZh ? '重新生成' : 'Regenerate'}
                    </Button>
                    <Button
                      onClick={handlePublish}
                      disabled={isPublishing}
                      className="gap-2"
                    >
                      {isPublishing ? (
                        <>
                          <Loader2 className="w-4 h-4 animate-spin" />
                          {isZh ? '发布中...' : 'Publishing...'}
                        </>
                      ) : (
                        <>
                          <Upload className="w-4 h-4" />
                          {isZh ? '发布到市场' : 'Publish to Market'}
                        </>
                      )}
                    </Button>
                  </div>
                </Tabs>
              ) : (
                <div className="h-full flex items-center justify-center p-8 text-center">
                  <div>
                    <Code className="w-16 h-16 text-muted-foreground mx-auto mb-4" />
                    <p className="text-sm text-muted-foreground">
                      {isZh ? '与 AI 对话，描述你想创建的 SKILL' : 'Chat with AI to describe the SKILL you want to create'}
                      <br />
                      {isZh ? '生成后将在此处预览' : 'Preview will appear here after generation'}
                    </p>
                  </div>
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      )}

      {/* 手动配置模式（保留原有表单） */}
      {activeMode === 'manual' && (
        <Card className="flex-1">
          <CardContent className="p-6">
            <p className="text-center text-muted-foreground">
              {isZh ? '手动配置模式（使用原有的表单界面）' : 'Manual Configuration Mode (using original form interface)'}
            </p>
          </CardContent>
        </Card>
      )}

      {/* 错误提示 */}
      {publishError && (
        <Alert variant="destructive" className="mt-4">
          <AlertDescription>{publishError}</AlertDescription>
        </Alert>
      )}
    </div>
  );
}

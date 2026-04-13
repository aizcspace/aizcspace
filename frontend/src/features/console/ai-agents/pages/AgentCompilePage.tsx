import { useState, useRef, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion, AnimatePresence } from 'framer-motion';
import {
  ArrowLeft,
  Play,
  Save,
  Settings,
  ChevronDown,
  ChevronRight,
  CheckCircle2,
  XCircle,
  AlertCircle,
  Terminal,
  Code2,
  FileCode,
  Cpu,
  Clock,
  RotateCw,
  Download,
  Copy,
  Check,
  Bug,
  Zap,
  Sparkles,
  Wand2,
  Maximize2,
  Minimize2,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Separator } from '@/components/ui/separator';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { useLanguage } from '@/context/LanguageContext';
import type { AIAgent, CompileResult } from '@/features/console/ai-agents/types';
import { AGENT_TEMPLATES, DEFAULT_AGENT_CODE } from '@/features/console/ai-agents/types';
import { mockAgents, mockCompileResults } from '@/features/console/ai-agents/mocks/agents';

const TEXT = {
  back: { zh: '返回', en: 'Back' },
  compile: { zh: '编译', en: 'Compile' },
  save: { zh: '保存', en: 'Save' },
  settings: { zh: '设置', en: 'Settings' },
  aiAssist: { zh: 'AI 辅助', en: 'AI Assist' },
  output: { zh: '输出', en: 'Output' },
  problems: { zh: '问题', en: 'Problems' },
  console: { zh: '控制台', en: 'Console' },
  success: { zh: '编译成功', en: 'Compile Success' },
  failed: { zh: '编译失败', en: 'Compile Failed' },
  compiling: { zh: '编译中...', en: 'Compiling...' },
  ready: { zh: '准备就绪', en: 'Ready' },
  line: { zh: '行', en: 'Line' },
  column: { zh: '列', en: 'Col' },
  errors: { zh: '错误', en: 'Errors' },
  warnings: { zh: '警告', en: 'Warnings' },
  duration: { zh: '耗时', en: 'Duration' },
  outputSize: { zh: '输出大小', en: 'Output Size' },
  copy: { zh: '复制', en: 'Copy' },
  copied: { zh: '已复制', en: 'Copied' },
  clear: { zh: '清空', en: 'Clear' },
  deploy: { zh: '立即部署', en: 'Deploy Now' },
  template: { zh: '代码模板', en: 'Template' },
  python: { zh: 'Python', en: 'Python' },
  typescript: { zh: 'TypeScript', en: 'TypeScript' },
  go: { zh: 'Go', en: 'Go' },
  fullscreen: { zh: '全屏', en: 'Fullscreen' },
  exitFullscreen: { zh: '退出全屏', en: 'Exit Fullscreen' },
};

const LANGUAGES = [
  { value: 'typescript', label: 'TypeScript', icon: Code2 },
  { value: 'python', label: 'Python', icon: Code2 },
  { value: 'go', label: 'Go', icon: Code2 },
];

export default function AgentCompilePage() {
  const { id } = useParams<{ id: string }>()
  const navigation = useNavigationAdapter();
  const { isZh } = useLanguage();
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const [agent, setAgent] = useState<AIAgent | null>(null);
  const [code, setCode] = useState(DEFAULT_AGENT_CODE);
  const [language, setLanguage] = useState('typescript');
  const [isCompiling, setIsCompiling] = useState(false);
  const [compileResult, setCompileResult] = useState<CompileResult | null>(null);
  const [activeTab, setActiveTab] = useState('output');
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [copied, setCopied] = useState(false);
  const [cursorPosition, setCursorPosition] = useState({ line: 1, column: 1 });
  const [isSaved, setIsSaved] = useState(true);

  useEffect(() => {
    const foundAgent = mockAgents.find((a) => a.id === id);
    if (foundAgent) {
      setAgent(foundAgent);
      if (foundAgent.code) {
        setCode(foundAgent.code);
      }
    }
  }, [id]);

  const handleCodeChange = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
    setCode(e.target.value);
    setIsSaved(false);
    updateCursorPosition();
  };

  const updateCursorPosition = () => {
    if (textareaRef.current) {
      const textarea = textareaRef.current;
      const cursorPosition = textarea.selectionStart;
      const lines = textarea.value.substring(0, cursorPosition).split('\n');
      setCursorPosition({
        line: lines.length,
        column: lines[lines.length - 1].length + 1,
      });
    }
  };

  const handleCompile = async () => {
    setIsCompiling(true);
    setCompileResult(null);
    setActiveTab('output');

    // Simulate compilation
    await new Promise((resolve) => setTimeout(resolve, 3000));

    // Randomly succeed or fail for demo
    const success = Math.random() > 0.3;
    const result: CompileResult = success
      ? {
          success: true,
          output: `[${new Date().toISOString()}] Starting compilation...\n` +
            `[INFO] Parsing TypeScript files...\n` +
            `[INFO] Type checking...\n` +
            `[INFO] Emitting compiled files...\n` +
            `[SUCCESS] Compilation completed successfully!\n` +
            `[INFO] Output: dist/${agent?.id || 'agent'}.js\n` +
            `[INFO] Bundle size: 245 KB\n` +
            `[INFO] Build time: 3.2s`,
          errors: [],
          warnings: [
            { line: 15, column: 8, message: 'Unused import: BaseAgent' },
          ],
          duration: 3200,
        }
      : {
          success: false,
          output: `[${new Date().toISOString()}] Starting compilation...\n` +
            `[INFO] Parsing TypeScript files...\n` +
            `[ERROR] Type checking failed`,
          errors: [
            { line: 24, column: 12, message: "Property 'recognize' does not exist on type 'SpeechEngine'", code: 'TS2339' },
            { line: 45, column: 5, message: "Cannot find module '@gaas/speech-sdk'", code: 'TS2307' },
          ],
          warnings: [
            { line: 10, column: 3, message: 'Variable is declared but never used' },
          ],
          duration: 1500,
        };

    setCompileResult(result);
    setIsCompiling(false);
  };

  const handleSave = () => {
    setIsSaved(true);
    // In real implementation, save to backend
  };

  const handleTemplateChange = (value: string) => {
    setLanguage(value);
    setCode(AGENT_TEMPLATES[value as keyof typeof AGENT_TEMPLATES] || DEFAULT_AGENT_CODE);
    setIsSaved(false);
  };

  const handleCopy = () => {
    navigator.clipboard.writeText(code);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const getLineNumbers = () => {
    return code.split('\n').map((_, i) => i + 1).join('\n');
  };

  const status = compileResult
    ? compileResult.success
      ? { icon: CheckCircle2, color: 'text-emerald-400', bg: 'bg-emerald-500/10', label: TEXT.success }
      : { icon: XCircle, color: 'text-red-400', bg: 'bg-red-500/10', label: TEXT.failed }
    : isCompiling
    ? { icon: RotateCw, color: 'text-amber-400', bg: 'bg-amber-500/10', label: TEXT.compiling }
    : { icon: CheckCircle2, color: 'text-blue-400', bg: 'bg-blue-500/10', label: TEXT.ready };

  const StatusIcon = status.icon;

  return (
    <div className={`${isFullscreen ? 'fixed inset-0 z-50' : 'min-h-screen'} bg-slate-950`}>
      {/* Header */}
      <div className="border-b border-white/10 bg-slate-900/50 backdrop-blur-xl">
        <div className="px-6 py-3 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <Button
              variant="ghost"
              size="icon"
              onClick={() => navigation.replace(`/console/ai-agents/${id}`)}
              className="text-gray-400 hover:text-white"
            >
              <ArrowLeft className="w-5 h-5" />
            </Button>
            <div>
              <div className="flex items-center gap-3">
                <h1 className="text-xl font-bold text-white">{agent?.name || 'Agent'}</h1>
                <Badge variant="outline" className={`${status.color} ${status.bg} border-white/10`}>
                  <StatusIcon className={`w-3 h-3 mr-1 ${isCompiling ? 'animate-spin' : ''}`} />
                  {isZh ? status.label.zh : status.label.en}
                </Badge>
              </div>
              <p className="text-xs text-gray-500">
                {isZh ? TEXT.line.zh : TEXT.line.en} {cursorPosition.line}, {isZh ? TEXT.column.zh : TEXT.column.en} {cursorPosition.column}
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2">
            {/* Language Selector */}
            <Select value={language} onValueChange={handleTemplateChange}>
              <SelectTrigger className="w-32 bg-slate-800/50 border-white/10 text-white">
                <SelectValue />
              </SelectTrigger>
              <SelectContent className="bg-slate-900 border-white/10">
                {LANGUAGES.map((lang) => (
                  <SelectItem key={lang.value} value={lang.value} className="text-white">
                    {lang.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>

            <TooltipProvider>
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button
                    variant="outline"
                    size="icon"
                    onClick={handleSave}
                    className="bg-slate-800/50 border-white/10 text-gray-300 hover:text-white"
                  >
                    <Save className="w-4 h-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>
                  <p>{isZh ? TEXT.save.zh : TEXT.save.en}</p>
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>

            <TooltipProvider>
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button
                    variant="outline"
                    size="icon"
                    onClick={handleCopy}
                    className="bg-slate-800/50 border-white/10 text-gray-300 hover:text-white"
                  >
                    {copied ? <Check className="w-4 h-4 text-emerald-400" /> : <Copy className="w-4 h-4" />}
                  </Button>
                </TooltipTrigger>
                <TooltipContent>
                  <p>{copied ? TEXT.copied.zh : TEXT.copy.zh}</p>
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>

            <Button
              variant="outline"
              onClick={() => setIsFullscreen(!isFullscreen)}
              className="bg-slate-800/50 border-white/10 text-gray-300 hover:text-white"
            >
              {isFullscreen ? <Minimize2 className="w-4 h-4 mr-2" /> : <Maximize2 className="w-4 h-4 mr-2" />}
              {isFullscreen ? (isZh ? TEXT.exitFullscreen.zh : TEXT.exitFullscreen.en) : (isZh ? TEXT.fullscreen.zh : TEXT.fullscreen.en)}
            </Button>

            <Button
              onClick={handleCompile}
              disabled={isCompiling}
              className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:opacity-90 text-white"
            >
              {isCompiling ? (
                <>
                  <RotateCw className="w-4 h-4 mr-2 animate-spin" />
                  {isZh ? TEXT.compiling.zh : TEXT.compiling.en}
                </>
              ) : (
                <>
                  <Play className="w-4 h-4 mr-2" />
                  {isZh ? TEXT.compile.zh : TEXT.compile.en}
                </>
              )}
            </Button>
          </div>
        </div>
      </div>

      {/* Main Content */}
      <div className="flex h-[calc(100vh-4rem)]">
        {/* Code Editor */}
        <div className="flex-1 flex flex-col">
          {/* Editor Header */}
          <div className="flex items-center justify-between px-4 py-2 bg-slate-900/30 border-b border-white/5">
            <div className="flex items-center gap-2">
              <FileCode className="w-4 h-4 text-blue-400" />
              <span className="text-sm text-gray-400">agent.ts</span>
              {!isSaved && <span className="text-xs text-amber-400">*</span>}
            </div>
            <div className="flex items-center gap-4">
              <span className="text-xs text-gray-500">UTF-8</span>
              <span className="text-xs text-gray-500">{language.toUpperCase()}</span>
            </div>
          </div>

          {/* Editor Area */}
          <div className="flex-1 flex overflow-hidden">
            {/* Line Numbers */}
            <div className="w-12 bg-slate-900/30 border-r border-white/5 py-4 text-right pr-2 select-none">
              <pre className="text-sm text-gray-500 font-mono leading-6">
                {getLineNumbers()}
              </pre>
            </div>

            {/* Code Input */}
            <div className="flex-1 relative">
              <textarea
                ref={textareaRef}
                value={code}
                onChange={handleCodeChange}
                onKeyUp={updateCursorPosition}
                onClick={updateCursorPosition}
                className="w-full h-full p-4 bg-transparent text-gray-300 font-mono text-sm leading-6 resize-none outline-none"
                spellCheck={false}
                style={{
                  tabSize: 2,
                  MozTabSize: 2,
                }}
              />
            </div>
          </div>

          {/* AI Assist Panel */}
          <motion.div
            initial={false}
            animate={{ height: 'auto' }}
            className="border-t border-white/10 bg-slate-900/30"
          >
            <div className="px-4 py-2 flex items-center gap-2 text-xs text-gray-500">
              <Sparkles className="w-3 h-3 text-purple-400" />
              <span>{isZh ? '按 Tab 接受 AI 建议' : 'Press Tab to accept AI suggestion'}</span>
            </div>
          </motion.div>
        </div>

        {/* Right Panel - Output */}
        <div className="w-96 border-l border-white/10 bg-slate-900/50 backdrop-blur-xl">
          <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
            <TabsList className="w-full bg-transparent border-b border-white/10 rounded-none p-0">
              <TabsTrigger
                value="output"
                className="flex-1 data-[state=active]:bg-white/5 data-[state=active]:text-white rounded-none border-b-2 border-transparent data-[state=active]:border-blue-500 text-gray-400"
              >
                <Terminal className="w-4 h-4 mr-2" />
                {isZh ? TEXT.output.zh : TEXT.output.en}
              </TabsTrigger>
              <TabsTrigger
                value="problems"
                className="flex-1 data-[state=active]:bg-white/5 data-[state=active]:text-white rounded-none border-b-2 border-transparent data-[state=active]:border-blue-500 text-gray-400"
              >
                <Bug className="w-4 h-4 mr-2" />
                {isZh ? TEXT.problems.zh : TEXT.problems.en}
                {compileResult && (compileResult.errors.length + compileResult.warnings.length > 0) && (
                  <Badge variant="outline" className="ml-1 text-xs bg-red-500/10 border-red-500/20 text-red-400">
                    {compileResult.errors.length + compileResult.warnings.length}
                  </Badge>
                )}
              </TabsTrigger>
            </TabsList>

            <TabsContent value="output" className="mt-0">
              <ScrollArea className="h-[calc(100vh-12rem)]">
                <div className="p-4 font-mono text-sm">
                  {compileResult ? (
                    <div className="space-y-2">
                      {compileResult.output.split('\n').map((line, i) => {
                        const isError = line.includes('[ERROR]');
                        const isSuccess = line.includes('[SUCCESS]');
                        const isWarning = line.includes('[WARNING]');
                        return (
                          <div
                            key={i}
                            className={`${
                              isError ? 'text-red-400' :
                              isSuccess ? 'text-emerald-400' :
                              isWarning ? 'text-amber-400' :
                              'text-gray-400'
                            }`}
                          >
                            {line}
                          </div>
                        );
                      })}

                      {compileResult.success && (
                        <motion.div
                          initial={{ opacity: 0, y: 10 }}
                          animate={{ opacity: 1, y: 0 }}
                          className="mt-4 p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20"
                        >
                          <div className="flex items-center gap-2 mb-2">
                            <CheckCircle2 className="w-5 h-5 text-emerald-400" />
                            <span className="font-semibold text-emerald-400">{isZh ? '编译成功!' : 'Compilation Successful!'}</span>
                          </div>
                          <div className="space-y-1 text-xs text-gray-400">
                            <div className="flex justify-between">
                              <span>{isZh ? TEXT.duration.zh : TEXT.duration.en}</span>
                              <span className="text-white">{(compileResult.duration / 1000).toFixed(1)}s</span>
                            </div>
                            <div className="flex justify-between">
                              <span>{isZh ? '警告' : 'Warnings'}</span>
                              <span className={compileResult.warnings.length > 0 ? 'text-amber-400' : 'text-white'}>
                                {compileResult.warnings.length}
                              </span>
                            </div>
                          </div>
                          <Button
                            className="w-full mt-3 bg-emerald-500 hover:bg-emerald-600 text-white"
                            onClick={() => navigation.replace(`/console/ai-agents/${id}`)}
                          >
                            <Zap className="w-4 h-4 mr-2" />
                            {isZh ? TEXT.deploy.zh : TEXT.deploy.en}
                          </Button>
                        </motion.div>
                      )}
                    </div>
                  ) : isCompiling ? (
                    <div className="flex flex-col items-center justify-center py-10">
                      <div className="w-12 h-12 rounded-full border-2 border-blue-500/20 border-t-blue-500 animate-spin mb-4" />
                      <p className="text-gray-400">{isZh ? '正在编译...' : 'Compiling...'}</p>
                    </div>
                  ) : (
                    <div className="text-center py-10 text-gray-500">
                      <Code2 className="w-12 h-12 mx-auto mb-4 opacity-50" />
                      <p>{isZh ? '点击编译按钮开始' : 'Click compile to start'}</p>
                    </div>
                  )}
                </div>
              </ScrollArea>
            </TabsContent>

            <TabsContent value="problems" className="mt-0">
              <ScrollArea className="h-[calc(100vh-12rem)]">
                <div className="p-4 space-y-2">
                  {compileResult ? (
                    <>
                      {/* Errors */}
                      {compileResult.errors.map((error, i) => (
                        <motion.div
                          key={i}
                          initial={{ opacity: 0, x: 20 }}
                          animate={{ opacity: 1, x: 0 }}
                          transition={{ delay: i * 0.1 }}
                          className="p-3 rounded-lg bg-red-500/10 border border-red-500/20 cursor-pointer hover:bg-red-500/20 transition-colors"
                          onClick={() => {
                            // Scroll to error line
                            if (textareaRef.current) {
                              const lines = code.split('\n').slice(0, error.line - 1);
                              const position = lines.join('\n').length + lines.length;
                              textareaRef.current.setSelectionRange(position, position);
                              textareaRef.current.focus();
                            }
                          }}
                        >
                          <div className="flex items-start gap-2">
                            <XCircle className="w-5 h-5 text-red-400 shrink-0 mt-0.5" />
                            <div className="flex-1">
                              <div className="flex items-center gap-2">
                                <span className="text-xs font-mono text-red-400">{error.code}</span>
                                <span className="text-xs text-gray-500">
                                  {isZh ? TEXT.line.zh : TEXT.line.en} {error.line}, {isZh ? TEXT.column.zh : TEXT.column.en} {error.column}
                                </span>
                              </div>
                              <p className="text-sm text-gray-300 mt-1">{error.message}</p>
                            </div>
                          </div>
                        </motion.div>
                      ))}

                      {/* Warnings */}
                      {compileResult.warnings.map((warning, i) => (
                        <motion.div
                          key={i}
                          initial={{ opacity: 0, x: 20 }}
                          animate={{ opacity: 1, x: 0 }}
                          transition={{ delay: (compileResult.errors.length + i) * 0.1 }}
                          className="p-3 rounded-lg bg-amber-500/10 border border-amber-500/20 cursor-pointer hover:bg-amber-500/20 transition-colors"
                        >
                          <div className="flex items-start gap-2">
                            <AlertCircle className="w-5 h-5 text-amber-400 shrink-0 mt-0.5" />
                            <div className="flex-1">
                              <div className="flex items-center gap-2">
                                <span className="text-xs text-gray-500">
                                  {isZh ? TEXT.line.zh : TEXT.line.en} {warning.line}, {isZh ? TEXT.column.zh : TEXT.column.en} {warning.column}
                                </span>
                              </div>
                              <p className="text-sm text-gray-300 mt-1">{warning.message}</p>
                            </div>
                          </div>
                        </motion.div>
                      ))}

                      {compileResult.errors.length === 0 && compileResult.warnings.length === 0 && (
                        <div className="text-center py-10 text-gray-500">
                          <CheckCircle2 className="w-12 h-12 mx-auto mb-4 text-emerald-400" />
                          <p>{isZh ? '没有问题' : 'No problems found'}</p>
                        </div>
                      )}
                    </>
                  ) : (
                    <div className="text-center py-10 text-gray-500">
                      <Bug className="w-12 h-12 mx-auto mb-4 opacity-50" />
                      <p>{isZh ? '等待编译结果' : 'Waiting for compilation'}</p>
                    </div>
                  )}
                </div>
              </ScrollArea>
            </TabsContent>
          </Tabs>

          {/* Compile Status Footer */}
          {compileResult && (
            <div className="absolute bottom-0 left-0 right-0 border-t border-white/10 bg-slate-900/80 backdrop-blur p-3">
              <div className="flex items-center justify-between text-xs">
                <div className="flex items-center gap-4">
                  <div className="flex items-center gap-1">
                    <XCircle className="w-4 h-4 text-red-400" />
                    <span className="text-gray-400">{isZh ? TEXT.errors.zh : TEXT.errors.en}</span>
                    <span className="text-white font-mono">{compileResult.errors.length}</span>
                  </div>
                  <div className="flex items-center gap-1">
                    <AlertCircle className="w-4 h-4 text-amber-400" />
                    <span className="text-gray-400">{isZh ? TEXT.warnings.zh : TEXT.warnings.en}</span>
                    <span className="text-white font-mono">{compileResult.warnings.length}</span>
                  </div>
                </div>
                <div className="flex items-center gap-1 text-gray-400">
                  <Clock className="w-4 h-4" />
                  <span>{(compileResult.duration / 1000).toFixed(1)}s</span>
                </div>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

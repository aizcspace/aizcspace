// WorkbenchPage - GAAS Universal AI Workbench
import { useState } from 'react';
import { motion } from 'framer-motion';
import {
  Monitor,
  Box,
  Cpu,
  Database,
  Network,
  Sparkles,
  Terminal,
  Code2,
  Layers,
  GitBranch,
  Play,
  Settings,
  HelpCircle,
  ChevronRight,
  UploadCloud,
  Bot,
} from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { useLanguage } from '@/context/LanguageContext';
import { PublishAgentDialog } from '../agent-market/components/PublishAgentDialog';

const TEXT = {
  title: { zh: '开发工作台', en: 'Development Workbench' },
  subtitle: { zh: '统一的 AI 开发环境', en: 'Unified AI Development Environment' },
  features: {
    coding: { zh: '智能编码', en: 'Smart Coding', desc: { zh: 'AI 辅助代码生成、补全、审查', en: 'AI-assisted code generation, completion, review' } },
    terminal: { zh: '终端集成', en: 'Terminal', desc: { zh: '内置终端，支持 AI 命令生成', en: 'Built-in terminal with AI command generation' } },
    debug: { zh: '调试器', en: 'Debugger', desc: { zh: '可视化调试，支持 AI 问题诊断', en: 'Visual debugger with AI problem diagnosis' } },
    deploy: { zh: '一键部署', en: 'Deploy', desc: { zh: '支持 K8s、Docker、Serverless', en: 'Support K8s, Docker, Serverless' } },
  }
};

// 模拟项目数据
const mockProjects = [
  { id: '1', name: '智能代码助手', description: 'AI驱动的代码生成与审查工具' },
  { id: '2', name: '自动化测试Agent', description: '自动化测试用例生成与执行' },
  { id: '3', name: 'API文档生成器', description: '根据代码自动生成API文档' },
];

export function WorkbenchPage() {
  const { isZh } = useLanguage();
  const [activeFeature, setActiveFeature] = useState<string | null>(null);
  const [selectedProject, setSelectedProject] = useState(mockProjects[0]);
  const [publishDialogOpen, setPublishDialogOpen] = useState(false);

  const features = [
    { id: 'coding', icon: <Code2 className="w-8 h-8" />, color: 'from-blue-500 to-cyan-500', ...TEXT.features.coding },
    { id: 'terminal', icon: <Terminal className="w-8 h-8" />, color: 'from-green-500 to-emerald-500', ...TEXT.features.terminal },
    { id: 'debug', icon: <Box className="w-8 h-8" />, color: 'from-purple-500 to-pink-500', ...TEXT.features.debug },
    { id: 'deploy', icon: <Play className="w-8 h-8" />, color: 'from-orange-500 to-amber-500', ...TEXT.features.deploy },
  ];

  return (
    <div className="min-h-screen bg-slate-900 text-white p-6">
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <div className="text-center mb-12">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-blue-500/20 text-blue-400 mb-6"
          >
            <Monitor className="w-5 h-5" />
            <span className="text-sm font-medium">{isZh ? 'AI 开发工具' : 'AI Development Tools'}</span>
          </motion.div>
          
          <h1 className="text-4xl font-bold mb-4">
            {isZh ? TEXT.title.zh : TEXT.title.en}
          </h1>
          <p className="text-slate-400 text-lg max-w-2xl mx-auto">
            {isZh ? TEXT.subtitle.zh : TEXT.subtitle.en}
          </p>
        </div>

        {/* Feature Grid */}
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-12">
          {features.map((feature, index) => (
            <motion.div
              key={feature.id}
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: index * 0.1 }}
            >
              <Card 
                className={`bg-slate-800 border-slate-700 hover:border-blue-500/50 transition-all cursor-pointer group overflow-hidden`}
                onClick={() => setActiveFeature(feature.id)}
              >
                <div className={`absolute inset-0 bg-gradient-to-br ${feature.color} opacity-5 group-hover:opacity-10 transition-opacity`} />
                <CardHeader className="relative">
                  <div className="flex items-center justify-between">
                    <div className={`p-3 rounded-xl bg-gradient-to-br ${feature.color}`}>
                      {feature.icon}
                    </div>
                    <ChevronRight className="w-5 h-5 text-slate-400 group-hover:text-white transition-colors" />
                  </div>
                </CardHeader>
                <CardContent className="relative">
                  <CardTitle className="text-xl mb-2">{isZh ? feature.zh : feature.en}</CardTitle>
                  <p className="text-slate-400 text-sm">
                    {isZh ? feature.desc.zh : feature.desc.en}
                  </p>
                </CardContent>
              </Card>
            </motion.div>
          ))}
        </div>

        {/* Project Selector & Publish */}
        <div className="bg-slate-800/50 rounded-2xl p-6 border border-slate-700 mb-8">
          <h2 className="text-xl font-semibold mb-4 flex items-center gap-2">
            <Bot className="w-5 h-5 text-blue-400" />
            {isZh ? '我的项目' : 'My Projects'}
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-4">
            {mockProjects.map((project) => (
              <Button
                key={project.id}
                variant={selectedProject.id === project.id ? 'default' : 'outline'}
                onClick={() => setSelectedProject(project)}
                className={`h-auto py-4 flex flex-col items-start gap-1 ${
                  selectedProject.id === project.id
                    ? 'bg-gradient-to-r from-blue-500 to-cyan-500 border-0'
                    : 'border-slate-600 hover:border-blue-500/50 hover:bg-slate-700/50'
                }`}
              >
                <span className="font-medium">{project.name}</span>
                <span className="text-xs opacity-80 truncate">{project.description}</span>
              </Button>
            ))}
          </div>
          <Button
            onClick={() => setPublishDialogOpen(true)}
            className="w-full bg-gradient-to-r from-blue-500 to-cyan-500 hover:opacity-90 text-white"
          >
            <UploadCloud className="w-4 h-4 mr-2" />
            {isZh ? `发布 "${selectedProject.name}" 到 Agent 市场` : `Publish "${selectedProject.name}" to Agent Market`}
          </Button>
        </div>

        {/* Quick Actions */}
        <div className="bg-slate-800/50 rounded-2xl p-6 border border-slate-700">
          <h2 className="text-xl font-semibold mb-6 flex items-center gap-2">
            <Sparkles className="w-5 h-5 text-amber-400" />
            {isZh ? '快速开始' : 'Quick Start'}
          </h2>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            {[
              { label: isZh ? '新建项目' : 'New Project', icon: <Box className="w-4 h-4" /> },
              { label: isZh ? '打开终端' : 'Open Terminal', icon: <Terminal className="w-4 h-4" /> },
              { label: isZh ? 'AI 助手' : 'AI Assistant', icon: <Sparkles className="w-4 h-4" /> },
              { label: isZh ? '帮助文档' : 'Documentation', icon: <HelpCircle className="w-4 h-4" /> },
            ].map((action, i) => (
              <Button
                key={i}
                variant="outline"
                className="h-20 border-slate-600 hover:border-blue-500/50 hover:bg-slate-700/50 flex flex-col gap-2"
              >
                {action.icon}
                <span className="text-xs">{action.label}</span>
              </Button>
            ))}
          </div>
        </div>
      </div>

      {/* 发布Agent对话框 */}
      <PublishAgentDialog
        isOpen={publishDialogOpen}
        onClose={() => setPublishDialogOpen(false)}
        workbenchType="dev"
        sourceAgentId={selectedProject.id}
        sourceAgentName={selectedProject.name}
      />
    </div>
  );
}

export default WorkbenchPage;

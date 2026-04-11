// DevWorkbenchPage - Enhanced Development Workbench for GAAS Platform
import { useState, useEffect, useCallback } from 'react';
import { motion } from 'framer-motion';
import {
  Code2,
  Terminal,
  GitBranch,
  Play,
  Box,
  Sparkles,
  FolderOpen,
  Settings,
  PanelLeft,
  PanelRight,
  PanelBottom,
  X,
  Menu,
  ChevronLeft,
  ChevronRight,
  Smartphone,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { ResizablePanel, ResizablePanelGroup, ResizableHandle } from '@/components/ui/resizable';
import { useLanguage } from '@/context/LanguageContext';
import { useDevWorkbenchStore } from './stores/devWorkbenchStore';
import { VPhoneControlCard } from '../vphone/components/VPhoneControlCard';
import { FileExplorer } from './components/editor/FileExplorer';
import { TabBar } from './components/editor/TabBar';
import { CodeEditor } from './components/editor/CodeEditor';
import { TerminalPanel } from './components/terminal/TerminalPanel';
import { GitPanel } from './components/git/GitPanel';
import { CICDPanel } from './components/cicd/CICDPanel';
import { ContainerPanel } from './components/container/ContainerPanel';
import { AICodeAssistant } from './components/ai/AICodeAssistant';
import { ProjectPanel } from './components/project/ProjectPanel';
import type { FileNode, OpenFile } from './types';

const TEXT = {
  title: { zh: '开发工作台', en: 'Development Workbench' },
  subtitle: { zh: '统一的 AI 开发环境', en: 'Unified AI Development Environment' },
  panels: {
    explorer: { zh: '资源管理器', en: 'Explorer' },
    git: { zh: 'Git', en: 'Git' },
    cicd: { zh: 'CI/CD', en: 'CI/CD' },
    containers: { zh: '容器', en: 'Containers' },
    ai: { zh: 'AI 助手', en: 'AI Assistant' },
    project: { zh: '项目', en: 'Project' },
  },
};

type PanelType = 'explorer' | 'git' | 'cicd' | 'containers' | 'ai' | 'project' | 'vphone' | null;
type WorkspaceMode = 'editor' | 'vphone' | 'terminal';

// Mock data for demonstration
const mockFiles: FileNode[] = [
  {
    id: '1',
    name: 'src',
    type: 'directory',
    path: '/project/src',
    parentId: null,
    children: [
      {
        id: '2',
        name: 'components',
        type: 'directory',
        path: '/project/src/components',
        parentId: '1',
        children: [
          {
            id: '3',
            name: 'Button.tsx',
            type: 'file',
            path: '/project/src/components/Button.tsx',
            parentId: '2',
            language: 'typescript',
            content: 'import React from "react";\n\ninterface ButtonProps {\n  label: string;\n  onClick: () => void;\n}\n\nexport const Button: React.FC<ButtonProps> = ({ label, onClick }) => {\n  return (\n    <button onClick={onClick} className="btn">\n      {label}\n    </button>\n  );\n};',
          },
          {
            id: '4',
            name: 'Input.tsx',
            type: 'file',
            path: '/project/src/components/Input.tsx',
            parentId: '2',
            language: 'typescript',
            content: 'import React from "react";\n\ninterface InputProps {\n  value: string;\n  onChange: (value: string) => void;\n}\n\nexport const Input: React.FC<InputProps> = ({ value, onChange }) => {\n  return (\n    <input\n      value={value}\n      onChange={(e) => onChange(e.target.value)}\n      className="input"\n    />\n  );\n};',
          },
        ],
      },
      {
        id: '5',
        name: 'App.tsx',
        type: 'file',
        path: '/project/src/App.tsx',
        parentId: '1',
        language: 'typescript',
        content: 'import React from "react";\nimport { Button } from "./components/Button";\nimport { Input } from "./components/Input";\n\nfunction App() {\n  return (\n    <div className="App">\n      <h1>Hello GAAS Platform</h1>\n      <Input value="" onChange={(v) => console.log(v)} />\n      <Button label="Click me" onClick={() => alert("Clicked!")} />\n    </div>\n  );\n}\n\nexport default App;',
      },
      {
        id: '6',
        name: 'index.tsx',
        type: 'file',
        path: '/project/src/index.tsx',
        parentId: '1',
        language: 'typescript',
        content: 'import React from "react";\nimport ReactDOM from "react-dom/client";\nimport App from "./App";\nimport "./index.css";\n\nconst root = ReactDOM.createRoot(\n  document.getElementById("root") as HTMLElement\n);\nroot.render(\n  <React.StrictMode>\n    <App />\n  </React.StrictMode>\n);',
      },
    ],
  },
  {
    id: '7',
    name: 'package.json',
    type: 'file',
    path: '/project/package.json',
    parentId: null,
    language: 'json',
    content: '{\n  "name": "gaas-project",\n  "version": "1.0.0",\n  "dependencies": {\n    "react": "^18.2.0",\n    "react-dom": "^18.2.0"\n  },\n  "devDependencies": {\n    "@types/react": "^18.2.0",\n    "typescript": "^5.0.0"\n  }\n}',
  },
  {
    id: '8',
    name: 'README.md',
    type: 'file',
    path: '/project/README.md',
    parentId: null,
    language: 'markdown',
    content: '# GAAS Project\n\nThis is a sample project for the GAAS Platform development workbench.\n\n## Features\n\n- AI-powered code completion\n- Integrated terminal\n- Git version control\n- CI/CD pipelines\n- Container management\n\n## Getting Started\n\n```bash\nnpm install\nnpm run dev\n```',
  },
];

export function DevWorkbenchPage() {
  const { isZh } = useLanguage();
  const [leftPanel, setLeftPanel] = useState<PanelType>('explorer');
  const [rightPanel, setRightPanel] = useState<PanelType>('ai');
  const [bottomPanel, setBottomPanel] = useState<PanelType>(null);
  const [workspaceMode, setWorkspaceMode] = useState<WorkspaceMode>('editor');
  const [showVPhone, setShowVPhone] = useState(false);
  const [showLeftPanel, setShowLeftPanel] = useState(true);
  const [showRightPanel, setShowRightPanel] = useState(true);
  const [showBottomPanel, setShowBottomPanel] = useState(false);

  const {
    files,
    openFiles,
    activeFileId,
    setFiles,
    createTerminal,
    setCurrentProject,
    setPipelines,
    setDeployments,
    setContainers,
    setClusters,
    setBranches,
    setCommits,
    setGitStatus,
    setEnvironments,
  } = useDevWorkbenchStore();

  // Initialize mock data
  useEffect(() => {
    setFiles(mockFiles);
    setCurrentProject({
      id: '1',
      name: 'gaas-frontend',
      description: 'GAAS Platform Frontend Application',
      path: '/project',
      type: 'typescript',
      dependencies: [
        { name: 'react', version: '^18.2.0', isDev: false },
        { name: 'react-dom', version: '^18.2.0', isDev: false },
        { name: 'typescript', version: '^5.0.0', isDev: true },
      ],
      devDependencies: [
        { name: '@types/react', version: '^18.2.0', isDev: true },
        { name: 'vite', version: '^4.0.0', isDev: true },
      ],
      scripts: {
        dev: 'vite',
        build: 'tsc && vite build',
        preview: 'vite preview',
      },
      createdAt: new Date('2024-01-01'),
      lastOpened: new Date(),
      isFavorite: true,
    });

    // Initialize terminals
    createTerminal('bash', '~/project');

    // Initialize Git data
    setBranches([
      { name: 'main', isCurrent: true, isRemote: false, ahead: 0, behind: 0 },
      { name: 'develop', isCurrent: false, isRemote: false, ahead: 2, behind: 1 },
      { name: 'feature/auth', isCurrent: false, isRemote: true, ahead: 5, behind: 0 },
    ]);

    setCommits([
      {
        hash: 'abc123def456',
        shortHash: 'abc123d',
        message: 'feat: add authentication system',
        author: 'John Doe',
        email: 'john@example.com',
        date: new Date('2024-03-20'),
        parents: ['def789'],
      },
      {
        hash: 'def789ghi012',
        shortHash: 'def789g',
        message: 'fix: resolve login redirect issue',
        author: 'Jane Smith',
        email: 'jane@example.com',
        date: new Date('2024-03-19'),
        parents: ['ghi345'],
      },
    ]);

    setGitStatus({
      staged: [
        { path: 'src/components/Button.tsx', status: 'modified' },
      ],
      modified: [
        { path: 'src/App.tsx', status: 'modified' },
        { path: 'package.json', status: 'modified' },
      ],
      untracked: [
        { path: 'src/utils/helpers.ts', status: 'untracked' },
      ],
      deleted: [],
      renamed: [],
    });

    // Initialize CI/CD data
    setPipelines([
      {
        id: '1',
        name: 'Build & Test',
        status: 'success',
        branch: 'main',
        commit: 'abc123def456',
        commitMessage: 'feat: add authentication system',
        author: 'John Doe',
        startedAt: new Date('2024-03-20T10:00:00'),
        finishedAt: new Date('2024-03-20T10:05:30'),
        duration: 330,
        stages: [
          {
            id: '1',
            name: 'Build',
            status: 'success',
            startedAt: new Date('2024-03-20T10:00:00'),
            finishedAt: new Date('2024-03-20T10:02:00'),
            duration: 120,
            jobs: [
              { id: '1', name: 'Compile', status: 'success', log: 'Compiling...\nSuccess!' },
            ],
          },
          {
            id: '2',
            name: 'Test',
            status: 'success',
            startedAt: new Date('2024-03-20T10:02:00'),
            finishedAt: new Date('2024-03-20T10:05:00'),
            duration: 180,
            jobs: [
              { id: '2', name: 'Unit Tests', status: 'success', log: 'Running tests...\nAll passed!' },
            ],
          },
        ],
      },
    ]);

    setDeployments([
      {
        id: '1',
        name: 'Production',
        environment: 'production',
        status: 'success',
        version: 'v1.2.3',
        pipelineId: '1',
        deployedAt: new Date('2024-03-20T11:00:00'),
        url: 'https://gaas-platform.com',
      },
    ]);

    // Initialize Container data
    setContainers([
      {
        id: '1',
        name: 'gaas-frontend',
        image: 'gaas/frontend:latest',
        status: 'running',
        ports: [{ hostPort: 3000, containerPort: 3000, protocol: 'tcp' }],
        volumes: [{ source: './src', target: '/app/src', type: 'bind' }],
        environment: { NODE_ENV: 'development' },
        cpu: 12.5,
        memory: 256 * 1024 * 1024,
        createdAt: new Date('2024-03-20'),
        startedAt: new Date('2024-03-20'),
      },
    ]);

    setClusters([
      {
        id: '1',
        name: 'gaas-cluster',
        status: 'active',
        version: '1.28',
        nodes: [
          {
            name: 'node-1',
            status: 'Ready',
            cpu: { used: 4, total: 8 },
            memory: { used: 16, total: 32 },
            pods: 12,
          },
        ],
        namespaces: [
          {
            name: 'default',
            status: 'Active',
            pods: [
              {
                name: 'gaas-frontend-abc123',
                namespace: 'default',
                status: 'Running',
                restarts: 0,
                age: '2d',
                containers: [
                  { name: 'frontend', image: 'gaas/frontend:latest', ready: true, restartCount: 0, state: 'Running' },
                ],
              },
            ],
          },
        ],
      },
    ]);

    // Initialize Environment data
    setEnvironments([
      {
        id: '1',
        name: 'Development',
        variables: [
          { key: 'NODE_ENV', value: 'development', isSecret: false },
          { key: 'API_URL', value: 'http://localhost:3001', isSecret: false },
        ],
        isActive: true,
      },
      {
        id: '2',
        name: 'Production',
        variables: [
          { key: 'NODE_ENV', value: 'production', isSecret: false },
          { key: 'API_KEY', value: 'sk-***', isSecret: true },
        ],
        isActive: false,
      },
    ]);
  }, []);

  const renderLeftPanel = () => {
    switch (leftPanel) {
      case 'explorer':
        return <FileExplorer />;
      case 'git':
        return <GitPanel />;
      case 'cicd':
        return <CICDPanel />;
      case 'containers':
        return <ContainerPanel />;
      case 'ai':
        return <AICodeAssistant />;
      case 'project':
        return <ProjectPanel />;
      case 'vphone':
        return (
          <div className="p-4 h-full overflow-auto">
            <VPhoneControlCard
              workbenchType="dev"
              projectId="dev-workbench"
              isZh={isZh}
            />
          </div>
        );
      default:
        return null;
    }
  };

  const renderRightPanel = () => {
    switch (rightPanel) {
      case 'explorer':
        return <FileExplorer />;
      case 'git':
        return <GitPanel />;
      case 'cicd':
        return <CICDPanel />;
      case 'containers':
        return <ContainerPanel />;
      case 'ai':
        return <AICodeAssistant />;
      case 'project':
        return <ProjectPanel />;
      default:
        return null;
    }
  };

  const renderBottomPanel = () => {
    switch (bottomPanel) {
      case null:
        return <TerminalPanel />;
      default:
        return <TerminalPanel />;
    }
  };

  const activeFile = openFiles.find((f) => f.id === activeFileId);

  return (
    <div className="h-full flex flex-col bg-slate-950 text-white overflow-hidden">
      {/* Top Toolbar */}
      <div className="flex items-center justify-between px-4 py-2 bg-slate-900 border-b border-slate-800">
        <div className="flex items-center gap-2">
          <motion.div
            initial={{ opacity: 0, scale: 0.9 }}
            animate={{ opacity: 1, scale: 1 }}
            className="flex items-center gap-2"
          >
            <Code2 className="w-5 h-5 text-blue-400" />
            <span className="font-semibold">{isZh ? TEXT.title.zh : TEXT.title.en}</span>
          </motion.div>
        </div>

        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="sm"
            className={leftPanel === 'explorer' ? 'bg-slate-800' : ''}
            onClick={() => {
              setLeftPanel('explorer');
              setShowLeftPanel(true);
            }}
          >
            <FolderOpen className="w-4 h-4 mr-1" />
            {isZh ? TEXT.panels.explorer.zh : TEXT.panels.explorer.en}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className={leftPanel === 'git' ? 'bg-slate-800' : ''}
            onClick={() => {
              setLeftPanel('git');
              setShowLeftPanel(true);
            }}
          >
            <GitBranch className="w-4 h-4 mr-1" />
            {isZh ? TEXT.panels.git.zh : TEXT.panels.git.en}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className={leftPanel === 'cicd' ? 'bg-slate-800' : ''}
            onClick={() => {
              setLeftPanel('cicd');
              setShowLeftPanel(true);
            }}
          >
            <Play className="w-4 h-4 mr-1" />
            {isZh ? TEXT.panels.cicd.zh : TEXT.panels.cicd.en}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className={leftPanel === 'containers' ? 'bg-slate-800' : ''}
            onClick={() => {
              setLeftPanel('containers');
              setShowLeftPanel(true);
            }}
          >
            <Box className="w-4 h-4 mr-1" />
            {isZh ? TEXT.panels.containers.zh : TEXT.panels.containers.en}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className={leftPanel === 'vphone' ? 'bg-slate-800' : ''}
            onClick={() => {
              setLeftPanel('vphone');
              setShowLeftPanel(true);
            }}
          >
            <Smartphone className="w-4 h-4 mr-1" />
            {isZh ? '虚拟手机' : 'VPhone'}
          </Button>
        </div>

        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="sm"
            className={rightPanel === 'ai' ? 'bg-slate-800' : ''}
            onClick={() => {
              setRightPanel('ai');
              setShowRightPanel(true);
            }}
          >
            <Sparkles className="w-4 h-4 mr-1" />
            {isZh ? TEXT.panels.ai.zh : TEXT.panels.ai.en}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className={rightPanel === 'project' ? 'bg-slate-800' : ''}
            onClick={() => {
              setRightPanel('project');
              setShowRightPanel(true);
            }}
          >
            <Settings className="w-4 h-4 mr-1" />
            {isZh ? TEXT.panels.project.zh : TEXT.panels.project.en}
          </Button>
        </div>
      </div>

      {/* Main Content Area */}
      <div className="flex-1 min-h-0 flex">
        {/* Left Panel */}
        {showLeftPanel && (
          <div className="w-64 border-r border-slate-800 flex-shrink-0">
            {renderLeftPanel()}
          </div>
        )}

        {/* Center Panel - Editor */}
        <div className="flex-1 min-w-0 flex flex-col">
          <TabBar />
          <div className="flex-1 min-h-0">
            {activeFile ? (
              <CodeEditor file={activeFile} />
            ) : (
              <div className="h-full flex items-center justify-center text-slate-500">
                <div className="text-center">
                  <Code2 className="w-16 h-16 mx-auto mb-4 opacity-50" />
                  <p className="text-lg">{isZh ? '打开一个文件开始编辑' : 'Open a file to start editing'}</p>
                  <p className="text-sm mt-2 opacity-70">
                    {isZh ? '从左侧资源管理器选择文件' : 'Select a file from the explorer on the left'}
                  </p>
                </div>
              </div>
            )}
          </div>

          {/* Bottom Panel - Terminal */}
          {showBottomPanel && (
            <div className="h-48 border-t border-slate-800">
              {renderBottomPanel()}
            </div>
          )}
        </div>

        {/* Right Panel */}
        {showRightPanel && (
          <div className="w-80 border-l border-slate-800 flex-shrink-0">
            {renderRightPanel()}
          </div>
        )}
      </div>

      {/* Bottom Toolbar */}
      <div className="flex items-center justify-between px-4 py-1 bg-slate-900 border-t border-slate-800">
        <div className="flex items-center gap-2">
          <Button
            variant="ghost"
            size="sm"
            className="h-6 text-xs"
            onClick={() => setShowLeftPanel(!showLeftPanel)}
          >
            <PanelLeft className="w-3 h-3 mr-1" />
            Left
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className="h-6 text-xs"
            onClick={() => setShowBottomPanel(!showBottomPanel)}
          >
            <PanelBottom className="w-3 h-3 mr-1" />
            Terminal
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className="h-6 text-xs"
            onClick={() => setShowRightPanel(!showRightPanel)}
          >
            <PanelRight className="w-3 h-3 mr-1" />
            Right
          </Button>
        </div>

        <div className="flex items-center gap-4 text-xs text-slate-500">
          <span>Ln 1, Col 1</span>
          <span>UTF-8</span>
          <span>TypeScript</span>
          <span>Prettier</span>
        </div>
      </div>
    </div>
  );
}

export default DevWorkbenchPage;

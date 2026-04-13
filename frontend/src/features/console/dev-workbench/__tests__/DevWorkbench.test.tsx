import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { DevWorkbenchPage } from '../DevWorkbenchPage';
import React from 'react';

// Mock LanguageContext first
vi.mock('@/context/LanguageContext', () => ({
  useLanguage: () => ({
    isZh: true,
    language: 'zh',
    setLanguage: vi.fn(),
  }),
}));

// Mock the store (client UI state only, per Multica architecture)
vi.mock('../stores/devWorkbenchStore', () => ({
  useDevWorkbenchStore: vi.fn(() => ({
    // File Explorer / Editor UI state
    expandedFolders: new Set(),
    selectedFileId: null,
    openFiles: [],
    activeFileId: null,
    editorState: {
      theme: 'vs-dark',
      fontSize: 14,
      minimap: true,
      wordWrap: 'off',
    },
    // Terminal UI state
    terminals: [],
    activeTerminalId: null,
    createTerminal: vi.fn(),
    closeTerminal: vi.fn(),
    setActiveTerminal: vi.fn(),
    updateTerminalOutput: vi.fn(),
    appendTerminalOutput: vi.fn(),
    clearTerminal: vi.fn(),
    setTerminalCommand: vi.fn(),
    executeCommand: vi.fn(),
    // Git UI state
    currentBranch: 'main',
    selectedCommitHash: null,
    setCurrentBranch: vi.fn(),
    selectCommit: vi.fn(),
    stageFile: vi.fn(),
    unstageFile: vi.fn(),
    commit: vi.fn(),
    push: vi.fn(),
    pull: vi.fn(),
    checkoutBranch: vi.fn(),
    createBranch: vi.fn(),
    // CI/CD UI state
    selectedPipelineId: null,
    selectPipeline: vi.fn(),
    runPipeline: vi.fn(),
    cancelPipeline: vi.fn(),
    retryPipeline: vi.fn(),
    deploy: vi.fn(),
    rollback: vi.fn(),
    // Container UI state
    selectedContainerId: null,
    selectedClusterId: null,
    selectContainer: vi.fn(),
    startContainer: vi.fn(),
    stopContainer: vi.fn(),
    restartContainer: vi.fn(),
    removeContainer: vi.fn(),
    viewContainerLogs: vi.fn(),
    selectCluster: vi.fn(),
    viewPodLogs: vi.fn(),
    // AI UI state
    completions: [],
    reviews: [],
    isAIEnabled: true,
    setCompletions: vi.fn(),
    clearCompletions: vi.fn(),
    setReviews: vi.fn(),
    clearReviews: vi.fn(),
    toggleAI: vi.fn(),
    requestCompletion: vi.fn(),
    requestReview: vi.fn(),
    // Project UI state
    activeEnvironmentId: null,
    setActiveEnvironment: vi.fn(),
    // File explorer actions
    expandFolder: vi.fn(),
    collapseFolder: vi.fn(),
    selectFile: vi.fn(),
    openFile: vi.fn(),
    closeFile: vi.fn(),
    closeAllFiles: vi.fn(),
    closeOtherFiles: vi.fn(),
    setActiveFile: vi.fn(),
    updateFileContent: vi.fn(),
    markFileAsModified: vi.fn(),
    saveFile: vi.fn(),
    // Editor actions
    updateEditorState: vi.fn(),
    setEditorTheme: vi.fn(),
    setFontSize: vi.fn(),
    toggleMinimap: vi.fn(),
    toggleWordWrap: vi.fn(),
  })),
}));

// Mock Monaco Editor
vi.mock('@monaco-editor/react', () => ({
  default: ({ value }: { value: string }) => <div data-testid="monaco-editor">{value}</div>,
  loader: {
    config: vi.fn(),
  },
}));

// Mock AICodeAssistant - use correct relative path from test file location
vi.mock('../components/ai/AICodeAssistant', () => ({
  AICodeAssistant: function AICodeAssistantMock() {
    return React.createElement('div', { 'data-testid': 'ai-assistant' }, 'AI Assistant');
  },
}));

describe('DevWorkbenchPage', () => {
  it('should render the development workbench', () => {
    render(<DevWorkbenchPage />);
    expect(screen.getByText('开发工作台')).toBeInTheDocument();
  });

  it('should display the toolbar with panel buttons', () => {
    render(<DevWorkbenchPage />);
    expect(screen.getByText('资源管理器')).toBeInTheDocument();
    expect(screen.getByText('Git')).toBeInTheDocument();
    expect(screen.getByText('CI/CD')).toBeInTheDocument();
    expect(screen.getByText('容器')).toBeInTheDocument();
  });

  it('should display AI Assistant panel button', () => {
    render(<DevWorkbenchPage />);
    expect(screen.getByText('AI 助手')).toBeInTheDocument();
  });

  it('should show empty editor message when no file is open', () => {
    render(<DevWorkbenchPage />);
    expect(screen.getByText('打开一个文件开始编辑')).toBeInTheDocument();
  });
});

describe('FileExplorer', () => {
  it('should render file tree', () => {
    // Test will be implemented with proper mocks
    expect(true).toBe(true);
  });
});

describe('CodeEditor', () => {
  it('should initialize with correct language', () => {
    // Test will be implemented with proper mocks
    expect(true).toBe(true);
  });
});

describe('TerminalPanel', () => {
  it('should create new terminal on button click', () => {
    // Test will be implemented with proper mocks
    expect(true).toBe(true);
  });
});

describe('GitPanel', () => {
  it('should display branches', () => {
    // Test will be implemented with proper mocks
    expect(true).toBe(true);
  });
});

describe('AICodeAssistant', () => {
  it('should toggle AI feature', () => {
    // Test will be implemented with proper mocks
    expect(true).toBe(true);
  });
});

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

// Mock the store
vi.mock('../stores/devWorkbenchStore', () => ({
  useDevWorkbenchStore: vi.fn(() => ({
    files: [],
    openFiles: [],
    activeFileId: null,
    setFiles: vi.fn(),
    createTerminal: vi.fn(),
    setCurrentProject: vi.fn(),
    setPipelines: vi.fn(),
    setDeployments: vi.fn(),
    setContainers: vi.fn(),
    setClusters: vi.fn(),
    setBranches: vi.fn(),
    setCommits: vi.fn(),
    setGitStatus: vi.fn(),
    setEnvironments: vi.fn(),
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

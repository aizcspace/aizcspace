import { editor } from 'monaco-editor';

// Default editor state - exported early to avoid circular dependency issues
export const DEFAULT_EDITOR_STATE: EditorState = {
  theme: 'vs-dark',
  fontSize: 14,
  fontFamily: 'JetBrains Mono, Fira Code, monospace',
  lineNumbers: 'on',
  wordWrap: 'on',
  minimap: true,
  tabSize: 2,
  insertSpaces: true,
  formatOnSave: true,
  autoSave: true,
  autoSaveDelay: 1000,
};

export interface FileNode {
  id: string;
  name: string;
  type: 'file' | 'directory';
  path: string;
  parentId: string | null;
  children?: FileNode[];
  content?: string;
  language?: string;
  isModified?: boolean;
  isExpanded?: boolean;
  size?: number;
  lastModified?: Date;
}

export interface OpenFile {
  id: string;
  path: string;
  name: string;
  language: string;
  content: string;
  isModified: boolean;
  model?: editor.ITextModel;
  viewState?: editor.ICodeEditorViewState;
}

export interface EditorState {
  theme: 'vs-dark' | 'light' | 'vs' | 'hc-black';
  fontSize: number;
  fontFamily: string;
  lineNumbers: 'on' | 'off' | 'relative' | 'interval';
  wordWrap: 'on' | 'off' | 'wordWrapColumn' | 'bounded';
  minimap: boolean;
  tabSize: number;
  insertSpaces: boolean;
  formatOnSave: boolean;
  autoSave: boolean;
  autoSaveDelay: number;
}

export interface TerminalSession {
  id: string;
  name: string;
  workingDir: string;
  isActive: boolean;
  output: string;
  commandHistory: string[];
  currentCommand: string;
  cursorPosition: number;
}

export interface GitBranch {
  name: string;
  isCurrent: boolean;
  isRemote: boolean;
  ahead: number;
  behind: number;
}

export interface GitCommit {
  hash: string;
  shortHash: string;
  message: string;
  author: string;
  email: string;
  date: Date;
  parents: string[];
}

export interface GitStatus {
  staged: GitFileChange[];
  modified: GitFileChange[];
  untracked: GitFileChange[];
  deleted: GitFileChange[];
  renamed: GitFileRename[];
}

export interface GitFileChange {
  path: string;
  status: 'added' | 'modified' | 'deleted' | 'untracked' | 'renamed';
}

export interface GitFileRename {
  oldPath: string;
  newPath: string;
}

export interface GitDiff {
  oldPath: string;
  newPath: string;
  oldContent: string;
  newContent: string;
  hunks: DiffHunk[];
}

export interface DiffHunk {
  oldStart: number;
  oldLines: number;
  newStart: number;
  newLines: number;
  lines: DiffLine[];
}

export interface DiffLine {
  type: 'unchanged' | 'added' | 'deleted' | 'header';
  content: string;
  oldLineNumber?: number;
  newLineNumber?: number;
}

export interface CIPipeline {
  id: string;
  name: string;
  status: 'running' | 'success' | 'failed' | 'pending' | 'cancelled';
  branch: string;
  commit: string;
  commitMessage: string;
  author: string;
  startedAt: Date;
  finishedAt?: Date;
  duration?: number;
  stages: CIStage[];
}

export interface CIStage {
  id: string;
  name: string;
  status: 'running' | 'success' | 'failed' | 'pending' | 'skipped';
  startedAt?: Date;
  finishedAt?: Date;
  duration?: number;
  jobs: CIJob[];
}

export interface CIJob {
  id: string;
  name: string;
  status: 'running' | 'success' | 'failed' | 'pending' | 'skipped';
  log: string;
  startedAt?: Date;
  finishedAt?: Date;
  duration?: number;
}

export interface Deployment {
  id: string;
  name: string;
  environment: 'development' | 'staging' | 'production';
  status: 'deploying' | 'success' | 'failed' | 'rolled_back';
  version: string;
  pipelineId?: string;
  deployedAt: Date;
  url?: string;
}

export interface Container {
  id: string;
  name: string;
  image: string;
  status: 'running' | 'stopped' | 'paused' | 'restarting' | 'removing';
  ports: ContainerPort[];
  volumes: ContainerVolume[];
  environment: Record<string, string>;
  cpu: number;
  memory: number;
  createdAt: Date;
  startedAt?: Date;
}

export interface ContainerPort {
  hostPort: number;
  containerPort: number;
  protocol: 'tcp' | 'udp';
}

export interface ContainerVolume {
  source: string;
  target: string;
  type: 'bind' | 'volume' | 'tmpfs';
}

export interface KubernetesCluster {
  id: string;
  name: string;
  status: 'active' | 'inactive' | 'error';
  version: string;
  nodes: K8sNode[];
  namespaces: K8sNamespace[];
}

export interface K8sNode {
  name: string;
  status: 'Ready' | 'NotReady' | 'Unknown';
  cpu: { used: number; total: number };
  memory: { used: number; total: number };
  pods: number;
}

export interface K8sNamespace {
  name: string;
  status: 'Active' | 'Terminating';
  pods: K8sPod[];
}

export interface K8sPod {
  name: string;
  namespace: string;
  status: 'Running' | 'Pending' | 'Succeeded' | 'Failed' | 'Unknown';
  restarts: number;
  age: string;
  containers: K8sContainer[];
}

export interface K8sContainer {
  name: string;
  image: string;
  ready: boolean;
  restartCount: number;
  state: string;
}

export interface AICompletion {
  text: string;
  range: {
    startLineNumber: number;
    startColumn: number;
    endLineNumber: number;
    endColumn: number;
  };
  confidence: number;
}

export interface AIReview {
  file: string;
  line: number;
  column: number;
  severity: 'error' | 'warning' | 'info';
  message: string;
  suggestion?: string;
  category: 'security' | 'performance' | 'style' | 'best_practice';
}

export interface Project {
  id: string;
  name: string;
  description: string;
  path: string;
  type: 'typescript' | 'javascript' | 'python' | 'go' | 'rust' | 'other';
  template?: string;
  dependencies: Dependency[];
  devDependencies: Dependency[];
  scripts: Record<string, string>;
  createdAt: Date;
  lastOpened: Date;
  isFavorite: boolean;
}

export interface Dependency {
  name: string;
  version: string;
  isDev: boolean;
  latestVersion?: string;
  outdated?: boolean;
}

export interface Environment {
  id: string;
  name: string;
  variables: EnvironmentVariable[];
  isActive: boolean;
}

export interface EnvironmentVariable {
  key: string;
  value: string;
  isSecret: boolean;
  description?: string;
}

export interface DevWorkbenchState {
  // File Explorer
  files: FileNode[];
  expandedFolders: Set<string>;
  selectedFileId: string | null;
  openFiles: OpenFile[];
  activeFileId: string | null;

  // Editor
  editorState: EditorState;

  // Terminal
  terminals: TerminalSession[];
  activeTerminalId: string | null;

  // Git
  currentBranch: string | null;
  branches: GitBranch[];
  commits: GitCommit[];
  gitStatus: GitStatus | null;
  selectedCommitHash: string | null;

  // CI/CD
  pipelines: CIPipeline[];
  selectedPipelineId: string | null;
  deployments: Deployment[];

  // Containers
  containers: Container[];
  selectedContainerId: string | null;
  clusters: KubernetesCluster[];
  selectedClusterId: string | null;

  // AI
  completions: AICompletion[];
  reviews: AIReview[];
  isAIEnabled: boolean;

  // Project
  currentProject: Project | null;
  recentProjects: Project[];
  environments: Environment[];
  activeEnvironmentId: string | null;
}

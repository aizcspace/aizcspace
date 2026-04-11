import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';
import type {
  DevWorkbenchState,
  FileNode,
  OpenFile,
  EditorState,
  TerminalSession,
  GitBranch,
  GitCommit,
  GitStatus,
  CIPipeline,
  Deployment,
  Container,
  KubernetesCluster,
  AICompletion,
  AIReview,
  Project,
  Environment,
} from '../types';
import { DEFAULT_EDITOR_STATE } from '../types';

interface DevWorkbenchActions {
  // File Explorer Actions
  setFiles: (files: FileNode[]) => void;
  expandFolder: (folderId: string) => void;
  collapseFolder: (folderId: string) => void;
  selectFile: (fileId: string | null) => void;
  openFile: (file: OpenFile) => void;
  closeFile: (fileId: string) => void;
  closeAllFiles: () => void;
  closeOtherFiles: (fileId: string) => void;
  setActiveFile: (fileId: string) => void;
  updateFileContent: (fileId: string, content: string) => void;
  markFileAsModified: (fileId: string, isModified: boolean) => void;
  saveFile: (fileId: string) => void;

  // Editor Actions
  updateEditorState: (state: Partial<EditorState>) => void;
  setEditorTheme: (theme: EditorState['theme']) => void;
  setFontSize: (size: number) => void;
  toggleMinimap: () => void;
  toggleWordWrap: () => void;

  // Terminal Actions
  createTerminal: (name?: string, workingDir?: string) => string;
  closeTerminal: (terminalId: string) => void;
  setActiveTerminal: (terminalId: string) => void;
  updateTerminalOutput: (terminalId: string, output: string) => void;
  appendTerminalOutput: (terminalId: string, output: string) => void;
  clearTerminal: (terminalId: string) => void;
  setTerminalCommand: (terminalId: string, command: string) => void;
  executeCommand: (terminalId: string, command: string) => void;

  // Git Actions
  setCurrentBranch: (branch: string) => void;
  setBranches: (branches: GitBranch[]) => void;
  setCommits: (commits: GitCommit[]) => void;
  setGitStatus: (status: GitStatus) => void;
  selectCommit: (hash: string | null) => void;
  stageFile: (path: string) => void;
  unstageFile: (path: string) => void;
  commit: (message: string) => void;
  push: () => void;
  pull: () => void;
  checkoutBranch: (branchName: string) => void;
  createBranch: (branchName: string) => void;

  // CI/CD Actions
  setPipelines: (pipelines: CIPipeline[]) => void;
  selectPipeline: (pipelineId: string | null) => void;
  runPipeline: (pipelineId: string) => void;
  cancelPipeline: (pipelineId: string) => void;
  retryPipeline: (pipelineId: string) => void;
  setDeployments: (deployments: Deployment[]) => void;
  deploy: (deploymentId: string) => void;
  rollback: (deploymentId: string) => void;

  // Container Actions
  setContainers: (containers: Container[]) => void;
  selectContainer: (containerId: string | null) => void;
  startContainer: (containerId: string) => void;
  stopContainer: (containerId: string) => void;
  restartContainer: (containerId: string) => void;
  removeContainer: (containerId: string) => void;
  viewContainerLogs: (containerId: string) => void;
  setClusters: (clusters: KubernetesCluster[]) => void;
  selectCluster: (clusterId: string | null) => void;
  viewPodLogs: (clusterId: string, namespace: string, podName: string) => void;

  // AI Actions
  setCompletions: (completions: AICompletion[]) => void;
  clearCompletions: () => void;
  setReviews: (reviews: AIReview[]) => void;
  clearReviews: () => void;
  toggleAI: () => void;
  requestCompletion: (fileId: string, position: { line: number; column: number }) => void;
  requestReview: (fileId: string) => void;

  // Project Actions
  setCurrentProject: (project: Project | null) => void;
  setRecentProjects: (projects: Project[]) => void;
  addRecentProject: (project: Project) => void;
  removeRecentProject: (projectId: string) => void;
  createProject: (name: string, type: Project['type'], template?: string) => void;
  openProject: (projectId: string) => void;
  closeProject: () => void;
  setEnvironments: (environments: Environment[]) => void;
  setActiveEnvironment: (environmentId: string) => void;
  addEnvironmentVariable: (environmentId: string, key: string, value: string, isSecret?: boolean) => void;
  removeEnvironmentVariable: (environmentId: string, key: string) => void;
}

const initialState: DevWorkbenchState = {
  files: [],
  expandedFolders: new Set(),
  selectedFileId: null,
  openFiles: [],
  activeFileId: null,
  editorState: DEFAULT_EDITOR_STATE,
  terminals: [],
  activeTerminalId: null,
  currentBranch: null,
  branches: [],
  commits: [],
  gitStatus: null,
  selectedCommitHash: null,
  pipelines: [],
  selectedPipelineId: null,
  deployments: [],
  containers: [],
  selectedContainerId: null,
  clusters: [],
  selectedClusterId: null,
  completions: [],
  reviews: [],
  isAIEnabled: true,
  currentProject: null,
  recentProjects: [],
  environments: [],
  activeEnvironmentId: null,
};

export const useDevWorkbenchStore = create<DevWorkbenchState & DevWorkbenchActions>()(
  devtools(
    persist(
      (set, get) => ({
        ...initialState,

        // File Explorer Actions
        setFiles: (files) => set({ files }, false, 'setFiles'),
        expandFolder: (folderId) => set(
          (state) => ({
            expandedFolders: new Set([...state.expandedFolders, folderId]),
          }),
          false,
          'expandFolder'
        ),
        collapseFolder: (folderId) => set(
          (state) => {
            const newExpanded = new Set(state.expandedFolders);
            newExpanded.delete(folderId);
            return { expandedFolders: newExpanded };
          },
          false,
          'collapseFolder'
        ),
        selectFile: (fileId) => set({ selectedFileId: fileId }, false, 'selectFile'),
        openFile: (file) => set(
          (state) => {
            const exists = state.openFiles.find((f) => f.id === file.id);
            if (exists) {
              return { activeFileId: file.id };
            }
            return {
              openFiles: [...state.openFiles, file],
              activeFileId: file.id,
            };
          },
          false,
          'openFile'
        ),
        closeFile: (fileId) => set(
          (state) => {
            const newOpenFiles = state.openFiles.filter((f) => f.id !== fileId);
            let newActiveFileId = state.activeFileId;
            if (state.activeFileId === fileId) {
              newActiveFileId = newOpenFiles.length > 0 ? newOpenFiles[newOpenFiles.length - 1].id : null;
            }
            return {
              openFiles: newOpenFiles,
              activeFileId: newActiveFileId,
            };
          },
          false,
          'closeFile'
        ),
        closeAllFiles: () => set({ openFiles: [], activeFileId: null }, false, 'closeAllFiles'),
        closeOtherFiles: (fileId) => set(
          (state) => ({
            openFiles: state.openFiles.filter((f) => f.id === fileId),
            activeFileId: fileId,
          }),
          false,
          'closeOtherFiles'
        ),
        setActiveFile: (fileId) => set({ activeFileId: fileId }, false, 'setActiveFile'),
        updateFileContent: (fileId, content) => set(
          (state) => ({
            openFiles: state.openFiles.map((f) =>
              f.id === fileId ? { ...f, content, isModified: true } : f
            ),
          }),
          false,
          'updateFileContent'
        ),
        markFileAsModified: (fileId, isModified) => set(
          (state) => ({
            openFiles: state.openFiles.map((f) =>
              f.id === fileId ? { ...f, isModified } : f
            ),
          }),
          false,
          'markFileAsModified'
        ),
        saveFile: (fileId) => {
          const state = get();
          const file = state.openFiles.find((f) => f.id === fileId);
          if (file) {
            // In real implementation, this would call an API to save the file
            console.log('Saving file:', file.path, file.content);
            get().markFileAsModified(fileId, false);
          }
        },

        // Editor Actions
        updateEditorState: (newState) => set(
          (state) => ({
            editorState: { ...state.editorState, ...newState },
          }),
          false,
          'updateEditorState'
        ),
        setEditorTheme: (theme) => set(
          (state) => ({
            editorState: { ...state.editorState, theme },
          }),
          false,
          'setEditorTheme'
        ),
        setFontSize: (size) => set(
          (state) => ({
            editorState: { ...state.editorState, fontSize: size },
          }),
          false,
          'setFontSize'
        ),
        toggleMinimap: () => set(
          (state) => ({
            editorState: { ...state.editorState, minimap: !state.editorState.minimap },
          }),
          false,
          'toggleMinimap'
        ),
        toggleWordWrap: () => set(
          (state) => ({
            editorState: {
              ...state.editorState,
              wordWrap: state.editorState.wordWrap === 'on' ? 'off' : 'on',
            },
          }),
          false,
          'toggleWordWrap'
        ),

        // Terminal Actions
        createTerminal: (name, workingDir = '~') => {
          const id = `terminal-${Date.now()}`;
          const terminal: TerminalSession = {
            id,
            name: name || `Terminal ${get().terminals.length + 1}`,
            workingDir,
            isActive: true,
            output: '',
            commandHistory: [],
            currentCommand: '',
            cursorPosition: 0,
          };
          set(
            (state) => ({
              terminals: [...state.terminals, terminal],
              activeTerminalId: id,
            }),
            false,
            'createTerminal'
          );
          return id;
        },
        closeTerminal: (terminalId) => set(
          (state) => {
            const newTerminals = state.terminals.filter((t) => t.id !== terminalId);
            let newActiveTerminalId = state.activeTerminalId;
            if (state.activeTerminalId === terminalId) {
              newActiveTerminalId = newTerminals.length > 0 ? newTerminals[newTerminals.length - 1].id : null;
            }
            return {
              terminals: newTerminals,
              activeTerminalId: newActiveTerminalId,
            };
          },
          false,
          'closeTerminal'
        ),
        setActiveTerminal: (terminalId) => set({ activeTerminalId: terminalId }, false, 'setActiveTerminal'),
        updateTerminalOutput: (terminalId, output) => set(
          (state) => ({
            terminals: state.terminals.map((t) =>
              t.id === terminalId ? { ...t, output } : t
            ),
          }),
          false,
          'updateTerminalOutput'
        ),
        appendTerminalOutput: (terminalId, output) => set(
          (state) => ({
            terminals: state.terminals.map((t) =>
              t.id === terminalId ? { ...t, output: t.output + output } : t
            ),
          }),
          false,
          'appendTerminalOutput'
        ),
        clearTerminal: (terminalId) => set(
          (state) => ({
            terminals: state.terminals.map((t) =>
              t.id === terminalId ? { ...t, output: '' } : t
            ),
          }),
          false,
          'clearTerminal'
        ),
        setTerminalCommand: (terminalId, command) => set(
          (state) => ({
            terminals: state.terminals.map((t) =>
              t.id === terminalId ? { ...t, currentCommand: command } : t
            ),
          }),
          false,
          'setTerminalCommand'
        ),
        executeCommand: (terminalId, command) => {
          const state = get();
          const terminal = state.terminals.find((t) => t.id === terminalId);
          if (terminal) {
            // In real implementation, this would send the command to a WebSocket
            console.log('Executing command:', command);
            set(
              (state) => ({
                terminals: state.terminals.map((t) =>
                  t.id === terminalId
                    ? {
                        ...t,
                        commandHistory: [...t.commandHistory, command],
                        currentCommand: '',
                        output: t.output + `\n$ ${command}\n`,
                      }
                    : t
                ),
              }),
              false,
              'executeCommand'
            );
          }
        },

        // Git Actions
        setCurrentBranch: (branch) => set({ currentBranch: branch }, false, 'setCurrentBranch'),
        setBranches: (branches) => set({ branches }, false, 'setBranches'),
        setCommits: (commits) => set({ commits }, false, 'setCommits'),
        setGitStatus: (status) => set({ gitStatus: status }, false, 'setGitStatus'),
        selectCommit: (hash) => set({ selectedCommitHash: hash }, false, 'selectCommit'),
        stageFile: (path) => {
          console.log('Staging file:', path);
        },
        unstageFile: (path) => {
          console.log('Unstaging file:', path);
        },
        commit: (message) => {
          console.log('Committing with message:', message);
        },
        push: () => {
          console.log('Pushing to remote');
        },
        pull: () => {
          console.log('Pulling from remote');
        },
        checkoutBranch: (branchName) => {
          console.log('Checking out branch:', branchName);
        },
        createBranch: (branchName) => {
          console.log('Creating branch:', branchName);
        },

        // CI/CD Actions
        setPipelines: (pipelines) => set({ pipelines }, false, 'setPipelines'),
        selectPipeline: (pipelineId) => set({ selectedPipelineId: pipelineId }, false, 'selectPipeline'),
        runPipeline: (pipelineId) => {
          console.log('Running pipeline:', pipelineId);
        },
        cancelPipeline: (pipelineId) => {
          console.log('Cancelling pipeline:', pipelineId);
        },
        retryPipeline: (pipelineId) => {
          console.log('Retrying pipeline:', pipelineId);
        },
        setDeployments: (deployments) => set({ deployments }, false, 'setDeployments'),
        deploy: (deploymentId) => {
          console.log('Deploying:', deploymentId);
        },
        rollback: (deploymentId) => {
          console.log('Rolling back:', deploymentId);
        },

        // Container Actions
        setContainers: (containers) => set({ containers }, false, 'setContainers'),
        selectContainer: (containerId) => set({ selectedContainerId: containerId }, false, 'selectContainer'),
        startContainer: (containerId) => {
          console.log('Starting container:', containerId);
        },
        stopContainer: (containerId) => {
          console.log('Stopping container:', containerId);
        },
        restartContainer: (containerId) => {
          console.log('Restarting container:', containerId);
        },
        removeContainer: (containerId) => {
          console.log('Removing container:', containerId);
        },
        viewContainerLogs: (containerId) => {
          console.log('Viewing container logs:', containerId);
        },
        setClusters: (clusters) => set({ clusters }, false, 'setClusters'),
        selectCluster: (clusterId) => set({ selectedClusterId: clusterId }, false, 'selectCluster'),
        viewPodLogs: (clusterId, namespace, podName) => {
          console.log('Viewing pod logs:', clusterId, namespace, podName);
        },

        // AI Actions
        setCompletions: (completions) => set({ completions }, false, 'setCompletions'),
        clearCompletions: () => set({ completions: [] }, false, 'clearCompletions'),
        setReviews: (reviews) => set({ reviews }, false, 'setReviews'),
        clearReviews: () => set({ reviews: [] }, false, 'clearReviews'),
        toggleAI: () => set((state) => ({ isAIEnabled: !state.isAIEnabled }), false, 'toggleAI'),
        requestCompletion: (fileId, position) => {
          console.log('Requesting completion for:', fileId, position);
        },
        requestReview: (fileId) => {
          console.log('Requesting review for:', fileId);
        },

        // Project Actions
        setCurrentProject: (project) => set({ currentProject: project }, false, 'setCurrentProject'),
        setRecentProjects: (projects) => set({ recentProjects: projects }, false, 'setRecentProjects'),
        addRecentProject: (project) => set(
          (state) => ({
            recentProjects: [project, ...state.recentProjects.filter((p) => p.id !== project.id)].slice(0, 10),
          }),
          false,
          'addRecentProject'
        ),
        removeRecentProject: (projectId) => set(
          (state) => ({
            recentProjects: state.recentProjects.filter((p) => p.id !== projectId),
          }),
          false,
          'removeRecentProject'
        ),
        createProject: (name, type, template) => {
          console.log('Creating project:', name, type, template);
        },
        openProject: (projectId) => {
          console.log('Opening project:', projectId);
        },
        closeProject: () => set({ currentProject: null }, false, 'closeProject'),
        setEnvironments: (environments) => set({ environments }, false, 'setEnvironments'),
        setActiveEnvironment: (environmentId) => set({ activeEnvironmentId: environmentId }, false, 'setActiveEnvironment'),
        addEnvironmentVariable: (environmentId, key, value, isSecret = false) => {
          console.log('Adding environment variable:', environmentId, key, isSecret);
        },
        removeEnvironmentVariable: (environmentId, key) => {
          console.log('Removing environment variable:', environmentId, key);
        },
      }),
      {
        name: 'dev-workbench-storage',
        partialize: (state) => ({
          editorState: state.editorState,
          recentProjects: state.recentProjects,
          isAIEnabled: state.isAIEnabled,
        }),
      }
    ),
    { name: 'DevWorkbenchStore' }
  )
);

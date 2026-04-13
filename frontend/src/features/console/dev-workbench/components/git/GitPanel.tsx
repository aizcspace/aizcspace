import { useState } from 'react';
import {
  GitBranch,
  GitCommit as GitCommitIcon,
  GitCompare,
  GitPullRequest,
  GitMerge,
  Plus,
  Check,
  X,
  RefreshCw,
  MoreHorizontal,
  ChevronRight,
  ChevronDown,
  FileText,
  FilePlus,
  FileMinus,
  FileEdit,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useDevWorkbenchStore } from '../../stores/devWorkbenchStore';
import type { GitBranch as GitBranchType, GitCommit as GitCommitType, GitStatus, GitFileChange } from '../../types';

// Mock git data (will be replaced by TanStack Query hooks later)
const mockBranches: GitBranchType[] = [
  { name: 'main', isCurrent: true, isRemote: false, ahead: 0, behind: 0 },
  { name: 'develop', isCurrent: false, isRemote: false, ahead: 2, behind: 1 },
  { name: 'feature/auth', isCurrent: false, isRemote: true, ahead: 5, behind: 0 },
];

const mockCommits: GitCommitType[] = [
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
];

const mockGitStatus: GitStatus = {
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
};

export function GitPanel() {
  const [commitMessage, setCommitMessage] = useState('');
  const [selectedFiles, setSelectedFiles] = useState<Set<string>>(new Set());
  const [expandedSections, setExpandedSections] = useState<Set<string>>(new Set(['staged', 'modified']));
  const [branches] = useState<GitBranchType[]>(mockBranches);
  const [commits] = useState<GitCommitType[]>(mockCommits);
  const [gitStatus] = useState<GitStatus>(mockGitStatus);

  const {
    currentBranch,
    stageFile,
    unstageFile,
    commit,
    push,
    pull,
    checkoutBranch,
    createBranch,
  } = useDevWorkbenchStore();

  const toggleSection = (section: string) => {
    setExpandedSections((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(section)) {
        newSet.delete(section);
      } else {
        newSet.add(section);
      }
      return newSet;
    });
  };

  const toggleFileSelection = (path: string) => {
    setSelectedFiles((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(path)) {
        newSet.delete(path);
      } else {
        newSet.add(path);
      }
      return newSet;
    });
  };

  const handleStageAll = () => {
    gitStatus?.modified.forEach((file) => stageFile(file.path));
    gitStatus?.untracked.forEach((file) => stageFile(file.path));
  };

  const handleUnstageAll = () => {
    gitStatus?.staged.forEach((file) => unstageFile(file.path));
  };

  const handleCommit = () => {
    if (commitMessage.trim()) {
      commit(commitMessage);
      setCommitMessage('');
    }
  };

  const getFileIcon = (status: string) => {
    switch (status) {
      case 'added':
        return <FilePlus className="w-4 h-4 text-green-400" />;
      case 'deleted':
        return <FileMinus className="w-4 h-4 text-red-400" />;
      case 'modified':
        return <FileEdit className="w-4 h-4 text-yellow-400" />;
      default:
        return <FileText className="w-4 h-4 text-slate-400" />;
    }
  };

  const getStatusBadge = (status: string) => {
    const styles: Record<string, string> = {
      added: 'bg-green-500/20 text-green-400 border-green-500/30',
      modified: 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
      deleted: 'bg-red-500/20 text-red-400 border-red-500/30',
      untracked: 'bg-slate-500/20 text-slate-400 border-slate-500/30',
      renamed: 'bg-blue-500/20 text-blue-400 border-blue-500/30',
    };
    return (
      <Badge variant="outline" className={`text-xs ${styles[status] || styles.untracked}`}>
        {status}
      </Badge>
    );
  };

  const FileList = ({ files, isStaged }: { files: GitFileChange[]; isStaged: boolean }) => (
    <div className="space-y-1">
      {files.map((file) => (
        <div
          key={file.path}
          className={`flex items-center gap-2 p-2 rounded-lg cursor-pointer transition-colors ${
            selectedFiles.has(file.path)
              ? 'bg-blue-500/20 border border-blue-500/30'
              : 'hover:bg-slate-800/50'
          }`}
          onClick={() => toggleFileSelection(file.path)}
        >
          <Button
            variant="ghost"
            size="sm"
            className="h-6 w-6 p-0"
            onClick={(e) => {
              e.stopPropagation();
              isStaged ? unstageFile(file.path) : stageFile(file.path);
            }}
          >
            {isStaged ? (
              <X className="w-3 h-3" />
            ) : (
              <Plus className="w-3 h-3" />
            )}
          </Button>
          {getFileIcon(file.status)}
          <span className="flex-1 text-sm text-slate-300 truncate">{file.path}</span>
          {getStatusBadge(file.status)}
        </div>
      ))}
    </div>
  );

  return (
    <div className="h-full flex flex-col bg-slate-900 border-l border-slate-800">
      <Tabs defaultValue="changes" className="flex-1 flex flex-col">
        <TabsList className="w-full justify-start rounded-none border-b border-slate-800 bg-slate-900/50 p-0 h-10">
          <TabsTrigger value="changes" className="rounded-none data-[state=active]:bg-slate-800">
            Changes
          </TabsTrigger>
          <TabsTrigger value="commits" className="rounded-none data-[state=active]:bg-slate-800">
            Commits
          </TabsTrigger>
          <TabsTrigger value="branches" className="rounded-none data-[state=active]:bg-slate-800">
            Branches
          </TabsTrigger>
        </TabsList>

        <TabsContent value="changes" className="flex-1 flex flex-col m-0 p-0">
          {/* Branch Info */}
          <div className="flex items-center gap-2 p-3 border-b border-slate-800">
            <GitBranch className="w-4 h-4 text-blue-400" />
            <span className="text-sm font-medium text-slate-200">{currentBranch || 'main'}</span>
            <div className="flex-1" />
            <Button variant="ghost" size="sm" onClick={pull}>
              <RefreshCw className="w-4 h-4 mr-1" />
              Pull
            </Button>
            <Button variant="ghost" size="sm" onClick={push}>
              <GitPullRequest className="w-4 h-4 mr-1" />
              Push
            </Button>
          </div>

          <ScrollArea className="flex-1">
            {/* Staged Changes */}
            {gitStatus && gitStatus.staged.length > 0 && (
              <div className="border-b border-slate-800">
                <button
                  className="w-full flex items-center gap-2 p-3 hover:bg-slate-800/50"
                  onClick={() => toggleSection('staged')}
                >
                  {expandedSections.has('staged') ? (
                    <ChevronDown className="w-4 h-4" />
                  ) : (
                    <ChevronRight className="w-4 h-4" />
                  )}
                  <span className="text-sm font-medium">Staged Changes</span>
                  <Badge variant="secondary" className="ml-2">
                    {gitStatus.staged.length}
                  </Badge>
                  <div className="flex-1" />
                  <Button variant="ghost" size="sm" className="h-6" onClick={handleUnstageAll}>
                    Unstage All
                  </Button>
                </button>
                {expandedSections.has('staged') && (
                  <div className="px-3 pb-3">
                    <FileList files={gitStatus.staged} isStaged />
                  </div>
                )}
              </div>
            )}

            {/* Modified Changes */}
            {gitStatus && (gitStatus.modified.length > 0 || gitStatus.untracked.length > 0) && (
              <div className="border-b border-slate-800">
                <button
                  className="w-full flex items-center gap-2 p-3 hover:bg-slate-800/50"
                  onClick={() => toggleSection('modified')}
                >
                  {expandedSections.has('modified') ? (
                    <ChevronDown className="w-4 h-4" />
                  ) : (
                    <ChevronRight className="w-4 h-4" />
                  )}
                  <span className="text-sm font-medium">Changes</span>
                  <Badge variant="secondary" className="ml-2">
                    {gitStatus.modified.length + gitStatus.untracked.length}
                  </Badge>
                  <div className="flex-1" />
                  <Button variant="ghost" size="sm" className="h-6" onClick={handleStageAll}>
                    Stage All
                  </Button>
                </button>
                {expandedSections.has('modified') && (
                  <div className="px-3 pb-3 space-y-1">
                    <FileList files={[...gitStatus.modified, ...gitStatus.untracked]} isStaged={false} />
                  </div>
                )}
              </div>
            )}

            {/* Commit Message */}
            <div className="p-3 space-y-3">
              <Input
                placeholder="Commit message..."
                value={commitMessage}
                onChange={(e) => setCommitMessage(e.target.value)}
                className="bg-slate-800 border-slate-700"
              />
              <Button
                className="w-full"
                disabled={!commitMessage.trim() || !gitStatus || gitStatus.staged.length === 0}
                onClick={handleCommit}
              >
                <GitCommitIcon className="w-4 h-4 mr-2" />
                Commit
              </Button>
            </div>
          </ScrollArea>
        </TabsContent>

        <TabsContent value="commits" className="flex-1 m-0 p-0">
          <ScrollArea className="h-full">
            <div className="p-3 space-y-2">
              {commits.map((commit) => (
                <div
                  key={commit.hash}
                  className="p-3 rounded-lg bg-slate-800/50 hover:bg-slate-800 cursor-pointer"
                >
                  <div className="flex items-start gap-2">
                    <GitCommitIcon className="w-4 h-4 text-blue-400 mt-0.5" />
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium text-slate-200 truncate">
                        {commit.message}
                      </p>
                      <div className="flex items-center gap-2 mt-1 text-xs text-slate-500">
                        <span className="font-mono">{commit.shortHash}</span>
                        <span>•</span>
                        <span>{commit.author}</span>
                        <span>•</span>
                        <span>{new Date(commit.date).toLocaleDateString()}</span>
                      </div>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </ScrollArea>
        </TabsContent>

        <TabsContent value="branches" className="flex-1 m-0 p-0">
          <ScrollArea className="h-full">
            <div className="p-3 space-y-2">
              {branches.map((branch) => (
                <div
                  key={branch.name}
                  className={`flex items-center gap-2 p-3 rounded-lg cursor-pointer ${
                    branch.isCurrent
                      ? 'bg-blue-500/20 border border-blue-500/30'
                      : 'hover:bg-slate-800/50'
                  }`}
                  onClick={() => checkoutBranch(branch.name)}
                >
                  <GitBranch className="w-4 h-4 text-slate-400" />
                  <span className="flex-1 text-sm text-slate-200">{branch.name}</span>
                  {branch.isCurrent && (
                    <Badge variant="outline" className="text-xs">
                      Current
                    </Badge>
                  )}
                  {branch.ahead > 0 && (
                    <Badge variant="outline" className="text-xs text-green-400">
                      ↑{branch.ahead}
                    </Badge>
                  )}
                  {branch.behind > 0 && (
                    <Badge variant="outline" className="text-xs text-red-400">
                      ↓{branch.behind}
                    </Badge>
                  )}
                </div>
              ))}
            </div>
          </ScrollArea>
        </TabsContent>
      </Tabs>
    </div>
  );
}

export default GitPanel;

import { useState, useCallback } from 'react';
import {
  ChevronRight,
  ChevronDown,
  Folder,
  FolderOpen,
  File,
  FileCode,
  FileJson,
  FileText,
  MoreHorizontal,
  Plus,
  Trash2,
  Edit,
  Copy,
  Search,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useDevWorkbenchStore } from '../../stores/devWorkbenchStore';
import type { FileNode } from '../../types';

interface FileExplorerProps {
  files: FileNode[];
  onFileSelect?: (file: FileNode) => void;
}

export function FileExplorer({ files, onFileSelect }: FileExplorerProps) {
  const [searchQuery, setSearchQuery] = useState('');
  const {
    expandedFolders,
    selectedFileId,
    expandFolder,
    collapseFolder,
    selectFile,
    openFile,
  } = useDevWorkbenchStore();

  const getFileIcon = useCallback((node: FileNode) => {
    if (node.type === 'directory') {
      return expandedFolders.has(node.id) ? (
        <FolderOpen className="w-4 h-4 text-blue-400" />
      ) : (
        <Folder className="w-4 h-4 text-blue-400" />
      );
    }

    const ext = node.name.split('.').pop()?.toLowerCase();
    switch (ext) {
      case 'ts':
      case 'tsx':
      case 'js':
      case 'jsx':
        return <FileCode className="w-4 h-4 text-yellow-400" />;
      case 'json':
        return <FileJson className="w-4 h-4 text-green-400" />;
      case 'md':
      case 'txt':
        return <FileText className="w-4 h-4 text-slate-400" />;
      default:
        return <File className="w-4 h-4 text-slate-400" />;
    }
  }, [expandedFolders]);

  const handleToggleFolder = useCallback((node: FileNode) => {
    if (node.type === 'directory') {
      if (expandedFolders.has(node.id)) {
        collapseFolder(node.id);
      } else {
        expandFolder(node.id);
      }
    }
  }, [expandedFolders, expandFolder, collapseFolder]);

  const handleFileClick = useCallback((node: FileNode) => {
    selectFile(node.id);
    if (node.type === 'file') {
      openFile({
        id: node.id,
        path: node.path,
        name: node.name,
        language: node.language || 'plaintext',
        content: node.content || '',
        isModified: false,
      });
      onFileSelect?.(node);
    } else {
      handleToggleFolder(node);
    }
  }, [selectFile, openFile, handleToggleFolder, onFileSelect]);

  const renderNode = (node: FileNode, depth: number = 0): JSX.Element => {
    const isExpanded = expandedFolders.has(node.id);
    const isSelected = selectedFileId === node.id;
    const paddingLeft = depth * 12 + 8;

    // Filter based on search query
    if (searchQuery && !node.name.toLowerCase().includes(searchQuery.toLowerCase())) {
      // If directory, check children
      if (node.type === 'directory' && node.children) {
        const hasMatchingChild = node.children.some(child =>
          child.name.toLowerCase().includes(searchQuery.toLowerCase())
        );
        if (!hasMatchingChild) return null as unknown as JSX.Element;
      } else {
        return null as unknown as JSX.Element;
      }
    }

    return (
      <div key={node.id}>
        <div
          className={`flex items-center gap-1 py-1 pr-2 cursor-pointer transition-colors ${
            isSelected ? 'bg-blue-500/20' : 'hover:bg-slate-800/50'
          }`}
          style={{ paddingLeft }}
          onClick={() => handleFileClick(node)}
        >
          {node.type === 'directory' && (
            <span className="w-4 h-4 flex items-center justify-center">
              {isExpanded ? (
                <ChevronDown className="w-3 h-3 text-slate-500" />
              ) : (
                <ChevronRight className="w-3 h-3 text-slate-500" />
              )}
            </span>
          )}
          {node.type === 'file' && <span className="w-4" />}
          {getFileIcon(node)}
          <span className={`flex-1 text-sm truncate ${isSelected ? 'text-blue-400' : 'text-slate-300'}`}>
            {node.name}
          </span>
          {node.isModified && <span className="w-2 h-2 rounded-full bg-blue-400" />}
          <DropdownMenu>
            <DropdownMenuTrigger asChild onClick={(e) => e.stopPropagation()}>
              <Button variant="ghost" size="sm" className="h-5 w-5 p-0 opacity-0 group-hover:opacity-100">
                <MoreHorizontal className="w-3 h-3" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem>
                <Edit className="w-4 h-4 mr-2" />
                Rename
              </DropdownMenuItem>
              <DropdownMenuItem>
                <Copy className="w-4 h-4 mr-2" />
                Duplicate
              </DropdownMenuItem>
              <DropdownMenuItem className="text-red-400">
                <Trash2 className="w-4 h-4 mr-2" />
                Delete
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
        {node.type === 'directory' && isExpanded && node.children && (
          <div>
            {node.children.map((child) => renderNode(child, depth + 1))}
          </div>
        )}
      </div>
    );
  };

  return (
    <div className="h-full flex flex-col bg-slate-900 border-r border-slate-800">
      <div className="flex items-center justify-between p-3 border-b border-slate-800">
        <span className="font-medium text-slate-200">Explorer</span>
        <div className="flex items-center gap-1">
          <Button variant="ghost" size="sm" className="h-7 w-7 p-0">
            <Plus className="w-4 h-4" />
          </Button>
          <Button variant="ghost" size="sm" className="h-7 w-7 p-0">
            <Folder className="w-4 h-4" />
          </Button>
          <Button variant="ghost" size="sm" className="h-7 w-7 p-0">
            <Edit className="w-4 h-4" />
          </Button>
        </div>
      </div>

      <div className="p-2 border-b border-slate-800">
        <div className="relative">
          <Search className="absolute left-2 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-500" />
          <Input
            placeholder="Search files..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="pl-8 h-8 bg-slate-800 border-slate-700 text-sm"
          />
        </div>
      </div>

      <ScrollArea className="flex-1">
        <div className="py-2">
          {files.map((file) => renderNode(file))}
        </div>
      </ScrollArea>
    </div>
  );
}

export default FileExplorer;

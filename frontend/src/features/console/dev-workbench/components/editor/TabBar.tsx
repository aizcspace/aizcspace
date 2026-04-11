import { useState } from 'react';
import { X, FileCode, Circle } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';
import { useDevWorkbenchStore } from '../../stores/devWorkbenchStore';

export function TabBar() {
  const { openFiles, activeFileId, setActiveFile, closeFile } = useDevWorkbenchStore();
  const [hoveredTab, setHoveredTab] = useState<string | null>(null);

  if (openFiles.length === 0) {
    return null;
  }

  return (
    <div className="flex items-center border-b border-slate-800 bg-slate-900/50 overflow-x-auto">
      <ScrollArea className="flex-1" orientation="horizontal">
        <div className="flex">
          {openFiles.map((file) => {
            const isActive = file.id === activeFileId;
            const isHovered = file.id === hoveredTab;

            return (
              <div
                key={file.id}
                className={`group flex items-center gap-2 px-3 py-2 cursor-pointer border-r border-slate-800 min-w-fit transition-colors ${
                  isActive
                    ? 'bg-slate-800 text-slate-200'
                    : 'bg-slate-900/50 text-slate-400 hover:bg-slate-800/50'
                }`}
                onClick={() => setActiveFile(file.id)}
                onMouseEnter={() => setHoveredTab(file.id)}
                onMouseLeave={() => setHoveredTab(null)}
              >
                <FileCode className="w-4 h-4" />
                <span className="text-sm whitespace-nowrap">{file.name}</span>
                {file.isModified && (
                  <Circle className="w-2 h-2 fill-current text-blue-400" />
                )}
                <Button
                  variant="ghost"
                  size="sm"
                  className={`h-5 w-5 p-0 ml-1 ${
                    isActive || isHovered ? 'opacity-100' : 'opacity-0'
                  } group-hover:opacity-100`}
                  onClick={(e) => {
                    e.stopPropagation();
                    closeFile(file.id);
                  }}
                >
                  <X className="w-3 h-3" />
                </Button>
              </div>
            );
          })}
        </div>
      </ScrollArea>
    </div>
  );
}

export default TabBar;

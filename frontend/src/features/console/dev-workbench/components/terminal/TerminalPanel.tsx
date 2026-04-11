import { useState } from 'react';
import { Plus, X, Terminal } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';
import { useDevWorkbenchStore } from '../../stores/devWorkbenchStore';
import { XTermTerminal } from '../terminal/XTermTerminal';

export function TerminalPanel() {
  const { terminals, activeTerminalId, createTerminal, closeTerminal, setActiveTerminal } =
    useDevWorkbenchStore();

  const handleNewTerminal = () => {
    createTerminal();
  };

  return (
    <div className="h-full flex flex-col bg-slate-900 border-t border-slate-800">
      {/* Terminal Tabs */}
      <div className="flex items-center border-b border-slate-800 bg-slate-900/50">
        <ScrollArea className="flex-1" orientation="horizontal">
          <div className="flex">
            {terminals.map((terminal) => (
              <div
                key={terminal.id}
                className={`flex items-center gap-2 px-3 py-2 cursor-pointer border-r border-slate-800 min-w-fit transition-colors ${
                  terminal.id === activeTerminalId
                    ? 'bg-slate-800 text-slate-200'
                    : 'bg-slate-900/50 text-slate-400 hover:bg-slate-800/50'
                }`}
                onClick={() => setActiveTerminal(terminal.id)}
              >
                <Terminal className="w-4 h-4" />
                <span className="text-sm">{terminal.name}</span>
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-5 w-5 p-0 ml-1 opacity-0 group-hover:opacity-100 hover:opacity-100"
                  onClick={(e) => {
                    e.stopPropagation();
                    closeTerminal(terminal.id);
                  }}
                >
                  <X className="w-3 h-3" />
                </Button>
              </div>
            ))}
          </div>
        </ScrollArea>
        <Button
          variant="ghost"
          size="sm"
          className="h-8 w-8 p-0 border-l border-slate-800"
          onClick={handleNewTerminal}
        >
          <Plus className="w-4 h-4" />
        </Button>
      </div>

      {/* Terminal Content */}
      <div className="flex-1 min-h-0">
        {terminals.map((terminal) => (
          <div
            key={terminal.id}
            className={`h-full ${terminal.id === activeTerminalId ? 'block' : 'hidden'}`}
          >
            <XTermTerminal terminal={terminal} isActive={terminal.id === activeTerminalId} />
          </div>
        ))}
        {terminals.length === 0 && (
          <div className="h-full flex items-center justify-center text-slate-500">
            <div className="text-center">
              <Terminal className="w-12 h-12 mx-auto mb-4 opacity-50" />
              <p>No terminals open</p>
              <Button variant="outline" size="sm" className="mt-4" onClick={handleNewTerminal}>
                <Plus className="w-4 h-4 mr-2" />
                New Terminal
              </Button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

export default TerminalPanel;

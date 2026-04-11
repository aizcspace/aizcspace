import { useEffect, useRef, useCallback } from 'react';
import { Terminal } from 'xterm';
import { FitAddon } from 'xterm-addon-fit';
import { WebLinksAddon } from 'xterm-addon-web-links';
import { SearchAddon } from 'xterm-addon-search';
import 'xterm/css/xterm.css';
import { useDevWorkbenchStore } from '../../stores/devWorkbenchStore';
import type { TerminalSession } from '../../types';

interface XTermTerminalProps {
  terminal: TerminalSession;
  isActive: boolean;
}

export function XTermTerminal({ terminal, isActive }: XTermTerminalProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const terminalRef = useRef<Terminal | null>(null);
  const fitAddonRef = useRef<FitAddon | null>(null);
  const webSocketRef = useRef<WebSocket | null>(null);
  const {
    appendTerminalOutput,
    setTerminalCommand,
    executeCommand,
  } = useDevWorkbenchStore();

  useEffect(() => {
    if (!containerRef.current) return;

    // Initialize xterm.js
    terminalRef.current = new Terminal({
      cursorBlink: true,
      cursorStyle: 'block',
      fontSize: 14,
      fontFamily: 'JetBrains Mono, Fira Code, monospace',
      theme: {
        background: '#0f172a',
        foreground: '#e2e8f0',
        cursor: '#3b82f6',
        cursorAccent: '#1e293b',
        selectionBackground: 'rgba(59, 130, 246, 0.3)',
        black: '#0f172a',
        red: '#ef4444',
        green: '#22c55e',
        yellow: '#f59e0b',
        blue: '#3b82f6',
        magenta: '#a855f7',
        cyan: '#06b6d4',
        white: '#f1f5f9',
        brightBlack: '#334155',
        brightRed: '#f87171',
        brightGreen: '#4ade80',
        brightYellow: '#fbbf24',
        brightBlue: '#60a5fa',
        brightMagenta: '#c084fc',
        brightCyan: '#22d3ee',
        brightWhite: '#ffffff',
      },
      scrollback: 10000,
      allowTransparency: true,
      macOptionIsMeta: true,
      macOptionClickForcesSelection: true,
      rightClickSelectsWord: true,
      screenReaderMode: false,
    });

    // Add addons
    fitAddonRef.current = new FitAddon();
    terminalRef.current.loadAddon(fitAddonRef.current);
    terminalRef.current.loadAddon(new WebLinksAddon());
    terminalRef.current.loadAddon(new SearchAddon());

    // Open terminal
    terminalRef.current.open(containerRef.current);
    fitAddonRef.current.fit();

    // Write initial prompt
    terminalRef.current.write(`\r\n\x1b[36m${terminal.workingDir}\x1b[0m $ `);

    // Handle input
    let currentLine = '';
    terminalRef.current.onData((data) => {
      const code = data.charCodeAt(0);

      // Handle special keys
      if (code === 13) { // Enter
        terminalRef.current?.write('\r\n');
        if (currentLine.trim()) {
          executeCommand(terminal.id, currentLine);
          // Simulate command execution
          setTimeout(() => {
            terminalRef.current?.write(`\x1b[36m${terminal.workingDir}\x1b[0m $ `);
          }, 100);
        } else {
          terminalRef.current?.write(`\x1b[36m${terminal.workingDir}\x1b[0m $ `);
        }
        currentLine = '';
        setTerminalCommand(terminal.id, '');
      } else if (code === 127) { // Backspace
        if (currentLine.length > 0) {
          currentLine = currentLine.slice(0, -1);
          terminalRef.current?.write('\b \b');
          setTerminalCommand(terminal.id, currentLine);
        }
      } else if (code === 27) { // Escape sequences
        // Handle arrow keys, etc.
        if (data.length === 3) {
          const seq = data.charCodeAt(2);
          if (seq === 65) { // Up arrow - command history
            // Navigate command history
          } else if (seq === 66) { // Down arrow
            // Navigate command history
          } else if (seq === 67) { // Right arrow
            // Move cursor right
          } else if (seq === 68) { // Left arrow
            // Move cursor left
          }
        }
      } else if (code < 32 || code === 127) { // Control characters
        // Ignore other control characters
      } else {
        currentLine += data;
        terminalRef.current?.write(data);
        setTerminalCommand(terminal.id, currentLine);
      }
    });

    // Handle resize
    const handleResize = () => {
      fitAddonRef.current?.fit();
    };

    window.addEventListener('resize', handleResize);

    // Simulate WebSocket connection
    // In real implementation, connect to actual WebSocket server
    // webSocketRef.current = new WebSocket(`ws://localhost:8080/terminal/${terminal.id}`);

    return () => {
      window.removeEventListener('resize', handleResize);
      terminalRef.current?.dispose();
      webSocketRef.current?.close();
    };
  }, [terminal.id, terminal.workingDir]);

  // Update terminal content when output changes
  useEffect(() => {
    if (terminalRef.current && terminal.output) {
      terminalRef.current.write(terminal.output);
    }
  }, [terminal.output]);

  // Focus terminal when active
  useEffect(() => {
    if (isActive && terminalRef.current) {
      terminalRef.current.focus();
    }
  }, [isActive]);

  return (
    <div
      ref={containerRef}
      className="w-full h-full"
      style={{
        backgroundColor: '#0f172a',
        padding: '8px',
      }}
    />
  );
}

export default XTermTerminal;

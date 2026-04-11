import { useEffect, useRef, useCallback } from 'react';
import { editor as monacoEditor, Uri } from 'monaco-editor';
import { useDevWorkbenchStore } from '../../stores/devWorkbenchStore';
import type { OpenFile } from '../../types';
import './editor.css';

// Initialize Monaco Editor loader
import { loader } from '@monaco-editor/react';

loader.config({
  paths: {
    vs: 'https://cdn.jsdelivr.net/npm/monaco-editor@0.45.0/min/vs',
  },
});

interface CodeEditorProps {
  file: OpenFile;
}

export function CodeEditor({ file }: CodeEditorProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const editorRef = useRef<monacoEditor.IStandaloneCodeEditor | null>(null);
  const { editorState, updateFileContent, markFileAsModified, saveFile } = useDevWorkbenchStore();

  const getLanguageFromPath = useCallback((path: string): string => {
    const ext = path.split('.').pop()?.toLowerCase();
    const languageMap: Record<string, string> = {
      'ts': 'typescript',
      'tsx': 'typescript',
      'js': 'javascript',
      'jsx': 'javascript',
      'json': 'json',
      'html': 'html',
      'css': 'css',
      'scss': 'scss',
      'less': 'less',
      'py': 'python',
      'go': 'go',
      'rs': 'rust',
      'java': 'java',
      'cpp': 'cpp',
      'c': 'c',
      'h': 'c',
      'hpp': 'cpp',
      'md': 'markdown',
      'yml': 'yaml',
      'yaml': 'yaml',
      'xml': 'xml',
      'sql': 'sql',
      'sh': 'shell',
      'bash': 'shell',
      'dockerfile': 'dockerfile',
      'vue': 'vue',
      'svelte': 'svelte',
    };
    return languageMap[ext || ''] || 'plaintext';
  }, []);

  useEffect(() => {
    if (!containerRef.current) return;

    // Create editor instance
    const model = monacoEditor.createModel(
      file.content,
      file.language || getLanguageFromPath(file.path),
      Uri.file(file.path)
    );

    editorRef.current = monacoEditor.create(containerRef.current, {
      model,
      theme: editorState.theme,
      fontSize: editorState.fontSize,
      fontFamily: editorState.fontFamily,
      lineNumbers: editorState.lineNumbers,
      wordWrap: editorState.wordWrap,
      minimap: { enabled: editorState.minimap },
      tabSize: editorState.tabSize,
      insertSpaces: editorState.insertSpaces,
      formatOnSave: editorState.formatOnSave,
      automaticLayout: true,
      scrollBeyondLastLine: false,
      renderWhitespace: 'selection',
      folding: true,
      foldingStrategy: 'indentation',
      showFoldingControls: 'always',
      unfoldOnClickAfterEndOfLine: true,
      bracketPairColorization: { enabled: true },
      guides: {
        bracketPairs: true,
        indentation: true,
      },
      quickSuggestions: true,
      suggestOnTriggerCharacters: true,
      acceptSuggestionOnEnter: 'on',
      snippetSuggestions: 'inline',
      wordBasedSuggestions: 'allDocuments',
      parameterHints: { enabled: true },
      hover: { enabled: true },
      contextmenu: true,
      mouseWheelZoom: true,
      smoothScrolling: true,
      cursorBlinking: 'smooth',
      cursorSmoothCaretAnimation: 'on',
      multiCursorModifier: 'altCmd',
      selectionHighlight: true,
      occurrencesHighlight: 'singleFile',
      codeLens: true,
      colorDecorators: true,
      lightbulb: { enabled: true },
      padding: { top: 16, bottom: 16 },
      lineHeight: 1.6,
      letterSpacing: 0.5,
    });

    // Add change listener
    const disposable = editorRef.current.onDidChangeModelContent(() => {
      const newContent = editorRef.current?.getValue() || '';
      updateFileContent(file.id, newContent);
    });

    // Add save listener
    const saveDisposable = editorRef.current.onDidBlurEditorWidget(() => {
      if (editorState.autoSave) {
        saveFile(file.id);
      }
    });

    // Keyboard shortcut for save
    editorRef.current.addCommand(
      monacoEditor.KeyMod.CtrlCmd | monacoEditor.KeyCode.KeyS,
      () => {
        saveFile(file.id);
        markFileAsModified(file.id, false);
      }
    );

    // Restore view state if available
    if (file.viewState) {
      editorRef.current.restoreViewState(file.viewState);
    }

    // Focus editor
    editorRef.current.focus();

    return () => {
      disposable.dispose();
      saveDisposable.dispose();
      // Save view state before destroying
      if (editorRef.current) {
        const viewState = editorRef.current.saveViewState();
        // Update file with view state
        useDevWorkbenchStore.setState((state) => ({
          openFiles: state.openFiles.map((f) =>
            f.id === file.id ? { ...f, viewState } : f
          ),
        }));
        editorRef.current.dispose();
        model.dispose();
      }
    };
  }, [file.id, file.path]); // Recreate editor when file changes

  // Update editor options when settings change
  useEffect(() => {
    if (editorRef.current) {
      editorRef.current.updateOptions({
        theme: editorState.theme,
        fontSize: editorState.fontSize,
        fontFamily: editorState.fontFamily,
        lineNumbers: editorState.lineNumbers,
        wordWrap: editorState.wordWrap,
        minimap: { enabled: editorState.minimap },
        tabSize: editorState.tabSize,
        insertSpaces: editorState.insertSpaces,
        formatOnSave: editorState.formatOnSave,
      });
    }
  }, [editorState]);

  // Update content when file content changes externally
  useEffect(() => {
    if (editorRef.current) {
      const currentValue = editorRef.current.getValue();
      if (currentValue !== file.content) {
        editorRef.current.setValue(file.content);
      }
    }
  }, [file.content]);

  return (
    <div className="w-full h-full flex flex-col">
      <div ref={containerRef} className="flex-1 min-h-0" />
    </div>
  );
}

export default CodeEditor;

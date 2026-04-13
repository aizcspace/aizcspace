import { useState, useEffect, useCallback } from 'react';
import { useLanguage } from '../../../../context/LanguageContext';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { getConfig, updateConfig } from '../api/cliproxyApiClient';
import CodeMirror from '@uiw/react-codemirror';
import { yaml } from '@codemirror/lang-yaml';
import { Save, RefreshCw, Download, Upload, AlertCircle } from 'lucide-react';

export function MinerConfigPage() {
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [config, setConfig] = useState('');
  const [originalConfig, setOriginalConfig] = useState('');
  const [isDirty, setIsDirty] = useState(false);
  const [success, setSuccess] = useState('');
  const [error, setError] = useState<string>('');

  useEffect(() => {
    let timer: NodeJS.Timeout;
    if (success) {
      timer = setTimeout(() => setSuccess(''), 3000);
    }
    return () => clearTimeout(timer);
  }, [success]);

  // 使用 React Query 获取配置
  const { data: configData, isLoading: loading, error: queryError } = useQuery({
    queryKey: ['cliproxy-config'],
    queryFn: getConfig,
  });

  // 使用 React Query 保存配置
  const saveMutation = useMutation({
    mutationFn: updateConfig,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['cliproxy-config'] });
      setOriginalConfig(config);
      setIsDirty(false);
      setSuccess(isZh ? '配置保存成功' : 'Configuration saved successfully');
    },
  });

  useEffect(() => {
    if (configData?.config) {
      setConfig(configData.config);
      setOriginalConfig(configData.config);
      setIsDirty(false);
    }
  }, [configData]);

  const saveConfig = () => {
    saveMutation.mutate(config);
  };

  const handleConfigChange = useCallback((value: string) => {
    setConfig(value);
    setIsDirty(value !== originalConfig);
  }, [originalConfig]);

  const handleReset = () => {
    if (confirm(isZh ? '确定要重置到上次保存的版本吗？' : 'Reset to last saved version?')) {
      setConfig(originalConfig);
      setIsDirty(false);
    }
  };

  const handleExport = () => {
    const blob = new Blob([config], { type: 'text/yaml' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `miner-config-${new Date().toISOString().split('T')[0]}.yaml`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const handleImport = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    const reader = new FileReader();
    reader.onload = (event) => {
      try {
        const content = event.target?.result as string;
        setConfig(content);
        setIsDirty(content !== originalConfig);
        setError('');
      } catch (err) {
        setError(isZh ? '文件读取失败' : 'Failed to read file');
      }
    };
    reader.onerror = () => {
      setError(isZh ? '文件读取出错' : 'Error reading file');
    };
    reader.readAsText(file);
    e.target.value = '';
  };

  return (
    <div className="w-full space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">
            {isZh ? '配置编辑器' : 'Configuration Editor'}
          </h1>
          <p className="text-sm text-slate-500 mt-1">
            {isZh ? '编辑和管理您的矿工配置文件 (YAML格式)' : 'Edit and manage your miner configuration file (YAML format)'}
          </p>
        </div>
        <div className="flex items-center gap-3">
          <button
            onClick={() => queryClient.invalidateQueries({ queryKey: ['cliproxy-config'] })}
            disabled={loading}
            className="px-4 py-2 bg-slate-100 text-slate-700 rounded-lg hover:bg-slate-200 disabled:opacity-50 flex items-center gap-2"
          >
            <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
            {isZh ? '重新加载' : 'Reload'}
          </button>
          <button
            onClick={handleExport}
            className="px-4 py-2 bg-slate-100 text-slate-700 rounded-lg hover:bg-slate-200 flex items-center gap-2"
          >
            <Download className="w-4 h-4" />
            {isZh ? '导出' : 'Export'}
          </button>
          <label className="px-4 py-2 bg-slate-100 text-slate-700 rounded-lg hover:bg-slate-200 flex items-center gap-2 cursor-pointer">
            <Upload className="w-4 h-4" />
            {isZh ? '导入' : 'Import'}
            <input
              type="file"
              accept=".yaml,.yml"
              onChange={handleImport}
              className="hidden"
            />
          </label>
          {isDirty && (
            <button
              onClick={handleReset}
              className="px-4 py-2 bg-yellow-100 text-yellow-700 rounded-lg hover:bg-yellow-200 flex items-center gap-2"
            >
              {isZh ? '重置' : 'Reset'}
            </button>
          )}
          <button
            onClick={saveConfig}
            disabled={saveMutation.isPending || !isDirty}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 flex items-center gap-2"
          >
            <Save className="w-4 h-4" />
            {saveMutation.isPending ? (isZh ? '保存中...' : 'Saving...') : (isZh ? '保存' : 'Save')}
          </button>
        </div>
      </div>

      {/* Alerts */}
      {(error || saveMutation.error || queryError) && (
        <div className="bg-red-50 border border-red-200 rounded-lg p-4 flex items-start gap-3">
          <AlertCircle className="w-5 h-5 text-red-600 shrink-0 mt-0.5" />
          <div className="flex-1">
            <h3 className="text-sm font-semibold text-red-800">{isZh ? '错误' : 'Error'}</h3>
            <p className="text-sm text-red-700 mt-1">
              {typeof error === 'string' && error ? error : queryError instanceof Error ? queryError.message : saveMutation.error instanceof Error ? saveMutation.error.message : String(error || queryError || saveMutation.error)}
            </p>
          </div>
        </div>
      )}

      {success && (
        <div className="bg-green-50 border border-green-200 rounded-lg p-4 flex items-start gap-3">
          <AlertCircle className="w-5 h-5 text-green-600 shrink-0 mt-0.5" />
          <div className="flex-1">
            <h3 className="text-sm font-semibold text-green-800">{isZh ? '成功' : 'Success'}</h3>
            <p className="text-sm text-green-700 mt-1">{success}</p>
          </div>
        </div>
      )}

      {isDirty && (
        <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-4 flex items-start gap-3">
          <AlertCircle className="w-5 h-5 text-yellow-600 shrink-0 mt-0.5" />
          <div className="flex-1">
            <h3 className="text-sm font-semibold text-yellow-800">
              {isZh ? '未保存的更改' : 'Unsaved Changes'}
            </h3>
            <p className="text-sm text-yellow-700 mt-1">
              {isZh ? '您有未保存的更改，请点击保存按钮保存配置。' : 'You have unsaved changes. Click Save to apply them.'}
            </p>
          </div>
        </div>
      )}

      {/* Editor */}
      <div className="bg-white rounded-lg border border-slate-200 overflow-hidden">
        <div className="px-6 py-3 border-b border-slate-200 bg-slate-50 flex items-center justify-between">
          <span className="text-sm font-medium text-slate-700">config.yaml</span>
          <span className="text-xs text-slate-500">
            {config.split('\n').length} {isZh ? '行' : 'lines'}
          </span>
        </div>
        <div className="overflow-auto" style={{ maxHeight: '600px' }}>
          {loading ? (
            <div className="flex items-center justify-center h-96">
              <RefreshCw className="w-8 h-8 text-slate-400 animate-spin" />
            </div>
          ) : (
            <CodeMirror
              value={config}
              height="600px"
              extensions={[yaml()]}
              onChange={handleConfigChange}
              theme="light"
              basicSetup={{
                lineNumbers: true,
                highlightActiveLineGutter: true,
                highlightActiveLine: true,
                foldGutter: true
              }}
            />
          )}
        </div>
      </div>

      {/* Help Text */}
      <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
        <h3 className="text-sm font-semibold text-blue-900 mb-2">
          {isZh ? '配置提示' : 'Configuration Tips'}
        </h3>
        <ul className="text-sm text-blue-800 space-y-1 list-disc list-inside">
          <li>{isZh ? '使用 YAML 格式编辑配置' : 'Use YAML format for configuration'}</li>
          <li>{isZh ? '修改后需要点击保存按钮才能生效' : 'Changes require clicking Save to take effect'}</li>
          <li>{isZh ? '可以导出配置文件作为备份' : 'Export configuration as backup'}</li>
          <li>{isZh ? '导入时会覆盖当前编辑内容' : 'Import will override current content'}</li>
        </ul>
      </div>
    </div>
  );
}

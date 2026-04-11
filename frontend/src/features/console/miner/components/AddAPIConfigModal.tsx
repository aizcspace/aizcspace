import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { X, Key, Globe, Loader2 } from 'lucide-react';
import { Button } from '../../../../components/ui/button';
import { useLanguage } from '../../../../context/LanguageContext';
import { addAPIConfig } from '../api/minerApi';

interface AddAPIConfigModalProps {
  isOpen: boolean;
  onClose: () => void;
}

export function AddAPIConfigModal({ isOpen, onClose }: AddAPIConfigModalProps) {
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const [provider, setProvider] = useState('openai');
  const [apiKey, setApiKey] = useState('');
  const [apiBaseUrl, setApiBaseUrl] = useState('');
  const [pricingMultiplier, setPricingMultiplier] = useState(1.0);

  const addMutation = useMutation({
    mutationFn: addAPIConfig,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['miner-api-configs'] });
      onClose();
      // 重置表单
      setProvider('openai');
      setApiKey('');
      setApiBaseUrl('');
      setPricingMultiplier(1.0);
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!apiKey.trim()) {
      alert(isZh ? '请输入API Key' : 'Please enter API Key');
      return;
    }

    addMutation.mutate({
      provider,
      api_key: apiKey.trim(),
      api_base_url: apiBaseUrl.trim() || undefined,
      pricing_multiplier: pricingMultiplier,
      auto_sync: true,
    });
  };

  if (!isOpen) return null;

  const providers = [
    { value: 'openai', label: 'OpenAI', placeholder: 'sk-proj-...' },
    { value: 'anthropic', label: 'Anthropic', placeholder: 'sk-ant-...' },
    { value: 'google', label: 'Google', placeholder: 'AIza...' },
    { value: 'groq', label: 'Groq', placeholder: 'gsk_...' },
    { value: 'together', label: 'Together AI', placeholder: '...' },
    { value: 'cohere', label: 'Cohere', placeholder: '...' },
  ];

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
      <div className="bg-white rounded-lg shadow-xl w-full max-w-md mx-4">
        {/* Header */}
        <div className="flex items-center justify-between p-6 border-b">
          <h2 className="text-xl font-bold text-slate-900">
            {isZh ? '添加API配置' : 'Add API Config'}
          </h2>
          <button
            onClick={onClose}
            className="text-slate-400 hover:text-slate-600 transition-colors"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Form */}
        <form onSubmit={handleSubmit} className="p-6 space-y-4">
          {/* Provider Selection */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              {isZh ? 'AI提供商' : 'AI Provider'}
              <span className="text-red-500 ml-1">*</span>
            </label>
            <select
              value={provider}
              onChange={(e) => setProvider(e.target.value)}
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              required
            >
              {providers.map((p) => (
                <option key={p.value} value={p.value}>
                  {p.label}
                </option>
              ))}
            </select>
          </div>

          {/* API Key */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              <Key className="w-4 h-4 inline mr-1" />
              API Key
              <span className="text-red-500 ml-1">*</span>
            </label>
            <input
              type="password"
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
              placeholder={providers.find((p) => p.value === provider)?.placeholder}
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              required
            />
            <p className="text-xs text-slate-500 mt-1">
              {isZh ? 'API Key将被加密存储' : 'API Key will be encrypted and stored securely'}
            </p>
          </div>

          {/* API Base URL (Optional) */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              <Globe className="w-4 h-4 inline mr-1" />
              API Base URL ({isZh ? '可选' : 'Optional'})
            </label>
            <input
              type="url"
              value={apiBaseUrl}
              onChange={(e) => setApiBaseUrl(e.target.value)}
              placeholder={`https://api.${provider}.com`}
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
            <p className="text-xs text-slate-500 mt-1">
              {isZh ? '留空使用默认端点' : 'Leave empty to use default endpoint'}
            </p>
          </div>

          {/* Pricing Multiplier */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              {isZh ? '价格倍数' : 'Pricing Multiplier'}
            </label>
            <input
              type="number"
              step="0.1"
              min="0.1"
              max="10"
              value={pricingMultiplier}
              onChange={(e) => setPricingMultiplier(parseFloat(e.target.value))}
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
            <p className="text-xs text-slate-500 mt-1">
              {isZh
                ? '基于官方价格的倍数。例如1.2表示官方价格的120%'
                : 'Multiplier based on official pricing. E.g., 1.2 = 120% of official price'}
            </p>
          </div>

          {/* Error Message */}
          {addMutation.isError && (
            <div className="bg-red-50 border border-red-200 rounded-lg p-3">
              <p className="text-sm text-red-600">
                {addMutation.error instanceof Error
                  ? addMutation.error.message
                  : isZh
                  ? '添加失败，请重试'
                  : 'Failed to add config, please try again'}
              </p>
            </div>
          )}

          {/* Actions */}
          <div className="flex items-center gap-3 pt-4">
            <Button
              type="button"
              variant="outline"
              onClick={onClose}
              className="flex-1"
              disabled={addMutation.isPending}
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              type="submit"
              className="flex-1 bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 text-white"
              disabled={addMutation.isPending}
            >
              {addMutation.isPending ? (
                <>
                  <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                  {isZh ? '添加中...' : 'Adding...'}
                </>
              ) : (
                <>{isZh ? '添加' : 'Add'}</>
              )}
            </Button>
          </div>
        </form>
      </div>
    </div>
  );
}

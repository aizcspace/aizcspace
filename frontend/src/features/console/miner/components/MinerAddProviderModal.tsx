import { useState } from 'react';
import { X, Save, Loader2, AlertCircle } from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { aiRouterManagementApi } from '../api/aiRouterManagementApi';

interface MinerAddProviderModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

export function MinerAddProviderModal({ isOpen, onClose, onSuccess }: MinerAddProviderModalProps) {
  const { isZh } = useLanguage();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  
  const [formData, setFormData] = useState({
    provider: 'openai' as 'openai' | 'claude' | 'gemini' | 'azure',
    name: '',
    apiKey: '',
    baseUrl: '',
    models: '',
    priority: 50,
    enabled: true
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError('');

    try {
      await aiRouterManagementApi.addProvider({
        provider: formData.provider,
        name: formData.name,
        apiKey: formData.apiKey,
        baseUrl: formData.baseUrl || undefined,
        models: formData.models ? formData.models.split(',').map(m => m.trim()) : undefined,
        priority: formData.priority,
        enabled: formData.enabled
      });
      
      onSuccess();
      onClose();
    } catch (err: any) {
      setError(err.message || (isZh ? '添加Provider失败' : 'Failed to add provider'));
    } finally {
      setLoading(false);
    }
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
      <div className="bg-white rounded-lg shadow-xl w-full max-w-2xl max-h-[90vh] overflow-y-auto">
        {/* Header */}
        <div className="flex items-center justify-between px-6 py-4 border-b border-slate-200">
          <h2 className="text-xl font-semibold text-slate-900">
            {isZh ? '添加 AI Provider' : 'Add AI Provider'}
          </h2>
          <button
            onClick={onClose}
            className="p-1 hover:bg-slate-100 rounded transition-colors"
          >
            <X className="w-5 h-5 text-slate-500" />
          </button>
        </div>

        {/* Form */}
        <form onSubmit={handleSubmit} className="p-6 space-y-4">
          {error && (
            <div className="bg-red-50 border border-red-200 rounded-lg p-4 flex items-start gap-3">
              <AlertCircle className="w-5 h-5 text-red-600 shrink-0 mt-0.5" />
              <div className="flex-1">
                <p className="text-sm text-red-700">{error}</p>
              </div>
            </div>
          )}

          {/* Provider Type */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              {isZh ? 'Provider 类型' : 'Provider Type'}
            </label>
            <select
              value={formData.provider}
              onChange={(e) => setFormData({ ...formData, provider: e.target.value as any })}
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              required
            >
              <option value="openai">OpenAI</option>
              <option value="claude">Claude (Anthropic)</option>
              <option value="gemini">Google Gemini</option>
              <option value="azure">Azure OpenAI</option>
            </select>
          </div>

          {/* Name */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              {isZh ? '配置名称' : 'Configuration Name'}
            </label>
            <input
              type="text"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              placeholder={isZh ? '例如：我的OpenAI Key' : 'e.g., My OpenAI Key'}
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              required
            />
          </div>

          {/* API Key */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              API Key
            </label>
            <input
              type="password"
              value={formData.apiKey}
              onChange={(e) => setFormData({ ...formData, apiKey: e.target.value })}
              placeholder={isZh ? '输入您的API密钥' : 'Enter your API key'}
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
              required
            />
            <p className="text-xs text-slate-500 mt-1">
              {isZh ? '密钥将安全加密存储' : 'Your key will be securely encrypted'}
            </p>
          </div>

          {/* Base URL (optional) */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              {isZh ? 'Base URL（可选）' : 'Base URL (Optional)'}
            </label>
            <input
              type="url"
              value={formData.baseUrl}
              onChange={(e) => setFormData({ ...formData, baseUrl: e.target.value })}
              placeholder="https://api.openai.com/v1"
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>

          {/* Models (optional) */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              {isZh ? '支持的模型（可选）' : 'Supported Models (Optional)'}
            </label>
            <input
              type="text"
              value={formData.models}
              onChange={(e) => setFormData({ ...formData, models: e.target.value })}
              placeholder="gpt-4o, gpt-4-turbo, gpt-3.5-turbo"
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
            <p className="text-xs text-slate-500 mt-1">
              {isZh ? '多个模型用逗号分隔' : 'Separate multiple models with commas'}
            </p>
          </div>

          {/* Priority */}
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-2">
              {isZh ? '优先级 (0-100)' : 'Priority (0-100)'}
            </label>
            <input
              type="number"
              min="0"
              max="100"
              value={formData.priority}
              onChange={(e) => setFormData({ ...formData, priority: parseInt(e.target.value) })}
              className="w-full px-3 py-2 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
            <p className="text-xs text-slate-500 mt-1">
              {isZh ? '数值越高，优先级越高' : 'Higher value = higher priority'}
            </p>
          </div>

          {/* Enabled */}
          <div className="flex items-center gap-3">
            <input
              type="checkbox"
              id="enabled"
              checked={formData.enabled}
              onChange={(e) => setFormData({ ...formData, enabled: e.target.checked })}
              className="w-4 h-4 text-blue-600 border-slate-300 rounded focus:ring-blue-500"
            />
            <label htmlFor="enabled" className="text-sm font-medium text-slate-700">
              {isZh ? '立即启用此Provider' : 'Enable this provider immediately'}
            </label>
          </div>

          {/* Actions */}
          <div className="flex items-center justify-end gap-3 pt-4 border-t border-slate-200">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 text-slate-700 bg-slate-100 rounded-lg hover:bg-slate-200 transition-colors"
              disabled={loading}
            >
              {isZh ? '取消' : 'Cancel'}
            </button>
            <button
              type="submit"
              className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 flex items-center gap-2 transition-colors"
              disabled={loading}
            >
              {loading ? (
                <>
                  <Loader2 className="w-4 h-4 animate-spin" />
                  {isZh ? '添加中...' : 'Adding...'}
                </>
              ) : (
                <>
                  <Save className="w-4 h-4" />
                  {isZh ? '添加Provider' : 'Add Provider'}
                </>
              )}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

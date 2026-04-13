import { useState, useEffect } from 'react';

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '../../../../components/ui/dialog';
import { Button } from '../../../../components/ui/button';
import { Input } from '../../../../components/ui/input';
import { Label } from '../../../../components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../../../components/ui/select';
import { Loader2, Webhook as WebhookIcon } from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { createWebhook, updateWebhook, type Webhook } from '../../../../services/workflows';

interface WebhookDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  webhook?: Webhook | null;
  onSuccess?: () => void;
}

export default function WebhookDialog({
  open,
  onOpenChange,
  webhook,
  onSuccess,
}: WebhookDialogProps) {
  const { isZh } = useLanguage();
  const [name, setName] = useState('');
  const [eventKeyExpression, setEventKeyExpression] = useState('');
  const [authType, setAuthType] = useState<'NONE' | 'BASIC' | 'API_KEY' | 'HMAC'>('NONE');
  const [authConfig, setAuthConfig] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (webhook) {
      setName(webhook.name || '');
      setEventKeyExpression(webhook.eventKeyExpression || '');
      setAuthType((webhook.authType as 'NONE' | 'BASIC' | 'API_KEY' | 'HMAC') || 'NONE');
      setAuthConfig(webhook.auth || {});
    } else {
      setName('');
      setEventKeyExpression('');
      setAuthType('NONE');
      setAuthConfig({});
    }
  }, [webhook, open]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    if (!name.trim()) {
      setError(isZh ? '请输入Webhook名称' : 'Please enter webhook name');
      return;
    }

    if (!eventKeyExpression.trim()) {
      setError(isZh ? '请输入事件键表达式' : 'Please enter event key expression');
      return;
    }

    setLoading(true);
    try {
      const webhookData: Webhook = {
        name: name.trim(),
        eventKeyExpression: eventKeyExpression.trim(),
        authType,
        auth: authType !== 'NONE' ? authConfig : undefined,
      };

      if (webhook?.id) {
        await updateWebhook(webhook.id, webhookData);
      } else {
        await createWebhook(webhook?.workflowId || '', webhookData);
      }
      
      if (onSuccess) {
        onSuccess();
      }
      
      onOpenChange(false);
    } catch (err: any) {
      setError(err.message || (isZh ? '保存Webhook失败' : 'Failed to save webhook'));
    } finally {
      setLoading(false);
    }
  };

  const handleClose = () => {
    if (!loading) {
      onOpenChange(false);
      setError(null);
    }
  };

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle className="flex items-center space-x-2">
            <WebhookIcon className="w-5 h-5" />
            <span>{webhook ? (isZh ? '编辑Webhook' : 'Edit Webhook') : (isZh ? '创建Webhook' : 'Create Webhook')}</span>
          </DialogTitle>
          <DialogDescription>
            {isZh ? '配置Webhook以接收外部事件触发工作流' : 'Configure webhook to receive external events and trigger workflows'}
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="webhook-name">
              {isZh ? 'Webhook名称' : 'Webhook Name'} <span className="text-red-500">*</span>
            </Label>
            <Input
              id="webhook-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={isZh ? '例如: github-webhook' : 'e.g., github-webhook'}
              required
              disabled={loading}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="event-key">
              {isZh ? '事件键表达式' : 'Event Key Expression'} <span className="text-red-500">*</span>
            </Label>
            <Input
              id="event-key"
              value={eventKeyExpression}
              onChange={(e) => setEventKeyExpression(e.target.value)}
              placeholder={isZh ? '例如: github.push' : 'e.g., github.push'}
              required
              disabled={loading}
            />
            <p className="text-xs text-gray-500">
              {isZh ? '匹配的事件键，支持通配符' : 'Event key to match, supports wildcards'}
            </p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="auth-type">
              {isZh ? '认证类型' : 'Authentication Type'}
            </Label>
            <Select value={authType} onValueChange={(v: any) => setAuthType(v)} disabled={loading}>
              <SelectTrigger id="auth-type">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="NONE">{isZh ? '无认证' : 'None'}</SelectItem>
                <SelectItem value="BASIC">{isZh ? 'Basic认证' : 'Basic Auth'}</SelectItem>
                <SelectItem value="API_KEY">{isZh ? 'API密钥' : 'API Key'}</SelectItem>
                <SelectItem value="HMAC">{isZh ? 'HMAC签名' : 'HMAC Signature'}</SelectItem>
              </SelectContent>
            </Select>
          </div>

          {authType === 'BASIC' && (
            <div className="space-y-2">
              <Label htmlFor="basic-username">{isZh ? '用户名' : 'Username'}</Label>
              <Input
                id="basic-username"
                value={authConfig.username || ''}
                onChange={(e) => setAuthConfig({ ...authConfig, username: e.target.value })}
                disabled={loading}
              />
              <Label htmlFor="basic-password">{isZh ? '密码' : 'Password'}</Label>
              <Input
                id="basic-password"
                type="password"
                value={authConfig.password || ''}
                onChange={(e) => setAuthConfig({ ...authConfig, password: e.target.value })}
                disabled={loading}
              />
            </div>
          )}

          {authType === 'API_KEY' && (
            <div className="space-y-2">
              <Label htmlFor="api-key-header">{isZh ? 'Header名称' : 'Header Name'}</Label>
              <Input
                id="api-key-header"
                value={authConfig.headerName || ''}
                onChange={(e) => setAuthConfig({ ...authConfig, headerName: e.target.value })}
                placeholder="X-API-Key"
                disabled={loading}
              />
              <Label htmlFor="api-key-value">{isZh ? 'API密钥' : 'API Key'}</Label>
              <Input
                id="api-key-value"
                type="password"
                value={authConfig.apiKey || ''}
                onChange={(e) => setAuthConfig({ ...authConfig, apiKey: e.target.value })}
                disabled={loading}
              />
            </div>
          )}

          {authType === 'HMAC' && (
            <div className="space-y-2">
              <Label htmlFor="hmac-algorithm">{isZh ? '算法' : 'Algorithm'}</Label>
              <Input
                id="hmac-algorithm"
                value={authConfig.algorithm || 'sha256'}
                onChange={(e) => setAuthConfig({ ...authConfig, algorithm: e.target.value })}
                disabled={loading}
              />
              <Label htmlFor="hmac-secret">{isZh ? '签名密钥' : 'Signing Secret'}</Label>
              <Input
                id="hmac-secret"
                type="password"
                value={authConfig.signingSecret || ''}
                onChange={(e) => setAuthConfig({ ...authConfig, signingSecret: e.target.value })}
                disabled={loading}
              />
            </div>
          )}

          {error && (
            <div className="bg-red-50 border border-red-200 rounded-lg p-3 text-sm text-red-600">
              {error}
            </div>
          )}

          <div className="flex justify-end space-x-2 pt-4">
            <Button
              type="button"
              variant="outline"
              onClick={handleClose}
              disabled={loading}
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button type="submit" disabled={loading}>
              {loading ? (
                <>
                  <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                  {isZh ? '保存中...' : 'Saving...'}
                </>
              ) : (
                <>
                  <WebhookIcon className="w-4 h-4 mr-2" />
                  {isZh ? '保存' : 'Save'}
                </>
              )}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}


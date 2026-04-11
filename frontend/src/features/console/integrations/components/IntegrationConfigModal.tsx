import React, { useState, useEffect } from 'react';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { useLanguage } from '@/context/LanguageContext';
import { 
  TestTube, 
  CheckCircle, 
  AlertCircle, 
  Eye, 
  EyeOff,
  Shield
} from 'lucide-react';

// 双语言文本常量
const TEXT = {
  configuration: { zh: '配置', en: 'Configuration' },
  credentials: { zh: '凭证', en: 'Credentials' },
  actions: { zh: '操作', en: 'Actions' },
  parameters: { zh: '参数', en: 'Parameters' },
  credentialType: { zh: '认证类型', en: 'Authentication Type' },
  apiKey: { zh: 'API Key', en: 'API Key' },
  baseUrl: { zh: 'Base URL', en: 'Base URL' },
  clientId: { zh: 'Client ID', en: 'Client ID' },
  clientSecret: { zh: 'Client Secret', en: 'Client Secret' },
  username: { zh: '用户名', en: 'Username' },
  password: { zh: '密码', en: 'Password' },
  authUrl: { zh: 'Authorization URL', en: 'Authorization URL' },
  tokenUrl: { zh: 'Token URL', en: 'Token URL' },
  enterApiKey: { zh: '输入API Key', en: 'Enter API Key' },
  enterUsername: { zh: '用户名', en: 'Username' },
  enterPassword: { zh: '密码', en: 'Password' },
  enterClientId: { zh: 'OAuth Client ID', en: 'OAuth Client ID' },
  enterClientSecret: { zh: 'OAuth Client Secret', en: 'OAuth Client Secret' },
  enterAuthUrl: { zh: 'https://auth.example.com/authorize', en: 'https://auth.example.com/authorize' },
  enterTokenUrl: { zh: 'https://auth.example.com/token', en: 'https://auth.example.com/token' },
  selectActions: { zh: '选择此集成可用的操作：', en: 'Select available actions for this integration:' },
  configureParameters: { zh: '配置此集成所需的额外参数：', en: 'Configure additional parameters required for this integration:' },
  parameterName: { zh: '参数名', en: 'Parameter Name' },
  parameterValue: { zh: '参数值', en: 'Parameter Value' },
  addParameter: { zh: '添加参数', en: 'Add Parameter' },
  testConnection: { zh: '测试连接', en: 'Test Connection' },
  saveConfiguration: { zh: '保存配置', en: 'Save Configuration' },
  testingConnection: { zh: '正在测试连接...', en: 'Testing connection...' },
  connectionSuccess: { zh: '连接测试成功！', en: 'Connection test successful!' },
  connectionFailed: { zh: '连接测试失败', en: 'Connection test failed' },
  none: { zh: '无', en: 'None' },
  basicAuth: { zh: 'Basic Auth', en: 'Basic Auth' },
  oauth2: { zh: 'OAuth 2.0', en: 'OAuth 2.0' },
  cancel: { zh: '取消', en: 'Cancel' },
  baseUrlPlaceholder: { zh: 'https://api.example.com', en: 'https://api.example.com' },
  redirectUri: { zh: 'Redirect URI', en: 'Redirect URI' },
  connectionTest: { zh: '连接测试', en: 'Connection Test' },
  actionSettings: { zh: '操作设置', en: 'Action Settings' },
  verifyConfiguration: { zh: '验证配置是否正确', en: 'Verify configuration is correct' }
};

interface IntegrationConfigModalProps {
  integration: any;
  isOpen: boolean;
  onClose: () => void;
  onSave: (config: any) => void;
}

const IntegrationConfigModal: React.FC<IntegrationConfigModalProps> = ({
  integration,
  isOpen,
  onClose,
  onSave
}) => {
  const { isZh } = useLanguage();
  const [config, setConfig] = useState({
    name: '',
    credential_type: 'api_key',
    api_key: '',
    client_id: '',
    client_secret: '',
    base_url: '',
    webhook_url: '',
    actions: [] as string[],
    parameters: {} as Record<string, any>
  });
  
  const [testResult, setTestResult] = useState<{
    status: 'idle' | 'testing' | 'success' | 'error';
    message: string;
  }>({ status: 'idle', message: '' });
  
  const [showSecrets, setShowSecrets] = useState(false);

  // 根据集成类型设置默认配置
  useEffect(() => {
    if (integration) {
      setConfig({
        name: integration.name,
        credential_type: integration.authType || 'api_key',
        api_key: '',
        client_id: '',
        client_secret: '',
        base_url: integration.baseUrl || '',
        webhook_url: '',
        actions: integration.actions || [],
        parameters: {}
      });
    }
  }, [integration]);

  // 测试连接
  const handleTestConnection = async () => {
    setTestResult({ status: 'testing', message: TEXT.testingConnection[isZh ? 'zh' : 'en'] });
    
    try {
      // 模拟API测试调用
      await new Promise(resolve => setTimeout(resolve, 2000));
      
      // 这里应该调用实际的测试API
      const response = await fetch('/api/integrations/test', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          integration_id: integration.id,
          config: config
        })
      });
      
      if (response.ok) {
        setTestResult({ status: 'success', message: TEXT.connectionSuccess[isZh ? 'zh' : 'en'] });
      } else {
        throw new Error(TEXT.connectionFailed[isZh ? 'zh' : 'en']);
      }
    } catch (error) {
      setTestResult({ 
        status: 'error', 
        message: error instanceof Error ? error.message : TEXT.connectionFailed[isZh ? 'zh' : 'en'] 
      });
    }
  };

  // 保存配置
  const handleSave = () => {
    onSave(config);
    onClose();
  };

  // 渲染凭证配置表单
  const renderCredentialForm = () => {
    switch (config.credential_type) {
      case 'api_key':
        return (
          <div className="space-y-4">
            <div>
              <Label htmlFor="api_key">{TEXT.apiKey[isZh ? 'zh' : 'en']}</Label>
              <div className="relative">
                <Input
                  id="api_key"
                  type={showSecrets ? 'text' : 'password'}
                  value={config.api_key}
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => setConfig({ ...config, api_key: e.target.value })}
                  placeholder={TEXT.enterApiKey[isZh ? 'zh' : 'en']}
                />
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="absolute right-2 top-1/2 transform -translate-y-1/2"
                  onClick={() => setShowSecrets(!showSecrets)}
                >
                  {showSecrets ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                </Button>
              </div>
            </div>
            
            {config.base_url && (
              <div>
                <Label htmlFor="base_url">{TEXT.baseUrl[isZh ? 'zh' : 'en']}</Label>
                <Input
                  id="base_url"
                  value={config.base_url}
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => setConfig({ ...config, base_url: e.target.value })}
                  placeholder={TEXT.baseUrlPlaceholder[isZh ? 'zh' : 'en']}
                />
              </div>
            )}
          </div>
        );

      case 'oauth2':
        return (
          <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <Label htmlFor="client_id">{TEXT.clientId[isZh ? 'zh' : 'en']}</Label>
                <Input
                  id="client_id"
                  value={config.client_id}
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => setConfig({ ...config, client_id: e.target.value })}
                  placeholder={TEXT.enterClientId[isZh ? 'zh' : 'en']}
                />
              </div>
              <div>
                <Label htmlFor="client_secret">{TEXT.clientSecret[isZh ? 'zh' : 'en']}</Label>
                <div className="relative">
                  <Input
                    id="client_secret"
                    type={showSecrets ? 'text' : 'password'}
                    value={config.client_secret}
                    onChange={(e: React.ChangeEvent<HTMLInputElement>) => setConfig({ ...config, client_secret: e.target.value })}
                    placeholder={TEXT.enterClientSecret[isZh ? 'zh' : 'en']}
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="absolute right-2 top-1/2 transform -translate-y-1/2"
                    onClick={() => setShowSecrets(!showSecrets)}
                  >
                    {showSecrets ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                  </Button>
                </div>
              </div>
            </div>
            
            <div>
              <Label htmlFor="redirect_uri">{TEXT.redirectUri[isZh ? 'zh' : 'en']}</Label>
              <Input
                id="redirect_uri"
                value={`${window.location.origin}/console/integrations/oauth/callback`}
                readOnly
                className="bg-gray-50"
              />
              <p className="text-xs text-gray-500 mt-1">
                {isZh ? '请将此URL配置到OAuth应用的回调地址中' : 'Please configure this URL as the callback address in your OAuth application'}
              </p>
            </div>
          </div>
        );

      default:
        return (
          <div className="text-center py-8 text-gray-500">
            <Shield className="w-12 h-12 mx-auto mb-4 opacity-50" />
            <p>{isZh ? '不支持的认证类型' : 'Unsupported authentication type'}</p>
          </div>
        );
    }
  };

  // 渲染操作配置
  const renderActionsConfig = () => (
    <div className="space-y-4">
      <div>
        <Label>{isZh ? '可用操作' : 'Available Actions'}</Label>
        <div className="grid grid-cols-2 gap-2 mt-2">
          {integration.actions?.map((action: string) => (
            <div key={action} className="flex items-center space-x-2">
              <input
                type="checkbox"
                id={action}
                checked={config.actions.includes(action)}
                onChange={(e: React.ChangeEvent<HTMLInputElement>) => {
                  if (e.target.checked) {
                    setConfig({ ...config, actions: [...config.actions, action] });
                  } else {
                    setConfig({ 
                      ...config, 
                      actions: config.actions.filter(a => a !== action) 
                    });
                  }
                }}
              />
              <Label htmlFor={action} className="text-sm">{action}</Label>
            </div>
          ))}
        </div>
      </div>
    </div>
  );

  // 渲染参数配置
  const renderParametersConfig = () => (
    <div className="space-y-4">
      <div>
        <Label>自定义参数</Label>
        <div className="space-y-2 mt-2">
          {Object.entries(config.parameters).map(([key, value]) => (
            <div key={key} className="flex gap-2">
              <Input
                value={key}
                onChange={(e: React.ChangeEvent<HTMLInputElement>) => {
                  const newParams = { ...config.parameters };
                  delete newParams[key];
                  newParams[e.target.value] = value;
                  setConfig({ ...config, parameters: newParams });
                }}
                placeholder={TEXT.parameterName[isZh ? 'zh' : 'en']}
                className="flex-1"
              />
              <Input
                value={String(value)}
                onChange={(e: React.ChangeEvent<HTMLInputElement>) => setConfig({
                  ...config,
                  parameters: { ...config.parameters, [key]: e.target.value }
                })}
                placeholder={TEXT.parameterValue[isZh ? 'zh' : 'en']}
                className="flex-1"
              />
              <Button
                variant="outline"
                size="sm"
                onClick={() => {
                  const newParams = { ...config.parameters };
                  delete newParams[key];
                  setConfig({ ...config, parameters: newParams });
                }}
              >
                删除
              </Button>
            </div>
          ))}
          <Button
            variant="outline"
            size="sm"
            onClick={() => setConfig({
              ...config,
              parameters: { ...config.parameters, '': '' }
            })}
            className="w-full"
          >
            {TEXT.addParameter[isZh ? 'zh' : 'en']}
          </Button>
        </div>
      </div>
    </div>
  );

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-2xl max-h-[80vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <integration.icon className="w-5 h-5" />
            {TEXT.configuration[isZh ? 'zh' : 'en']} {integration.name} {isZh ? '集成' : 'Integration'}
          </DialogTitle>
        </DialogHeader>

        <Tabs defaultValue="credentials" className="w-full">
          <TabsList className="grid w-full grid-cols-3">
            <TabsTrigger value="credentials">{TEXT.credentials[isZh ? 'zh' : 'en']}</TabsTrigger>
            <TabsTrigger value="actions">{TEXT.actions[isZh ? 'zh' : 'en']}</TabsTrigger>
            <TabsTrigger value="parameters">{TEXT.parameters[isZh ? 'zh' : 'en']}</TabsTrigger>
          </TabsList>

          <TabsContent value="credentials" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-lg">{TEXT.credentials[isZh ? 'zh' : 'en']}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div>
                    <Label htmlFor="credential_type">{TEXT.credentialType[isZh ? 'zh' : 'en']}</Label>
                    <Select
                      value={config.credential_type}
                      onValueChange={(value: string) => setConfig({ ...config, credential_type: value })}
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="api_key">{TEXT.apiKey[isZh ? 'zh' : 'en']}</SelectItem>
                        <SelectItem value="oauth2">{TEXT.oauth2[isZh ? 'zh' : 'en']}</SelectItem>
                                <SelectItem value="basic">{TEXT.basicAuth[isZh ? 'zh' : 'en']}</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>

                  {renderCredentialForm()}

                  {/* 测试连接 */}
                  <div className="pt-4 border-t">
                    <div className="flex items-center justify-between">
                      <div>
                        <h4 className="font-medium">{TEXT.connectionTest[isZh ? 'zh' : 'en']}</h4>
                        <p className="text-sm text-gray-500">{TEXT.verifyConfiguration[isZh ? 'zh' : 'en']}</p>
                      </div>
                      <Button
                        onClick={handleTestConnection}
                        disabled={testResult.status === 'testing'}
                        variant="outline"
                      >
                        {testResult.status === 'testing' ? (
                          <>
                            <TestTube className="w-4 h-4 mr-2 animate-spin" />
                            {isZh ? '测试中...' : 'Testing...'}
                          </>
                        ) : (
                          <>
                            <TestTube className="w-4 h-4 mr-2" />
                            {TEXT.testConnection[isZh ? 'zh' : 'en']}
                          </>
                        )}
                      </Button>
                    </div>

                    {testResult.status !== 'idle' && (
                      <div className={`mt-2 p-3 rounded-md flex items-center gap-2 ${
                        testResult.status === 'success' 
                          ? 'bg-green-50 text-green-700' 
                          : testResult.status === 'error'
                          ? 'bg-red-50 text-red-700'
                          : 'bg-blue-50 text-blue-700'
                      }`}>
                        {testResult.status === 'success' && <CheckCircle className="w-4 h-4" />}
                        {testResult.status === 'error' && <AlertCircle className="w-4 h-4" />}
                        {testResult.status === 'testing' && <TestTube className="w-4 h-4 animate-spin" />}
                        <span className="text-sm">{testResult.message}</span>
                      </div>
                    )}
                  </div>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="actions" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-lg">{TEXT.actionSettings[isZh ? 'zh' : 'en']}</CardTitle>
              </CardHeader>
              <CardContent>
                {renderActionsConfig()}
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="parameters" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-lg">{TEXT.parameters[isZh ? 'zh' : 'en']}</CardTitle>
              </CardHeader>
              <CardContent>
                {renderParametersConfig()}
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>

        <div className="flex justify-end gap-2 pt-4 border-t">
            <Button variant="outline" onClick={onClose}>
              {TEXT.cancel[isZh ? 'zh' : 'en']}
            </Button>
          <Button 
            onClick={handleSave}
            disabled={!config.api_key && !config.client_id}
          >
            {TEXT.saveConfiguration[isZh ? 'zh' : 'en']}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
};

export default IntegrationConfigModal;

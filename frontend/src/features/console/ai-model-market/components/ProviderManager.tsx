// Provider Manager Component
// Manages AI provider configurations in Bifrost
import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Server,
  Key,
  Plus,
  Trash2,
  Edit2,
  CheckCircle,
  XCircle,
  RefreshCw,
  Globe,
  Settings,
  ChevronDown,
  ChevronUp,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog';
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from '@/components/ui/accordion';
import { useToast } from '@/hooks/use-toast';
import { bifrostApi, type ProviderConfig, type BifrostKey } from '@/services/api/bifrost';

interface ProviderFormData {
  provider: string;
  baseUrl: string;
  apiKey: string;
  models: string;
  name: string;
}

const defaultFormData: ProviderFormData = {
  provider: '',
  baseUrl: 'http://192.168.15.239:4000/v1',
  apiKey: '',
  models: '',
  name: '',
};

// Predefined provider templates
const providerTemplates = [
  { name: 'LiteLLM OpenAI', provider: 'litellm-openai', baseUrl: 'http://192.168.15.239:4000/v1' },
  { name: 'LiteLLM Proxy', provider: 'litellm-proxy', baseUrl: 'http://192.168.15.239:4000' },
  { name: 'OpenAI', provider: 'openai', baseUrl: 'https://api.openai.com/v1' },
  { name: 'Anthropic', provider: 'anthropic', baseUrl: 'https://api.anthropic.com' },
  { name: 'Custom', provider: 'custom', baseUrl: '' },
];

export function ProviderManager() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [isAddDialogOpen, setIsAddDialogOpen] = useState(false);
  const [isEditDialogOpen, setIsEditDialogOpen] = useState(false);
  const [selectedProvider, setSelectedProvider] = useState<string | null>(null);
  const [formData, setFormData] = useState<ProviderFormData>(defaultFormData);
  const [expandedProvider, setExpandedProvider] = useState<string | null>(null);

  // Fetch providers
  const { data: providersData, isLoading } = useQuery({
    queryKey: ['bifrost-providers'],
    queryFn: bifrostApi.listProviders,
  });

  // Add provider mutation
  const addProviderMutation = useMutation({
    mutationFn: (config: ProviderConfig) => bifrostApi.addProvider(config),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['bifrost-providers'] });
      setIsAddDialogOpen(false);
      setFormData(defaultFormData);
      toast({
        title: 'Provider Added',
        description: 'The provider has been successfully configured.',
      });
    },
    onError: (error: Error) => {
      toast({
        title: 'Failed to Add Provider',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  // Delete provider mutation
  const deleteProviderMutation = useMutation({
    mutationFn: (provider: string) => bifrostApi.deleteProvider(provider),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['bifrost-providers'] });
      toast({
        title: 'Provider Deleted',
        description: 'The provider has been removed.',
      });
    },
    onError: (error: Error) => {
      toast({
        title: 'Failed to Delete Provider',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const handleAddProvider = () => {
    const modelsList = formData.models
      .split(',')
      .map(m => m.trim())
      .filter(m => m.length > 0);

    const config: ProviderConfig = {
      provider: formData.provider,
      keys: [{
        name: formData.name || 'default',
        value: formData.apiKey,
        models: modelsList.length > 0 ? modelsList : undefined,
        weight: 100,
        enabled: true,
      }],
      network_config: {
        base_url: formData.baseUrl,
        default_request_timeout_in_seconds: 30,
        max_retries: 3,
      },
      concurrency_and_buffer_size: {
        concurrency: 100,
        buffer_size: 500,
      },
    };

    addProviderMutation.mutate(config);
  };

  const handleDeleteProvider = (provider: string) => {
    if (confirm(`Are you sure you want to delete provider "${provider}"?`)) {
      deleteProviderMutation.mutate(provider);
    }
  };

  const handleTemplateSelect = (template: typeof providerTemplates[0]) => {
    setFormData(prev => ({
      ...prev,
      provider: template.provider,
      baseUrl: template.baseUrl,
    }));
  };

  const providers = providersData?.providers || [];

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold text-white">AI Providers</h2>
          <p className="text-gray-400 mt-1">
            Manage your AI model providers and API keys
          </p>
        </div>
        <Dialog open={isAddDialogOpen} onOpenChange={setIsAddDialogOpen}>
          <DialogTrigger asChild>
            <Button className="bg-blue-600 hover:bg-blue-700">
              <Plus className="w-4 h-4 mr-2" />
              Add Provider
            </Button>
          </DialogTrigger>
          <DialogContent className="max-w-2xl bg-slate-900 border-slate-700 text-white">
            <DialogHeader>
              <DialogTitle>Add AI Provider</DialogTitle>
              <DialogDescription className="text-gray-400">
                Configure a new AI model provider in Bifrost
              </DialogDescription>
            </DialogHeader>

            <div className="space-y-4 py-4">
              {/* Provider Templates */}
              <div className="space-y-2">
                <Label>Quick Templates</Label>
                <div className="flex flex-wrap gap-2">
                  {providerTemplates.map(template => (
                    <Button
                      key={template.provider}
                      variant="outline"
                      size="sm"
                      onClick={() => handleTemplateSelect(template)}
                      className="border-slate-600 hover:bg-slate-800"
                    >
                      {template.name}
                    </Button>
                  ))}
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label htmlFor="provider">Provider ID</Label>
                  <Input
                    id="provider"
                    value={formData.provider}
                    onChange={e => setFormData(prev => ({ ...prev, provider: e.target.value }))}
                    placeholder="e.g., litellm-openai"
                    className="bg-slate-800 border-slate-700"
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="name">Key Name</Label>
                  <Input
                    id="name"
                    value={formData.name}
                    onChange={e => setFormData(prev => ({ ...prev, name: e.target.value }))}
                    placeholder="e.g., default"
                    className="bg-slate-800 border-slate-700"
                  />
                </div>
              </div>

              <div className="space-y-2">
                <Label htmlFor="baseUrl">Base URL</Label>
                <Input
                  id="baseUrl"
                  value={formData.baseUrl}
                  onChange={e => setFormData(prev => ({ ...prev, baseUrl: e.target.value }))}
                  placeholder="https://api.example.com/v1"
                  className="bg-slate-800 border-slate-700"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="apiKey">API Key</Label>
                <Input
                  id="apiKey"
                  type="password"
                  value={formData.apiKey}
                  onChange={e => setFormData(prev => ({ ...prev, apiKey: e.target.value }))}
                  placeholder="sk-..."
                  className="bg-slate-800 border-slate-700"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="models">
                  Models (comma-separated, optional)
                </Label>
                <Input
                  id="models"
                  value={formData.models}
                  onChange={e => setFormData(prev => ({ ...prev, models: e.target.value }))}
                  placeholder="gpt-4o, gpt-4o-mini, claude-3-opus"
                  className="bg-slate-800 border-slate-700"
                />
              </div>
            </div>

            <DialogFooter>
              <Button
                variant="outline"
                onClick={() => setIsAddDialogOpen(false)}
                className="border-slate-600"
              >
                Cancel
              </Button>
              <Button
                onClick={handleAddProvider}
                disabled={!formData.provider || !formData.apiKey || addProviderMutation.isPending}
                className="bg-blue-600 hover:bg-blue-700"
              >
                {addProviderMutation.isPending ? (
                  <RefreshCw className="w-4 h-4 mr-2 animate-spin" />
                ) : (
                  <Plus className="w-4 h-4 mr-2" />
                )}
                Add Provider
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>

      {/* Providers List */}
      {isLoading ? (
        <div className="space-y-4">
          {[1, 2, 3].map(i => (
            <Card key={i} className="bg-slate-900/50 border-slate-700">
              <CardContent className="p-6">
                <div className="animate-pulse flex items-center space-x-4">
                  <div className="w-12 h-12 bg-slate-700 rounded-lg" />
                  <div className="flex-1 space-y-2">
                    <div className="h-4 bg-slate-700 rounded w-1/4" />
                    <div className="h-3 bg-slate-700 rounded w-1/2" />
                  </div>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      ) : providers.length === 0 ? (
        <Card className="bg-slate-900/50 border-slate-700">
          <CardContent className="p-12 text-center">
            <Server className="w-16 h-16 text-gray-600 mx-auto mb-4" />
            <h3 className="text-xl font-semibold text-white mb-2">No Providers Configured</h3>
            <p className="text-gray-400 mb-6">
              Add your first AI provider to start using models through Bifrost
            </p>
            <Button
              onClick={() => setIsAddDialogOpen(true)}
              className="bg-blue-600 hover:bg-blue-700"
            >
              <Plus className="w-4 h-4 mr-2" />
              Add Your First Provider
            </Button>
          </CardContent>
        </Card>
      ) : (
        <div className="space-y-4">
          <AnimatePresence>
            {providers.map((provider, index) => (
              <motion.div
                key={provider.name}
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -20 }}
                transition={{ delay: index * 0.1 }}
              >
                <Card className="bg-slate-900/50 border-slate-700 overflow-hidden">
                  <CardContent className="p-0">
                    {/* Provider Header */}
                    <div
                      className="p-6 flex items-center justify-between cursor-pointer hover:bg-slate-800/50 transition-colors"
                      onClick={() => setExpandedProvider(
                        expandedProvider === provider.name ? null : provider.name
                      )}
                    >
                      <div className="flex items-center gap-4">
                        <div className="w-12 h-12 rounded-lg bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center">
                          <Server className="w-6 h-6 text-white" />
                        </div>
                        <div>
                          <h3 className="text-lg font-semibold text-white">{provider.name}</h3>
                          <div className="flex items-center gap-2 mt-1">
                            <Badge
                              variant={provider.provider_status === 'active' ? 'default' : 'destructive'}
                              className="text-xs"
                            >
                              {provider.provider_status === 'active' ? (
                                <CheckCircle className="w-3 h-3 mr-1" />
                              ) : (
                                <XCircle className="w-3 h-3 mr-1" />
                              )}
                              {provider.provider_status}
                            </Badge>
                            <span className="text-gray-400 text-sm">
                              {provider.keys?.length || 0} key(s)
                            </span>
                            {provider.network_config?.base_url && (
                              <span className="text-gray-500 text-sm flex items-center">
                                <Globe className="w-3 h-3 mr-1" />
                                {provider.network_config.base_url}
                              </span>
                            )}
                          </div>
                        </div>
                      </div>
                      <div className="flex items-center gap-2">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={e => {
                            e.stopPropagation();
                            handleDeleteProvider(provider.name);
                          }}
                          disabled={deleteProviderMutation.isPending}
                          className="text-red-400 hover:text-red-300 hover:bg-red-500/10"
                        >
                          <Trash2 className="w-4 h-4" />
                        </Button>
                        {expandedProvider === provider.name ? (
                          <ChevronUp className="w-5 h-5 text-gray-400" />
                        ) : (
                          <ChevronDown className="w-5 h-5 text-gray-400" />
                        )}
                      </div>
                    </div>

                    {/* Expanded Details */}
                    <AnimatePresence>
                      {expandedProvider === provider.name && (
                        <motion.div
                          initial={{ height: 0, opacity: 0 }}
                          animate={{ height: 'auto', opacity: 1 }}
                          exit={{ height: 0, opacity: 0 }}
                          className="border-t border-slate-700"
                        >
                          <div className="p-6 space-y-6">
                            {/* Keys Section */}
                            <div>
                              <h4 className="text-sm font-medium text-gray-300 mb-3 flex items-center">
                                <Key className="w-4 h-4 mr-2" />
                                API Keys
                              </h4>
                              <div className="space-y-2">
                                {provider.keys?.map((key, idx) => (
                                  <div
                                    key={idx}
                                    className="flex items-center justify-between p-3 bg-slate-800/50 rounded-lg"
                                  >
                                    <div className="flex items-center gap-3">
                                      <span className="text-white font-medium">{key.name}</span>
                                      {key.models && key.models.length > 0 && (
                                        <div className="flex gap-1">
                                          {key.models.slice(0, 3).map(model => (
                                            <Badge
                                              key={model}
                                              variant="secondary"
                                              className="text-xs bg-slate-700"
                                            >
                                              {model}
                                            </Badge>
                                          ))}
                                          {key.models.length > 3 && (
                                            <Badge variant="secondary" className="text-xs bg-slate-700">
                                              +{key.models.length - 3}
                                            </Badge>
                                          )}
                                        </div>
                                      )}
                                    </div>
                                    <div className="flex items-center gap-2">
                                      <Switch
                                        checked={key.enabled !== false}
                                        disabled
                                        className="data-[state=checked]:bg-green-500"
                                      />
                                      <span className="text-gray-400 text-sm">
                                        Weight: {key.weight || 100}
                                      </span>
                                    </div>
                                  </div>
                                ))}
                              </div>
                            </div>

                            {/* Network Config */}
                            {provider.network_config && (
                              <div>
                                <h4 className="text-sm font-medium text-gray-300 mb-3 flex items-center">
                                  <Settings className="w-4 h-4 mr-2" />
                                  Network Configuration
                                </h4>
                                <div className="grid grid-cols-2 gap-4 text-sm">
                                  <div className="p-3 bg-slate-800/50 rounded-lg">
                                    <span className="text-gray-400">Base URL</span>
                                    <p className="text-white font-mono mt-1">
                                      {provider.network_config.base_url || 'Default'}
                                    </p>
                                  </div>
                                  <div className="p-3 bg-slate-800/50 rounded-lg">
                                    <span className="text-gray-400">Timeout</span>
                                    <p className="text-white mt-1">
                                      {provider.network_config.default_request_timeout_in_seconds || 30}s
                                    </p>
                                  </div>
                                </div>
                              </div>
                            )}
                          </div>
                        </motion.div>
                      )}
                    </AnimatePresence>
                  </CardContent>
                </Card>
              </motion.div>
            ))}
          </AnimatePresence>
        </div>
      )}
    </div>
  );
}

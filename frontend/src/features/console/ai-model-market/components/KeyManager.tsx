// Key Manager Component
// Manages user's API keys for accessing AI models
import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { motion, AnimatePresence } from 'framer-motion';
import {
  Key,
  Plus,
  Trash2,
  Copy,
  Eye,
  EyeOff,
  CheckCircle,
  XCircle,
  RefreshCw,
  Shield,
  Clock,
  BarChart3,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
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
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { useToast } from '@/hooks/use-toast';
import { bifrostApi } from '@/services/api/bifrost';

export interface UserKey {
  id: string;
  name: string;
  key: string;
  provider: string;
  allowedModels: string[];
  usage: {
    totalRequests: number;
    totalTokens: number;
  };
  enabled: boolean;
  createdAt: string;
  lastUsed?: string;
}

interface KeyFormData {
  name: string;
  provider: string;
  allowedModels: string[];
  customKey?: string;
  useCustomKey: boolean;
}

const defaultFormData: KeyFormData = {
  name: '',
  provider: '',
  allowedModels: [],
  customKey: '',
  useCustomKey: false,
};

export function KeyManager() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [isAddDialogOpen, setIsAddDialogOpen] = useState(false);
  const [formData, setFormData] = useState<KeyFormData>(defaultFormData);
  const [revealedKeys, setRevealedKeys] = useState<Set<string>>(new Set());
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  // Fetch providers for dropdown
  const { data: providersData } = useQuery({
    queryKey: ['bifrost-providers'],
    queryFn: bifrostApi.listProviders,
  });

  // Fetch models for dropdown
  const { data: modelsData } = useQuery({
    queryKey: ['bifrost-models'],
    queryFn: bifrostApi.listModels,
  });

  // Mock user keys (in production, this would come from your backend)
  const [userKeys, setUserKeys] = useState<UserKey[]>([
    {
      id: 'key-001',
      name: 'Development Key',
      key: 'sk-gaas-dev-xxxxxxxxxxxxxxxx',
      provider: 'litellm-proxy',
      allowedModels: ['gpt-4o', 'claude-3-opus'],
      usage: { totalRequests: 1250, totalTokens: 450000 },
      enabled: true,
      createdAt: '2024-03-15T10:30:00Z',
      lastUsed: '2024-03-31T08:45:00Z',
    },
  ]);

  const providers = providersData?.providers || [];
  const models = modelsData?.data || [];

  // Create key mutation
  const createKeyMutation = useMutation({
    mutationFn: async (data: KeyFormData) => {
      // In production, this would call your backend API
      const newKey: UserKey = {
        id: `key-${Date.now()}`,
        name: data.name,
        key: data.useCustomKey
          ? data.customKey!
          : `sk-gaas-${Math.random().toString(36).substring(2, 15)}`,
        provider: data.provider,
        allowedModels: data.allowedModels,
        usage: { totalRequests: 0, totalTokens: 0 },
        enabled: true,
        createdAt: new Date().toISOString(),
      };
      return newKey;
    },
    onSuccess: (newKey) => {
      setUserKeys([...userKeys, newKey]);
      setIsAddDialogOpen(false);
      setFormData(defaultFormData);
      toast({
        title: 'API Key Created',
        description: 'Your new API key has been generated successfully.',
      });
    },
    onError: (error: Error) => {
      toast({
        title: 'Failed to Create Key',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  // Delete key
  const deleteKey = (keyId: string) => {
    if (confirm('Are you sure you want to delete this API key? This action cannot be undone.')) {
      setUserKeys(userKeys.filter(k => k.id !== keyId));
      toast({
        title: 'API Key Deleted',
        description: 'The API key has been permanently deleted.',
      });
    }
  };

  // Toggle key visibility
  const toggleKeyVisibility = (keyId: string) => {
    const newRevealed = new Set(revealedKeys);
    if (newRevealed.has(keyId)) {
      newRevealed.delete(keyId);
    } else {
      newRevealed.add(keyId);
    }
    setRevealedKeys(newRevealed);
  };

  // Copy key to clipboard
  const copyKey = async (key: string, keyId: string) => {
    try {
      await navigator.clipboard.writeText(key);
      setCopiedKey(keyId);
      setTimeout(() => setCopiedKey(null), 2000);
      toast({
        title: 'Copied to Clipboard',
        description: 'API key has been copied.',
      });
    } catch {
      toast({
        title: 'Copy Failed',
        description: 'Failed to copy API key.',
        variant: 'destructive',
      });
    }
  };

  // Toggle key enabled state
  const toggleKeyEnabled = (keyId: string) => {
    setUserKeys(userKeys.map(k =>
      k.id === keyId ? { ...k, enabled: !k.enabled } : k
    ));
  };

  const handleCreateKey = () => {
    if (!formData.name || !formData.provider) {
      toast({
        title: 'Missing Required Fields',
        description: 'Please fill in all required fields.',
        variant: 'destructive',
      });
      return;
    }
    createKeyMutation.mutate(formData);
  };

  // Mask key for display
  const maskKey = (key: string) => {
    if (key.length <= 8) return '****';
    return key.substring(0, 8) + '************************';
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold text-white">My API Keys</h2>
          <p className="text-gray-400 mt-1">
            Manage your API keys for accessing AI models
          </p>
        </div>
        <Dialog open={isAddDialogOpen} onOpenChange={setIsAddDialogOpen}>
          <DialogTrigger asChild>
            <Button className="bg-blue-600 hover:bg-blue-700">
              <Plus className="w-4 h-4 mr-2" />
              Create Key
            </Button>
          </DialogTrigger>
          <DialogContent className="max-w-2xl bg-slate-900 border-slate-700 text-white">
            <DialogHeader>
              <DialogTitle>Create API Key</DialogTitle>
              <DialogDescription className="text-gray-400">
                Create a new API key to access AI models through Bifrost
              </DialogDescription>
            </DialogHeader>

            <div className="space-y-4 py-4">
              <div className="space-y-2">
                <Label htmlFor="key-name">Key Name <span className="text-red-400">*</span></Label>
                <Input
                  id="key-name"
                  value={formData.name}
                  onChange={e => setFormData(prev => ({ ...prev, name: e.target.value }))}
                  placeholder="e.g., Production Key"
                  className="bg-slate-800 border-slate-700"
                />
              </div>

              <div className="space-y-2">
                <Label>Provider <span className="text-red-400">*</span></Label>
                <Select
                  value={formData.provider}
                  onValueChange={value => setFormData(prev => ({ ...prev, provider: value }))}
                >
                  <SelectTrigger className="bg-slate-800 border-slate-700">
                    <SelectValue placeholder="Select a provider" />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-800 border-slate-700">
                    {providers.map(provider => (
                      <SelectItem key={provider.name} value={provider.name}>
                        {provider.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label>Allowed Models</Label>
                <Select
                  value={formData.allowedModels[0] || 'all'}
                  onValueChange={value => setFormData(prev => ({
                    ...prev,
                    allowedModels: value === 'all' ? [] : [value]
                  }))}
                >
                  <SelectTrigger className="bg-slate-800 border-slate-700">
                    <SelectValue placeholder="All models" />
                  </SelectTrigger>
                  <SelectContent className="bg-slate-800 border-slate-700 max-h-60">
                    <SelectItem value="all">All models</SelectItem>
                    {models.map(model => (
                      <SelectItem key={model.id} value={model.id}>
                        {model.id}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="flex items-center gap-3 p-4 bg-slate-800/50 rounded-lg">
                <Switch
                  checked={formData.useCustomKey}
                  onCheckedChange={checked => setFormData(prev => ({ ...prev, useCustomKey: checked }))}
                />
                <div>
                  <Label className="text-gray-300">Use Custom API Key</Label>
                  <p className="text-sm text-gray-500">
                    Use your own API key instead of generating one
                  </p>
                </div>
              </div>

              {formData.useCustomKey && (
                <div className="space-y-2">
                  <Label htmlFor="custom-key">Custom API Key</Label>
                  <Input
                    id="custom-key"
                    type="password"
                    value={formData.customKey}
                    onChange={e => setFormData(prev => ({ ...prev, customKey: e.target.value }))}
                    placeholder="sk-..."
                    className="bg-slate-800 border-slate-700"
                  />
                </div>
              )}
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
                onClick={handleCreateKey}
                disabled={!formData.name || !formData.provider || createKeyMutation.isPending}
                className="bg-blue-600 hover:bg-blue-700"
              >
                {createKeyMutation.isPending ? (
                  <RefreshCw className="w-4 h-4 mr-2 animate-spin" />
                ) : (
                  <Key className="w-4 h-4 mr-2" />
                )}
                Create Key
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>

      {/* Keys List */}
      <div className="space-y-4">
        <AnimatePresence>
          {userKeys.map((key, index) => (
            <motion.div
              key={key.id}
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              exit={{ opacity: 0, y: -20 }}
              transition={{ delay: index * 0.1 }}
            >
              <Card className="bg-slate-900/50 border-slate-700">
                <CardContent className="p-6">
                  <div className="flex items-start justify-between">
                    <div className="flex-1">
                      <div className="flex items-center gap-3 mb-2">
                        <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-amber-500 to-orange-600
                                        flex items-center justify-center">
                          <Key className="w-5 h-5 text-white" />
                        </div>
                        <div>
                          <h3 className="text-lg font-semibold text-white">{key.name}</h3>
                          <div className="flex items-center gap-2">
                            <Badge variant="secondary" className="text-xs bg-slate-800">
                              {key.provider}
                            </Badge>
                            {key.enabled ? (
                              <Badge className="text-xs bg-emerald-500/20 text-emerald-400">
                                <CheckCircle className="w-3 h-3 mr-1" />
                                Active
                              </Badge>
                            ) : (
                              <Badge className="text-xs bg-red-500/20 text-red-400">
                                <XCircle className="w-3 h-3 mr-1" />
                                Disabled
                              </Badge>
                            )}
                          </div>
                        </div>
                      </div>

                      {/* API Key Display */}
                      <div className="flex items-center gap-2 mt-4 p-3 bg-slate-800/50 rounded-lg">
                        <code className="flex-1 text-sm font-mono text-gray-400">
                          {revealedKeys.has(key.id) ? key.key : maskKey(key.key)}
                        </code>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => toggleKeyVisibility(key.id)}
                          className="text-gray-400 hover:text-white"
                        >
                          {revealedKeys.has(key.id) ? (
                            <EyeOff className="w-4 h-4" />
                          ) : (
                            <Eye className="w-4 h-4" />
                          )}
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          onClick={() => copyKey(key.key, key.id)}
                          className="text-gray-400 hover:text-white"
                        >
                          {copiedKey === key.id ? (
                            <CheckCircle className="w-4 h-4 text-emerald-400" />
                          ) : (
                            <Copy className="w-4 h-4" />
                          )}
                        </Button>
                      </div>

                      {/* Stats */}
                      <div className="flex items-center gap-6 mt-4 text-sm text-gray-400">
                        <div className="flex items-center gap-2">
                          <BarChart3 className="w-4 h-4" />
                          <span>{key.usage.totalRequests.toLocaleString()} requests</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <Clock className="w-4 h-4" />
                          <span>Created {new Date(key.createdAt).toLocaleDateString()}</span>
                        </div>
                        {key.lastUsed && (
                          <div className="flex items-center gap-2">
                            <RefreshCw className="w-4 h-4" />
                            <span>Last used {new Date(key.lastUsed).toLocaleDateString()}</span>
                          </div>
                        )}
                      </div>

                      {/* Allowed Models */}
                      {key.allowedModels.length > 0 && (
                        <div className="flex items-center gap-2 mt-3">
                          <Shield className="w-4 h-4 text-gray-500" />
                          <div className="flex gap-1">
                            {key.allowedModels.map(model => (
                              <Badge key={model} variant="outline" className="text-xs border-white/10">
                                {model}
                              </Badge>
                            ))}
                          </div>
                        </div>
                      )}
                    </div>

                    <div className="flex flex-col items-end gap-2">
                      <Switch
                        checked={key.enabled}
                        onCheckedChange={() => toggleKeyEnabled(key.id)}
                        className="data-[state=checked]:bg-emerald-500"
                      />
                      <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => deleteKey(key.id)}
                        className="text-red-400 hover:text-red-300 hover:bg-red-500/10"
                      >
                        <Trash2 className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>
                </CardContent>
              </Card>
            </motion.div>
          ))}
        </AnimatePresence>

        {userKeys.length === 0 && (
          <Card className="bg-slate-900/50 border-slate-700">
            <CardContent className="p-12 text-center">
              <Key className="w-16 h-16 text-gray-600 mx-auto mb-4" />
              <h3 className="text-xl font-semibold text-white mb-2">No API Keys</h3>
              <p className="text-gray-400 mb-6">
                Create your first API key to start using AI models
              </p>
              <Button
                onClick={() => setIsAddDialogOpen(true)}
                className="bg-blue-600 hover:bg-blue-700"
              >
                <Plus className="w-4 h-4 mr-2" />
                Create Your First Key
              </Button>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  );
}

export default KeyManager;

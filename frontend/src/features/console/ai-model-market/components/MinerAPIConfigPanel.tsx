// Miner API Config Panel
// For miners to submit their API endpoints and models to Bifrost
import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import {
  Pickaxe,
  Server,
  Key,
  Globe,
  Layers,
  Plus,
  Trash2,
  CheckCircle,
  AlertCircle,
  Send,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Textarea } from '@/components/ui/textarea';
import { Switch } from '@/components/ui/switch';
import { useToast } from '@/hooks/use-toast';
import { bifrostApi } from '@/services/api/bifrost';

interface MinerAPIConfig {
  name: string;
  endpoint: string;
  apiKey: string;
  models: string[];
  weight: number;
  enabled: boolean;
}

interface ModelInput {
  name: string;
  description: string;
}

export function MinerAPIConfigPanel() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [config, setConfig] = useState<MinerAPIConfig>({
    name: '',
    endpoint: '',
    apiKey: '',
    models: [],
    weight: 100,
    enabled: true,
  });
  const [modelInputs, setModelInputs] = useState<ModelInput[]>([
    { name: '', description: '' },
  ]);

  // Submit miner config to Bifrost
  const submitConfigMutation = useMutation({
    mutationFn: async (data: MinerAPIConfig) => {
      // Generate a unique provider name for this miner
      const providerName = `miner-${data.name.toLowerCase().replace(/[^a-z0-9]/g, '-')}`;

      // Check if provider already exists
      const exists = await bifrostApi.providerExists(providerName);
      if (exists) {
        // Update existing provider
        return bifrostApi.updateProvider(providerName, {
          keys: [{
            name: 'miner-key',
            value: data.apiKey,
            models: data.models,
            weight: data.weight,
            enabled: data.enabled,
          }],
          network_config: {
            base_url: data.endpoint,
            default_request_timeout_in_seconds: 30,
            max_retries: 3,
          },
        });
      } else {
        // Create new provider
        return bifrostApi.addProvider({
          provider: providerName,
          keys: [{
            name: 'miner-key',
            value: data.apiKey,
            models: data.models,
            weight: data.weight,
            enabled: data.enabled,
          }],
          network_config: {
            base_url: data.endpoint,
            default_request_timeout_in_seconds: 30,
            max_retries: 3,
          },
          concurrency_and_buffer_size: {
            concurrency: 100,
            buffer_size: 500,
          },
        });
      }
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['bifrost-providers'] });
      toast({
        title: 'Configuration Submitted',
        description: 'Your miner API has been registered with Bifrost.',
      });
      // Reset form
      setConfig({
        name: '',
        endpoint: '',
        apiKey: '',
        models: [],
        weight: 100,
        enabled: true,
      });
      setModelInputs([{ name: '', description: '' }]);
    },
    onError: (error: Error) => {
      toast({
        title: 'Submission Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const handleAddModel = () => {
    setModelInputs([...modelInputs, { name: '', description: '' }]);
  };

  const handleRemoveModel = (index: number) => {
    setModelInputs(modelInputs.filter((_, i) => i !== index));
  };

  const handleModelChange = (index: number, field: keyof ModelInput, value: string) => {
    const updated = [...modelInputs];
    updated[index][field] = value;
    setModelInputs(updated);
  };

  const handleSubmit = () => {
    const validModels = modelInputs
      .filter(m => m.name.trim())
      .map(m => m.name.trim());

    if (!config.name || !config.endpoint || !config.apiKey || validModels.length === 0) {
      toast({
        title: 'Missing Required Fields',
        description: 'Please fill in all required fields and add at least one model.',
        variant: 'destructive',
      });
      return;
    }

    submitConfigMutation.mutate({
      ...config,
      models: validModels,
    });
  };

  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      className="space-y-6"
    >
      <Card className="bg-slate-900/50 border-slate-700">
        <CardHeader>
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-amber-500 to-orange-600 flex items-center justify-center">
              <Pickaxe className="w-5 h-5 text-white" />
            </div>
            <div>
              <CardTitle className="text-white">Miner API Configuration</CardTitle>
              <CardDescription className="text-gray-400">
                Submit your AI API endpoint and models to the Bifrost gateway
              </CardDescription>
            </div>
          </div>
        </CardHeader>
        <CardContent className="space-y-6">
          {/* Basic Info */}
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-2">
              <Label htmlFor="miner-name" className="text-gray-300">
                Miner Name <span className="text-red-400">*</span>
              </Label>
              <Input
                id="miner-name"
                value={config.name}
                onChange={e => setConfig(prev => ({ ...prev, name: e.target.value }))}
                placeholder="e.g., MyAI-Miner-01"
                className="bg-slate-800 border-slate-700 text-white"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="endpoint" className="text-gray-300">
                API Endpoint <span className="text-red-400">*</span>
              </Label>
              <div className="relative">
                <Globe className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
                <Input
                  id="endpoint"
                  value={config.endpoint}
                  onChange={e => setConfig(prev => ({ ...prev, endpoint: e.target.value }))}
                  placeholder="https://api.yourdomain.com/v1"
                  className="bg-slate-800 border-slate-700 text-white pl-10"
                />
              </div>
            </div>
          </div>

          {/* API Key */}
          <div className="space-y-2">
            <Label htmlFor="api-key" className="text-gray-300">
              API Key <span className="text-red-400">*</span>
            </Label>
            <div className="relative">
              <Key className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-500" />
              <Input
                id="api-key"
                type="password"
                value={config.apiKey}
                onChange={e => setConfig(prev => ({ ...prev, apiKey: e.target.value }))}
                placeholder="sk-..."
                className="bg-slate-800 border-slate-700 text-white pl-10"
              />
            </div>
          </div>

          {/* Models */}
          <div className="space-y-3">
            <div className="flex items-center justify-between">
              <Label className="text-gray-300 flex items-center">
                <Layers className="w-4 h-4 mr-2" />
                Supported Models <span className="text-red-400 ml-1">*</span>
              </Label>
              <Button
                variant="outline"
                size="sm"
                onClick={handleAddModel}
                className="border-slate-600 text-gray-300 hover:bg-slate-800"
              >
                <Plus className="w-4 h-4 mr-1" />
                Add Model
              </Button>
            </div>

            <div className="space-y-3">
              {modelInputs.map((model, index) => (
                <motion.div
                  key={index}
                  initial={{ opacity: 0, x: -20 }}
                  animate={{ opacity: 1, x: 0 }}
                  className="flex gap-3"
                >
                  <Input
                    value={model.name}
                    onChange={e => handleModelChange(index, 'name', e.target.value)}
                    placeholder="Model name (e.g., gpt-4o)"
                    className="bg-slate-800 border-slate-700 text-white flex-1"
                  />
                  <Input
                    value={model.description}
                    onChange={e => handleModelChange(index, 'description', e.target.value)}
                    placeholder="Description (optional)"
                    className="bg-slate-800 border-slate-700 text-white flex-1"
                  />
                  {modelInputs.length > 1 && (
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => handleRemoveModel(index)}
                      className="text-red-400 hover:text-red-300 hover:bg-red-500/10"
                    >
                      <Trash2 className="w-4 h-4" />
                    </Button>
                  )}
                </motion.div>
              ))}
            </div>
          </div>

          {/* Advanced Settings */}
          <div className="grid grid-cols-2 gap-4 p-4 bg-slate-800/30 rounded-lg">
            <div className="space-y-2">
              <Label htmlFor="weight" className="text-gray-300">
                Load Balance Weight
              </Label>
              <Input
                id="weight"
                type="number"
                min={1}
                max={1000}
                value={config.weight}
                onChange={e => setConfig(prev => ({ ...prev, weight: parseInt(e.target.value) || 100 }))}
                className="bg-slate-800 border-slate-700 text-white"
              />
              <p className="text-xs text-gray-500">
                Higher weight = more traffic routed to your API
              </p>
            </div>
            <div className="space-y-2">
              <Label className="text-gray-300">Status</Label>
              <div className="flex items-center gap-3 pt-2">
                <Switch
                  checked={config.enabled}
                  onCheckedChange={checked => setConfig(prev => ({ ...prev, enabled: checked }))}
                  className="data-[state=checked]:bg-green-500"
                />
                <span className="text-gray-300">
                  {config.enabled ? 'Enabled' : 'Disabled'}
                </span>
              </div>
            </div>
          </div>

          {/* Info Box */}
          <div className="p-4 bg-blue-500/10 border border-blue-500/20 rounded-lg">
            <div className="flex items-start gap-3">
              <AlertCircle className="w-5 h-5 text-blue-400 mt-0.5" />
              <div className="text-sm text-gray-300">
                <p className="font-medium text-blue-400 mb-1">What happens next?</p>
                <ul className="space-y-1 text-gray-400">
                  <li>• Your API will be registered as a Bifrost provider</li>
                  <li>• Models will be added to the AI Model Market</li>
                  <li>• Users can select your models for chat completion</li>
                  <li>• Traffic will be routed based on your weight setting</li>
                </ul>
              </div>
            </div>
          </div>

          {/* Submit Button */}
          <Button
            onClick={handleSubmit}
            disabled={submitConfigMutation.isPending}
            className="w-full bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-700 hover:to-purple-700"
            size="lg"
          >
            {submitConfigMutation.isPending ? (
              <motion.div
                animate={{ rotate: 360 }}
                transition={{ duration: 1, repeat: Infinity, ease: 'linear' }}
                className="w-5 h-5 border-2 border-white/30 border-t-white rounded-full mr-2"
              />
            ) : (
              <Send className="w-5 h-5 mr-2" />
            )}
            Submit to Bifrost
          </Button>
        </CardContent>
      </Card>
    </motion.div>
  );
}

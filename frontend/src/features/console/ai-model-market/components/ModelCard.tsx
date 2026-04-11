// ModelCard Component
// Displays an AI model with its details and actions
import { motion } from 'framer-motion';
import {
  Brain,
  Zap,
  DollarSign,
  Server,
  Star,
  ExternalLink,
  CheckCircle,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';

export interface ModelCardData {
  id: string;
  name: string;
  provider: string;
  description?: string;
  pricing?: {
    input: number;
    output: number;
  };
  capabilities?: string[];
  isFavorited?: boolean;
  status?: 'active' | 'inactive' | 'error';
}

interface ModelCardProps {
  model: ModelCardData;
  onClick?: () => void;
  onUse?: () => void;
  onFavorite?: () => void;
  index?: number;
}

export function ModelCard({ model, onClick, onUse, onFavorite, index = 0 }: ModelCardProps) {
  // Extract model name from id (format: "provider/model-name")
  const modelName = model.name || model.id.split('/').pop() || model.id;
  const providerName = model.provider || model.id.split('/')[0] || 'unknown';

  // Format price display
  const formatPrice = (price?: number) => {
    if (!price) return 'Free';
    if (price < 0.000001) return 'Free';
    return `$${(price * 1000).toFixed(2)}/1K tokens`;
  };

  // Get provider color
  const getProviderColor = (provider: string) => {
    const colors: Record<string, string> = {
      'openai': 'from-emerald-500 to-teal-500',
      'anthropic': 'from-amber-500 to-orange-500',
      'google': 'from-blue-500 to-cyan-500',
      'gemini': 'from-blue-500 to-cyan-500',
      'mistral': 'from-purple-500 to-pink-500',
      'groq': 'from-red-500 to-pink-500',
      'litellm-proxy': 'from-indigo-500 to-purple-500',
    };
    return colors[provider.toLowerCase()] || 'from-gray-500 to-slate-500';
  };

  // Get provider icon
  const getProviderIcon = (provider: string) => {
    return <Brain className="w-5 h-5 text-white" />;
  };

  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.3, delay: index * 0.05 }}
      className="group"
    >
      <div
        className="relative overflow-hidden rounded-2xl border border-white/10 bg-slate-900/50 backdrop-blur-xl
                   hover:border-white/20 transition-all duration-500 cursor-pointer h-full"
        onClick={onClick}
      >
        {/* Gradient background on hover */}
        <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 via-purple-500/5 to-pink-500/5
                        opacity-0 group-hover:opacity-100 transition-opacity duration-500" />

        <div className="relative z-10 p-6 flex flex-col h-full">
          {/* Header */}
          <div className="flex items-start justify-between mb-4">
            <div className="flex items-center gap-3">
              <div className={`w-12 h-12 rounded-xl bg-gradient-to-r ${getProviderColor(providerName)}
                              flex items-center justify-center shadow-lg`}>
                {getProviderIcon(providerName)}
              </div>
              <div>
                <h3 className="text-lg font-bold text-white line-clamp-1">{modelName}</h3>
                <div className="flex items-center gap-2 mt-1">
                  <Badge variant="secondary" className="text-xs bg-slate-800 text-gray-300">
                    <Server className="w-3 h-3 mr-1" />
                    {providerName}
                  </Badge>
                  {model.status === 'active' && (
                    <CheckCircle className="w-4 h-4 text-emerald-400" />
                  )}
                </div>
              </div>
            </div>
            <TooltipProvider>
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button
                    variant="ghost"
                    size="icon"
                    className={`${model.isFavorited ? 'text-yellow-400' : 'text-gray-500'}
                               hover:text-yellow-400 hover:bg-yellow-400/10`}
                    onClick={(e) => {
                      e.stopPropagation();
                      onFavorite?.();
                    }}
                  >
                    <Star className={`w-5 h-5 ${model.isFavorited ? 'fill-current' : ''}`} />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>
                  <p>{model.isFavorited ? '取消收藏' : '收藏模型'}</p>
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>

          {/* Description */}
          {model.description && (
            <p className="text-gray-400 text-sm mb-4 line-clamp-2 flex-1">
              {model.description}
            </p>
          )}

          {/* Capabilities */}
          {model.capabilities && model.capabilities.length > 0 && (
            <div className="flex flex-wrap gap-1 mb-4">
              {model.capabilities.slice(0, 3).map((cap) => (
                <Badge key={cap} variant="outline" className="text-xs border-white/10 text-gray-400">
                  {cap}
                </Badge>
              ))}
              {model.capabilities.length > 3 && (
                <Badge variant="outline" className="text-xs border-white/10 text-gray-400">
                  +{model.capabilities.length - 3}
                </Badge>
              )}
            </div>
          )}

          {/* Pricing & Stats */}
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-4 text-sm">
              {model.pricing && (
                <div className="flex items-center text-gray-400">
                  <DollarSign className="w-4 h-4 mr-1 text-emerald-400" />
                  <span>{formatPrice(model.pricing.input)}</span>
                </div>
              )}
            </div>
          </div>

          {/* Actions */}
          <div className="flex gap-2 mt-auto">
            <Button
              className="flex-1 bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-700
                         hover:to-purple-700 text-white"
              onClick={(e) => {
                e.stopPropagation();
                onUse?.();
              }}
            >
              <Zap className="w-4 h-4 mr-2" />
              使用此模型
            </Button>
            <Button
              variant="outline"
              size="icon"
              className="border-white/10 hover:bg-white/5"
              onClick={(e) => {
                e.stopPropagation();
                onClick?.();
              }}
            >
              <ExternalLink className="w-4 h-4" />
            </Button>
          </div>
        </div>
      </div>
    </motion.div>
  );
}

export default ModelCard;

import { useLanguage } from '@/context/LanguageContext';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Brain, Sparkles } from 'lucide-react';

export function SimpleAIModelsPage() {
  const { isZh } = useLanguage();

  return (
    <div className="space-y-6 p-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white flex items-center gap-2">
            <Brain className="w-6 h-6 text-purple-400" />
            {isZh ? 'AI 模型市场' : 'AI Model Market'}
          </h1>
          <p className="text-sm text-gray-400 mt-1">
            {isZh ? '发现和部署最先进的 AI 模型' : 'Discover and deploy cutting-edge AI models'}
          </p>
        </div>
      </div>

      <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
        <CardHeader>
          <CardTitle className="text-gray-100 flex items-center gap-2">
            <Sparkles className="w-5 h-5 text-amber-400" />
            {isZh ? '热门模型' : 'Popular Models'}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="text-gray-400">
            {isZh ? 'AI 模型市场正在开发中...' : 'AI Model Market is under development...'}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

export default SimpleAIModelsPage;

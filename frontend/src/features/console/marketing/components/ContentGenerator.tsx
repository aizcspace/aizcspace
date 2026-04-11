import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Loader2, Sparkles, Wand2, Image, FileText } from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import useMarketingStore from '../store/marketingStore';
import { useGenerateCopy, useGeneratePoster } from '../hooks/useMarketing';

const tones = [
  { value: 'professional', label: '专业正式' },
  { value: 'casual', label: '轻松随意' },
  { value: 'humorous', label: '幽默风趣' },
  { value: 'urgent', label: '紧迫促单' },
  { value: 'emotional', label: '情感共鸣' },
];

const goals = [
  { value: 'brand_awareness', label: '品牌认知' },
  { value: 'lead_generation', label: '线索获取' },
  { value: 'sales_conversion', label: '销售转化' },
  { value: 'customer_retention', label: '客户留存' },
  { value: 'product_launch', label: '产品发布' },
];

export function ContentGenerator() {
  const { isZh } = useLanguage();
  const isGenerating = useMarketingStore((state) => state.isGenerating);

  const [activeTab, setActiveTab] = useState<'copy' | 'poster'>('copy');
  const [productName, setProductName] = useState('');
  const [productType, setProductType] = useState('');
  const [targetAudience, setTargetAudience] = useState('');
  const [goal, setGoal] = useState('');
  const [tone, setTone] = useState('professional');
  const [keywords, setKeywords] = useState('');
  const [generatedContent, setGeneratedContent] = useState('');

  const generateCopy = useGenerateCopy();
  const generatePoster = useGeneratePoster();

  const handleGenerate = async () => {
    if (!productName || !productType || !targetAudience || !goal) return;

    const keywordList = keywords.split(',').map((k) => k.trim()).filter(Boolean);

    if (activeTab === 'copy') {
      const result = await generateCopy.mutateAsync({
        product_name: productName,
        product_type: productType,
        target_audience: targetAudience,
        goal,
        tone,
        keywords: keywordList,
      });
      setGeneratedContent(result.data.content);
    } else {
      await generatePoster.mutateAsync({
        product_name: productName,
        product_type: productType,
        target_audience: targetAudience,
        style: tone,
      });
    }
  };

  return (
    <div className="space-y-6">
      {/* Tab Switcher */}
      <div className="flex gap-2">
        <Button
          variant={activeTab === 'copy' ? 'default' : 'outline'}
          onClick={() => setActiveTab('copy')}
          className={activeTab === 'copy' ? 'bg-gradient-to-r from-purple-500 to-pink-500' : ''}
        >
          <FileText className="w-4 h-4 mr-2" />
          {isZh ? '文案生成' : 'Copy Generator'}
        </Button>
        <Button
          variant={activeTab === 'poster' ? 'default' : 'outline'}
          onClick={() => setActiveTab('poster')}
          className={activeTab === 'poster' ? 'bg-gradient-to-r from-purple-500 to-pink-500' : ''}
        >
          <Image className="w-4 h-4 mr-2" />
          {isZh ? '海报生成' : 'Poster Generator'}
        </Button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Input Form */}
        <Card className="bg-slate-900/50 border-white/10">
          <CardHeader>
            <CardTitle className="text-white flex items-center gap-2">
              <Wand2 className="w-5 h-5 text-purple-400" />
              {isZh ? '内容参数' : 'Content Parameters'}
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <Label className="text-gray-300">
                {isZh ? '产品名称' : 'Product Name'} *
              </Label>
              <Input
                value={productName}
                onChange={(e) => setProductName(e.target.value)}
                placeholder={isZh ? '例如：智能手表 Pro' : 'e.g., Smart Watch Pro'}
                className="bg-slate-800/50 border-white/10 text-white"
              />
            </div>

            <div className="space-y-2">
              <Label className="text-gray-300">
                {isZh ? '产品类型' : 'Product Type'} *
              </Label>
              <Input
                value={productType}
                onChange={(e) => setProductType(e.target.value)}
                placeholder={isZh ? '例如：消费电子产品' : 'e.g., Consumer Electronics'}
                className="bg-slate-800/50 border-white/10 text-white"
              />
            </div>

            <div className="space-y-2">
              <Label className="text-gray-300">
                {isZh ? '目标受众' : 'Target Audience'} *
              </Label>
              <Input
                value={targetAudience}
                onChange={(e) => setTargetAudience(e.target.value)}
                placeholder={isZh ? '例如：25-40岁科技爱好者' : 'e.g., 25-40 tech enthusiasts'}
                className="bg-slate-800/50 border-white/10 text-white"
              />
            </div>

            <div className="space-y-2">
              <Label className="text-gray-300">
                {isZh ? '营销目标' : 'Marketing Goal'} *
              </Label>
              <Select value={goal} onValueChange={setGoal}>
                <SelectTrigger className="bg-slate-800/50 border-white/10 text-white">
                  <SelectValue placeholder={isZh ? '选择目标' : 'Select goal'} />
                </SelectTrigger>
                <SelectContent>
                  {goals.map((g) => (
                    <SelectItem key={g.value} value={g.value}>
                      {isZh ? g.label : g.value}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label className="text-gray-300">
                {isZh ? '语气风格' : 'Tone'}
              </Label>
              <Select value={tone} onValueChange={setTone}>
                <SelectTrigger className="bg-slate-800/50 border-white/10 text-white">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {tones.map((t) => (
                    <SelectItem key={t.value} value={t.value}>
                      {isZh ? t.label : t.value}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label className="text-gray-300">
                {isZh ? '关键词 (用逗号分隔)' : 'Keywords (comma separated)'}
              </Label>
              <Input
                value={keywords}
                onChange={(e) => setKeywords(e.target.value)}
                placeholder={isZh ? '创新, 高品质, 限时优惠' : 'innovative, high-quality, limited offer'}
                className="bg-slate-800/50 border-white/10 text-white"
              />
            </div>

            <Button
              onClick={handleGenerate}
              disabled={isGenerating || !productName || !productType || !targetAudience || !goal}
              className="w-full bg-gradient-to-r from-purple-500 via-pink-500 to-rose-500 hover:opacity-90"
            >
              {isGenerating ? (
                <>
                  <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                  {isZh ? '生成中...' : 'Generating...'}
                </>
              ) : (
                <>
                  <Sparkles className="w-4 h-4 mr-2" />
                  {isZh ? '生成内容' : 'Generate Content'}
                </>
              )}
            </Button>
          </CardContent>
        </Card>

        {/* Preview */}
        <Card className="bg-slate-900/50 border-white/10">
          <CardHeader>
            <CardTitle className="text-white flex items-center gap-2">
              <Sparkles className="w-5 h-5 text-pink-400" />
              {isZh ? '生成预览' : 'Generated Preview'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <AnimatePresence mode="wait">
              {generatedContent ? (
                <motion.div
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -20 }}
                  className="space-y-4"
                >
                  <div className="p-4 rounded-lg bg-slate-800/50 border border-white/10">
                    <p className="text-gray-200 whitespace-pre-wrap">{generatedContent}</p>
                  </div>

                  <div className="flex gap-2">
                    <Badge variant="secondary" className="bg-purple-500/20 text-purple-300">
                      {tone}
                    </Badge>
                    <Badge variant="secondary" className="bg-pink-500/20 text-pink-300">
                      {goal}
                    </Badge>
                  </div>

                  <div className="flex gap-2">
                    <Button variant="outline" className="flex-1 border-white/10">
                      {isZh ? '复制' : 'Copy'}
                    </Button>
                    <Button variant="outline" className="flex-1 border-white/10">
                      {isZh ? '优化' : 'Enhance'}
                    </Button>
                    <Button className="flex-1 bg-gradient-to-r from-purple-500 to-pink-500">
                      {isZh ? '保存' : 'Save'}
                    </Button>
                  </div>
                </motion.div>
              ) : (
                <div className="h-64 flex items-center justify-center text-gray-500">
                  <div className="text-center">
                    <Sparkles className="w-12 h-12 mx-auto mb-4 opacity-50" />
                    <p>{isZh ? '填写参数并点击生成' : 'Fill in parameters and click generate'}</p>
                  </div>
                </div>
              )}
            </AnimatePresence>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

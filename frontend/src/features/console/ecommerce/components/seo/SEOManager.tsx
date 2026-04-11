/**
 * SEO管理组件
 * SEO Manager Component
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/hooks/use-toast';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Badge } from '@/components/ui/badge';
import { Progress } from '@/components/ui/progress';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  Search,
  Globe,
  FileText,
  Code,
  Network,
  CheckCircle,
  AlertCircle,
  RefreshCw,
  Download,
  Plus,
  Trash2,
  Edit,
  ExternalLink,
} from 'lucide-react';

// Sitemap 图标不存在，使用 Network 替代
const Sitemap = Network;
import type { SEOSettings, PageSEO, StructuredData } from '../../types/store';

export function SEOManager() {
  const { isZh } = useLanguage();
  const { toast } = useToast();

  const [seoSettings, setSeoSettings] = useState<SEOSettings>({
    global: {
      siteTitle: isZh ? '我的电商店铺' : 'My E-commerce Store',
      siteDescription: isZh ? '提供高品质商品和优质服务' : 'High quality products and excellent service',
      siteKeywords: ['ecommerce', 'shopping', 'online store'],
      titleSeparator: '|',
      titleTemplate: '%s | My Store',
      twitterCard: 'summary_large_image',
      verificationCodes: [],
    },
    pages: [
      {
        pageId: 'home',
        pageType: 'home',
        title: isZh ? '首页' : 'Home',
        description: isZh ? '欢迎来到我们的店铺' : 'Welcome to our store',
        keywords: ['home', 'welcome'],
        noIndex: false,
        noFollow: false,
      },
      {
        pageId: 'products',
        pageType: 'product',
        title: isZh ? '商品列表' : 'Products',
        description: isZh ? '浏览我们的全部商品' : 'Browse all our products',
        keywords: ['products', 'shop'],
        noIndex: false,
        noFollow: false,
      },
    ],
    structuredData: [],
    sitemap: {
      enabled: true,
      includeImages: true,
      changefreq: 'daily',
      priority: 0.5,
      excludePaths: ['/admin', '/checkout'],
    },
    robots: {
      content: 'User-agent: *\nDisallow: /admin\nDisallow: /checkout\nAllow: /',
      allowSitemap: true,
    },
  });

  const [seoScore, setSeoScore] = useState(78);
  const [isAnalyzing, setIsAnalyzing] = useState(false);

  const handleAnalyzeSEO = async () => {
    setIsAnalyzing(true);
    // Simulate analysis
    await new Promise(resolve => setTimeout(resolve, 2000));
    setSeoScore(Math.floor(Math.random() * 20) + 75);
    setIsAnalyzing(false);
    toast({
      title: isZh ? 'SEO分析完成' : 'SEO Analysis Complete',
      description: `${isZh ? '当前得分' : 'Current Score'}: ${seoScore}/100`,
    });
  };

  const handleGenerateSitemap = () => {
    toast({
      title: isZh ? '站点地图已生成' : 'Sitemap Generated',
      description: isZh ? '文件已准备好下载' : 'File is ready for download',
    });
  };

  const updateGlobalSEO = (updates: Partial<SEOSettings['global']>) => {
    setSeoSettings(prev => ({
      ...prev,
      global: { ...prev.global, ...updates },
    }));
  };

  const updatePageSEO = (pageId: string, updates: Partial<PageSEO>) => {
    setSeoSettings(prev => ({
      ...prev,
      pages: prev.pages.map(page =>
        page.pageId === pageId ? { ...page, ...updates } : page
      ),
    }));
  };

  return (
    <div className="space-y-6">
      {/* SEO Score Card */}
      <Card className="bg-slate-800/50 border-white/10">
        <CardContent className="p-6">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className="w-16 h-16 rounded-full bg-gradient-to-br from-orange-500 to-amber-500 flex items-center justify-center">
                <span className="text-2xl font-bold text-white">{seoScore}</span>
              </div>
              <div>
                <h3 className="text-lg font-semibold text-white">
                  {isZh ? 'SEO健康度评分' : 'SEO Health Score'}
                </h3>
                <p className="text-sm text-gray-400">
                  {seoScore >= 80
                    ? (isZh ? '优秀！您的店铺SEO表现良好' : 'Excellent! Your store SEO is performing well')
                    : (isZh ? '需要改进，请查看下方建议' : 'Needs improvement, check suggestions below')}
                </p>
              </div>
            </div>
            <Button
              onClick={handleAnalyzeSEO}
              disabled={isAnalyzing}
              className="bg-orange-500 hover:bg-orange-600"
            >
              <RefreshCw className={`w-4 h-4 mr-2 ${isAnalyzing ? 'animate-spin' : ''}`} />
              {isZh ? '重新分析' : 'Re-analyze'}
            </Button>
          </div>

          <div className="mt-6 space-y-3">
            <div className="flex items-center justify-between text-sm">
              <span className="text-gray-400">{isZh ? '标题优化' : 'Title Optimization'}</span>
              <span className="text-green-400">{isZh ? '良好' : 'Good'}</span>
            </div>
            <Progress value={85} className="h-2 bg-slate-700" />

            <div className="flex items-center justify-between text-sm">
              <span className="text-gray-400">{isZh ? '描述优化' : 'Description Optimization'}</span>
              <span className="text-yellow-400">{isZh ? '一般' : 'Fair'}</span>
            </div>
            <Progress value={65} className="h-2 bg-slate-700" />

            <div className="flex items-center justify-between text-sm">
              <span className="text-gray-400">{isZh ? '关键词覆盖' : 'Keyword Coverage'}</span>
              <span className="text-green-400">{isZh ? '良好' : 'Good'}</span>
            </div>
            <Progress value={90} className="h-2 bg-slate-700" />

            <div className="flex items-center justify-between text-sm">
              <span className="text-gray-400">{isZh ? '结构化数据' : 'Structured Data'}</span>
              <span className="text-red-400">{isZh ? '缺失' : 'Missing'}</span>
            </div>
            <Progress value={30} className="h-2 bg-slate-700" />
          </div>
        </CardContent>
      </Card>

      <Tabs defaultValue="global" className="w-full">
        <TabsList className="bg-slate-800/50 border-white/10">
          <TabsTrigger value="global" className="data-[state=active]:bg-orange-500">
            <Globe className="w-4 h-4 mr-2" />
            {isZh ? '全局设置' : 'Global'}
          </TabsTrigger>
          <TabsTrigger value="pages" className="data-[state=active]:bg-orange-500">
            <FileText className="w-4 h-4 mr-2" />
            {isZh ? '页面SEO' : 'Pages'}
          </TabsTrigger>
          <TabsTrigger value="structured" className="data-[state=active]:bg-orange-500">
            <Code className="w-4 h-4 mr-2" />
            {isZh ? '结构化数据' : 'Structured Data'}
          </TabsTrigger>
          <TabsTrigger value="sitemap" className="data-[state=active]:bg-orange-500">
            <Sitemap className="w-4 h-4 mr-2" />
            {isZh ? '站点地图' : 'Sitemap'}
          </TabsTrigger>
        </TabsList>

        {/* Global SEO Settings */}
        <TabsContent value="global" className="mt-6 space-y-4">
          <Card className="bg-slate-800/50 border-white/10">
            <CardHeader>
              <CardTitle className="text-white text-base">
                {isZh ? '全局SEO设置' : 'Global SEO Settings'}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label className="text-white">{isZh ? '网站标题' : 'Site Title'}</Label>
                <Input
                  value={seoSettings.global.siteTitle}
                  onChange={(e) => updateGlobalSEO({ siteTitle: e.target.value })}
                  className="bg-slate-700/50 border-white/10 text-white"
                />
              </div>

              <div className="space-y-2">
                <Label className="text-white">{isZh ? '网站描述' : 'Site Description'}</Label>
                <textarea
                  value={seoSettings.global.siteDescription}
                  onChange={(e) => updateGlobalSEO({ siteDescription: e.target.value })}
                  className="w-full h-20 px-3 py-2 bg-slate-700/50 border border-white/10 rounded-md text-white text-sm resize-none focus:outline-none focus:ring-2 focus:ring-orange-500/50"
                />
              </div>

              <div className="space-y-2">
                <Label className="text-white">{isZh ? '网站关键词' : 'Site Keywords'}</Label>
                <Input
                  value={seoSettings.global.siteKeywords.join(', ')}
                  onChange={(e) => updateGlobalSEO({ siteKeywords: e.target.value.split(',').map(k => k.trim()) })}
                  className="bg-slate-700/50 border-white/10 text-white"
                  placeholder="keyword1, keyword2, keyword3"
                />
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '标题分隔符' : 'Title Separator'}</Label>
                  <Input
                    value={seoSettings.global.titleSeparator}
                    onChange={(e) => updateGlobalSEO({ titleSeparator: e.target.value })}
                    className="bg-slate-700/50 border-white/10 text-white"
                  />
                </div>
                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '标题模板' : 'Title Template'}</Label>
                  <Input
                    value={seoSettings.global.titleTemplate}
                    onChange={(e) => updateGlobalSEO({ titleTemplate: e.target.value })}
                    className="bg-slate-700/50 border-white/10 text-white"
                    placeholder="%s | Site Name"
                  />
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* Page SEO */}
        <TabsContent value="pages" className="mt-6 space-y-4">
          {seoSettings.pages.map((page) => (
            <Card key={page.pageId} className="bg-slate-800/50 border-white/10">
              <CardHeader className="pb-3">
                <div className="flex items-center justify-between">
                  <CardTitle className="text-white text-base">{page.title}</CardTitle>
                  <Badge variant="outline" className="border-white/20 text-gray-400">
                    {page.pageType}
                  </Badge>
                </div>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-2">
                  <Label className="text-white text-sm">{isZh ? '页面标题' : 'Page Title'}</Label>
                  <Input
                    value={page.title}
                    onChange={(e) => updatePageSEO(page.pageId, { title: e.target.value })}
                    className="bg-slate-700/50 border-white/10 text-white"
                  />
                </div>

                <div className="space-y-2">
                  <Label className="text-white text-sm">{isZh ? '页面描述' : 'Page Description'}</Label>
                  <textarea
                    value={page.description}
                    onChange={(e) => updatePageSEO(page.pageId, { description: e.target.value })}
                    className="w-full h-16 px-3 py-2 bg-slate-700/50 border border-white/10 rounded-md text-white text-sm resize-none focus:outline-none focus:ring-2 focus:ring-orange-500/50"
                  />
                </div>

                <div className="space-y-2">
                  <Label className="text-white text-sm">{isZh ? '关键词' : 'Keywords'}</Label>
                  <Input
                    value={page.keywords.join(', ')}
                    onChange={(e) => updatePageSEO(page.pageId, { keywords: e.target.value.split(',').map(k => k.trim()) })}
                    className="bg-slate-700/50 border-white/10 text-white"
                  />
                </div>

                <div className="flex gap-4">
                  <div className="flex items-center gap-2">
                    <Switch
                      checked={page.noIndex}
                      onCheckedChange={(checked) => updatePageSEO(page.pageId, { noIndex: checked })}
                    />
                    <Label className="text-white text-sm">No Index</Label>
                  </div>
                  <div className="flex items-center gap-2">
                    <Switch
                      checked={page.noFollow}
                      onCheckedChange={(checked) => updatePageSEO(page.pageId, { noFollow: checked })}
                    />
                    <Label className="text-white text-sm">No Follow</Label>
                  </div>
                </div>
              </CardContent>
            </Card>
          ))}
        </TabsContent>

        {/* Structured Data */}
        <TabsContent value="structured" className="mt-6 space-y-4">
          <Card className="bg-slate-800/50 border-white/10">
            <CardHeader>
              <div className="flex items-center justify-between">
                <CardTitle className="text-white text-base">
                  {isZh ? '结构化数据' : 'Structured Data'}
                </CardTitle>
                <Button size="sm" className="bg-orange-500 hover:bg-orange-600">
                  <Plus className="w-4 h-4 mr-1" />
                  {isZh ? '添加' : 'Add'}
                </Button>
              </div>
            </CardHeader>
            <CardContent>
              {seoSettings.structuredData.length === 0 ? (
                <div className="text-center py-8">
                  <Code className="w-12 h-12 text-gray-500 mx-auto mb-4" />
                  <p className="text-gray-400">
                    {isZh ? '暂无结构化数据' : 'No structured data yet'}
                  </p>
                  <p className="text-sm text-gray-500 mt-1">
                    {isZh ? '添加结构化数据以帮助搜索引擎更好地理解您的内容' : 'Add structured data to help search engines understand your content'}
                  </p>
                </div>
              ) : (
                <div className="space-y-2">
                  {seoSettings.structuredData.map((data) => (
                    <div
                      key={data.id}
                      className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg"
                    >
                      <div>
                        <p className="text-white font-medium">{data.type}</p>
                        <p className="text-xs text-gray-400">
                          {data.pages.length} {isZh ? '个页面' : 'pages'}
                        </p>
                      </div>
                      <div className="flex items-center gap-1">
                        <Button variant="ghost" size="icon" className="h-8 w-8 text-gray-400 hover:text-white">
                          <Edit className="w-4 h-4" />
                        </Button>
                        <Button variant="ghost" size="icon" className="h-8 w-8 text-gray-400 hover:text-red-400">
                          <Trash2 className="w-4 h-4" />
                        </Button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* Sitemap */}
        <TabsContent value="sitemap" className="mt-6 space-y-4">
          <Card className="bg-slate-800/50 border-white/10">
            <CardHeader>
              <CardTitle className="text-white text-base">
                {isZh ? '站点地图设置' : 'Sitemap Settings'}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                <Label className="text-white">{isZh ? '启用站点地图' : 'Enable Sitemap'}</Label>
                <Switch
                  checked={seoSettings.sitemap.enabled}
                  onCheckedChange={(checked) =>
                    setSeoSettings(prev => ({
                      ...prev,
                      sitemap: { ...prev.sitemap, enabled: checked },
                    }))
                  }
                />
              </div>

              <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                <Label className="text-white">{isZh ? '包含图片' : 'Include Images'}</Label>
                <Switch
                  checked={seoSettings.sitemap.includeImages}
                  onCheckedChange={(checked) =>
                    setSeoSettings(prev => ({
                      ...prev,
                      sitemap: { ...prev.sitemap, includeImages: checked },
                    }))
                  }
                />
              </div>

              <div className="space-y-2">
                <Label className="text-white">{isZh ? '更新频率' : 'Change Frequency'}</Label>
                <select
                  value={seoSettings.sitemap.changefreq}
                  onChange={(e) =>
                    setSeoSettings(prev => ({
                      ...prev,
                      sitemap: { ...prev.sitemap, changefreq: e.target.value as any },
                    }))
                  }
                  className="w-full px-3 py-2 bg-slate-700/50 border border-white/10 rounded-md text-white"
                >
                  <option value="always">Always</option>
                  <option value="hourly">Hourly</option>
                  <option value="daily">Daily</option>
                  <option value="weekly">Weekly</option>
                  <option value="monthly">Monthly</option>
                  <option value="yearly">Yearly</option>
                  <option value="never">Never</option>
                </select>
              </div>

              <Button
                onClick={handleGenerateSitemap}
                className="w-full bg-orange-500 hover:bg-orange-600"
              >
                <Download className="w-4 h-4 mr-2" />
                {isZh ? '生成并下载站点地图' : 'Generate & Download Sitemap'}
              </Button>
            </CardContent>
          </Card>

          <Card className="bg-slate-800/50 border-white/10">
            <CardHeader>
              <CardTitle className="text-white text-base">Robots.txt</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <textarea
                value={seoSettings.robots.content}
                onChange={(e) =>
                  setSeoSettings(prev => ({
                    ...prev,
                    robots: { ...prev.robots, content: e.target.value },
                  }))
                }
                className="w-full h-32 px-3 py-2 bg-slate-700/50 border border-white/10 rounded-md text-white text-sm font-mono resize-none focus:outline-none focus:ring-2 focus:ring-orange-500/50"
              />
              <div className="flex items-center gap-2">
                <Switch
                  checked={seoSettings.robots.allowSitemap}
                  onCheckedChange={(checked) =>
                    setSeoSettings(prev => ({
                      ...prev,
                      robots: { ...prev.robots, allowSitemap: checked },
                    }))
                  }
                />
                <Label className="text-white text-sm">{isZh ? '包含站点地图链接' : 'Include Sitemap URL'}</Label>
              </div>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}

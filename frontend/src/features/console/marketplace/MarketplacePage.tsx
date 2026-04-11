// MarketplacePage - GAAS Unified Marketplace (API/MCP/Skill/AI Model/Talent)
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { Search, Filter, Grid, List, Star, Download, Eye, Heart, Share2, BookOpen, Code, Puzzle, Bot, Users, Zap, TrendingUp, Clock, CheckCircle } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Skeleton } from '@/components/ui/skeleton';
import { useLanguage } from '@/context/LanguageContext';
import { apiClient } from '@/services/api';

const TEXT = {
  title: { zh: '统一市场', en: 'Marketplace' },
  search: { zh: '搜索市场...', en: 'Search marketplace...' },
  all: { zh: '全部', en: 'All' },
  api: { zh: 'API', en: 'API' },
  mcp: { zh: 'MCP', en: 'MCP' },
  skill: { zh: '技能', en: 'Skills' },
  aimodel: { zh: 'AI模型', en: 'AI Models' },
  talent: { zh: '人才', en: 'Talent' },
  recipe: { zh: '工作流', en: 'Recipes' },
  trending: { zh: '热门', en: 'Trending' },
  newArrivals: { zh: '新上架', en: 'New Arrivals' },
  free: { zh: '免费', en: 'Free' },
  popular: { zh: '热门', en: 'Popular' },
  recent: { zh: '最近', en: 'Recent' },
  views: { zh: '浏览', en: 'Views' },
  downloads: { zh: '下载', en: 'Downloads' },
  rating: { zh: '评分', en: 'Rating' },
};

interface MarketplaceItem {
  id: string;
  type: 'api' | 'mcp' | 'skill' | 'ai-model' | 'talent' | 'recipe';
  name: string;
  description: string;
  owner: string;
  ownerAvatar?: string;
  price: number;
  priceType: 'free' | 'one_time' | 'subscription' | 'usage';
  rating: number;
  downloads: number;
  views: number;
  tags: string[];
  createdAt: string;
  verified: boolean;
}

const mockItems: MarketplaceItem[] = [
  {
    id: '1',
    type: 'mcp',
    name: 'File System MCP Server',
    description: 'Complete file system operations with safety checks',
    owner: 'gaas-team',
    price: 0,
    priceType: 'free',
    rating: 4.8,
    downloads: 1234,
    views: 5678,
    tags: ['filesystem', 'mcp', 'tool'],
    createdAt: '2026-03-15',
    verified: true,
  },
  {
    id: '2',
    type: 'api',
    name: 'OpenWeather API Pro',
    description: 'Enhanced weather API with 7-day forecast and historical data',
    owner: 'weather-api',
    price: 999,
    priceType: 'subscription',
    rating: 4.5,
    downloads: 890,
    views: 3456,
    tags: ['weather', 'api', 'forecast'],
    createdAt: '2026-03-10',
    verified: true,
  },
  {
    id: '3',
    type: 'skill',
    name: 'Code Review Agent',
    description: 'AI-powered code review with security checks',
    owner: 'devteam',
    price: 500,
    priceType: 'one_time',
    rating: 4.9,
    downloads: 567,
    views: 2345,
    tags: ['code', 'review', 'security'],
    createdAt: '2026-03-08',
    verified: false,
  },
  {
    id: '4',
    type: 'ai-model',
    name: 'GPT-4 Turbo Access',
    description: 'Premium access to GPT-4 Turbo with higher rate limits',
    owner: 'openai',
    price: 2000,
    priceType: 'usage',
    rating: 4.7,
    downloads: 2345,
    views: 8901,
    tags: ['openai', 'gpt-4', 'llm'],
    createdAt: '2026-03-01',
    verified: true,
  },
  {
    id: '5',
    type: 'talent',
    name: 'Senior Go Developer',
    description: '5+ years experience in distributed systems and microservices',
    owner: 'dev_pro',
    price: 150,
    priceType: 'subscription',
    rating: 4.9,
    downloads: 45,
    views: 890,
    tags: ['go', 'golang', 'microservices'],
    createdAt: '2026-03-12',
    verified: true,
  },
  {
    id: '6',
    type: 'recipe',
    name: 'CI/CD Pipeline Template',
    description: 'Complete GitHub Actions workflow for Go projects',
    owner: 'devops-pro',
    price: 0,
    priceType: 'free',
    rating: 4.6,
    downloads: 3456,
    views: 6789,
    tags: ['cicd', 'github-actions', 'go'],
    createdAt: '2026-03-05',
    verified: true,
  },
];

const getTypeIcon = (type: string) => {
  switch (type) {
    case 'api': return <Code className="w-4 h-4" />;
    case 'mcp': return <Puzzle className="w-4 h-4" />;
    case 'skill': return <Zap className="w-4 h-4" />;
    case 'ai-model': return <Bot className="w-4 h-4" />;
    case 'talent': return <Users className="w-4 h-4" />;
    case 'recipe': return <BookOpen className="w-4 h-4" />;
    default: return <Grid className="w-4 h-4" />;
  }
};

const getPriceDisplay = (price: number, priceType: string) => {
  if (price === 0) return { text: 'Free', className: 'text-green-500' };
  return {
    text: `${price} AIZC/${priceType === 'subscription' ? 'mo' : priceType === 'usage' ? 'call' : ''}`,
    className: 'text-amber-500'
  };
};

export function MarketplacePage() {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [activeTab, setActiveTab] = useState('all');
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');

  const filteredItems = mockItems.filter(item => {
    const matchesSearch = item.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         item.description.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesTab = activeTab === 'all' || item.type === activeTab;
    return matchesSearch && matchesTab;
  });

  const tabs = [
    { key: 'all', label: TEXT.all },
    { key: 'api', label: TEXT.api },
    { key: 'mcp', label: TEXT.mcp },
    { key: 'skill', label: TEXT.skill },
    { key: 'ai-model', label: TEXT.aimodel },
    { key: 'talent', label: TEXT.talent },
    { key: 'recipe', label: TEXT.recipe },
  ];

  return (
    <div className="min-h-screen bg-slate-900 text-white p-6">
      <div className="max-w-7xl mx-auto">
        {/* Header */}
        <div className="flex items-center justify-between mb-8">
          <div>
            <h1 className="text-3xl font-bold bg-gradient-to-r from-blue-400 to-purple-500 bg-clip-text text-transparent">
              {isZh ? TEXT.title.zh : TEXT.title.en}
            </h1>
            <p className="text-slate-400 mt-2">
              {isZh ? '发现和分享 AI 资源、API、技能和人才' : 'Discover and share AI resources, APIs, skills, and talent'}
            </p>
          </div>
          <Button className="bg-gradient-to-r from-blue-500 to-purple-600 hover:from-blue-600 hover:to-purple-700">
            {isZh ? '发布资源' : 'Publish Resource'}
          </Button>
        </div>

        {/* Search and Filters */}
        <div className="flex gap-4 mb-6">
          <div className="relative flex-1">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-400" />
            <Input
              className="pl-10 bg-slate-800 border-slate-700 text-white"
              placeholder={isZh ? TEXT.search.zh : TEXT.search.en}
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
            />
          </div>
          <Button variant="outline" className="border-slate-700">
            <Filter className="w-4 h-4 mr-2" />
            {isZh ? '筛选' : 'Filter'}
          </Button>
        </div>

        {/* Tabs */}
        <Tabs value={activeTab} onValueChange={setActiveTab} className="mb-8">
          <TabsList className="bg-slate-800">
            {tabs.map(tab => (
              <TabsTrigger
                key={tab.key}
                value={tab.key}
                className="data-[state=active]:bg-blue-600"
              >
                {tab.label.zh}
              </TabsTrigger>
            ))}
          </TabsList>
        </Tabs>

        {/* Content */}
        {filteredItems.length === 0 ? (
          <div className="text-center py-12">
            <Grid className="w-12 h-12 mx-auto text-slate-600 mb-4" />
            <p className="text-slate-400">
              {isZh ? '暂无资源' : 'No resources found'}
            </p>
          </div>
        ) : (
          <div className={viewMode === 'grid' 
            ? 'grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6'
            : 'flex flex-col gap-4'
          }>
            {filteredItems.map((item) => (
              <motion.div
                key={item.id}
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                whileHover={{ y: -4 }}
                className="group"
              >
                <Card className="bg-slate-800 border-slate-700 hover:border-blue-500/50 transition-colors">
                  <CardHeader className="pb-2">
                    <div className="flex items-start justify-between">
                      <div className="flex items-center gap-3">
                        <div className={`p-2 rounded-lg ${
                          item.type === 'api' ? 'bg-blue-500/20 text-blue-400' :
                          item.type === 'mcp' ? 'bg-purple-500/20 text-purple-400' :
                          item.type === 'skill' ? 'bg-amber-500/20 text-amber-400' :
                          item.type === 'ai-model' ? 'bg-green-500/20 text-green-400' :
                          item.type === 'talent' ? 'bg-pink-500/20 text-pink-400' :
                          'bg-slate-500/20 text-slate-400'
                        }`}>
                          {getTypeIcon(item.type)}
                        </div>
                        <div>
                          <CardTitle className="text-lg flex items-center gap-2">
                            {item.name}
                            {item.verified && (
                              <CheckCircle className="w-4 h-4 text-blue-400" />
                            )}
                          </CardTitle>
                          <p className="text-sm text-slate-400">by {item.owner}</p>
                        </div>
                      </div>
                      <Badge variant="outline" className={getPriceDisplay(item.price, item.priceType).className}>
                        {getPriceDisplay(item.price, item.priceType).text}
                      </Badge>
                    </div>
                  </CardHeader>
                  <CardContent>
                    <p className="text-slate-300 text-sm mb-4 line-clamp-2">
                      {item.description}
                    </p>
                    <div className="flex flex-wrap gap-2 mb-4">
                      {item.tags.slice(0, 3).map(tag => (
                        <Badge key={tag} variant="secondary" className="bg-slate-700">
                          {tag}
                        </Badge>
                      ))}
                    </div>
                    <div className="flex items-center justify-between text-sm text-slate-400">
                      <div className="flex items-center gap-4">
                        <span className="flex items-center gap-1">
                          <Star className="w-4 h-4 text-amber-400 fill-amber-400" />
                          {item.rating}
                        </span>
                        <span className="flex items-center gap-1">
                          <Eye className="w-4 h-4" />
                          {item.views}
                        </span>
                        <span className="flex items-center gap-1">
                          <Download className="w-4 h-4" />
                          {item.downloads}
                        </span>
                      </div>
                      <span className="text-xs">{item.createdAt}</span>
                    </div>
                  </CardContent>
                </Card>
              </motion.div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

export default MarketplacePage;

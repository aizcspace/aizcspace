/**
 * 商品搜索和筛选
 * Product Search and Filter
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useEcommerceStore } from '../../stores';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Search,
  Filter,
  X,
  SlidersHorizontal,
  Grid,
  List,
  ChevronDown,
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';

interface ProductSearchProps {
  viewMode: 'grid' | 'list';
  onViewModeChange: (mode: 'grid' | 'list') => void;
  onSearch: (query: string) => void;
  onFilterChange: (filters: ProductFilters) => void;
}

interface ProductFilters {
  category?: string;
  priceRange?: string;
  sortBy?: string;
  status?: string;
}

const categories = [
  { id: 'all', name: { zh: '全部分类', en: 'All Categories' } },
  { id: 'ai-tools', name: { zh: 'AI工具', en: 'AI Tools' } },
  { id: 'dev-tools', name: { zh: '开发工具', en: 'Developer Tools' } },
  { id: 'data-analytics', name: { zh: '数据分析', en: 'Data Analytics' } },
  { id: 'design', name: { zh: '设计资源', en: 'Design Resources' } },
];

const priceRanges = [
  { id: 'all', name: { zh: '全部价格', en: 'All Prices' } },
  { id: '0-100', name: { zh: '0 - 100 AIZC', en: '0 - 100 AIZC' } },
  { id: '100-500', name: { zh: '100 - 500 AIZC', en: '100 - 500 AIZC' } },
  { id: '500-1000', name: { zh: '500 - 1000 AIZC', en: '500 - 1000 AIZC' } },
  { id: '1000+', name: { zh: '1000+ AIZC', en: '1000+ AIZC' } },
];

const sortOptions = [
  { id: 'relevance', name: { zh: '相关度', en: 'Relevance' } },
  { id: 'price-asc', name: { zh: '价格: 低到高', en: 'Price: Low to High' } },
  { id: 'price-desc', name: { zh: '价格: 高到低', en: 'Price: High to Low' } },
  { id: 'newest', name: { zh: '最新上架', en: 'Newest' } },
  { id: 'popular', name: { zh: '最受欢迎', en: 'Most Popular' } },
  { id: 'rating', name: { zh: '评分最高', en: 'Highest Rated' } },
];

export function ProductSearch({
  viewMode,
  onViewModeChange,
  onSearch,
  onFilterChange,
}: ProductSearchProps) {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [showFilters, setShowFilters] = useState(false);
  const [filters, setFilters] = useState<ProductFilters>({});
  const [activeFilters, setActiveFilters] = useState<string[]>([]);

  const handleSearch = (value: string) => {
    setSearchQuery(value);
    onSearch(value);
  };

  const handleFilterChange = (key: keyof ProductFilters, value: string) => {
    const newFilters = { ...filters, [key]: value };
    setFilters(newFilters);
    onFilterChange(newFilters);

    // Update active filters
    const newActiveFilters = [...activeFilters];
    const filterIndex = newActiveFilters.findIndex((f) => f.startsWith(key));
    if (value && value !== 'all') {
      if (filterIndex >= 0) {
        newActiveFilters[filterIndex] = `${key}:${value}`;
      } else {
        newActiveFilters.push(`${key}:${value}`);
      }
    } else {
      if (filterIndex >= 0) {
        newActiveFilters.splice(filterIndex, 1);
      }
    }
    setActiveFilters(newActiveFilters);
  };

  const clearFilters = () => {
    setFilters({});
    setActiveFilters([]);
    onFilterChange({});
  };

  const removeFilter = (filterKey: string) => {
    const newFilters = { ...filters };
    delete newFilters[filterKey as keyof ProductFilters];
    setFilters(newFilters);
    onFilterChange(newFilters);
    setActiveFilters(activeFilters.filter((f) => !f.startsWith(filterKey)));
  };

  return (
    <div className="space-y-4">
      {/* Main Search Bar */}
      <div className="flex items-center gap-4">
        <div className="relative flex-1">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-400" />
          <Input
            placeholder={isZh ? '搜索商品...' : 'Search products...'}
            value={searchQuery}
            onChange={(e) => handleSearch(e.target.value)}
            className="pl-10 bg-slate-800/50 border-white/10 text-white h-12"
          />
          {searchQuery && (
            <Button
              variant="ghost"
              size="icon"
              className="absolute right-2 top-1/2 -translate-y-1/2 h-8 w-8 text-slate-400 hover:text-white"
              onClick={() => handleSearch('')}
            >
              <X className="w-4 h-4" />
            </Button>
          )}
        </div>

        <Button
          variant="outline"
          onClick={() => setShowFilters(!showFilters)}
          className={`h-12 px-4 border-white/10 ${
            showFilters ? 'bg-orange-500/20 text-orange-400' : 'text-white hover:bg-white/10'
          }`}
        >
          <SlidersHorizontal className="w-4 h-4 mr-2" />
          {isZh ? '筛选' : 'Filters'}
          {activeFilters.length > 0 && (
            <Badge className="ml-2 bg-orange-500 text-white">{activeFilters.length}</Badge>
          )}
        </Button>

        <div className="flex items-center border border-white/10 rounded-lg overflow-hidden">
          <Button
            variant="ghost"
            size="icon"
            onClick={() => onViewModeChange('grid')}
            className={`h-12 w-12 rounded-none ${
              viewMode === 'grid' ? 'bg-orange-500/20 text-orange-400' : 'text-slate-400'
            }`}
          >
            <Grid className="w-5 h-5" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            onClick={() => onViewModeChange('list')}
            className={`h-12 w-12 rounded-none ${
              viewMode === 'list' ? 'bg-orange-500/20 text-orange-400' : 'text-slate-400'
            }`}
          >
            <List className="w-5 h-5" />
          </Button>
        </div>
      </div>

      {/* Filters Panel */}
      <AnimatePresence>
        {showFilters && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: 'auto', opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            className="overflow-hidden"
          >
            <div className="p-4 bg-slate-800/50 border border-white/5 rounded-lg space-y-4">
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                {/* Category Filter */}
                <div className="space-y-2">
                  <label className="text-sm text-slate-400">{isZh ? '分类' : 'Category'}</label>
                  <Select
                    value={filters.category || 'all'}
                    onValueChange={(value) => handleFilterChange('category', value)}
                  >
                    <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent className="bg-slate-800 border-white/10">
                      {categories.map((cat) => (
                        <SelectItem key={cat.id} value={cat.id}>
                          {isZh ? cat.name.zh : cat.name.en}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                {/* Price Range Filter */}
                <div className="space-y-2">
                  <label className="text-sm text-slate-400">{isZh ? '价格范围' : 'Price Range'}</label>
                  <Select
                    value={filters.priceRange || 'all'}
                    onValueChange={(value) => handleFilterChange('priceRange', value)}
                  >
                    <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent className="bg-slate-800 border-white/10">
                      {priceRanges.map((range) => (
                        <SelectItem key={range.id} value={range.id}>
                          {isZh ? range.name.zh : range.name.en}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                {/* Sort By */}
                <div className="space-y-2">
                  <label className="text-sm text-slate-400">{isZh ? '排序' : 'Sort By'}</label>
                  <Select
                    value={filters.sortBy || 'relevance'}
                    onValueChange={(value) => handleFilterChange('sortBy', value)}
                  >
                    <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent className="bg-slate-800 border-white/10">
                      {sortOptions.map((opt) => (
                        <SelectItem key={opt.id} value={opt.id}>
                          {isZh ? opt.name.zh : opt.name.en}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              </div>

              {/* Active Filters */}
              {activeFilters.length > 0 && (
                <div className="flex items-center gap-2 pt-2 border-t border-white/5">
                  <span className="text-sm text-slate-400">{isZh ? '已选筛选:' : 'Active Filters:'}</span>
                  {activeFilters.map((filter) => {
                    const [key, value] = filter.split(':');
                    let label = value;
                    if (key === 'category') {
                      const cat = categories.find((c) => c.id === value);
                      label = cat ? (isZh ? cat.name.zh : cat.name.en) : value;
                    } else if (key === 'priceRange') {
                      const range = priceRanges.find((r) => r.id === value);
                      label = range ? (isZh ? range.name.zh : range.name.en) : value;
                    } else if (key === 'sortBy') {
                      const opt = sortOptions.find((o) => o.id === value);
                      label = opt ? (isZh ? opt.name.zh : opt.name.en) : value;
                    }
                    return (
                      <Badge
                        key={filter}
                        variant="secondary"
                        className="bg-orange-500/20 text-orange-400 cursor-pointer hover:bg-orange-500/30"
                        onClick={() => removeFilter(key)}
                      >
                        {label}
                        <X className="w-3 h-3 ml-1" />
                      </Badge>
                    );
                  })}
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={clearFilters}
                    className="text-slate-400 hover:text-white"
                  >
                    {isZh ? '清除全部' : 'Clear All'}
                  </Button>
                </div>
              )}
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

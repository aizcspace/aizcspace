/**
 * Skill 市场首页
 */

import { useState, useEffect } from 'react';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Badge } from '@/components/ui/badge';
import { Search, Filter, SlidersHorizontal } from 'lucide-react';
import { SkillCard } from '../components/SkillCard';
import { ExecuteDialog } from '../components/ExecuteDialog';
import { listSkills, type Skill, type ListSkillsParams } from '../adapters/skillApi';
import { useProjectStore } from '@/stores/projectStore';
import { useLanguage } from '@/context/LanguageContext';

export function MarketHome() {
  const { isZh } = useLanguage();
  const { currentProject } = useProjectStore();
  const [skills, setSkills] = useState<Skill[]>([]);
  const [loading, setLoading] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState(isZh ? '全部' : 'All');
  const [selectedRuntime, setSelectedRuntime] = useState(isZh ? '全部' : 'All');
  const [sortBy, setSortBy] = useState('rating');
  const [executeDialogOpen, setExecuteDialogOpen] = useState(false);
  const [selectedSkill, setSelectedSkill] = useState<Skill | null>(null);

  const categories = isZh
    ? ['全部', '数据处理', '文件操作', '网络工具', 'AI助手', '自动化', '其他']
    : ['All', 'Data Processing', 'File Operations', 'Network Tools', 'AI Assistant', 'Automation', 'Other'];

  const runtimes = isZh ? ['全部', 'python', 'node', 'bash'] : ['All', 'python', 'node', 'bash'];

  const sortOptions = [
    { value: 'rating', label: isZh ? '按评分' : 'By Rating' },
    { value: 'downloads', label: isZh ? '按下载量' : 'By Downloads' },
    { value: 'created', label: isZh ? '最新' : 'Latest' },
  ];

  useEffect(() => {
    loadSkills();
  }, [currentProject, selectedCategory, selectedRuntime, sortBy]);

  const loadSkills = async () => {
    if (!currentProject?.id) return;

    setLoading(true);
    try {
      const params: ListSkillsParams = {
        status: 'published',
        sortBy: sortBy as any,
        order: 'desc',
        limit: 50,
      };

      const allCategory = isZh ? '全部' : 'All';
      if (selectedCategory !== allCategory) {
        params.category = selectedCategory;
      }

      const allRuntime = isZh ? '全部' : 'All';
      if (selectedRuntime !== allRuntime) {
        params.runtime = selectedRuntime as any;
      }

      if (searchQuery.trim()) {
        params.search = searchQuery.trim();
      }

      const data = await listSkills(currentProject.id, params);
      setSkills(data);
    } catch (error) {
      console.error(isZh ? '加载 Skills 失败:' : 'Failed to load Skills:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = () => {
    loadSkills();
  };

  const handleExecute = (skill: Skill) => {
    setSelectedSkill(skill);
    setExecuteDialogOpen(true);
  };

  return (
    <div className="space-y-6">
      {/* 搜索和筛选 */}
      <div className="bg-card rounded-lg border p-6">
        <div className="flex flex-col gap-4">
          {/* 搜索框 */}
          <div className="flex gap-2">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-muted-foreground w-4 h-4" />
              <Input
                placeholder={isZh ? '搜索 Skills...' : 'Search Skills...'}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && handleSearch()}
                className="pl-10"
              />
            </div>
            <Button onClick={handleSearch} disabled={loading}>
              {isZh ? '搜索' : 'Search'}
            </Button>
          </div>

          {/* 筛选器 */}
          <div className="flex flex-wrap gap-4">
            {/* 分类 */}
            <div className="flex items-center gap-2">
              <Filter className="w-4 h-4 text-muted-foreground" />
              <span className="text-sm font-medium">{isZh ? '分类:' : 'Category:'}</span>
              <div className="flex gap-2">
                {categories.map((cat) => (
                  <Badge
                    key={cat}
                    variant={selectedCategory === cat ? 'default' : 'outline'}
                    className="cursor-pointer"
                    onClick={() => setSelectedCategory(cat)}
                  >
                    {cat}
                  </Badge>
                ))}
              </div>
            </div>

            {/* 运行时 */}
            <div className="flex items-center gap-2">
              <span className="text-sm font-medium">{isZh ? '运行时:' : 'Runtime:'}</span>
              <div className="flex gap-2">
                {runtimes.map((rt) => (
                  <Badge
                    key={rt}
                    variant={selectedRuntime === rt ? 'default' : 'outline'}
                    className="cursor-pointer"
                    onClick={() => setSelectedRuntime(rt)}
                  >
                    {rt}
                  </Badge>
                ))}
              </div>
            </div>

            {/* 排序 */}
            <div className="flex items-center gap-2 ml-auto">
              <SlidersHorizontal className="w-4 h-4 text-muted-foreground" />
              <span className="text-sm font-medium">{isZh ? '排序:' : 'Sort:'}</span>
              <Select value={sortBy} onValueChange={setSortBy}>
                <SelectTrigger className="w-32">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {sortOptions.map((opt) => (
                    <SelectItem key={opt.value} value={opt.value}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
        </div>
      </div>

      {/* Skills 网格 */}
      {loading ? (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {[1, 2, 3, 4, 5, 6].map((i) => (
            <div key={i} className="h-64 bg-muted animate-pulse rounded-lg" />
          ))}
        </div>
      ) : skills.length === 0 ? (
        <div className="text-center py-12">
          <p className="text-muted-foreground">{isZh ? '没有找到匹配的 Skills' : 'No Skills found'}</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {skills.map((skill) => (
            <SkillCard key={skill.id} skill={skill} onExecute={handleExecute} />
          ))}
        </div>
      )}

      {/* 执行对话框 */}
      <ExecuteDialog
        open={executeDialogOpen}
        onOpenChange={setExecuteDialogOpen}
        skill={selectedSkill}
      />
    </div>
  );
}

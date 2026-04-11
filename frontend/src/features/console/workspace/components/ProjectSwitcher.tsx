import { useState } from 'react';
import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { Input } from '../../../../components/ui/input';
import { 
  Plus, 
  ChevronDown, 
  Search, 
  Star, 
  Clock, 
  Archive,
  MoreHorizontal
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';

interface Project {
  id: string;
  name: string;
  description: string;
  status: 'active' | 'inactive' | 'archived';
  lastModified: string;
  previewUrl: string;
  devPort: number;
  buildPath: string;
  color: string;
  icon: string;
  isFavorite?: boolean;
  isRunning?: boolean;
}

interface ProjectSwitcherProps {
  projects: Project[];
  currentProject: Project | null;
  onProjectSelect: (project: Project) => void;
  onNewProject: () => void;
}

export default function ProjectSwitcher({ 
  projects, 
  currentProject, 
  onProjectSelect, 
  onNewProject 
}: ProjectSwitcherProps) {
  const { isZh } = useLanguage();
  const [isOpen, setIsOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [filter, setFilter] = useState<'all' | 'favorites' | 'recent' | 'archived'>('all');

  // 过滤项目
  const filteredProjects = projects.filter(project => {
    const matchesSearch = project.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         project.description.toLowerCase().includes(searchQuery.toLowerCase());
    
    switch (filter) {
      case 'favorites':
        return matchesSearch && project.isFavorite;
      case 'recent':
        return matchesSearch && project.status === 'active';
      case 'archived':
        return matchesSearch && project.status === 'archived';
      default:
        return matchesSearch;
    }
  });

  // 项目状态颜色
  const getStatusColor = (status: string) => {
    switch (status) {
      case 'active': return 'bg-green-100 text-green-800';
      case 'inactive': return 'bg-gray-100 text-gray-800';
      case 'archived': return 'bg-orange-100 text-orange-800';
      default: return 'bg-gray-100 text-gray-800';
    }
  };

  // 项目状态文本
  const getStatusText = (status: string) => {
    switch (status) {
      case 'active': return isZh ? '运行中' : 'Running';
      case 'inactive': return isZh ? '已停止' : 'Stopped';
      case 'archived': return isZh ? '已归档' : 'Archived';
      default: return status;
    }
  };

  return (
    <div className="relative">
      {/* 当前项目显示 */}
      <div className="flex items-center space-x-2">
        <span className="text-sm font-medium text-gray-700">
          {isZh ? '项目' : 'Project'}:
        </span>
        <Button
          variant="outline"
          onClick={() => setIsOpen(!isOpen)}
          className="flex items-center space-x-2"
        >
          {currentProject && (
            <>
              <span className="text-lg">{currentProject.icon}</span>
              <span>{currentProject.name}</span>
              <Badge className={getStatusColor(currentProject.status)}>
                {getStatusText(currentProject.status)}
              </Badge>
            </>
          )}
          <ChevronDown className="w-4 h-4" />
        </Button>
      </div>

      {/* 项目列表下拉 */}
      {isOpen && (
        <div className="absolute top-full left-0 mt-2 w-96 bg-white border border-gray-200 rounded-lg shadow-lg z-50">
          {/* 搜索和过滤 */}
          <div className="p-4 border-b border-gray-200">
            <div className="relative mb-3">
              <Search className="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" />
              <Input
                placeholder={isZh ? '搜索项目...' : 'Search projects...'}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="pl-9"
              />
            </div>
            
            {/* 过滤标签 */}
            <div className="flex space-x-1">
              {[
                { id: 'all', name: isZh ? '全部' : 'All', icon: MoreHorizontal },
                { id: 'favorites', name: isZh ? '收藏' : 'Favorites', icon: Star },
                { id: 'recent', name: isZh ? '最近' : 'Recent', icon: Clock },
                { id: 'archived', name: isZh ? '归档' : 'Archived', icon: Archive }
              ].map((filterItem) => (
                <Button
                  key={filterItem.id}
                  variant={filter === filterItem.id ? 'default' : 'ghost'}
                  size="sm"
                  onClick={() => setFilter(filterItem.id as any)}
                  className="flex items-center space-x-1"
                >
                  <filterItem.icon className="w-3 h-3" />
                  <span>{filterItem.name}</span>
                </Button>
              ))}
            </div>
          </div>

          {/* 项目列表 */}
          <div className="max-h-64 overflow-y-auto">
            {filteredProjects.length === 0 ? (
              <div className="p-4 text-center text-gray-500">
                {isZh ? '没有找到项目' : 'No projects found'}
              </div>
            ) : (
              filteredProjects.map((project) => (
                <div
                  key={project.id}
                  className={`p-3 hover:bg-gray-50 cursor-pointer border-b border-gray-100 last:border-b-0 ${
                    currentProject?.id === project.id ? 'bg-blue-50' : ''
                  }`}
                  onClick={() => {
                    onProjectSelect(project);
                    setIsOpen(false);
                  }}
                >
                  <div className="flex items-center justify-between">
                    <div className="flex items-center space-x-3">
                      <span className="text-xl">{project.icon}</span>
                      <div>
                        <div className="font-medium text-gray-900">{project.name}</div>
                        <div className="text-sm text-gray-500">{project.description}</div>
                        <div className="text-xs text-gray-400 mt-1">
                          {isZh ? '最近修改' : 'Last modified'}: {project.lastModified}
                        </div>
                      </div>
                    </div>
                    <div className="flex items-center space-x-2">
                      {project.isFavorite && (
                        <Star className="w-4 h-4 text-yellow-500 fill-current" />
                      )}
                      <Badge className={getStatusColor(project.status)}>
                        {getStatusText(project.status)}
                      </Badge>
                      {project.isRunning && (
                        <div className="w-2 h-2 bg-green-500 rounded-full animate-pulse" />
                      )}
                    </div>
                  </div>
                </div>
              ))
            )}
          </div>

          {/* 新建项目按钮 */}
          <div className="p-4 border-t border-gray-200">
            <Button
              onClick={() => {
                onNewProject();
                setIsOpen(false);
              }}
              className="w-full"
            >
              <Plus className="w-4 h-4 mr-2" />
              {isZh ? '新建项目' : 'New Project'}
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}

import React, { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { 
  GitBranch,
  Play,
  Square,
  RotateCcw,
  Timer,
  GitMerge,
  GitCommit,
  GitPullRequest,
  Settings,
  TestTube,
  Search,
  Repeat,
  Pause,
  SkipForward
} from 'lucide-react';

// 控制流节点类型定义
interface ControlFlowNode {
  id: string;
  name: string;
  nameEn: string;
  category: string;
  icon: React.ComponentType<any>;
  description: string;
  descriptionEn: string;
  color: string;
}

// 控制流节点数据
const CONTROL_FLOW_NODES: ControlFlowNode[] = [
  {
    id: 'start',
    name: '开始',
    nameEn: 'Start',
    category: 'basic',
    icon: Play,
    description: '工作流开始节点',
    descriptionEn: 'Workflow start node',
    color: 'green'
  },
  {
    id: 'end',
    name: '结束',
    nameEn: 'End',
    category: 'basic',
    icon: Square,
    description: '工作流结束节点',
    descriptionEn: 'Workflow end node',
    color: 'red'
  },
  {
    id: 'condition',
    name: '条件判断',
    nameEn: 'Condition',
    category: 'logic',
    icon: GitBranch,
    description: '条件分支判断',
    descriptionEn: 'Conditional branch logic',
    color: 'blue'
  },
  {
    id: 'loop',
    name: '循环',
    nameEn: 'Loop',
    category: 'logic',
    icon: Repeat,
    description: '循环执行节点',
    descriptionEn: 'Loop execution node',
    color: 'purple'
  },
  {
    id: 'delay',
    name: '延迟',
    nameEn: 'Delay',
    category: 'timing',
    icon: Timer,
    description: '延迟等待节点',
    descriptionEn: 'Delay wait node',
    color: 'orange'
  },
  {
    id: 'parallel',
    name: '并行',
    nameEn: 'Parallel',
    category: 'logic',
    icon: GitMerge,
    description: '并行执行分支',
    descriptionEn: 'Parallel execution branches',
    color: 'cyan'
  },
  {
    id: 'merge',
    name: '合并',
    nameEn: 'Merge',
    category: 'logic',
    icon: GitCommit,
    description: '合并多个分支',
    descriptionEn: 'Merge multiple branches',
    color: 'indigo'
  },
  {
    id: 'switch',
    name: '开关',
    nameEn: 'Switch',
    category: 'logic',
    icon: GitPullRequest,
    description: '多路分支开关',
    descriptionEn: 'Multi-way branch switch',
    color: 'pink'
  },
  {
    id: 'retry',
    name: '重试',
    nameEn: 'Retry',
    category: 'error',
    icon: RotateCcw,
    description: '失败重试机制',
    descriptionEn: 'Failure retry mechanism',
    color: 'yellow'
  },
  {
    id: 'break',
    name: '中断',
    nameEn: 'Break',
    category: 'control',
    icon: Pause,
    description: '中断执行流程',
    descriptionEn: 'Break execution flow',
    color: 'gray'
  },
  {
    id: 'continue',
    name: '继续',
    nameEn: 'Continue',
    category: 'control',
    icon: SkipForward,
    description: '跳过当前循环',
    descriptionEn: 'Skip current loop iteration',
    color: 'teal'
  }
];

interface ControlFlowNodeLibraryProps {
  onNodeSelect: (nodeType: string, data: any) => void;
  onConfigureNode?: (data: any) => void;
  onTestNode?: (data: any) => void;
}

const ControlFlowNodeLibrary: React.FC<ControlFlowNodeLibraryProps> = ({
  onNodeSelect,
  onConfigureNode,
  onTestNode
}) => {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<string>('all');

  // 分类定义
  const categories = {
    all: { name: isZh ? '全部' : 'All', icon: GitBranch },
    basic: { name: isZh ? '基础' : 'Basic', icon: Play },
    logic: { name: isZh ? '逻辑' : 'Logic', icon: GitBranch },
    timing: { name: isZh ? '时序' : 'Timing', icon: Timer },
    error: { name: isZh ? '错误处理' : 'Error Handling', icon: RotateCcw },
    control: { name: isZh ? '控制' : 'Control', icon: Pause }
  };

  // 过滤节点
  const filteredNodes = CONTROL_FLOW_NODES.filter(node => {
    const matchesCategory = selectedCategory === 'all' || node.category === selectedCategory;
    const matchesSearch = (isZh ? node.name : node.nameEn).toLowerCase().includes(searchQuery.toLowerCase()) ||
                          (isZh ? node.description : node.descriptionEn).toLowerCase().includes(searchQuery.toLowerCase());
    return matchesCategory && matchesSearch;
  });

  const handleNodeDrag = (node: ControlFlowNode) => {
    onNodeSelect('control_flow', node);
  };

  const getColorClass = (color: string) => {
    const colorMap: Record<string, string> = {
      green: 'bg-green-500',
      red: 'bg-red-500',
      blue: 'bg-blue-500',
      purple: 'bg-purple-500',
      orange: 'bg-orange-500',
      cyan: 'bg-cyan-500',
      indigo: 'bg-indigo-500',
      pink: 'bg-pink-500',
      yellow: 'bg-yellow-500',
      gray: 'bg-gray-500',
      teal: 'bg-teal-500'
    };
    return colorMap[color] || 'bg-gray-500';
  };

  return (
    <div className="px-2 py-2 h-full flex flex-col relative">
      {/* 搜索框 */}
      <div className="relative mb-2">
        <Search className="w-3.5 h-3.5 absolute left-2 top-2 text-gray-400"/>
        <input
          type="text"
          placeholder={isZh ? '搜索控制流节点...' : 'Search control flow nodes...'}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="w-full pl-7 h-8 text-xs border border-white/10 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 bg-white/5 text-white placeholder:text-gray-500"
        />
      </div>

      {/* 分类筛选 */}
      <div className="mb-3">
        <div className="flex flex-wrap gap-1">
          {Object.entries(categories).map(([key, category]) => {
            const Icon = category.icon;
            return (
              <button
                key={key}
                className={`text-[10px] px-2 py-1 rounded-md inline-flex items-center whitespace-nowrap cursor-pointer ${
                  selectedCategory === key
                    ? 'bg-white/10 text-white hover:bg-white/15'
                    : 'text-gray-400 hover:text-gray-200'
                }`}
                onClick={() => setSelectedCategory(key)}
              >
                <Icon className="w-3 h-3 mr-1" />
                {category.name}
              </button>
            );
          })}
        </div>
      </div>

      {/* 控制流节点列表 */}
      <div className="space-y-2 text-xs flex-1 overflow-auto pr-1 scrollbar-invisible">
        {filteredNodes.map(node => {
          const Icon = node.icon;
          return (
            <div
              key={node.id}
              className="w-full h-8 px-2 rounded-md border border-white/10 bg-white/5 hover:bg-white/10 cursor-move flex items-center gap-2 text-gray-300 hover:text-white transition group"
              title={`${isZh ? node.name : node.nameEn} - ${isZh ? node.description : node.descriptionEn}`}
              draggable
              onDragStart={() => handleNodeDrag(node)}
            >
              {/* 图标 */}
              <div className={`w-4 h-4 rounded flex items-center justify-center text-white ${getColorClass(node.color)} flex-shrink-0`}>
                <Icon className="w-2.5 h-2.5" />
              </div>
              
              {/* 节点名称 */}
              <span className="truncate flex-1 text-[11px]">
                {isZh ? node.name : node.nameEn}
              </span>
              
              {/* 操作按钮 - 只在hover时显示 */}
              <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                <button
                  className="w-4 h-4 rounded flex items-center justify-center text-gray-500 hover:text-blue-600 hover:bg-blue-50"
                  onClick={(e) => {
                    e.stopPropagation();
                    onTestNode?.(node);
                  }}
                  title={isZh ? '测试' : 'Test'}
                >
                  <TestTube className="w-2.5 h-2.5" />
                </button>
                <button
                  className="w-4 h-4 rounded flex items-center justify-center text-gray-500 hover:text-blue-600 hover:bg-blue-50"
                  onClick={(e) => {
                    e.stopPropagation();
                    onConfigureNode?.(node);
                  }}
                  title={isZh ? '配置' : 'Configure'}
                >
                  <Settings className="w-2.5 h-2.5" />
                </button>
              </div>
            </div>
          );
        })}
        
        {filteredNodes.length === 0 && (
          <div className="text-center py-8 text-gray-500">
            <GitBranch className="w-8 h-8 mx-auto mb-2 opacity-50" />
            <p className="text-xs">{isZh ? '没有找到匹配的控制流节点' : 'No matching control flow nodes found'}</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default ControlFlowNodeLibrary;

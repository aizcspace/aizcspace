import React, { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { 
  Database,
  FileText,
  Calculator,
  Hash,
  Clock,
  User,
  Mail,
  Phone,
  MapPin,
  Calendar,
  DollarSign,
  Percent,
  Settings,
  TestTube,
  Search,
  BarChart3,
  Download,
  Upload,
  Copy,
  Trash2,
  Edit,
  Save
} from 'lucide-react';

// 通用节点类型定义
interface CommonNode {
  id: string;
  name: string;
  nameEn: string;
  category: string;
  icon: React.ComponentType<any>;
  description: string;
  descriptionEn: string;
  color: string;
}

// 通用节点数据
const COMMON_NODES: CommonNode[] = [
  // 数据处理
  {
    id: 'data_transform',
    name: '数据转换',
    nameEn: 'Data Transform',
    category: 'data',
    icon: Database,
    description: '数据格式转换和处理',
    descriptionEn: 'Data format transformation and processing',
    color: 'blue'
  },
  {
    id: 'data_filter',
    name: '数据过滤',
    nameEn: 'Data Filter',
    category: 'data',
    icon: Hash,
    description: '根据条件过滤数据',
    descriptionEn: 'Filter data based on conditions',
    color: 'blue'
  },
  {
    id: 'data_aggregate',
    name: '数据聚合',
    nameEn: 'Data Aggregate',
    category: 'data',
    icon: BarChart3,
    description: '数据统计和聚合',
    descriptionEn: 'Data statistics and aggregation',
    color: 'blue'
  },
  
  // 计算
  {
    id: 'calculator',
    name: '计算器',
    nameEn: 'Calculator',
    category: 'math',
    icon: Calculator,
    description: '数学计算和运算',
    descriptionEn: 'Mathematical calculations and operations',
    color: 'green'
  },
  {
    id: 'percentage',
    name: '百分比',
    nameEn: 'Percentage',
    category: 'math',
    icon: Percent,
    description: '百分比计算',
    descriptionEn: 'Percentage calculations',
    color: 'green'
  },
  {
    id: 'currency',
    name: '货币',
    nameEn: 'Currency',
    category: 'math',
    icon: DollarSign,
    description: '货币转换和计算',
    descriptionEn: 'Currency conversion and calculations',
    color: 'green'
  },
  
  // 时间
  {
    id: 'datetime',
    name: '日期时间',
    nameEn: 'DateTime',
    category: 'time',
    icon: Clock,
    description: '日期时间处理',
    descriptionEn: 'Date and time processing',
    color: 'purple'
  },
  {
    id: 'calendar',
    name: '日历',
    nameEn: 'Calendar',
    category: 'time',
    icon: Calendar,
    description: '日历相关操作',
    descriptionEn: 'Calendar-related operations',
    color: 'purple'
  },
  
  // 用户信息
  {
    id: 'user_info',
    name: '用户信息',
    nameEn: 'User Info',
    category: 'user',
    icon: User,
    description: '用户信息处理',
    descriptionEn: 'User information processing',
    color: 'orange'
  },
  {
    id: 'email',
    name: '邮件',
    nameEn: 'Email',
    category: 'user',
    icon: Mail,
    description: '邮件地址处理',
    descriptionEn: 'Email address processing',
    color: 'orange'
  },
  {
    id: 'phone',
    name: '电话',
    nameEn: 'Phone',
    category: 'user',
    icon: Phone,
    description: '电话号码处理',
    descriptionEn: 'Phone number processing',
    color: 'orange'
  },
  {
    id: 'location',
    name: '位置',
    nameEn: 'Location',
    category: 'user',
    icon: MapPin,
    description: '地理位置信息',
    descriptionEn: 'Geographic location information',
    color: 'orange'
  },
  
  // 文件操作
  {
    id: 'file_read',
    name: '读取文件',
    nameEn: 'Read File',
    category: 'file',
    icon: Download,
    description: '读取文件内容',
    descriptionEn: 'Read file contents',
    color: 'cyan'
  },
  {
    id: 'file_write',
    name: '写入文件',
    nameEn: 'Write File',
    category: 'file',
    icon: Upload,
    description: '写入文件内容',
    descriptionEn: 'Write file contents',
    color: 'cyan'
  },
  {
    id: 'file_copy',
    name: '复制文件',
    nameEn: 'Copy File',
    category: 'file',
    icon: Copy,
    description: '复制文件操作',
    descriptionEn: 'Copy file operations',
    color: 'cyan'
  },
  {
    id: 'file_delete',
    name: '删除文件',
    nameEn: 'Delete File',
    category: 'file',
    icon: Trash2,
    description: '删除文件操作',
    descriptionEn: 'Delete file operations',
    color: 'cyan'
  },
  
  // 文本处理
  {
    id: 'text_edit',
    name: '文本编辑',
    nameEn: 'Text Edit',
    category: 'text',
    icon: Edit,
    description: '文本编辑和处理',
    descriptionEn: 'Text editing and processing',
    color: 'pink'
  },
  {
    id: 'text_save',
    name: '保存文本',
    nameEn: 'Save Text',
    category: 'text',
    icon: Save,
    description: '保存文本内容',
    descriptionEn: 'Save text content',
    color: 'pink'
  },
  {
    id: 'document',
    name: '文档',
    nameEn: 'Document',
    category: 'text',
    icon: FileText,
    description: '文档处理',
    descriptionEn: 'Document processing',
    color: 'pink'
  }
];

interface CommonNodeLibraryProps {
  onNodeSelect: (nodeType: string, data: any) => void;
  onConfigureNode?: (data: any) => void;
  onTestNode?: (data: any) => void;
}

const CommonNodeLibrary: React.FC<CommonNodeLibraryProps> = ({
  onNodeSelect,
  onConfigureNode,
  onTestNode
}) => {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<string>('all');

  // 分类定义
  const categories = {
    all: { name: isZh ? '全部' : 'All', icon: Database },
    data: { name: isZh ? '数据处理' : 'Data Processing', icon: Database },
    math: { name: isZh ? '数学计算' : 'Math', icon: Calculator },
    time: { name: isZh ? '时间' : 'Time', icon: Clock },
    user: { name: isZh ? '用户信息' : 'User Info', icon: User },
    file: { name: isZh ? '文件操作' : 'File Operations', icon: FileText },
    text: { name: isZh ? '文本处理' : 'Text Processing', icon: Edit }
  };

  // 过滤节点
  const filteredNodes = COMMON_NODES.filter(node => {
    const matchesCategory = selectedCategory === 'all' || node.category === selectedCategory;
    const matchesSearch = (isZh ? node.name : node.nameEn).toLowerCase().includes(searchQuery.toLowerCase()) ||
                          (isZh ? node.description : node.descriptionEn).toLowerCase().includes(searchQuery.toLowerCase());
    return matchesCategory && matchesSearch;
  });

  const handleNodeDrag = (node: CommonNode) => {
    onNodeSelect('common', node);
  };

  const getColorClass = (color: string) => {
    const colorMap: Record<string, string> = {
      blue: 'bg-blue-500',
      green: 'bg-green-500',
      purple: 'bg-purple-500',
      orange: 'bg-orange-500',
      cyan: 'bg-cyan-500',
      pink: 'bg-pink-500',
      red: 'bg-red-500',
      yellow: 'bg-yellow-500',
      gray: 'bg-gray-500'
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
          placeholder={isZh ? '搜索通用节点...' : 'Search common nodes...'}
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

      {/* 通用节点列表 */}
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
            <Database className="w-8 h-8 mx-auto mb-2 opacity-50" />
            <p className="text-xs">{isZh ? '没有找到匹配的通用节点' : 'No matching common nodes found'}</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default CommonNodeLibrary;

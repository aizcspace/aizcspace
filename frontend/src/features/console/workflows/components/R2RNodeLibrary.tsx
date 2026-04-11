import React, { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { 
  Boxes,
  Brain,
  Database,
  Search,
  FileText,
  Image,
  Video,
  Radio,
  Settings,
  TestTube,
  Zap,
  Cpu,
  HardDrive,
  Network,
  Shield,
  Lock,
  Key,
  Eye,
  Download,
  Upload,
  RefreshCcw,
  Play,
  Pause,
  Square
} from 'lucide-react';

// R2R节点类型定义
interface R2RNode {
  id: string;
  name: string;
  nameEn: string;
  category: string;
  icon: React.ComponentType<any>;
  description: string;
  descriptionEn: string;
  color: string;
  type: string;
}

// R2R节点数据
const R2R_NODES: R2RNode[] = [
  // 数据输入
  {
    id: 'data_input',
    name: '数据输入',
    nameEn: 'Data Input',
    category: 'input',
    icon: Download,
    description: '输入各种格式的数据',
    descriptionEn: 'Input data in various formats',
    color: 'blue',
    type: 'input'
  },
  {
    id: 'file_upload',
    name: '文件上传',
    nameEn: 'File Upload',
    category: 'input',
    icon: Upload,
    description: '上传文件到R2R系统',
    descriptionEn: 'Upload files to R2R system',
    color: 'blue',
    type: 'input'
  },
  {
    id: 'text_input',
    name: '文本输入',
    nameEn: 'Text Input',
    category: 'input',
    icon: FileText,
    description: '输入文本数据',
    descriptionEn: 'Input text data',
    color: 'blue',
    type: 'input'
  },
  
  // 数据处理
  {
    id: 'data_processor',
    name: '数据处理器',
    nameEn: 'Data Processor',
    category: 'process',
    icon: Cpu,
    description: '处理和分析数据',
    descriptionEn: 'Process and analyze data',
    color: 'green',
    type: 'process'
  },
  {
    id: 'vector_embedding',
    name: '向量嵌入',
    nameEn: 'Vector Embedding',
    category: 'process',
    icon: Zap,
    description: '生成向量嵌入',
    descriptionEn: 'Generate vector embeddings',
    color: 'green',
    type: 'process'
  },
  {
    id: 'data_transform',
    name: '数据转换',
    nameEn: 'Data Transform',
    category: 'process',
    icon: RefreshCcw,
    description: '转换数据格式',
    descriptionEn: 'Transform data format',
    color: 'green',
    type: 'process'
  },
  
  // 存储
  {
    id: 'vector_store',
    name: '向量存储',
    nameEn: 'Vector Store',
    category: 'storage',
    icon: Database,
    description: '存储向量数据',
    descriptionEn: 'Store vector data',
    color: 'purple',
    type: 'storage'
  },
  {
    id: 'document_store',
    name: '文档存储',
    nameEn: 'Document Store',
    category: 'storage',
    icon: HardDrive,
    description: '存储文档数据',
    descriptionEn: 'Store document data',
    color: 'purple',
    type: 'storage'
  },
  {
    id: 'metadata_store',
    name: '元数据存储',
    nameEn: 'Metadata Store',
    category: 'storage',
    icon: Key,
    description: '存储元数据信息',
    descriptionEn: 'Store metadata information',
    color: 'purple',
    type: 'storage'
  },
  
  // 检索
  {
    id: 'vector_search',
    name: '向量搜索',
    nameEn: 'Vector Search',
    category: 'retrieval',
    icon: Search,
    description: '向量相似性搜索',
    descriptionEn: 'Vector similarity search',
    color: 'orange',
    type: 'retrieval'
  },
  {
    id: 'semantic_search',
    name: '语义搜索',
    nameEn: 'Semantic Search',
    category: 'retrieval',
    icon: Brain,
    description: '语义理解搜索',
    descriptionEn: 'Semantic understanding search',
    color: 'orange',
    type: 'retrieval'
  },
  {
    id: 'hybrid_search',
    name: '混合搜索',
    nameEn: 'Hybrid Search',
    category: 'retrieval',
    icon: Network,
    description: '混合多种搜索方式',
    descriptionEn: 'Hybrid multiple search methods',
    color: 'orange',
    type: 'retrieval'
  },
  
  // 生成
  {
    id: 'text_generator',
    name: '文本生成',
    nameEn: 'Text Generator',
    category: 'generation',
    icon: FileText,
    description: '生成文本内容',
    descriptionEn: 'Generate text content',
    color: 'cyan',
    type: 'generation'
  },
  {
    id: 'image_generator',
    name: '图像生成',
    nameEn: 'Image Generator',
    category: 'generation',
    icon: Image,
    description: '生成图像内容',
    descriptionEn: 'Generate image content',
    color: 'cyan',
    type: 'generation'
  },
  {
    id: 'audio_generator',
    name: '音频生成',
    nameEn: 'Audio Generator',
    category: 'generation',
    icon: Radio,
    description: '生成音频内容',
    descriptionEn: 'Generate audio content',
    color: 'cyan',
    type: 'generation'
  },
  {
    id: 'video_generator',
    name: '视频生成',
    nameEn: 'Video Generator',
    category: 'generation',
    icon: Video,
    description: '生成视频内容',
    descriptionEn: 'Generate video content',
    color: 'cyan',
    type: 'generation'
  },
  
  // 安全
  {
    id: 'auth_check',
    name: '身份验证',
    nameEn: 'Authentication',
    category: 'security',
    icon: Shield,
    description: '验证用户身份',
    descriptionEn: 'Verify user identity',
    color: 'red',
    type: 'security'
  },
  {
    id: 'permission_check',
    name: '权限检查',
    nameEn: 'Permission Check',
    category: 'security',
    icon: Lock,
    description: '检查用户权限',
    descriptionEn: 'Check user permissions',
    color: 'red',
    type: 'security'
  },
  {
    id: 'data_privacy',
    name: '数据隐私',
    nameEn: 'Data Privacy',
    category: 'security',
    icon: Eye,
    description: '保护数据隐私',
    descriptionEn: 'Protect data privacy',
    color: 'red',
    type: 'security'
  },
  
  // 控制
  {
    id: 'workflow_start',
    name: '工作流开始',
    nameEn: 'Workflow Start',
    category: 'control',
    icon: Play,
    description: '启动工作流',
    descriptionEn: 'Start workflow',
    color: 'gray',
    type: 'control'
  },
  {
    id: 'workflow_pause',
    name: '工作流暂停',
    nameEn: 'Workflow Pause',
    category: 'control',
    icon: Pause,
    description: '暂停工作流',
    descriptionEn: 'Pause workflow',
    color: 'gray',
    type: 'control'
  },
  {
    id: 'workflow_stop',
    name: '工作流停止',
    nameEn: 'Workflow Stop',
    category: 'control',
    icon: Square,
    description: '停止工作流',
    descriptionEn: 'Stop workflow',
    color: 'gray',
    type: 'control'
  }
];

interface R2RNodeLibraryProps {
  onNodeSelect: (nodeType: string, data: any) => void;
  onConfigureNode?: (data: any) => void;
  onTestNode?: (data: any) => void;
}

const R2RNodeLibrary: React.FC<R2RNodeLibraryProps> = ({
  onNodeSelect,
  onConfigureNode,
  onTestNode
}) => {
  const { isZh } = useLanguage();
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<string>('all');

  // 分类定义
  const categories = {
    all: { name: isZh ? '全部' : 'All', icon: Boxes },
    input: { name: isZh ? '数据输入' : 'Input', icon: Download },
    process: { name: isZh ? '数据处理' : 'Process', icon: Cpu },
    storage: { name: isZh ? '存储' : 'Storage', icon: Database },
    retrieval: { name: isZh ? '检索' : 'Retrieval', icon: Search },
    generation: { name: isZh ? '生成' : 'Generation', icon: Brain },
    security: { name: isZh ? '安全' : 'Security', icon: Shield },
    control: { name: isZh ? '控制' : 'Control', icon: Play }
  };

  // 过滤节点
  const filteredNodes = R2R_NODES.filter(node => {
    const matchesCategory = selectedCategory === 'all' || node.category === selectedCategory;
    const matchesSearch = (isZh ? node.name : node.nameEn).toLowerCase().includes(searchQuery.toLowerCase()) ||
                          (isZh ? node.description : node.descriptionEn).toLowerCase().includes(searchQuery.toLowerCase());
    return matchesCategory && matchesSearch;
  });

  const handleNodeDrag = (node: R2RNode) => {
    onNodeSelect('r2r', node);
  };

  const getColorClass = (color: string) => {
    const colorMap: Record<string, string> = {
      blue: 'bg-blue-500',
      green: 'bg-green-500',
      purple: 'bg-purple-500',
      orange: 'bg-orange-500',
      cyan: 'bg-cyan-500',
      red: 'bg-red-500',
      gray: 'bg-gray-500',
      yellow: 'bg-yellow-500',
      pink: 'bg-pink-500'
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
          placeholder={isZh ? '搜索R2R节点...' : 'Search R2R nodes...'}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="w-full pl-7 h-8 text-xs border border-gray-200 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 bg-white"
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
                    ? 'bg-blue-600 text-white' 
                    : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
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

      {/* R2R节点列表 */}
      <div className="space-y-2 text-xs flex-1 overflow-auto pr-1 scrollbar-invisible">
        {filteredNodes.map(node => {
          const Icon = node.icon;
          return (
            <div
              key={node.id}
              className="w-full h-8 px-2 rounded-md border border-slate-200 bg-white hover:bg-slate-50 cursor-move flex items-center gap-2 text-slate-700 transition group"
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
            <Boxes className="w-8 h-8 mx-auto mb-2 opacity-50" />
            <p className="text-xs">{isZh ? '没有找到匹配的R2R节点' : 'No matching R2R nodes found'}</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default R2RNodeLibrary;

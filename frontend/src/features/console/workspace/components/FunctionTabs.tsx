import { Button } from '../../../../components/ui/button';
import { Badge } from '../../../../components/ui/badge';
import { 
  MessageCircle, 
  Workflow, 
  Book,
  Plus,
  MoreHorizontal
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';

interface FunctionTab {
  id: 'chat' | 'workflow' | 'knowledge';
  name: string;
  nameEn: string;
  icon: any;
  count?: number;
  badge?: string;
}

interface FunctionTabsProps {
  currentFunction: 'chat' | 'workflow' | 'knowledge';
  onFunctionChange: (func: 'chat' | 'workflow' | 'knowledge') => void;
  onNewItem?: (type: 'chat' | 'workflow' | 'knowledge') => void;
  collapsed?: boolean;
}

export default function FunctionTabs({ 
  currentFunction, 
  onFunctionChange, 
  onNewItem,
  collapsed = false
}: FunctionTabsProps) {
  const { isZh } = useLanguage();

  const functionTabs: FunctionTab[] = [
    {
      id: 'chat',
      name: '对话',
      nameEn: 'Chat',
      icon: MessageCircle,
      count: 3,
      badge: '2'
    },
    {
      id: 'workflow',
      name: '工作流',
      nameEn: 'Workflow',
      icon: Workflow,
      count: 12,
      badge: '1'
    },
    {
      id: 'knowledge',
      name: '知识库',
      nameEn: 'Knowledge',
      icon: Book,
      count: 8
    }
  ];

  if (collapsed) {
    return (
      <div className="space-y-1">
        {functionTabs.map((tab) => (
          <Button
            key={tab.id}
            variant={currentFunction === tab.id ? 'default' : 'ghost'}
            size="sm"
            onClick={() => onFunctionChange(tab.id)}
            className="w-full justify-center"
            title={isZh ? tab.name : tab.nameEn}
          >
            <tab.icon className="w-4 h-4" />
            {tab.badge && (
              <Badge variant="destructive" className="ml-1 text-xs">
                {tab.badge}
              </Badge>
            )}
          </Button>
        ))}
      </div>
    );
  }

  return (
    <div className="space-y-1">
      {/* 头部 */}
      <div className="flex items-center justify-between px-2">
        <h3 className="text-sm font-medium text-gray-700">
          {isZh ? '功能切换' : 'Functions'}
        </h3>
        <div className="flex items-center space-x-1">
          <Button variant="ghost" size="sm" onClick={() => onNewItem?.(currentFunction)}>
            <Plus className="w-4 h-4" />
          </Button>
          <Button variant="ghost" size="sm">
            <MoreHorizontal className="w-4 h-4" />
          </Button>
        </div>
      </div>

      {/* 功能标签 */}
      <div className="space-y-1">
        {functionTabs.map((tab) => (
          <Button
            key={tab.id}
            variant={currentFunction === tab.id ? 'default' : 'ghost'}
            className="w-full justify-start"
            onClick={() => onFunctionChange(tab.id)}
          >
            <tab.icon className="w-4 h-4 mr-2" />
            <span className="flex-1 text-left">
              {isZh ? tab.name : tab.nameEn}
            </span>
            {tab.count && (
              <Badge variant="secondary" className="ml-2 text-xs">
                {tab.count}
              </Badge>
            )}
            {tab.badge && (
              <Badge variant="destructive" className="ml-2 text-xs">
                {tab.badge}
              </Badge>
            )}
          </Button>
        ))}
      </div>
    </div>
  );
}

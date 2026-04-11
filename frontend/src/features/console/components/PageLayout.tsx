import React from 'react';
import { Card, CardContent } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useLanguage } from '@/context/LanguageContext';

interface PageLayoutProps {
  children: React.ReactNode;
  className?: string;
}

interface TabPageLayoutProps {
  tabs: Array<{
    key: string;
    label: { zh: string; en: string };
    content: React.ReactNode;
  }>;
  defaultTab?: string;
  className?: string;
}

interface OverviewCardProps {
  title: { zh: string; en: string };
  value: string | number;
  subtitle?: { zh: string; en: string };
  icon: React.ComponentType<any>;
  color?: 'blue' | 'green' | 'orange' | 'purple' | 'red';
  trend?: 'up' | 'down' | 'stable';
  className?: string;
}

// 基础页面布局
export const PageLayout: React.FC<PageLayoutProps> = ({ children, className = '' }) => {
  return (
    <div className={`p-3 space-y-3 ${className}`}>
      {children}
    </div>
  );
};

// 标签页页面布局
export const TabPageLayout: React.FC<TabPageLayoutProps> = ({ 
  tabs, 
  defaultTab, 
  className = '' 
}) => {
  const { isZh } = useLanguage();
  const [activeTab, setActiveTab] = React.useState(defaultTab || tabs[0]?.key);

  return (
    <div className={`${className}`}>
      <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
        <TabsList className="grid w-full grid-cols-4 bg-gray-50 rounded-xl p-1 h-12 mb-6">
          {tabs.map((tab) => (
            <TabsTrigger 
              key={tab.key} 
              value={tab.key}
              className="data-[state=active]:bg-white data-[state=active]:text-blue-600 data-[state=active]:shadow-md font-semibold text-sm transition-all duration-300 hover:bg-white/50 rounded-lg data-[state=active]:scale-105"
            >
              {isZh ? tab.label.zh : tab.label.en}
            </TabsTrigger>
          ))}
        </TabsList>
        
        {tabs.map((tab) => (
          <TabsContent key={tab.key} value={tab.key} className="mt-0 p-6 min-h-96">
            {tab.content}
          </TabsContent>
        ))}
      </Tabs>
    </div>
  );
};

// 概览卡片组件
export const OverviewCard: React.FC<OverviewCardProps> = ({
  title,
  value,
  subtitle,
  icon: Icon,
  color = 'blue',
  trend,
  className = ''
}) => {
  const { isZh } = useLanguage();

  const colorClasses = {
    blue: 'bg-blue-100 text-blue-600',
    green: 'bg-green-100 text-green-600',
    orange: 'bg-orange-100 text-orange-600',
    purple: 'bg-purple-100 text-purple-600',
    red: 'bg-red-100 text-red-600'
  };

  const trendIcons = {
    up: '↗',
    down: '↘',
    stable: '→'
  };

  return (
    <Card className={`hover:shadow-lg hover:scale-102 transition-all duration-300 border-0 shadow-sm h-full ${className}`}>
      <CardContent className="p-1.5 flex flex-col justify-between h-full">
        <div className="flex items-center justify-between mb-1">
          <div className="text-xs font-medium text-gray-600">
            {isZh ? title.zh : title.en}
          </div>
          <div className={`w-4 h-4 ${colorClasses[color]} rounded-sm flex items-center justify-center`}>
            <Icon className="h-2.5 w-2.5" />
          </div>
        </div>
        <div className="text-sm font-bold text-gray-900">{value}</div>
        {subtitle && (
          <div className="text-xs text-gray-600 leading-tight">
            {isZh ? subtitle.zh : subtitle.en}
          </div>
        )}
        {trend && (
          <div className="flex items-center space-x-1">
            <span className="text-xs text-gray-500">
              {trendIcons[trend]}
            </span>
            <span className="text-xs text-gray-500">
              {isZh ? '趋势' : 'Trend'}
            </span>
          </div>
        )}
      </CardContent>
    </Card>
  );
};

// 快速操作按钮组件
interface QuickActionProps {
  title: { zh: string; en: string };
  icon: React.ComponentType<any>;
  color?: 'blue' | 'green' | 'orange' | 'purple';
  onClick?: () => void;
  className?: string;
}

export const QuickActionButton: React.FC<QuickActionProps> = ({
  title,
  icon: Icon,
  color = 'blue',
  onClick,
  className = ''
}) => {
  const { isZh } = useLanguage();

  const colorClasses = {
    blue: 'bg-gradient-to-br from-blue-500 to-blue-600 hover:from-blue-600 hover:to-blue-700 text-white border-0 shadow-lg hover:shadow-xl transform hover:scale-105 active:scale-95',
    green: 'border-2 border-green-200 hover:border-green-300 hover:bg-green-50 shadow-md hover:shadow-lg transform hover:scale-105 active:scale-95',
    orange: 'border-2 border-orange-200 hover:border-orange-300 hover:bg-orange-50 shadow-md hover:shadow-lg transform hover:scale-105 active:scale-95',
    purple: 'border-2 border-purple-200 hover:border-purple-300 hover:bg-purple-50 shadow-md hover:shadow-lg transform hover:scale-105 active:scale-95'
  };

  const iconColorClasses = {
    blue: 'bg-white/20',
    green: 'bg-green-100',
    orange: 'bg-orange-100',
    purple: 'bg-purple-100'
  };

  const iconTextClasses = {
    blue: 'text-white',
    green: 'text-green-600',
    orange: 'text-orange-600',
    purple: 'text-purple-600'
  };

  return (
    <button
      onClick={onClick}
      className={`h-10 flex flex-col items-center justify-center space-y-1 transition-all duration-300 ${colorClasses[color]} ${className}`}
    >
      <div className={`w-5 h-5 ${iconColorClasses[color]} rounded-sm flex items-center justify-center`}>
        <Icon className={`h-3 w-3 ${color === 'blue' ? iconTextClasses.blue : iconTextClasses[color]}`} />
      </div>
      <span className={`text-xs font-medium ${color === 'blue' ? 'text-white' : 'text-gray-700'}`}>
        {isZh ? title.zh : title.en}
      </span>
    </button>
  );
};

// 列表容器组件（带滚动效果）
interface ScrollableListProps {
  children: React.ReactNode;
  maxHeight?: string;
  className?: string;
}

export const ScrollableList: React.FC<ScrollableListProps> = ({
  children,
  maxHeight = '600px',
  className = ''
}) => {
  return (
    <div 
      className={`overflow-y-auto hide-scrollbar space-y-4 ${className}`}
      style={{ maxHeight }}
    >
      {children}
    </div>
  );
};

export default PageLayout;

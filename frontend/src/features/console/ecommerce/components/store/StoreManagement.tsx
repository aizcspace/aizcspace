/**
 * 店铺管理主组件
 * Store Management Main Component
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/hooks/use-toast';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  Palette,
  Layout,
  Menu,
  Image,
  Search,
  Settings,
  Eye,
  Save,
  Smartphone,
  Tablet,
  Monitor,
  Undo2,
  Redo2,
} from 'lucide-react';
import { ThemeSelector } from './ThemeSelector';
import { LayoutEditor } from './LayoutEditor';
import { NavigationEditor } from '../navigation/NavigationEditor';
import { BannerManager } from '../banner/BannerManager';
import { SEOManager } from '../seo/SEOManager';
import { StoreSettings } from '../../settings/StoreSettings';
import { useDragEditor } from '../../hooks/useStore';
import type { LayoutSection } from '../../types';

interface StoreManagementProps {
  storeId?: string;
}

type EditorTab = 'themes' | 'layout' | 'navigation' | 'banners' | 'seo' | 'settings';
type PreviewMode = 'desktop' | 'tablet' | 'mobile';

export function StoreManagement({ storeId }: StoreManagementProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [activeTab, setActiveTab] = useState<EditorTab>('layout');
  const [previewMode, setPreviewMode] = useState<PreviewMode>('desktop');
  const [isPreviewOpen, setIsPreviewOpen] = useState(false);

  const {
    sections,
    dragItems,
    editorState,
    canUndo,
    canRedo,
    addSection,
    removeSection,
    updateSection,
    moveSection,
    toggleSectionVisibility,
    undo,
    redo,
    setEditorState,
  } = useDragEditor();

  const handleSave = async () => {
    // Simulate saving
    await new Promise(resolve => setTimeout(resolve, 1000));
    toast({
      title: isZh ? '保存成功' : 'Saved Successfully',
      description: isZh ? '所有更改已保存' : 'All changes have been saved',
    });
  };

  const handlePreview = () => {
    setIsPreviewOpen(true);
    toast({
      title: isZh ? '预览模式' : 'Preview Mode',
      description: isZh ? '正在打开实时预览' : 'Opening live preview',
    });
  };

  return (
    <div className="flex h-full bg-slate-950">
      {/* Left Sidebar - Tools */}
      <div className="w-16 bg-slate-900/50 border-r border-white/10 flex flex-col">
        <div className="p-2 space-y-1">
          <Button
            variant={activeTab === 'themes' ? 'default' : 'ghost'}
            size="icon"
            onClick={() => setActiveTab('themes')}
            className={activeTab === 'themes' ? 'bg-orange-500 hover:bg-orange-600' : 'text-gray-400 hover:text-white hover:bg-white/5'}
            title={isZh ? '主题' : 'Themes'}
          >
            <Palette className="w-5 h-5" />
          </Button>
          <Button
            variant={activeTab === 'layout' ? 'default' : 'ghost'}
            size="icon"
            onClick={() => setActiveTab('layout')}
            className={activeTab === 'layout' ? 'bg-orange-500 hover:bg-orange-600' : 'text-gray-400 hover:text-white hover:bg-white/5'}
            title={isZh ? '布局' : 'Layout'}
          >
            <Layout className="w-5 h-5" />
          </Button>
          <Button
            variant={activeTab === 'navigation' ? 'default' : 'ghost'}
            size="icon"
            onClick={() => setActiveTab('navigation')}
            className={activeTab === 'navigation' ? 'bg-orange-500 hover:bg-orange-600' : 'text-gray-400 hover:text-white hover:bg-white/5'}
            title={isZh ? '导航' : 'Navigation'}
          >
            <Menu className="w-5 h-5" />
          </Button>
          <Button
            variant={activeTab === 'banners' ? 'default' : 'ghost'}
            size="icon"
            onClick={() => setActiveTab('banners')}
            className={activeTab === 'banners' ? 'bg-orange-500 hover:bg-orange-600' : 'text-gray-400 hover:text-white hover:bg-white/5'}
            title={isZh ? '轮播图' : 'Banners'}
          >
            <Image className="w-5 h-5" />
          </Button>
          <Button
            variant={activeTab === 'seo' ? 'default' : 'ghost'}
            size="icon"
            onClick={() => setActiveTab('seo')}
            className={activeTab === 'seo' ? 'bg-orange-500 hover:bg-orange-600' : 'text-gray-400 hover:text-white hover:bg-white/5'}
            title="SEO"
          >
            <Search className="w-5 h-5" />
          </Button>
          <Button
            variant={activeTab === 'settings' ? 'default' : 'ghost'}
            size="icon"
            onClick={() => setActiveTab('settings')}
            className={activeTab === 'settings' ? 'bg-orange-500 hover:bg-orange-600' : 'text-gray-400 hover:text-white hover:bg-white/5'}
            title={isZh ? '设置' : 'Settings'}
          >
            <Settings className="w-5 h-5" />
          </Button>
        </div>

        <div className="mt-auto p-2 space-y-1 border-t border-white/10">
          <Button
            variant="ghost"
            size="icon"
            onClick={undo}
            disabled={!canUndo}
            className="text-gray-400 hover:text-white hover:bg-white/5 disabled:opacity-30"
            title={isZh ? '撤销' : 'Undo'}
          >
            <Undo2 className="w-5 h-5" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            onClick={redo}
            disabled={!canRedo}
            className="text-gray-400 hover:text-white hover:bg-white/5 disabled:opacity-30"
            title={isZh ? '重做' : 'Redo'}
          >
            <Redo2 className="w-5 h-5" />
          </Button>
        </div>
      </div>

      {/* Main Content Area */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* Header */}
        <div className="h-14 bg-slate-900/50 border-b border-white/10 flex items-center justify-between px-4">
          <div className="flex items-center gap-4">
            <h2 className="text-lg font-semibold text-white">
              {activeTab === 'themes' && (isZh ? '主题设置' : 'Theme Settings')}
              {activeTab === 'layout' && (isZh ? '页面布局' : 'Page Layout')}
              {activeTab === 'navigation' && (isZh ? '导航配置' : 'Navigation')}
              {activeTab === 'banners' && (isZh ? '轮播图管理' : 'Banner Management')}
              {activeTab === 'seo' && 'SEO Optimization'}
              {activeTab === 'settings' && (isZh ? '店铺设置' : 'Store Settings')}
            </h2>
          </div>

          <div className="flex items-center gap-2">
            {/* Preview Mode Toggle */}
            <div className="flex items-center gap-1 bg-slate-800/50 rounded-lg p-1">
              <Button
                variant={previewMode === 'desktop' ? 'secondary' : 'ghost'}
                size="icon"
                onClick={() => setPreviewMode('desktop')}
                className="h-8 w-8"
              >
                <Monitor className="w-4 h-4" />
              </Button>
              <Button
                variant={previewMode === 'tablet' ? 'secondary' : 'ghost'}
                size="icon"
                onClick={() => setPreviewMode('tablet')}
                className="h-8 w-8"
              >
                <Tablet className="w-4 h-4" />
              </Button>
              <Button
                variant={previewMode === 'mobile' ? 'secondary' : 'ghost'}
                size="icon"
                onClick={() => setPreviewMode('mobile')}
                className="h-8 w-8"
              >
                <Smartphone className="w-4 h-4" />
              </Button>
            </div>

            <Button
              variant="outline"
              onClick={handlePreview}
              className="border-white/10 text-gray-300 hover:text-white hover:bg-white/5"
            >
              <Eye className="w-4 h-4 mr-2" />
              {isZh ? '预览' : 'Preview'}
            </Button>
            <Button
              onClick={handleSave}
              className="bg-orange-500 hover:bg-orange-600 text-white"
            >
              <Save className="w-4 h-4 mr-2" />
              {isZh ? '保存' : 'Save'}
            </Button>
          </div>
        </div>

        {/* Content */}
        <ScrollArea className="flex-1">
          <div className="p-6">
            {activeTab === 'themes' && <ThemeSelector />}
            {activeTab === 'layout' && (
              <LayoutEditor
                sections={sections}
                dragItems={dragItems}
                editorState={editorState}
                onAddSection={addSection}
                onRemoveSection={removeSection}
                onUpdateSection={updateSection}
                onMoveSection={moveSection}
                onToggleVisibility={toggleSectionVisibility}
                onEditorStateChange={setEditorState}
              />
            )}
            {activeTab === 'navigation' && <NavigationEditor />}
            {activeTab === 'banners' && <BannerManager />}
            {activeTab === 'seo' && <SEOManager />}
            {activeTab === 'settings' && <StoreSettings />}
          </div>
        </ScrollArea>
      </div>
    </div>
  );
}

/**
 * 布局编辑器组件
 * Layout Editor Component
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Separator } from '@/components/ui/separator';
import { Badge } from '@/components/ui/badge';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  GripVertical,
  Eye,
  EyeOff,
  Trash2,
  Settings,
  ChevronDown,
  ChevronUp,
  Plus,
  Layout,
  Type,
  Image,
  ShoppingBag,
  Grid3x3,
  Layers,
  Mail,
  Star,
  Clock,
  MousePointer,
  HelpCircle,
  Share2,
  Code,
} from 'lucide-react';
import type { LayoutSection, SectionType, DragItem, EditorState, SectionConfig, SectionStyles } from '../../types';

interface LayoutEditorProps {
  sections: LayoutSection[];
  dragItems: DragItem[];
  editorState: EditorState;
  onAddSection: (type: SectionType, index?: number) => void;
  onRemoveSection: (id: string) => void;
  onUpdateSection: (id: string, updates: { config?: Partial<SectionConfig>; styles?: Partial<SectionStyles> }) => void;
  onMoveSection: (fromIndex: number, toIndex: number) => void;
  onToggleVisibility: (id: string) => void;
  onEditorStateChange: (state: EditorState) => void;
}

const sectionIcons: Record<SectionType, React.ReactNode> = {
  hero: <Layout className="w-4 h-4" />,
  banner: <Image className="w-4 h-4" />,
  product_grid: <Grid3x3 className="w-4 h-4" />,
  product_carousel: <ShoppingBag className="w-4 h-4" />,
  category_grid: <Layers className="w-4 h-4" />,
  text: <Type className="w-4 h-4" />,
  image: <Image className="w-4 h-4" />,
  video: <Layout className="w-4 h-4" />,
  testimonials: <Star className="w-4 h-4" />,
  newsletter: <Mail className="w-4 h-4" />,
  countdown: <Clock className="w-4 h-4" />,
  social: <Share2 className="w-4 h-4" />,
  custom: <Code className="w-4 h-4" />,
};

export function LayoutEditor({
  sections,
  dragItems,
  editorState,
  onAddSection,
  onRemoveSection,
  onUpdateSection,
  onMoveSection,
  onToggleVisibility,
  onEditorStateChange,
}: LayoutEditorProps) {
  const { isZh } = useLanguage();
  const [selectedSectionId, setSelectedSectionId] = useState<string | null>(null);
  const [draggedIndex, setDraggedIndex] = useState<number | null>(null);

  const selectedSection = sections.find(s => s.id === selectedSectionId);

  const handleDragStart = (index: number) => {
    setDraggedIndex(index);
  };

  const handleDragOver = (e: React.DragEvent, index: number) => {
    e.preventDefault();
    if (draggedIndex === null || draggedIndex === index) return;
    onMoveSection(draggedIndex, index);
    setDraggedIndex(index);
  };

  const handleDragEnd = () => {
    setDraggedIndex(null);
  };

  const moveSectionUp = (index: number) => {
    if (index > 0) {
      onMoveSection(index, index - 1);
    }
  };

  const moveSectionDown = (index: number) => {
    if (index < sections.length - 1) {
      onMoveSection(index, index + 1);
    }
  };

  return (
    <div className="flex gap-6 h-full">
      {/* Left Sidebar - Components */}
      <div className="w-64 flex-shrink-0">
        <Card className="bg-slate-800/50 border-white/10">
          <CardContent className="p-4">
            <h4 className="text-sm font-medium text-white mb-4">
              {isZh ? '组件库' : 'Component Library'}
            </h4>
            <ScrollArea className="h-[calc(100vh-300px)]">
              <div className="space-y-2">
                {dragItems.map((item) => (
                  <Button
                    key={item.id}
                    variant="ghost"
                    className="w-full justify-start gap-3 text-gray-300 hover:text-white hover:bg-white/5"
                    onClick={() => onAddSection(item.type)}
                  >
                    {sectionIcons[item.type]}
                    <span className="text-sm">{item.name}</span>
                    <Plus className="w-4 h-4 ml-auto opacity-0 group-hover:opacity-100" />
                  </Button>
                ))}
              </div>
            </ScrollArea>
          </CardContent>
        </Card>
      </div>

      {/* Center - Section List */}
      <div className="flex-1">
        <Card className="bg-slate-800/50 border-white/10">
          <CardContent className="p-4">
            <div className="flex items-center justify-between mb-4">
              <h4 className="text-sm font-medium text-white">
                {isZh ? '页面区块' : 'Page Sections'}
              </h4>
              <Badge variant="outline" className="text-xs border-white/20 text-gray-400">
                {sections.length} {isZh ? '个区块' : 'sections'}
              </Badge>
            </div>

            <ScrollArea className="h-[calc(100vh-300px)]">
              <div className="space-y-2">
                {sections.map((section, index) => (
                  <div
                    key={section.id}
                    draggable
                    onDragStart={() => handleDragStart(index)}
                    onDragOver={(e) => handleDragOver(e, index)}
                    onDragEnd={handleDragEnd}
                    className={`group flex items-center gap-2 p-3 rounded-lg cursor-move transition-all ${
                      selectedSectionId === section.id
                        ? 'bg-orange-500/20 border border-orange-500/50'
                        : 'bg-slate-700/50 border border-transparent hover:border-white/20'
                    } ${!section.isVisible ? 'opacity-50' : ''}`}
                    onClick={() => setSelectedSectionId(section.id)}
                  >
                    <GripVertical className="w-4 h-4 text-gray-500" />

                    <div className="flex-1 min-w-0">
                      <div className="flex items-center gap-2">
                        {sectionIcons[section.type]}
                        <span className="text-sm font-medium text-white truncate">
                          {section.name}
                        </span>
                        {!section.isVisible && (
                          <Badge variant="secondary" className="text-xs bg-gray-500/20 text-gray-400">
                            {isZh ? '隐藏' : 'Hidden'}
                          </Badge>
                        )}
                      </div>
                      {section.config.title && (
                        <p className="text-xs text-gray-400 truncate mt-1">
                          {section.config.title}
                        </p>
                      )}
                    </div>

                    <div className="flex items-center gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-7 w-7 text-gray-400 hover:text-white hover:bg-white/5"
                        onClick={(e) => {
                          e.stopPropagation();
                          moveSectionUp(index);
                        }}
                        disabled={index === 0}
                      >
                        <ChevronUp className="w-4 h-4" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-7 w-7 text-gray-400 hover:text-white hover:bg-white/5"
                        onClick={(e) => {
                          e.stopPropagation();
                          moveSectionDown(index);
                        }}
                        disabled={index === sections.length - 1}
                      >
                        <ChevronDown className="w-4 h-4" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-7 w-7 text-gray-400 hover:text-white hover:bg-white/5"
                        onClick={(e) => {
                          e.stopPropagation();
                          onToggleVisibility(section.id);
                        }}
                      >
                        {section.isVisible ? (
                          <Eye className="w-4 h-4" />
                        ) : (
                          <EyeOff className="w-4 h-4" />
                        )}
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-7 w-7 text-gray-400 hover:text-red-400 hover:bg-red-500/10"
                        onClick={(e) => {
                          e.stopPropagation();
                          onRemoveSection(section.id);
                        }}
                      >
                        <Trash2 className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>
                ))}

                {sections.length === 0 && (
                  <div className="text-center py-12 border border-dashed border-white/20 rounded-lg">
                    <Layout className="w-12 h-12 text-gray-500 mx-auto mb-4" />
                    <p className="text-gray-400">
                      {isZh ? '点击左侧组件添加到页面' : 'Click components from the left to add'}
                    </p>
                  </div>
                )}
              </div>
            </ScrollArea>
          </CardContent>
        </Card>
      </div>

      {/* Right Sidebar - Section Settings */}
      <div className="w-80 flex-shrink-0">
        <Card className="bg-slate-800/50 border-white/10">
          <CardContent className="p-4">
            {selectedSection ? (
              <>
                <div className="flex items-center justify-between mb-4">
                  <h4 className="text-sm font-medium text-white">
                    {isZh ? '区块设置' : 'Section Settings'}
                  </h4>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="h-7 w-7 text-gray-400 hover:text-white"
                    onClick={() => setSelectedSectionId(null)}
                  >
                    <Settings className="w-4 h-4" />
                  </Button>
                </div>

                <ScrollArea className="h-[calc(100vh-300px)]">
                  <div className="space-y-4">
                    {/* Basic Settings */}
                    <div className="space-y-2">
                      <Label className="text-white text-sm">
                        {isZh ? '区块名称' : 'Section Name'}
                      </Label>
                      <Input
                        value={selectedSection.name}
                        onChange={(e) => onUpdateSection(selectedSection.id, { config: { title: e.target.value } })}
                        className="bg-slate-700/50 border-white/10 text-white"
                      />
                    </div>

                    {selectedSection.config.title !== undefined && (
                      <div className="space-y-2">
                        <Label className="text-white text-sm">
                          {isZh ? '标题' : 'Title'}
                        </Label>
                        <Input
                          value={selectedSection.config.title}
                          onChange={(e) => onUpdateSection(selectedSection.id, { config: { title: e.target.value } })}
                          className="bg-slate-700/50 border-white/10 text-white"
                          placeholder={isZh ? '输入标题' : 'Enter title'}
                        />
                      </div>
                    )}

                    {selectedSection.config.subtitle !== undefined && (
                      <div className="space-y-2">
                        <Label className="text-white text-sm">
                          {isZh ? '副标题' : 'Subtitle'}
                        </Label>
                        <Input
                          value={selectedSection.config.subtitle}
                          onChange={(e) => onUpdateSection(selectedSection.id, { config: { subtitle: e.target.value } })}
                          className="bg-slate-700/50 border-white/10 text-white"
                          placeholder={isZh ? '输入副标题' : 'Enter subtitle'}
                        />
                      </div>
                    )}

                    {selectedSection.config.content !== undefined && (
                      <div className="space-y-2">
                        <Label className="text-white text-sm">
                          {isZh ? '内容' : 'Content'}
                        </Label>
                        <textarea
                          value={selectedSection.config.content}
                          onChange={(e) => onUpdateSection(selectedSection.id, { config: { content: e.target.value } })}
                          className="w-full h-24 px-3 py-2 bg-slate-700/50 border border-white/10 rounded-md text-white text-sm resize-none focus:outline-none focus:ring-2 focus:ring-orange-500/50"
                          placeholder={isZh ? '输入内容' : 'Enter content'}
                        />
                      </div>
                    )}

                    {selectedSection.config.buttonText !== undefined && (
                      <div className="space-y-2">
                        <Label className="text-white text-sm">
                          {isZh ? '按钮文字' : 'Button Text'}
                        </Label>
                        <Input
                          value={selectedSection.config.buttonText}
                          onChange={(e) => onUpdateSection(selectedSection.id, { config: { buttonText: e.target.value } })}
                          className="bg-slate-700/50 border-white/10 text-white"
                          placeholder={isZh ? '例如：了解更多' : 'e.g., Learn More'}
                        />
                      </div>
                    )}

                    {selectedSection.config.link !== undefined && (
                      <div className="space-y-2">
                        <Label className="text-white text-sm">
                          {isZh ? '链接' : 'Link'}
                        </Label>
                        <Input
                          value={selectedSection.config.link}
                          onChange={(e) => onUpdateSection(selectedSection.id, { config: { link: e.target.value } })}
                          className="bg-slate-700/50 border-white/10 text-white"
                          placeholder={isZh ? '输入链接地址' : 'Enter link URL'}
                        />
                      </div>
                    )}

                    <Separator className="bg-white/10" />

                    {/* Style Settings */}
                    <div className="space-y-2">
                      <Label className="text-white text-sm">
                        {isZh ? '样式设置' : 'Style Settings'}
                      </Label>

                      <div className="grid grid-cols-2 gap-2">
                        <div className="space-y-1">
                          <Label className="text-xs text-gray-400">
                            {isZh ? '上边距' : 'Margin Top'}
                          </Label>
                          <Input
                            type="number"
                            value={selectedSection.styles.marginTop || 0}
                            onChange={(e) => onUpdateSection(selectedSection.id, { styles: { marginTop: parseInt(e.target.value) } })}
                            className="bg-slate-700/50 border-white/10 text-white"
                          />
                        </div>
                        <div className="space-y-1">
                          <Label className="text-xs text-gray-400">
                            {isZh ? '下边距' : 'Margin Bottom'}
                          </Label>
                          <Input
                            type="number"
                            value={selectedSection.styles.marginBottom || 0}
                            onChange={(e) => onUpdateSection(selectedSection.id, { styles: { marginBottom: parseInt(e.target.value) } })}
                            className="bg-slate-700/50 border-white/10 text-white"
                          />
                        </div>
                      </div>

                      <div className="grid grid-cols-2 gap-2">
                        <div className="space-y-1">
                          <Label className="text-xs text-gray-400">
                            {isZh ? '上内边距' : 'Padding Top'}
                          </Label>
                          <Input
                            type="number"
                            value={selectedSection.styles.paddingTop || 0}
                            onChange={(e) => onUpdateSection(selectedSection.id, { styles: { paddingTop: parseInt(e.target.value) } })}
                            className="bg-slate-700/50 border-white/10 text-white"
                          />
                        </div>
                        <div className="space-y-1">
                          <Label className="text-xs text-gray-400">
                            {isZh ? '下内边距' : 'Padding Bottom'}
                          </Label>
                          <Input
                            type="number"
                            value={selectedSection.styles.paddingBottom || 0}
                            onChange={(e) => onUpdateSection(selectedSection.id, { styles: { paddingBottom: parseInt(e.target.value) } })}
                            className="bg-slate-700/50 border-white/10 text-white"
                          />
                        </div>
                      </div>

                      {selectedSection.config.backgroundColor !== undefined && (
                        <div className="space-y-1">
                          <Label className="text-xs text-gray-400">
                            {isZh ? '背景颜色' : 'Background Color'}
                          </Label>
                          <div className="flex gap-2">
                            <Input
                              type="color"
                              value={selectedSection.config.backgroundColor || '#ffffff'}
                              onChange={(e) => onUpdateSection(selectedSection.id, { config: { backgroundColor: e.target.value } })}
                              className="w-12 h-9 bg-slate-700/50 border-white/10"
                            />
                            <Input
                              value={selectedSection.config.backgroundColor || '#ffffff'}
                              onChange={(e) => onUpdateSection(selectedSection.id, { config: { backgroundColor: e.target.value } })}
                              className="flex-1 bg-slate-700/50 border-white/10 text-white"
                            />
                          </div>
                        </div>
                      )}

                      {selectedSection.config.textColor !== undefined && (
                        <div className="space-y-1">
                          <Label className="text-xs text-gray-400">
                            {isZh ? '文字颜色' : 'Text Color'}
                          </Label>
                          <div className="flex gap-2">
                            <Input
                              type="color"
                              value={selectedSection.config.textColor || '#000000'}
                              onChange={(e) => onUpdateSection(selectedSection.id, { config: { textColor: e.target.value } })}
                              className="w-12 h-9 bg-slate-700/50 border-white/10"
                            />
                            <Input
                              value={selectedSection.config.textColor || '#000000'}
                              onChange={(e) => onUpdateSection(selectedSection.id, { config: { textColor: e.target.value } })}
                              className="flex-1 bg-slate-700/50 border-white/10 text-white"
                            />
                          </div>
                        </div>
                      )}
                    </div>

                    <Separator className="bg-white/10" />

                    {/* Visibility Toggle */}
                    <div className="flex items-center justify-between">
                      <Label className="text-white text-sm">
                        {isZh ? '可见性' : 'Visibility'}
                      </Label>
                      <Switch
                        checked={selectedSection.isVisible}
                        onCheckedChange={() => onToggleVisibility(selectedSection.id)}
                      />
                    </div>
                  </div>
                </ScrollArea>
              </>
            ) : (
              <div className="text-center py-12">
                <Settings className="w-12 h-12 text-gray-500 mx-auto mb-4" />
                <p className="text-gray-400">
                  {isZh ? '选择一个区块进行编辑' : 'Select a section to edit'}
                </p>
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

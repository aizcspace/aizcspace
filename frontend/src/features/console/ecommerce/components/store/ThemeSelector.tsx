/**
 * 主题选择器组件
 * Theme Selector Component
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Badge } from '@/components/ui/badge';
import { Check, Palette, Plus, Sparkles } from 'lucide-react';
import { useStoreThemes } from '../../hooks/useStore';

export function ThemeSelector() {
  const { isZh } = useLanguage();
  const {
    themes,
    currentTheme,
    isLoading,
    applyTheme,
    createCustomTheme,
  } = useStoreThemes();

  const [isCustomDialogOpen, setIsCustomDialogOpen] = useState(false);
  const [customThemeName, setCustomThemeName] = useState('');
  const [primaryColor, setPrimaryColor] = useState('#3b82f6');
  const [isDark, setIsDark] = useState(false);

  const presetThemes = themes.filter(t => !t.isCustom);
  const customThemes = themes.filter(t => t.isCustom);

  const handleCreateCustomTheme = () => {
    if (!customThemeName.trim()) return;

    createCustomTheme({
      name: customThemeName,
      primaryColor,
      isDark,
    });

    setIsCustomDialogOpen(false);
    setCustomThemeName('');
    setPrimaryColor('#3b82f6');
    setIsDark(false);
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h3 className="text-lg font-semibold text-white">
            {isZh ? '选择主题' : 'Choose Theme'}
          </h3>
          <p className="text-sm text-gray-400 mt-1">
            {isZh ? '选择一个主题来定义店铺的外观和风格' : 'Select a theme to define your store\'s look and feel'}
          </p>
        </div>
        <Button
          onClick={() => setIsCustomDialogOpen(true)}
          className="bg-orange-500 hover:bg-orange-600"
        >
          <Plus className="w-4 h-4 mr-2" />
          {isZh ? '自定义主题' : 'Custom Theme'}
        </Button>
      </div>

      <Tabs defaultValue="preset" className="w-full">
        <TabsList className="bg-slate-800/50 border-white/10">
          <TabsTrigger value="preset" className="data-[state=active]:bg-orange-500">
            <Palette className="w-4 h-4 mr-2" />
            {isZh ? '预设主题' : 'Preset Themes'}
          </TabsTrigger>
          <TabsTrigger value="custom" className="data-[state=active]:bg-orange-500">
            <Sparkles className="w-4 h-4 mr-2" />
            {isZh ? '自定义主题' : 'Custom Themes'}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="preset" className="mt-6">
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {presetThemes.map((theme) => (
              <Card
                key={theme.id}
                className={`bg-slate-800/50 border-white/10 cursor-pointer transition-all hover:border-orange-500/50 ${
                  currentTheme.id === theme.id ? 'ring-2 ring-orange-500' : ''
                }`}
                onClick={() => applyTheme(theme)}
              >
                <CardHeader className="pb-3">
                  <div className="flex items-center justify-between">
                    <CardTitle className="text-white text-base">{theme.name}</CardTitle>
                    {currentTheme.id === theme.id && (
                      <Badge className="bg-green-500/20 text-green-400 border-0">
                        <Check className="w-3 h-3 mr-1" />
                        {isZh ? '使用中' : 'Active'}
                      </Badge>
                    )}
                  </div>
                  {theme.description && (
                    <p className="text-xs text-gray-400 mt-1">{theme.description}</p>
                  )}
                </CardHeader>
                <CardContent>
                  {/* Theme Preview */}
                  <div
                    className="h-32 rounded-lg overflow-hidden"
                    style={{
                      background: theme.isDark ? '#0f172a' : theme.backgroundColor,
                    }}
                  >
                    <div className="h-full flex flex-col">
                      {/* Header Preview */}
                      <div
                        className="h-8 flex items-center px-3"
                        style={{ background: theme.primaryColor }}
                      >
                        <div className="w-16 h-2 rounded bg-white/20" />
                      </div>
                      {/* Content Preview */}
                      <div className="flex-1 p-3 space-y-2">
                        <div
                          className="h-4 w-3/4 rounded"
                          style={{ background: theme.textColor, opacity: 0.8 }}
                        />
                        <div
                          className="h-3 w-1/2 rounded"
                          style={{ background: theme.textColor, opacity: 0.5 }}
                        />
                        <div className="flex gap-2 mt-3">
                          <div
                            className="h-6 w-16 rounded"
                            style={{ background: theme.primaryColor }}
                          />
                          <div
                            className="h-6 w-16 rounded"
                            style={{ background: theme.secondaryColor }}
                          />
                        </div>
                      </div>
                    </div>
                  </div>

                  {/* Color Palette */}
                  <div className="flex gap-2 mt-3">
                    <div
                      className="w-6 h-6 rounded-full border border-white/20"
                      style={{ background: theme.primaryColor }}
                      title="Primary"
                    />
                    <div
                      className="w-6 h-6 rounded-full border border-white/20"
                      style={{ background: theme.secondaryColor }}
                      title="Secondary"
                    />
                    <div
                      className="w-6 h-6 rounded-full border border-white/20"
                      style={{ background: theme.backgroundColor }}
                      title="Background"
                    />
                    <div
                      className="w-6 h-6 rounded-full border border-white/20"
                      style={{ background: theme.textColor }}
                      title="Text"
                    />
                    {theme.isDark && (
                      <Badge variant="outline" className="text-xs border-white/20 text-gray-400">
                        {isZh ? '深色' : 'Dark'}
                      </Badge>
                    )}
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </TabsContent>

        <TabsContent value="custom" className="mt-6">
          {customThemes.length === 0 ? (
            <div className="text-center py-12">
              <Palette className="w-12 h-12 text-gray-500 mx-auto mb-4" />
              <p className="text-gray-400">
                {isZh ? '还没有自定义主题' : 'No custom themes yet'}
              </p>
              <Button
                onClick={() => setIsCustomDialogOpen(true)}
                className="mt-4 bg-orange-500 hover:bg-orange-600"
              >
                <Plus className="w-4 h-4 mr-2" />
                {isZh ? '创建自定义主题' : 'Create Custom Theme'}
              </Button>
            </div>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              {customThemes.map((theme) => (
                <Card
                  key={theme.id}
                  className={`bg-slate-800/50 border-white/10 cursor-pointer transition-all hover:border-orange-500/50 ${
                    currentTheme.id === theme.id ? 'ring-2 ring-orange-500' : ''
                  }`}
                  onClick={() => applyTheme(theme)}
                >
                  <CardHeader className="pb-3">
                    <div className="flex items-center justify-between">
                      <CardTitle className="text-white text-base">{theme.name}</CardTitle>
                      <Badge variant="outline" className="text-xs border-orange-500/30 text-orange-400">
                        {isZh ? '自定义' : 'Custom'}
                      </Badge>
                    </div>
                  </CardHeader>
                  <CardContent>
                    <div
                      className="h-32 rounded-lg overflow-hidden"
                      style={{ background: theme.isDark ? '#0f172a' : theme.backgroundColor }}
                    >
                      <div className="h-full flex flex-col">
                        <div
                          className="h-8 flex items-center px-3"
                          style={{ background: theme.primaryColor }}
                        >
                          <div className="w-16 h-2 rounded bg-white/20" />
                        </div>
                        <div className="flex-1 p-3 space-y-2">
                          <div
                            className="h-4 w-3/4 rounded"
                            style={{ background: theme.textColor, opacity: 0.8 }}
                          />
                          <div className="flex gap-2 mt-3">
                            <div
                              className="h-6 w-16 rounded"
                              style={{ background: theme.primaryColor }}
                            />
                          </div>
                        </div>
                      </div>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </TabsContent>
      </Tabs>

      {/* Custom Theme Dialog */}
      <Dialog open={isCustomDialogOpen} onOpenChange={setIsCustomDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 max-w-md">
          <DialogHeader>
            <DialogTitle className="text-white">
              {isZh ? '创建自定义主题' : 'Create Custom Theme'}
            </DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh ? '自定义您的店铺主题颜色和样式' : 'Customize your store theme colors and style'}
            </DialogDescription>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label className="text-white">{isZh ? '主题名称' : 'Theme Name'}</Label>
              <Input
                value={customThemeName}
                onChange={(e) => setCustomThemeName(e.target.value)}
                placeholder={isZh ? '例如：我的主题' : 'e.g., My Theme'}
                className="bg-slate-800/50 border-white/10 text-white"
              />
            </div>
            <div className="space-y-2">
              <Label className="text-white">{isZh ? '主色调' : 'Primary Color'}</Label>
              <div className="flex gap-2">
                <Input
                  type="color"
                  value={primaryColor}
                  onChange={(e) => setPrimaryColor(e.target.value)}
                  className="w-16 h-10 bg-slate-800/50 border-white/10"
                />
                <Input
                  value={primaryColor}
                  onChange={(e) => setPrimaryColor(e.target.value)}
                  className="flex-1 bg-slate-800/50 border-white/10 text-white"
                />
              </div>
            </div>
            <div className="flex items-center justify-between">
              <Label className="text-white">{isZh ? '深色模式' : 'Dark Mode'}</Label>
              <Switch checked={isDark} onCheckedChange={setIsDark} />
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <Button
              variant="outline"
              onClick={() => setIsCustomDialogOpen(false)}
              className="border-white/10 text-gray-300 hover:text-white hover:bg-white/5"
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              onClick={handleCreateCustomTheme}
              disabled={!customThemeName.trim()}
              className="bg-orange-500 hover:bg-orange-600 text-white"
            >
              {isZh ? '创建' : 'Create'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}

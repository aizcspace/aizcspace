/**
 * 轮播图管理组件
 * Banner Manager Component
 */

import { useState, useRef } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { useToast } from '@/hooks/use-toast';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  Plus,
  Trash2,
  Edit,
  GripVertical,
  ChevronUp,
  ChevronDown,
  Image,
  Upload,
  Eye,
  EyeOff,
  Link,
  Clock,
  Monitor,
  Smartphone,
  Tablet,
} from 'lucide-react';
import type { Banner, BannerSlide, BannerSettings } from '../../types/store';

export function BannerManager() {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [banners, setBanners] = useState<Banner[]>([
    {
      id: 'banner-1',
      name: isZh ? '首页主轮播' : 'Homepage Main Slider',
      type: 'slider',
      slides: [
        {
          id: 'slide-1',
          type: 'image',
          mediaUrl: 'https://picsum.photos/1200/400?random=1',
          mobileMediaUrl: 'https://picsum.photos/800/600?random=1',
          title: isZh ? '欢迎来到我们的店铺' : 'Welcome to Our Store',
          subtitle: isZh ? '发现最新潮流单品' : 'Discover Latest Trends',
          buttonText: isZh ? '立即选购' : 'Shop Now',
          buttonLink: '/products',
          textAlignment: 'center',
          isActive: true,
          sortOrder: 0,
        },
        {
          id: 'slide-2',
          type: 'image',
          mediaUrl: 'https://picsum.photos/1200/400?random=2',
          mobileMediaUrl: 'https://picsum.photos/800/600?random=2',
          title: isZh ? '夏季大促' : 'Summer Sale',
          subtitle: isZh ? '全场商品低至5折' : 'Up to 50% Off',
          buttonText: isZh ? '查看优惠' : 'View Deals',
          buttonLink: '/sale',
          textAlignment: 'center',
          isActive: true,
          sortOrder: 1,
        },
      ],
      settings: {
        autoplay: true,
        autoplaySpeed: 5000,
        transition: 'slide',
        transitionSpeed: 500,
        showArrows: true,
        showDots: true,
        dotsPosition: 'bottom',
        loop: true,
        pauseOnHover: true,
        height: 'large',
        fullWidth: true,
        lazyLoad: true,
      },
      isActive: true,
      displayRules: {
        pages: ['home'],
        devices: ['desktop', 'tablet', 'mobile'],
      },
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    },
  ]);

  const [selectedBanner, setSelectedBanner] = useState<Banner | null>(banners[0]);
  const [isSlideDialogOpen, setIsSlideDialogOpen] = useState(false);
  const [editingSlide, setEditingSlide] = useState<BannerSlide | null>(null);

  const handleAddBanner = () => {
    const newBanner: Banner = {
      id: `banner-${Date.now()}`,
      name: isZh ? '新轮播图' : 'New Banner',
      type: 'slider',
      slides: [],
      settings: {
        autoplay: true,
        autoplaySpeed: 5000,
        transition: 'slide',
        transitionSpeed: 500,
        showArrows: true,
        showDots: true,
        dotsPosition: 'bottom',
        loop: true,
        pauseOnHover: true,
        height: 'medium',
        fullWidth: true,
        lazyLoad: true,
      },
      isActive: true,
      displayRules: {
        pages: ['home'],
        devices: ['desktop', 'tablet', 'mobile'],
      },
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
    };
    setBanners(prev => [...prev, newBanner]);
    setSelectedBanner(newBanner);
    toast({
      title: isZh ? '轮播图已创建' : 'Banner Created',
    });
  };

  const handleDeleteBanner = (id: string) => {
    setBanners(prev => prev.filter(b => b.id !== id));
    if (selectedBanner?.id === id) {
      setSelectedBanner(null);
    }
    toast({
      title: isZh ? '轮播图已删除' : 'Banner Deleted',
    });
  };

  const handleAddSlide = () => {
    if (!selectedBanner) return;

    const newSlide: BannerSlide = {
      id: `slide-${Date.now()}`,
      type: 'image',
      mediaUrl: '',
      title: '',
      subtitle: '',
      buttonText: isZh ? '了解更多' : 'Learn More',
      buttonLink: '/',
      textAlignment: 'center',
      isActive: true,
      sortOrder: selectedBanner.slides.length,
    };

    const updatedBanner = {
      ...selectedBanner,
      slides: [...selectedBanner.slides, newSlide],
      updatedAt: new Date().toISOString(),
    };

    setSelectedBanner(updatedBanner);
    setBanners(prev => prev.map(b => b.id === updatedBanner.id ? updatedBanner : b));
    setEditingSlide(newSlide);
    setIsSlideDialogOpen(true);
  };

  const handleUpdateSlide = (slideId: string, updates: Partial<BannerSlide>) => {
    if (!selectedBanner) return;

    const updatedBanner = {
      ...selectedBanner,
      slides: selectedBanner.slides.map(s =>
        s.id === slideId ? { ...s, ...updates } : s
      ),
      updatedAt: new Date().toISOString(),
    };

    setSelectedBanner(updatedBanner);
    setBanners(prev => prev.map(b => b.id === updatedBanner.id ? updatedBanner : b));
  };

  const handleDeleteSlide = (slideId: string) => {
    if (!selectedBanner) return;

    const updatedBanner = {
      ...selectedBanner,
      slides: selectedBanner.slides.filter(s => s.id !== slideId),
      updatedAt: new Date().toISOString(),
    };

    setSelectedBanner(updatedBanner);
    setBanners(prev => prev.map(b => b.id === updatedBanner.id ? updatedBanner : b));
    toast({
      title: isZh ? '幻灯片已删除' : 'Slide Deleted',
    });
  };

  const handleMoveSlide = (index: number, direction: 'up' | 'down') => {
    if (!selectedBanner) return;

    const newIndex = direction === 'up' ? index - 1 : index + 1;
    if (newIndex < 0 || newIndex >= selectedBanner.slides.length) return;

    const slides = [...selectedBanner.slides];
    [slides[index], slides[newIndex]] = [slides[newIndex], slides[index]];

    const updatedBanner = {
      ...selectedBanner,
      slides,
      updatedAt: new Date().toISOString(),
    };

    setSelectedBanner(updatedBanner);
    setBanners(prev => prev.map(b => b.id === updatedBanner.id ? updatedBanner : b));
  };

  const handleFileUpload = () => {
    fileInputRef.current?.click();
  };

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file && editingSlide) {
      // Simulate upload
      const imageUrl = URL.createObjectURL(file);
      handleUpdateSlide(editingSlide.id, { mediaUrl: imageUrl });
      toast({
        title: isZh ? '图片已上传' : 'Image Uploaded',
      });
    }
  };

  return (
    <div className="flex gap-6 h-full">
      {/* Left Sidebar - Banner List */}
      <div className="w-64 flex-shrink-0">
        <Card className="bg-slate-800/50 border-white/10">
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between">
              <CardTitle className="text-white text-sm">
                {isZh ? '轮播图列表' : 'Banners'}
              </CardTitle>
              <Button size="sm" className="bg-orange-500 hover:bg-orange-600" onClick={handleAddBanner}>
                <Plus className="w-4 h-4" />
              </Button>
            </div>
          </CardHeader>
          <CardContent className="p-2">
            <ScrollArea className="h-[calc(100vh-350px)]">
              <div className="space-y-2">
                {banners.map((banner) => (
                  <div
                    key={banner.id}
                    className={`p-3 rounded-lg cursor-pointer transition-all ${
                      selectedBanner?.id === banner.id
                        ? 'bg-orange-500/20 border border-orange-500/50'
                        : 'bg-slate-700/30 border border-transparent hover:border-white/20'
                    }`}
                    onClick={() => setSelectedBanner(banner)}
                  >
                    <div className="flex items-center justify-between">
                      <span className="text-sm text-white font-medium truncate">
                        {banner.name}
                      </span>
                      {!banner.isActive && (
                        <Badge variant="secondary" className="text-xs bg-gray-500/20 text-gray-400">
                          {isZh ? '禁用' : 'Disabled'}
                        </Badge>
                      )}
                    </div>
                    <p className="text-xs text-gray-400 mt-1">
                      {banner.slides.length} {isZh ? '张幻灯片' : 'slides'}
                    </p>
                  </div>
                ))}
              </div>
            </ScrollArea>
          </CardContent>
        </Card>
      </div>

      {/* Main Content */}
      <div className="flex-1 space-y-4">
        {selectedBanner ? (
          <>
            {/* Banner Settings */}
            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader className="pb-3">
                <div className="flex items-center justify-between">
                  <CardTitle className="text-white text-base">
                    {selectedBanner.name}
                  </CardTitle>
                  <div className="flex items-center gap-2">
                    <Switch
                      checked={selectedBanner.isActive}
                      onCheckedChange={(checked) => {
                        const updated = { ...selectedBanner, isActive: checked };
                        setSelectedBanner(updated);
                        setBanners(prev => prev.map(b => b.id === updated.id ? updated : b));
                      }}
                    />
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-8 w-8 text-gray-400 hover:text-red-400"
                      onClick={() => handleDeleteBanner(selectedBanner.id)}
                    >
                      <Trash2 className="w-4 h-4" />
                    </Button>
                  </div>
                </div>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-3 gap-4">
                  <div className="space-y-2">
                    <Label className="text-white text-sm">{isZh ? '自动播放' : 'Autoplay'}</Label>
                    <Switch
                      checked={selectedBanner.settings.autoplay}
                      onCheckedChange={(checked) => {
                        const updated = {
                          ...selectedBanner,
                          settings: { ...selectedBanner.settings, autoplay: checked },
                        };
                        setSelectedBanner(updated);
                        setBanners(prev => prev.map(b => b.id === updated.id ? updated : b));
                      }}
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-white text-sm">{isZh ? '显示箭头' : 'Show Arrows'}</Label>
                    <Switch
                      checked={selectedBanner.settings.showArrows}
                      onCheckedChange={(checked) => {
                        const updated = {
                          ...selectedBanner,
                          settings: { ...selectedBanner.settings, showArrows: checked },
                        };
                        setSelectedBanner(updated);
                        setBanners(prev => prev.map(b => b.id === updated.id ? updated : b));
                      }}
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-white text-sm">{isZh ? '显示圆点' : 'Show Dots'}</Label>
                    <Switch
                      checked={selectedBanner.settings.showDots}
                      onCheckedChange={(checked) => {
                        const updated = {
                          ...selectedBanner,
                          settings: { ...selectedBanner.settings, showDots: checked },
                        };
                        setSelectedBanner(updated);
                        setBanners(prev => prev.map(b => b.id === updated.id ? updated : b));
                      }}
                    />
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div className="space-y-2">
                    <Label className="text-white text-sm">{isZh ? '切换速度(ms)' : 'Transition Speed(ms)'}</Label>
                    <Input
                      type="number"
                      value={selectedBanner.settings.autoplaySpeed}
                      onChange={(e) => {
                        const updated = {
                          ...selectedBanner,
                          settings: { ...selectedBanner.settings, autoplaySpeed: parseInt(e.target.value) },
                        };
                        setSelectedBanner(updated);
                        setBanners(prev => prev.map(b => b.id === updated.id ? updated : b));
                      }}
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label className="text-white text-sm">{isZh ? '高度' : 'Height'}</Label>
                    <Select
                      value={selectedBanner.settings.height}
                      onValueChange={(value: any) => {
                        const updated = {
                          ...selectedBanner,
                          settings: { ...selectedBanner.settings, height: value },
                        };
                        setSelectedBanner(updated);
                        setBanners(prev => prev.map(b => b.id === updated.id ? updated : b));
                      }}
                    >
                      <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="small">{isZh ? '小' : 'Small'}</SelectItem>
                        <SelectItem value="medium">{isZh ? '中' : 'Medium'}</SelectItem>
                        <SelectItem value="large">{isZh ? '大' : 'Large'}</SelectItem>
                        <SelectItem value="fullscreen">{isZh ? '全屏' : 'Fullscreen'}</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
              </CardContent>
            </Card>

            {/* Slides List */}
            <Card className="bg-slate-800/50 border-white/10">
              <CardHeader className="pb-3">
                <div className="flex items-center justify-between">
                  <CardTitle className="text-white text-sm">
                    {isZh ? '幻灯片' : 'Slides'}
                  </CardTitle>
                  <Button size="sm" className="bg-orange-500 hover:bg-orange-600" onClick={handleAddSlide}>
                    <Plus className="w-4 h-4 mr-1" />
                    {isZh ? '添加幻灯片' : 'Add Slide'}
                  </Button>
                </div>
              </CardHeader>
              <CardContent>
                <ScrollArea className="h-[calc(100vh-500px)]">
                  <div className="space-y-2">
                    {selectedBanner.slides.map((slide, index) => (
                      <div
                        key={slide.id}
                        className="flex items-center gap-3 p-3 bg-slate-700/30 rounded-lg"
                      >
                        <GripVertical className="w-4 h-4 text-gray-500" />
                        <div className="w-20 h-12 rounded bg-slate-600 overflow-hidden flex-shrink-0">
                          {slide.mediaUrl ? (
                            <img src={slide.mediaUrl} alt="" className="w-full h-full object-cover" />
                          ) : (
                            <div className="w-full h-full flex items-center justify-center">
                              <Image className="w-6 h-6 text-gray-500" />
                            </div>
                          )}
                        </div>
                        <div className="flex-1 min-w-0">
                          <p className="text-sm text-white font-medium truncate">
                            {slide.title || (isZh ? '未命名幻灯片' : 'Untitled Slide')}
                          </p>
                          <p className="text-xs text-gray-400 truncate">
                            {slide.subtitle || (isZh ? '无副标题' : 'No subtitle')}
                          </p>
                        </div>
                        <div className="flex items-center gap-1">
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-8 w-8 text-gray-400 hover:text-white"
                            onClick={() => handleMoveSlide(index, 'up')}
                            disabled={index === 0}
                          >
                            <ChevronUp className="w-4 h-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-8 w-8 text-gray-400 hover:text-white"
                            onClick={() => handleMoveSlide(index, 'down')}
                            disabled={index === selectedBanner.slides.length - 1}
                          >
                            <ChevronDown className="w-4 h-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-8 w-8 text-gray-400 hover:text-white"
                            onClick={() => {
                              setEditingSlide(slide);
                              setIsSlideDialogOpen(true);
                            }}
                          >
                            <Edit className="w-4 h-4" />
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon"
                            className="h-8 w-8 text-gray-400 hover:text-red-400"
                            onClick={() => handleDeleteSlide(slide.id)}
                          >
                            <Trash2 className="w-4 h-4" />
                          </Button>
                        </div>
                      </div>
                    ))}

                    {selectedBanner.slides.length === 0 && (
                      <div className="text-center py-8 border border-dashed border-white/20 rounded-lg">
                        <Image className="w-12 h-12 text-gray-500 mx-auto mb-2" />
                        <p className="text-gray-400">
                          {isZh ? '点击"添加幻灯片"创建您的第一张幻灯片' : 'Click "Add Slide" to create your first slide'}
                        </p>
                      </div>
                    )}
                  </div>
                </ScrollArea>
              </CardContent>
            </Card>
          </>
        ) : (
          <div className="flex flex-col items-center justify-center h-96 text-center">
            <Image className="w-16 h-16 text-gray-500 mb-4" />
            <p className="text-gray-400">
              {isZh ? '选择一个轮播图或创建新的轮播图' : 'Select a banner or create a new one'}
            </p>
          </div>
        )}
      </div>

      {/* Slide Edit Dialog */}
      <Dialog open={isSlideDialogOpen} onOpenChange={setIsSlideDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10 max-w-2xl">
          <DialogHeader>
            <DialogTitle className="text-white">
              {isZh ? '编辑幻灯片' : 'Edit Slide'}
            </DialogTitle>
          </DialogHeader>
          {editingSlide && (
            <div className="space-y-4 py-4">
              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '图片' : 'Image'}</Label>
                  <div
                    className="h-32 bg-slate-800 border-2 border-dashed border-white/20 rounded-lg flex flex-col items-center justify-center cursor-pointer hover:border-white/40"
                    onClick={handleFileUpload}
                  >
                    {editingSlide.mediaUrl ? (
                      <img src={editingSlide.mediaUrl} alt="" className="h-full w-full object-cover rounded-lg" />
                    ) : (
                      <>
                        <Upload className="w-8 h-8 text-gray-500 mb-2" />
                        <span className="text-sm text-gray-400">{isZh ? '点击上传' : 'Click to upload'}</span>
                      </>
                    )}
                  </div>
                  <input
                    type="file"
                    ref={fileInputRef}
                    onChange={handleFileSelect}
                    accept="image/*"
                    className="hidden"
                  />
                </div>
                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '移动端图片' : 'Mobile Image'}</Label>
                  <div className="h-32 bg-slate-800 border-2 border-dashed border-white/20 rounded-lg flex flex-col items-center justify-center">
                    {editingSlide.mobileMediaUrl ? (
                      <img src={editingSlide.mobileMediaUrl} alt="" className="h-full w-full object-cover rounded-lg" />
                    ) : (
                      <>
                        <Smartphone className="w-8 h-8 text-gray-500 mb-2" />
                        <span className="text-sm text-gray-400">{isZh ? '可选' : 'Optional'}</span>
                      </>
                    )}
                  </div>
                </div>
              </div>

              <div className="space-y-2">
                <Label className="text-white">{isZh ? '标题' : 'Title'}</Label>
                <Input
                  value={editingSlide.title || ''}
                  onChange={(e) => setEditingSlide(prev => prev ? { ...prev, title: e.target.value } : null)}
                  className="bg-slate-800/50 border-white/10 text-white"
                  placeholder={isZh ? '输入标题' : 'Enter title'}
                />
              </div>

              <div className="space-y-2">
                <Label className="text-white">{isZh ? '副标题' : 'Subtitle'}</Label>
                <Input
                  value={editingSlide.subtitle || ''}
                  onChange={(e) => setEditingSlide(prev => prev ? { ...prev, subtitle: e.target.value } : null)}
                  className="bg-slate-800/50 border-white/10 text-white"
                  placeholder={isZh ? '输入副标题' : 'Enter subtitle'}
                />
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '按钮文字' : 'Button Text'}</Label>
                  <Input
                    value={editingSlide.buttonText || ''}
                    onChange={(e) => setEditingSlide(prev => prev ? { ...prev, buttonText: e.target.value } : null)}
                    className="bg-slate-800/50 border-white/10 text-white"
                    placeholder={isZh ? '例如：了解更多' : 'e.g., Learn More'}
                  />
                </div>
                <div className="space-y-2">
                  <Label className="text-white">{isZh ? '按钮链接' : 'Button Link'}</Label>
                  <Input
                    value={editingSlide.buttonLink || ''}
                    onChange={(e) => setEditingSlide(prev => prev ? { ...prev, buttonLink: e.target.value } : null)}
                    className="bg-slate-800/50 border-white/10 text-white"
                    placeholder="/products"
                  />
                </div>
              </div>

              <div className="space-y-2">
                <Label className="text-white">{isZh ? '文字对齐' : 'Text Alignment'}</Label>
                <Select
                  value={editingSlide.textAlignment}
                  onValueChange={(value: any) => setEditingSlide(prev => prev ? { ...prev, textAlignment: value } : null)}
                >
                  <SelectTrigger className="bg-slate-800/50 border-white/10 text-white">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="left">{isZh ? '左对齐' : 'Left'}</SelectItem>
                    <SelectItem value="center">{isZh ? '居中' : 'Center'}</SelectItem>
                    <SelectItem value="right">{isZh ? '右对齐' : 'Right'}</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="flex justify-end gap-2">
                <Button
                  variant="outline"
                  onClick={() => setIsSlideDialogOpen(false)}
                  className="border-white/10 text-gray-300 hover:text-white hover:bg-white/5"
                >
                  {isZh ? '取消' : 'Cancel'}
                </Button>
                <Button
                  onClick={() => {
                    if (editingSlide) {
                      handleUpdateSlide(editingSlide.id, editingSlide);
                    }
                    setIsSlideDialogOpen(false);
                    toast({
                      title: isZh ? '幻灯片已保存' : 'Slide Saved',
                    });
                  }}
                  className="bg-orange-500 hover:bg-orange-600"
                >
                  {isZh ? '保存' : 'Save'}
                </Button>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
}

/**
 * 导航编辑器组件
 * Navigation Editor Component
 */

import { useState } from 'react';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Badge } from '@/components/ui/badge';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Plus,
  Trash2,
  GripVertical,
  ChevronDown,
  ChevronUp,
  Menu,
  Home,
  Settings,
  Link,
  ExternalLink,
  Eye,
  EyeOff,
} from 'lucide-react';
import type { NavItem, HeaderNavigation, FooterNavigation, BreadcrumbConfig } from '../../types/store';

export function NavigationEditor() {
  const { isZh } = useLanguage();
  const [headerNav, setHeaderNav] = useState<HeaderNavigation>({
    id: 'header',
    items: [
      { id: '1', label: isZh ? '首页' : 'Home', type: 'link', url: '/', isVisible: true, sortOrder: 0 },
      { id: '2', label: isZh ? '商品' : 'Products', type: 'link', url: '/products', isVisible: true, sortOrder: 1 },
      { id: '3', label: isZh ? '分类' : 'Categories', type: 'dropdown', isVisible: true, sortOrder: 2, children: [] },
      { id: '4', label: isZh ? '关于我们' : 'About', type: 'link', url: '/about', isVisible: true, sortOrder: 3 },
    ],
    layout: 'horizontal',
    sticky: true,
    transparent: false,
    showSearch: true,
    showCart: true,
    showUser: true,
    logoPosition: 'left',
  });

  const [footerNav, setFooterNav] = useState<FooterNavigation>({
    id: 'footer',
    columns: [
      {
        id: 'col1',
        title: isZh ? '关于我们' : 'About Us',
        links: [
          { id: 'f1', label: isZh ? '公司简介' : 'Company', type: 'link', url: '/about', isVisible: true, sortOrder: 0 },
          { id: 'f2', label: isZh ? '联系我们' : 'Contact', type: 'link', url: '/contact', isVisible: true, sortOrder: 1 },
        ],
      },
      {
        id: 'col2',
        title: isZh ? '客户服务' : 'Customer Service',
        links: [
          { id: 'f3', label: isZh ? '帮助中心' : 'Help Center', type: 'link', url: '/help', isVisible: true, sortOrder: 0 },
          { id: 'f4', label: isZh ? '退换货政策' : 'Returns', type: 'link', url: '/returns', isVisible: true, sortOrder: 1 },
        ],
      },
    ],
    bottomLinks: [
      { id: 'b1', label: isZh ? '隐私政策' : 'Privacy Policy', type: 'link', url: '/privacy', isVisible: true, sortOrder: 0 },
      { id: 'b2', label: isZh ? '服务条款' : 'Terms of Service', type: 'link', url: '/terms', isVisible: true, sortOrder: 1 },
    ],
    showNewsletter: true,
    showSocial: true,
    copyright: `© 2026 ${isZh ? '我的店铺' : 'My Store'}. All rights reserved.`,
  });

  const [breadcrumb, setBreadcrumb] = useState<BreadcrumbConfig>({
    enabled: true,
    showHome: true,
    separator: 'chevron',
    homeText: isZh ? '首页' : 'Home',
  });

  const [editingItem, setEditingItem] = useState<NavItem | null>(null);

  const addHeaderItem = () => {
    const newItem: NavItem = {
      id: `nav-${Date.now()}`,
      label: isZh ? '新菜单' : 'New Menu',
      type: 'link',
      url: '/',
      isVisible: true,
      sortOrder: headerNav.items.length,
    };
    setHeaderNav(prev => ({ ...prev, items: [...prev.items, newItem] }));
  };

  const updateHeaderItem = (id: string, updates: Partial<NavItem>) => {
    setHeaderNav(prev => ({
      ...prev,
      items: prev.items.map(item => item.id === id ? { ...item, ...updates } : item),
    }));
  };

  const removeHeaderItem = (id: string) => {
    setHeaderNav(prev => ({ ...prev, items: prev.items.filter(item => item.id !== id) }));
  };

  const moveHeaderItem = (index: number, direction: 'up' | 'down') => {
    const newIndex = direction === 'up' ? index - 1 : index + 1;
    if (newIndex < 0 || newIndex >= headerNav.items.length) return;

    const items = [...headerNav.items];
    [items[index], items[newIndex]] = [items[newIndex], items[index]];
    setHeaderNav(prev => ({ ...prev, items }));
  };

  return (
    <div className="space-y-6">
      <Tabs defaultValue="header" className="w-full">
        <TabsList className="bg-slate-800/50 border-white/10">
          <TabsTrigger value="header" className="data-[state=active]:bg-orange-500">
            <Menu className="w-4 h-4 mr-2" />
            {isZh ? '顶部导航' : 'Header'}
          </TabsTrigger>
          <TabsTrigger value="footer" className="data-[state=active]:bg-orange-500">
            <Settings className="w-4 h-4 mr-2" />
            {isZh ? '底部导航' : 'Footer'}
          </TabsTrigger>
          <TabsTrigger value="breadcrumb" className="data-[state=active]:bg-orange-500">
            <Home className="w-4 h-4 mr-2" />
            {isZh ? '面包屑' : 'Breadcrumb'}
          </TabsTrigger>
        </TabsList>

        {/* Header Navigation */}
        <TabsContent value="header" className="mt-6 space-y-4">
          <Card className="bg-slate-800/50 border-white/10">
            <CardHeader>
              <div className="flex items-center justify-between">
                <CardTitle className="text-white text-base">
                  {isZh ? '顶部导航设置' : 'Header Navigation Settings'}
                </CardTitle>
                <Button onClick={addHeaderItem} size="sm" className="bg-orange-500 hover:bg-orange-600">
                  <Plus className="w-4 h-4 mr-1" />
                  {isZh ? '添加菜单' : 'Add Menu'}
                </Button>
              </div>
            </CardHeader>
            <CardContent className="space-y-4">
              {/* Settings */}
              <div className="grid grid-cols-2 gap-4">
                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <Label className="text-white text-sm">{isZh ? '固定导航' : 'Sticky Header'}</Label>
                  <Switch
                    checked={headerNav.sticky}
                    onCheckedChange={(checked) => setHeaderNav(prev => ({ ...prev, sticky: checked }))}
                  />
                </div>
                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <Label className="text-white text-sm">{isZh ? '透明导航' : 'Transparent'}</Label>
                  <Switch
                    checked={headerNav.transparent}
                    onCheckedChange={(checked) => setHeaderNav(prev => ({ ...prev, transparent: checked }))}
                  />
                </div>
                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <Label className="text-white text-sm">{isZh ? '显示搜索' : 'Show Search'}</Label>
                  <Switch
                    checked={headerNav.showSearch}
                    onCheckedChange={(checked) => setHeaderNav(prev => ({ ...prev, showSearch: checked }))}
                  />
                </div>
                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <Label className="text-white text-sm">{isZh ? '显示购物车' : 'Show Cart'}</Label>
                  <Switch
                    checked={headerNav.showCart}
                    onCheckedChange={(checked) => setHeaderNav(prev => ({ ...prev, showCart: checked }))}
                  />
                </div>
              </div>

              {/* Menu Items */}
              <div className="space-y-2">
                <Label className="text-white text-sm">{isZh ? '菜单项' : 'Menu Items'}</Label>
                {headerNav.items.map((item, index) => (
                  <div
                    key={item.id}
                    className="flex items-center gap-2 p-3 bg-slate-700/30 rounded-lg"
                  >
                    <GripVertical className="w-4 h-4 text-gray-500" />
                    <div className="flex-1 grid grid-cols-3 gap-2">
                      <Input
                        value={item.label}
                        onChange={(e) => updateHeaderItem(item.id, { label: e.target.value })}
                        className="bg-slate-700/50 border-white/10 text-white text-sm"
                        placeholder={isZh ? '菜单名称' : 'Menu Name'}
                      />
                      <Input
                        value={item.url || ''}
                        onChange={(e) => updateHeaderItem(item.id, { url: e.target.value })}
                        className="bg-slate-700/50 border-white/10 text-white text-sm"
                        placeholder={isZh ? '链接地址' : 'URL'}
                      />
                      <Select
                        value={item.type}
                        onValueChange={(value: any) => updateHeaderItem(item.id, { type: value })}
                      >
                        <SelectTrigger className="bg-slate-700/50 border-white/10 text-white text-sm">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="link">{isZh ? '链接' : 'Link'}</SelectItem>
                          <SelectItem value="dropdown">{isZh ? '下拉菜单' : 'Dropdown'}</SelectItem>
                          <SelectItem value="mega">{isZh ? '超级菜单' : 'Mega Menu'}</SelectItem>
                        </SelectContent>
                      </Select>
                    </div>
                    <div className="flex items-center gap-1">
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-8 w-8 text-gray-400 hover:text-white"
                        onClick={() => moveHeaderItem(index, 'up')}
                        disabled={index === 0}
                      >
                        <ChevronUp className="w-4 h-4" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-8 w-8 text-gray-400 hover:text-white"
                        onClick={() => moveHeaderItem(index, 'down')}
                        disabled={index === headerNav.items.length - 1}
                      >
                        <ChevronDown className="w-4 h-4" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-8 w-8 text-gray-400 hover:text-white"
                        onClick={() => updateHeaderItem(item.id, { isVisible: !item.isVisible })}
                      >
                        {item.isVisible ? <Eye className="w-4 h-4" /> : <EyeOff className="w-4 h-4" />}
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-8 w-8 text-gray-400 hover:text-red-400"
                        onClick={() => removeHeaderItem(item.id)}
                      >
                        <Trash2 className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* Footer Navigation */}
        <TabsContent value="footer" className="mt-6 space-y-4">
          <Card className="bg-slate-800/50 border-white/10">
            <CardHeader>
              <CardTitle className="text-white text-base">
                {isZh ? '底部导航设置' : 'Footer Navigation Settings'}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <Label className="text-white text-sm">{isZh ? '显示订阅' : 'Show Newsletter'}</Label>
                  <Switch
                    checked={footerNav.showNewsletter}
                    onCheckedChange={(checked) => setFooterNav(prev => ({ ...prev, showNewsletter: checked }))}
                  />
                </div>
                <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                  <Label className="text-white text-sm">{isZh ? '显示社交链接' : 'Show Social'}</Label>
                  <Switch
                    checked={footerNav.showSocial}
                    onCheckedChange={(checked) => setFooterNav(prev => ({ ...prev, showSocial: checked }))}
                  />
                </div>
              </div>

              <div className="space-y-2">
                <Label className="text-white text-sm">{isZh ? '版权信息' : 'Copyright'}</Label>
                <Input
                  value={footerNav.copyright}
                  onChange={(e) => setFooterNav(prev => ({ ...prev, copyright: e.target.value }))}
                  className="bg-slate-700/50 border-white/10 text-white"
                />
              </div>

              {footerNav.columns.map((column, colIndex) => (
                <Card key={column.id} className="bg-slate-700/30 border-white/10">
                  <CardHeader className="py-3">
                    <div className="flex items-center justify-between">
                      <Input
                        value={column.title}
                        onChange={(e) => {
                          const newColumns = [...footerNav.columns];
                          newColumns[colIndex].title = e.target.value;
                          setFooterNav(prev => ({ ...prev, columns: newColumns }));
                        }}
                        className="bg-slate-700/50 border-white/10 text-white w-48"
                      />
                      <Button
                        variant="ghost"
                        size="sm"
                        className="text-gray-400 hover:text-red-400"
                        onClick={() => {
                          const newColumns = footerNav.columns.filter((_, i) => i !== colIndex);
                          setFooterNav(prev => ({ ...prev, columns: newColumns }));
                        }}
                      >
                        <Trash2 className="w-4 h-4" />
                      </Button>
                    </div>
                  </CardHeader>
                  <CardContent className="space-y-2">
                    {column.links.map((link, linkIndex) => (
                      <div key={link.id} className="flex items-center gap-2">
                        <Input
                          value={link.label}
                          onChange={(e) => {
                            const newColumns = [...footerNav.columns];
                            newColumns[colIndex].links[linkIndex].label = e.target.value;
                            setFooterNav(prev => ({ ...prev, columns: newColumns }));
                          }}
                          className="bg-slate-700/50 border-white/10 text-white text-sm flex-1"
                          placeholder={isZh ? '链接名称' : 'Link Name'}
                        />
                        <Input
                          value={link.url || ''}
                          onChange={(e) => {
                            const newColumns = [...footerNav.columns];
                            newColumns[colIndex].links[linkIndex].url = e.target.value;
                            setFooterNav(prev => ({ ...prev, columns: newColumns }));
                          }}
                          className="bg-slate-700/50 border-white/10 text-white text-sm flex-1"
                          placeholder={isZh ? '链接地址' : 'URL'}
                        />
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8 text-gray-400 hover:text-red-400"
                          onClick={() => {
                            const newColumns = [...footerNav.columns];
                            newColumns[colIndex].links = newColumns[colIndex].links.filter((_, i) => i !== linkIndex);
                            setFooterNav(prev => ({ ...prev, columns: newColumns }));
                          }}
                        >
                          <Trash2 className="w-4 h-4" />
                        </Button>
                      </div>
                    ))}
                    <Button
                      variant="outline"
                      size="sm"
                      className="w-full border-white/10 text-gray-300 hover:text-white hover:bg-white/5"
                      onClick={() => {
                        const newColumns = [...footerNav.columns];
                        newColumns[colIndex].links.push({
                          id: `link-${Date.now()}`,
                          label: isZh ? '新链接' : 'New Link',
                          type: 'link',
                          url: '/',
                          isVisible: true,
                          sortOrder: newColumns[colIndex].links.length,
                        });
                        setFooterNav(prev => ({ ...prev, columns: newColumns }));
                      }}
                    >
                      <Plus className="w-4 h-4 mr-1" />
                      {isZh ? '添加链接' : 'Add Link'}
                    </Button>
                  </CardContent>
                </Card>
              ))}

              <Button
                variant="outline"
                className="w-full border-white/10 text-gray-300 hover:text-white hover:bg-white/5"
                onClick={() => {
                  setFooterNav(prev => ({
                    ...prev,
                    columns: [...prev.columns, {
                      id: `col-${Date.now()}`,
                      title: isZh ? '新栏目' : 'New Column',
                      links: [],
                    }],
                  }));
                }}
              >
                <Plus className="w-4 h-4 mr-1" />
                {isZh ? '添加栏目' : 'Add Column'}
              </Button>
            </CardContent>
          </Card>
        </TabsContent>

        {/* Breadcrumb */}
        <TabsContent value="breadcrumb" className="mt-6 space-y-4">
          <Card className="bg-slate-800/50 border-white/10">
            <CardHeader>
              <CardTitle className="text-white text-base">
                {isZh ? '面包屑导航设置' : 'Breadcrumb Settings'}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                <Label className="text-white text-sm">{isZh ? '启用面包屑' : 'Enable Breadcrumb'}</Label>
                <Switch
                  checked={breadcrumb.enabled}
                  onCheckedChange={(checked) => setBreadcrumb(prev => ({ ...prev, enabled: checked }))}
                />
              </div>

              {breadcrumb.enabled && (
                <>
                  <div className="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg">
                    <Label className="text-white text-sm">{isZh ? '显示首页' : 'Show Home'}</Label>
                    <Switch
                      checked={breadcrumb.showHome}
                      onCheckedChange={(checked) => setBreadcrumb(prev => ({ ...prev, showHome: checked }))}
                    />
                  </div>

                  <div className="space-y-2">
                    <Label className="text-white text-sm">{isZh ? '分隔符' : 'Separator'}</Label>
                    <Select
                      value={breadcrumb.separator}
                      onValueChange={(value: any) => setBreadcrumb(prev => ({ ...prev, separator: value }))}
                    >
                      <SelectTrigger className="bg-slate-700/50 border-white/10 text-white">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="slash">/</SelectItem>
                        <SelectItem value="arrow">{'>'}</SelectItem>
                        <SelectItem value="chevron">{'>>'}</SelectItem>
                        <SelectItem value="dot">•</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>

                  <div className="space-y-2">
                    <Label className="text-white text-sm">{isZh ? '首页文字' : 'Home Text'}</Label>
                    <Input
                      value={breadcrumb.homeText}
                      onChange={(e) => setBreadcrumb(prev => ({ ...prev, homeText: e.target.value }))}
                      className="bg-slate-700/50 border-white/10 text-white"
                    />
                  </div>
                </>
              )}
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}

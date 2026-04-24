import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useToast } from '@/hooks/use-toast';
import { useState, useCallback } from 'react';
import type { Store, StoreTheme, StorePage, PageSection, SectionType } from '../types';

// 模拟店铺数据
const mockStore: Store = {
  id: '1',
  name: 'AI科技旗舰店',
  logo: 'https://picsum.photos/200/200?random=10',
  banner: 'https://picsum.photos/1200/400?random=11',
  description: '专注于AI工具和数字服务的领先电商平台',
  theme: {
    id: 'default',
    name: '默认主题',
    primaryColor: '#f97316',
    secondaryColor: '#fbbf24',
    backgroundColor: '#ffffff',
    textColor: '#1f2937',
    fontFamily: 'Inter',
    isDark: false,
  },
  settings: {
    currency: 'CNY',
    language: 'zh-CN',
    timezone: 'Asia/Shanghai',
    contactEmail: 'support@aistore.com',
    contactPhone: '400-123-4567',
    socialLinks: {
      facebook: 'https://facebook.com/aistore',
      twitter: 'https://twitter.com/aistore',
      telegram: 'https://t.me/aistore',
    },
    seo: {
      title: 'AI科技旗舰店 - 领先的AI工具平台',
      description: '提供高质量的AI工具、数据服务和教育课程',
      keywords: ['AI', '人工智能', '数据服务', '在线教育'],
    },
  },
  pages: [
    {
      id: '1',
      name: '首页',
      slug: 'home',
      type: 'home',
      sections: [
        {
          id: 's1',
          type: 'hero',
          config: {
            title: '欢迎来到AI科技旗舰店',
            subtitle: '发现最前沿的AI工具和服务',
            backgroundColor: '#f97316',
          },
          sortOrder: 1,
        },
        {
          id: 's2',
          type: 'product_grid',
          config: {
            title: '热门商品',
            layout: 'grid',
            columns: 4,
          },
          sortOrder: 2,
        },
      ],
      isDefault: true,
      isVisible: true,
      sortOrder: 1,
    },
    {
      id: '2',
      name: '关于我们',
      slug: 'about',
      type: 'about',
      sections: [
        {
          id: 's3',
          type: 'text',
          config: {
            title: '关于AI科技',
            content: '我们致力于提供最先进的AI解决方案...',
          },
          sortOrder: 1,
        },
      ],
      isDefault: false,
      isVisible: true,
      sortOrder: 2,
    },
  ],
  status: 'active',
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-03-28T10:00:00Z',
};

const availableThemes: StoreTheme[] = [
  {
    id: 'default',
    name: '默认主题',
    primaryColor: '#f97316',
    secondaryColor: '#fbbf24',
    backgroundColor: '#ffffff',
    textColor: '#1f2937',
    fontFamily: 'Inter',
    isDark: false,
  },
  {
    id: 'dark',
    name: '深色主题',
    primaryColor: '#3b82f6',
    secondaryColor: '#60a5fa',
    backgroundColor: '#0f172a',
    textColor: '#f8fafc',
    fontFamily: 'Inter',
    isDark: true,
  },
  {
    id: 'elegant',
    name: '优雅主题',
    primaryColor: '#8b5cf6',
    secondaryColor: '#a78bfa',
    backgroundColor: '#fafaf9',
    textColor: '#292524',
    fontFamily: 'Georgia',
    isDark: false,
  },
];

// 模拟API函数
const fetchStore = async (id: string): Promise<Store | null> => {
  await new Promise((resolve) => setTimeout(resolve, 300));
  return mockStore;
};

const updateStore = async (id: string, data: Partial<Store>): Promise<Store> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  return { ...mockStore, ...data, updatedAt: new Date().toISOString() };
};

const updateStoreTheme = async (storeId: string, theme: StoreTheme): Promise<Store> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  return { ...mockStore, theme, updatedAt: new Date().toISOString() };
};

const updateStorePages = async (storeId: string, pages: StorePage[]): Promise<Store> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  return { ...mockStore, pages, updatedAt: new Date().toISOString() };
};

const updatePageSections = async (
  storeId: string,
  pageId: string,
  sections: PageSection[]
): Promise<Store> => {
  await new Promise((resolve) => setTimeout(resolve, 500));
  const updatedPages = mockStore.pages.map((p) =>
    p.id === pageId ? { ...p, sections } : p
  );
  return { ...mockStore, pages: updatedPages, updatedAt: new Date().toISOString() };
};

// React Query Hooks
export const useStore = (id: string | null) => {
  return useQuery({
    queryKey: ['store', id],
    queryFn: () => fetchStore(id!),
    enabled: !!id,
    staleTime: 10 * 60 * 1000,
  });
};

export const useAvailableThemes = () => {
  return useQuery({
    queryKey: ['store-themes'],
    queryFn: async () => availableThemes,
    staleTime: Infinity,
  });
};

export const useUpdateStore = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<Store> }) =>
      updateStore(id, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['store', variables.id] });
      toast({
        title: '店铺信息更新成功',
        description: '店铺设置已保存',
      });
    },
    onError: (error) => {
      toast({
        title: '更新失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useUpdateStoreTheme = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ storeId, theme }: { storeId: string; theme: StoreTheme }) =>
      updateStoreTheme(storeId, theme),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['store', variables.storeId] });
      toast({
        title: '主题切换成功',
        description: `已切换到: ${variables.theme.name}`,
      });
    },
    onError: (error) => {
      toast({
        title: '主题切换失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useUpdateStorePages = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ storeId, pages }: { storeId: string; pages: StorePage[] }) =>
      updateStorePages(storeId, pages),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['store', variables.storeId] });
      toast({
        title: '页面配置更新成功',
        description: '页面设置已保存',
      });
    },
    onError: (error) => {
      toast({
        title: '更新失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

export const useUpdatePageSections = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({
      storeId,
      pageId,
      sections,
    }: {
      storeId: string;
      pageId: string;
      sections: PageSection[];
    }) => updatePageSections(storeId, pageId, sections),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['store', variables.storeId] });
      toast({
        title: '页面区块更新成功',
        description: '页面布局已保存',
      });
    },
    onError: (error) => {
      toast({
        title: '更新失败',
        description: error instanceof Error ? error.message : '请稍后重试',
        variant: 'destructive',
      });
    },
  });
};

// 店铺主题 hook
export const useStoreThemes = () => {
  const [currentThemeId, setCurrentThemeId] = useState('default');
  const [customThemes, setCustomThemes] = useState<StoreTheme[]>([]);

  const { data: themes, isLoading } = useQuery<StoreTheme[]>({
    queryKey: ['storeThemes'],
    queryFn: async () => {
      return [
        {
          id: 'default',
          name: '默认主题',
          description: '',
          primaryColor: '#f97316',
          secondaryColor: '#fbbf24',
          backgroundColor: '#ffffff',
          textColor: '#1f2937',
          fontFamily: 'Inter',
          isDark: false,
        },
        {
          id: 'dark',
          name: '深色主题',
          description: '',
          primaryColor: '#3b82f6',
          secondaryColor: '#60a5fa',
          backgroundColor: '#1f2937',
          textColor: '#f9fafb',
          fontFamily: 'Inter',
          isDark: true,
        },
      ];
    },
  });

  const allThemes = [...(themes || []), ...customThemes];
  const currentTheme = allThemes.find((t) => t.id === currentThemeId) || allThemes[0] || (themes && themes[0]);

  const applyTheme = (theme: StoreTheme) => {
    setCurrentThemeId(theme.id);
  };

  const createCustomTheme = (input: { name: string; primaryColor: string; isDark: boolean }) => {
    const newTheme: StoreTheme = {
      id: `custom-${Date.now()}`,
      name: input.name,
      primaryColor: input.primaryColor,
      secondaryColor: '#a78bfa',
      backgroundColor: input.isDark ? '#0f172a' : '#ffffff',
      textColor: input.isDark ? '#f9fafb' : '#1f2937',
      fontFamily: 'Inter',
      isDark: input.isDark,
    };
    setCustomThemes((prev) => [...prev, newTheme]);
    setCurrentThemeId(newTheme.id);
  };

  return {
    data: allThemes.map((t) => ({ ...t, description: t.description || '', isCustom: customThemes.some((ct) => ct.id === t.id) })),
    currentTheme: currentTheme ? { ...currentTheme, description: currentTheme.description || '', isCustom: customThemes.some((ct) => ct.id === currentTheme.id) } : undefined,
    isLoading,
    applyTheme,
    createCustomTheme,
  };
};

// 拖拽编辑器 hook
export const useDragEditor = () => {
  const [sections, setSections] = useState<PageSection[]>([]);
  const [history, setHistory] = useState<PageSection[][]>([[]]);
  const [historyIndex, setHistoryIndex] = useState(0);
  const [editorState, setEditorState] = useState({ selectedSectionId: null as string | null, isPreview: false });

  const dragItems: Array<{ id: string; type: SectionType; name: string; icon: string }> = [
    { id: 'hero', type: 'hero', name: 'Hero 区块', icon: 'Image' },
    { id: 'text', type: 'text', name: '文本区块', icon: 'Type' },
    { id: 'product_grid', type: 'product_grid', name: '特性列表', icon: 'List' },
    { id: 'product_carousel', type: 'product_carousel', name: '产品展示', icon: 'Package' },
    { id: 'testimonials', type: 'testimonials', name: '客户评价', icon: 'Quote' },
    { id: 'banner', type: 'banner', name: '行动召唤', icon: 'MousePointer' },
    { id: 'category_grid', type: 'category_grid', name: '常见问题', icon: 'HelpCircle' },
    { id: 'newsletter', type: 'newsletter', name: '联系表单', icon: 'Mail' },
    { id: 'image', type: 'image', name: '社交媒体', icon: 'Share2' },
    { id: 'custom', type: 'custom', name: '自定义HTML', icon: 'Code' },
  ];

  const addSection = useCallback((type: SectionType) => {
    const newSection: PageSection = {
      id: Math.random().toString(36).substr(2, 9),
      type,
      config: {},
      sortOrder: sections.length + 1,
      isVisible: true,
    };
    setSections((prev) => {
      const newSections = [...prev, newSection];
      setHistory((h) => [...h.slice(0, historyIndex + 1), newSections]);
      setHistoryIndex((i) => i + 1);
      return newSections;
    });
  }, [historyIndex]);

  const removeSection = useCallback((id: string) => {
    setSections((prev) => {
      const newSections = prev.filter((s) => s.id !== id);
      setHistory((h) => [...h.slice(0, historyIndex + 1), newSections]);
      setHistoryIndex((i) => i + 1);
      return newSections;
    });
  }, [historyIndex]);

  const updateSection = useCallback((id: string, updates: Partial<PageSection>) => {
    setSections((prev) => {
      const newSections = prev.map((s) => (s.id === id ? { ...s, ...updates } : s));
      setHistory((h) => [...h.slice(0, historyIndex + 1), newSections]);
      setHistoryIndex((i) => i + 1);
      return newSections;
    });
  }, [historyIndex]);

  const toggleSectionVisibility = useCallback((id: string) => {
    setSections((prev) => {
      const newSections = prev.map((s) =>
        s.id === id ? { ...s, isVisible: !s.isVisible } : s
      );
      setHistory((h) => [...h.slice(0, historyIndex + 1), newSections]);
      setHistoryIndex((i) => i + 1);
      return newSections;
    });
  }, [historyIndex]);

  const moveSection = useCallback((fromIndex: number, toIndex: number) => {
    setSections((prev) => {
      const newSections = [...prev];
      const [moved] = newSections.splice(fromIndex, 1);
      newSections.splice(toIndex, 0, moved);
      setHistory((h) => [...h.slice(0, historyIndex + 1), newSections]);
      setHistoryIndex((i) => i + 1);
      return newSections;
    });
  }, [historyIndex]);

  const undo = useCallback(() => {
    if (historyIndex > 0) {
      const newIndex = historyIndex - 1;
      setHistoryIndex(newIndex);
      setSections(history[newIndex]);
    }
  }, [history, historyIndex]);

  const redo = useCallback(() => {
    if (historyIndex < history.length - 1) {
      const newIndex = historyIndex + 1;
      setHistoryIndex(newIndex);
      setSections(history[newIndex]);
    }
  }, [history, historyIndex]);

  return {
    sections,
    dragItems,
    editorState,
    addSection,
    removeSection,
    updateSection,
    toggleSectionVisibility,
    moveSection,
    undo,
    redo,
    setEditorState,
    canUndo: historyIndex > 0,
    canRedo: historyIndex < history.length - 1,
  };
};

// 店铺页面 hook
export const useStorePages = () => {
  const [pages, setPages] = useState([
    { id: '1', name: '首页', type: 'home' },
    { id: '2', name: '商品页', type: 'product' },
    { id: '3', name: '关于我们', type: 'about' },
    { id: '4', name: '联系我们', type: 'contact' },
  ]);
  const [currentPage, setCurrentPage] = useState(pages[0]);

  const createPage = useCallback((data: { name: string; type: string }) => {
    const newPage = { id: Math.random().toString(36).substr(2, 9), ...data };
    setPages((prev) => [...prev, newPage]);
  }, []);

  const updatePage = useCallback((id: string, updates: Partial<typeof pages[0]>) => {
    setPages((prev) => prev.map((p) => (p.id === id ? { ...p, ...updates } : p)));
  }, []);

  const deletePage = useCallback((id: string) => {
    setPages((prev) => prev.filter((p) => p.id !== id));
  }, []);

  const duplicatePage = useCallback((id: string) => {
    setPages((prev) => {
      const page = prev.find((p) => p.id === id);
      if (!page) return prev;
      return [...prev, { ...page, id: Math.random().toString(36).substr(2, 9), name: `${page.name} Copy` }];
    });
  }, []);

  return {
    pages,
    currentPage,
    setCurrentPage,
    createPage,
    updatePage,
    deletePage,
    duplicatePage,
  };
};

// Banner 管理 hook
export const useBanners = () => {
  const [banners, setBanners] = useState<Array<{
    id: string;
    name: string;
    type: string;
    isActive: boolean;
    slides: Array<{ id: string; title: string; mediaUrl: string }>;
  }>>([]);

  const createBanner = useCallback((data: { name: string; type?: string }) => {
    const newBanner = {
      id: Math.random().toString(36).substr(2, 9),
      name: data.name,
      type: data.type || 'slider',
      isActive: true,
      slides: [],
    };
    setBanners((prev) => [...prev, newBanner]);
  }, []);

  const updateBanner = useCallback((id: string, updates: Partial<typeof banners[0]>) => {
    setBanners((prev) => prev.map((b) => (b.id === id ? { ...b, ...updates } : b)));
  }, []);

  const deleteBanner = useCallback((id: string) => {
    setBanners((prev) => prev.filter((b) => b.id !== id));
  }, []);

  const addSlide = useCallback((bannerId: string, slide: { title: string; mediaUrl?: string }) => {
    setBanners((prev) =>
      prev.map((b) =>
        b.id === bannerId
          ? {
              ...b,
              slides: [...b.slides, { id: Math.random().toString(36).substr(2, 9), ...slide, mediaUrl: slide.mediaUrl || '' }],
            }
          : b
      )
    );
  }, []);

  const updateSlide = useCallback((bannerId: string, slideId: string, updates: Partial<{ title: string }>) => {
    setBanners((prev) =>
      prev.map((b) =>
        b.id === bannerId
          ? { ...b, slides: b.slides.map((s) => (s.id === slideId ? { ...s, ...updates } : s)) }
          : b
      )
    );
  }, []);

  const removeSlide = useCallback((bannerId: string, slideId: string) => {
    setBanners((prev) =>
      prev.map((b) =>
        b.id === bannerId ? { ...b, slides: b.slides.filter((s) => s.id !== slideId) } : b
      )
    );
  }, []);

  return {
    banners,
    createBanner,
    updateBanner,
    deleteBanner,
    addSlide,
    updateSlide,
    removeSlide,
  };
};

// SEO 设置 hook
export const useSEOSettings = () => {
  const [seoSettings, setSEOSettings] = useState({
    global: {
      siteTitle: 'My Store',
      siteDescription: 'Welcome to my store',
    },
    pages: [
      { pageId: '1', title: 'Home', description: 'Home page' },
      { pageId: '2', title: 'About', description: 'About page' },
    ],
    sitemap: {
      changefreq: 'daily',
      priority: 0.5,
    },
  });

  const updateGlobalSEO = useCallback((updates: Partial<typeof seoSettings.global>) => {
    setSEOSettings((prev) => ({ ...prev, global: { ...prev.global, ...updates } }));
  }, []);

  const updatePageSEO = useCallback((pageId: string, updates: Partial<{ title: string; description: string }>) => {
    setSEOSettings((prev) => ({
      ...prev,
      pages: prev.pages.map((p) => (p.pageId === pageId ? { ...p, ...updates } : p)),
    }));
  }, []);

  const updateSitemapConfig = useCallback((updates: Partial<typeof seoSettings.sitemap>) => {
    setSEOSettings((prev) => ({ ...prev, sitemap: { ...prev.sitemap, ...updates } }));
  }, []);

  return {
    seoSettings,
    updateGlobalSEO,
    updatePageSEO,
    updateSitemapConfig,
  };
};

// 店铺设置 hook
export const useStoreSettings = () => {
  const [settings, setSettings] = useState({
    general: {
      storeName: 'My Store',
      storeDescription: '',
    },
    contact: {
      email: 'contact@example.com',
      phone: '',
    },
    payment: {
      currency: 'CNY',
      methods: ['alipay', 'wechat'],
    },
  });

  const updateGeneralSettings = useCallback((updates: Partial<typeof settings.general>) => {
    setSettings((prev) => ({ ...prev, general: { ...prev.general, ...updates } }));
  }, []);

  const updateContactSettings = useCallback((updates: Partial<typeof settings.contact>) => {
    setSettings((prev) => ({ ...prev, contact: { ...prev.contact, ...updates } }));
  }, []);

  const updatePaymentSettings = useCallback((updates: Partial<typeof settings.payment>) => {
    setSettings((prev) => ({ ...prev, payment: { ...prev.payment, ...updates } }));
  }, []);

  const saveSettings = useCallback(async () => {
    // Simulate API call
    return new Promise<void>((resolve) => setTimeout(resolve, 100));
  }, []);

  return {
    settings,
    updateGeneralSettings,
    updateContactSettings,
    updatePaymentSettings,
    saveSettings,
  };
};

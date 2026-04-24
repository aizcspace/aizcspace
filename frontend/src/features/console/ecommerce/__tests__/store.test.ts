/**
 * 店铺管理测试
 * Store Management Tests
 */

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { renderHook, act } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import React from 'react';
import { useStoreThemes, useDragEditor, useStorePages, useBanners, useSEOSettings, useStoreSettings } from '../hooks/useStore';
import type { LayoutSection, SectionType } from '../types/store';

// Mock toast hook
vi.mock('@/hooks/use-toast', () => ({
  useToast: () => ({
    toast: vi.fn(),
  }),
}));

// Mock language context
vi.mock('@/context/LanguageContext', () => ({
  useLanguage: () => ({
    isZh: true,
  }),
}));

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: false,
    },
  },
});

const wrapper = ({ children }: { children: React.ReactNode }) =>
  React.createElement(QueryClientProvider, { client: queryClient }, children);

describe('useStoreThemes', () => {
  it('should initialize with default themes', async () => {
    const { result } = renderHook(() => useStoreThemes(), { wrapper });

    // Wait for the query to resolve
    await new Promise(resolve => setTimeout(resolve, 100));

    expect(result.current.data).toHaveLength(2);
    expect(result.current.isLoading).toBe(false);
  });
});

describe('useDragEditor', () => {
  it('should initialize with empty sections', () => {
    const { result } = renderHook(() => useDragEditor());

    expect(result.current.sections).toHaveLength(0);
    expect(result.current.dragItems).toHaveLength(10);
  });

  it('should add section', () => {
    const { result } = renderHook(() => useDragEditor());

    act(() => {
      result.current.addSection('hero');
    });

    expect(result.current.sections).toHaveLength(1);
    expect(result.current.sections[0].type).toBe('hero');
  });

  it('should remove section', () => {
    const { result } = renderHook(() => useDragEditor());

    act(() => {
      result.current.addSection('hero');
    });

    const sectionId = result.current.sections[0].id;

    act(() => {
      result.current.removeSection(sectionId);
    });

    expect(result.current.sections).toHaveLength(0);
  });

  it('should update section config', () => {
    const { result } = renderHook(() => useDragEditor());

    act(() => {
      result.current.addSection('hero');
    });

    const sectionId = result.current.sections[0].id;

    act(() => {
      result.current.updateSection(sectionId, { config: { title: 'New Title' } });
    });

    expect(result.current.sections[0].config.title).toBe('New Title');
  });

  it('should toggle section visibility', () => {
    const { result } = renderHook(() => useDragEditor());

    act(() => {
      result.current.addSection('hero');
    });

    const sectionId = result.current.sections[0].id;
    expect(result.current.sections[0].isVisible).toBe(true);

    act(() => {
      result.current.toggleSectionVisibility(sectionId);
    });

    expect(result.current.sections[0].isVisible).toBe(false);
  });

  it('should move section', () => {
    const { result } = renderHook(() => useDragEditor());

    act(() => {
      result.current.addSection('hero');
      result.current.addSection('text');
    });

    act(() => {
      result.current.moveSection(0, 1);
    });

    expect(result.current.sections[0].type).toBe('text');
    expect(result.current.sections[1].type).toBe('hero');
  });

  it('should support undo/redo', () => {
    const { result } = renderHook(() => useDragEditor());

    act(() => {
      result.current.addSection('hero');
    });

    expect(result.current.canUndo).toBe(true);
    expect(result.current.canRedo).toBe(false);

    act(() => {
      result.current.undo();
    });

    expect(result.current.sections).toHaveLength(0);
    expect(result.current.canRedo).toBe(true);

    act(() => {
      result.current.redo();
    });

    expect(result.current.sections).toHaveLength(1);
  });
});

describe('useStorePages', () => {
  it('should initialize with default pages', () => {
    const { result } = renderHook(() => useStorePages());

    expect(result.current.pages).toHaveLength(4);
    expect(result.current.currentPage).toBeDefined();
  });

  it('should create page', () => {
    const { result } = renderHook(() => useStorePages());

    act(() => {
      result.current.createPage({
        name: 'Test Page',
        type: 'custom',
      });
    });

    expect(result.current.pages).toHaveLength(5);
    const newPage = result.current.pages.find(p => p.name === 'Test Page');
    expect(newPage).toBeDefined();
  });

  it('should update page', () => {
    const { result } = renderHook(() => useStorePages());
    const pageId = result.current.pages[0].id;

    act(() => {
      result.current.updatePage(pageId, { title: 'Updated Title' });
    });

    const updatedPage = result.current.pages.find(p => p.id === pageId);
    expect(updatedPage?.title).toBe('Updated Title');
  });

  it('should delete page', () => {
    const { result } = renderHook(() => useStorePages());
    const initialLength = result.current.pages.length;
    const pageId = result.current.pages[0].id;

    act(() => {
      result.current.deletePage(pageId);
    });

    expect(result.current.pages).toHaveLength(initialLength - 1);
  });

  it('should duplicate page', () => {
    const { result } = renderHook(() => useStorePages());
    const pageId = result.current.pages[0].id;
    const originalName = result.current.pages[0].name;

    act(() => {
      result.current.duplicatePage(pageId);
    });

    expect(result.current.pages).toHaveLength(5);
    const duplicatedPage = result.current.pages.find(p => p.name.includes('Copy'));
    expect(duplicatedPage).toBeDefined();
  });
});

describe('useBanners', () => {
  it('should initialize with empty banners', () => {
    const { result } = renderHook(() => useBanners());

    expect(result.current.banners).toHaveLength(0);
  });

  it('should create banner', () => {
    const { result } = renderHook(() => useBanners());

    act(() => {
      result.current.createBanner({
        name: 'Test Banner',
        type: 'slider',
      });
    });

    expect(result.current.banners).toHaveLength(1);
    expect(result.current.banners[0].name).toBe('Test Banner');
  });

  it('should update banner', () => {
    const { result } = renderHook(() => useBanners());

    act(() => {
      result.current.createBanner({ name: 'Test Banner' });
    });

    const bannerId = result.current.banners[0].id;

    act(() => {
      result.current.updateBanner(bannerId, { isActive: false });
    });

    expect(result.current.banners[0].isActive).toBe(false);
  });

  it('should delete banner', () => {
    const { result } = renderHook(() => useBanners());

    act(() => {
      result.current.createBanner({ name: 'Test Banner' });
    });

    const bannerId = result.current.banners[0].id;

    act(() => {
      result.current.deleteBanner(bannerId);
    });

    expect(result.current.banners).toHaveLength(0);
  });

  it('should add slide to banner', () => {
    const { result } = renderHook(() => useBanners());

    act(() => {
      result.current.createBanner({ name: 'Test Banner' });
    });

    const bannerId = result.current.banners[0].id;

    act(() => {
      result.current.addSlide(bannerId, {
        title: 'Test Slide',
        mediaUrl: 'test.jpg',
      });
    });

    expect(result.current.banners[0].slides).toHaveLength(1);
  });

  it('should update slide', () => {
    const { result } = renderHook(() => useBanners());

    act(() => {
      result.current.createBanner({ name: 'Test Banner' });
    });

    const bannerId = result.current.banners[0].id;

    act(() => {
      result.current.addSlide(bannerId, { title: 'Test Slide' });
    });

    const slideId = result.current.banners[0].slides[0].id;

    act(() => {
      result.current.updateSlide(bannerId, slideId, { title: 'Updated Slide' });
    });

    expect(result.current.banners[0].slides[0].title).toBe('Updated Slide');
  });

  it('should remove slide', () => {
    const { result } = renderHook(() => useBanners());

    act(() => {
      result.current.createBanner({ name: 'Test Banner' });
    });

    const bannerId = result.current.banners[0].id;

    act(() => {
      result.current.addSlide(bannerId, { title: 'Test Slide' });
    });

    const slideId = result.current.banners[0].slides[0].id;

    act(() => {
      result.current.removeSlide(bannerId, slideId);
    });

    expect(result.current.banners[0].slides).toHaveLength(0);
  });
});

describe('useSEOSettings', () => {
  it('should initialize with default settings', () => {
    const { result } = renderHook(() => useSEOSettings());

    expect(result.current.seoSettings.global.siteTitle).toBeDefined();
    expect(result.current.seoSettings.pages).toHaveLength(2);
  });

  it('should update global SEO', () => {
    const { result } = renderHook(() => useSEOSettings());

    act(() => {
      result.current.updateGlobalSEO({ siteTitle: 'New Title' });
    });

    expect(result.current.seoSettings.global.siteTitle).toBe('New Title');
  });

  it('should update page SEO', () => {
    const { result } = renderHook(() => useSEOSettings());
    const pageId = result.current.seoSettings.pages[0].pageId;

    act(() => {
      result.current.updatePageSEO(pageId, { title: 'New Page Title' });
    });

    const updatedPage = result.current.seoSettings.pages.find(p => p.pageId === pageId);
    expect(updatedPage?.title).toBe('New Page Title');
  });

  it('should update sitemap config', () => {
    const { result } = renderHook(() => useSEOSettings());

    act(() => {
      result.current.updateSitemapConfig({ changefreq: 'weekly' });
    });

    expect(result.current.seoSettings.sitemap.changefreq).toBe('weekly');
  });
});

describe('useStoreSettings', () => {
  it('should initialize with default settings', () => {
    const { result } = renderHook(() => useStoreSettings());

    expect(result.current.settings.general.storeName).toBeDefined();
    expect(result.current.settings.contact.email).toBeDefined();
  });

  it('should update general settings', () => {
    const { result } = renderHook(() => useStoreSettings());

    act(() => {
      result.current.updateGeneralSettings({ storeName: 'New Store Name' });
    });

    expect(result.current.settings.general.storeName).toBe('New Store Name');
  });

  it('should update contact settings', () => {
    const { result } = renderHook(() => useStoreSettings());

    act(() => {
      result.current.updateContactSettings({ email: 'new@example.com' });
    });

    expect(result.current.settings.contact.email).toBe('new@example.com');
  });

  it('should update payment settings', () => {
    const { result } = renderHook(() => useStoreSettings());

    act(() => {
      result.current.updatePaymentSettings({ currency: 'USD' });
    });

    expect(result.current.settings.payment.currency).toBe('USD');
  });

  it('should save settings', async () => {
    const { result } = renderHook(() => useStoreSettings());

    await act(async () => {
      await result.current.saveSettings();
    });

    // Settings should be saved without error
    expect(result.current.settings).toBeDefined();
  });
});

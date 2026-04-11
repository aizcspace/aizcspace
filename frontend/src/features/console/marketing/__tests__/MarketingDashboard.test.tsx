import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MarketingDashboard } from '../components/MarketingDashboard';
import React from 'react';

// Mock LanguageContext first (before other mocks)
vi.mock('@/context/LanguageContext', () => ({
  LanguageProvider: ({ children }: { children: React.ReactNode }) => <>{children}</>,
  useLanguage: () => ({
    isZh: true,
    language: 'zh',
    setLanguage: vi.fn(),
  }),
}));

// Mock the hooks
vi.mock('../hooks/useMarketing', () => ({
  useDashboardStats: () => ({
    data: {
      data: {
        total_impressions: 1000000,
        total_clicks: 50000,
        avg_cvr: 2.5,
        total_spent: 25000,
        total_revenue: 75000,
        roas: 3.0,
      },
    },
    isLoading: false,
  }),
  useListCampaigns: () => ({
    data: {
      data: [
        {
          id: '1',
          name: 'Test Campaign',
          platform: 'google',
          budget: 5000,
          status: 'active',
          metrics: { ctr: 3.2 },
        },
      ],
    },
    isLoading: false,
  }),
}));

vi.mock('../store/marketingStore', () => ({
  default: (selector: any) => {
    const state = {
      dashboardStats: {
        total_impressions: 1000000,
        total_clicks: 50000,
        avg_cvr: 2.5,
        total_spent: 25000,
        total_revenue: 75000,
        roas: 3.0,
      },
      statsLoading: false,
      campaigns: [
        {
          id: '1',
          name: 'Test Campaign',
          platform: 'google',
          budget: 5000,
          status: 'active',
          metrics: { ctr: 3.2 },
        },
      ],
    };
    return selector(state);
  },
}));

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: false,
    },
  },
});

const renderWithProviders = (component: React.ReactNode) => {
  return render(
    <QueryClientProvider client={queryClient}>
      {component}
    </QueryClientProvider>
  );
};

describe('MarketingDashboard', () => {
  it('renders dashboard with header', () => {
    renderWithProviders(<MarketingDashboard />);

    expect(screen.getByText('营销仪表板')).toBeInTheDocument();
    expect(screen.getByText('实时查看营销数据和活动表现')).toBeInTheDocument();
  });

  it('displays stat cards', () => {
    renderWithProviders(<MarketingDashboard />);

    expect(screen.getByText('总曝光量')).toBeInTheDocument();
    expect(screen.getByText('点击量')).toBeInTheDocument();
    expect(screen.getByText('转化率')).toBeInTheDocument();
    expect(screen.getByText('广告花费')).toBeInTheDocument();
  });

  it('displays tabs for different views', () => {
    renderWithProviders(<MarketingDashboard />);

    expect(screen.getByText('概览')).toBeInTheDocument();
    expect(screen.getByText('活动')).toBeInTheDocument();
    expect(screen.getByText('受众')).toBeInTheDocument();
  });

  it('displays ROI analysis', () => {
    renderWithProviders(<MarketingDashboard />);

    expect(screen.getByText('ROI 分析')).toBeInTheDocument();
    expect(screen.getByText('广告支出回报率')).toBeInTheDocument();
  });

  it('displays performance trends chart', () => {
    renderWithProviders(<MarketingDashboard />);

    expect(screen.getByText('表现趋势')).toBeInTheDocument();
  });
});

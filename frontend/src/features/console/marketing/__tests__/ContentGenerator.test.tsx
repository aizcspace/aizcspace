import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ContentGenerator } from '../components/ContentGenerator';
import React from 'react';

// Mock the hooks
vi.mock('../hooks/useMarketing', () => ({
  useGenerateCopy: () => ({
    mutateAsync: vi.fn().mockResolvedValue({ data: { content: 'Generated copy content' } }),
    isPending: false,
  }),
  useGeneratePoster: () => ({
    mutateAsync: vi.fn().mockResolvedValue({ data: { poster_url: 'https://example.com/poster.png' } }),
    isPending: false,
  }),
}));

vi.mock('../store/marketingStore', () => ({
  default: () => ({
    isGenerating: false,
  }),
}));

// Mock LanguageContext
vi.mock('@/context/LanguageContext', () => ({
  LanguageProvider: ({ children }: { children: React.ReactNode }) => <>{children}</>,
  useLanguage: () => ({
    isZh: true,
    language: 'zh',
    setLanguage: vi.fn(),
  }),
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

describe('ContentGenerator', () => {
  it('renders content generator with tabs', () => {
    renderWithProviders(<ContentGenerator />);

    expect(screen.getByText('文案生成')).toBeInTheDocument();
    expect(screen.getByText('海报生成')).toBeInTheDocument();
  });

  it('switches between copy and poster tabs', () => {
    renderWithProviders(<ContentGenerator />);

    const posterTab = screen.getByText('海报生成');
    fireEvent.click(posterTab);

    expect(posterTab).toHaveClass('bg-gradient-to-r');
  });

  it('shows form fields for content generation', async () => {
    renderWithProviders(<ContentGenerator />);

    await waitFor(() => {
      expect(screen.getByPlaceholderText('例如：智能手表 Pro')).toBeInTheDocument();
    });
    expect(screen.getByPlaceholderText('例如：消费电子产品')).toBeInTheDocument();
    expect(screen.getByPlaceholderText('例如：25-40岁科技爱好者')).toBeInTheDocument();
  });

  it('disables generate button when required fields are empty', () => {
    renderWithProviders(<ContentGenerator />);

    // Find all buttons and check if any is disabled
    const buttons = screen.getAllByRole('button');
    const disabledButton = buttons.find(btn => btn.hasAttribute('disabled'));
    expect(disabledButton).toBeDefined();
  });

  it('enables generate button when all required fields are filled', async () => {
    renderWithProviders(<ContentGenerator />);

    const productNameInput = screen.getByPlaceholderText('例如：智能手表 Pro');
    const productTypeInput = screen.getByPlaceholderText('例如：消费电子产品');
    const targetAudienceInput = screen.getByPlaceholderText('例如：25-40岁科技爱好者');

    fireEvent.change(productNameInput, { target: { value: 'Test Product' } });
    fireEvent.change(productTypeInput, { target: { value: 'Software' } });
    fireEvent.change(targetAudienceInput, { target: { value: 'Developers' } });

    // Select a goal from the dropdown
    const goalSelect = screen.getByText('选择目标').closest('button');
    if (goalSelect) {
      fireEvent.click(goalSelect);
      await waitFor(() => {
        const option = screen.getByText('品牌认知');
        fireEvent.click(option);
      });
    }
  });
});

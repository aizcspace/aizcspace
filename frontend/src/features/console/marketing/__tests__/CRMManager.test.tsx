import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { CRMManager } from '../components/CRMManager';
import React from 'react';

// Mock LanguageContext first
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
  useListContacts: () => ({
    data: {
      data: {
        data: [
          {
            id: '1',
            email: 'john@example.com',
            first_name: 'John',
            last_name: 'Doe',
            company: 'Tech Corp',
            status: 'lead',
            score: 75,
            tags: ['tech', 'enterprise'],
          },
        ],
      },
    },
    isLoading: false,
  }),
  useCreateContact: () => ({
    mutateAsync: vi.fn().mockResolvedValue({ data: { id: '2' } }),
    isPending: false,
  }),
  useUpdateContactStatus: () => ({
    mutate: vi.fn(),
  }),
}));

vi.mock('../store/marketingStore', () => ({
  default: (selector: any) => {
    const state = {
      contacts: [
        {
          id: '1',
          email: 'john@example.com',
          first_name: 'John',
          last_name: 'Doe',
          company: 'Tech Corp',
          status: 'lead',
          score: 75,
          tags: ['tech', 'enterprise'],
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

describe('CRMManager', () => {
  it('renders CRM manager with header', () => {
    renderWithProviders(<CRMManager />);

    expect(screen.getByText('客户管理')).toBeInTheDocument();
    expect(screen.getByText('管理客户线索和销售漏斗')).toBeInTheDocument();
  });

  it('displays add contact button', () => {
    renderWithProviders(<CRMManager />);

    expect(screen.getByText('添加联系人')).toBeInTheDocument();
  });

  it('opens create contact dialog when add button is clicked', async () => {
    renderWithProviders(<CRMManager />);

    const addButton = screen.getByText('添加联系人');
    fireEvent.click(addButton);

    await waitFor(() => {
      expect(screen.getByText('新建联系人')).toBeInTheDocument();
    });
  });

  it('displays contacts table', () => {
    renderWithProviders(<CRMManager />);

    expect(screen.getByText('联系人')).toBeInTheDocument();
    expect(screen.getByText('公司')).toBeInTheDocument();
    expect(screen.getByText('状态')).toBeInTheDocument();
    expect(screen.getByText('评分')).toBeInTheDocument();
  });

  it('displays search input', () => {
    renderWithProviders(<CRMManager />);

    expect(screen.getByPlaceholderText('搜索联系人...')).toBeInTheDocument();
  });

  it('displays status filter dropdown', () => {
    renderWithProviders(<CRMManager />);

    expect(screen.getByText('全部状态')).toBeInTheDocument();
  });

  it('displays contact information', () => {
    renderWithProviders(<CRMManager />);

    expect(screen.getByText('John Doe')).toBeInTheDocument();
    expect(screen.getByText('john@example.com')).toBeInTheDocument();
    expect(screen.getByText('Tech Corp')).toBeInTheDocument();
  });
});

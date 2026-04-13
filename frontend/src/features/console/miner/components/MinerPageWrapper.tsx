import { ReactNode } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { useAuthStore } from '../../../../stores/authStore';
import { useLanguage } from '../../../../context/LanguageContext';
import { MinerLayout } from './MinerLayout';

interface MinerPageWrapperProps {
  children: ReactNode;
}

export function MinerPageWrapper({ children }: MinerPageWrapperProps) {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const { user } = useAuthStore();

  if (!user) {
    return (
      <div className="h-screen flex items-center justify-center bg-slate-50">
        <div className="text-center">
          <p className="text-slate-600 mb-4">{isZh ? '请先登录' : 'Please login first'}</p>
          <button
            onClick={() => navigation.replace('/login')}
            className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
          >
            {isZh ? '去登录' : 'Login'}
          </button>
        </div>
      </div>
    );
  }

  return <MinerLayout>{children}</MinerLayout>;
}

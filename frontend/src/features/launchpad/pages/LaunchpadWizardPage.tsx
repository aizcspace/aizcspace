import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import React, { useEffect } from 'react';
import { WizardShell } from '../components/WizardShell';
import { useWizardStore } from '../store/wizardStore';
import { BasicInfoStep } from '../steps/BasicInfoStep';
import { TokenConfigStep } from '../steps/TokenConfigStep';
import { WhitelistKycStep } from '../steps/WhitelistKycStep';
import { PaymentSettlementStep } from '../steps/PaymentSettlementStep';
import { ReviewPublishStep } from '../steps/ReviewPublishStep';
import { SaleParamsStep } from '../steps/SaleParamsStep';
import { useParams } from 'react-router-dom';
import { getProjectDraft } from '../api/launchpad';
import { useAutoSave } from '../hooks/useAutoSave';
import { useState } from 'react';

export const LaunchpadWizardPage: React.FC = () => {
  const { current, replaceDraft, reset } = useWizardStore();
  const { projectId = 'draft' } = useParams();
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    reset(projectId);
    setIsLoading(true);
    setError(null);
    (async () => {
      try {
        const d = await getProjectDraft(projectId);
        if (d) replaceDraft(d);
      } catch (err) {
        setError(err instanceof Error ? err : new Error(String(err)));
      } finally {
        setIsLoading(false);
      }
    })();
  }, [projectId]);

  useAutoSave(projectId);


  if (isLoading)  {
    return (
      <div className="space-y-4 p-6">
        <Skeleton className="h-8 w-[250px]" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-3/4" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <p className="text-red-500 text-lg mb-4">加载失败</p>
          <p className="text-gray-600">{error.message}</p>
        </div>
      </div>
    );
  }

  return (
    <WizardShell>
      {current === 'basic' && <BasicInfoStep />}
      {current === 'token' && <TokenConfigStep />}
      {current === 'round' && <SaleParamsStep />}
      {current === 'whitelist' && <WhitelistKycStep />}
      {current === 'payment' && <PaymentSettlementStep />}
      {current === 'review' && <ReviewPublishStep projectId={projectId} />}
      {!(current === 'basic' || current === 'token' || current === 'whitelist' || current === 'payment' || current === 'review') && (
        <div className="text-gray-500">该步骤将在下一阶段实现。</div>
      )}
    </WizardShell>
  );
};

export default LaunchpadWizardPage;



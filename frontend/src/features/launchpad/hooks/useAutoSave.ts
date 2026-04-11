import { useEffect } from 'react';
import { useWizardStore } from '../store/wizardStore';
import { saveProjectDraft } from '../api/launchpad';

export function useAutoSave(projectId: string) {
  const { draft, saving, markSaving, setLastSavedAt } = useWizardStore();

  useEffect(() => {
    const timer = setTimeout(async () => {
      if (saving) return;
      markSaving(true);
      await saveProjectDraft(projectId, draft);
      markSaving(false);
      setLastSavedAt(Date.now());
    }, 800);
    return () => clearTimeout(timer);
  }, [projectId, draft]);
}



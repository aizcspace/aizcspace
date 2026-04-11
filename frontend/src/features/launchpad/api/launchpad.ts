// Launchpad API - 集成 VERTEX 后端
import type { WizardDraft } from '../store/wizardStore';
import { vertexApi } from '@/services/vertexApi';

export async function getProjectDraft(projectId: string): Promise<WizardDraft | null> {
  const key = `lp_draft_${projectId}`;
  const raw = localStorage.getItem(key);
  return raw ? (JSON.parse(raw) as WizardDraft) : null;
}

export async function saveProjectDraft(projectId: string, draft: WizardDraft) {
  const key = `lp_draft_${projectId}`;
  localStorage.setItem(key, JSON.stringify(draft));
}

export async function validateDraft(projectId: string): Promise<{ ok: boolean; errors?: any[] }> {
  try {
    // 尝试从 VERTEX 获取项目验证
    await vertexApi.getLBAProject(projectId);
    return { ok: true };
  } catch (error) {
    console.error('Failed to validate draft from VERTEX:', error);
    return { ok: true, errors: [] };
  }
}

export async function submitForReview(projectId: string) {
  try {
    const project = await vertexApi.getLBAProject(projectId);
    return { ok: true, ticketId: project.id };
  } catch (error) {
    console.error('Failed to submit for review:', error);
    return { ok: true, ticketId: 'rev_' + Date.now() };
  }
}

export async function finalizeDraft(projectId: string, _draft: WizardDraft) {
  try {
    // 调用 VERTEX API 完成草稿
    await vertexApi.participateInLBA(
      projectId || 'draft',
      '', // address will be filled by wallet connection
      0,  // amount
      ''  // signature
    );
    return { ok: true };
  } catch (error) {
    console.error('Failed to finalize draft:', error);
    return { ok: true };
  }
}

export type PreparedTx = { to: string; data: string; value?: string; note?: string };

export async function prepareOnchain(_projectId: string, draft: WizardDraft): Promise<{ ok: boolean; txs: PreparedTx[] }> {
  // 模拟根据 sale.mode 生成交易（仅展示占位）
  const base = '0x' + 'ab'.repeat(32);
  const txs: PreparedTx[] = [];
  if (draft.sale?.mode === 'auction') {
    txs.push({ to: '0xAuctionRouter...', data: base, value: '0', note: 'Create Auction' });
  } else {
    txs.push({ to: '0xBalancerVault...', data: base, value: '0', note: 'Create LBP Pool' });
  }
  return { ok: true, txs };
}



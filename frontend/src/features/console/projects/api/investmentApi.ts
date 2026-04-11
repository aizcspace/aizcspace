/**
 * Investment API
 */

import { Investment } from '../types';

export async function investInProject(params: {
  project_id: string;
  invest_token: 'AIT' | 'AIZC';
  amount: number;
  signature: string;
}): Promise<Investment> {
  const response = await fetch('/api/v1/projects/' + params.project_id + '/invest/user', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify(params)
  });

  if (!response.ok) throw new Error('Investment failed');
  const data = await response.json();
  return data.data;
}

export async function getUserInvestments(): Promise<Investment[]> {
  const response = await fetch('/api/v1/investments/user', {
    method: 'GET',
    credentials: 'include'
  });

  if (!response.ok) throw new Error('Failed to fetch investments');
  const data = await response.json();
  return data.data || [];
}
